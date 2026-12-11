package http

import (
	"net/http"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
)

type conectarMPEntrada struct {
	Token *registro.Secreto `json:"token"`
	PIN   *registro.Secreto `json:"pin"`
}

type cajaMPEntrada struct {
	SucursalID    string            `json:"sucursal_id"`
	ExternalPosID string            `json:"external_pos_id"`
	PIN           *registro.Secreto `json:"pin"`
}

type sucursalMPSalida struct {
	ID     string `json:"id"`
	Nombre string `json:"nombre"`
}

type cajaMPSalida struct {
	ExternalID string `json:"external_id"`
	Nombre     string `json:"nombre"`
	SucursalID string `json:"sucursal_id"`
	Modo       string `json:"modo"`
}

type terminalMPEntrada struct {
	TerminalID string            `json:"terminal_id"`
	PIN        *registro.Secreto `json:"pin"`
}

type terminalMPSalida struct {
	ID         string `json:"id"`
	SucursalID string `json:"sucursal_id"`
	Modo       string `json:"modo"`
}

// leerPedidoMP toma el id de la ruta y, si e no es nil, el cuerpo JSON.
func (m *manejador) leerPedidoMP(w http.ResponseWriter, r *http.Request, e any) (int64, bool) {
	id, ok := leerID(w, r)
	if !ok {
		return 0, false
	}
	if e != nil {
		if err := servidor.LeerJSON(w, r, e); err != nil {
			m.responderFallo(w, r, dominio.DatosInvalidos("Los datos enviados no son válidos."))
			return 0, false
		}
	}
	return id, true
}

func (m *manejador) responderMP(w http.ResponseWriter, r *http.Request, res servicio.ResultadoMP, err error) {
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	avisos := append([]string{}, res.Avisos...) // nunca null
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuenta": salidaCuenta(res.Cuenta), "avisos": avisos})
}

func (m *manejador) conectarMP(w http.ResponseWriter, r *http.Request) {
	var e conectarMPEntrada
	id, ok := m.leerPedidoMP(w, r, &e)
	if !ok {
		return
	}
	res, err := m.svc.ConectarMP(r.Context(), id, leerPIN(e.Token), leerPIN(e.PIN))
	m.responderMP(w, r, res, err)
}

func (m *manejador) verificarMP(w http.ResponseWriter, r *http.Request) {
	id, ok := m.leerPedidoMP(w, r, &struct{}{})
	if !ok {
		return
	}
	res, err := m.svc.VerificarMP(r.Context(), id)
	m.responderMP(w, r, res, err)
}

func (m *manejador) sucursalesMP(w http.ResponseWriter, r *http.Request) {
	id, ok := m.leerPedidoMP(w, r, nil)
	if !ok {
		return
	}
	lista, err := m.svc.SucursalesMP(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]sucursalMPSalida, 0, len(lista))
	for _, s := range lista {
		out = append(out, sucursalMPSalida{ID: s.ID, Nombre: s.Nombre})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"sucursales": out})
}

func (m *manejador) cajasMP(w http.ResponseWriter, r *http.Request) {
	id, ok := m.leerPedidoMP(w, r, nil)
	if !ok {
		return
	}
	lista, err := m.svc.CajasMP(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]cajaMPSalida, 0, len(lista))
	for _, c := range lista {
		out = append(out, cajaMPSalida{ExternalID: c.ExternalID, Nombre: c.Nombre, SucursalID: c.SucursalID, Modo: c.Modo})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cajas": out})
}

func (m *manejador) elegirCajaMP(w http.ResponseWriter, r *http.Request) {
	var e cajaMPEntrada
	id, ok := m.leerPedidoMP(w, r, &e)
	if !ok {
		return
	}
	res, err := m.svc.ElegirCajaMP(r.Context(), id, e.SucursalID, e.ExternalPosID, leerPIN(e.PIN))
	m.responderMP(w, r, res, err)
}

func (m *manejador) quitarMP(w http.ResponseWriter, r *http.Request) {
	var e pinEntrada
	id, ok := m.leerPedidoMP(w, r, &e)
	if !ok {
		return
	}
	c, err := m.svc.QuitarMP(r.Context(), id, leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuenta": salidaCuenta(c)})
}

func (m *manejador) terminalesMP(w http.ResponseWriter, r *http.Request) {
	id, ok := m.leerPedidoMP(w, r, nil)
	if !ok {
		return
	}
	lista, err := m.svc.ListarTerminalesMP(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]terminalMPSalida, 0, len(lista))
	for _, t := range lista {
		out = append(out, terminalMPSalida{ID: t.ID, SucursalID: t.SucursalID, Modo: t.Modo})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"terminales": out})
}

func (m *manejador) guardarTerminalMP(w http.ResponseWriter, r *http.Request) {
	var e terminalMPEntrada
	id, ok := m.leerPedidoMP(w, r, &e)
	if !ok {
		return
	}
	c, err := m.svc.GuardarTerminalMP(r.Context(), id, e.TerminalID, leerPIN(e.PIN))
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"cuenta": salidaCuenta(c)})
}
