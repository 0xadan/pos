package http

import (
	"net/http"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type comisionSalida struct {
	ID           int64  `json:"id"`
	Medio        string `json:"medio"`
	Cuotas       *int   `json:"cuotas"`
	ComisionPB   int64  `json:"comision_pb"`
	VigenteDesde string `json:"vigente_desde"`
	UsuarioID    int64  `json:"usuario_id"`
	CreatedAt    string `json:"created_at"`
}

func salidaComision(c dominio.ComisionCobro) comisionSalida {
	return comisionSalida{ID: c.ID, Medio: c.Medio, Cuotas: c.Cuotas, ComisionPB: int64(c.ComisionPB),
		VigenteDesde: db.Fecha(c.VigenteDesde), UsuarioID: c.UsuarioID, CreatedAt: db.Fecha(c.CreatedAt)}
}

type comisionEntrada struct {
	Medio        string            `json:"medio"`
	Cuotas       *int              `json:"cuotas"`
	ComisionPB   *int64            `json:"comision_pb"`
	VigenteDesde *string           `json:"vigente_desde"`
	PIN          *registro.Secreto `json:"pin"`
}

// GET /api/cuentas-cobro/{id}/comisiones: vigentes hoy e historial (RN-26).
func (m *manejador) listarComisiones(w http.ResponseWriter, r *http.Request) {
	id, ok := leerID(w, r)
	if !ok {
		return
	}
	h, err := m.svc.ListarComisiones(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	vigentes := make([]comisionSalida, 0, len(h.Vigentes))
	for _, c := range h.Vigentes {
		vigentes = append(vigentes, salidaComision(c))
	}
	historial := make([]comisionSalida, 0, len(h.Historial))
	for _, c := range h.Historial {
		historial = append(historial, salidaComision(c))
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"vigentes": vigentes, "historial": historial})
}

// POST /api/cuentas-cobro/{id}/comisiones: agrega una fila con PIN (RN-26, RN-21).
func (m *manejador) cargarComision(w http.ResponseWriter, r *http.Request) {
	var e comisionEntrada
	id, ok := m.leerPedidoMP(w, r, &e)
	if !ok {
		return
	}
	d := dominio.DatosComision{Medio: e.Medio, Cuotas: e.Cuotas, ComisionPB: -1}
	if e.ComisionPB != nil {
		d.ComisionPB = *e.ComisionPB
	}
	if e.VigenteDesde != nil {
		t, ok := dominio.ParsearDiaLocal(*e.VigenteDesde)
		if !ok {
			m.responderFallo(w, r, dominio.DatosInvalidos("Esa fecha no es válida."))
			return
		}
		d.VigenteDesde = &t
	}
	c, err := m.svc.CargarComision(r.Context(), id, d, leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaComision(c))
}
