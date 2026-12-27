package servicio

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

// Poller por cuenta de Mercado Pago (ADR 0031). Existe solo mientras la cuenta
// tiene un cobro abierto y hace una sola operación por vuelta. Sin intentos
// abiertos no sale a la red.

// CoordinadorCuentaMP comparte la espera ante 429 (ADR 0031) y el candado por
// cuenta de Mercado Pago con otros pollers (por ejemplo, cobros recibidos).
type CoordinadorCuentaMP interface {
	LockCuenta(cuentaID int64) *sync.Mutex
	Estado(cuentaID int64, ahora time.Time) (limitado bool, hasta time.Time, manual bool)
	PuedeConsultar(cuentaID int64, ahora time.Time) (hasta time.Time, ok bool)
	Registrar429(cuentaID int64, ahora time.Time, retryAfter time.Duration) (hasta time.Time, cambio bool)
	RegistrarExito(cuentaID int64) (salio bool)
}

// ConCoordinadorCuentaMP configura un coordinador compartido de 429 y locks por cuenta MP.
func (s *Servicio) ConCoordinadorCuentaMP(c CoordinadorCuentaMP) *Servicio {
	s.coordMP = c
	return s
}

// cuentaQR es el estado en memoria de una cuenta con cobros abiertos.
type cuentaQR struct {
	proxima       time.Time // no consultar antes (solo se fija ante un 429)
	racha         rachaLimiteMP
	manualAvisado bool
	ultimo        map[int64]time.Time // última operación por intento
	ocupada       bool                // una vuelta ya la está atendiendo
}

// avisoTokenRechazado es lo que ve el cajero cuando Mercado Pago contesta 401/403 (H12 d).
const avisoTokenRechazado = "Mercado Pago rechazó el acceso de esta cuenta; revisá la conexión en Cuentas de cobro."

// CuentaReconectada levanta el freno de una cuenta cuyo token había sido rechazado: se llama al
// conectarla o verificarla de nuevo, y el poller retoma la consulta.
func (s *Servicio) CuentaReconectada(cuentaID int64) {
	s.poller.mu.Lock()
	delete(s.poller.rechazadas, cuentaID)
	s.poller.mu.Unlock()
}

// pollerQR guarda las cuentas vivas y los locks por intento. Su valor cero sirve.
type pollerQR struct {
	mu      sync.Mutex
	cuentas map[int64]*cuentaQR
	locks   map[int64]*sync.Mutex
	vistos  map[int64]bool // intentos abiertos en la vuelta anterior
	sueltos map[int64]bool // locks sin intento abierto vistos libres en la vuelta anterior
	// rechazadas: cuentas cuyo token Mercado Pago rechazó; no se consultan hasta reconectarlas.
	rechazadas map[int64]bool
}

// cuenta devuelve (y crea) el estado de la cuenta. Con p.mu tomado.
func (p *pollerQR) cuenta(id int64) *cuentaQR {
	if p.cuentas == nil {
		p.cuentas = map[int64]*cuentaQR{}
	}
	c := p.cuentas[id]
	if c == nil {
		c = &cuentaQR{ultimo: map[int64]time.Time{}}
		p.cuentas[id] = c
	}
	return c
}

// lock devuelve el lock del intento (M3): serializa al poller con las
// operaciones del cajero sobre ese intento.
func (p *pollerQR) lock(id int64) *sync.Mutex {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.locks == nil {
		p.locks = map[int64]*sync.Mutex{}
	}
	m := p.locks[id]
	if m == nil {
		m = &sync.Mutex{}
		p.locks[id] = m
	}
	return m
}

// PollersQRActivos devuelve las cuentas con poller vivo, ordenadas.
func (s *Servicio) PollersQRActivos() []int64 {
	s.poller.mu.Lock()
	defer s.poller.mu.Unlock()
	out := make([]int64, 0, len(s.poller.cuentas))
	for id := range s.poller.cuentas {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

// esperaCuenta dice si la cuenta está limitada, hasta cuándo y si la espera ya
// habilita Manual.
func (s *Servicio) esperaCuenta(cuentaID int64) (limitado bool, proxima time.Time, manual bool) {
	ahora := s.reloj.Ahora()
	if s.coordMP != nil {
		return s.coordMP.Estado(cuentaID, ahora)
	}
	s.poller.mu.Lock()
	defer s.poller.mu.Unlock()
	c := s.poller.cuentas[cuentaID]
	if c == nil || !c.racha.Activa() {
		return false, time.Time{}, false
	}
	return true, c.proxima, c.racha.HabilitaManual(ahora)
}

// exigirSinEspera impide salir a la red antes de la próxima consulta permitida.
func (s *Servicio) exigirSinEspera(cuentaID int64) error {
	ahora := s.reloj.Ahora()
	if s.coordMP != nil {
		if hasta, ok := s.coordMP.PuedeConsultar(cuentaID, ahora); !ok {
			return errProbarEn(hasta.Sub(ahora))
		}
		return nil
	}
	s.poller.mu.Lock()
	defer s.poller.mu.Unlock()
	if c := s.poller.cuentas[cuentaID]; c != nil && c.racha.Activa() && ahora.Before(c.proxima) {
		return errProbarEn(c.proxima.Sub(ahora))
	}
	return nil
}

// anotarMP toma nota de lo que contestó Mercado Pago: un 429 arma o agranda la
// espera de la cuenta; una respuesta válida la borra. Un corte de red no cambia nada.
func (s *Servicio) anotarMP(i IntentoQR, err error) {
	if codigoDe(err) == "mp_token_rechazado" {
		s.tokenRechazado(i)
		return
	}
	s.poller.mu.Lock()
	levanta := s.poller.rechazadas[i.CuentaCobroID] && err == nil
	if levanta {
		delete(s.poller.rechazadas, i.CuentaCobroID)
	}
	s.poller.mu.Unlock()
	if levanta {
		s.marcar(i.ID, func(m *marcaQR) {
			if m.mensaje == avisoTokenRechazado {
				m.mensaje = ""
			}
		})
	}
	if s.coordMP != nil {
		if e, ok := errors.AsType[*EsperaMP](err); ok {
			if _, cambio := s.coordMP.Registrar429(i.CuentaCobroID, s.reloj.Ahora(), e.Espera); cambio {
				s.publicarQR(i)
			}
			return
		}
		if c := codigoDe(err); err != nil && (c == "" || c == "no_disponible") {
			return
		}
		if s.coordMP.RegistrarExito(i.CuentaCobroID) {
			s.poller.mu.Lock()
			if c := s.poller.cuentas[i.CuentaCobroID]; c != nil {
				c.manualAvisado = false
			}
			s.poller.mu.Unlock()
			s.publicarQR(i)
		}
		return
	}
	if e, ok := errors.AsType[*EsperaMP](err); ok {
		ahora := s.reloj.Ahora()
		s.poller.mu.Lock()
		c := s.poller.cuenta(i.CuentaCobroID)
		eraActiva := c.racha.Activa()
		antes := c.proxima
		c.proxima = ahora.Add(c.racha.Registrar(ahora, e.Espera))
		cambio := !eraActiva || !c.proxima.Equal(antes)
		s.poller.mu.Unlock()
		if cambio {
			s.publicarQR(i)
		}
		return
	}
	if c := codigoDe(err); err != nil && (c == "" || c == "no_disponible") {
		return
	}
	s.poller.mu.Lock()
	c := s.poller.cuentas[i.CuentaCobroID]
	salio := c != nil && c.racha.Activa()
	if salio {
		c.racha.Cerrar()
		c.proxima, c.manualAvisado = time.Time{}, false
	}
	s.poller.mu.Unlock()
	if salio {
		s.publicarQR(i)
	}
}

// tokenRechazado frena a la cuenta (ya no sale a la red) y le avisa al cajero que no es un corte
// de conexión. Habilita Manual igual que un corte. Avisa una sola vez.
func (s *Servicio) tokenRechazado(i IntentoQR) {
	s.poller.mu.Lock()
	if s.poller.rechazadas == nil {
		s.poller.rechazadas = map[int64]bool{}
	}
	nueva := !s.poller.rechazadas[i.CuentaCobroID]
	s.poller.rechazadas[i.CuentaCobroID] = true
	s.poller.mu.Unlock()
	s.marcar(i.ID, func(m *marcaQR) {
		m.mensaje = avisoTokenRechazado
		if m.fallos < fallosSinConexion {
			m.fallos = fallosSinConexion - 1 // el fallo() que sigue la habilita sin avisar dos veces
		}
	})
	if nueva {
		slog.Warn("Mercado Pago rechazó el token de la cuenta: se frena el poller hasta reconectarla", "cuenta_cobro_id", i.CuentaCobroID)
	}
}

func (s *Servicio) crearOrden(ctx context.Context, i IntentoQR) (OrdenQR, error) {
	o, err := s.qr.CrearOrden(ctx, i.ID)
	s.anotarMP(i, err)
	return o, err
}

func (s *Servicio) consultarOrden(ctx context.Context, i IntentoQR) (OrdenQR, error) {
	o, err := s.qr.ConsultarOrden(ctx, i.ID)
	s.anotarMP(i, err)
	return o, err
}

func (s *Servicio) cancelarOrden(ctx context.Context, i IntentoQR) error {
	err := s.qr.CancelarOrden(ctx, i.ID)
	s.anotarMP(i, err)
	return err
}

func intentoAbierto(i IntentoQR) bool {
	return i.Estado == intentoCreado || i.Estado == intentoEsperando || i.Estado == intentoTimeout
}

// SeguirCobrosQR da una vuelta del poller: una operación por cuenta con cobros
// abiertos, salvo las que esperan por un 429. También recupera tras un reinicio
// (RNF-08). Un Mercado Pago caído o que pide esperar no es error.
func (s *Servicio) SeguirCobrosQR(ctx context.Context) error {
	if s.qr == nil {
		return nil
	}
	var abiertos []IntentoQR
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		abiertos, err = s.qr.IntentosAbiertos(ctx, q)
		return err
	})
	if err != nil {
		return err
	}
	porCuenta := map[int64][]IntentoQR{}
	for _, i := range abiertos {
		porCuenta[i.CuentaCobroID] = append(porCuenta[i.CuentaCobroID], i)
	}
	ahora := s.reloj.Ahora()
	aAtender := s.sincronizarPoller(porCuenta, abiertos, ahora)

	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		fallos []error
	)
	for _, cuentaID := range aAtender {
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer s.soltarCuenta(cuentaID)
			defer registro.AtajarPanico(nil, "consulta de cobros QR") // B-056
			if err := s.operarCuenta(ctx, cuentaID, porCuenta[cuentaID], ahora); err != nil {
				mu.Lock()
				fallos = append(fallos, fmt.Errorf("cuenta %d: %w", cuentaID, err))
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	// El cruce de los 60 s no espera a que toque consultar la cuenta (RF-77).
	for cuentaID := range porCuenta {
		if !slices.Contains(aAtender, cuentaID) {
			s.avisarCruceManual(ctx, cuentaID, ahora)
		}
	}
	return errors.Join(fallos...)
}

// sincronizarPoller hace nacer las cuentas con cobros, borra las que ya no
// tienen (y los locks de sus intentos resueltos) y devuelve las que toca
// atender ahora, marcadas como ocupadas.
func (s *Servicio) sincronizarPoller(porCuenta map[int64][]IntentoQR, abiertos []IntentoQR, ahora time.Time) []int64 {
	p := &s.poller
	p.mu.Lock()
	defer p.mu.Unlock()
	for id := range p.cuentas {
		if _, hay := porCuenta[id]; !hay {
			delete(p.cuentas, id)
		}
	}
	// Los locks solo se borran para intentos que estaban abiertos y ya no: uno
	// que Iniciar todavía está creando nunca estuvo en la vuelta anterior.
	actuales := make(map[int64]bool, len(abiertos))
	for _, i := range abiertos {
		actuales[i.ID] = true
	}
	for id := range p.vistos {
		if !actuales[id] {
			delete(p.locks, id)
		}
	}
	p.vistos = actuales
	// M2: un lock de un intento que nunca se vio abierto (Iniciar deshecho,
	// rechazo rápido) se borra si está libre en dos vueltas seguidas; así no se
	// pisa el de un Iniciar que todavía está creando el intento.
	sueltos := map[int64]bool{}
	for id, m := range p.locks {
		if actuales[id] || !m.TryLock() {
			continue
		}
		m.Unlock()
		if p.sueltos[id] {
			delete(p.locks, id)
		} else {
			sueltos[id] = true
		}
	}
	p.sueltos = sueltos

	var out []int64
	for id := range porCuenta {
		c := p.cuenta(id)
		for intento := range c.ultimo {
			if !actuales[intento] {
				delete(c.ultimo, intento)
			}
		}
		if c.ocupada {
			continue
		}
		if p.rechazadas[id] && !slices.ContainsFunc(porCuenta[id], func(i IntentoQR) bool { return vencidoSinRespuesta(i, ahora) }) {
			continue // no sale a la red hasta reconectarla; los vencidos se cierran igual
		}
		if s.coordMP != nil {
			if _, ok := s.coordMP.PuedeConsultar(id, ahora); !ok {
				continue
			}
		} else if ahora.Before(c.proxima) {
			continue
		}
		c.ocupada = true
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

func (s *Servicio) soltarCuenta(id int64) {
	s.poller.mu.Lock()
	defer s.poller.mu.Unlock()
	if c := s.poller.cuentas[id]; c != nil {
		c.ocupada = false
	}
}

// operarCuenta hace UNA operación sobre el intento de la cuenta consultado hace
// más tiempo (empates por ID). Saltea los intentos que el cajero tiene tomados y
// relee el que toma, por si cambió.
func (s *Servicio) operarCuenta(ctx context.Context, cuentaID int64, lista []IntentoQR, ahora time.Time) error {
	s.poller.mu.Lock()
	c := s.poller.cuenta(cuentaID)
	ultimos := make(map[int64]time.Time, len(lista))
	for _, i := range lista {
		ultimos[i.ID] = c.ultimo[i.ID]
	}
	s.poller.mu.Unlock()
	orden := slices.Clone(lista)
	slices.SortFunc(orden, func(a, b IntentoQR) int {
		if d := ultimos[a.ID].Compare(ultimos[b.ID]); d != 0 {
			return d
		}
		return int(a.ID - b.ID)
	})
	for _, i := range orden {
		m := s.poller.lock(i.ID)
		if !m.TryLock() {
			continue
		}
		err := func() error {
			defer m.Unlock() // también si revienta: la pantalla espera este candado
			return s.operarIntentoPoller(ctx, i.ID, cuentaID, ahora)
		}()
		if err == errIntentoResuelto {
			continue
		}
		return err
	}
	s.avisarCruceManual(ctx, cuentaID, ahora)
	return nil
}

var errIntentoResuelto = errors.New("el intento ya se resolvió")

// operarIntentoPoller corre con el lock del intento tomado.
func (s *Servicio) operarIntentoPoller(ctx context.Context, id, cuentaID int64, ahora time.Time) error {
	var (
		actual IntentoQR
		ok     bool
	)
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		actual, ok, err = s.qr.LeerIntento(ctx, q, id)
		return err
	})
	if err != nil {
		return err
	}
	if !ok || !intentoAbierto(actual) {
		return errIntentoResuelto
	}
	// Una transferencia pasada la ventana + 30 s no sale a la red: la cuenta
	// sigue viva y "Revisar ahora" busca a pedido (RN-03).
	if esTransferencia(actual) && ahora.After(actual.VenceEn.Add(margenIndexado)) {
		return nil
	}
	if s.coordMP != nil {
		mc := s.coordMP.LockCuenta(cuentaID)
		mc.Lock()
		defer mc.Unlock()
	}
	s.poller.mu.Lock()
	s.poller.cuenta(cuentaID).ultimo[id] = ahora
	s.poller.mu.Unlock()
	s.poller.mu.Lock()
	rechazada := s.poller.rechazadas[cuentaID]
	s.poller.mu.Unlock()
	if rechazada {
		err = s.cerrarSinToken(ctx, &actual, ahora)
	} else {
		err = s.avanzar(ctx, &actual)
	}
	s.avisarCruceManual(ctx, cuentaID, ahora)
	if err != nil {
		return fmt.Errorf("intento %d: %w", id, err)
	}
	return nil
}

// vencidoSinRespuesta: un cobro QR o Point pasado vence_en + margen. La transferencia no vence sola (RN-03).
func vencidoSinRespuesta(i IntentoQR, ahora time.Time) bool {
	return !esTransferencia(i) && ahora.After(i.VenceEn.Add(margenVencida))
}

// cerrarSinToken cierra un cobro vencido de una cuenta cuyo token Mercado Pago rechazó: no se le puede preguntar y,
// abierto, no deja cerrar el turno. Los que no vencieron esperan a que se reconecte la cuenta.
func (s *Servicio) cerrarSinToken(ctx context.Context, i *IntentoQR, ahora time.Time) error {
	if !vencidoSinRespuesta(*i, ahora) {
		return nil
	}
	if i.OrdenID != "" { // el rechazo pudo ser pasajero: se pregunta una última vez (sin orden, preguntar la crearía)
		var err error
		if esPoint(*i) {
			_, err = s.consultarPoint(ctx, *i)
		} else {
			_, err = s.consultarOrden(ctx, *i)
		}
		s.poller.mu.Lock()
		sigue := s.poller.rechazadas[i.CuentaCobroID]
		s.poller.mu.Unlock()
		if !sigue {
			return nil // el token anda: la próxima vuelta lo resuelve
		}
		// Un corte, una espera o un error propio no dicen nada del cobro: se vuelve a preguntar en la próxima vuelta.
		switch codigoDe(err) {
		case "no_disponible", "mp_limite":
			return nil
		case "":
			return err
		}
	}
	return s.cerrarSinSaber(ctx, i)
}

// cerrarSinSaber cierra con el aviso «revisá en Mercado Pago» un cobro que pudo haberse pagado.
func (s *Servicio) cerrarSinSaber(ctx context.Context, i *IntentoQR) error {
	if i.Estado == intentoCreado { // 7.4: Creado no pasa directo a Cancelado
		if err := s.cambiar(ctx, i, intentoTimeout, "", ""); err != nil {
			return err
		}
	}
	return s.sinConfirmar(ctx, i)
}

// avisarCruceManual publica una vez que la espera ya habilita Manual (RF-77).
func (s *Servicio) avisarCruceManual(ctx context.Context, cuentaID int64, ahora time.Time) {
	var habilitaCoord bool
	if s.coordMP != nil {
		_, _, habilitaCoord = s.coordMP.Estado(cuentaID, ahora)
	}
	s.poller.mu.Lock()
	c := s.poller.cuentas[cuentaID]
	habilita := habilitaCoord
	if s.coordMP == nil && c != nil {
		habilita = c.racha.HabilitaManual(ahora)
	}
	cruza := c != nil && !c.manualAvisado && habilita
	if c != nil && !habilita {
		c.manualAvisado = false
	}
	if cruza {
		c.manualAvisado = true
	}
	s.poller.mu.Unlock()
	if !cruza {
		return
	}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		abiertos, err := s.qr.IntentosAbiertos(ctx, q)
		if err != nil {
			return err
		}
		for _, i := range abiertos {
			if i.CuentaCobroID == cuentaID {
				s.publicarQR(i)
			}
		}
		return nil
	})
	if err != nil { // la vuelta siguiente vuelve a avisar
		slog.Warn("cobro con QR: no se pudo avisar que se puede pasar a mano", "cuenta_cobro_id", cuentaID, "error", err)
		s.poller.mu.Lock()
		c.manualAvisado = false
		s.poller.mu.Unlock()
	}
}

// CorrerPollerQR da una vuelta por cada tick hasta que ctx se cancele (el
// mismo patrón que outbox.Correr). Hace una vuelta al arrancar.
func (s *Servicio) CorrerPollerQR(ctx context.Context, ticks <-chan time.Time, alError func(error)) {
	for {
		if err := s.SeguirCobrosQR(ctx); err != nil && ctx.Err() == nil && alError != nil {
			alError(err)
		}
		select {
		case <-ctx.Done():
			return
		case _, ok := <-ticks:
			if !ok {
				return
			}
		}
	}
}
