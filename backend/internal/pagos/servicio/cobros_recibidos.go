package servicio

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"slices"
	"strconv"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

const (
	eventoCobrosNuevos = "cobros_recibidos_nuevos"
	eventoCobrosEstado = "cobros_recibidos_estado"

	ventanaInicialCobros = 24 * time.Hour      // la primera vez que se consulta una cuenta
	ventanaMaximaCobros  = 30 * 24 * time.Hour // tope hacia atrás si la PC estuvo apagada
	solapeCobros         = 5 * time.Minute
	tramoCobros          = 24 * time.Hour // lo que se pide de una vez
	tramoMinimoCobros    = time.Second
)

// topeRecorridoCobros corta una puesta al día larga: la vuelta siguiente sigue desde lo guardado y el apagado no espera.
var topeRecorridoCobros = 5 * time.Second

// AvisadorCobros publica eventos en tiempo real por WebSocket.
type AvisadorCobros interface {
	Publicar(tipo string, datos any) error
}

// ConAvisadorCobros configura el publicador WebSocket para cobros recibidos.
func (s *Servicio) ConAvisadorCobros(a AvisadorCobros) *Servicio {
	s.avisadorCobros = a
	return s
}

// ConControlLimiteMP configura el coordinador compartido de 429 y locks por cuenta MP.
func (s *Servicio) ConControlLimiteMP(c *ControlLimiteMP) *Servicio {
	if c != nil {
		s.limiteMP = c
	}
	return s
}

// ConConfigCobrosRecibidos configura la lectura dinámica de intervalo_s (30..60 s).
func (s *Servicio) ConConfigCobrosRecibidos(fn func() dominio.ConfigCobrosRecibidos) *Servicio {
	s.configCobros = fn
	return s
}

// ConVentanaVinculo fija la ventana de tiempo del vínculo de transferencias manuales (RN-03).
func (s *Servicio) ConVentanaVinculo(v dominio.VentanaVinculo) *Servicio {
	s.ventanaVinculo = v
	return s
}

// VincularTransferenciaManual busca, dentro de la transacción del llamador, el
// cobro recibido de un PAGO manual recién creado (RN-03, RN-23).
func (s *Servicio) VincularTransferenciaManual(ctx context.Context, tx db.Ejecutor, pagoID int64) (dominio.ResultadoVinculo, error) {
	res, err := s.repo.VincularTransferenciaManual(ctx, tx, pagoID, s.ventanaVinculo)
	if err != nil {
		return res, err
	}
	return res, s.resolverSinOpciones(ctx, tx)
}

// AnotarCobroRecibidoIntegrado anota el pago_id en el cobro de una transferencia
// integrada, sin cambiar su estado.
func (s *Servicio) AnotarCobroRecibidoIntegrado(ctx context.Context, tx db.Ejecutor, pagoID int64) (bool, error) {
	return s.repo.AnotarCobroRecibidoIntegrado(ctx, tx, pagoID)
}

func (s *Servicio) configCobrosRecibidos() dominio.ConfigCobrosRecibidos {
	if s.configCobros == nil {
		return dominio.ConfigCobrosRecibidosPorDefecto()
	}
	c := s.configCobros()
	if err := dominio.ValidarConfigCobrosRecibidos(c); err != nil {
		return dominio.ConfigCobrosRecibidosPorDefecto()
	}
	return c
}

func (s *Servicio) despertarPollerCobros() {
	if s.despertarCobros == nil {
		return
	}
	select {
	case s.despertarCobros <- struct{}{}:
	default:
	}
}

func (s *Servicio) limpiarPollCobros(cuentaID int64) {
	s.muPollCobros.Lock()
	defer s.muPollCobros.Unlock()
	delete(s.ultimoPollCobros, cuentaID)
}

func (s *Servicio) publicarCobrosWS(tipo string, datos any) {
	if s.avisadorCobros == nil {
		return
	}
	_ = s.avisadorCobros.Publicar(tipo, datos)
}

// ConfigurarCobrosCuenta habilita o deshabilita el monitoreo y sonido de cobros
// recibidos de una cuenta MP conectada, exigiendo PIN del Dueño si hay cambios (RF-80, RN-21).
// Dejar de ver los cobros apaga también la facturación automática: sin leerlos no hay qué facturar (ADR 0047).
func (s *Servicio) ConfigurarCobrosCuenta(ctx context.Context, id int64, verCobros, sonidoCobros bool, pin registro.Secreto) (dominio.CuentaCobro, bool, error) {
	if id <= 0 {
		return dominio.CuentaCobro{}, false, dominio.ErrCuentaNoExiste
	}
	var actual dominio.CuentaCobro
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		if actual, err = s.cuentaConectada(ctx, q, id); err != nil {
			return err
		}
		_, err = s.repo.LeerTokenMP(ctx, q, id)
		return err
	}); err != nil {
		return dominio.CuentaCobro{}, false, err
	}
	if actual.VerCobros == verCobros && actual.SonidoCobros == sonidoCobros && (verCobros || !actual.FacturarAutomatico) {
		return actual, true, nil
	}

	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, "Ingresá el PIN del Dueño para configurar el monitoreo de cobros.")
	if err != nil {
		return dominio.CuentaCobro{}, false, err
	}

	var mod dominio.CuentaCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		antes, err := s.cuentaConectada(ctx, tx, id)
		if err != nil {
			return err
		}
		if _, err := s.repo.LeerTokenMP(ctx, tx, id); err != nil {
			return err
		}
		if mod, err = s.repo.ConfigurarCobrosCuenta(ctx, tx, id, verCobros, sonidoCobros, s.ahora()); err != nil {
			return err
		}
		entID := mod.ID
		aut := duenoID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operadorID,
			AutorizadoPor: &aut,
			DispositivoID: disp.ID,
			Accion:        auditoria.AccionConfiguracionCambiada,
			Entidad:       entidadCuenta,
			EntidadID:     &entID,
			Detalle: map[string]any{
				"cuenta_cobro_id": mod.ID,
				"nombre":          mod.Nombre,
				"ver_cobros":      mod.VerCobros,
				"sonido_cobros":   mod.SonidoCobros,
				"accion":          "cobros_recibidos",
			},
		})
		if err != nil || antes.FacturarAutomatico == mod.FacturarAutomatico {
			return err
		}
		return s.auditarFacturacionCuenta(ctx, tx, disp, operadorID, duenoID, mod)
	})
	if err != nil {
		return dominio.CuentaCobro{}, false, err
	}
	if mod.VerCobros && !actual.VerCobros {
		s.limpiarPollCobros(mod.ID)
		s.despertarPollerCobros()
	}
	return mod, false, nil
}

// ListarCobrosEntre devuelve los cobros recibidos pagados en [desde, hasta), del más nuevo al más viejo, hasta
// limite. Es la lectura del asistente: sin motivos ni estado de consulta.
func (s *Servicio) ListarCobrosEntre(ctx context.Context, desde, hasta time.Time, limite int) ([]dominio.CobroRecibido, error) {
	return s.repo.ListarCobrosEntre(ctx, s.base.Lector(), desde, hasta, limite)
}

// ListarCobrosRecibidos devuelve los cobros recibidos persistidos y el estado de
// consulta de las cuentas MP marcadas para monitoreo. Sin filtro de estado, limite
// no corta los pendientes: los anteriores se agregan al final.
func (s *Servicio) ListarCobrosRecibidos(ctx context.Context, cuentaID int64, estado dominio.EstadoCobroRecibido, limite int) ([]dominio.CobroRecibido, []dominio.EstadoConsultaCuenta, error) {
	if estado != "" && !estado.Valido() {
		return nil, nil, dominio.DatosInvalidos("Ese estado de cobro recibido no es válido.")
	}
	var (
		cobros  []dominio.CobroRecibido
		cuentas []dominio.EstadoConsultaCuenta
	)
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var (
			viejos []dominio.CobroRecibido
			err    error
		)
		cobros, err = s.repo.ListarCobrosRecibidos(ctx, q, cuentaID, estado, limite)
		if err != nil {
			return err
		}
		// Sin un estado pedido, los que esperan una decisión vienen siempre, por viejos que sean (RF-80, ADR 0114).
		if estado == "" && limite > 0 && len(cobros) == limite {
			if viejos, err = s.repo.ListarPendientesAntesDe(ctx, q, cuentaID, cobros[limite-1]); err != nil {
				return err
			}
		}
		activas, err := s.repo.ListarCuentas(ctx, q, false, "")
		if err != nil {
			return err
		}
		s.completarMotivos(ctx, q, cobros, activas)
		// Como en la vista previa del cierre: los viejos se acumulan y cada motivo cuesta varias consultas.
		s.completarMotivos(ctx, q, viejos[:min(len(viejos), maxCobrosVista)], activas)
		cobros = append(cobros, viejos...)
		cuentas, err = s.estadosConsulta(ctx, q, activas)
		return err
	})
	return cobros, cuentas, err
}

// EstadosConsultaCobros devuelve cómo salió la última consulta de cada cuenta con «Ver los cobros», sin leer los cobros.
func (s *Servicio) EstadosConsultaCobros(ctx context.Context) ([]dominio.EstadoConsultaCuenta, error) {
	var cuentas []dominio.EstadoConsultaCuenta
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		activas, err := s.repo.ListarCuentas(ctx, q, false, "")
		if err != nil {
			return err
		}
		cuentas, err = s.estadosConsulta(ctx, q, activas)
		return err
	})
	return cuentas, err
}

func (s *Servicio) estadosConsulta(ctx context.Context, q db.Ejecutor, activas []dominio.CuentaCobro) ([]dominio.EstadoConsultaCuenta, error) {
	estados, err := s.repo.ListarEstadosConsultaCobros(ctx, q)
	if err != nil {
		return nil, err
	}
	porCuenta := make(map[int64]dominio.EstadoConsultaCuenta, len(estados))
	for _, e := range estados {
		porCuenta[e.CuentaCobroID] = e
	}
	cuentas := make([]dominio.EstadoConsultaCuenta, 0, len(activas))
	for _, c := range activas {
		if c.Tipo != dominio.TipoCuentaMP || !c.VerCobros {
			continue
		}
		if e, ok := porCuenta[c.ID]; ok {
			cuentas = append(cuentas, e)
		} else {
			cuentas = append(cuentas, dominio.EstadoConsultaCuenta{
				CuentaCobroID: c.ID,
				CuentaNombre:  c.Nombre,
				VerCobros:     c.VerCobros,
				SonidoCobros:  c.SonidoCobros,
			})
		}
	}
	return cuentas, nil
}

// medioDeCobro: una transferencia o un envío no llevan QR ni Point.
func medioDeCobro(tipo dominio.TipoCobroRecibido, medio string) string {
	if tipo != dominio.TipoCobroOtroIngreso {
		return ""
	}
	return medio
}

// margenOtraVenta es cuánto antes o después de la transferencia se busca la venta anotada con otro monto.
const margenOtraVenta = 10 * time.Minute

// ConsultarCobrosCuenta trae los cobros de una cuenta desde la última consulta hasta ahora, del más viejo al más nuevo y
// por tramos. Cada tramo se guarda completo antes de pedir el siguiente, así que un corte no pierde ni saltea nada: la
// próxima vuelta sigue desde el último tramo guardado. El candado de la cuenta se suelta entre tramos para no frenar la caja.
func (s *Servicio) ConsultarCobrosCuenta(ctx context.Context, cuentaID int64) error {
	if s.pagosMP == nil {
		return dominio.ErrMPSinConexion
	}
	t := &recorridoCobros{ahora: s.ahora(), tramo: tramoCobros}
	inicio := time.Now() // tiempo real, no el del negocio
	for {
		sigue, err := s.consultarTramoCobros(ctx, cuentaID, t)
		if err != nil {
			return err
		}
		if !sigue || (t.avanzo() && time.Since(inicio) > topeRecorridoCobros) {
			break
		}
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if t.recuperada != nil {
		s.publicarEstadoCobros(*t.recuperada, dominio.ConsultaCobrosOK, &t.desde, t.ahora)
	}
	return nil
}

// recorridoCobros es el avance de una consulta por tramos.
type recorridoCobros struct {
	ahora, desde time.Time // desde es cero hasta el primer tramo; después, hasta dónde quedó guardado
	tramo        time.Duration
	previa       *time.Time           // hasta dónde estaba leído al empezar
	guardado     bool                 // ya se guardó al menos un tramo
	recuperada   *dominio.CuentaCobro // la cuenta venía con error y volvió a andar: falta avisar
}

// avanzo dice si el recorrido ya dejó leído algo que de verdad es nuevo. La vuelta siguiente relee el solape: con menos
// que eso por delante, con muchos pagos juntos y conexión lenta no avanzaría nunca, así que el tope todavía no corta.
func (t *recorridoCobros) avanzo() bool {
	return t.guardado && (t.previa == nil || t.desde.Sub(*t.previa) >= solapeCobros)
}

// inicioCobros es desde cuándo leer: la última consulta con un solape, sin pasar el tope hacia atrás.
func inicioCobros(ultima *time.Time, ahora time.Time) time.Time {
	if ultima == nil {
		return ahora.Add(-ventanaInicialCobros)
	}
	desde := ultima.Add(-solapeCobros)
	if tope := ahora.Add(-ventanaMaximaCobros); desde.Before(tope) {
		return tope
	}
	if !desde.Before(ahora) { // el reloj de la PC estuvo adelantado
		return ahora.Add(-ventanaInicialCobros)
	}
	return desde
}

// consultarTramoCobros lee un tramo, clasifica RN-23.1, descarta salidas y cobros de caja, persiste los nuevos y emite
// eventos WS. Devuelve true si queda otro tramo por leer.
func (s *Servicio) consultarTramoCobros(ctx context.Context, cuentaID int64, t *recorridoCobros) (bool, error) {
	lim := s.limiteMP
	mu := lim.LockCuenta(cuentaID)
	mu.Lock()
	defer mu.Unlock()

	ahora := t.ahora
	if _, ok := lim.PuedeConsultar(cuentaID, s.ahora()); !ok {
		return false, nil
	}

	dbCtx := context.WithoutCancel(ctx)
	var (
		cuenta     dominio.CuentaCobro
		mpUserID   int64
		token      registro.Secreto
		prevUltima *time.Time
		prevEstado dominio.EstadoConsultaCobros
		prevExiste bool
	)
	if err := s.base.EnLectura(dbCtx, func(q db.Ejecutor) error {
		var err error
		cuenta, err = s.cuentaConectada(dbCtx, q, cuentaID)
		if err != nil {
			return err
		}
		if mpUserID, err = strconv.ParseInt(*cuenta.MPUserID, 10, 64); err != nil || mpUserID <= 0 {
			return dominio.ErrCuentaSinMP
		}
		if token, err = s.repo.LeerTokenMP(dbCtx, q, cuentaID); err != nil {
			return err
		}
		estados, err := s.repo.ListarEstadosConsultaCobros(dbCtx, q)
		if err != nil {
			return err
		}
		for _, e := range estados {
			if e.CuentaCobroID == cuentaID {
				prevUltima = e.UltimaConsultaEn
				prevEstado = e.Estado
				prevExiste = true
				break
			}
		}
		return nil
	}); err != nil {
		return false, err
	}

	if t.desde.IsZero() {
		t.desde = inicioCobros(prevUltima, ahora)
	}
	hasta := t.desde.Add(t.tramo)
	if hasta.After(ahora) {
		hasta = ahora
	}
	pagos, err := s.pagosMP.BuscarPagos(ctx, token, dominio.FiltroPagos{Desde: t.desde, Hasta: hasta, Completa: hasta.Sub(t.desde) > tramoMinimoCobros})
	s.anotarMP(ctx, cuentaID, err)
	if errors.Is(err, dominio.ErrMPLecturaCortada) {
		lim.RegistrarExito(cuentaID)
		t.tramo = hasta.Sub(t.desde) / 2
		return true, nil
	}
	if err != nil {
		if ctx.Err() != nil {
			return false, ctx.Err()
		}
		if eLim, ok := errors.AsType[*dominio.LimiteMP](err); ok {
			lim.Registrar429(cuentaID, s.ahora(), eLim.Espera)
			return false, nil
		}
		estadoErr := dominio.ConsultaCobrosSinConexion
		if errors.Is(err, dominio.ErrMPTokenRechazado) {
			estadoErr = dominio.ConsultaCobrosTokenRechazado
			lim.RegistrarExito(cuentaID)
		}
		if errTx := s.base.EnTransaccion(dbCtx, func(tx db.Ejecutor) error {
			return s.repo.GuardarConsultaCobros(dbCtx, tx, cuentaID, estadoErr, ahora, ahora)
		}); errTx != nil {
			return false, errTx
		}
		if !prevExiste || prevEstado != estadoErr {
			s.publicarEstadoCobros(cuenta, estadoErr, prevUltima, ahora)
		}
		t.recuperada = nil
		return false, nil
	}

	lim.RegistrarExito(cuentaID)
	var nuevos []dominio.CobroRecibido
	if err := s.base.EnTransaccion(dbCtx, func(tx db.Ejecutor) error {
		// Antes de saltear los de la caja: su comisión también cuenta (RN-26).
		if err := s.anotarComisiones(dbCtx, tx, cuentaID, mpUserID, pagos, ahora); err != nil {
			return err
		}
		for _, p := range pagos {
			tipo, estado, ok := dominio.ClasificarPagoRecibido(p, mpUserID)
			if !ok {
				continue
			}
			idExterno := dominio.IDExternoMP(p.ID)
			usado, err := s.repo.PagoExternoUsado(dbCtx, tx, idExterno)
			if err != nil {
				return err
			}
			if usado {
				continue
			}
			deCaja, err := s.repo.PagoDeIntentoCaja(dbCtx, tx, p.ExternalReference, p.OrderID)
			if err != nil {
				return err
			}
			if deCaja {
				continue
			}
			guardado, creado, err := s.repo.InsertarCobroRecibido(dbCtx, tx, dominio.CobroRecibido{
				CuentaCobroID: cuentaID,
				IDExterno:     idExterno,
				OperacionID:   strconv.FormatInt(p.ID, 10),
				Monto:         p.Monto,
				FechaPago:     p.Creado.UTC().Truncate(time.Millisecond),
				Tipo:          tipo,
				Estado:        estado,
				E2EFin:        dominio.FinE2E(p.E2EID, 6),
				NombrePagador: p.NombrePagador,
				Medio:         medioDeCobro(tipo, p.Medio),
				CreatedAt:     ahora,
				ComisionReal:  p.ComisionCentavos,
				MontoDevuelto: p.Devuelto,
			})
			if err != nil {
				return err
			}
			if creado {
				nuevos = append(nuevos, guardado)
				if p.Devuelto > 0 {
					if err := s.repo.Retener(dbCtx, tx, guardado.ID, dominio.MotivoDevuelto, ahora); err != nil {
						return err
					}
				}
			} else if p.Devuelto > guardado.MontoDevuelto {
				if err := s.repo.AnotarDevolucion(dbCtx, tx, guardado.ID, p.Devuelto, ahora); err != nil {
					return err
				}
			}
		}
		if len(nuevos) > 0 {
			if _, err := s.repo.AplicarVinculos(dbCtx, tx, cuentaID, s.ventanaVinculo); err != nil {
				return err
			}
			// Los avisos llevan el estado y el vínculo ya resueltos.
			for i, c := range nuevos {
				actual, ok, err := s.repo.ObtenerCobroRecibido(dbCtx, tx, c.ID)
				if err != nil {
					return err
				}
				if ok {
					nuevos[i] = actual
				}
			}
			if err := s.retenerPorTicket(dbCtx, tx, cuentaID, nuevos, ahora); err != nil {
				return err
			}
			if err := s.apartarDudosos(dbCtx, tx, cuentaID, nuevos, ahora); err != nil {
				return err
			}
		}
		// En cada vuelta: el worker pudo dejar sin facturar el cobro por el que esperaba un pago.
		if err := s.resolverSinOpciones(dbCtx, tx); err != nil {
			return err
		}
		return s.repo.GuardarConsultaCobros(dbCtx, tx, cuentaID, dominio.ConsultaCobrosOK, hasta, s.ahora())
	}); err != nil {
		return false, err
	}

	if len(nuevos) > 0 {
		s.publicarNuevosCobros(cuenta, nuevos)
	}
	if prevExiste && prevEstado != dominio.ConsultaCobrosOK {
		t.recuperada = &cuenta
	}
	t.desde = hasta
	if !t.guardado { // prevUltima de la primera vez: después es la que guardó este mismo recorrido
		t.previa, t.guardado = prevUltima, true
	}
	t.tramo = min(2*t.tramo, tramoCobros) // pasado el pico de pagos, vuelve a leer de a un día
	return hasta.Before(ahora), nil
}

type wsCobroRecibido struct {
	ID            int64   `json:"id"`
	CuentaCobroID int64   `json:"cuenta_cobro_id"`
	CuentaNombre  string  `json:"cuenta_nombre"`
	OperacionID   string  `json:"operacion_id"`
	MontoCentavos int64   `json:"monto_centavos"`
	FechaPago     string  `json:"fecha_pago"`
	Tipo          string  `json:"tipo"`
	Estado        string  `json:"estado"`
	E2EFin        *string `json:"e2e_fin"`
	PagoID        *int64  `json:"pago_id,omitempty"`
	// Solo en los frenados por un ticket en espera (ADR 0113): el aviso de la caja. Nunca el nombre de quien pagó.
	MotivoARevisar string     `json:"motivo_a_revisar,omitempty"`
	Tickets        []wsTicket `json:"tickets,omitempty"`
}

type wsTicket struct {
	VentaID       int64  `json:"venta_id"`
	NumeroTicket  int64  `json:"numero_ticket"`
	Hora          string `json:"hora"`
	TotalCentavos int64  `json:"total_centavos"`
	EnEspera      bool   `json:"en_espera"`
}

func (s *Servicio) publicarNuevosCobros(cuenta dominio.CuentaCobro, nuevos []dominio.CobroRecibido) {
	items := make([]wsCobroRecibido, 0, len(nuevos))
	for _, c := range nuevos {
		var e2e *string
		if c.E2EFin != "" {
			v := c.E2EFin
			e2e = &v
		}
		var motivo string
		var tickets []wsTicket
		for _, t := range c.Tickets {
			motivo = string(dominio.MotivoTicketEnEspera)
			tickets = append(tickets, wsTicket{VentaID: t.VentaID, NumeroTicket: t.NumeroTicket, Hora: db.Fecha(t.Hora),
				TotalCentavos: int64(t.Total), EnEspera: t.EnEspera})
		}
		items = append(items, wsCobroRecibido{
			MotivoARevisar: motivo, Tickets: tickets,
			ID:            c.ID,
			CuentaCobroID: c.CuentaCobroID,
			CuentaNombre:  c.CuentaNombre,
			OperacionID:   c.OperacionID,
			MontoCentavos: int64(c.Monto),
			FechaPago:     db.Fecha(c.FechaPago),
			Tipo:          string(c.Tipo),
			Estado:        string(c.Estado),
			E2EFin:        e2e,
			PagoID:        c.PagoID,
		})
	}
	s.publicarCobrosWS(eventoCobrosNuevos, map[string]any{
		"cuenta_cobro_id": cuenta.ID,
		"cuenta_nombre":   cuenta.Nombre,
		"sonido":          cuenta.SonidoCobros,
		"cantidad":        len(items),
		"cobros":          items,
	})
}

func (s *Servicio) publicarEstadoCobros(cuenta dominio.CuentaCobro, estado dominio.EstadoConsultaCobros, ultima *time.Time, intento time.Time) {
	var ultimaStr *string
	if ultima != nil {
		f := db.Fecha(*ultima)
		ultimaStr = &f
	}
	s.publicarCobrosWS(eventoCobrosEstado, map[string]any{
		"cuenta_cobro_id":    cuenta.ID,
		"cuenta_nombre":      cuenta.Nombre,
		"ver_cobros":         cuenta.VerCobros,
		"sonido_cobros":      cuenta.SonidoCobros,
		"estado_consulta":    string(estado),
		"ultima_consulta_en": ultimaStr,
		"ultimo_intento_en":  db.Fecha(intento),
	})
}

func (s *Servicio) cuentasMonitoreadas(ctx context.Context) ([]dominio.CuentaCobro, error) {
	var out []dominio.CuentaCobro
	dbCtx := context.WithoutCancel(ctx)
	err := s.base.EnLectura(dbCtx, func(q db.Ejecutor) error {
		todas, err := s.repo.ListarCuentas(dbCtx, q, false, "")
		if err != nil {
			return err
		}
		for _, c := range todas {
			if c.Activo && c.Tipo == dominio.TipoCuentaMP && c.VerCobros {
				out = append(out, c)
			}
		}
		return nil
	})
	return out, err
}

// ActualizarCobrosRecibidos consulta de inmediato todas las cuentas marcadas para monitoreo.
func (s *Servicio) ActualizarCobrosRecibidos(ctx context.Context) error {
	if s.pagosMP == nil {
		return dominio.ErrMPSinConexion
	}
	cuentas, err := s.cuentasMonitoreadas(ctx)
	if err != nil {
		return err
	}
	lim := s.limiteMP
	var fallos []error
	for _, c := range cuentas {
		ahora := s.ahora()
		if _, ok := lim.PuedeConsultar(c.ID, ahora); ok {
			s.muPollCobros.Lock()
			if s.ultimoPollCobros == nil {
				s.ultimoPollCobros = map[int64]time.Time{}
			}
			s.ultimoPollCobros[c.ID] = ahora
			s.muPollCobros.Unlock()
		}
		if err := s.ConsultarCobrosCuenta(ctx, c.ID); err != nil {
			fallos = append(fallos, fmt.Errorf("cuenta %d: %w", c.ID, err))
		}
	}
	return errors.Join(fallos...)
}

// SeguirCobrosRecibidos ejecuta una vuelta del poller periódico respetando intervalo_s y 429.
func (s *Servicio) SeguirCobrosRecibidos(ctx context.Context) error {
	if s.pagosMP == nil {
		return nil
	}
	cuentas, err := s.cuentasMonitoreadas(ctx)
	if err != nil {
		return err
	}
	if len(cuentas) == 0 {
		return nil
	}
	intervalo := time.Duration(s.configCobrosRecibidos().IntervaloS) * time.Second
	lim := s.limiteMP
	ahora := s.ahora()
	var fallos []error
	for _, c := range cuentas {
		s.muPollCobros.Lock()
		ultima := s.ultimoPollCobros[c.ID]
		s.muPollCobros.Unlock()
		if !ultima.IsZero() && ahora.Sub(ultima) < intervalo {
			continue
		}
		if _, ok := lim.PuedeConsultar(c.ID, ahora); !ok {
			continue
		}
		s.muPollCobros.Lock()
		if s.ultimoPollCobros == nil {
			s.ultimoPollCobros = map[int64]time.Time{}
		}
		s.ultimoPollCobros[c.ID] = ahora
		s.muPollCobros.Unlock()
		if err := s.ConsultarCobrosCuenta(ctx, c.ID); err != nil {
			fallos = append(fallos, fmt.Errorf("cuenta %d: %w", c.ID, err))
		}
	}
	return errors.Join(fallos...)
}

// CorrerPollerCobros corre vueltas periódicas de cobros recibidos hasta cancelar ctx,
// despertando de inmediato al habilitar ver_cobros en una cuenta.
func (s *Servicio) CorrerPollerCobros(ctx context.Context, ticks <-chan time.Time, alError func(error)) {
	for {
		if err := s.SeguirCobrosRecibidos(ctx); err != nil && ctx.Err() == nil && alError != nil {
			alError(err)
		}
		select {
		case <-ctx.Done():
			return
		case _, ok := <-ticks:
			if !ok {
				return
			}
		case <-s.despertarCobros:
		}
	}
}

type configCobrosJSON struct {
	IntervaloS *int `json:"intervalo_s"`
	// Opcionales: un archivo anterior no los tiene y vale el valor por defecto.
	MontoCercanoPB       *int64 `json:"monto_cercano_pb,omitempty"`
	MontoCercanoCentavos *int64 `json:"monto_cercano_centavos,omitempty"`
}

// CargarConfigCobrosRecibidos lee config/cobros_recibidos.json (sin archivo devuelve 30 s).
func CargarConfigCobrosRecibidos(ruta string) (dominio.ConfigCobrosRecibidos, error) {
	b, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return dominio.ConfigCobrosRecibidosPorDefecto(), nil
	}
	if err != nil {
		return dominio.ConfigCobrosRecibidos{}, fmt.Errorf("config cobros recibidos: %w", err)
	}
	c, err := DecodificarConfigCobrosRecibidos(b)
	if err != nil {
		return dominio.ConfigCobrosRecibidos{}, fmt.Errorf("config cobros recibidos %s: %w", ruta, err)
	}
	return c, nil
}

// DecodificarConfigCobrosRecibidos valida estrictamente cobros_recibidos.json.
func DecodificarConfigCobrosRecibidos(b []byte) (dominio.ConfigCobrosRecibidos, error) {
	var cj configCobrosJSON
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&cj); err != nil {
		return dominio.ConfigCobrosRecibidos{}, err
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return dominio.ConfigCobrosRecibidos{}, errors.New("hay datos después del objeto JSON")
	}
	if cj.IntervaloS == nil {
		return dominio.ConfigCobrosRecibidos{}, errors.New("falta intervalo_s")
	}
	c := dominio.ConfigCobrosRecibidosPorDefecto()
	c.IntervaloS = *cj.IntervaloS
	if cj.MontoCercanoPB != nil {
		c.MontoCercanoPB = *cj.MontoCercanoPB
	}
	if cj.MontoCercanoCentavos != nil {
		c.MontoCercanoCentavos = dinero.Centavos(*cj.MontoCercanoCentavos)
	}
	if err := dominio.ValidarConfigCobrosRecibidos(c); err != nil {
		return dominio.ConfigCobrosRecibidos{}, err
	}
	return c, nil
}

// SerializarConfigCobrosRecibidos serializa cobros_recibidos.json tras validar.
func SerializarConfigCobrosRecibidos(c dominio.ConfigCobrosRecibidos) ([]byte, error) {
	if err := dominio.ValidarConfigCobrosRecibidos(c); err != nil {
		return nil, err
	}
	b, err := json.MarshalIndent(configCobrosJSON{IntervaloS: &c.IntervaloS,
		MontoCercanoPB: &c.MontoCercanoPB, MontoCercanoCentavos: (*int64)(&c.MontoCercanoCentavos)}, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// retenerPorTicket deja a revisar, sin facturar, los cobros nuevos cuyo monto es el total de un ticket en espera o abierto
// en la caja creado antes del cobro: el cliente puede ser ese (RN-23, ADR 0113). Con la caja ya esperando esa transferencia
// no hace falta: la confirma ese cobro. Completa Tickets en nuevos para el aviso.
func (s *Servicio) retenerPorTicket(ctx context.Context, tx db.Ejecutor, cuentaID int64, nuevos []dominio.CobroRecibido, ahora time.Time) error {
	for i, c := range nuevos {
		if c.Estado != dominio.CobroRecibidoRecibido || c.PagoID != nil {
			continue
		}
		// Solo la ventana de RN-03: pasada esa, una espera de deuda abierta no le saca al cobro sus tickets (N-02).
		abierto, err := s.repo.CobroAbiertoPara(ctx, tx, cuentaID, c.Monto, c.FechaPago, s.ventanaVinculo.Antes, 0)
		if err != nil {
			return err
		}
		if abierto {
			continue
		}
		tickets, err := s.repo.TicketsSinCobrar(ctx, tx, c.Monto, dominio.DesdeTicket(time.Time{}, c.FechaPago, s.ventanaVinculo.TicketMax), c.FechaPago)
		if err != nil {
			return err
		}
		if len(tickets) == 0 {
			continue
		}
		if err := s.repo.RetenerPorTicket(ctx, tx, c.ID, tickets, ahora); err != nil {
			return err
		}
		nuevos[i].Estado, nuevos[i].Tickets = dominio.CobroRecibidoARevisar, tickets
		for _, t := range tickets {
			nuevos[i].RetenidoPor = append(nuevos[i].RetenidoPor, t.VentaID)
		}
	}
	return nil
}

// CobrosParaLaCaja son los cobros ya recibidos que la caja puede ofrecer como la transferencia de un ticket (ADR 0113).
func (s *Servicio) CobrosParaLaCaja(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, desde, hasta time.Time) ([]dominio.CobroRecibido, error) {
	return s.repo.CobrosParaLaCaja(ctx, q, cuentaID, monto, desde, hasta)
}

// CobroPorIDExterno lee el cobro recibido de un pago de Mercado Pago, para mostrar quién pagó y si ya se facturó.
func (s *Servicio) CobroPorIDExterno(ctx context.Context, idExterno string) (c dominio.CobroRecibido, ok bool, err error) {
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) (e error) {
		c, ok, e = s.repo.CobroPorIDExterno(ctx, q, idExterno)
		return e
	})
	return c, ok, err
}

// apartarDudosos deja a revisar, al llegar, los cobros nuevos que se facturarían solos pero pueden ser un pago ya anotado
// o el de una transferencia que la caja está esperando. No pide ninguna factura: eso lo hace el Cierre Z (ADR 0114).
func (s *Servicio) apartarDudosos(ctx context.Context, tx db.Ejecutor, cuentaID int64, nuevos []dominio.CobroRecibido, ahora time.Time) error {
	if s.pubFacturacion == nil {
		return nil
	}
	cuenta, ok, err := s.repo.ObtenerCuenta(ctx, tx, cuentaID)
	if err != nil || !ok || !cuenta.FacturarAutomatico || cuenta.FacturarDesde == nil {
		return err
	}
	cfg := configFacturacion(cuenta)
	pagos, err := s.repo.PagosTransferenciaManualPendientes(ctx, tx, cuentaID)
	if err != nil {
		return err
	}
	for i, c := range nuevos {
		if c.Estado != dominio.CobroRecibidoRecibido {
			continue
		}
		elegible, motivo := dominio.ElegibleRN23(c, cfg, 0, s.exigeTope, ahora)
		if !elegible && motivo != dominio.MotivoVencido {
			continue
		}
		// La PC estuvo apagada: la transferencia aparece después de que alguien la anotó a mano, y ese pago ya tiene su factura.
		// Con la caja esperando una transferencia igual, puede ser esa: su factura la pide ese cobro.
		abierto, err := s.repo.CobroAbiertoPara(ctx, tx, cuentaID, c.Monto, c.FechaPago, s.ventanaVinculo.Antes, dominio.TopeEsperaTransferenciaCC)
		if err != nil {
			return err
		}
		if abierto || slices.ContainsFunc(pagos, func(p dominio.PagoTransferenciaManual) bool { return p.EsCandidato(c, s.ventanaVinculo.Amplia()) }) {
			if err := s.repo.MarcarCobrosARevisar(ctx, tx, []int64{c.ID}); err != nil {
				return err
			}
			nuevos[i].Estado = dominio.CobroRecibidoARevisar
		}
	}
	return nil
}

// completarMotivos deriva por qué un cobro ARevisar no se facturó solo (RN-23): primero lo que hoy lo haría dudoso, después
// lo que se guardó al retenerlo y por último la configuración vigente (ADR 0047 y 0114).
func (s *Servicio) completarMotivos(ctx context.Context, q db.Ejecutor, cobros []dominio.CobroRecibido, cuentas []dominio.CuentaCobro) {
	var tope dinero.Centavos
	if p := s.topeCongelado(ctx, q); p != nil {
		tope = dinero.Centavos(*p)
	}
	cfgs := make(map[int64]dominio.ConfigFacturacionCuenta, len(cuentas))
	cuits := make(map[int64]string, len(cuentas))
	for _, c := range cuentas {
		cfgs[c.ID] = configFacturacion(c)
		cuits[c.ID] = c.CUIT
	}
	ahora := s.ahora()
	var datos datosDudas
	if slices.ContainsFunc(cobros, func(c dominio.CobroRecibido) bool { return c.Estado == dominio.CobroRecibidoARevisar }) {
		var err error
		if datos.fiados, err = s.repo.FiadosFacturadosSinPagar(ctx, q); err != nil {
			slog.WarnContext(ctx, "pagos: no se pudieron leer los fiados facturados", "error", err)
		}
		if datos.restaurada, datos.hayRestaurada, err = s.repo.UltimaRestauracion(ctx, q); err != nil {
			slog.WarnContext(ctx, "pagos: no se pudo leer la última recuperación", "error", err)
		}
	}
	for i, c := range cobros {
		if c.Estado != dominio.CobroRecibidoARevisar {
			continue
		}
		if c.MontoDevuelto > 0 {
			cobros[i].MotivoARevisar = dominio.MotivoDevuelto
			continue
		}
		if c.MotivoGuardado == dominio.MotivoNoFigura {
			cobros[i].MotivoARevisar = c.MotivoGuardado
			continue
		}
		if c.PagoID == nil {
			dudas, err := s.dudasDe(ctx, q, c, datos)
			if err != nil {
				slog.WarnContext(ctx, "pagos: no se pudo saber por qué un cobro está a revisar", "cobro_recibido_id", c.ID, "error", err)
			}
			var d duda
			if len(dudas) > 0 {
				d = dudas[0]
			}
			exacto := slices.ContainsFunc(d.anotados, func(a dominio.CandidatoPagoAnotado) bool { return a.Monto == c.Monto })
			switch {
			// Los tickets por los que se frenó se siguen mostrando aunque ya no estén.
			case len(c.RetenidoPor) > 0 && !exacto:
				cobros[i].MotivoARevisar = dominio.MotivoTicketEnEspera
				if t, err := s.repo.TicketsDelCobro(ctx, q, c.ID); err == nil {
					cobros[i].Tickets = t
				}
				continue
			case d.motivo == dominio.MotivoPagoAnotado:
				cobros[i].MotivoARevisar = d.motivo
				if p, err := s.repo.DatosPagoAnotado(ctx, q, d.anotados[0].PagoID); err == nil {
					cobros[i].PagoAnotado = &p
				}
				continue
			case d.motivo == dominio.MotivoFiadoFacturado:
				cobros[i].MotivoARevisar, cobros[i].Fiados = d.motivo, d.fiados
				continue
			case d.motivo == dominio.MotivoCobroAbierto || d.motivo == dominio.MotivoMontoDistintoVenta || d.motivo == dominio.MotivoRestaurado ||
				d.motivo == dominio.MotivoVentaSinSistema:
				cobros[i].MotivoARevisar, cobros[i].VentaSugerida = d.motivo, d.venta
				continue
			case c.MotivoGuardado != "":
				cobros[i].MotivoARevisar = c.MotivoGuardado
				if c.MotivoGuardado == dominio.MotivoFiadoFacturado {
					cobros[i].Fiados = dominio.FiadosQueCoinciden(c.Monto, datos.fiados)
				}
				continue
			}
		}
		_, cobros[i].MotivoARevisar = dominio.ElegibleRN23(c, cfgs[c.CuentaCobroID], tope, s.exigeTope, ahora)
		if cobros[i].MotivoARevisar == dominio.MotivoNinguno {
			// El worker también manda a ARevisar si el CUIT ya no habilita el rubro (AD-4).
			cfg, cuit := cfgs[c.CuentaCobroID], cuits[c.CuentaCobroID]
			if cfg.RubroID > 0 {
				if ok, err := s.repo.RubroHabilitado(ctx, q, cuit, cfg.RubroID); err == nil && !ok {
					cobros[i].MotivoARevisar = dominio.MotivoRubroNoHabilitado
				}
			}
		}
	}
}

// pagosAnotadosDe son los pagos anotados a mano que pueden ser el cobro (los mismos que avisa «Facturar», ADR 0111).
func (s *Servicio) pagosAnotadosDe(ctx context.Context, q db.Ejecutor, c dominio.CobroRecibido) ([]dominio.CandidatoPagoAnotado, error) {
	return s.repo.PagosAnotadosPosibles(ctx, q, dominio.BusquedaDe(c, s.ahora(), s.configCobrosRecibidos()))
}
