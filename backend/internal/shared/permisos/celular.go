package permisos

import (
	"context"
	"errors"
	"net/http"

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
	Publica     Acceso = iota + 1 // sin vincular
	Vinculado                     // celular vinculado, con o sin operador
	ConOperador                   // Cajero o Dueño elegido
	SoloDueno                     // Dueño con su llave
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

	// Tanda 3: carteles de oferta. En la caja el Cajero tampoco entra; publicar y editar modelos quedan en la PC.
	"GET /api/ofertas/carteles":         SoloDueno,
	"GET /api/ofertas/{id}/cartel":      SoloDueno,
	"GET /api/carteles":                 SoloDueno,
	"GET /api/carteles/modelos":         SoloDueno,
	"GET /api/carteles/modelos/{id}":    SoloDueno,
	"GET /api/carteles/modelos-fijos":   SoloDueno,
	"POST /api/carteles/imprimir":       SoloDueno,
	"POST /api/carteles/{id}/imprimir":  SoloDueno,
	"POST /api/carteles/{id}/descartar": SoloDueno,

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
}

// AplicarCelular envuelve al mux de la entrada de celulares. Va detrás de sesion.IdentificarCelular. rutas es Celular
// (se recibe para probar los accesos que todavía no tienen rutas). Solo ConOperador y SoloDueno miran al operador: así
// Vinculado y /ws no reinician los 15 minutos del Dueño.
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
		case ConOperador, SoloDueno:
		default:
			servidor.ResponderError(w, http.StatusForbidden, "no_desde_celular", msjNoDesdeCelular)
			return
		}
		op, err := u.OperadorCelular(r.Context(), d.ID, registro.Secreto(r.Header.Get(EncabezadoLlave)))
		switch {
		case errors.Is(err, operador.ErrSinOperador):
			servidor.ResponderError(w, http.StatusForbidden, "sin_operador", msjSinOperador)
			return
		case err != nil:
			servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", msjErrorInterno)
			return
		case acceso == SoloDueno && op.Rol != operador.RolDueno:
			servidor.ResponderError(w, http.StatusForbidden, "sin_permiso", msjSinPermiso)
			return
		}
		r = r.WithContext(operador.Con(r.Context(), op))
		if op.Rol == operador.RolDueno {
			mux.ServeHTTP(w, r)
			return
		}
		// Cualquier rol que no sea el Dueño recibe lo del Cajero.
		atenderCajero(w, r, mux, patron)
	})
}
