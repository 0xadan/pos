package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type transferenciaAElegirSalida struct {
	PagoID        int64                 `json:"pago_id"`
	VentaID       *int64                `json:"venta_id"`
	NumeroTicket  *int64                `json:"numero_ticket"`
	Cliente       string                `json:"cliente"`
	CuentaNombre  string                `json:"cuenta_nombre"`
	MontoCentavos int64                 `json:"monto_centavos"`
	Creado        string                `json:"creado"`
	Candidatos    []cobroRecibidoSalida `json:"candidatos"`
	SinSistema    bool                  `json:"sin_sistema"` // de una venta hecha sin sistema (RN-28)
}

// GET /api/transferencias-a-elegir: pagos cuya factura espera que se elija su cobro recibido (ADR 0084).
func (m *manejador) transferenciasAElegir(w http.ResponseWriter, r *http.Request) {
	lista, err := m.svc.TransferenciasAElegir(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]transferenciaAElegirSalida, 0, len(lista))
	for _, t := range lista {
		cs := make([]cobroRecibidoSalida, 0, len(t.Candidatos))
		for _, c := range t.Candidatos {
			cs = append(cs, salidaCobro(c))
		}
		out = append(out, transferenciaAElegirSalida{PagoID: t.PagoID, VentaID: t.VentaID, NumeroTicket: t.NumeroTicket, Cliente: t.Cliente,
			CuentaNombre: t.CuentaNombre, MontoCentavos: int64(t.Monto), Creado: db.Fecha(t.CreadoEn), Candidatos: cs, SinSistema: t.SinSistema})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"transferencias": out})
}

// POST /api/transferencias-a-elegir/{pago}: {"cobro_id": 12} o {"ninguna": true}, con "pin". Uno de los dos, nunca
// vacío. Solo el Dueño, con su PIN (RN-21; ADR 0084, enmienda): vacío vale con el Dueño verificado.
func (m *manejador) elegirTransferencia(w http.ResponseWriter, r *http.Request) {
	var e struct {
		CobroID *int64           `json:"cobro_id"`
		Ninguna bool             `json:"ninguna"`
		PIN     registro.Secreto `json:"pin"`
	}
	id, err := strconv.ParseInt(r.PathValue("pago"), 10, 64)
	if err != nil || id <= 0 || servidor.LeerJSON(w, r, &e) != nil || (e.CobroID != nil) == e.Ninguna {
		m.responderFallo(w, r, dominio.DatosInvalidos("Elegí una transferencia o «Ninguna de estas»."))
		return
	}
	if err := m.svc.ElegirTransferencia(r.Context(), id, e.CobroID, e.PIN); err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"ok": true})
}
