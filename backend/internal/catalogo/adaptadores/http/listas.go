package http

import (
	"net/http"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/servidor"
)

// Comparación de listas de corredores (T-PC6-01, RF-17, RN-17): solo lectura de cotizaciones
// guardadas; funciona sin internet y sin IA.

type cotizacionSalida struct {
	ID                    int64  `json:"id"`
	ProveedorID           int64  `json:"proveedor_id"`
	ProveedorNombre       string `json:"proveedor_nombre"`
	CodigoProveedor       string `json:"codigo_proveedor"`
	Descripcion           string `json:"descripcion"`
	UnidadesPorPack       int64  `json:"unidades_por_pack"`
	PrecioCostoCentavos   int64  `json:"precio_costo_centavos"`
	CostoUnitarioCentavos int64  `json:"costo_unitario_centavos"`
	VigenciaDesde         string `json:"vigencia_desde"`
	ConfianzaPB           int    `json:"confianza_pb"`
	EsMejor               bool   `json:"es_mejor"`
	PreciosConIVA         *bool  `json:"precios_con_iva"`
	Estimado              bool   `json:"estimado"`
	CostoVisto            bool   `json:"costo_visto"`
}

type comparacionSalida struct {
	ProductoID                 int64              `json:"producto_id"`
	ProductoNombre             string             `json:"producto_nombre"`
	ProductoTipo               string             `json:"producto_tipo"`
	CostoActualCentavos        int64              `json:"costo_actual_centavos"`
	CostoActualReal            bool               `json:"costo_actual_real"`
	MejorProveedorID           int64              `json:"mejor_proveedor_id"`
	MejorCostoUnitarioCentavos int64              `json:"mejor_costo_unitario_centavos"`
	DiferenciaMaxCentavos      int64              `json:"diferencia_max_centavos"`
	DiferenciaMaxPB            *int64             `json:"diferencia_max_pb"`
	CantidadProveedores        int                `json:"cantidad_proveedores"`
	Cotizaciones               []cotizacionSalida `json:"cotizaciones"`
}

// compararListas: GET /api/compras/listas/comparar?producto_id=&q= (solo Dueño, lo aplica permisos).
func (m *manejador) compararListas(w http.ResponseWriter, r *http.Request) {
	producto, ok := enteroParam(w, r, "producto_id")
	if !ok {
		return
	}
	res, hayMas, err := m.svc.CompararListasPagina(r.Context(), servicio.FiltroComparacion{ProductoID: producto, Texto: r.URL.Query().Get("q")})
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]comparacionSalida, 0, len(res))
	for _, c := range res {
		s := comparacionSalida{
			ProductoID: c.ProductoID, ProductoNombre: c.ProductoNombre, ProductoTipo: string(c.ProductoTipo),
			CostoActualCentavos: int64(c.CostoActualCentavos), CostoActualReal: c.CostoActualReal,
			MejorProveedorID: c.MejorProveedorID, MejorCostoUnitarioCentavos: int64(c.MejorCostoUnitarioCentavos),
			DiferenciaMaxCentavos: int64(c.DiferenciaMaxCentavos), CantidadProveedores: c.CantidadProveedores,
			Cotizaciones: make([]cotizacionSalida, 0, len(c.Cotizaciones)),
		}
		if c.DiferenciaMaxPB != nil {
			v := int64(*c.DiferenciaMaxPB)
			s.DiferenciaMaxPB = &v
		}
		for _, k := range c.Cotizaciones {
			s.Cotizaciones = append(s.Cotizaciones, cotizacionSalida{
				ID: k.ID, ProveedorID: k.ProveedorID, ProveedorNombre: k.ProveedorNombre, CodigoProveedor: k.CodigoProveedor,
				Descripcion: k.Descripcion, UnidadesPorPack: k.UnidadesPorPack, PrecioCostoCentavos: int64(k.PrecioCostoCentavos),
				CostoUnitarioCentavos: int64(k.CostoUnitarioCentavos), VigenciaDesde: k.VigenciaDesde,
				ConfianzaPB: k.ConfianzaPB, EsMejor: k.EsMejor,
				PreciosConIVA: k.PreciosConIVA, Estimado: k.Estimado, CostoVisto: k.CostoVisto,
			})
		}
		out = append(out, s)
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"productos": out, "hay_mas": hayMas})
}

// listasCargadas: GET /api/compras/listas (T-NUE-37): la última lista de cada proveedor.
func (m *manejador) listasCargadas(w http.ResponseWriter, r *http.Request) {
	res, err := m.svc.ListasCargadas(r.Context())
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(res))
	for _, c := range res {
		out = append(out, map[string]any{
			"proveedor_id": c.ProveedorID, "proveedor_nombre": c.ProveedorNombre, "vigencia_desde": c.VigenciaDesde,
			"productos": c.ItemsGuardados, "precios_con_iva": c.PreciosConIVA,
		})
	}
	servidor.ResponderJSON(w, http.StatusOK, map[string]any{"listas": out})
}
