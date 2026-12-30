package servicio

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"sync"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

// «Esperar transferencia» en el cobro de cuenta (RF-08, RF-21, RN-03, ADR 0102). La espera se guarda; un poller busca
// en Mercado Pago (nunca dentro de una transacción) y el cajero confirma. No hay orden ni llamada que crear: es solo
// lectura, así que repetir la búsqueda nunca cobra dos veces.

// AccionCobroTransferenciaCC es confirmar el cobro de una deuda con la transferencia detectada (RN-21, sin PIN).
const AccionCobroTransferenciaCC = "COBRO_CC_TRANSFERENCIA"

// TransferenciasCC es lo que la espera necesita de pagos.
type TransferenciasCC interface {
	// Cuenta exige una cuenta de Mercado Pago conectada que admita transferencia.
	Cuenta(ctx context.Context, q db.Ejecutor, cuentaID int64) error
	// Buscar consulta Mercado Pago por el monto exacto dentro de la ventana. Sale a la red.
	Buscar(ctx context.Context, cuentaID int64, monto dinero.Centavos, desde, hasta time.Time) ([]dominio.TransferenciaCC, error)
	// Usada dice si ese pago externo ya está en el registro (RN-12).
	Usada(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error)
	// Parecidas lista los cobros por transferencia de esa cuenta y monto que pueden ser la misma plata (RN-03); con sinUnir,
	// solo los cargados a mano sin ID externo.
	Parecidas(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, desde time.Time, sinUnir bool) ([]dominio.TransferenciaParecida, error)
	// EsperaEleccion dice si ese pago externo es candidato de un pago a mano que espera que elija el Dueño (RN-23).
	EsperaEleccion(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error)
	// Anotar liga el pago con su cobro recibido, si Mercado Pago ya lo había informado (RN-23.3).
	Anotar(ctx context.Context, tx db.Ejecutor, pagoID int64) error
}

// CoordinadorMP comparte la espera ante 429 y el candado por cuenta con los otros pollers (ADR 0031).
type CoordinadorMP interface {
	LockCuenta(cuentaID int64) *sync.Mutex
	PuedeConsultar(cuentaID int64, ahora time.Time) (hasta time.Time, ok bool)
	Registrar429(cuentaID int64, ahora time.Time, retryAfter time.Duration) (hasta time.Time, cambio bool)
	RegistrarExito(cuentaID int64) (salio bool)
}

// ConfigTransferencia es la llave de la integración y la ventana de RN-03, leídas al momento. TicketMax es hasta cuándo
// atrás se busca un cobro igual (0 = 12 horas).
type ConfigTransferencia struct {
	Integrado      bool
	Antes, Despues time.Duration
	TicketMax      time.Duration
}

type transferencias struct {
	puerto TransferenciasCC
	coord  CoordinadorMP
	config func() ConfigTransferencia

	mu       sync.Mutex
	avisador AvisadorEsperas // nil = sin aviso

	avisos map[int64]string    // esperas cuya última búsqueda no salió bien
	ultima map[int64]time.Time // última búsqueda de cada espera
}

// ConTransferencias conecta «Esperar transferencia» del cobro de cuenta.
func (s *Servicio) ConTransferencias(p TransferenciasCC, c CoordinadorMP, config func() ConfigTransferencia) *Servicio {
	s.transf = &transferencias{puerto: p, coord: c, config: config, avisos: map[int64]string{}, ultima: map[int64]time.Time{}}
	return s
}

// AvisoEsperasCuenta es el evento de WebSocket: cambió lo que llegó para alguna espera. Va sin datos (ni cliente ni
// quién pagó); la pantalla relee EsperasCuenta.
const AvisoEsperasCuenta = "esperas_cuenta_cambio"

// AvisadorEsperas publica eventos en tiempo real por WebSocket.
type AvisadorEsperas interface {
	Publicar(tipo string, datos any) error
}

// ConAvisadorEsperas conecta el aviso de que llegó una transferencia. Va después de ConTransferencias.
func (s *Servicio) ConAvisadorEsperas(a AvisadorEsperas) *Servicio {
	if s.transf != nil {
		s.transf.avisador = a
	}
	return s
}

// Avisos de una espera.
const (
	AvisoSinConexion = "sin_conexion"
	AvisoLimite      = "limite"
)

// VistaEspera es la espera con lo que se sabe de su última búsqueda.
type VistaEspera struct {
	dominio.EsperaTransferencia
	Buscando bool
	Aviso    string
}

func (s *Servicio) vistaEspera(e dominio.EsperaTransferencia) VistaEspera {
	v := VistaEspera{EsperaTransferencia: e, Buscando: e.Buscando(s.reloj.Ahora())}
	if v.Buscando && s.transf != nil {
		s.transf.mu.Lock()
		v.Aviso = s.transf.avisos[e.ID]
		s.transf.mu.Unlock()
	}
	return v
}

// IniciarEsperaCC valida el cobro como si se anotara ahora (las validaciones fiscales van con el cliente presente) y
// deja la espera abierta. Repetir la clave devuelve la misma.
func (s *Servicio) IniciarEsperaCC(ctx context.Context, clienteID int64, p dominio.PedidoCobroCC) (VistaEspera, bool, error) {
	if clienteID <= 0 {
		return VistaEspera{}, false, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	if err := dominio.ValidarClaveSolicitud(p.ClaveSolicitud); err != nil {
		return VistaEspera{}, false, err
	}
	if p.ClaveSolicitud == nil {
		return VistaEspera{}, false, dominio.DatosInvalidos("Falta la clave de la solicitud.")
	}
	if s.transf == nil {
		return VistaEspera{}, false, dominio.ErrTransferenciaApagada
	}
	p.Medio, p.EfectivoRecibidoCentavos = "TRANSFERENCIA", nil
	var dispositivo *int64
	if d, ok := sesion.DispositivoDe(ctx); ok {
		dispositivo = &d.ID
	}
	if _, celular := celularDe(ctx); celular {
		p.Imprimir = false
	}
	var out dominio.EsperaTransferencia
	var repetida bool
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		previa, ok, err := s.repo.EsperaPorClave(ctx, tx, *p.ClaveSolicitud)
		if err != nil {
			return err
		}
		if ok {
			if previa.ClienteID != clienteID || previa.MontoCentavos != p.MontoCentavos ||
				p.CuentaCobroID == nil || previa.CuentaCobroID != *p.CuentaCobroID {
				return dominio.ErrClaveCobroRepetida
			}
			out, repetida = previa, true
			return nil
		}
		if _, usada, err := s.repo.CobroCCPorClave(ctx, tx, *p.ClaveSolicitud); err != nil {
			return err
		} else if usada {
			return dominio.ErrClaveCobroRepetida
		}
		if _, usada, err := s.repo.IntentoCCPorClave(ctx, tx, *p.ClaveSolicitud); err != nil {
			return err
		} else if usada {
			return dominio.ErrClaveCobroRepetida
		}
		cfg := s.transf.config()
		if !cfg.Integrado {
			return dominio.ErrTransferenciaApagada
		}
		if err := s.sinPagoSinAnotar(ctx, tx, clienteID); err != nil {
			return err
		}
		if err := s.sinCobroEsperando(ctx, tx, clienteID); err != nil {
			return err
		}
		ap, err := s.validarAperturaCC(ctx, tx, clienteID, p, func() error { return s.transf.puerto.Cuenta(ctx, tx, *p.CuentaCobroID) })
		if err != nil {
			return err
		}
		ahora := s.ahoraMs()
		if err := s.cerrarEsperaVencida(ctx, tx, clienteID, ahora); err != nil {
			return err
		}
		usuarioID, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		out = dominio.EsperaTransferencia{ClienteID: clienteID, CuentaCobroID: *p.CuentaCobroID, MontoCentavos: ap.val.MontoCentavos,
			Estado: dominio.EsperaAbierta, ClaveSolicitud: *p.ClaveSolicitud, Desde: ahora.Add(-cfg.Antes), VenceEn: ahora.Add(cfg.Despues),
			CreatedAt: ahora, Nota: ap.val.Nota, Receptor: ap.receptor, AFavor: p.AFavor, Imprimir: p.Imprimir,
			UsuarioID: operador.ID(ctx, usuarioID), DispositivoID: dispositivo}
		out.ID, err = s.repo.InsertarEspera(ctx, tx, out)
		return err
	})
	if err != nil {
		return VistaEspera{}, false, err
	}
	return s.vistaEspera(out), repetida, nil
}

// aperturaCC es un cobro de cuenta que espera el pago, ya validado con el cliente presente.
type aperturaCC struct {
	val      dominio.ResultadoValidacionCobroCC
	receptor *dominio.ReceptorCC
	tope     dinero.Centavos
}

// validarAperturaCC valida como si el cobro se anotara ahora: turno, cliente, deuda o saldo a favor, cuenta (cuentaMP mira la
// de Mercado Pago) y receptor. Al llegar el pago no se vuelve a validar.
func (s *Servicio) validarAperturaCC(ctx context.Context, tx db.Ejecutor, clienteID int64, p dominio.PedidoCobroCC, cuentaMP func() error) (aperturaCC, error) {
	var ap aperturaCC
	if _, err := s.ExigirTurnoAbierto(ctx, tx); err != nil {
		return ap, err
	}
	cli, err := s.repo.ObtenerClientePorID(ctx, tx, clienteID)
	if err != nil {
		return ap, err
	}
	if !cli.Activo {
		return ap, dominio.ErrClienteInactivo
	}
	if ap.val, err = dominio.ValidarCobroCC(cli.SaldoCentavos, p); err != nil {
		return ap, err
	}
	cuenta, hay, err := s.repo.CuentaCobroParaCC(ctx, tx, *p.CuentaCobroID)
	if err != nil {
		return ap, err
	}
	if !hay || !cuenta.Admite(ap.val.Medio) {
		return ap, dominio.DatosInvalidos("Elegí una cuenta de cobro válida.")
	}
	if err := cuentaMP(); err != nil {
		return ap, err
	}
	if !s.receptorCableado() {
		return ap, errSinReceptorCC
	}
	facturable, err := s.facturableDe(ctx, tx, clienteID, ap.val.MontoCentavos, true)
	if err != nil {
		return ap, err
	}
	ap.tope = s.topeReceptor()
	// El receptor se guarda siempre: al llegar el pago puede haber algo facturable que hoy no hay.
	ap.receptor, err = s.receptorDelCobro(ctx, tx, cli, max(facturable, 1), ap.tope, p.Receptor)
	if facturable <= 0 && errors.Is(err, dominio.ErrFaltaReceptor) {
		ap.receptor, err = s.receptorDeFicha(ctx, tx, cli)
	}
	return ap, err
}

// cerrarEsperaVencida cancela la espera de transferencia del cliente si ya no busca; si todavía busca, es ErrEsperaYaAbierta.
func (s *Servicio) cerrarEsperaVencida(ctx context.Context, tx db.Ejecutor, clienteID int64, ahora time.Time) error {
	abierta, hay, err := s.repo.UltimaEspera(ctx, tx, clienteID)
	if err != nil || !hay || abierta.Estado != dominio.EsperaAbierta {
		return err
	}
	if abierta.Buscando(ahora) {
		return dominio.ErrEsperaYaAbierta
	}
	// Vencida pero con una transferencia a la vista: la resuelve quien la inició.
	if len(abierta.Candidatas) > 0 && deOtroEquipo(ctx, abierta.DispositivoID) {
		return dominio.ErrCobroDeOtroEquipo
	}
	return s.repo.CancelarEsperas(ctx, tx, clienteID)
}

// EsperaDelCliente devuelve la última espera del cliente; false si nunca hubo.
func (s *Servicio) EsperaDelCliente(ctx context.Context, clienteID int64) (VistaEspera, bool, error) {
	var e dominio.EsperaTransferencia
	var hay bool
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		e, hay, err = s.repo.UltimaEspera(ctx, q, clienteID)
		return err
	})
	if err != nil || !hay {
		return VistaEspera{}, false, err
	}
	return s.vistaEspera(e), true, nil
}

// EsperasCuenta lista los cobros de cuenta que siguen esperando una transferencia, para avisar en la caja lo que llegó.
func (s *Servicio) EsperasCuenta(ctx context.Context) (out []dominio.EsperaDeCuenta, err error) {
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		out, err = s.esperasCuenta(ctx, q)
		return err
	})
	return out, err
}

func (s *Servicio) esperasCuenta(ctx context.Context, q db.Ejecutor) ([]dominio.EsperaDeCuenta, error) {
	if s.transf == nil {
		return nil, nil
	}
	abiertas, err := s.repo.EsperasAbiertas(ctx, q)
	if err != nil {
		return nil, err
	}
	var out []dominio.EsperaDeCuenta
	for _, e := range abiertas {
		cli, err := s.repo.ObtenerClientePorID(ctx, q, e.ClienteID)
		if err != nil {
			return nil, err
		}
		libres, err := s.sinUsar(ctx, q, e.Candidatas)
		if err != nil {
			return nil, err
		}
		out = append(out, dominio.EsperaDeCuenta{EsperaID: e.ID, ClienteID: e.ClienteID, ClienteNombre: cli.Nombre,
			MontoCentavos: e.MontoCentavos, Llego: len(libres) > 0})
	}
	return out, nil
}

// sinUsar deja las transferencias que todavía no están en el registro (RN-12).
func (s *Servicio) sinUsar(ctx context.Context, q db.Ejecutor, todas []dominio.TransferenciaCC) ([]dominio.TransferenciaCC, error) {
	var libres []dominio.TransferenciaCC
	for _, c := range todas {
		usada, err := s.transf.puerto.Usada(ctx, q, dominio.IDExternoMP(c.ID))
		if err != nil {
			return nil, err
		}
		if !usada {
			libres = append(libres, c)
		}
	}
	return libres, nil
}

func (s *Servicio) esperaDe(ctx context.Context, q db.Ejecutor, clienteID, esperaID int64) (dominio.EsperaTransferencia, error) {
	e, ok, err := s.repo.EsperaPorID(ctx, q, esperaID)
	if err != nil {
		return e, err
	}
	if !ok || e.ClienteID != clienteID {
		return e, dominio.ErrEsperaNoExiste
	}
	return e, nil
}

// CancelarEsperaCC deja de esperar. Repetirlo no cambia nada.
func (s *Servicio) CancelarEsperaCC(ctx context.Context, clienteID, esperaID int64) (VistaEspera, error) {
	var e dominio.EsperaTransferencia
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) (err error) {
		if e, err = s.esperaDe(ctx, tx, clienteID, esperaID); err != nil {
			return err
		}
		if deOtroEquipo(ctx, e.DispositivoID) {
			return dominio.ErrCobroDeOtroEquipo
		}
		switch e.Estado {
		case dominio.EsperaAprobada:
			return dominio.ErrEsperaCerrada
		case dominio.EsperaCancelada:
			return nil
		}
		e.Estado, e.Candidatas = dominio.EsperaCancelada, nil
		return s.repo.CancelarEsperas(ctx, tx, clienteID)
	})
	if err != nil {
		return VistaEspera{}, err
	}
	return s.vistaEspera(e), nil
}

// ConfirmarEsperaCC (CP-06) anota el cobro con la transferencia elegida, en una sola transacción y sin red. Repetirlo
// devuelve el mismo cobro. Si hay un cobro igual, primero se pregunta (RN-03); si la transferencia es de las que el Dueño
// tiene que elegir para otro pago, además pide su PIN (RN-23).
func (s *Servicio) ConfirmarEsperaCC(ctx context.Context, clienteID, esperaID int64, p dominio.PedidoConfirmarEspera) (dominio.ResultadoCobroCC, error) {
	if s.transf == nil {
		return dominio.ResultadoCobroCC{}, dominio.ErrTransferenciaApagada
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return dominio.ResultadoCobroCC{}, ErrSinDispositivo
	}
	pagoMP := p.PagoMP
	duenoID, err := s.autorizarSiEsDeOtro(ctx, clienteID, esperaID, p)
	if err != nil {
		return dominio.ResultadoCobroCC{}, err
	}
	idExterno := dominio.IDExternoMP(pagoMP)
	var out dominio.ResultadoCobroCC
	var yaUsada bool
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) (err error) {
		yaUsada = false
		e, err := s.esperaDe(ctx, tx, clienteID, esperaID)
		if err != nil {
			return err
		}
		if deOtroEquipo(ctx, e.DispositivoID) {
			return dominio.ErrCobroDeOtroEquipo
		}
		if e.Estado == dominio.EsperaAprobada {
			previo, ok, err := s.repo.CobroCCPorPago(ctx, tx, *e.PagoID)
			if err != nil {
				return err
			}
			if !ok || previo.Pago.IDExterno == nil || *previo.Pago.IDExterno != idExterno {
				return dominio.ErrEsperaCerrada
			}
			if previo.Factura, err = s.facturaDe(ctx, tx, previo.Pago.ID, previo.FacturableCentavos); err != nil {
				return err
			}
			previo.Cliente, err = s.clienteConAntiguedad(ctx, tx, clienteID)
			previo.Repetido = true
			out = previo
			return err
		}
		if e.Estado != dominio.EsperaAbierta {
			return dominio.ErrEsperaCerrada
		}
		if err := s.sinPagoSinAnotar(ctx, tx, clienteID); err != nil {
			return err
		}
		i := slices.IndexFunc(e.Candidatas, func(c dominio.TransferenciaCC) bool { return c.ID == pagoMP })
		if i < 0 {
			return dominio.ErrTransferenciaNoOfrecida
		}
		usada, err := s.transf.puerto.Usada(ctx, tx, idExterno)
		if err != nil {
			return err
		}
		if usada {
			yaUsada = true
			return s.repo.GuardarCandidatas(ctx, tx, e.ID, slices.Delete(e.Candidatas, i, i+1))
		}
		// Se vuelve a mirar al escribir: otro pago puede haberse anotado mientras tanto.
		parecidas, deOtro, err := s.dudasDeEspera(ctx, tx, e, e.Candidatas[i], p.TransferenciasVistas)
		if err != nil {
			return err
		}
		if deOtro && duenoID == nil {
			return dominio.PINRequerido(errPINTransferenciaDeOtro)
		}
		cuenta := e.CuentaCobroID
		out, err = s.cobrarEnTx(ctx, tx, clienteID, dominio.PedidoCobroCC{
			MontoCentavos: e.MontoCentavos, Medio: "TRANSFERENCIA", CuentaCobroID: &cuenta, Nota: e.Nota, Receptor: e.Receptor,
			AFavor: e.AFavor, Imprimir: e.Imprimir, ClaveSolicitud: &e.ClaveSolicitud,
		}, nil, &cobroIntegrado{idExterno: idExterno, comision: e.Candidatas[i].ComisionCentavos,
			accion: AccionCobroTransferenciaCC})
		if err != nil {
			return err
		}
		if out.Repetido {
			return dominio.ErrClaveCobroRepetida // la clave ya la usó otro cobro: no se aprueba la espera
		}
		if err := s.auditarOtra(ctx, tx, out.Movimiento, out.Pago.ID, disp.ID, parecidas, duenoID); err != nil {
			return err
		}
		return s.repo.AprobarEspera(ctx, tx, e.ID, out.Pago.ID)
	})
	if err != nil {
		return dominio.ResultadoCobroCC{}, err
	}
	if yaUsada {
		return dominio.ResultadoCobroCC{}, dominio.ErrTransferenciaUsada
	}
	return out, nil
}

// anotarTransferencia liga el cobro con su cobro recibido antes de pedir la factura (RN-04). Si falla, se deshace solo
// el vínculo y queda auditado: la plata ya entró.
func (s *Servicio) anotarTransferencia(ctx context.Context, tx db.Ejecutor, pagoID, usuarioID, dispositivoID int64) error {
	err := db.EnSavepoint(ctx, tx, "vinculo_cc", func() error { return s.transf.puerto.Anotar(ctx, tx, pagoID) })
	if err == nil || errors.Is(err, db.ErrSavepointRoto) {
		return err
	}
	slog.WarnContext(ctx, "no se pudo vincular el cobro recibido con el cobro de deuda; el cobro queda registrado",
		"pago_id", pagoID, "error", err)
	entID := pagoID
	_, err = s.aud.Registrar(ctx, tx, auditoriaVinculo(usuarioID, dispositivoID, &entID, pagoID))
	return err
}

// RevisarEsperaCC busca ahora, aunque la ventana haya pasado, y devuelve la espera. Mira desde que se abrió la espera hasta
// este momento, con tope (ADR 0102).
func (s *Servicio) RevisarEsperaCC(ctx context.Context, clienteID, esperaID int64) (VistaEspera, error) {
	if s.transf == nil {
		return VistaEspera{}, dominio.ErrTransferenciaApagada
	}
	var e dominio.EsperaTransferencia
	leer := func() error {
		return s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
			e, err = s.esperaDe(ctx, q, clienteID, esperaID)
			return err
		})
	}
	if err := leer(); err != nil {
		return VistaEspera{}, err
	}
	if deOtroEquipo(ctx, e.DispositivoID) {
		return VistaEspera{}, dominio.ErrCobroDeOtroEquipo
	}
	if e.Estado != dominio.EsperaAbierta {
		return VistaEspera{}, dominio.ErrEsperaCerrada
	}
	if err := s.buscarEspera(ctx, e, e.HastaBuscarDeNuevo(s.reloj.Ahora())); err != nil {
		return VistaEspera{}, err
	}
	if err := leer(); err != nil {
		return VistaEspera{}, err
	}
	return s.vistaEspera(e), nil
}

// VueltaTransferencias es un paso del poller: a lo sumo una búsqueda por cuenta, de la espera que hace más que no se
// consulta. Sin esperas abiertas no sale a la red.
func (s *Servicio) VueltaTransferencias(ctx context.Context) error {
	if s.transf == nil {
		return nil
	}
	var abiertas []dominio.EsperaTransferencia
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		abiertas, err = s.repo.EsperasEnBusqueda(ctx, q, s.reloj.Ahora().Add(-dominio.MargenIndexadoTransferencia))
		return err
	})
	if err != nil {
		return err
	}
	porCuenta := map[int64]dominio.EsperaTransferencia{}
	s.transf.mu.Lock()
	for _, e := range abiertas {
		if otra, ok := porCuenta[e.CuentaCobroID]; !ok || s.transf.ultima[e.ID].Before(s.transf.ultima[otra.ID]) {
			porCuenta[e.CuentaCobroID] = e
		}
	}
	s.transf.mu.Unlock()
	var errs []error
	for _, e := range porCuenta {
		errs = append(errs, s.buscarEspera(ctx, e, e.VenceEn))
	}
	return errors.Join(errs...)
}

// buscarEspera consulta Mercado Pago una vez, de e.Desde a hasta, y guarda las candidatas que no estén usadas. Nunca confirma (CP-06).
func (s *Servicio) buscarEspera(ctx context.Context, e dominio.EsperaTransferencia, hasta time.Time) error {
	t := s.transf
	ahora := s.reloj.Ahora()
	if _, ok := t.coord.PuedeConsultar(e.CuentaCobroID, ahora); !ok {
		t.avisar(e.ID, AvisoLimite)
		return nil
	}
	candado := t.coord.LockCuenta(e.CuentaCobroID)
	if !candado.TryLock() {
		return nil // otro poller está consultando esa cuenta: a la próxima
	}
	defer candado.Unlock()
	t.mu.Lock()
	t.ultima[e.ID] = ahora
	t.mu.Unlock()
	encontradas, err := t.puerto.Buscar(ctx, e.CuentaCobroID, e.MontoCentavos, e.Desde, hasta)
	if err != nil {
		if limite, ok := errors.AsType[*dominio.EsperaMP](err); ok {
			t.coord.Registrar429(e.CuentaCobroID, s.reloj.Ahora(), limite.Espera)
			t.avisar(e.ID, AvisoLimite)
			return nil
		}
		if _, ok := errors.AsType[*dominio.Error](err); ok {
			t.avisar(e.ID, AvisoSinConexion)
			return nil
		}
		return err
	}
	t.coord.RegistrarExito(e.CuentaCobroID)
	t.avisar(e.ID, "")
	cambio := false
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		cambio = false
		actual, ok, err := s.repo.EsperaPorID(ctx, tx, e.ID)
		if err != nil || !ok || actual.Estado != dominio.EsperaAbierta {
			return err
		}
		// Lo que encontró «Buscar de nuevo» más allá de esta ventana se conserva: esta búsqueda no lo miró.
		todas := append(slices.DeleteFunc(slices.Clone(actual.Candidatas),
			func(c dominio.TransferenciaCC) bool { return !c.Creado.After(hasta) }), encontradas...)
		libres, err := s.sinUsar(ctx, tx, todas)
		if err != nil {
			return err
		}
		if slices.EqualFunc(actual.Candidatas, libres, func(a, b dominio.TransferenciaCC) bool { return a.ID == b.ID }) {
			return nil
		}
		cambio = true
		return s.repo.GuardarCandidatas(ctx, tx, e.ID, libres)
	})
	if err == nil && cambio && t.avisador != nil {
		_ = t.avisador.Publicar(AvisoEsperasCuenta, struct{}{}) // si no llega, la caja lo relee al reconectar
	}
	return err
}

func (t *transferencias) avisar(id int64, aviso string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if aviso == "" {
		delete(t.avisos, id)
		return
	}
	t.avisos[id] = aviso
}
