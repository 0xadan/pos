package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/servidor"
)

// comprobanteSalida es el comprobante para la caja (RF-55). No lleva los campos doc_tipo ni doc_nro, pero url_qr sí
// contiene el documento del receptor dentro del JSON en base64 (formato de ARCA, ADR 0043): quien recibe el enlace lo
// puede decodificar.
type comprobanteSalida struct {
	ID            int64   `json:"id"`
	TipoCbte      int     `json:"tipo_cbte"`
	PuntoVenta    int     `json:"punto_venta"`
	Numero        *int64  `json:"numero"`
	FechaCbte     *string `json:"fecha_cbte"`
	MontoCentavos int64   `json:"monto_centavos"`
	Estado        string  `json:"estado"`
	CAE           *string `json:"cae"`
	CAEVto        *string `json:"cae_vto"`
	Entrega       *string `json:"entrega"`
	CUIT          string  `json:"cuit"`
	RazonSocial   string  `json:"razon_social"`
	URLQR         *string `json:"url_qr"`
	// T-PC3-07 (RF-38): medio y pago de la factura, la factura que anula una NC, y lo que suman las NC con CAE.
	Medio          *string         `json:"medio"`
	PagoID         *int64          `json:"pago_id"`
	CbteAsociadoID *int64          `json:"cbte_asociado_id"`
	Asociado       *asociadoSalida `json:"asociado"`
	NCConCAE       int64           `json:"nc_con_cae_centavos"`
	SaldoCentavos  *int64          `json:"saldo_centavos"` // monto − NC con CAE; null en una NC
	// DelCobroRecibido: la factura es de un cobro recibido unido a un pago de la venta (solo con con_cobro=1).
	DelCobroRecibido bool `json:"del_cobro_recibido,omitempty"`
}

type asociadoSalida struct {
	TipoCbte   int   `json:"tipo_cbte"`
	PuntoVenta int   `json:"punto_venta"`
	Numero     int64 `json:"numero"`
}

func aSalida(c servicio.ComprobanteVenta) comprobanteSalida {
	s := comprobanteSalida{ID: c.ID, TipoCbte: c.TipoCbte, PuntoVenta: c.PuntoVenta, MontoCentavos: int64(c.MontoCentavos),
		Estado: string(c.Estado), CUIT: c.CUIT, RazonSocial: c.RazonSocial}
	if c.Numero > 0 {
		n := c.Numero
		s.Numero = &n
	}
	if !c.FechaCbte.IsZero() {
		f := c.FechaCbte.Format("2006-01-02")
		s.FechaCbte = &f
	}
	if c.CAE != "" {
		cae, vto := c.CAE, c.CAEVto
		s.CAE, s.CAEVto = &cae, &vto
	}
	if c.Entrega != "" {
		e := string(c.Entrega)
		s.Entrega = &e
	}
	if c.URLQR != "" {
		u := c.URLQR
		s.URLQR = &u
	}
	if c.Medio != "" {
		m := c.Medio
		s.Medio = &m
	}
	if c.PagoID > 0 {
		p := c.PagoID
		s.PagoID = &p
	}
	if c.CbteAsociadoID > 0 {
		a := c.CbteAsociadoID
		s.CbteAsociadoID = &a
	}
	if c.Asociado != nil {
		s.Asociado = &asociadoSalida{TipoCbte: c.Asociado.Tipo, PuntoVenta: c.Asociado.PtoVta, Numero: c.Asociado.Nro}
	}
	s.NCConCAE = int64(c.NCConCAE)
	if c.TipoCbte != 13 {
		saldo := int64(c.MontoCentavos - c.NCConCAE)
		s.SaldoCentavos = &saldo
	}
	return s
}

// GET /api/fiscal/comprobantes?venta_id=N[&con_cobro=1]: con con_cobro suma, al final, las facturas que ya tenían los
// cobros recibidos unidos a la venta.
func (m *manejador) listarComprobantes(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.URL.Query().Get("venta_id"), 10, 64)
	if err != nil || id <= 0 {
		m.cuerpoInvalido(w)
		return
	}
	lista, err := m.svc.ComprobantesDeVenta(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]comprobanteSalida, 0, len(lista))
	for _, c := range lista {
		out = append(out, aSalida(c))
	}
	if r.URL.Query().Get("con_cobro") == "1" {
		deCobros, err := m.svc.FacturasDeCobrosDeVenta(r.Context(), id)
		if err != nil {
			m.responderFallo(w, r, err)
			return
		}
		for _, c := range deCobros {
			s := aSalida(c)
			s.DelCobroRecibido = true
			out = append(out, s)
		}
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// PUT /api/fiscal/comprobantes/{id}/entrega {"entrega":"DIGITAL"|"RECHAZADO"}
func (m *manejador) registrarEntrega(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		servidor.ResponderError(w, http.StatusNotFound, dominio.CodigoNoExiste, dominio.ErrComprobanteNoExiste.Mensaje)
		return
	}
	var e struct {
		Entrega string `json:"entrega"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		m.responderFallo(w, r, dominio.ErrEntregaInvalida)
		return
	}
	if err := m.svc.RegistrarEntrega(r.Context(), id, dominio.Entrega(e.Entrega)); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	c, err := m.svc.ComprobanteDe(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, aSalida(c))
}
