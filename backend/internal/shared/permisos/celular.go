package permisos

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

// Lo que puede pedir un celular (T-AND1-01). Al revés que en la caja, está cerrado por defecto: un patrón que no está en
// Celular no se atiende, ni al Dueño.

// Acceso es lo que pide una ruta abierta al celular. El cero es «no está abierta».
type Acceso int

const (
	Publica         Acceso = iota + 1 // sin vincular
	Vinculado                         // celular vinculado, con o sin operador
	ConOperador                       // Cajero, Encargado o Dueño elegido (el Encargado, además, por Encargado)
	SoloDueno                         // Dueño con su llave
	DuenoOEncargado                   // Dueño con su llave o Encargado
)

// Celular son los patrones exactos del mux abiertos al celular.
var Celular = map[string]Acceso{
	"GET /{$}":                         Publica,
	"GET /assets/":                     Publica,
	"GET /sw.js":                       Publica,
	"GET /celular/{archivo}":           Publica,
	"POST /api/celular/vincular":       Publica,
	"GET /api/celular/sesion":          Vinculado,
	"GET /api/celular/personas":        Vinculado,
	"POST /api/celular/operador":       Vinculado,
	"POST /api/celular/operador/salir": Vinculado,
	"GET /ws":                          Vinculado,

	// T-AND1-02, tanda 2: productos, escáner y etiquetas. Al Cajero se le sacan siempre los costos.
	"GET /api/productos":                        ConOperador,
	"GET /api/productos/{id}":                   ConOperador,
	"GET /api/productos/{id}/codigos":           ConOperador,
	"GET /api/productos/{id}/historial-precios": ConOperador,
	"GET /api/rubros":                           ConOperador,
	"GET /api/categorias":                       ConOperador,
	"GET /api/caja/consultor/{codigo}":          ConOperador,
	"GET /api/etiquetas":                        ConOperador,
	"POST /api/etiquetas":                       ConOperador,
	"GET /api/etiquetas/datos":                  ConOperador,
	"GET /api/etiquetas/modelos":                ConOperador,
	"GET /api/etiquetas/modelos/{id}":           ConOperador,
	"POST /api/etiquetas/imprimir":              ConOperador,
	"POST /api/etiquetas/imprimir-modelo":       ConOperador,
	"POST /api/etiquetas/{id}/descartar":        ConOperador,
	"GET /api/faltantes":                        ConOperador,
	"POST /api/productos/{id}/faltante":         ConOperador,
	"DELETE /api/productos/{id}/faltante":       ConOperador,
	"POST /api/celular/productos":               ConOperador,
	"POST /api/celular/productos/{id}/precio":   ConOperador,
	"GET /api/catalogo/ean/{codigo}":            ConOperador, // nombre sugerido; la foto sugerida queda en la PC
	// Los botones «+5 %»: calcula, no guarda.
	"POST /api/celular/productos/{id}/precio-subido": ConOperador,
	// «Vendido en 7 días» y «Sugerido $» de la ficha: solo el Dueño.
	"GET /api/productos/{id}/ventas-resumen": SoloDueno,
	"POST /api/catalogo/precio-sugerido":     SoloDueno,

	// Tanda 3: carteles de oferta. En la caja el Cajero tampoco entra; editar modelos queda en la PC. El
	// Encargado imprime solo de ofertas activas y vigentes (lo controla el servicio).
	"GET /api/ofertas/carteles":         DuenoOEncargado,
	"GET /api/ofertas/{id}/cartel":      SoloDueno,
	"GET /api/carteles":                 DuenoOEncargado,
	"GET /api/carteles/modelos":         SoloDueno,
	"GET /api/carteles/modelos/{id}":    SoloDueno,
	"GET /api/carteles/modelos-fijos":   SoloDueno,
	"POST /api/carteles/imprimir":       DuenoOEncargado,
	"POST /api/carteles/{id}/imprimir":  DuenoOEncargado,
	"POST /api/carteles/{id}/descartar": DuenoOEncargado,

	// T-AND3-02: publicar ofertas con Compartir (RF-57). Los diseños guardados quedan en la PC.
	"POST /api/ofertas/publicacion":          SoloDueno,
	"POST /api/ofertas/publicacion/texto-ia": SoloDueno,
	"POST /api/ofertas/{id}/publicada":       SoloDueno,

	// T-AND3-03: el tablero del Dueño (RF-79) y la ganancia estimada del día.
	"GET /api/celular/tablero":       SoloDueno,
	"GET /api/informes/rentabilidad": SoloDueno,

	// T-AND1-04: borradores de ofertas y pedidos y comparación de costos.
	"GET /api/celular/ofertas":                 DuenoOEncargado,
	"GET /api/celular/ofertas/{id}":            DuenoOEncargado,
	"POST /api/celular/ofertas/simular":        DuenoOEncargado,
	"POST /api/celular/ofertas":                DuenoOEncargado,
	"PUT /api/celular/ofertas/{id}":            DuenoOEncargado,
	"POST /api/celular/ofertas/{id}/descartar": DuenoOEncargado,
	"GET /api/celular/proveedores":             DuenoOEncargado,
	"GET /api/celular/pedidos":                 DuenoOEncargado,
	"GET /api/celular/pedidos/{id}":            DuenoOEncargado,
	"POST /api/celular/pedidos":                DuenoOEncargado,
	"PUT /api/celular/pedidos/{id}":            DuenoOEncargado,
	"POST /api/celular/pedidos/{id}/descartar": DuenoOEncargado,
	"GET /api/celular/productos/{id}/costos":   DuenoOEncargado,
	"POST /api/celular/costos-vistos":          SoloDueno,       // T-AND2-02: la calculadora de pack (RF-42)
	"POST /api/catalogo/costo-con-impuestos":   DuenoOEncargado, // la cuenta del costo del alta (RF-92)

	// T-AND2-01: la copia de datos para consultar sin conexión (RF-24). Los costos van solo al Dueño.
	"GET /api/celular/copia/catalogo": ConOperador,
	"GET /api/celular/copia/ofertas":  ConOperador,
	"GET /api/celular/copia/cuentas":  ConOperador,
	"GET /api/celular/copia/clientes": ConOperador,

	// T-AND2-05: lo que se anotó sin conexión (RN-29). Qué puede subir cada uno lo controla el servicio.
	"POST /api/celular/anotaciones": ConOperador,

	// T-AND3-04: control de góndola (RF-96). Lo que se contesta sube como una anotación.
	"GET /api/celular/control-gondola": ConOperador,

	// T-AND3-05: conteo de stock (RF-97). Sin el Encargado, que no ve el stock. Aplicar pide el PIN del Dueño.
	"GET /api/celular/conteo":                 ConOperador,
	"GET /api/celular/conteo/productos/{id}":  ConOperador,
	"POST /api/celular/conteo/renglones":      ConOperador,
	"POST /api/celular/conteo/{id}/aplicar":   ConOperador,
	"POST /api/celular/conteo/{id}/descartar": ConOperador,

	// T-AND3-01: foto rápida de productos (RF-56). Sacarla y quitarle el fondo, el Dueño; en la ficha la ven todos.
	"POST /api/celular/productos/{id}/foto":      SoloDueno,
	"POST /api/productos/{id}/foto/quitar-fondo": SoloDueno,
	"POST /api/productos/{id}/foto/volver":       SoloDueno,
	"GET /api/productos/{id}/foto":               ConOperador,

	// T-AND2-03: compra encargada (RF-78). El Dueño la arma y la manda; quien compra baja las suyas y sube la boleta. Que
	// tenga el permiso (RF-94) y que sea la suya lo controla el servicio.
	"GET /api/reposicion":                  SoloDueno,
	"GET /api/pedidos/encargo/opciones":    SoloDueno,
	"POST /api/pedidos/{id}/encargar":      SoloDueno,
	"GET /api/pedidos/{id}/encargo":        SoloDueno,
	"GET /api/pedidos/{id}":                SoloDueno, // y al proveedor, por WhatsApp (RF-90)
	"POST /api/pedidos/{id}/enviar":        SoloDueno,
	"GET /api/celular/copia/compras":       ConOperador,
	"POST /api/celular/compras/{id}/fotos": ConOperador,

	// T-AND3-06: recibir un pedido (RF-98).
	"GET /api/celular/pedidos/enviados":              SoloDueno,
	"GET /api/celular/pedidos/{id}/recepcion":        SoloDueno,
	"POST /api/celular/pedidos/{id}/recepcion":       SoloDueno,
	"POST /api/celular/pedidos/{id}/recepcion/fotos": SoloDueno,

	// T-AND2-04: pasar a la caja las ventas hechas sin sistema (RN-28). Avisar cuántas hay no necesita que entre nadie. El
	// Encargado no vende.
	"POST /api/celular/ventas-sin-sistema/revisar":   ConOperador,
	"POST /api/celular/ventas-sin-sistema/pasar":     ConOperador,
	"PUT /api/celular/ventas-sin-sistema/pendientes": Vinculado,

	// Tanda 4: vender, con un solo medio. Sin QR pasado a mano, Point, espera, descuentos ni cajón.
	"GET /api/caja/busqueda":                              ConOperador,
	"GET /api/caja/ticket":                                ConOperador,
	"GET /api/caja/ticket/cobro-qr":                       ConOperador,
	"POST /api/caja/ticket/escanear":                      ConOperador,
	"POST /api/caja/ticket/productos":                     ConOperador,
	"POST /api/caja/ticket/pesables":                      ConOperador,
	"POST /api/caja/ticket/items/{id}/sumar":              ConOperador,
	"POST /api/caja/ticket/items/{id}/quitar":             ConOperador,
	"POST /api/caja/ticket/items/{id}/supr":               ConOperador,
	"POST /api/caja/ticket/cliente":                       ConOperador,
	"POST /api/caja/ticket/cobrar":                        ConOperador,
	"POST /api/caja/ticket/cancelar":                      ConOperador,
	"POST /api/caja/ticket/cobro-qr":                      ConOperador,
	"POST /api/caja/ticket/cobro-qr/verificar":            ConOperador,
	"POST /api/caja/ticket/cobro-qr/cancelar":             ConOperador,
	"POST /api/caja/ticket/cobro-transferencia":           ConOperador,
	"POST /api/caja/ticket/cobro-transferencia/confirmar": ConOperador,
	"GET /api/clientes":                                   ConOperador,
	"GET /api/clientes/{id}":                              ConOperador,
	"GET /api/celular/caja":                               ConOperador,
	"GET /api/celular/cuentas-cobro":                      ConOperador,
	"GET /api/celular/ventas/{id}":                        ConOperador,
	"POST /api/celular/ventas/{id}/imprimir":              ConOperador,
	// Tanda 5: clientes y deudas, cobros recibidos de lectura, notas del turno y avisos.
	"GET /api/clientes/deudores":                              ConOperador,
	"GET /api/clientes/{id}/movimientos":                      ConOperador,
	"GET /api/clientes/{id}/cobro-previa":                     ConOperador,
	"POST /api/clientes/{id}/pagos":                           ConOperador,
	"POST /api/clientes/{id}/pagos/{pago_id}/imprimir":        ConOperador,
	"POST /api/clientes/{id}/cobro-integrado":                 ConOperador,
	"GET /api/clientes/{id}/cobro-integrado":                  ConOperador,
	"POST /api/clientes/{id}/cobro-integrado/{iid}/verificar": ConOperador,
	"POST /api/clientes/{id}/cobro-integrado/{iid}/cancelar":  ConOperador,
	"POST /api/clientes/{id}/transferencia":                   ConOperador,
	"GET /api/clientes/{id}/transferencia":                    ConOperador,
	"POST /api/clientes/{id}/transferencia/{eid}/confirmar":   ConOperador,
	"POST /api/clientes/{id}/transferencia/{eid}/cancelar":    ConOperador,
	"POST /api/clientes/{id}/transferencia/{eid}/revisar":     ConOperador,
	"GET /api/cobros-recibidos":                               ConOperador,
	"POST /api/cobros-recibidos/actualizar":                   ConOperador,
	"GET /api/notas-turno":                                    ConOperador,
	"POST /api/notas-turno":                                   ConOperador,
	"POST /api/notas-turno/{id}/hecha":                        ConOperador,
	"GET /api/salud/avisos":                                   SoloDueno,
	"GET /api/celular/pagos-cuenta/{clave_solicitud}":         ConOperador,

	// T-AND1-03: el asistente (RF-82, RN-24), solo del Dueño. Armar ofertas con la respuesta y configurar la IA quedan en la PC.
	"GET /api/asistente/estado":              SoloDueno,
	"POST /api/asistente/mensajes":           SoloDueno,
	"POST /api/asistente/cancelar":           SoloDueno,
	"GET /api/asistente/conversaciones":      SoloDueno,
	"GET /api/asistente/conversaciones/{id}": SoloDueno,
	"GET /api/ia/estado":                     SoloDueno, // cuántas lecturas de boleta quedan
}

// EncabezadoLlave lleva la llave del Dueño que devolvió su PIN.
const EncabezadoLlave = sesion.EncabezadoLlave

const (
	msjNoVinculado    = "Este celular no está vinculado. Pedile un código al Dueño."
	msjSinOperador    = "Elegí quién sos y poné tu PIN."
	msjNoDesdeCelular = "Eso se hace en la PC del local."
)

// UsuariosCelular es lo que el middleware del celular necesita (lo cumple *usuarios.Servicio).
type UsuariosCelular interface {
	OperadorCelular(ctx context.Context, dispositivoID int64, llave registro.Secreto) (operador.Operador, error)
	OperadorCelularSinUso(ctx context.Context, dispositivoID int64, llave registro.Secreto) (operador.Operador, error)
}

// sola dice si la app lo pide sin que nadie la toque: no cuenta como uso para los 15 minutos del Dueño.
func sola(patron string) bool {
	return deCopia(patron) || patron == "POST /api/celular/anotaciones" || patron == "POST /api/celular/compras/{id}/fotos" ||
		patron == "POST /api/celular/productos/{id}/foto"
}

// deCopia dice si es la copia de datos (RF-24), que la app pide sola: no queda en la caché del
// navegador, donde no la alcanza el borrado del celular.
func deCopia(patron string) bool { return strings.HasPrefix(patron, "GET /api/celular/copia/") }

// AplicarCelular envuelve al mux de la entrada de celulares. Va detrás de sesion.IdentificarCelular. rutas es Celular
// (se recibe para probar los accesos que todavía no tienen rutas). Solo los accesos con operador lo miran: así Vinculado
// y /ws no reinician los 15 minutos del Dueño.
func AplicarCelular(u UsuariosCelular, rutas map[string]Acceso, mux *http.ServeMux) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, patron := mux.Handler(r)
		acceso := rutas[patron]
		if acceso == Publica {
			mux.ServeHTTP(w, r)
			return
		}
		d, ok := sesion.DispositivoDe(r.Context())
		if !ok || d.Tipo != sesion.TipoPWA {
			servidor.ResponderError(w, http.StatusUnauthorized, "celular_no_vinculado", msjNoVinculado)
			return
		}
		switch acceso {
		case Vinculado:
			mux.ServeHTTP(w, r)
			return
		case ConOperador, SoloDueno, DuenoOEncargado:
		default:
			servidor.ResponderError(w, http.StatusForbidden, "no_desde_celular", msjNoDesdeCelular)
			return
		}
		quienPide := u.OperadorCelular
		if sola(patron) {
			quienPide = u.OperadorCelularSinUso
		}
		if deCopia(patron) {
			w.Header().Set("Cache-Control", "no-store")
		}
		if acceso == SoloDueno { // ganancias, costos, conversaciones: que no queden en el teléfono
			w.Header().Set("Cache-Control", "no-store")
		}
		op, err := quienPide(r.Context(), d.ID, registro.Secreto(r.Header.Get(EncabezadoLlave)))
		switch {
		case errors.Is(err, operador.ErrSinOperador):
			servidor.ResponderError(w, http.StatusForbidden, "sin_operador", msjSinOperador)
			return
		case err != nil:
			servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
			return
		}
		r = r.WithContext(operador.Con(r.Context(), op))
		switch op.Rol {
		case operador.RolDueno:
			mux.ServeHTTP(w, r)
		case operador.RolCajero:
			if acceso != ConOperador {
				servidor.ResponderError(w, http.StatusForbidden, "sin_permiso", msjSinPermiso)
				return
			}
			atenderCajero(w, r, mux, patron)
		case operador.RolEncargado:
			if !Encargado[patron] {
				servidor.ResponderError(w, http.StatusForbidden, "sin_permiso", msjNoEncargado)
				return
			}
			atenderEncargado(w, r, mux)
		default:
			servidor.ResponderError(w, http.StatusForbidden, "sin_permiso", msjSinPermiso)
		}
	})
}
