package servicio

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

// Estados del intento de cobro (7.4), como los devuelve el puerto PagosQR.
const (
	intentoCreado    = "Creado"
	intentoEsperando = "EsperandoPago"
	intentoAprobado  = "Aprobado"
	intentoRechazado = "Rechazado"
	intentoVencido   = "Vencido"
	intentoCancelado = "Cancelado"
	intentoTimeout   = "Timeout"
)

// Tipos de los mensajes de /ws.
const (
	avisoCobroQR    = "cobro_qr"
	avisoCobroVisor = "cobro_visor"
	avisoSinVenta   = "cobro_qr_sin_venta"
	avisoPagado     = "cobro_qr_pagado"
	avisoCuotas     = "cobro_point_cuotas"
)

// El aviso de un pago que ya está en otra venta: no hay nada que devolver (RN-12).
const (
	mensajePagoEnOtraVenta = "El pago que informó Mercado Pago ya está en otra venta. Revisalo."
	motivoPagoEnOtraVenta  = "pago_en_otra_venta"
)

const (
	// fallosSinConexion consultas seguidas sin respuesta habilitan Manual.
	fallosSinConexion = 3
	// TopeCancelacionesPoint: pedidos de cancelación de una orden Point que se hacen antes de
	// dejar de insistir (H12 c, ADR 0035). Con cada vuelta del poller son unos 20 s de intentos.
	TopeCancelacionesPoint = 10
	// enviosMaximos de la orden (1 + 3) antes de pasar a Timeout.
	enviosMaximos = 4

	// mensajeVencido es el motivo que se guarda cuando el cobro termina por vencimiento.
	mensajeVencido = "El cobro venció."

	avisoManual = "Mercado Pago no responde. Si el cliente ya pagó con el QR, cobrá QR a mano en esta cuenta; si no, que no escanee el QR de la caja."
)

var (
	errSinCobroQR   = &dominio.Error{Codigo: "sin_cobro_qr", Mensaje: "No hay un cobro con QR en curso."}
	errQRApagado    = &dominio.Error{Codigo: "no_disponible", Mensaje: "El cobro con QR integrado está apagado."}
	errMPNoResponde = &dominio.Error{Codigo: "no_disponible", Mensaje: "Mercado Pago no responde. Probá de nuevo."}
	errNoSeCancelo  = &dominio.Error{Codigo: "no_disponible", Mensaje: "Todavía no se pudo cancelar. Probá de nuevo."}
	errMPSiResponde = &dominio.Error{Codigo: "mp_responde", Mensaje: "Mercado Pago está respondiendo: esperá o cancelá el cobro."}
)

// IntentoQR es un intento de cobro. OrdenID queda vacío hasta que Mercado Pago
// responde.
type IntentoQR struct {
	ID            int64
	VentaID       int64
	Numero        int
	CuentaCobroID int64
	MontoCentavos dinero.Centavos
	OrdenID       string
	Estado        string
	VenceEn       time.Time
	Imprimir      bool
	Medio         string // QR o TRANSFERENCIA (vacío vale QR)
	Respuesta     string // lo último que se guardó de Mercado Pago
}

// OrdenQR es lo que informa Mercado Pago. Resultado vacío: sigue pendiente.
type OrdenQR struct {
	ID            string
	Resultado     string
	PagoID        string
	MontoCentavos dinero.Centavos
}

// PagosQR es el puerto de intentos de cobro y órdenes de Mercado Pago. Los
// métodos sin ejecutor llaman a Mercado Pago: nunca dentro de una transacción.
type PagosQR interface {
	CajaQR(ctx context.Context, q db.Ejecutor, cuentaID int64) error
	// CuentaTransferencia exige una cuenta MP con token que admita transferencia (T-PC2-05).
	CuentaTransferencia(ctx context.Context, q db.Ejecutor, cuentaID int64) error
	// DestinoTransferencia es a dónde transfiere el cliente: el alias o, si no tiene, el CVU. Vacío si no hay ninguno.
	DestinoTransferencia(ctx context.Context, q db.Ejecutor, cuentaID int64) (string, error)
	CrearIntentoTransferencia(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos, vencimiento time.Duration, imprimir bool) (IntentoQR, error)
	IntentoPorPagoExterno(ctx context.Context, q db.Ejecutor, idExterno string) (IntentoQR, bool, error)
	CrearIntento(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos, vencimiento time.Duration, imprimir bool) (IntentoQR, error)
	IntentosAbiertos(ctx context.Context, q db.Ejecutor) ([]IntentoQR, error)
	UltimoIntento(ctx context.Context, q db.Ejecutor, ventaID int64) (IntentoQR, bool, error)
	LeerIntento(ctx context.Context, q db.Ejecutor, id int64) (IntentoQR, bool, error)
	IntentosConAviso(ctx context.Context, q db.Ejecutor) ([]IntentoQR, error)
	MarcarAvisoVisto(ctx context.Context, tx db.Ejecutor, id int64) error
	CambiarIntento(ctx context.Context, tx db.Ejecutor, id int64, desde, hacia, ordenID, respuesta string) error
	PagoExternoUsado(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error)
	VentaDePagoExterno(ctx context.Context, q db.Ejecutor, idExterno string) (int64, bool, error)
	// VincularPagoManual le pone el ID externo al PAGO cobrado a mano de esa venta, cuenta, medio y monto.
	VincularPagoManual(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, medio string, monto dinero.Centavos, idExterno string) (bool, error)
	// IntentosDeVenta devuelve los intentos de la venta, por número (T-PC2-07).
	IntentosDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]IntentoQR, error)
	// VincularTransferenciaManual y AnotarCobroRecibidoIntegrado corren en la transacción del cierre (RN-03, RN-23).
	VincularTransferenciaManual(ctx context.Context, tx db.Ejecutor, pagoID int64) error
	AnotarCobroRecibidoIntegrado(ctx context.Context, tx db.Ejecutor, pagoID int64) (bool, error)

	CrearOrden(ctx context.Context, intentoID int64) (OrdenQR, error)
	ConsultarOrden(ctx context.Context, intentoID int64) (OrdenQR, error)
	CancelarOrden(ctx context.Context, intentoID int64) error
	// ReembolsarIntento llama a Mercado Pago (nunca dentro de una transacción); ClaveDevolucion es su clave.
	ReembolsarIntento(ctx context.Context, intentoID int64) (devuelto, aMano bool, err error)
	// ReembolsoHecho solo consulta si la devolución ya salió (nunca dentro de una transacción).
	ReembolsoHecho(ctx context.Context, intentoID int64) (bool, error)
	ClaveDevolucion(ctx context.Context, intentoID int64) (string, error)
	// CobrosRecibidosPara son los cobros ya guardados que sirven de transferencia; DatosCobroRecibido, quién pagó y si ya
	// está facturado (ADR 0113).
	CobrosRecibidosPara(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, desde, hasta time.Time) ([]CandidataTransferencia, error)
	DatosCobroRecibido(ctx context.Context, idExterno string) (nombre string, facturada bool, err error)
	// BuscarTransferencias llama a Mercado Pago: nunca dentro de una transacción.
	BuscarTransferencias(ctx context.Context, intentoID int64, desde, hasta time.Time) ([]CandidataTransferencia, error)

	// MP Point (T-PC2-06): nunca dentro de una transacción los métodos sin ejecutor.
	CuentaPoint(ctx context.Context, q db.Ejecutor, cuentaID int64) error
	CrearIntentoPoint(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos, vencimiento time.Duration, imprimir bool, respuestaJSON string) (IntentoQR, error)
	CobrarPoint(ctx context.Context, intentoID int64, cuotas int) (OrdenPoint, error)
	ConsultarPoint(ctx context.Context, intentoID int64, cuotas int) (OrdenPoint, error)
	CancelarPoint(ctx context.Context, intentoID int64) (OrdenPoint, error)
}

// AvisadorQR publica cambios a las pantallas conectadas.
type AvisadorQR interface {
	Publicar(tipo string, datos any) error
}

// ConfigQR son los flags vigentes del QR integrado (10.5).
type ConfigQR struct {
	Integrado   bool
	Point       bool
	Vencimiento time.Duration
	Ventana     VentanaTransferencia // RN-03: transferencia_ventana
}

// PedidoCobroQR inicia un cobro con QR por el total del ticket.
type PedidoCobroQR struct {
	// VentaID es la venta que la pantalla estaba cobrando (N-39). nil = el ticket abierto, sin comprobar.
	VentaID *int64
	// TotalVisto es el total del ticket que se veía al confirmar (M6). nil = sin comprobar.
	TotalVisto    *dinero.Centavos
	CuentaCobroID int64
	MontoCentavos dinero.Centavos
	Imprimir      *bool
	// Receptor y ConfirmoRubro: validación al abrir el cobro (T-PC3-05, RN-09, RF-54).
	Receptor      *ReceptorPedido
	ConfirmoRubro bool
	// SoloTotal lo pone la entrada de celulares: por el total del ticket (T-AND1-02).
	SoloTotal bool
}

// CobroQR es la vista del cobro para la pantalla (API y /ws).
type CobroQR struct {
	VentaID       int64           `json:"venta_id"`
	Numero        int             `json:"numero"`
	Estado        string          `json:"estado"`
	CuentaCobroID int64           `json:"cuenta_cobro_id"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	VenceEn       time.Time       `json:"vence_en"`
	// Vencido: el cobro terminó por vencimiento, aunque el estado sea Cancelado (B-058).
	Vencido bool `json:"vencido,omitempty"`
	// SinConfirmar: el Cancelado no quiere decir que no se cobró. Nunca se supo si el cliente pagó (RF-08).
	SinConfirmar bool   `json:"sin_confirmar,omitempty"`
	SinConexion  bool   `json:"sin_conexion"`
	Mensaje      string `json:"mensaje"`
	Imprimir     bool   `json:"imprimir"`
	// RevisarPago: Mercado Pago respondió, pero ese pago no sirve para este cobro.
	RevisarPago bool `json:"revisar_pago"`
	// Limitado: Mercado Pago pidió esperar (429); ReintentoEn es la próxima
	// consulta (nil fuera de la espera). No es un corte de red.
	Limitado    bool       `json:"limitado"`
	ReintentoEn *time.Time `json:"reintento_en"`
	// Transferencia automática (T-PC2-05): Candidatas es siempre un arreglo.
	Medio      string                   `json:"medio"`
	Candidatas []CandidataTransferencia `json:"candidatas"`
	// Usadas son las transferencias de ese monto que ya cerraron otra venta: se muestran, no se eligen.
	Usadas       []TransferenciaUsada `json:"usadas,omitempty"`
	VentanaHasta *time.Time           `json:"ventana_hasta"`
	// MP Point (T-PC2-06).
	Cuotas int `json:"cuotas,omitempty"`
	// CuotasPagadas viene con el cobro Aprobado: las que informó la terminal o, si no las informó, las elegidas.
	CuotasPagadas        int                  `json:"cuotas_pagadas,omitempty"`
	RecargoPB            dinero.PuntosBasicos `json:"recargo_pb,omitempty"`
	RecargoCentavos      dinero.Centavos      `json:"recargo_centavos,omitempty"`
	RequiereAccion       bool                 `json:"requiere_accion,omitempty"`
	CancelacionPendiente bool                 `json:"cancelacion_pendiente,omitempty"`
	// CuotasRechazadas: el Rechazado es de la orden en esas cuotas (CU-05), no de la tarjeta.
	CuotasRechazadas bool `json:"cuotas_rechazadas,omitempty"`
	// Tramo aprobado de una venta que todavía no está cubierta (T-PC2-07): la pantalla
	// reabre el cobro por lo que falta.
	Parcial          bool            `json:"parcial,omitempty"`
	RestanteCentavos dinero.Centavos `json:"restante_centavos,omitempty"`
}

// PagoQRSinVenta es un aviso que queda hasta el "Entendido": entró plata sin
// venta, o no se sabe si el cobro llegó a Mercado Pago.
type PagoQRSinVenta struct {
	IntentoID     int64           `json:"intento_id"`
	VentaID       int64           `json:"venta_id"`
	NumeroTicket  int64           `json:"numero_ticket"`
	CuentaCobroID int64           `json:"cuenta_cobro_id"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	Mensaje       string          `json:"mensaje"`
	// EnOtraVenta: el pago ya está registrado en otra venta o cobro; no hay nada que devolver.
	EnOtraVenta bool `json:"en_otra_venta,omitempty"`
}

// PagoQRSinCobrar es un pago que entró cuando la venta, pasada a Manual, sigue
// sin cobrar (D6).
type PagoQRSinCobrar struct {
	VentaID       int64           `json:"venta_id"`
	NumeroTicket  int64           `json:"numero_ticket"`
	CuentaCobroID int64           `json:"cuenta_cobro_id"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	Mensaje       string          `json:"mensaje"`
}

// respuestaIntento es lo que se guarda en respuesta_json.
type respuestaIntento struct {
	Status        string          `json:"status,omitempty"`
	PagoID        string          `json:"pago_id,omitempty"`
	MontoCentavos dinero.Centavos `json:"monto_centavos,omitempty"`
	SinCobrar     bool            `json:"sin_cobrar,omitempty"`    // aviso D6 ya emitido
	Motivo        string          `json:"motivo,omitempty"`        // por qué no se cobró
	Revisar       bool            `json:"revisar,omitempty"`       // el pago no sirve para este cobro
	Aviso         string          `json:"aviso,omitempty"`         // pendiente hasta "Entendido"
	SinConfirmar  bool            `json:"sin_confirmar,omitempty"` // se cerró sin saber si se pagó
	// Transferencia automática: ventana fija y candidatas (sin datos del pagador).
	VentanaDesde *time.Time               `json:"ventana_desde,omitempty"`
	Candidatas   []CandidataTransferencia `json:"candidatas,omitempty"`
	Usadas       []TransferenciaUsada     `json:"usadas,omitempty"`
	// AnteriorLeida: ya se trajo de Mercado Pago lo anterior a la ventana de RN-03 (ADR 0113).
	AnteriorLeida bool `json:"anterior_leida,omitempty"`
	// MP Point (T-PC2-06): cuotas, recargo y estado en terminal.
	Cuotas          int                  `json:"cuotas,omitempty"`
	RecargoPB       dinero.PuntosBasicos `json:"recargo_pb,omitempty"`
	RecargoCentavos dinero.Centavos      `json:"recargo_centavos,omitempty"`
	RequiereAccion  bool                 `json:"requiere_accion,omitempty"`
	CancelPendiente bool                 `json:"cancel_pendiente,omitempty"`
	// T-PC2-07: el pago externo del tramo aprobado (lo mira PagoExternoUsado), el cobro pasado
	// a mano y los datos de la tarjeta del Point, para armar el PAGO al cerrar la venta.
	IDExterno string `json:"id_externo,omitempty"`
	// Comisión real del pago externo (RN-26, ADR 0055): llega hasta PAGO.comision_real_centavos.
	ComisionCentavos *dinero.Centavos `json:"comision_centavos,omitempty"`
	PasadoManual     bool             `json:"pasado_manual,omitempty"`
	Tarjeta          *tarjetaIntento  `json:"tarjeta,omitempty"`
	// CuotasDistintas: se pagó en otra cantidad que la elegida; aviso pendiente hasta cerrarlo (visto_en).
	CuotasDistintas bool `json:"cuotas_distintas,omitempty"`
	// CanceladaEnPC: la PC canceló la venta que un celular estaba cobrando (T-AND1-02).
	CanceladaEnPC bool `json:"cancelada_en_pc,omitempty"`
}

// tarjetaIntento son los datos de la tarjeta que informó la terminal Point.
type tarjetaIntento struct {
	Marca    string `json:"marca,omitempty"`
	Ultimos4 string `json:"ultimos4,omitempty"`
	Cuotas   int    `json:"cuotas,omitempty"`
	Lote     string `json:"lote,omitempty"`
	Cupon    string `json:"cupon,omitempty"`
}

// respuestaDe lee lo guardado; vacío si todavía no hay nada.
func respuestaDe(i IntentoQR) respuestaIntento {
	var r respuestaIntento
	if i.Respuesta != "" {
		// Lo escribe solo este paquete: si no se lee, es como si no hubiera.
		_ = json.Unmarshal([]byte(i.Respuesta), &r)
	}
	return r
}

func (r respuestaIntento) texto() (string, error) {
	b, err := json.Marshal(r)
	return string(b), err
}

// pagadoSinCobrar devuelve lo guardado si el aviso D6 ya se emitió.
func pagadoSinCobrar(i IntentoQR) (respuestaIntento, bool) {
	r := respuestaDe(i)
	return r, r.SinCobrar
}

func noCoincide(pagado, cobro dinero.Centavos) string {
	return "Mercado Pago informa un pago de " + dinero.FormatearPantalla(pagado) + " y el cobro era de " +
		dinero.FormatearPantalla(cobro) + ". Revisalo en Mercado Pago."
}

func vistaSinCobrar(i IntentoQR, v *dominio.Venta, monto dinero.Centavos) PagoQRSinCobrar {
	etiqueta := "QR"
	if esPoint(i) {
		etiqueta = "tarjeta"
	}
	mensaje := "El cliente ya pagó " + dinero.FormatearPantalla(monto) + " con " + etiqueta + ", no le cobres de otra forma"
	if monto != i.MontoCentavos {
		mensaje = noCoincide(monto, i.MontoCentavos)
	}
	return PagoQRSinCobrar{VentaID: v.ID, NumeroTicket: v.NumeroTicket, CuentaCobroID: i.CuentaCobroID, MontoCentavos: monto,
		Mensaje: mensaje}
}

// PagosQRSinCobrar lista los avisos D6 vigentes de la caja (para mostrarlos de
// nuevo tras recargar o reiniciar). No llama a Mercado Pago.
func (s *Servicio) PagosQRSinCobrar(ctx context.Context) ([]PagoQRSinCobrar, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return nil, err
	}
	out := []PagoQRSinCobrar{}
	if s.qr == nil {
		return out, nil
	}
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		abiertos, err := s.qr.IntentosAbiertos(ctx, q)
		if err != nil {
			return err
		}
		for _, i := range abiertos {
			r, ok := pagadoSinCobrar(i)
			if !ok {
				continue
			}
			v, err := s.repo.LeerVentaPorID(ctx, q, i.VentaID)
			if err != nil {
				return err
			}
			if v == nil || v.DispositivoID != disp.ID {
				continue
			}
			switch v.Estado {
			case dominio.VentaEnCurso, dominio.VentaPausada, dominio.VentaEsperandoPago:
				out = append(out, vistaSinCobrar(i, v, r.MontoCentavos))
			}
		}
		return nil
	})
	return out, err
}

// intentosConAviso recorre los intentos con un aviso sin cerrar, de cualquier venta.
func (s *Servicio) intentosConAviso(ctx context.Context, f func(IntentoQR, *dominio.Venta, respuestaIntento)) error {
	if _, err := dispositivoDe(ctx); err != nil {
		return err
	}
	if s.qr == nil {
		return nil
	}
	return s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		lista, err := s.qr.IntentosConAviso(ctx, q)
		if err != nil {
			return err
		}
		for _, i := range lista {
			v, err := s.repo.LeerVentaPorID(ctx, q, i.VentaID)
			if err != nil {
				return err
			}
			if v == nil {
				return dominio.ErrNoExiste
			}
			f(i, v, respuestaDe(i))
		}
		return nil
	})
}

// PagosQRSinVenta lista los avisos sin "Entendido", de cualquier venta.
func (s *Servicio) PagosQRSinVenta(ctx context.Context) ([]PagoQRSinVenta, error) {
	out := []PagoQRSinVenta{}
	err := s.intentosConAviso(ctx, func(i IntentoQR, v *dominio.Venta, r respuestaIntento) {
		if r.Aviso == "" {
			return
		}
		monto := r.MontoCentavos
		if monto == 0 {
			monto = i.MontoCentavos
		}
		out = append(out, vistaSinVenta(i, v, monto, r.Aviso))
	})
	return out, err
}

func vistaSinVenta(i IntentoQR, v *dominio.Venta, monto dinero.Centavos, aviso string) PagoQRSinVenta {
	return PagoQRSinVenta{IntentoID: i.ID, VentaID: v.ID, NumeroTicket: v.NumeroTicket, CuentaCobroID: i.CuentaCobroID,
		MontoCentavos: monto, Mensaje: aviso, EnOtraVenta: aviso == mensajePagoEnOtraVenta}
}

// EntenderPagoQRSinVenta saca de la pantalla el aviso del intento (pago sin venta o cuotas distintas). Se puede repetir.
func (s *Servicio) EntenderPagoQRSinVenta(ctx context.Context, intentoID int64) error {
	if _, err := dispositivoDe(ctx); err != nil {
		return err
	}
	if s.qr == nil {
		return nil
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return s.qr.MarcarAvisoVisto(ctx, tx, intentoID)
	})
}

// UltimoCobroQRFallido es el último intento del ticket en curso si terminó sin
// cobro, para que la pantalla que se reconecta sepa por qué (nil si no hay).
func (s *Servicio) UltimoCobroQRFallido(ctx context.Context) (*CobroQR, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil || s.qr == nil {
		return nil, err
	}
	var out *CobroQR
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		v, err := s.repo.LeerEnCurso(ctx, q, disp.ID)
		if err != nil || v == nil {
			return err
		}
		i, ok, err := s.qr.UltimoIntento(ctx, q, v.ID)
		if ok && !esTransferencia(i) && (i.Estado == intentoRechazado || i.Estado == intentoVencido || i.Estado == intentoCancelado) {
			c := s.vistaQR(i)
			out = &c
		}
		return err
	})
	return out, err
}

// marcaQR es lo que se recuerda de un intento solo en memoria.
type marcaQR struct {
	fallos int // consultas seguidas sin respuesta
	envios int // envíos de la orden sin respuesta
	// cancelaciones pedidas a Point y si ya se avisó que se agotó el tope
	cancelaciones int
	cancelAgotada bool
	sinOrden      bool // Mercado Pago pidió esperar (429) y no tomó la orden
	mensaje       string
	// tramo aprobado que dejó la venta sin cubrir (T-PC2-07)
	parcial  bool
	restante dinero.Centavos
}

// ConCobroQR configura el cobro con QR integrado (RF-08).
func (s *Servicio) ConCobroQR(p PagosQR, cfg func() ConfigQR, av AvisadorQR) *Servicio {
	s.qr, s.configQR, s.avisadorQR = p, cfg, av
	return s
}

func (s *Servicio) marca(id int64) marcaQR {
	s.muMarcas.Lock()
	defer s.muMarcas.Unlock()
	return s.marcas[id]
}

func (s *Servicio) marcar(id int64, f func(*marcaQR)) {
	s.muMarcas.Lock()
	defer s.muMarcas.Unlock()
	if s.marcas == nil {
		s.marcas = map[int64]marcaQR{}
	}
	m := s.marcas[id]
	f(&m)
	s.marcas[id] = m
}

func (s *Servicio) vistaQR(i IntentoQR) CobroQR {
	m := s.marca(i.ID)
	c := CobroQR{VentaID: i.VentaID, Numero: i.Numero, Estado: i.Estado, CuentaCobroID: i.CuentaCobroID,
		MontoCentavos: i.MontoCentavos, VenceEn: i.VenceEn, Mensaje: m.mensaje, Imprimir: i.Imprimir}
	// Lo guardado manda sobre lo que está en memoria.
	r := respuestaDe(i)
	if r.Motivo != "" {
		c.Mensaje = r.Motivo
	}
	c.RevisarPago = r.Revisar
	c.SinConfirmar = i.Estado == intentoCancelado && r.SinConfirmar
	c.Vencido = i.Estado == intentoVencido || (i.Estado == intentoCancelado && r.Motivo == mensajeVencido)
	if i.Estado == intentoAprobado && m.parcial {
		c.Parcial, c.RestanteCentavos = true, m.restante
	}
	c.Medio, c.Candidatas = MedioQRCobro, []CandidataTransferencia{}
	if esTransferencia(i) {
		hasta := i.VenceEn.UTC()
		c.Medio, c.VentanaHasta = MedioTransferenciaCobro, &hasta
		if i.Estado == intentoCreado || i.Estado == intentoEsperando {
			for _, cand := range r.Candidatas {
				cand.ComisionCentavos = nil // dato interno: no sale por la API
				cand.NombrePagador, cand.Facturada = s.datosCandidata(cand.ID)
				c.Candidatas = append(c.Candidatas, cand)
			}
			c.Usadas = r.Usadas
		}
	} else if esPoint(i) {
		c.Medio = MedioPointCobro
		c.Cuotas = r.Cuotas
		if i.Estado == intentoAprobado && r.Tarjeta != nil {
			c.CuotasPagadas = r.Tarjeta.Cuotas
		}
		c.RecargoPB = r.RecargoPB
		c.RecargoCentavos = r.RecargoCentavos
		c.RequiereAccion = r.RequiereAccion
		c.CancelacionPendiente = r.CancelPendiente
		c.CuotasRechazadas = i.Estado == intentoRechazado && r.Motivo == mensajeCuotasRechazadas(r.Cuotas)
		if r.RequiereAccion && c.Mensaje == "" && (i.Estado == intentoEsperando || i.Estado == intentoTimeout) {
			c.Mensaje = "La terminal espera una acción. Revisala o pasá a cobro manual."
		}
	}
	switch i.Estado {
	case intentoCreado, intentoEsperando, intentoTimeout:
		c.SinConexion = i.Estado == intentoTimeout || m.fallos >= fallosSinConexion
		if limitado, proxima, manual := s.esperaCuenta(i.CuentaCobroID); limitado {
			c.Limitado = true
			if !proxima.IsZero() {
				p := proxima.UTC()
				c.ReintentoEn = &p
			}
			if manual {
				c.SinConexion = true
				// M4: el aviso de los 60 s se ve aunque haya otro mensaje.
				switch {
				case c.Mensaje == "":
					c.Mensaje = avisoLimiteManual
				case !strings.Contains(c.Mensaje, avisoLimiteManual):
					c.Mensaje += " " + avisoLimiteManual
				}
			}
		}
	}
	return c
}

// datosCandidata lee de «Cobros recibidos» quién pagó (nombre corto) y si ese cobro ya tiene factura.
func (s *Servicio) datosCandidata(pagoID int64) (string, *bool) {
	nombre, facturada, err := s.qr.DatosCobroRecibido(context.Background(), idExternoMP(pagoID))
	if err != nil {
		slog.Warn("cobro por transferencia: no se pudo leer el cobro recibido", "pago_id", pagoID, "error", err)
		return "", nil
	}
	return nombre, &facturada
}

// intentoActual es el último intento de la venta EsperandoPago del
// dispositivo, o nil si no hay un cobro abierto.
func (s *Servicio) intentoActual(ctx context.Context) (*IntentoQR, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return nil, err
	}
	if s.qr == nil {
		return nil, nil
	}
	var out *IntentoQR
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		v, err := s.repo.LeerEsperandoPago(ctx, q, disp.ID)
		if err != nil || v == nil {
			return err
		}
		i, ok, err := s.qr.UltimoIntento(ctx, q, v.ID)
		// Un tramo aprobado, vencido o pasado a mano ya no es el cobro abierto: la venta
		// espera el resto (T-PC2-07).
		if ok && intentoAbierto(i) && !(i.Estado == intentoTimeout && respuestaDe(i).PasadoManual) {
			out = &i
		}
		return err
	})
	return out, err
}

// CobroQRActual devuelve el cobro abierto de la caja, o nil (para reabrir la
// espera tras recargar o reiniciar).
func (s *Servicio) CobroQRActual(ctx context.Context) (*CobroQR, error) {
	i, err := s.intentoActual(ctx)
	if err != nil || i == nil {
		return nil, err
	}
	c := s.vistaQR(*i)
	return &c, nil
}

// pedidoDeOtraVenta rechaza un inicio de cobro demorado de otra venta, como en Cobrar (N-31, N-39), o armado con un
// total que ya no es el del ticket (M6): no abre nada. Repetir el cobro que ya está abierto devuelve el mismo.
func pedidoDeOtraVenta(pedida *int64, visto *dinero.Centavos, v *dominio.Venta, repetido *IntentoQR) error {
	if repetido == nil && v != nil && cambioElTotal(visto, v) {
		return dominio.ErrTicketModificado
	}
	if pedida == nil || (v != nil && *pedida == v.ID) || (v == nil && repetido == nil) || (repetido != nil && *pedida == repetido.VentaID) {
		return nil
	}
	return dominio.ErrTicketModificado
}

// IniciarCobroQR (CU-01) guarda el intento y deja la venta EsperandoPago en una
// transacción, y recién después carga la orden en Mercado Pago (CP-05,
// RN-03). Repetirlo con el mismo cobro abierto no crea otro.
func (s *Servicio) IniciarCobroQR(ctx context.Context, p PedidoCobroQR) (CobroQR, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return CobroQR{}, err
	}
	if s.qr == nil {
		return CobroQR{}, errQRApagado
	}
	var (
		intento  IntentoQR
		repetido bool
		tomado   *sync.Mutex // lock del intento nuevo (M3)
	)
	// El lock se toma antes del commit, así el poller nunca ve el intento sin
	// lock; se suelta tras el primer envío, o si la transacción se deshace.
	defer func() {
		if tomado != nil {
			tomado.Unlock()
		}
	}()
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if tomado != nil { // la transacción se reintentó
			tomado.Unlock()
			tomado = nil
		}
		v, intentos, rep, err := s.ventaDelTramo(ctx, tx, disp.ID, func(i IntentoQR) bool {
			return !esTransferencia(i) && !esPoint(i) && i.CuentaCobroID == p.CuentaCobroID && i.MontoCentavos == p.MontoCentavos
		})
		if err != nil {
			return err
		}
		if err := pedidoDeOtraVenta(p.VentaID, p.TotalVisto, v, rep); err != nil {
			return err
		}
		if rep != nil {
			intento, repetido = *rep, true
			return nil
		}
		cfg := s.configQR()
		if !cfg.Integrado {
			return errQRApagado
		}
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		if v == nil || !v.TieneItemsActivos() {
			return dominio.ErrTicketVacioCobro
		}
		if err := s.exigirSinEspera(p.CuentaCobroID); err != nil {
			return err
		}
		tramo := dominio.TramoCobro{Medio: dominio.MedioQR, MontoCentavos: p.MontoCentavos, CuentaCobroID: &p.CuentaCobroID}
		if p.SoloTotal {
			if err := exigirSoloTotal(v, []dominio.TramoCobro{tramo}); err != nil {
				return err
			}
		}
		if err := s.validarTramo(ctx, tx, v, intentos, tramo); err != nil {
			return err
		}
		if err := s.aperturaIntegrada(ctx, tx, v, p.CuentaCobroID, p.MontoCentavos, p.Receptor, p.ConfirmoRubro); err != nil {
			return err
		}
		if err := s.qr.CajaQR(ctx, tx, p.CuentaCobroID); err != nil {
			return err
		}
		if err := s.iniciarPagoIntegrado(ctx, tx, v); err != nil {
			return err
		}
		modo, porDefecto := s.impresion()
		intento, err = s.qr.CrearIntento(ctx, tx, v.ID, p.CuentaCobroID, p.MontoCentavos, cfg.Vencimiento,
			disp.Tipo != sesion.TipoPWA && dominio.ResolverImpresion(modo, porDefecto, p.Imprimir))
		if err != nil {
			return err
		}
		tomado = s.poller.lock(intento.ID)
		tomado.Lock()
		return nil
	})
	if err != nil {
		return CobroQR{}, err
	}
	if !repetido {
		if s.coordMP != nil {
			mc := s.coordMP.LockCuenta(intento.CuentaCobroID)
			mc.Lock()
			defer mc.Unlock()
		}
		if _, err := s.enviarOrden(ctx, &intento, true); err != nil {
			return CobroQR{}, err
		}
	}
	return s.vistaQR(intento), nil
}

// operar corre f sobre el cobro abierto de la caja, de a una operación por vez.
func (s *Servicio) operar(ctx context.Context, f func(*IntentoQR) error) (CobroQR, error) {
	i, err := s.intentoActual(ctx)
	if err != nil {
		return CobroQR{}, err
	}
	if i == nil {
		return CobroQR{}, errSinCobroQR
	}
	m := s.poller.lock(i.ID)
	m.Lock()
	defer m.Unlock()
	// Con el lock tomado, el poller pudo haber resuelto el intento: se relee.
	if i, err = s.intentoActual(ctx); err != nil {
		return CobroQR{}, err
	}
	if i == nil {
		return CobroQR{}, errSinCobroQR
	}
	if s.coordMP != nil {
		mc := s.coordMP.LockCuenta(i.CuentaCobroID)
		mc.Lock()
		defer mc.Unlock()
	}
	if err := f(i); err != nil {
		return CobroQR{}, err
	}
	return s.vistaQR(*i), nil
}

// VerificarCobroQR consulta ahora a Mercado Pago.
func (s *Servicio) VerificarCobroQR(ctx context.Context) (CobroQR, error) {
	return s.operar(ctx, func(i *IntentoQR) error {
		if err := s.exigirSinEspera(i.CuentaCobroID); err != nil {
			return err
		}
		if err := s.avanzar(ctx, i); err != nil {
			return err
		}
		return errSiNoCoincide(*i)
	})
}

// errSiNoCoincide responde con el motivo guardado mientras el intento siga
// abierto con un pago que no sirve.
func errSiNoCoincide(i IntentoQR) error {
	r := respuestaDe(i)
	if !r.Revisar || (i.Estado != intentoTimeout && i.Estado != intentoEsperando) {
		return nil
	}
	return &dominio.Error{Codigo: "pago_no_coincide", Mensaje: r.Motivo}
}

// CancelarCobroQR pide cancelar y siempre consulta después: si el cliente ya
// pagó, confirma (RN-03, CP-36).
func (s *Servicio) CancelarCobroQR(ctx context.Context) (CobroQR, error) {
	return s.operar(ctx, func(i *IntentoQR) error {
		if esTransferencia(*i) {
			return s.cerrarTransferencia(ctx, i)
		}
		if esPoint(*i) {
			return s.cancelarPointFlow(ctx, i)
		}
		if err := errSiNoCoincide(*i); err != nil {
			return err // ya está pagada: no hay nada que cancelar
		}
		if err := s.exigirSinEspera(i.CuentaCobroID); err != nil {
			return err
		}
		if i.OrdenID == "" {
			// Sin orden conocida: se repite el mismo envío para saber cuál es.
			if _, err := s.enviarOrden(ctx, i, false); err != nil {
				return err
			}
			if i.OrdenID == "" {
				if i.Estado == intentoRechazado || i.Estado == intentoCancelado {
					return nil
				}
				return errMPNoResponde
			}
			if i.Estado != intentoEsperando && i.Estado != intentoTimeout {
				return nil // la respuesta ya traía el resultado
			}
		}
		err := s.cancelarYConsultar(ctx, i)
		if propio := errSiNoCoincide(*i); propio != nil {
			return propio
		}
		return err
	})
}

// PasarCobroQRAManual devuelve el ticket a EnCurso cuando Mercado Pago no
// contesta; el intento queda Timeout y se resuelve después (RF-77, D1).
func (s *Servicio) PasarCobroQRAManual(ctx context.Context) (CobroQR, error) {
	return s.operar(ctx, func(i *IntentoQR) error {
		if esTransferencia(*i) {
			return s.cerrarTransferencia(ctx, i) // no hay orden que resolver
		}
		if esPoint(*i) {
			return s.pasarPointAManual(ctx, i)
		}
		if !s.vistaQR(*i).SinConexion {
			return errMPSiResponde
		}
		r := respuestaDe(*i)
		r.PasadoManual = true
		respuesta, err := r.texto()
		if err != nil {
			return err
		}
		err = s.base.EnTransaccion(context.WithoutCancel(ctx), func(tx db.Ejecutor) error {
			v, err := s.repo.LeerVentaPorID(ctx, tx, i.VentaID)
			if err != nil {
				return err
			}
			if v == nil {
				return dominio.ErrNoExiste
			}
			if err := s.qr.CambiarIntento(ctx, tx, i.ID, i.Estado, intentoTimeout, "", respuesta); err != nil {
				return err
			}
			// RN-21: pasar a mano queda auditado, como en Point y en el cobro de una deuda.
			if err := s.auditarQR(ctx, tx, AccionCobroQRPasadoManual, v, *i, i.MontoCentavos, ""); err != nil {
				return err
			}
			return s.volverATicket(ctx, tx, i.VentaID)
		})
		if err != nil {
			return err
		}
		i.Estado, i.Respuesta = intentoTimeout, respuesta
		s.marcar(i.ID, func(m *marcaQR) { m.mensaje = avisoManual })
		s.publicarQR(*i)
		return nil
	})
}
