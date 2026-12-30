package http

import (
	"net/http"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type etiquetaSalida struct {
	ID         int64   `json:"id"`
	ProductoID int64   `json:"producto_id"`
	Nombre     string  `json:"nombre"`
	Motivo     string  `json:"motivo"`
	Estado     string  `json:"estado"`
	ImpresaEn  *string `json:"impresa_en"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
	// T-DIS-04
	Pesable                bool   `json:"pesable"`
	PrecioCentavos         *int64 `json:"precio_centavos"`
	PrecioAnteriorCentavos *int64 `json:"precio_anterior_centavos"`
	// T-PC6-09
	Origen          string `json:"origen"`
	AsistentePasoID *int64 `json:"asistente_paso_id"`
}

func salidaEtiqueta(e dominio.Etiqueta) etiquetaSalida {
	centavos := func(c *dinero.Centavos) *int64 {
		if c == nil {
			return nil
		}
		v := int64(*c)
		return &v
	}
	return etiquetaSalida{e.ID, e.ProductoID, e.Nombre, string(e.Motivo), string(e.Estado),
		fechaNula(e.ImpresaEn), fecha(e.CreatedAt), fecha(e.UpdatedAt),
		e.Pesable, centavos(e.PrecioCentavos), centavos(e.PrecioAnteriorCentavos), e.Origen, e.AsistentePasoID}
}

// etiquetaEncolada es la respuesta de POST /api/etiquetas.
type etiquetaEncolada struct {
	etiquetaSalida
	YaEstaba bool `json:"ya_estaba"`
}

// listarEtiquetas: GET /api/etiquetas?estado=&producto_id= (por defecto PENDIENTE y todos los productos). RF-15.
func (m *manejador) listarEtiquetas(w http.ResponseWriter, r *http.Request) {
	estado := dominio.EtiquetaPendiente
	if v := r.URL.Query().Get("estado"); v != "" {
		estado = dominio.EstadoEtiqueta(v)
	}
	producto, ok := enteroParam(w, r, "producto_id")
	if !ok {
		return
	}
	ls, err := m.svc.Etiquetas(r.Context(), estado)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]etiquetaSalida, 0, len(ls))
	for _, e := range ls {
		if producto != 0 && e.ProductoID != producto {
			continue
		}
		out = append(out, salidaEtiqueta(e))
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// encolarEntrada: {producto_id} o {codigo}, uno solo.
type encolarEntrada struct {
	ProductoID *int64  `json:"producto_id"`
	Codigo     *string `json:"codigo"`
}

// encolarEtiqueta agrega una etiqueta a mano (MANUAL). RF-15, decisión 4.
func (m *manejador) encolarEtiqueta(w http.ResponseWriter, r *http.Request) {
	var e encolarEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return
	}
	var (
		et  dominio.Etiqueta
		err error
	)
	switch {
	case e.ProductoID != nil && e.Codigo == nil:
		if *e.ProductoID <= 0 {
			invalido(w, "Ese producto no es válido.")
			return
		}
		et, err = m.svc.EncolarEtiqueta(r.Context(), *e.ProductoID)
	case e.Codigo != nil && e.ProductoID == nil && *e.Codigo != "":
		et, err = m.svc.EncolarEtiquetaPorCodigo(r.Context(), *e.Codigo)
	default:
		invalido(w, "Mandá el producto o el código, uno solo.")
		return
	}
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusCreated, etiquetaEncolada{salidaEtiqueta(et), et.YaEstaba})
}

func (m *manejador) descartarEtiqueta(w http.ResponseWriter, r *http.Request) {
	if id, ok := idDe(w, r); ok {
		m.sinCuerpo(w, r, m.svc.DescartarEtiqueta(r.Context(), id))
	}
}

type imprimirEntrada struct {
	IDs *[]int64 `json:"ids"`
}

type imprimirSalida struct {
	Impresas  []int64 `json:"impresas"`
	FallidaID *int64  `json:"fallida_id"`
	Mensaje   string  `json:"mensaje"`
}

// imprimirEtiquetas imprime las pedidas; una falla de la impresora no es un
// error HTTP (hueco 13). RF-15.
func (m *manejador) imprimirEtiquetas(w http.ResponseWriter, r *http.Request) {
	var e imprimirEntrada
	if err := servidor.LeerJSON(w, r, &e); err != nil || e.IDs == nil {
		invalido(w, "Elegí al menos una etiqueta.")
		return
	}
	res, err := m.svc.ImprimirEtiquetas(r.Context(), *e.IDs)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := imprimirSalida{Impresas: res.Impresas, Mensaje: res.Mensaje}
	if out.Impresas == nil {
		out.Impresas = []int64{}
	}
	if res.FallidaID != 0 {
		out.FallidaID = &res.FallidaID
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}
