package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/servidor"
)

// proveedorEntrada es el cuerpo de POST y PUT (todos los campos; los
// opcionales como null).
type proveedorEntrada struct {
	Nombre     string  `json:"nombre"`
	CUIT       *string `json:"cuit"`
	Telefono   *string `json:"telefono"`
	Contacto   *string `json:"contacto"`
	DiasVisita *string `json:"dias_visita"`
	Notas      *string `json:"notas"`
}

var camposProveedor = map[string]bool{
	"nombre": false, "cuit": true, "telefono": true, "contacto": true, "dias_visita": true, "notas": true,
}

func (e proveedorEntrada) datos() dominio.DatosProveedor {
	return dominio.DatosProveedor{
		Nombre: e.Nombre, CUIT: e.CUIT, Telefono: e.Telefono, Contacto: e.Contacto,
		DiasVisita: e.DiasVisita, Notas: e.Notas,
	}
}

type proveedorSalida struct {
	ID         int64   `json:"id"`
	Nombre     string  `json:"nombre"`
	CUIT       *string `json:"cuit"`
	Telefono   *string `json:"telefono"`
	Contacto   *string `json:"contacto"`
	DiasVisita *string `json:"dias_visita"`
	Notas      *string `json:"notas"`
	Activo     bool    `json:"activo"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
	DeletedAt  *string `json:"deleted_at"`
}

func salidaProveedor(p dominio.Proveedor) proveedorSalida {
	return proveedorSalida{
		ID: p.ID, Nombre: p.Nombre, CUIT: p.CUIT, Telefono: p.Telefono, Contacto: p.Contacto,
		DiasVisita: p.DiasVisita, Notas: p.Notas, Activo: p.Activo,
		CreatedAt: fecha(p.CreatedAt), UpdatedAt: fecha(p.UpdatedAt), DeletedAt: fechaNula(p.DeletedAt),
	}
}

func (m *manejador) listarProveedores(w http.ResponseWriter, r *http.Request) {
	bajas, ok := booleano(w, r, "incluir_bajas")
	if !ok {
		return
	}
	ps, err := m.svc.Proveedores(r.Context(), bajas)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]proveedorSalida, 0, len(ps))
	for _, p := range ps {
		out = append(out, salidaProveedor(p))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

func (m *manejador) verProveedor(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	p, err := m.svc.Proveedor(r.Context(), id)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaProveedor(p))
}

func (m *manejador) crearProveedor(w http.ResponseWriter, r *http.Request) {
	var e proveedorEntrada
	if !leerCompleto(w, r, &e, camposProveedor) {
		return
	}
	p, err := m.svc.CrearProveedor(r.Context(), e.datos())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, salidaProveedor(p))
}

func (m *manejador) modificarProveedor(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e proveedorEntrada
	if !leerCompleto(w, r, &e, camposProveedor) {
		return
	}
	p, err := m.svc.ModificarProveedor(r.Context(), id, e.datos())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaProveedor(p))
}

func (m *manejador) bajaProveedor(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.BajaProveedor(r.Context(), id))
	}
}

func (m *manejador) reactivarProveedor(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.ReactivarProveedor(r.Context(), id))
	}
}
