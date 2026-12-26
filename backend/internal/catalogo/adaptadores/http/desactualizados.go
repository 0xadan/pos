package http

import (
	"net/http"
	"strconv"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/servidor"
)

type desactualizadoSalida struct {
	ProductoID          int64   `json:"producto_id"`
	Nombre              string  `json:"nombre"`
	Marca               *string `json:"marca"`
	Referencia          *string `json:"referencia"`
	Tipo                string  `json:"tipo"`
	CategoriaID         int64   `json:"categoria_id"`
	CategoriaNombre     string  `json:"categoria_nombre"`
	RubroNombre         string  `json:"rubro_nombre"`
	PrecioVentaCentavos *int64  `json:"precio_venta_centavos"`
	PrecioKgCentavos    *int64  `json:"precio_kg_centavos"`
	PrecioActualizadoEn string  `json:"precio_actualizado_en"`
	DiasSinCambio       int     `json:"dias_sin_cambio"`
	CostoVariacionPB    *int64  `json:"costo_variacion_pb"`
}

type desactualizadosSalida struct {
	Dias               int                    `json:"dias"`
	ActualizadoAntesDe string                 `json:"actualizado_antes_de"`
	Total              int                    `json:"total"`
	Productos          []desactualizadoSalida `json:"productos"`
}

// enteroQuery lee un entero de la query dentro de [min, max]; ausente = def.
func enteroQuery(w http.ResponseWriter, r *http.Request, nombre string, def, min, max int) (int, bool) {
	v := r.URL.Query().Get(nombre)
	if v == "" {
		return def, true
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < min || n > max {
		invalido(w, "Ese número no es válido.")
		return 0, false
	}
	return n, true
}

func variacion(pb *dinero.PuntosBasicos) *int64 {
	if pb == nil {
		return nil
	}
	v := int64(*pb)
	return &v
}

// preciosDesactualizados: GET /api/productos/desactualizados (RF-45, solo Dueño).
func (m *manejador) preciosDesactualizados(w http.ResponseWriter, r *http.Request) {
	desde, ok := enteroQuery(w, r, "desde", 0, 0, 1<<31-1)
	if !ok {
		return
	}
	limite, ok := enteroQuery(w, r, "limite", 100, 1, MaxLimite)
	if !ok {
		return
	}
	// Sin «dias» (0) vale el plazo configurado.
	dias, ok := enteroQuery(w, r, "dias", 0, 1, servicio.MaxDiasDesactualizado)
	if !ok {
		return
	}
	var l servicio.ListaDesactualizados
	var err error
	if dias == 0 {
		l, err = m.svc.PreciosDesactualizados(r.Context(), desde, limite)
	} else {
		l, err = m.svc.PreciosDesactualizadosEn(r.Context(), dias, desde, limite)
	}
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := desactualizadosSalida{Dias: l.Dias, ActualizadoAntesDe: fecha(l.ActualizadoAntesDe), Total: l.Total,
		Productos: make([]desactualizadoSalida, 0, len(l.Productos))}
	for _, p := range l.Productos {
		out.Productos = append(out.Productos, desactualizadoSalida{
			ProductoID: p.ProductoID, Nombre: p.Nombre, Marca: p.Marca, Referencia: p.Referencia, Tipo: string(p.Tipo),
			CategoriaID: p.CategoriaID, CategoriaNombre: p.CategoriaNombre, RubroNombre: p.RubroNombre,
			PrecioVentaCentavos: plano(p.PrecioVentaCentavos), PrecioKgCentavos: plano(p.PrecioKgCentavos),
			PrecioActualizadoEn: fecha(p.PrecioActualizadoEn), DiasSinCambio: p.DiasSinCambio,
			CostoVariacionPB: variacion(p.CostoVariacionPB),
		})
	}
	servidor.ResponderJSON(w, http.StatusOK, out)
}

// notaVencimiento: PUT /api/productos/{id}/nota-vencimiento (RF-36).
func (m *manejador) notaVencimiento(w http.ResponseWriter, r *http.Request) {
	id, ok := idDe(w, r)
	if !ok {
		return
	}
	var e struct {
		Nota *string `json:"nota_vencimiento"`
	}
	if err := servidor.LeerJSON(w, r, &e); err != nil {
		invalido(w, "Hay un dato que no es válido.")
		return
	}
	p, err := m.svc.CambiarNotaVencimiento(r.Context(), id, e.Nota)
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	servidor.ResponderJSON(w, http.StatusOK, salidaProducto(p))
}
