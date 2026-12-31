// T-AND1-01 tanda 1: lo que puede pedir un celular (H1, H2, H3; RF-23, RF-26).
//
// Contrato:
//
//	type Acceso int; const Publica, Vinculado, ConOperador, SoloDueno (ninguno vale 0)
//	var Celular map[string]Acceso
//	const EncabezadoLlave = "X-Pos-Llave"
//	type UsuariosCelular interface{ OperadorCelular(ctx, dispositivoID int64, llave registro.Secreto) (operador.Operador, error) }
//	func AplicarCelular(u UsuariosCelular, rutas map[string]Acceso, mux *http.ServeMux) http.Handler
//
// OperadorCelular se llama solo en ConOperador y SoloDueno (así Vinculado y /ws no reinician los 15 minutos).
package permisos_test

import (
	"context"
	"errors"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

type celularFalso struct {
	op       operador.Operador
	err      error
	llamadas int
	sinUso   int
	llave    registro.Secreto
}

func (c *celularFalso) OperadorCelular(_ context.Context, disp int64, llave registro.Secreto) (operador.Operador, error) {
	c.llamadas++
	c.llave = llave
	op := c.op
	if c.err == nil {
		op.DispositivoID = disp
	}
	return op, c.err
}

func (c *celularFalso) OperadorCelularSinUso(_ context.Context, disp int64, llave registro.Secreto) (operador.Operador, error) {
	c.sinUso++
	c.llave = llave
	op := c.op
	op.DispositivoID = disp
	return op, c.err
}

// T-AND2-01: la app pide la copia sola. No le estira los 15 minutos al Dueño y no queda en la caché del navegador.
func TestCelular_LaCopiaNoCuentaComoUso(t *testing.T) {
	p := nuevoCelPrueba()
	d := &celularFalso{op: operador.Operador{UsuarioID: 1, Rol: "DUENO", DuenoVerificado: true}}
	w := p.pedir(t, d, "GET", "/api/celular/copia/catalogo", "", true)
	if w.Code != 200 || !p.corrio || d.sinUso != 1 || d.llamadas != 0 {
		t.Errorf("copia: %d, corrió %v, sin uso %d, con uso %d", w.Code, p.corrio, d.sinUso, d.llamadas)
	}
	if c := w.Header().Get("Cache-Control"); c != "no-store" {
		t.Errorf("Cache-Control = %q", c)
	}
	// T-AND2-05: lo anotado también sube solo.
	if w := p.pedir(t, d, "POST", "/api/celular/anotaciones", "", true); w.Code != 200 || d.sinUso != 2 || d.llamadas != 0 {
		t.Errorf("anotaciones: %d, sin uso %d, con uso %d", w.Code, d.sinUso, d.llamadas)
	}
	// T-AND2-03: las fotos de la boleta también.
	if w := p.pedir(t, d, "POST", "/api/celular/compras/7/fotos", "", true); w.Code != 200 || d.sinUso != 3 || d.llamadas != 0 {
		t.Errorf("foto: %d, sin uso %d, con uso %d", w.Code, d.sinUso, d.llamadas)
	}
	p.pedir(t, d, "GET", "/api/prueba/dueno", "", true)
	if d.sinUso != 3 || d.llamadas != 1 {
		t.Errorf("otra ruta: sin uso %d, con uso %d", d.sinUso, d.llamadas)
	}
}

var rutasPrueba = map[string]permisos.Acceso{
	"GET /{$}":                 permisos.Publica,
	"GET /api/prueba/publica":  permisos.Publica,
	"GET /api/prueba/vinc":     permisos.Vinculado,
	"GET /ws":                  permisos.Vinculado,
	"GET /api/prueba/operador": permisos.ConOperador, "POST /api/prueba/operador": permisos.ConOperador,
	"GET /api/prueba/dueno": permisos.SoloDueno, "POST /api/prueba/dueno": permisos.SoloDueno,
	"GET /api/cuits": permisos.ConOperador, // vedada al Cajero

	"GET /api/celular/copia/catalogo": permisos.ConOperador,
	"POST /api/celular/anotaciones":   permisos.ConOperador,

	"POST /api/celular/compras/{id}/fotos": permisos.ConOperador,
}

type celPrueba struct {
	mux    *http.ServeMux
	corrio bool
	cuerpo string
	op     operador.Operador
	hayOp  bool
}

func nuevoCelPrueba() *celPrueba {
	p := &celPrueba{mux: http.NewServeMux()}
	h := func(w http.ResponseWriter, r *http.Request) {
		p.corrio = true
		b, _ := io.ReadAll(r.Body)
		p.cuerpo = string(b)
		p.op, p.hayOp = operador.De(r.Context())
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"nombre":"Fiambre","costo_centavos":100,"items":[{"margen_pb":2500}]}`))
	}
	for patron := range rutasPrueba {
		p.mux.HandleFunc(patron, h)
	}
	p.mux.HandleFunc("GET /api/prueba/sin-listar", h)
	return p
}

func (p *celPrueba) pedir(t *testing.T, u *celularFalso, metodo, ruta, cuerpo string, vinculado bool) *httptest.ResponseRecorder {
	t.Helper()
	p.corrio, p.cuerpo, p.hayOp = false, "", false
	r := httptest.NewRequestWithContext(t.Context(), metodo, ruta, strings.NewReader(cuerpo))
	r.Header.Set("X-Pos-Llave", "llave-de-prueba")
	if vinculado {
		r = r.WithContext(sesion.ConDispositivo(r.Context(), sesion.Dispositivo{ID: 9, Nombre: "Celu", Tipo: "PWA"}))
	}
	w := httptest.NewRecorder()
	permisos.AplicarCelular(u, rutasPrueba, p.mux).ServeHTTP(w, r)
	return w
}

func esperar(t *testing.T, que string, p *celPrueba, w *httptest.ResponseRecorder, estado int, codigo string) {
	t.Helper()
	if w.Code != estado || codigoError(w) != codigo || p.corrio {
		t.Errorf("%s: %d %q, corrió %v; quiero %d %q sin correr", que, w.Code, codigoError(w), p.corrio, estado, codigo)
	}
}

// H1: sin operador, lo que pide operador da 403 sin_operador y el manejador no corre.
func TestCelular_SinOperador(t *testing.T) {
	p := nuevoCelPrueba()
	for _, ruta := range []string{"/api/prueba/operador", "/api/prueba/dueno", "/api/cuits"} {
		u := &celularFalso{err: operador.ErrSinOperador}
		esperar(t, "GET "+ruta, p, p.pedir(t, u, "GET", ruta, "", true), 403, "sin_operador")
		if ruta != "/api/cuits" {
			esperar(t, "POST "+ruta, p, p.pedir(t, u, "POST", ruta, `{}`, true), 403, "sin_operador")
		}
	}
	w := p.pedir(t, &celularFalso{err: operador.ErrSinOperador}, "GET", "/api/prueba/operador", "", true)
	if !strings.Contains(w.Body.String(), "Elegí quién sos y poné tu PIN.") {
		t.Errorf("mensaje: %s", w.Body.String())
	}
	esperar(t, "otro error", p, p.pedir(t, &celularFalso{err: errors.New("base")}, "GET", "/api/prueba/operador", "", true),
		500, "error_interno")
}

// H2 H3: sin vincular solo lo público; vinculado, solo lo listado.
func TestCelular_VinculadoYSinListar(t *testing.T) {
	p := nuevoCelPrueba()
	u := &celularFalso{err: operador.ErrSinOperador}
	for _, ruta := range []string{"/", "/api/prueba/publica"} {
		if w := p.pedir(t, u, "GET", ruta, "", false); w.Code != 200 || !p.corrio {
			t.Errorf("pública %s: %d", ruta, w.Code)
		}
	}
	for _, ruta := range []string{"/api/prueba/vinc", "/ws", "/api/prueba/operador", "/api/prueba/dueno", "/api/prueba/sin-listar", "/api/nada"} {
		w := p.pedir(t, u, "GET", ruta, "", false)
		esperar(t, "sin vincular "+ruta, p, w, 401, "celular_no_vinculado")
	}
	for _, ruta := range []string{"//api/prueba/operador", "/assets/../api/prueba/operador"} {
		if w := p.pedir(t, u, "GET", ruta, "", false); p.corrio || w.Code == 200 {
			t.Errorf("%s: %d, corrió %v", ruta, w.Code, p.corrio)
		}
	}
	for _, ruta := range []string{"/api/prueba/vinc", "/ws"} {
		if w := p.pedir(t, u, "GET", ruta, "", true); w.Code != 200 || !p.corrio {
			t.Errorf("vinculado %s: %d %s", ruta, w.Code, w.Body.String())
		}
	}
	if u.llamadas != 0 {
		t.Errorf("OperadorCelular se llamó %d veces en rutas que no piden operador", u.llamadas)
	}
	d := &celularFalso{op: operador.Operador{UsuarioID: 1, Rol: "DUENO", DuenoVerificado: true}}
	w := p.pedir(t, d, "GET", "/api/prueba/sin-listar", "", true)
	esperar(t, "sin listar, ni el Dueño", p, w, 403, "no_desde_celular")
	if !strings.Contains(w.Body.String(), "Eso se hace en la PC del local.") {
		t.Errorf("mensaje: %s", w.Body.String())
	}
}

// H1: el Dueño pasa con la llave, ve costos y queda como operador del pedido.
func TestCelular_Dueno(t *testing.T) {
	p := nuevoCelPrueba()
	u := &celularFalso{op: operador.Operador{UsuarioID: 1, Rol: "DUENO", DuenoVerificado: true}}
	for _, ruta := range []string{"/api/prueba/operador", "/api/prueba/dueno", "/api/cuits"} {
		w := p.pedir(t, u, "GET", ruta, "", true)
		if w.Code != 200 || !strings.Contains(w.Body.String(), "costo_centavos") {
			t.Errorf("%s: %d %s", ruta, w.Code, w.Body.String())
		}
		if !p.hayOp || p.op.UsuarioID != 1 || p.op.DispositivoID != 9 || !p.op.DuenoVerificado {
			t.Errorf("%s: operador %+v", ruta, p.op)
		}
	}
	if u.llave != "llave-de-prueba" {
		t.Errorf("la llave del encabezado no llegó")
	}
}

// RF-26: el Cajero no entra a lo del Dueño ni a las vedadas, no ve costos ni los manda.
func TestCelular_Cajero(t *testing.T) {
	p := nuevoCelPrueba()
	u := &celularFalso{op: operador.Operador{UsuarioID: 2, Rol: "CAJERO"}}
	for _, c := range []struct{ metodo, ruta string }{{"GET", "/api/prueba/dueno"}, {"POST", "/api/prueba/dueno"}, {"GET", "/api/cuits"}} {
		esperar(t, c.metodo+" "+c.ruta, p, p.pedir(t, u, c.metodo, c.ruta, "", true), 403, "sin_permiso")
	}
	w := p.pedir(t, u, "GET", "/api/prueba/operador", "", true)
	if w.Code != 200 || !strings.Contains(w.Body.String(), "Fiambre") ||
		strings.Contains(w.Body.String(), "costo") || strings.Contains(w.Body.String(), "margen") {
		t.Errorf("respuesta: %d %s", w.Code, w.Body.String())
	}
	if p.op.UsuarioID != 2 {
		t.Errorf("operador %+v", p.op)
	}
	esperar(t, "costo en el cuerpo", p, p.pedir(t, u, "POST", "/api/prueba/operador", `{"costo_centavos":5}`, true),
		403, "sin_permiso_costos")
	if w := p.pedir(t, u, "POST", "/api/prueba/operador", `{"nombre":"x"}`, true); w.Code != 200 || p.cuerpo != `{"nombre":"x"}` {
		t.Errorf("cuerpo sin costos: %d %q", w.Code, p.cuerpo)
	}
}

// H2 H3: lista exacta de lo que se abre en esta tarea; emparejar, el primer PIN y /salud quedan afuera.
func TestCelular_ListaExacta(t *testing.T) {
	quiero := map[string]permisos.Acceso{
		"GET /{$}":                         permisos.Publica,
		"GET /assets/":                     permisos.Publica,
		"GET /sw.js":                       permisos.Publica,
		"GET /celular/{archivo}":           permisos.Publica,
		"POST /api/celular/vincular":       permisos.Publica,
		"GET /api/celular/sesion":          permisos.Vinculado,
		"GET /api/celular/personas":        permisos.Vinculado,
		"POST /api/celular/operador":       permisos.Vinculado,
		"POST /api/celular/operador/salir": permisos.Vinculado,
		"GET /ws":                          permisos.Vinculado,

		"GET /api/productos":                                      permisos.ConOperador,
		"GET /api/productos/{id}":                                 permisos.ConOperador,
		"GET /api/productos/{id}/codigos":                         permisos.ConOperador,
		"GET /api/productos/{id}/historial-precios":               permisos.ConOperador,
		"GET /api/rubros":                                         permisos.ConOperador,
		"GET /api/categorias":                                     permisos.ConOperador,
		"GET /api/caja/consultor/{codigo}":                        permisos.ConOperador,
		"GET /api/etiquetas":                                      permisos.ConOperador,
		"POST /api/etiquetas":                                     permisos.ConOperador,
		"GET /api/etiquetas/datos":                                permisos.ConOperador,
		"GET /api/etiquetas/modelos":                              permisos.ConOperador,
		"GET /api/etiquetas/modelos/{id}":                         permisos.ConOperador,
		"POST /api/etiquetas/imprimir":                            permisos.ConOperador,
		"POST /api/etiquetas/imprimir-modelo":                     permisos.ConOperador,
		"POST /api/etiquetas/{id}/descartar":                      permisos.ConOperador,
		"GET /api/faltantes":                                      permisos.ConOperador,
		"POST /api/productos/{id}/faltante":                       permisos.ConOperador,
		"DELETE /api/productos/{id}/faltante":                     permisos.ConOperador,
		"POST /api/celular/productos":                             permisos.ConOperador,
		"POST /api/celular/productos/{id}/precio":                 permisos.ConOperador,
		"GET /api/catalogo/ean/{codigo}":                          permisos.ConOperador,
		"GET /api/productos/{id}/ventas-resumen":                  permisos.SoloDueno,
		"POST /api/catalogo/precio-sugerido":                      permisos.SoloDueno,
		"GET /api/ofertas/carteles":                               permisos.DuenoOEncargado,
		"GET /api/ofertas/{id}/cartel":                            permisos.SoloDueno,
		"GET /api/carteles":                                       permisos.DuenoOEncargado,
		"GET /api/carteles/modelos":                               permisos.SoloDueno,
		"GET /api/carteles/modelos/{id}":                          permisos.SoloDueno,
		"GET /api/carteles/modelos-fijos":                         permisos.SoloDueno,
		"POST /api/carteles/imprimir":                             permisos.DuenoOEncargado,
		"POST /api/carteles/{id}/imprimir":                        permisos.DuenoOEncargado,
		"POST /api/carteles/{id}/descartar":                       permisos.DuenoOEncargado,
		"GET /api/caja/busqueda":                                  permisos.ConOperador,
		"GET /api/caja/ticket":                                    permisos.ConOperador,
		"GET /api/caja/ticket/cobro-qr":                           permisos.ConOperador,
		"POST /api/caja/ticket/escanear":                          permisos.ConOperador,
		"POST /api/caja/ticket/productos":                         permisos.ConOperador,
		"POST /api/caja/ticket/pesables":                          permisos.ConOperador,
		"POST /api/caja/ticket/items/{id}/sumar":                  permisos.ConOperador,
		"POST /api/caja/ticket/items/{id}/quitar":                 permisos.ConOperador,
		"POST /api/caja/ticket/items/{id}/supr":                   permisos.ConOperador,
		"POST /api/caja/ticket/cliente":                           permisos.ConOperador,
		"POST /api/caja/ticket/cobrar":                            permisos.ConOperador,
		"POST /api/caja/ticket/cancelar":                          permisos.ConOperador,
		"POST /api/caja/ticket/cobro-qr":                          permisos.ConOperador,
		"POST /api/caja/ticket/cobro-qr/verificar":                permisos.ConOperador,
		"POST /api/caja/ticket/cobro-qr/cancelar":                 permisos.ConOperador,
		"POST /api/caja/ticket/cobro-transferencia":               permisos.ConOperador,
		"POST /api/caja/ticket/cobro-transferencia/confirmar":     permisos.ConOperador,
		"GET /api/clientes":                                       permisos.ConOperador,
		"GET /api/clientes/{id}":                                  permisos.ConOperador,
		"GET /api/celular/caja":                                   permisos.ConOperador,
		"GET /api/celular/cuentas-cobro":                          permisos.ConOperador,
		"GET /api/celular/ventas/{id}":                            permisos.ConOperador,
		"POST /api/celular/ventas/{id}/imprimir":                  permisos.ConOperador,
		"GET /api/clientes/deudores":                              permisos.ConOperador,
		"GET /api/clientes/{id}/movimientos":                      permisos.ConOperador,
		"GET /api/clientes/{id}/cobro-previa":                     permisos.ConOperador,
		"POST /api/clientes/{id}/transferencia/{eid}/revisar":     permisos.ConOperador,
		"POST /api/celular/productos/{id}/precio-subido":          permisos.ConOperador,
		"POST /api/clientes/{id}/pagos":                           permisos.ConOperador,
		"POST /api/clientes/{id}/pagos/{pago_id}/imprimir":        permisos.ConOperador,
		"POST /api/clientes/{id}/cobro-integrado":                 permisos.ConOperador,
		"GET /api/clientes/{id}/cobro-integrado":                  permisos.ConOperador,
		"POST /api/clientes/{id}/cobro-integrado/{iid}/verificar": permisos.ConOperador,
		"POST /api/clientes/{id}/cobro-integrado/{iid}/cancelar":  permisos.ConOperador,
		"POST /api/clientes/{id}/transferencia":                   permisos.ConOperador,
		"GET /api/clientes/{id}/transferencia":                    permisos.ConOperador,
		"POST /api/clientes/{id}/transferencia/{eid}/confirmar":   permisos.ConOperador,
		"POST /api/clientes/{id}/transferencia/{eid}/cancelar":    permisos.ConOperador,
		"GET /api/cobros-recibidos":                               permisos.ConOperador,
		"POST /api/cobros-recibidos/actualizar":                   permisos.ConOperador,
		"GET /api/notas-turno":                                    permisos.ConOperador,
		"POST /api/notas-turno":                                   permisos.ConOperador,
		"POST /api/notas-turno/{id}/hecha":                        permisos.ConOperador,
		"GET /api/salud/avisos":                                   permisos.SoloDueno,
		"GET /api/celular/pagos-cuenta/{clave_solicitud}":         permisos.ConOperador,

		// T-AND2-04: ventas sin sistema.
		"POST /api/celular/ventas-sin-sistema/revisar":   permisos.ConOperador,
		"POST /api/celular/ventas-sin-sistema/pasar":     permisos.ConOperador,
		"PUT /api/celular/ventas-sin-sistema/pendientes": permisos.Vinculado,

		// T-AND1-04: ofertas, pedidos y costos del Encargado y del Dueño.
		"GET /api/celular/copia/catalogo":          permisos.ConOperador,
		"GET /api/celular/copia/ofertas":           permisos.ConOperador,
		"GET /api/celular/copia/cuentas":           permisos.ConOperador,
		"GET /api/celular/copia/clientes":          permisos.ConOperador,
		"GET /api/celular/ofertas":                 permisos.DuenoOEncargado,
		"GET /api/celular/ofertas/{id}":            permisos.DuenoOEncargado,
		"POST /api/celular/ofertas/simular":        permisos.DuenoOEncargado,
		"POST /api/celular/ofertas":                permisos.DuenoOEncargado,
		"PUT /api/celular/ofertas/{id}":            permisos.DuenoOEncargado,
		"POST /api/celular/ofertas/{id}/descartar": permisos.DuenoOEncargado,
		"GET /api/celular/proveedores":             permisos.DuenoOEncargado,
		"GET /api/celular/pedidos":                 permisos.DuenoOEncargado,
		"GET /api/celular/pedidos/{id}":            permisos.DuenoOEncargado,
		"POST /api/celular/pedidos":                permisos.DuenoOEncargado,
		"PUT /api/celular/pedidos/{id}":            permisos.DuenoOEncargado,
		"POST /api/celular/pedidos/{id}/descartar": permisos.DuenoOEncargado,
		"GET /api/celular/productos/{id}/costos":   permisos.DuenoOEncargado,
		"POST /api/catalogo/costo-con-impuestos":   permisos.DuenoOEncargado,
		"POST /api/celular/costos-vistos":          permisos.SoloDueno,
		"POST /api/celular/anotaciones":            permisos.ConOperador,

		// T-AND3-01: foto rápida.
		"POST /api/celular/productos/{id}/foto":      permisos.SoloDueno,
		"POST /api/productos/{id}/foto/quitar-fondo": permisos.SoloDueno,
		"POST /api/productos/{id}/foto/volver":       permisos.SoloDueno,
		"GET /api/productos/{id}/foto":               permisos.ConOperador,

		// T-AND3-02: publicar ofertas.
		"POST /api/ofertas/publicacion":          permisos.SoloDueno,
		"POST /api/ofertas/publicacion/texto-ia": permisos.SoloDueno,
		"POST /api/ofertas/{id}/publicada":       permisos.SoloDueno,

		// T-AND3-03: el tablero del Dueño.
		"GET /api/celular/control-gondola":        permisos.ConOperador, // T-AND3-04
		"GET /api/celular/conteo":                 permisos.ConOperador, // T-AND3-05
		"GET /api/celular/conteo/productos/{id}":  permisos.ConOperador, // T-AND3-05
		"POST /api/celular/conteo/renglones":      permisos.ConOperador, // T-AND3-05
		"POST /api/celular/conteo/{id}/aplicar":   permisos.ConOperador, // T-AND3-05
		"POST /api/celular/conteo/{id}/descartar": permisos.ConOperador, // T-AND3-05
		"GET /api/celular/tablero":                permisos.SoloDueno,
		"GET /api/informes/rentabilidad":          permisos.SoloDueno,

		// T-AND1-03: el asistente.
		"GET /api/asistente/estado":              permisos.SoloDueno,
		"POST /api/asistente/mensajes":           permisos.SoloDueno,
		"POST /api/asistente/cancelar":           permisos.SoloDueno,
		"GET /api/asistente/conversaciones":      permisos.SoloDueno,
		"GET /api/asistente/conversaciones/{id}": permisos.SoloDueno,
		"GET /api/ia/estado":                     permisos.SoloDueno,

		// T-AND2-03: compra encargada.
		"GET /api/reposicion":                  permisos.SoloDueno,
		"GET /api/pedidos/encargo/opciones":    permisos.SoloDueno,
		"POST /api/pedidos/{id}/encargar":      permisos.SoloDueno,
		"GET /api/pedidos/{id}/encargo":        permisos.SoloDueno,
		"GET /api/pedidos/{id}":                permisos.SoloDueno,
		"POST /api/pedidos/{id}/enviar":        permisos.SoloDueno,
		"GET /api/celular/copia/compras":       permisos.ConOperador,
		"POST /api/celular/compras/{id}/fotos": permisos.ConOperador,

		// T-AND3-06: recibir un pedido (RF-98).
		"GET /api/celular/pedidos/enviados":              permisos.SoloDueno,
		"GET /api/celular/pedidos/{id}/recepcion":        permisos.SoloDueno,
		"POST /api/celular/pedidos/{id}/recepcion":       permisos.SoloDueno,
		"POST /api/celular/pedidos/{id}/recepcion/fotos": permisos.SoloDueno,
	}
	if !maps.Equal(permisos.Celular, quiero) {
		t.Errorf("Celular = %v", permisos.Celular)
	}
}

// RN-21: el Cajero de la caja no administra celulares.
func TestVedadas_Dispositivos(t *testing.T) {
	for _, p := range []string{
		"GET /api/dispositivos", "POST /api/dispositivos/codigo",
		"POST /api/dispositivos/codigo/anular", "POST /api/dispositivos/{id}/baja",
	} {
		if !permisos.Vedadas[p] {
			t.Errorf("%s no está vedada", p)
		}
	}
}
