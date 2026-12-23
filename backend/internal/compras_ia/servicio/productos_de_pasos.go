package servicio

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"

	"pos/backend/internal/compras_ia/dominio"
)

// maxProductosRespuesta acota los producto_ids de una respuesta.
const maxProductosRespuesta = 100

// ProductosDePasos devuelve los productos que aparecen en los resultados reales de las funciones (pasos OK), sin
// repetir y en orden. No mira el texto del modelo ni sus argumentos. Un resultado recortado no aporta.
func ProductosDePasos(pasos []dominio.PasoAsistente) []int64 {
	out := []int64{}
	vistos := map[int64]bool{}
	var recorrer func(v any)
	recorrer = func(v any) {
		switch x := v.(type) {
		case []any:
			for _, e := range x {
				recorrer(e)
			}
		case map[string]any:
			// historial y comparación de costos repiten el producto_id pedido aunque no haya datos.
			for _, lista := range []string{"cambios", "proveedores"} {
				if l, ok := x[lista].([]any); ok && len(l) == 0 {
					return
				}
			}
			if n, ok := x["producto_id"].(json.Number); ok {
				if id, err := n.Int64(); err == nil && id > 0 && !vistos[id] && len(out) < maxProductosRespuesta {
					vistos[id] = true
					out = append(out, id)
				}
			}
			for _, k := range slices.Sorted(maps.Keys(x)) {
				if k != "omitidos" {
					recorrer(x[k])
				}
			}
		}
	}
	for _, p := range pasos {
		var v any
		dec := json.NewDecoder(strings.NewReader(p.ResultadoJSON))
		dec.UseNumber()
		if p.Estado == dominio.PasoOK && dec.Decode(&v) == nil {
			recorrer(v)
		}
	}
	return out
}
