package permisos

import (
	"net/http"
	"strings"
)

// El Encargado (RF-99, RN-30) usa solo el celular y con su propia lista, cerrada: ve precios y costos, nunca ganancias
// ni ventas. No se deriva de lo del Cajero.

const msjNoEncargado = "Un encargado no puede hacer esto."

// Encargado son los patrones que puede pedir un Encargado. Para ese rol manda solo este mapa, sobre rutas que Celular
// abre con operador.
var Encargado = map[string]bool{
	"GET /api/productos":                             true,
	"GET /api/productos/{id}":                        true,
	"GET /api/productos/{id}/codigos":                true,
	"GET /api/productos/{id}/historial-precios":      true,
	"GET /api/rubros":                                true,
	"GET /api/categorias":                            true,
	"GET /api/caja/consultor/{codigo}":               true,
	"GET /api/catalogo/ean/{codigo}":                 true,
	"GET /api/faltantes":                             true,
	"POST /api/productos/{id}/faltante":              true,
	"DELETE /api/productos/{id}/faltante":            true,
	"POST /api/celular/productos":                    true,
	"POST /api/celular/productos/{id}/precio":        true,
	"POST /api/celular/productos/{id}/precio-subido": true,
	"GET /api/etiquetas":                             true,
	"POST /api/etiquetas":                            true,
	"GET /api/etiquetas/datos":                       true,
	"GET /api/etiquetas/modelos":                     true,
	"GET /api/etiquetas/modelos/{id}":                true,
	"POST /api/etiquetas/imprimir":                   true,
	"POST /api/etiquetas/imprimir-modelo":            true,
	"POST /api/etiquetas/{id}/descartar":             true,
	"GET /api/ofertas/carteles":                      true,
	"GET /api/carteles":                              true,
	"POST /api/carteles/imprimir":                    true,
	"POST /api/carteles/{id}/imprimir":               true,
	"POST /api/carteles/{id}/descartar":              true,
	"GET /api/productos/{id}/foto":                   true,
	"POST /api/celular/anotaciones":                  true, // sin notas del turno ni costos vistos ni fotos
	"GET /api/celular/control-gondola":               true,
	"GET /api/celular/copia/catalogo":                true,
	"GET /api/celular/copia/ofertas":                 true,
	"GET /api/celular/ofertas":                       true,
	"GET /api/celular/ofertas/{id}":                  true,
	"POST /api/celular/ofertas/simular":              true,
	"POST /api/celular/ofertas":                      true,
	"PUT /api/celular/ofertas/{id}":                  true,
	"POST /api/celular/ofertas/{id}/descartar":       true,
	"GET /api/celular/proveedores":                   true,
	"GET /api/celular/pedidos":                       true,
	"GET /api/celular/pedidos/{id}":                  true,
	"POST /api/celular/pedidos":                      true,
	"PUT /api/celular/pedidos/{id}":                  true,
	"POST /api/celular/pedidos/{id}/descartar":       true,
	"GET /api/celular/productos/{id}/costos":         true,
	"POST /api/catalogo/costo-con-impuestos":         true,
}

// palabrasDeGanancia: toda clave que contenga una se le saca al Encargado, a cualquier nivel.
var palabrasDeGanancia = []string{"margen", "ganancia", "rentabilidad", "vendid", "ventas_", "facturad"}

func esClaveDeGanancia(k string) bool {
	k = strings.ToLower(k)
	for _, p := range palabrasDeGanancia {
		if strings.Contains(k, p) {
			return true
		}
	}
	return false
}

// atenderEncargado deja pasar lo que manda (los costos solo los acepta el alta; las demás rutas decodifican estricto)
// y filtra lo que recibe.
func atenderEncargado(w http.ResponseWriter, r *http.Request, mux *http.ServeMux) {
	fw := &filtrador{ResponseWriter: w, sacar: esClaveDeGanancia}
	mux.ServeHTTP(fw, r)
	fw.terminar()
}
