package http

import (
	"net/http"
	"strconv"
	"strings"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type devolucionSalida struct {
	ID            int64  `json:"id"`
	VentaID       *int64 `json:"venta_id"`
	Tipo          string `json:"tipo"`
	UsuarioID     int64  `json:"usuario_id"`
	AutorizadoPor *int64 `json:"autorizado_por"`
	Motivo        string `json:"motivo"`
	Total         bool   `json:"total"`
	MontoCentavos int64  `json:"monto_centavos"`
	FechaHora     string `json:"fecha_hora"`
	CreatedAt     string `json:"created_at"`
}

type ventaResumenSalida struct {
	ID                 int64   `json:"id"`
	NumeroTicket       int64   `json:"numero_ticket"`
	TurnoID            int64   `json:"turno_id"`
	DispositivoID      int64   `json:"dispositivo_id"`
	ClienteID          *int64  `json:"cliente_id"`
	ClienteNombre      *string `json:"cliente_nombre"`
	FechaHora          string  `json:"fecha_hora"`
	TotalFinalCentavos int64   `json:"total_final_centavos"`
	DevueltoCentavos   int64   `json:"devuelto_centavos"`
	RemanenteCentavos  int64   `json:"remanente_centavos"`
	Estado             string  `json:"estado"`
	// T-DIS-04: medios aprobados (orden de la caja) y facturación resumida.
	Medios  []string `json:"medios"`
	Factura string   `json:"factura"`
	// Revisión F4: algún pago quedó sin factura a propósito (omitido_receptor); solo va cuando es true.
	FacturaOmitida bool `json:"factura_omitida,omitempty"`
}

type itemDevolvibleSalida struct {
	ItemID               int64  `json:"item_id"`
	Tipo                 string `json:"tipo"`
	Descripcion          string `json:"descripcion"`
	CantidadMilesimas    int64  `json:"cantidad_milesimas"`
	DevueltoMilesimas    int64  `json:"devuelto_milesimas"`
	DisponibleMilesimas  int64  `json:"disponible_milesimas"`
	NetoPropioCentavos   int64  `json:"neto_propio_centavos"`
	AjusteGlobalCentavos int64  `json:"ajuste_global_centavos"`
	ValorTotalCentavos   int64  `json:"valor_total_centavos"`
}

type respuestaListarVentas struct {
	Ventas []ventaResumenSalida `json:"ventas"`
}

type respuestaDetalleVenta struct {
	Venta             *ventaSalida           `json:"venta"`
	Pagos             []pagoSalida           `json:"pagos"`
	Devoluciones      []devolucionSalida     `json:"devoluciones"`
	RemanenteCentavos int64                  `json:"remanente_centavos"`
	MediosRemanentes  map[string]int64       `json:"medios_remanentes"`
	ItemsDevolvibles  []itemDevolvibleSalida `json:"items_devolvibles"`
	// RefacturableCentavos: lo que hoy se puede volver a facturar (ADR 0109 y 0124); 0 = no corresponde (B-060).
	RefacturableCentavos int64 `json:"refacturable_centavos"`
}

type notaCreditoSalida struct {
	ID            int64  `json:"id"`
	ComprobanteID int64  `json:"comprobante_id"`
	MontoCentavos int64  `json:"monto_centavos"`
	Estado        string `json:"estado"`
}

type respuestaDevolucion struct {
	Devolucion   devolucionSalida    `json:"devolucion"`
	Venta        *ventaSalida        `json:"venta,omitempty"`
	AbrirCajon   bool                `json:"abrir_cajon"`
	NotasCredito []notaCreditoSalida `json:"notas_credito"`
	Aviso        string              `json:"aviso,omitempty"`
	// Repetida: ese envío ya estaba registrado y no se devolvió de nuevo (ADR 0084).
	Repetida bool `json:"repetida,omitempty"`
}

// errFaltaClave: sin clave no se puede saber si una devolución repetida es la misma (ADR 0084).
var errFaltaClave = dominio.DatosInvalidos("Falta la clave de la solicitud.")

// estadoDevolucion: 201 si se registró ahora y 200 si ese envío ya estaba registrado.
func estadoDevolucion(res servicio.ResultadoDevolucion) int {
	if res.Repetida {
		return http.StatusOK
	}
	return http.StatusCreated
}

func salidaDevolucion(d servicio.Devolucion) devolucionSalida {
	return devolucionSalida{
		ID:            d.ID,
		VentaID:       d.VentaID,
		Tipo:          string(d.Tipo),
		UsuarioID:     d.UsuarioID,
		AutorizadoPor: d.AutorizadoPor,
		Motivo:        d.Motivo,
		Total:         d.Total,
		MontoCentavos: int64(d.MontoCentavos),
		FechaHora:     db.Fecha(d.FechaHora),
		CreatedAt:     db.Fecha(d.CreatedAt),
	}
}

func (m *manejador) listarVentas(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var numPtr *int64
	if rawNum := q.Get("numero_ticket"); rawNum != "" {
		n, err := strconv.ParseInt(rawNum, 10, 64)
		if err != nil || n <= 0 {
			m.responderFallo(w, r, dominio.DatosInvalidos("El número de ticket no es válido."))
			return
		}
		numPtr = &n
	}
	var limite int
	if rawLim := q.Get("limite"); rawLim != "" {
		l, err := strconv.ParseInt(rawLim, 10, 64)
		if err != nil || l <= 0 {
			m.responderFallo(w, r, dominio.DatosInvalidos("El límite de consulta no es válido."))
			return
		}
		limite = int(l)
	}

	var totalPtr *dinero.Centavos
	if rawTotal := q.Get("total_centavos"); rawTotal != "" {
		t, err := strconv.ParseInt(rawTotal, 10, 64)
		if err != nil || t <= 0 {
			m.responderFallo(w, r, dominio.DatosInvalidos("El importe no es válido."))
			return
		}
		total := dinero.Centavos(t)
		totalPtr = &total
	}

	var clientePtr *int64
	if raw := q.Get("cliente_id"); raw != "" {
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || n <= 0 {
			m.responderFallo(w, r, dominio.DatosInvalidos("Ese cliente no es válido."))
			return
		}
		clientePtr = &n
	}

	ventas, err := m.svc.ListarVentasDelPeriodo(r.Context(), q.Get("desde"), q.Get("hasta"), servicio.FiltroVentas{
		NumeroTicket: numPtr, TotalCentavos: totalPtr, Limite: limite,
		Medio: dominio.MedioPago(strings.ToUpper(q.Get("medio"))), ClienteID: clientePtr,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]ventaResumenSalida, 0, len(ventas))
	for _, v := range ventas {
		medios := make([]string, 0, len(v.Medios))
		for _, md := range v.Medios {
			medios = append(medios, string(md))
		}
		out = append(out, ventaResumenSalida{
			Medios:             medios,
			Factura:            string(v.Factura),
			FacturaOmitida:     v.Fiscal.Omitida,
			ID:                 v.ID,
			NumeroTicket:       v.NumeroTicket,
			TurnoID:            v.TurnoID,
			DispositivoID:      v.DispositivoID,
			ClienteID:          v.ClienteID,
			ClienteNombre:      v.ClienteNombre,
			FechaHora:          db.Fecha(v.FechaHora),
			TotalFinalCentavos: int64(v.TotalFinalCentavos),
			DevueltoCentavos:   int64(v.DevueltoCentavos),
			RemanenteCentavos:  int64(v.RemanenteCentavos),
			Estado:             string(v.Estado),
		})
	}
	servidor.ResponderJSON(w, http.StatusOK, respuestaListarVentas{Ventas: out})
}

func (m *manejador) detalleVenta(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Esa venta no es válida."))
		return
	}
	det, err := m.svc.DetalleVenta(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}

	pagos := make([]pagoSalida, 0, len(det.Pagos))
	for _, p := range det.Pagos {
		pagos = append(pagos, salidaPago(p))
	}
	devs := make([]devolucionSalida, 0, len(det.Devoluciones))
	for _, d := range det.Devoluciones {
		devs = append(devs, salidaDevolucion(d))
	}
	medios := make(map[string]int64, len(det.MediosRemanentes))
	for k, v := range det.MediosRemanentes {
		medios[string(k)] = int64(v)
	}
	itemsDev := make([]itemDevolvibleSalida, 0, len(det.ItemsDevolvibles))
	for _, it := range det.ItemsDevolvibles {
		itemsDev = append(itemsDev, itemDevolvibleSalida{
			ItemID:               it.ItemID,
			Tipo:                 string(it.Tipo),
			Descripcion:          it.Descripcion,
			CantidadMilesimas:    int64(it.CantidadMilesimas),
			DevueltoMilesimas:    int64(it.DevueltoMilesimas),
			DisponibleMilesimas:  int64(it.DisponibleMilesimas),
			NetoPropioCentavos:   int64(it.NetoPropioCentavos),
			AjusteGlobalCentavos: int64(it.AjusteGlobalCentavos),
			ValorTotalCentavos:   int64(it.ValorTotalCentavos),
		})
	}

	var refacturable dinero.Centavos
	if m.refact != nil {
		if refacturable, err = m.refact.RefacturableDeVenta(r.Context(), id); err != nil {
			m.responderFallo(w, r, err)
			return
		}
	}

	servidor.ResponderJSON(w, http.StatusOK, respuestaDetalleVenta{
		Venta:             salidaVenta(&det.Venta),
		Pagos:             pagos,
		Devoluciones:      devs,
		RemanenteCentavos: int64(det.RemanenteCentavos),
		MediosRemanentes:  medios,
		ItemsDevolvibles:  itemsDev,

		RefacturableCentavos: int64(refacturable),
	})
}

type itemDevolucionEntrada struct {
	ItemID            *int64 `json:"item_id"`
	CantidadMilesimas *int64 `json:"cantidad_milesimas"`
}

type tramoDevolucionEntrada struct {
	Medio          *string `json:"medio"`
	MontoCentavos  *int64  `json:"monto_centavos"`
	ComprobanteID  *int64  `json:"comprobante_id"`
	SinNotaCredito *bool   `json:"sin_nota_credito"`
}

type registrarDevolucionEntrada struct {
	Motivo *string                  `json:"motivo"`
	Total  *bool                    `json:"total"`
	Items  []itemDevolucionEntrada  `json:"items"`
	Tramos []tramoDevolucionEntrada `json:"tramos"`
	PIN    *registro.Secreto        `json:"pin"`

	ClaveSolicitud *string `json:"clave_solicitud"`
}

type medioDevolucionSalida struct {
	Medio         string `json:"medio"`
	MontoCentavos int64  `json:"monto_centavos"`
}

type previaDevolucionSalida struct {
	MontoCentavos            int64                   `json:"monto_centavos"`
	PagadoCentavos           int64                   `json:"pagado_centavos"`
	DescuentoPerdidoCentavos int64                   `json:"descuento_perdido_centavos"`
	Medios                   []medioDevolucionSalida `json:"medios"`
	NotaCredito              bool                    `json:"nota_credito"`
}

// leerTramos valida los tramos de una devolución o de su previa.
func leerTramos(entrada []tramoDevolucionEntrada) ([]dominio.TramoDevolucion, error) {
	tramos := make([]dominio.TramoDevolucion, 0, len(entrada))
	for _, tr := range entrada {
		if tr.Medio == nil || tr.MontoCentavos == nil {
			return nil, dominio.DatosInvalidos("Cada tramo de devolución necesita medio y monto.")
		}
		t := dominio.TramoDevolucion{
			Medio:         dominio.MedioPago(*tr.Medio),
			MontoCentavos: dinero.Centavos(*tr.MontoCentavos),
		}
		if tr.ComprobanteID != nil {
			if *tr.ComprobanteID <= 0 {
				return nil, dominio.DatosInvalidos("Esa factura no es válida.")
			}
			t.ComprobanteID = *tr.ComprobanteID
		}
		if tr.SinNotaCredito != nil {
			t.SinNotaCredito = *tr.SinNotaCredito
		}
		if t.SinNotaCredito && t.ComprobanteID != 0 {
			return nil, dominio.DatosInvalidos("Elegí una factura o marcá \"Sin nota de crédito\", no las dos.")
		}
		tramos = append(tramos, t)
	}
	return tramos, nil
}

// previaDevolucion responde cuánto daría la devolución marcada, sin registrarla (T-NUE-160, RN-18).
func (m *manejador) previaDevolucion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Esa venta no es válida."))
		return
	}
	var e struct {
		Total  *bool                    `json:"total"`
		Items  []itemDevolucionEntrada  `json:"items"`
		Tramos []tramoDevolucionEntrada `json:"tramos"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Total == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de la devolución no son válidos."))
		return
	}
	p := servicio.PreviaDevolucionPedido{VentaID: id, Total: *e.Total}
	for _, it := range e.Items {
		if it.ItemID == nil || it.CantidadMilesimas == nil {
			m.responderFallo(w, r, dominio.DatosInvalidos("Cada ítem a devolver necesita id y cantidad."))
			return
		}
		p.Items = append(p.Items, dominio.ItemDevolucionSolicitado{ItemID: *it.ItemID, CantidadMilesimas: dinero.Milesimas(*it.CantidadMilesimas)})
	}
	if p.Tramos, err = leerTramos(e.Tramos); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	pr, err := m.svc.PreviaDevolucion(r.Context(), p)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	medios := make([]medioDevolucionSalida, 0, len(pr.Medios))
	for _, t := range pr.Medios {
		medios = append(medios, medioDevolucionSalida{Medio: string(t.Medio), MontoCentavos: int64(t.MontoCentavos)})
	}
	servidor.ResponderJSON(w, http.StatusOK, previaDevolucionSalida{
		MontoCentavos: int64(pr.MontoCentavos), PagadoCentavos: int64(pr.PagadoCentavos),
		DescuentoPerdidoCentavos: int64(pr.DescuentoPerdidoCentavos), Medios: medios, NotaCredito: pr.NotaCredito,
	})
}

func (m *manejador) registrarDevolucion(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		m.responderFallo(w, r, dominio.DatosInvalidos("Esa venta no es válida."))
		return
	}
	var e registrarDevolucionEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Motivo == nil || e.Total == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Los datos de la devolución no son válidos."))
		return
	}

	if e.ClaveSolicitud == nil {
		m.responderFallo(w, r, errFaltaClave)
		return
	}

	items := make([]dominio.ItemDevolucionSolicitado, 0, len(e.Items))
	for _, it := range e.Items {
		if it.ItemID == nil || it.CantidadMilesimas == nil {
			m.responderFallo(w, r, dominio.DatosInvalidos("Cada ítem a devolver necesita id y cantidad."))
			return
		}
		items = append(items, dominio.ItemDevolucionSolicitado{
			ItemID:            *it.ItemID,
			CantidadMilesimas: dinero.Milesimas(*it.CantidadMilesimas),
		})
	}

	tramos, err := leerTramos(e.Tramos)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}

	var pin registro.Secreto
	if e.PIN != nil {
		pin = *e.PIN
	}

	res, err := m.svc.RegistrarDevolucion(r.Context(), servicio.DevolverVentaPedido{
		VentaID: id,
		Motivo:  *e.Motivo,
		Total:   *e.Total,
		Items:   items,
		Tramos:  tramos,
		PIN:     pin,

		ClaveSolicitud: e.ClaveSolicitud,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}

	notas := make([]notaCreditoSalida, 0, len(res.NotasCredito))
	for _, n := range res.NotasCredito {
		notas = append(notas, notaCreditoSalida{ID: n.ID, ComprobanteID: n.ComprobanteID, MontoCentavos: int64(n.MontoCentavos), Estado: n.Estado})
	}
	servidor.ResponderJSON(w, estadoDevolucion(res), respuestaDevolucion{
		Devolucion:   salidaDevolucion(res.Devolucion),
		Venta:        salidaVenta(res.Venta),
		AbrirCajon:   res.AbrirCajon,
		Repetida:     res.Repetida,
		NotasCredito: notas,
		Aviso:        res.Aviso,
	})
}

type devolverSenaEnvaseEntrada struct {
	Tipo          *string           `json:"tipo"`
	MontoCentavos *int64            `json:"monto_centavos"`
	Motivo        *string           `json:"motivo"`
	PIN           *registro.Secreto `json:"pin"`

	ClaveSolicitud *string `json:"clave_solicitud"`
}

func (m *manejador) devolverSenaEnvase(w http.ResponseWriter, r *http.Request) {
	var e devolverSenaEnvaseEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.Tipo == nil || e.MontoCentavos == nil || e.Motivo == nil {
		m.responderFallo(w, r, dominio.DatosInvalidos("Faltan datos para devolver la seña o envase."))
		return
	}
	if e.ClaveSolicitud == nil {
		m.responderFallo(w, r, errFaltaClave)
		return
	}
	var pin registro.Secreto
	if e.PIN != nil {
		pin = *e.PIN
	}
	res, err := m.svc.DevolverSenaEnvaseSinTicket(r.Context(), servicio.DevolverSenaEnvasePedido{
		Tipo:          dominio.TipoItem(*e.Tipo),
		MontoCentavos: dinero.Centavos(*e.MontoCentavos),
		Motivo:        *e.Motivo,
		PIN:           pin,

		ClaveSolicitud: e.ClaveSolicitud,
	})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, estadoDevolucion(res), respuestaDevolucion{
		Devolucion:   salidaDevolucion(res.Devolucion),
		AbrirCajon:   res.AbrirCajon,
		Repetida:     res.Repetida,
		NotasCredito: []notaCreditoSalida{},
	})
}
