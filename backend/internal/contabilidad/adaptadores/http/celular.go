package http

import (
	"log/slog"
	"net/http"

	"pos/backend/internal/contabilidad/servicio"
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
		mux.HandleFunc("GET /api/celular/pagos-cuenta/{clave_solicitud}", m.pagoCuentaPorClave)
		mux.HandleFunc("GET /api/celular/copia/clientes", m.copiaClientes)
		mux.HandleFunc("GET /api/celular/tablero", m.tablero)
	}
}

func esCelular(r *http.Request) bool {
	d, ok := sesion.DispositivoDe(r.Context())
	return ok && d.Tipo == sesion.TipoPWA
}

// sinDatosPersonales borra el documento y el teléfono del cliente de lo que va a un celular (RNF-04); a la PC, no.
func sinDatosPersonales(r *http.Request, c *clienteSalida) {
	if esCelular(r) {
		c.DocNro, c.Telefono = nil, nil
	}
}

type pagoCuentaSalida struct {
	PagoID    int64 `json:"pago_id"`
	ClienteID int64 `json:"cliente_id"`
	// Medio es el del pago anotado: EFECTIVO, TRANSFERENCIA o QR.
	Medio                 string `json:"medio"`
	MontoCentavos         int64  `json:"monto_centavos"`
	QuedaDebiendoCentavos int64  `json:"queda_debiendo_centavos"`
}

// pagoCuentaPorClave es lo que el celular consulta tras un corte, antes de dejar cobrar de nuevo.
func (m *manejador) pagoCuentaPorClave(w http.ResponseWriter, r *http.Request) {
	res, hay, err := m.svc.PagoDeCuentaPorClave(r.Context(), r.PathValue("clave_solicitud"))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	if !hay {
		servidor.ResponderError(w, http.StatusNotFound, "pago_no_encontrado", "Ese pago no está registrado.")
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, pagoCuentaSalida{PagoID: res.Pago.ID, ClienteID: res.Movimiento.ClienteID,
		Medio: res.Pago.Medio, MontoCentavos: int64(res.Pago.MontoCentavos), QuedaDebiendoCentavos: int64(res.SaldoActualCentavos)})
}

type clienteCopiaSalida struct {
	ID     int64  `json:"id"`
	Nombre string `json:"nombre"`
	// Queda es lo que le queda del límite; null = sin límite.
	Queda *int64 `json:"queda_centavos"`
}

// copiaClientes es lo que el celular guarda de los clientes activos (RF-24): solo el nombre y cuánto les queda.
func (m *manejador) copiaClientes(w http.ResponseWriter, r *http.Request) {
	l, err := m.svc.ClientesParaCopia(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]clienteCopiaSalida, 0, len(l))
	for _, c := range l {
		s := clienteCopiaSalida{ID: c.ID, Nombre: c.Nombre}
		if c.LimiteCentavos > 0 {
			queda := int64(max(c.LimiteCentavos-c.SaldoCentavos, 0))
			s.Queda = &queda
		}
		out = append(out, s)
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"clientes": out})
}
