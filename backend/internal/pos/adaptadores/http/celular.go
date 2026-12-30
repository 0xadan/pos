package http

import (
	"log/slog"
	"net/http"
	"strconv"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

// RutasCelular son las rutas propias del celular (T-AND1-02): las registra solo su entrada, la caja no las tiene.
func RutasCelular(svc *servicio.Servicio, logger *slog.Logger) servidor.Registrador {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("POST /api/celular/ventas-sin-sistema/revisar", m.revisarSinSistema)
		mux.HandleFunc("POST /api/celular/ventas-sin-sistema/pasar", m.pasarSinSistema)
		mux.HandleFunc("PUT /api/celular/ventas-sin-sistema/pendientes", m.pendientesSinSistema)
		mux.HandleFunc("GET /api/celular/caja", m.cajaCelular)
		mux.HandleFunc("GET /api/celular/ventas/{id}", m.ventaCelular)
		mux.HandleFunc("POST /api/celular/ventas/{id}/imprimir", m.imprimirVentaCelular)
	}
}

// reglasDeCelular dice si el cobro viene de un celular. Desde ahí es obligatorio decir qué venta y por cuánto se está
// cobrando: sin eso, un pedido demorado podría cobrar otro ticket.
func reglasDeCelular(r *http.Request, ventaID, total *int64) (bool, error) {
	d, ok := sesion.DispositivoDe(r.Context())
	if !ok || d.Tipo != sesion.TipoPWA {
		return false, nil
	}
	if ventaID == nil || total == nil {
		return true, dominio.DatosInvalidos("Falta la venta o el total del cobro.")
	}
	return true, nil
}

type balanzaSalida struct {
	Prefijos     []string `json:"prefijos"`
	PLUDigitos   int      `json:"plu_digitos"`
	Valor        string   `json:"valor"`
	ValorDigitos int      `json:"valor_digitos"`
	Decimales    int      `json:"decimales"`
}

type cajaCelularSalida struct {
	TurnoAbierto    bool `json:"turno_abierto"`
	Fiado           bool `json:"fiado_habilitado"`
	ControlarLotes  bool `json:"controlar_lotes"`
	AgruparEscaneos bool `json:"agrupar_escaneos"`
	// Para leer sin conexión las etiquetas de la balanza (RF-95); null: no se leen.
	Balanza *balanzaSalida `json:"balanza"`
}

func (m *manejador) cajaCelular(w http.ResponseWriter, r *http.Request) {
	c, err := m.svc.CajaCelular(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := cajaCelularSalida{TurnoAbierto: c.TurnoAbierto, Fiado: c.Fiado, ControlarLotes: c.ControlarLotes, AgruparEscaneos: c.AgruparEscaneos}
	if b := c.Balanza; b != nil {
		out.Balanza = &balanzaSalida{Prefijos: b.Prefijos, PLUDigitos: b.PLUDigitos, Valor: b.Valor, ValorDigitos: b.ValorDigitos, Decimales: b.Decimales}
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// idDeVenta lee {id}; uno que no es un número no existe.
func idDeVenta(r *http.Request) int64 {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		return 0
	}
	return id
}

type ventaCelularSalida struct {
	VentaID        int64  `json:"venta_id"`
	NumeroTicket   int64  `json:"numero_ticket"`
	Estado         string `json:"estado"`
	TotalCentavos  int64  `json:"total_centavos"`
	VueltoCentavos int64  `json:"vuelto_centavos"`
	Medio          string `json:"medio"`
}

func (m *manejador) ventaCelular(w http.ResponseWriter, r *http.Request) {
	v, err := m.svc.EstadoVentaCelular(r.Context(), idDeVenta(r))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, ventaCelularSalida{VentaID: v.VentaID, NumeroTicket: v.NumeroTicket,
		Estado: string(v.Estado), TotalCentavos: int64(v.TotalCentavos), VueltoCentavos: int64(v.VueltoCentavos), Medio: v.Medio})
}

func (m *manejador) imprimirVentaCelular(w http.ResponseWriter, r *http.Request) {
	res, err := m.svc.ImprimirVentaCelular(r.Context(), idDeVenta(r))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusAccepted, respuestaReimprimir{NumeroTicket: res.NumeroTicket})
}
