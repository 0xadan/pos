// Package servicio implementa los casos de uso del módulo pagos: CRUD de CUITs
// de monotributo y cuentas de cobro con verificación de PIN y auditoría
// CONFIGURACION_CAMBIADA (RN-21), y consultas/terminal para la caja (RF-07,
// RF-53, RNF-08).
package servicio

import (
	"context"
	"errors"
	"pos/backend/internal/shared/operador"
	"reflect"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cuit"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
)

const (
	entidadCuit   = "cuit_monotributo"
	entidadCuenta = "cuenta_cobro"
)

// ErrSinDispositivo indica que el contexto no pasó por el middleware de sesión.
var ErrSinDispositivo = errors.New("pagos: pedido sin dispositivo de sesión")

// Acciones devuelve el catálogo de acciones de auditoría propias del módulo.
func Acciones() []string {
	return []string{auditoria.AccionConfiguracionCambiada, AccionFacturacionCobrosCambiada, AccionCobroFacturadoManual, AccionCobroNoEsVenta, AccionTransferenciaElegida, AccionCuentaConectada}
}

// VerificadorPIN valida el PIN del Dueño fuera de una transacción (RN-21).
type VerificadorPIN interface {
	VerificarDueno(ctx context.Context, accion string, operadorID, dispositivoID int64, pin registro.Secreto) (int64, error)
	// DuenoVerificado: el Dueño entró con su PIN en este dispositivo (RF-32).
	DuenoVerificado(ctx context.Context) bool
}

// Repositorio persiste CUITs de monotributo y cuentas de cobro.
type Repositorio interface {
	DuenoConPIN(ctx context.Context, q db.Ejecutor) (int64, error)
	ListarCuits(ctx context.Context, q db.Ejecutor, incluirBajas bool) ([]dominio.CuitMonotributo, error)
	ObtenerCuit(ctx context.Context, q db.Ejecutor, cuit string) (dominio.CuitMonotributo, bool, error)
	InsertarCuit(ctx context.Context, tx db.Ejecutor, d dominio.DatosCuitMonotributo, ahora time.Time) (dominio.CuitMonotributo, error)
	ActualizarCuit(ctx context.Context, tx db.Ejecutor, cuit, razonSocial string, ahora time.Time) (dominio.CuitMonotributo, error)
	CambiarEstadoCuit(ctx context.Context, tx db.Ejecutor, cuit string, activo bool, ahora time.Time) (dominio.CuitMonotributo, error)

	ListarCuentas(ctx context.Context, q db.Ejecutor, incluirBajas bool, medio string) ([]dominio.CuentaCobro, error)
	ObtenerCuenta(ctx context.Context, q db.Ejecutor, id int64) (dominio.CuentaCobro, bool, error)
	InsertarCuenta(ctx context.Context, tx db.Ejecutor, d dominio.DatosCuentaCobro, ahora time.Time) (dominio.CuentaCobro, error)
	CuentaTienePagos(ctx context.Context, q db.Ejecutor, id int64) (bool, error)
	ActualizarCuenta(ctx context.Context, tx db.Ejecutor, id int64, d dominio.DatosCuentaCobro, ahora time.Time) (dominio.CuentaCobro, error)
	CambiarEstadoCuenta(ctx context.Context, tx db.Ejecutor, id int64, activo bool, ahora time.Time) (dominio.CuentaCobro, error)

	ConectarMP(ctx context.Context, tx db.Ejecutor, id int64, d dominio.DatosCuentaCobro, token registro.Secreto, ahora time.Time) (dominio.CuentaCobro, error)
	LeerTokenMP(ctx context.Context, q db.Ejecutor, id int64) (registro.Secreto, error)
	GuardarCajaMP(ctx context.Context, tx db.Ejecutor, id int64, sucursal, caja *string, ahora time.Time) (dominio.CuentaCobro, error)
	GuardarTerminalMP(ctx context.Context, tx db.Ejecutor, id int64, terminalID *string, ahora time.Time) (dominio.CuentaCobro, error)
	QuitarMP(ctx context.Context, tx db.Ejecutor, id int64, ahora time.Time) (dominio.CuentaCobro, error)
	// AnotarConexionMP guarda lo último que Mercado Pago dijo del token (estado "ok" o "rechazada").
	AnotarConexionMP(ctx context.Context, q db.Ejecutor, id int64, estado, cuit string, ahora time.Time) error

	InsertarIntento(ctx context.Context, tx db.Ejecutor, i dominio.IntentoCobro) (dominio.IntentoCobro, error)
	IntentosAbiertos(ctx context.Context, q db.Ejecutor) ([]dominio.IntentoCobro, error)
	IntentoPorID(ctx context.Context, q db.Ejecutor, id int64) (dominio.IntentoCobro, bool, error)
	IntentoPorPagoExterno(ctx context.Context, q db.Ejecutor, idExterno string) (dominio.IntentoCobro, bool, error)
	UltimoIntento(ctx context.Context, q db.Ejecutor, ventaID int64) (dominio.IntentoCobro, bool, error)
	IntentosConAviso(ctx context.Context, q db.Ejecutor) ([]dominio.IntentoCobro, error)
	MarcarAvisoVisto(ctx context.Context, tx db.Ejecutor, id int64, en time.Time) error
	CambiarIntento(ctx context.Context, tx db.Ejecutor, id int64, desde, hacia dominio.EstadoIntento, ordenID, respuesta string) error
	CuentaTieneIntentoAbierto(ctx context.Context, q db.Ejecutor, cuentaID int64) (bool, error)
	CuentaTieneTardioPendiente(ctx context.Context, q db.Ejecutor, cuentaID int64) (bool, error)
	PagoExternoUsado(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error)
	TransferenciasParecidas(ctx context.Context, q db.Ejecutor, b dominio.BusquedaParecidas) ([]dominio.TransferenciaParecida, error)
	VentaDePagoExterno(ctx context.Context, q db.Ejecutor, idExterno string) (int64, bool, error)
	VincularPagoManual(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, medio string, monto dinero.Centavos, idExterno string) (bool, error)
	IntentosDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.IntentoCobro, error)
	InicioCobroVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (time.Time, bool, error)
	AplicarVinculos(ctx context.Context, tx db.Ejecutor, cuentaID int64, v dominio.VentanaVinculo) (dominio.ResultadoVinculo, error)
	VincularTransferenciaManual(ctx context.Context, tx db.Ejecutor, pagoID int64, v dominio.VentanaVinculo) (dominio.ResultadoVinculo, error)
	AnotarCobroRecibidoIntegrado(ctx context.Context, tx db.Ejecutor, pagoID int64) (bool, error)
	// Ventas sin sistema (RN-28): VentaSinSistemaPara dice si facturar solo un cobro puede repetir la factura de una de ellas.
	RetenerPago(ctx context.Context, tx db.Ejecutor, pagoID int64, ahora time.Time) error
	CandidatosSinSistema(ctx context.Context, q db.Ejecutor, p dominio.PagoTransferenciaManual, v dominio.VentanaVinculo) ([]dominio.CobroRecibido, error)
	// CobroSeguroSinSistema: el cobro al que se uniría sola la venta, 0 si ninguno. MarcarNoSeUneSolo la saca de esa unión.
	CobroSeguroSinSistema(ctx context.Context, q db.Ejecutor, p dominio.PagoTransferenciaManual, lote []string, v dominio.VentanaVinculo) (int64, error)
	MarcarNoSeUneSolo(ctx context.Context, tx db.Ejecutor, pagoID int64, motivo string, ahora time.Time) error
	EstadosSinSistema(ctx context.Context, q db.Ejecutor, ventas []int64) (unidas, esperando map[int64]bool, err error)
	VentaSinSistemaPara(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, fecha time.Time) (bool, error)
	VincularCobroRecibido(ctx context.Context, tx db.Ejecutor, pagoID, cobroID int64, idExterno string) error
	TransferenciasAElegir(ctx context.Context, q db.Ejecutor, v dominio.VentanaVinculo) ([]dominio.TransferenciaAElegir, error)
	// CobroAbiertoPara dice si la caja espera una transferencia que puede ser esta (venta o cuenta corriente).
	// Con topeEspera > 0, una espera de cuenta corriente cuenta hasta ese tiempo después de abrirla (N-02).
	CobroAbiertoPara(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, fecha time.Time, antes, topeEspera time.Duration) (bool, error)
	PagosTransferenciaManualPendientes(ctx context.Context, q db.Ejecutor, cuentaID int64) ([]dominio.PagoTransferenciaManual, error)
	DatosPagoAnotado(ctx context.Context, q db.Ejecutor, pagoID int64) (dominio.PagoAnotado, error)
	PagoPorElegir(ctx context.Context, q db.Ejecutor, pagoID int64, v dominio.VentanaVinculo) (bool, error)
	PagosAnotadosPosibles(ctx context.Context, q db.Ejecutor, b dominio.BusquedaPagoAnotado) ([]dominio.CandidatoPagoAnotado, error)
	// FiadosFacturadosSinPagar: los fiados con factura que no se terminaron de pagar, de todos los clientes.
	FiadosFacturadosSinPagar(ctx context.Context, q db.Ejecutor) ([]dominio.FiadoFacturado, error)
	VentaConOtroMonto(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, desde, hasta time.Time) (bool, *int64, error)
	UltimaRestauracion(ctx context.Context, q db.Ejecutor) (time.Time, bool, error)
	MarcarCobrosARevisar(ctx context.Context, tx db.Ejecutor, ids []int64) error
	Retener(ctx context.Context, tx db.Ejecutor, id int64, motivo dominio.MotivoARevisar, ahora time.Time) error
	AnotarDevolucion(ctx context.Context, tx db.Ejecutor, id int64, devuelto dinero.Centavos, ahora time.Time) error
	FacturasPedidas(ctx context.Context, q db.Ejecutor) (map[int64]bool, error)
	TicketsSinCobrar(ctx context.Context, q db.Ejecutor, monto dinero.Centavos, desde, antesDe time.Time) ([]dominio.TicketEsperando, error)
	RetenerPorTicket(ctx context.Context, tx db.Ejecutor, cobroID int64, tickets []dominio.TicketEsperando, ahora time.Time) error
	TicketsPorCobrar(ctx context.Context, q db.Ejecutor, monto dinero.Centavos, antesDe time.Time) ([]dominio.TicketEsperando, error)
	TicketsDelCobro(ctx context.Context, q db.Ejecutor, cobroID int64) ([]dominio.TicketEsperando, error)
	CobrosParaLaCaja(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, desde, hasta time.Time) ([]dominio.CobroRecibido, error)
	CobroPorIDExterno(ctx context.Context, q db.Ejecutor, idExterno string) (dominio.CobroRecibido, bool, error)
	MarcarSinCobro(ctx context.Context, tx db.Ejecutor, pagoID int64, ahora time.Time) error

	InsertarCobroRecibido(ctx context.Context, tx db.Ejecutor, c dominio.CobroRecibido) (dominio.CobroRecibido, bool, error)
	ListarCobrosRecibidos(ctx context.Context, q db.Ejecutor, cuentaID int64, estado dominio.EstadoCobroRecibido, limite int) ([]dominio.CobroRecibido, error)
	ListarPendientesAntesDe(ctx context.Context, q db.Ejecutor, cuentaID int64, ultimo dominio.CobroRecibido) ([]dominio.CobroRecibido, error)
	// ListarARevisarSueltos: los «A revisar» sin venta, de cualquier día.
	ListarARevisarSueltos(ctx context.Context, q db.Ejecutor) ([]dominio.CobroRecibido, error)
	// ListarRecibidosSinFactura: los Recibido sueltos y sin factura; con cuentas (no nil), solo de esas y desde esa fecha.
	ListarRecibidosSinFactura(ctx context.Context, q db.Ejecutor, cuentas []int64, desde time.Time) ([]dominio.CobroRecibido, error)
	// ListarCobrosEntre: los pagados en [desde, hasta), del más nuevo al más viejo.
	ListarCobrosEntre(ctx context.Context, q db.Ejecutor, desde, hasta time.Time, limite int) ([]dominio.CobroRecibido, error)
	PagoDeIntentoCaja(ctx context.Context, q db.Ejecutor, externalRef, orderID string) (bool, error)
	GuardarConsultaCobros(ctx context.Context, tx db.Ejecutor, cuentaID int64, estado dominio.EstadoConsultaCobros, leidoHasta, intentoEn time.Time) error
	ListarEstadosConsultaCobros(ctx context.Context, q db.Ejecutor) ([]dominio.EstadoConsultaCuenta, error)
	ConfigurarCobrosCuenta(ctx context.Context, tx db.Ejecutor, id int64, verCobros, sonidoCobros bool, ahora time.Time) (dominio.CuentaCobro, error)

	ObtenerCobroRecibido(ctx context.Context, q db.Ejecutor, id int64) (dominio.CobroRecibido, bool, error)
	CambiarEstadoCobro(ctx context.Context, tx db.Ejecutor, id int64, desde, hacia dominio.EstadoCobroRecibido) (bool, error)
	ConfigurarFacturacionCuenta(ctx context.Context, tx db.Ejecutor, id int64, activo bool, desde *time.Time, rubroID *int64, ahora time.Time) (dominio.CuentaCobro, error)
	RubroHabilitado(ctx context.Context, q db.Ejecutor, cuit string, rubroID int64) (bool, error)
	RubroExiste(ctx context.Context, q db.Ejecutor, rubroID int64) (bool, error)

	InsertarComision(ctx context.Context, tx db.Ejecutor, cuentaID int64, d dominio.DatosComision, vigenteDesde time.Time, usuarioID int64, ahora time.Time) (dominio.ComisionCobro, error)
	ListarComisiones(ctx context.Context, q db.Ejecutor, cuentaID int64) ([]dominio.ComisionCobro, error)

	// IntentoDeOrden: la orden de la caja de un pago y su medio; id 0 = no es de una venta (la de un cobro de cuenta trae solo el medio).
	IntentoDeOrden(ctx context.Context, q db.Ejecutor, externalRef, orderID string) (int64, string, error)
	ComisionInformadaExiste(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error)
	InsertarComisionInformada(ctx context.Context, tx db.Ejecutor, c dominio.ComisionInformada, ahora time.Time) error
	ListarComisionesInformadas(ctx context.Context, q db.Ejecutor, cuentaID int64, desde time.Time) ([]dominio.ComisionInformada, error)
}

// Servicio orquesta los casos de uso de pagos.
type Servicio struct {
	base             *db.Base
	repo             Repositorio
	pin              VerificadorPIN
	reloj            reloj.Reloj
	aud              *auditoria.Servicio
	terminal         dominio.TerminalTarjeta
	point            dominio.TerminalTarjeta
	mp               dominio.CuentasMP
	alReconectarMP   func(cuentaID int64)
	ordenes          dominio.OrdenesMP
	pagosMP          dominio.PagosMP
	avisadorCobros   AvisadorCobros
	limiteMP         *ControlLimiteMP
	configCobros     func() dominio.ConfigCobrosRecibidos
	cfgInformada     dominio.ConfigComisionInformada // RN-26
	ventanaVinculo   dominio.VentanaVinculo
	despertarCobros  chan struct{}
	muPollCobros     sync.Mutex
	ultimoPollCobros map[int64]time.Time
	pubFacturacion   PublicadorEventos
	proyectarTope    func(ctx context.Context, extra map[string]dinero.Centavos) ([]dominio.AvisoTope, error)
	topeFacturacion  func(ctx context.Context, q db.Ejecutor) (dinero.Centavos, error)
	exigeTope        dominio.ReglaTope // RN-09 (fiscal/dominio.ExigeIdentificacion); nil con tope > 0 = sobre el tope

	alCambiarComisiones AlCambiarComisiones // RN-31: las ofertas por categoría

	muConexion sync.Mutex
	conexion   map[int64]conexionAnotada // lo último guardado por cuenta, para no escribir en cada consulta
}

// Nuevo arma el servicio de pagos.
func Nuevo(b *db.Base, repo Repositorio, pin VerificadorPIN, r reloj.Reloj, aud *auditoria.Servicio) *Servicio {
	return &Servicio{
		base:             b,
		repo:             repo,
		pin:              pin,
		reloj:            r,
		aud:              aud,
		limiteMP:         NuevoControlLimiteMP(),
		cfgInformada:     dominio.ConfigComisionInformadaPorDefecto(),
		despertarCobros:  make(chan struct{}, 1),
		ultimoPollCobros: map[int64]time.Time{},
		conexion:         map[int64]conexionAnotada{},
	}
}

// ConTerminal configura la terminal de tarjeta (Manual en PC-1, Falsa en dev/tests).
func (s *Servicio) ConTerminal(t dominio.TerminalTarjeta) *Servicio {
	s.terminal = t
	return s
}

// ConPoint configura la terminal Mercado Pago Point (RF-53).
func (s *Servicio) ConPoint(t dominio.TerminalTarjeta) *Servicio {
	s.point = t
	return s
}

func (s *Servicio) ahora() time.Time {
	return s.reloj.Ahora().UTC().Truncate(time.Millisecond)
}

func (s *Servicio) verificarPIN(ctx context.Context, pin registro.Secreto, mensajeRequerido string) (sesion.Dispositivo, int64, int64, error) {
	return s.verificarPINPara(ctx, auditoria.AccionConfiguracionCambiada, pin, mensajeRequerido)
}

// verificarPINPara es verificarPIN anotando en un PIN rechazado la acción que se quería hacer.
func (s *Servicio) verificarPINPara(ctx context.Context, accion string, pin registro.Secreto, mensajeRequerido string) (sesion.Dispositivo, int64, int64, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return sesion.Dispositivo{}, 0, 0, ErrSinDispositivo
	}
	var operadorID int64
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		operadorID, err = s.repo.DuenoConPIN(ctx, q)
		return err
	}); err != nil {
		return sesion.Dispositivo{}, 0, 0, err
	}
	operadorID = operador.ID(ctx, operadorID)
	if strings.TrimSpace(string(pin)) == "" && !(s.pin != nil && s.pin.DuenoVerificado(ctx)) {
		return sesion.Dispositivo{}, 0, 0, dominio.PINRequerido(mensajeRequerido)
	}
	if s.pin == nil {
		return sesion.Dispositivo{}, 0, 0, &dominio.Error{Codigo: dominio.CodigoFaltaDueno, Mensaje: "Falta configurar el PIN del Dueño."}
	}
	duenoID, err := s.pin.VerificarDueno(ctx, accion, operadorID, disp.ID, pin)
	if err != nil {
		return sesion.Dispositivo{}, 0, 0, err
	}
	return disp, operadorID, duenoID, nil
}

// ListarCuits devuelve los CUITs de monotributo (activos, o todos si incluirBajas).
func (s *Servicio) ListarCuits(ctx context.Context, incluirBajas bool) ([]dominio.CuitMonotributo, error) {
	var lista []dominio.CuitMonotributo
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		lista, err = s.repo.ListarCuits(ctx, q, incluirBajas)
		return err
	})
	return lista, err
}

// CrearCuit da de alta un CUIT de monotributo tras validar PIN del Dueño (RF-07, RN-21).
func (s *Servicio) CrearCuit(ctx context.Context, d dominio.DatosCuitMonotributo, pin registro.Secreto) (dominio.CuitMonotributo, error) {
	limpio, err := dominio.ValidarCuitMonotributo(d)
	if err != nil {
		return dominio.CuitMonotributo{}, err
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, ok, err := s.repo.ObtenerCuit(ctx, q, limpio.CUIT); err != nil {
			return err
		} else if ok {
			return dominio.ErrCuitRepetido
		}
		return nil
	}); err != nil {
		return dominio.CuitMonotributo{}, err
	}

	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, "Ingresá el PIN del Dueño para agregar un CUIT.")
	if err != nil {
		return dominio.CuitMonotributo{}, err
	}

	var creado dominio.CuitMonotributo
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		creado, err = s.repo.InsertarCuit(ctx, tx, limpio, s.ahora())
		if err != nil {
			return err
		}
		aut := duenoID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operadorID,
			AutorizadoPor: &aut,
			DispositivoID: disp.ID,
			Accion:        auditoria.AccionConfiguracionCambiada,
			Entidad:       entidadCuit,
			EntidadID:     nil,
			Detalle: map[string]any{
				"cuit":         creado.CUIT,
				"razon_social": creado.RazonSocial,
				"accion":       "alta",
			},
		})
		return err
	})
	return creado, err
}

// ModificarCuit actualiza la razón social de un CUIT tras validar PIN (RF-07, RN-21).
func (s *Servicio) ModificarCuit(ctx context.Context, rawCuit, razonSocial string, pin registro.Secreto) (dominio.CuitMonotributo, error) {
	limpio, err := dominio.ValidarCuitMonotributo(dominio.DatosCuitMonotributo{
		CUIT:        rawCuit,
		RazonSocial: razonSocial,
	})
	if err != nil {
		return dominio.CuitMonotributo{}, err
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, ok, err := s.repo.ObtenerCuit(ctx, q, limpio.CUIT); err != nil {
			return err
		} else if !ok {
			return dominio.ErrCuitNoExiste
		}
		return nil
	}); err != nil {
		return dominio.CuitMonotributo{}, err
	}

	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, "Ingresá el PIN del Dueño para modificar el CUIT.")
	if err != nil {
		return dominio.CuitMonotributo{}, err
	}

	var mod dominio.CuitMonotributo
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		mod, err = s.repo.ActualizarCuit(ctx, tx, limpio.CUIT, limpio.RazonSocial, s.ahora())
		if err != nil {
			return err
		}
		aut := duenoID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operadorID,
			AutorizadoPor: &aut,
			DispositivoID: disp.ID,
			Accion:        auditoria.AccionConfiguracionCambiada,
			Entidad:       entidadCuit,
			EntidadID:     nil,
			Detalle: map[string]any{
				"cuit":         mod.CUIT,
				"razon_social": mod.RazonSocial,
				"accion":       "modificacion",
			},
		})
		return err
	})
	return mod, err
}

// BajaCuit da de baja lógica un CUIT sin cuentas activas tras validar PIN (RN-21).
func (s *Servicio) BajaCuit(ctx context.Context, rawCuit string, pin registro.Secreto) (dominio.CuitMonotributo, error) {
	return s.cambiarEstadoCuit(ctx, rawCuit, false, pin)
}

// ReactivarCuit reactiva un CUIT dado de baja tras validar PIN (RN-21).
func (s *Servicio) ReactivarCuit(ctx context.Context, rawCuit string, pin registro.Secreto) (dominio.CuitMonotributo, error) {
	return s.cambiarEstadoCuit(ctx, rawCuit, true, pin)
}

func (s *Servicio) cambiarEstadoCuit(ctx context.Context, rawCuit string, activo bool, pin registro.Secreto) (dominio.CuitMonotributo, error) {
	cuitNorm, err := cuit.Normalizar(strings.TrimSpace(rawCuit))
	if err != nil {
		return dominio.CuitMonotributo{}, dominio.DatosInvalidos("Ingresá un CUIT válido de 11 dígitos.")
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		c, ok, err := s.repo.ObtenerCuit(ctx, q, cuitNorm)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrCuitNoExiste
		}
		if activo && c.Activo {
			return dominio.ErrCuitYaActivo
		}
		if !activo && !c.Activo {
			return dominio.ErrCuitInactivo
		}
		return nil
	}); err != nil {
		return dominio.CuitMonotributo{}, err
	}

	msg := "Ingresá el PIN del Dueño para dar de baja el CUIT."
	accion := "baja"
	if activo {
		msg = "Ingresá el PIN del Dueño para reactivar el CUIT."
		accion = "reactivacion"
	}
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, msg)
	if err != nil {
		return dominio.CuitMonotributo{}, err
	}

	var res dominio.CuitMonotributo
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		res, err = s.repo.CambiarEstadoCuit(ctx, tx, cuitNorm, activo, s.ahora())
		if err != nil {
			return err
		}
		aut := duenoID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operadorID,
			AutorizadoPor: &aut,
			DispositivoID: disp.ID,
			Accion:        auditoria.AccionConfiguracionCambiada,
			Entidad:       entidadCuit,
			EntidadID:     nil,
			Detalle: map[string]any{
				"cuit":   res.CUIT,
				"accion": accion,
			},
		})
		return err
	})
	return res, err
}

// ListarCuentas devuelve las cuentas de cobro filtradas por estado y medio opcional.
func (s *Servicio) ListarCuentas(ctx context.Context, incluirBajas bool, medio string) ([]dominio.CuentaCobro, error) {
	if medio != "" && medio != dominio.MedioTransferencia && medio != dominio.MedioQR && medio != dominio.MedioTarjeta {
		return nil, dominio.DatosInvalidos("El medio de cobro indicado no es válido.")
	}
	var lista []dominio.CuentaCobro
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		lista, err = s.repo.ListarCuentas(ctx, q, incluirBajas, medio)
		return err
	})
	return lista, err
}

// ObtenerCuenta consulta una cuenta de cobro por ID dentro de una lectura o transacción.
func (s *Servicio) ObtenerCuenta(ctx context.Context, q db.Ejecutor, id int64) (dominio.CuentaCobro, bool, error) {
	if q == nil {
		var (
			c   dominio.CuentaCobro
			ok  bool
			err error
		)
		err = s.base.EnLectura(ctx, func(r db.Ejecutor) error {
			c, ok, err = s.repo.ObtenerCuenta(ctx, r, id)
			return err
		})
		return c, ok, err
	}
	return s.repo.ObtenerCuenta(ctx, q, id)
}

// soloManual impide que el alta y la edición comunes fijen el tipo MP o los
// datos de Mercado Pago: eso solo lo hace la conexión, con el token verificado.
func soloManual(d dominio.DatosCuentaCobro) error {
	if strings.TrimSpace(string(d.Tipo)) != string(dominio.TipoCuentaManual) ||
		d.MPUserID != nil || d.MPStoreID != nil || d.MPExternalPosID != nil {
		return dominio.DatosInvalidos("En esta versión solo podés configurar cuentas de tipo Manual.")
	}
	return nil
}

// CrearCuenta da de alta una cuenta de cobro tras validar PIN del Dueño (RF-07, RN-21).
func (s *Servicio) CrearCuenta(ctx context.Context, d dominio.DatosCuentaCobro, pin registro.Secreto) (dominio.CuentaCobro, error) {
	if err := soloManual(d); err != nil {
		return dominio.CuentaCobro{}, err
	}
	limpio, err := dominio.ValidarCuentaCobro(d)
	if err != nil {
		return dominio.CuentaCobro{}, err
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		c, ok, err := s.repo.ObtenerCuit(ctx, q, limpio.CUIT)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrCuitNoExiste
		}
		if !c.Activo {
			return dominio.ErrCuitInactivo
		}
		return nil
	}); err != nil {
		return dominio.CuentaCobro{}, err
	}

	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, "Ingresá el PIN del Dueño para crear la cuenta de cobro.")
	if err != nil {
		return dominio.CuentaCobro{}, err
	}

	var creada dominio.CuentaCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		creada, err = s.repo.InsertarCuenta(ctx, tx, limpio, s.ahora())
		if err != nil {
			return err
		}
		entID := creada.ID
		aut := duenoID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operadorID,
			AutorizadoPor: &aut,
			DispositivoID: disp.ID,
			Accion:        auditoria.AccionConfiguracionCambiada,
			Entidad:       entidadCuenta,
			EntidadID:     &entID,
			Detalle: map[string]any{
				"cuenta_cobro_id": creada.ID,
				"cuit":            creada.CUIT,
				"nombre":          creada.Nombre,
				"tipo":            creada.Tipo,
				"accion":          "alta",
			},
		})
		return err
	})
	return creada, err
}

// ModificarCuenta actualiza una cuenta de cobro existente tras validar PIN (RF-07, RN-21).
func (s *Servicio) ModificarCuenta(ctx context.Context, id int64, d dominio.DatosCuentaCobro, pin registro.Secreto) (dominio.CuentaCobro, error) {
	if id <= 0 {
		return dominio.CuentaCobro{}, dominio.ErrCuentaNoExiste
	}
	// El tipo y los datos de Mercado Pago no se editan acá: se conservan los de
	// la cuenta. Tipo MP solo se admite si la cuenta ya está conectada.
	pideMP := strings.TrimSpace(string(d.Tipo)) == string(dominio.TipoCuentaMP)
	if pideMP {
		d.Tipo = dominio.TipoCuentaManual
	}
	if err := soloManual(d); err != nil {
		return dominio.CuentaCobro{}, err
	}
	limpio, err := dominio.ValidarCuentaCobro(d)
	if err != nil {
		return dominio.CuentaCobro{}, err
	}
	tarjetaElegida := limpio.TarjetaElegida
	limpio.TarjetaElegida = false
	conservarMP := func(actual dominio.CuentaCobro) error {
		if pideMP && actual.Tipo != dominio.TipoCuentaMP {
			return dominio.DatosInvalidos("Conectá la cuenta de Mercado Pago.")
		}
		limpio.Tipo, limpio.MPUserID = actual.Tipo, actual.MPUserID
		limpio.MPStoreID, limpio.MPExternalPosID = actual.MPStoreID, actual.MPExternalPosID
		// Una pantalla que no separa las dos tarjetas no pisa lo que ya estaba separado.
		if !tarjetaElegida && limpio.AdmiteTarjeta == actual.AdmiteTarjeta {
			limpio.SinTarjetaManual, limpio.SinPoint = actual.SinTarjetaManual, actual.SinPoint
		}
		if actual.Tipo == dominio.TipoCuentaMP && limpio.TerminalID == nil {
			limpio.TerminalID = actual.TerminalID
		}
		return nil
	}
	// controlarCuit rechaza mover a otro CUIT una cuenta con cobros (RN-16).
	controlarCuit := func(q db.Ejecutor, actual dominio.CuentaCobro) error {
		if actual.CUIT == limpio.CUIT {
			return nil
		}
		hay, err := s.repo.CuentaTienePagos(ctx, q, id)
		if err != nil {
			return err
		}
		return dominio.ValidarCambioCuit(actual.CUIT, limpio.CUIT, hay)
	}
	var actual dominio.CuentaCobro
	sinCambios := false
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var ok bool
		var err error
		if actual, ok, err = s.repo.ObtenerCuenta(ctx, q, id); err != nil {
			return err
		} else if !ok {
			return dominio.ErrCuentaNoExiste
		}
		if err := conservarMP(actual); err != nil {
			return err
		}
		if sinCambios = reflect.DeepEqual(actual.DatosCuentaCobro, limpio); sinCambios {
			return nil
		}
		if err := controlarCuit(q, actual); err != nil {
			return err
		}
		c, ok, err := s.repo.ObtenerCuit(ctx, q, limpio.CUIT)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrCuitNoExiste
		}
		if !c.Activo {
			return dominio.ErrCuitInactivo
		}
		return nil
	}); err != nil {
		return dominio.CuentaCobro{}, err
	}
	if sinCambios { // no pide PIN ni audita
		return actual, nil
	}

	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, "Ingresá el PIN del Dueño para modificar la cuenta de cobro.")
	if err != nil {
		return dominio.CuentaCobro{}, err
	}

	var mod dominio.CuentaCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		vigente, ok, err := s.repo.ObtenerCuenta(ctx, tx, id)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrCuentaNoExiste
		}
		if err := controlarCuit(tx, vigente); err != nil {
			return err
		}
		if err := conservarMP(vigente); err != nil {
			return err
		}
		mod, err = s.repo.ActualizarCuenta(ctx, tx, id, limpio, s.ahora())
		if err != nil {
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
				"cuit":            mod.CUIT,
				"nombre":          mod.Nombre,
				"tipo":            mod.Tipo,
				"accion":          "modificacion",
			},
		})
		return err
	})
	return mod, err
}

// BajaCuenta da de baja lógica una cuenta de cobro tras validar PIN (RN-21).
func (s *Servicio) BajaCuenta(ctx context.Context, id int64, pin registro.Secreto) (dominio.CuentaCobro, error) {
	return s.cambiarEstadoCuenta(ctx, id, false, pin)
}

// ReactivarCuenta reactiva una cuenta de cobro tras validar PIN (RN-21).
func (s *Servicio) ReactivarCuenta(ctx context.Context, id int64, pin registro.Secreto) (dominio.CuentaCobro, error) {
	return s.cambiarEstadoCuenta(ctx, id, true, pin)
}

func (s *Servicio) cambiarEstadoCuenta(ctx context.Context, id int64, activo bool, pin registro.Secreto) (dominio.CuentaCobro, error) {
	if id <= 0 {
		return dominio.CuentaCobro{}, dominio.ErrCuentaNoExiste
	}
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		cta, ok, err := s.repo.ObtenerCuenta(ctx, q, id)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrCuentaNoExiste
		}
		if activo && cta.Activo {
			return dominio.ErrCuentaYaActivo
		}
		if !activo && !cta.Activo {
			return dominio.ErrCuentaInactiva
		}
		if activo {
			c, ok, err := s.repo.ObtenerCuit(ctx, q, cta.CUIT)
			if err != nil {
				return err
			}
			if !ok || !c.Activo {
				return dominio.ErrCuitInactivo
			}
			return nil
		}
		// Con un cobro abierto no se da de baja: un pago tardío suelto ya no se vería.
		return s.sinPlataPendiente(ctx, q, id)
	}); err != nil {
		return dominio.CuentaCobro{}, err
	}

	msg := "Ingresá el PIN del Dueño para dar de baja la cuenta de cobro."
	accion := "baja"
	if activo {
		msg = "Ingresá el PIN del Dueño para reactivar la cuenta de cobro."
		accion = "reactivacion"
	}
	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, msg)
	if err != nil {
		return dominio.CuentaCobro{}, err
	}

	var res dominio.CuentaCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var err error
		if !activo {
			if err = s.sinPlataPendiente(ctx, tx, id); err != nil {
				return err
			}
		}
		res, err = s.repo.CambiarEstadoCuenta(ctx, tx, id, activo, s.ahora())
		if err != nil {
			return err
		}
		if err = s.avisarComisiones(ctx, tx); err != nil {
			return err
		}
		entID := res.ID
		aut := duenoID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operadorID,
			AutorizadoPor: &aut,
			DispositivoID: disp.ID,
			Accion:        auditoria.AccionConfiguracionCambiada,
			Entidad:       entidadCuenta,
			EntidadID:     &entID,
			Detalle: map[string]any{
				"cuenta_cobro_id": res.ID,
				"nombre":          res.Nombre,
				"accion":          accion,
			},
		})
		return err
	})
	return res, err
}

// CobrarTerminal ejecuta un cobro con la TerminalTarjeta configurada (fuera de tx).
func (s *Servicio) CobrarTerminal(ctx context.Context, p dominio.PedidoTerminalCobro) (dominio.RespuestaTerminal, error) {
	if s.terminal == nil {
		return dominio.RespuestaTerminal{}, dominio.ErrTerminalNoDisponible
	}
	// Guarda de PC-2 H8: este camino arma la clave sin INTENTO_COBRO; solo lo cobra una terminal Manual (o la falsa).
	if _, ok := s.terminal.(dominio.TerminalSinIntento); !ok {
		return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Esta terminal se cobra desde un intento de cobro.")
	}
	return s.terminal.Cobrar(ctx, p)
}
