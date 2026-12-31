// Package http expone el catálogo por la API JSON (plan T-PC1-05, "API").
// Importes en *_centavos y márgenes en *_pb (enteros); fechas RFC 3339 UTC;
// errores {"error":{"codigo","mensaje"}}. Las rutas se montan bajo
// servidor.ProtegerOrigen (ADR 0003).
package http

import (
	"bytes"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"pos/backend/internal/shared/usuarios"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/servidor"
)

// manejador junta el servicio y el registro de errores internos.
type manejador struct {
	svc    *servicio.Servicio
	logger *slog.Logger
}

// Rutas devuelve el registrador de las rutas del catálogo; los errores
// internos van al registro por defecto de slog.
func Rutas(svc *servicio.Servicio) func(*http.ServeMux) {
	return RutasConRegistro(svc, nil)
}

// RutasConRegistro es Rutas con el registro del servidor (nil = slog.Default()).
func RutasConRegistro(svc *servicio.Servicio, logger *slog.Logger) func(*http.ServeMux) {
	if logger == nil {
		logger = slog.Default()
	}
	m := &manejador{svc: svc, logger: logger}
	return func(mux *http.ServeMux) {
		mux.HandleFunc("GET /api/rubros", m.listarRubros)
		mux.HandleFunc("POST /api/rubros", m.crearRubro)
		mux.HandleFunc("GET /api/rubros/{id}", m.verRubro)
		mux.HandleFunc("PUT /api/rubros/{id}", m.modificarRubro)
		mux.HandleFunc("POST /api/rubros/{id}/baja", m.bajaRubro)
		mux.HandleFunc("POST /api/rubros/{id}/reactivar", m.reactivarRubro)

		mux.HandleFunc("GET /api/categorias", m.listarCategorias)
		mux.HandleFunc("POST /api/categorias", m.crearCategoria)
		mux.HandleFunc("GET /api/categorias/{id}", m.verCategoria)
		mux.HandleFunc("PUT /api/categorias/{id}", m.modificarCategoria)
		mux.HandleFunc("POST /api/categorias/{id}/baja", m.bajaCategoria)
		mux.HandleFunc("POST /api/categorias/{id}/reactivar", m.reactivarCategoria)

		mux.HandleFunc("GET /api/productos", m.listarProductos)
		mux.HandleFunc("GET /api/productos/total", m.totalProductos)
		mux.HandleFunc("GET /api/productos/marcas", m.marcas)
		mux.HandleFunc("GET /api/productos/{id}/historial-precios", m.historialPrecios)
		mux.HandleFunc("GET /api/productos/{id}/ventas-resumen", m.resumenFicha)
		mux.HandleFunc("POST /api/productos", m.crearProducto)
		mux.HandleFunc("GET /api/productos/desactualizados", m.preciosDesactualizados)
		mux.HandleFunc("GET /api/productos/{id}", m.verProducto)
		mux.HandleFunc("PUT /api/productos/{id}/vencimiento", m.vencimiento)
		mux.HandleFunc("PUT /api/productos/{id}", m.modificarProducto)
		mux.HandleFunc("POST /api/productos/{id}/baja", m.bajaProducto)
		mux.HandleFunc("POST /api/productos/{id}/reactivar", m.reactivarProducto)
		mux.HandleFunc("GET /api/productos/{id}/historial", m.historial)
		// T-PC6-04: ajuste manual del stock (RF-19), solo Dueño verificado.
		mux.HandleFunc("POST /api/productos/{id}/stock/ajuste", m.ajustarStock)
		// T-NUE-137: cómo se llegó a ese stock (RF-19, propuesta 0133), solo Dueño.
		mux.HandleFunc("GET /api/productos/{id}/stock/movimientos", m.movimientosStock)

		// T-PC6-22: pendientes del rediseño de Productos (ADR 0086).
		mux.HandleFunc("GET /api/productos/para-revisar", m.paraRevisar)
		mux.HandleFunc("GET /api/productos/{id}/resumen-ventas", m.resumenVentas)
		mux.HandleFunc("POST /api/productos/{id}/stock/inicial", m.stockInicial)
		mux.HandleFunc("PUT /api/productos/{id}/stock-minimo", m.stockMinimo)
		mux.HandleFunc("GET /api/rubros/resumen", m.resumenRubros)
		mux.HandleFunc("PUT /api/rubros/{id}/ajustes", m.ajustesRubro)
		mux.HandleFunc("DELETE /api/rubros/{id}", m.borrarRubro)
		mux.HandleFunc("POST /api/grupos-precio/juntar", m.juntarEnGrupo)
		mux.HandleFunc("GET /api/grupos-precio/sugeridos", m.gruposSugeridos)
		mux.HandleFunc("GET /api/grupos-precio/costo-nuevo", m.gruposConCostoNuevo)

		// T-DIS-23: grupos de precio (RF-93, ADR 0081), solo Dueño.
		mux.HandleFunc("GET /api/grupos-precio", m.listarGruposPrecio)
		mux.HandleFunc("POST /api/grupos-precio", m.crearGrupoPrecio)
		mux.HandleFunc("GET /api/grupos-precio/{id}", m.verGrupoPrecio)
		mux.HandleFunc("PUT /api/grupos-precio/{id}", m.modificarGrupoPrecio)
		mux.HandleFunc("DELETE /api/grupos-precio/{id}", m.borrarGrupoPrecio)
		mux.HandleFunc("POST /api/grupos-precio/{id}/productos", m.sumarAGrupoPrecio)
		mux.HandleFunc("DELETE /api/grupos-precio/{id}/productos/{producto_id}", m.sacarDeGrupoPrecio)

		// T-PC5-11: sinónimos de búsqueda (RF-87).
		mux.HandleFunc("GET /api/sinonimos", m.listarSinonimos)
		mux.HandleFunc("POST /api/sinonimos", m.crearSinonimo)
		mux.HandleFunc("DELETE /api/sinonimos/{id}", m.quitarSinonimo)
		mux.HandleFunc("POST /api/sinonimos/{id}/activar", m.fijarSinonimo(true))
		mux.HandleFunc("POST /api/sinonimos/{id}/desactivar", m.fijarSinonimo(false))

		// T-PC5-04: foto del producto (RF-56).
		mux.HandleFunc("POST /api/productos/{id}/foto", m.subirFoto)
		mux.HandleFunc("GET /api/productos/{id}/foto", m.verFoto)
		mux.HandleFunc("DELETE /api/productos/{id}/foto", m.quitarFoto)
		mux.HandleFunc("POST /api/productos/{id}/foto/volver", m.volverFoto)
		// T-DIS-22: foto sugerida por una fuente de códigos (RF-12, ADR 0080). Solo el Dueño.
		mux.HandleFunc("POST /api/productos/{id}/foto/sugerida", m.usarFotoSugerida)
		mux.HandleFunc("POST /api/productos/{id}/foto/sugerida/buscar", m.buscarFotoSugerida)
		// Fotos de internet (ADR 0135). Solo el Dueño.
		mux.HandleFunc("GET /api/fotos-internet", m.responderBusquedaFotos)
		mux.HandleFunc("POST /api/fotos-internet/buscar", m.empezarBusquedaFotos)
		mux.HandleFunc("POST /api/fotos-internet/detener", m.detenerBusquedaFotos)
		mux.HandleFunc("GET /api/fotos-internet/por-revisar", m.fotosPorRevisar)
		mux.HandleFunc("POST /api/productos/{id}/foto/sugerida/descartar", m.descartarFotosSugeridas)

		// Parte b: códigos de barras (sin GET por ahora: T-PC1-10/20) y proveedores.
		mux.HandleFunc("GET /api/productos/{id}/codigos", m.codigosProducto)
		mux.HandleFunc("POST /api/productos/{id}/codigos", m.agregarCodigo)
		mux.HandleFunc("PUT /api/codigos/{codigo}", m.modificarCodigo)
		mux.HandleFunc("DELETE /api/codigos/{codigo}", m.quitarCodigo)

		mux.HandleFunc("GET /api/proveedores", m.listarProveedores)
		mux.HandleFunc("POST /api/proveedores", m.crearProveedor)
		mux.HandleFunc("GET /api/proveedores/{id}", m.verProveedor)
		mux.HandleFunc("PUT /api/proveedores/{id}", m.modificarProveedor)
		mux.HandleFunc("PUT /api/proveedores/{id}/impuestos", m.guardarImpuestosProveedor)
		mux.HandleFunc("PUT /api/proveedores/{id}/pedido-minimo", m.guardarPedidoMinimo)
		mux.HandleFunc("POST /api/proveedores/{id}/baja", m.bajaProveedor)
		mux.HandleFunc("POST /api/proveedores/{id}/reactivar", m.reactivarProveedor)

		// T-PC1-21: compras manuales (RF-65).
		mux.HandleFunc("GET /api/compras", m.listarCompras)
		mux.HandleFunc("POST /api/compras", m.registrarCompra)
		mux.HandleFunc("POST /api/compras/revisar-costos", m.revisarCostos)
		mux.HandleFunc("GET /api/compras/{id}", m.verCompra)
		mux.HandleFunc("POST /api/compras/{id}/aplicar-precios", m.aplicarPrecios)
		mux.HandleFunc("POST /api/compras/{id}/anular", m.anularCompra)
		mux.HandleFunc("POST /api/compras/{id}/pedido", m.cambiarPedidoCompra)
		mux.HandleFunc("POST /api/reposicion/asignar-proveedor", m.asignarProveedor)
		mux.HandleFunc("GET /api/proveedores/{id}/productos", m.productosDelProveedor)
		// T-PC6-01: comparación de listas de corredores (RF-17).
		mux.HandleFunc("GET /api/compras/listas", m.listasCargadas)
		mux.HandleFunc("GET /api/compras/listas/comparar", m.compararListas)

		// T-PC1-06: importador StarPOS (CSV).
		mux.HandleFunc("GET /api/catalogo/importar/starpos/config", m.configImportadorStarPOS)
		mux.HandleFunc("POST /api/catalogo/importar/starpos/analizar", m.analizarImportacionStarPOS)
		mux.HandleFunc("POST /api/catalogo/importar/starpos/previsualizar", m.previsualizarImportacionStarPOS)
		mux.HandleFunc("POST /api/catalogo/importar/starpos", m.importarStarPOS)
		mux.HandleFunc("POST /api/catalogo/importar/starpos/exportar", m.exportarResumenStarPOS)
		mux.HandleFunc("POST /api/productos/importar", m.subirListaProductos)

		// T-PC1-20: consulta de la API de códigos para el alta (RF-12).
		mux.HandleFunc("GET /api/catalogo/ean/{codigo}", m.consultarEAN)
		mux.HandleFunc("GET /api/catalogo/ean/{codigo}/foto-sugerida", m.verFotoSugerida)
		// T-PC1-20: aumento masivo, precio sugerido y cola de etiquetas (RF-13, RF-15, RF-40).
		mux.HandleFunc("POST /api/catalogo/aumento/previsualizar", m.previsualizarAumento)
		mux.HandleFunc("POST /api/catalogo/aumento", m.aplicarAumento)
		mux.HandleFunc("POST /api/catalogo/precio-sugerido", m.precioSugerido)
		mux.HandleFunc("POST /api/catalogo/costo-con-impuestos", m.costoConImpuestos)
		mux.HandleFunc("GET /api/etiquetas", m.listarEtiquetas)
		mux.HandleFunc("POST /api/etiquetas", m.encolarEtiqueta)
		mux.HandleFunc("POST /api/etiquetas/{id}/descartar", m.descartarEtiqueta)
		mux.HandleFunc("POST /api/etiquetas/imprimir", m.imprimirEtiquetas)
		// T-PC6-21: modelos de etiqueta del Dueño (RF-15, CP-76).
		mux.HandleFunc("GET /api/etiquetas/modelos", m.listarModelos)
		mux.HandleFunc("GET /api/etiquetas/modelos/{id}", m.verModelo)
		mux.HandleFunc("POST /api/etiquetas/modelos/validar", m.validarModelo)
		mux.HandleFunc("POST /api/etiquetas/modelos", m.subirModelo)
		mux.HandleFunc("POST /api/etiquetas/modelos/prueba", m.pruebaSVG)
		mux.HandleFunc("POST /api/etiquetas/modelos/{id}/predeterminado", m.predeterminarModelo)
		mux.HandleFunc("POST /api/etiquetas/modelos/{id}/baja", m.bajaModelo)
		mux.HandleFunc("POST /api/etiquetas/modelos/{id}/restaurar", m.restaurarModelo)
		mux.HandleFunc("POST /api/etiquetas/modelos/{id}/prueba", m.pruebaModelo)
		mux.HandleFunc("GET /api/etiquetas/datos", m.datosEtiquetas)
		mux.HandleFunc("POST /api/etiquetas/imprimir-modelo", m.imprimirConModelo)
		mux.HandleFunc("GET /api/productos/{id}/etiqueta", m.datosEtiquetaProducto)
		// T-DIS-14: modelos de cartel de oferta del Dueño (RF-16, ADR 0078).
		mux.HandleFunc("GET /api/carteles/modelos", m.listarModelosCartel)
		mux.HandleFunc("GET /api/carteles/modelos/{id}", m.verModeloCartel)
		mux.HandleFunc("POST /api/carteles/modelos/validar", m.validarModeloCartel)
		mux.HandleFunc("POST /api/carteles/modelos", m.subirModeloCartel)
		mux.HandleFunc("POST /api/carteles/modelos/prueba", m.pruebaCartelSVG)
		mux.HandleFunc("POST /api/carteles/modelos-fijos/prueba", m.pruebaCartelFijo)
		mux.HandleFunc("POST /api/carteles/modelos/{id}/baja", m.bajaModeloCartel)
		mux.HandleFunc("POST /api/carteles/modelos/{id}/prueba", m.pruebaModeloCartel)

		// T-PC4-01: exportación de PLU a la balanza (10.4).
		mux.HandleFunc("GET /api/balanza/plu/estado", m.estadoPLU)
		mux.HandleFunc("POST /api/balanza/plu/exportar", m.exportarPLU)

		// T-PC6-02: reposición y pedidos al proveedor (RF-18, RF-90), solo Dueño.
		mux.HandleFunc("GET /api/reposicion", m.verReposicion)
		// T-NUE-136: «Se acabó» (RF-18, RF-30), Cajero y Dueño.
		mux.HandleFunc("GET /api/faltantes", m.listarFaltantes)
		mux.HandleFunc("POST /api/productos/{id}/faltante", m.anotarFaltante)
		mux.HandleFunc("DELETE /api/productos/{id}/faltante", m.quitarFaltante)
		mux.HandleFunc("GET /api/pedidos", m.listarPedidos)
		mux.HandleFunc("POST /api/pedidos", m.crearPedido)
		mux.HandleFunc("GET /api/pedidos/{id}", m.verPedido)
		mux.HandleFunc("PUT /api/pedidos/{id}", m.modificarPedido)
		mux.HandleFunc("POST /api/pedidos/{id}/descartar", m.descartarPedido)
		mux.HandleFunc("POST /api/pedidos/{id}/enviar", m.enviarPedido)

		// T-PC6-03: agenda de proveedores (RF-90, RF-43), solo Dueño.
		mux.HandleFunc("GET /api/pedidos/{id}/comparacion", m.compararPedido)
		mux.HandleFunc("POST /api/pedidos/{id}/recibido", m.pedidoRecibido)
		mux.HandleFunc("POST /api/pedidos/{id}/anular", m.anularPedido)
		m.rutasEncargo(mux)
		m.rutasRecepcion(mux)
		mux.HandleFunc("GET /api/pagos-pendientes", m.listarPagosPendientes)
		mux.HandleFunc("POST /api/pagos-pendientes", m.altaPagoPendiente)
		mux.HandleFunc("GET /api/pagos-pendientes/avisos", m.avisosPagosPendientes)
		mux.HandleFunc("GET /api/pagos-pendientes/{id}", m.verPagoPendiente)
		mux.HandleFunc("POST /api/pagos-pendientes/{id}/pagado", m.pagoPagado)
		mux.HandleFunc("POST /api/pagos-pendientes/{id}/anular", m.anularPagoPendiente)
		mux.HandleFunc("POST /api/pagos-pendientes/{id}/reabrir", m.reabrirPagoPendiente)

		// T-PC1-07: aplicar lo confirmado de la categorización con IA.
		mux.HandleFunc("POST /api/catalogo/categorizacion/aplicar", m.aplicarCategorizacion)
	}
}

// estadoDe traduce el código de un error de dominio al estado HTTP.
func estadoDe(codigo string) int {
	switch codigo {
	case dominio.CodigoDatosInvalidos:
		return http.StatusBadRequest
	case dominio.CodigoNoExiste:
		return http.StatusNotFound
	case dominio.ErrPINFormato.Codigo:
		return http.StatusBadRequest
	case "pin_requerido":
		return http.StatusConflict
	case dominio.ErrPINIncorrecto.Codigo, dominio.ErrControlStockSoloDueno.Codigo, dominio.ErrGrupoSoloDueno.Codigo, dominio.ErrDuenoSinVerificar.Codigo, dominio.ErrSinPermisoCompras.Codigo:
		return http.StatusForbidden
	case dominio.CodigoArchivoMuyGrande, dominio.ErrModeloMuyGrande.Codigo, dominio.ErrImagenMuyGrande.Codigo:
		return http.StatusRequestEntityTooLarge
	case dominio.ErrImagenInvalida.Codigo, dominio.ErrModeloClasico.Codigo, dominio.ErrFotoInvalida.Codigo:
		return http.StatusBadRequest
	case dominio.CodigoExportacionPLUFallida:
		return http.StatusServiceUnavailable
	default:
		if strings.HasPrefix(codigo, "svg_") {
			return http.StatusBadRequest
		}
		return http.StatusConflict
	}
}

// responderFallo responde un error de dominio con su código o, si es otro
// error, 500 con un mensaje genérico y el detalle solo en el registro.
func (m *manejador) responderFallo(w http.ResponseWriter, r *http.Request, err error) {
	if usuarios.ResponderBloqueado(w, err) {
		return
	}
	if e, ok := errors.AsType[*dominio.Error](err); ok {
		servidor.ResponderError(w, estadoDe(e.Codigo), e.Codigo, e.Mensaje)
		return
	}
	m.logger.Error("catálogo: error interno", "metodo", r.Method, "ruta", r.URL.Path, "error", err)
	servidor.ResponderError(w, http.StatusInternalServerError, "error_interno", "Algo falló. Probá de nuevo.")
}

// invalido responde 400 datos_invalidos.
func invalido(w http.ResponseWriter, mensaje string) {
	servidor.ResponderError(w, http.StatusBadRequest, dominio.CodigoDatosInvalidos, mensaje)
}

// idDe lee el {id} de la ruta (entero positivo).
func idDe(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		invalido(w, "Ese número no es válido.")
		return 0, false
	}
	return id, true
}

// booleano lee un parámetro true/false (ausente = false).
func booleano(w http.ResponseWriter, r *http.Request, nombre string) (bool, bool) {
	v := r.URL.Query().Get(nombre)
	if v == "" {
		return false, true
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		invalido(w, "Usá true o false en "+nombre+".")
		return false, false
	}
	return b, true
}

// enteroParam lee un parámetro entero no negativo (ausente = 0).
func enteroParam(w http.ResponseWriter, r *http.Request, nombre string) (int64, bool) {
	v := r.URL.Query().Get(nombre)
	if v == "" {
		return 0, true
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		invalido(w, "El valor de "+nombre+" no es válido.")
		return 0, false
	}
	return n, true
}

// leerCompleto lee un cuerpo JSON que trae exactamente los campos indicados
// (PUT completo, resolución 7): si falta o sobra uno, datos_invalidos. El
// valor de campos dice si admite null. Los opcionales pueden faltar (y admiten null).
func leerCompleto(w http.ResponseWriter, r *http.Request, destino any, campos map[string]bool, opcionales ...string) bool {
	var crudo map[string]json.RawMessage
	if err := servidor.LeerJSON(w, r, &crudo); err != nil || crudo == nil {
		invalido(w, "Los datos enviados no son válidos.")
		return false
	}
	for k := range crudo {
		if _, ok := campos[k]; !ok && !slices.Contains(opcionales, k) {
			invalido(w, "Sobra el dato "+recortarClave(k)+".")
			return false
		}
	}
	for k, admiteNulo := range campos {
		v, ok := crudo[k]
		if !ok {
			invalido(w, "Falta el dato "+k+".")
			return false
		}
		if !admiteNulo && bytes.Equal(bytes.TrimSpace(v), []byte("null")) {
			invalido(w, "El dato "+k+" no puede ir vacío.")
			return false
		}
	}
	b, err := json.Marshal(crudo)
	if err == nil {
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.DisallowUnknownFields()
		err = dec.Decode(destino)
	}
	if err != nil {
		invalido(w, "Los datos enviados no son válidos.")
		return false
	}
	return true
}

// maxClave acota cuánto de una clave del cliente se repite en un mensaje.
const maxClave = 40

// recortarClave limita una clave que mandó el cliente (en caracteres, sin
// cortar una letra al medio) antes de devolverla en un mensaje.
func recortarClave(k string) string {
	if utf8.RuneCountInString(k) <= maxClave {
		return k
	}
	return string([]rune(k)[:maxClave]) + "…"
}

// fecha formatea una fecha en RFC 3339 UTC con milisegundos.
func fecha(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z07:00") }

// fechaNula formatea una fecha opcional (nil = null).
func fechaNula(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := fecha(*t)
	return &s
}

// sinCuerpo responde 204 o el error.
func (m *manejador) sinCuerpo(w http.ResponseWriter, r *http.Request, err error) {
	if err != nil {
		m.responderFallo(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
