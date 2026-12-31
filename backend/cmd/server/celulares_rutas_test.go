// T-AND1-01 tanda 2: qué rutas del servidor llegan a un celular (H2, H3, RNF-04). Lista cerrada: una ruta nueva obliga
// a decidir entre permisos.Celular y testdata/rutas-sin-celular.txt.
package main

import (
	"maps"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"pos/backend/internal/shared/permisos"
)

func rutasSinCelular(t *testing.T) map[string]bool {
	t.Helper()
	b, err := os.ReadFile("testdata/rutas-sin-celular.txt")
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]bool{}
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		if out[l] {
			t.Errorf("repetido en rutas-sin-celular.txt: %q", l)
		}
		out[l] = true
	}
	return out
}

// H3: cada patrón registrado está en una de las dos listas, nunca en las dos, y ninguna lista tiene sobrantes.
func TestCelular_TodosLosPatronesDecididos(t *testing.T) {
	cerradas := rutasSinCelular(t)
	existe := map[string]bool{}
	for _, p := range patronesDelServidor(t) {
		existe[p] = true
		_, abierta := permisos.Celular[p]
		switch {
		case abierta && cerradas[p]:
			t.Errorf("%q está en permisos.Celular y en rutas-sin-celular.txt", p)
		case !abierta && !cerradas[p]:
			t.Errorf("%q sin decidir: va en permisos.Celular o en testdata/rutas-sin-celular.txt", p)
		}
	}
	for p := range cerradas {
		if !existe[p] {
			t.Errorf("%q está en rutas-sin-celular.txt pero ninguna ruta lo registra", p)
		}
	}
	for p := range permisos.Celular {
		if !existe[p] {
			t.Errorf("%q está en permisos.Celular pero ninguna ruta lo registra", p)
		}
	}
}

// H2: la lista exacta de lo abierto en esta tarea, con su nivel.
func TestCelular_ListaDeAbiertas(t *testing.T) {
	quiero := map[string]permisos.Acceso{
		"GET /api/clientes/deudores":                              permisos.ConOperador,
		"GET /api/clientes/{id}/movimientos":                      permisos.ConOperador,
		"GET /api/clientes/{id}/cobro-previa":                     permisos.ConOperador,
		"POST /api/clientes/{id}/transferencia/{eid}/revisar":     permisos.ConOperador,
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
		"GET /{$}":                                  permisos.Publica,
		"GET /assets/":                              permisos.Publica,
		"GET /sw.js":                                permisos.Publica,
		"GET /celular/{archivo}":                    permisos.Publica,
		"POST /api/celular/vincular":                permisos.Publica,
		"GET /api/celular/sesion":                   permisos.Vinculado,
		"GET /api/celular/personas":                 permisos.Vinculado,
		"POST /api/celular/operador":                permisos.Vinculado,
		"POST /api/celular/operador/salir":          permisos.Vinculado,
		"GET /ws":                                   permisos.Vinculado,
		"GET /api/productos":                        permisos.ConOperador,
		"GET /api/productos/{id}":                   permisos.ConOperador,
		"GET /api/productos/{id}/codigos":           permisos.ConOperador,
		"GET /api/productos/{id}/historial-precios": permisos.ConOperador,
		"GET /api/rubros":                           permisos.ConOperador,
		"GET /api/categorias":                       permisos.ConOperador,
		"GET /api/caja/consultor/{codigo}":          permisos.ConOperador,
		"GET /api/etiquetas":                        permisos.ConOperador,
		"POST /api/etiquetas":                       permisos.ConOperador,
		"GET /api/etiquetas/datos":                  permisos.ConOperador,
		"GET /api/etiquetas/modelos":                permisos.ConOperador,
		"GET /api/etiquetas/modelos/{id}":           permisos.ConOperador,
		"POST /api/etiquetas/imprimir":              permisos.ConOperador,
		"POST /api/etiquetas/imprimir-modelo":       permisos.ConOperador,
		"POST /api/etiquetas/{id}/descartar":        permisos.ConOperador,
		"GET /api/faltantes":                        permisos.ConOperador,
		"POST /api/productos/{id}/faltante":         permisos.ConOperador,
		"DELETE /api/productos/{id}/faltante":       permisos.ConOperador,
		"POST /api/celular/productos":               permisos.ConOperador,
		"GET /api/catalogo/ean/{codigo}":            permisos.ConOperador,
		"GET /api/productos/{id}/ventas-resumen":    permisos.SoloDueno,
		"POST /api/catalogo/precio-sugerido":        permisos.SoloDueno,
		"POST /api/celular/productos/{id}/precio":   permisos.ConOperador,

		"POST /api/celular/productos/{id}/precio-subido": permisos.ConOperador,

		"GET /api/ofertas/carteles":         permisos.DuenoOEncargado,
		"GET /api/ofertas/{id}/cartel":      permisos.SoloDueno,
		"GET /api/carteles":                 permisos.DuenoOEncargado,
		"GET /api/carteles/modelos":         permisos.SoloDueno,
		"GET /api/carteles/modelos/{id}":    permisos.SoloDueno,
		"GET /api/carteles/modelos-fijos":   permisos.SoloDueno,
		"POST /api/carteles/imprimir":       permisos.DuenoOEncargado,
		"POST /api/carteles/{id}/imprimir":  permisos.DuenoOEncargado,
		"POST /api/carteles/{id}/descartar": permisos.DuenoOEncargado,

		"GET /api/caja/busqueda":                              permisos.ConOperador,
		"GET /api/caja/ticket":                                permisos.ConOperador,
		"GET /api/caja/ticket/cobro-qr":                       permisos.ConOperador,
		"POST /api/caja/ticket/escanear":                      permisos.ConOperador,
		"POST /api/caja/ticket/productos":                     permisos.ConOperador,
		"POST /api/caja/ticket/pesables":                      permisos.ConOperador,
		"POST /api/caja/ticket/items/{id}/sumar":              permisos.ConOperador,
		"POST /api/caja/ticket/items/{id}/quitar":             permisos.ConOperador,
		"POST /api/caja/ticket/items/{id}/supr":               permisos.ConOperador,
		"POST /api/caja/ticket/cliente":                       permisos.ConOperador,
		"POST /api/caja/ticket/cobrar":                        permisos.ConOperador,
		"POST /api/caja/ticket/cancelar":                      permisos.ConOperador,
		"POST /api/caja/ticket/cobro-qr":                      permisos.ConOperador,
		"POST /api/caja/ticket/cobro-qr/verificar":            permisos.ConOperador,
		"POST /api/caja/ticket/cobro-qr/cancelar":             permisos.ConOperador,
		"POST /api/caja/ticket/cobro-transferencia":           permisos.ConOperador,
		"POST /api/caja/ticket/cobro-transferencia/confirmar": permisos.ConOperador,
		"GET /api/clientes":                                   permisos.ConOperador,
		"GET /api/clientes/{id}":                              permisos.ConOperador,
		"GET /api/celular/caja":                               permisos.ConOperador,
		"GET /api/celular/cuentas-cobro":                      permisos.ConOperador,
		"GET /api/celular/ventas/{id}":                        permisos.ConOperador,
		"POST /api/celular/ventas/{id}/imprimir":              permisos.ConOperador,

		// T-AND2-04: ventas sin sistema.
		"POST /api/celular/ventas-sin-sistema/revisar":   permisos.ConOperador,
		"POST /api/celular/ventas-sin-sistema/pasar":     permisos.ConOperador,
		"PUT /api/celular/ventas-sin-sistema/pendientes": permisos.Vinculado,

		// T-AND2-01: la copia de datos.
		"GET /api/celular/copia/catalogo": permisos.ConOperador,
		"GET /api/celular/copia/ofertas":  permisos.ConOperador,
		"GET /api/celular/copia/cuentas":  permisos.ConOperador,
		"GET /api/celular/copia/clientes": permisos.ConOperador,
		// T-AND1-04: ofertas, pedidos y costos del Encargado y del Dueño.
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
		t.Errorf("permisos.Celular = %v\nquiero %v", permisos.Celular, quiero)
	}
}

var reComodin = regexp.MustCompile(`\{[^}$]*\}`)

// pedidoDe arma método y ruta concreta de un patrón del mux.
func pedidoDe(patron string) (string, string) {
	metodo, ruta, hay := strings.Cut(patron, " ")
	if !hay {
		metodo, ruta = http.MethodGet, patron
	}
	return metodo, reComodin.ReplaceAllString(strings.ReplaceAll(ruta, "{$}", ""), "1")
}

const fotoBase = `SELECT (SELECT count(*) FROM log_auditoria) + 1000 * (SELECT count(*) FROM dispositivo)
	+ 1000000 * (SELECT count(*) FROM usuario)`

// RNF-04 «sin token»: por la entrada remota, sin cookie, todo /api y /ws dan 401 salvo vincular.
func TestCelular_SinCookie401(t *testing.T) {
	p := nuevaPCConCelulares(t)
	tel := p.telefono()
	antes := consultar(t, p.dir, fotoBase)
	probadas := 0
	for _, patron := range patronesDelServidor(t) {
		metodo, ruta := pedidoDe(patron)
		if patron == "POST /api/celular/vincular" || (!strings.HasPrefix(ruta, "/api/") && ruta != "/ws") {
			continue
		}
		probadas++
		s, b := tel.pedir(metodo, ruta, nil)
		quiereError(t, patron, s, b, http.StatusUnauthorized, "celular_no_vinculado", txtSinVinc)
	}
	if probadas < 150 {
		t.Fatalf("probé solo %d rutas", probadas)
	}
	s, b := tel.pedir("POST", "/api/celular/vincular", map[string]any{"codigo": "000000", "nombre": "Celu"})
	quiereError(t, "vincular sin código pedido", s, b, http.StatusForbidden, "codigo_invalido", txtCodigoMal)
	if s, b := tel.pedir("GET", "/salud", nil); s != http.StatusUnauthorized && s != http.StatusForbidden {
		t.Errorf("/salud sin cookie = %d %s", s, b)
	}
	if despues := consultar(t, p.dir, fotoBase); despues != antes {
		t.Errorf("cambió la base: %d → %d", antes, despues)
	}
}

// H2 H3: con un celular vinculado, todo lo que no está abierto da 403 y no toca nada.
func TestCelular_ConCookieLoNoAbierto403(t *testing.T) {
	p := nuevaPCConCelulares(t)
	tel := p.telefono()
	tel.vincular(p.codigo(), "Celu")
	cajaAntes := texto(t, p.dir, "SELECT token_hash FROM dispositivo WHERE nombre = 'Caja PC'")
	antes := consultar(t, p.dir, fotoBase)
	for patron := range rutasSinCelular(t) {
		metodo, ruta := pedidoDe(patron)
		s, b := tel.pedir(metodo, ruta, nil)
		quiereError(t, patron, s, b, http.StatusForbidden, "no_desde_celular", txtNoDesde)
	}
	// H2: con el PIN correcto tampoco se empareja «Caja PC» ni se crea el primer PIN.
	for _, ruta := range []string{"/api/sesion/emparejar", "/api/dueno/pin"} {
		s, b, resp := tel.pedirCon("POST", ruta, map[string]any{"pin": pinBueno}, nil)
		quiereError(t, ruta, s, b, http.StatusForbidden, "no_desde_celular", "")
		if c := resp.Header["Set-Cookie"]; len(c) != 0 {
			t.Errorf("%s dejó una cookie: %v", ruta, c)
		}
	}
	if texto(t, p.dir, "SELECT token_hash FROM dispositivo WHERE nombre = 'Caja PC'") != cajaAntes {
		t.Error("cambió el token de «Caja PC»")
	}
	if despues := consultar(t, p.dir, fotoBase); despues != antes {
		t.Errorf("cambió la base: %d → %d", antes, despues)
	}
}

// H2: sin PIN del Dueño cargado, desde la red no se puede poner el primero.
func TestCelular_PrimerPINSoloEnLaPC(t *testing.T) {
	env, dir := envMigrada(t)
	env["POS_ORIGEN_REMOTO"], env["POS_DIRECCION_REMOTA"] = origenCel, puertoLibre(t)
	e := arrancar(t, env)
	defer apagar(t, e)
	tel := &telefono{t: t, addr: env["POS_DIRECCION_REMOTA"]}
	s, b := tel.pedir("POST", "/api/dueno/pin", map[string]any{"pin": "1234", "nombre": "Intruso", "confirmacion": "1234"})
	quiereError(t, "primer PIN", s, b, http.StatusUnauthorized, "celular_no_vinculado", "")
	if n := consultar(t, dir, "SELECT count(*) FROM usuario WHERE pin_hash IS NOT NULL"); n != 0 {
		t.Errorf("quedaron %d usuarios con PIN", n)
	}
}

// RNF-04: una ruta disfrazada no pasa; Host ajeno y Funnel, 403; cada cookie vale solo en su entrada.
func TestCelular_NoSeCuela(t *testing.T) {
	p := nuevaPCConCelulares(t)
	tel := p.telefono()
	sinVincular := p.telefono()
	tel.vincular(p.codigo(), "Celu")
	for _, c := range []*telefono{sinVincular, tel} {
		for _, ruta := range []string{"//api/dispositivos", "//api/operador", "/assets/../api/operador", "/celular/../api/operador",
			"/api/celular/../operador", "/assets/%2e%2e/api/operador"} {
			if s, b := c.pedir("GET", ruta, nil); s >= 200 && s < 300 {
				t.Errorf("%s pasó: %d %s", ruta, s, b)
			}
		}
	}
	for que, extra := range map[string]map[string]string{
		"Funnel":          {"Tailscale-Funnel-Request": "?1"},
		"Host de la caja": {"Host": p.addr},
		"Host del puerto": {"Host": tel.addr},
		"Origin de la PC": {"Origin": "http://" + p.addr},
		"Origin sin TLS":  {"Origin": "http://" + hostCel},
		"desde otra web":  {"Sec-Fetch-Site": "cross-site"},
		"sufijo del host": {"Host": hostCel + ".malo"},
	} {
		if s, b, _ := tel.pedirCon("GET", "/api/celular/sesion", nil, extra); s != http.StatusForbidden {
			t.Errorf("%s = %d %s; quiero 403", que, s, b)
		}
	}
	// El token del celular no abre la caja, ni el de la caja abre la entrada remota.
	pc := p.clienteAPI
	pc.cookie = ""
	if s, b := pc.pedir("GET", "/api/operador", nil, map[string]string{"Cookie": "pos_sesion=" + tel.cookie}); s != http.StatusUnauthorized {
		t.Errorf("token del celular en la caja = %d %s", s, b)
	}
	for _, nombre := range []string{cookieCel, "pos_sesion"} {
		s, b, _ := sinVincular.pedirCon("GET", "/api/celular/sesion", nil, map[string]string{"Cookie": nombre + "=" + string(p.cookie)})
		quiereError(t, "token de la caja como "+nombre, s, b, http.StatusUnauthorized, "celular_no_vinculado", "")
	}
}
