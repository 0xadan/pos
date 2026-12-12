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
	return s
}

// GET /api/fiscal/comprobantes?venta_id=N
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
