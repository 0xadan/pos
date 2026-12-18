package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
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
	// RF-92: los tres juntos o ninguno (opcionales en POST y PUT).
	CostoSinImpuestos *bool  `json:"costo_sin_impuestos"`
	IVAPB             *int64 `json:"iva_pb"`
	OtrosImpuestosPB  *int64 `json:"otros_impuestos_pb"`
}

var camposProveedor = map[string]bool{
	"nombre": false, "cuit": true, "telefono": true, "contacto": true, "dias_visita": true, "notas": true,
}

// camposImpuestos son los opcionales de POST y PUT de proveedor (RF-92).
var camposImpuestos = []string{"costo_sin_impuestos", "iva_pb", "otros_impuestos_pb"}

// datos arma los datos del proveedor; false con la respuesta ya escrita si
// vino solo una parte de la preferencia de impuestos.
func (e proveedorEntrada) datos(w http.ResponseWriter) (dominio.DatosProveedor, bool) {
	d := dominio.DatosProveedor{
		Nombre: e.Nombre, CUIT: e.CUIT, Telefono: e.Telefono, Contacto: e.Contacto,
		DiasVisita: e.DiasVisita, Notas: e.Notas,
	}
	if e.CostoSinImpuestos != nil || e.IVAPB != nil || e.OtrosImpuestosPB != nil {
		if e.CostoSinImpuestos == nil || e.IVAPB == nil || e.OtrosImpuestosPB == nil {
			invalido(w, "Mandá los tres datos de impuestos juntos.")
			return d, false
		}
		d.Impuestos = &dominio.PreferenciaImpuestos{CostoSinImpuestos: *e.CostoSinImpuestos,
			IVAPB: dinero.PuntosBasicos(*e.IVAPB), OtrosPB: dinero.PuntosBasicos(*e.OtrosImpuestosPB)}
	}
	return d, true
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

	CostoSinImpuestos bool  `json:"costo_sin_impuestos"`
	IVAPB             int64 `json:"iva_pb"`
	OtrosImpuestosPB  int64 `json:"otros_impuestos_pb"`
}

func salidaProveedor(p dominio.Proveedor) proveedorSalida {
	pref := dominio.PreferenciaPorDefecto()
	if p.Impuestos != nil {
		pref = *p.Impuestos
	}
	return proveedorSalida{
		CostoSinImpuestos: pref.CostoSinImpuestos, IVAPB: int64(pref.IVAPB), OtrosImpuestosPB: int64(pref.OtrosPB),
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
	if !leerCompleto(w, r, &e, camposProveedor, camposImpuestos...) {
		return
	}
	d, ok := e.datos(w)
	if !ok {
		return
	}
	p, err := m.svc.CrearProveedor(r.Context(), d)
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
	if !leerCompleto(w, r, &e, camposProveedor, camposImpuestos...) {
		return
	}
	d, ok := e.datos(w)
	if !ok {
		return
	}
	p, err := m.svc.ModificarProveedor(r.Context(), id, d)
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
