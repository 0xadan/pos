// T-AND1-04 tanda 1: el rol Encargado en el celular y en la caja (RF-99, RN-30, CP-124, CP-127).
//
// Contrato:
//
//	operador.RolEncargado = "ENCARGADO"
//	const permisos.DuenoOEncargado Acceso (distinto de los otros cuatro y de 0)
//	var permisos.Encargado map[string]bool: para ese rol manda solo este mapa (sobre ConOperador o más).
//	El Cajero no entra a DuenoOEncargado. Un rol desconocido no entra a nada. La caja atiende solo a DUENO y CAJERO.
package permisos_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/permisos"
	"pos/backend/internal/shared/sesion"
)

var encargado = operador.Operador{UsuarioID: 3, Rol: operador.RolEncargado}

const msjEncargado = "Un encargado no puede hacer esto."

// RN-30: lista exacta de lo que puede pedir el Encargado.
func TestCelular_ListaExactaDelEncargado(t *testing.T) {
	quiero := []string{
		"DELETE /api/productos/{id}/faltante",
		"GET /api/caja/consultor/{codigo}",
		"GET /api/catalogo/ean/{codigo}",
		"GET /api/categorias",
		"GET /api/etiquetas",
		"GET /api/etiquetas/datos",
		"GET /api/etiquetas/modelos",
		"GET /api/etiquetas/modelos/{id}",
		"GET /api/faltantes",
		"GET /api/productos",
		"GET /api/productos/{id}",
		"GET /api/productos/{id}/codigos", "GET /api/productos/{id}/foto",
		"GET /api/productos/{id}/historial-precios",
		"GET /api/rubros",
		"POST /api/celular/productos",
		"POST /api/celular/productos/{id}/precio",
		"POST /api/celular/productos/{id}/precio-subido",
		"POST /api/etiquetas",
		"POST /api/etiquetas/imprimir",
		"POST /api/etiquetas/imprimir-modelo",
		"POST /api/etiquetas/{id}/descartar",
		"POST /api/productos/{id}/faltante",
		"GET /api/ofertas/carteles",
		"GET /api/carteles",
		"POST /api/carteles/imprimir",
		"POST /api/carteles/{id}/imprimir",
		"POST /api/carteles/{id}/descartar",
		"GET /api/celular/control-gondola",
		"GET /api/celular/copia/catalogo", "GET /api/celular/copia/ofertas",
		"GET /api/celular/ofertas",
		"GET /api/celular/ofertas/{id}",
		"POST /api/celular/ofertas/simular",
		"POST /api/celular/ofertas",
		"PUT /api/celular/ofertas/{id}",
		"POST /api/celular/ofertas/{id}/descartar",
		"GET /api/celular/proveedores",
		"GET /api/celular/pedidos",
		"GET /api/celular/pedidos/{id}",
		"POST /api/celular/pedidos",
		"PUT /api/celular/pedidos/{id}",
		"POST /api/celular/pedidos/{id}/descartar",
		"GET /api/celular/productos/{id}/costos",
		"POST /api/catalogo/costo-con-impuestos",
		"POST /api/celular/anotaciones",
	}
	var hay []string
	for p, abierta := range permisos.Encargado {
		if abierta {
			hay = append(hay, p)
		}
	}
	slices.Sort(hay)
	slices.Sort(quiero)
	if !slices.Equal(hay, quiero) {
		t.Errorf("Encargado = %q\nquiero %q", hay, quiero)
	}
}

// RN-30: las dos listas no se contradicen.
func TestCelular_EncargadoYCelularCoinciden(t *testing.T) {
	if d := permisos.DuenoOEncargado; d == 0 || d == permisos.Publica || d == permisos.Vinculado || d == permisos.ConOperador || d == permisos.SoloDueno {
		t.Fatalf("DuenoOEncargado = %d; tiene que ser un nivel propio", d)
	}
	for p := range permisos.Encargado {
		if a := permisos.Celular[p]; a != permisos.ConOperador && a != permisos.DuenoOEncargado {
			t.Errorf("%s está en Encargado con nivel %d en Celular", p, a)
		}
	}
	for p, a := range permisos.Celular {
		if a == permisos.DuenoOEncargado && !permisos.Encargado[p] {
			t.Errorf("%s es DuenoOEncargado y no está en Encargado", p)
		}
		if a == permisos.SoloDueno && permisos.Encargado[p] {
			t.Errorf("%s es SoloDueno y está en Encargado", p)
		}
	}
}

// muxCelular registra todos los patrones reales del celular; corrio dice cuál manejador corrió.
func muxCelular(respuesta string) (*http.ServeMux, *string, *string) {
	mux := http.NewServeMux()
	corrio, cuerpo := new(string), new(string)
	for patron := range permisos.Celular {
		mux.HandleFunc(patron, func(w http.ResponseWriter, r *http.Request) {
			*corrio = patron
			b := new(strings.Builder)
			if r.Body != nil {
				buf := make([]byte, 4096)
				n, _ := r.Body.Read(buf)
				b.Write(buf[:n])
			}
			*cuerpo = b.String()
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(respuesta))
		})
	}
	return mux, corrio, cuerpo
}

func pedirCelular(t *testing.T, u *celularFalso, rutas map[string]permisos.Acceso, mux *http.ServeMux, metodo, ruta, cuerpo string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequestWithContext(t.Context(), metodo, ruta, strings.NewReader(cuerpo))
	r = r.WithContext(sesion.ConDispositivo(r.Context(), sesion.Dispositivo{ID: 9, Nombre: "Celu", Tipo: "PWA"}))
	w := httptest.NewRecorder()
	permisos.AplicarCelular(u, rutas, mux).ServeHTTP(w, r)
	return w
}

func rutaDe(patron string) (string, string) {
	metodo, ruta, _ := strings.Cut(patron, " ")
	ruta = strings.ReplaceAll(ruta, "{$}", "")
	for {
		i := strings.IndexByte(ruta, '{')
		if i < 0 {
			return metodo, ruta
		}
		j := strings.IndexByte(ruta[i:], '}')
		ruta = ruta[:i] + "1" + ruta[i+j+1:]
	}
}

// CP-124: el Encargado entra a lo de su lista y a nada más; lo demás da 403 sin correr el manejador.
func TestCelular_EncargadoEntraSoloALoSuyo(t *testing.T) {
	mux, corrio, _ := muxCelular(`{}`)
	u := &celularFalso{op: encargado}
	for _, patron := range slices.Sorted(maps.Keys(permisos.Celular)) {
		a := permisos.Celular[patron]
		if a == permisos.Publica || a == permisos.Vinculado {
			continue
		}
		metodo, ruta := rutaDe(patron)
		*corrio = ""
		w := pedirCelular(t, u, permisos.Celular, mux, metodo, ruta, "")
		if permisos.Encargado[patron] {
			if w.Code != 200 || *corrio != patron {
				t.Errorf("%s: %d, corrió %q; el Encargado tiene que entrar", patron, w.Code, *corrio)
			}
			continue
		}
		if w.Code != 403 || codigoError(w) != "sin_permiso" || *corrio != "" || !strings.Contains(w.Body.String(), msjEncargado) {
			t.Errorf("%s: %d %s, corrió %q; quiero 403 sin correr", patron, w.Code, w.Body.String(), *corrio)
		}
	}
}

// RF-99: DuenoOEncargado deja pasar al Dueño y al Encargado, no al Cajero.
func TestCelular_NivelDuenoOEncargado(t *testing.T) {
	const patron = "GET /api/productos"
	rutas := map[string]permisos.Acceso{patron: permisos.DuenoOEncargado}
	mux, corrio, _ := muxCelular(`{}`)
	for _, c := range []struct {
		op     operador.Operador
		estado int
	}{
		{operador.Operador{UsuarioID: 1, Rol: "DUENO", DuenoVerificado: true}, 200},
		{encargado, 200},
		{operador.Operador{UsuarioID: 2, Rol: "CAJERO"}, 403},
	} {
		*corrio = ""
		w := pedirCelular(t, &celularFalso{op: c.op}, rutas, mux, "GET", "/api/productos", "")
		if w.Code != c.estado || (*corrio != "") != (c.estado == 200) {
			t.Errorf("%s: %d, corrió %q; quiero %d", c.op.Rol, w.Code, *corrio, c.estado)
		}
	}
}

// RN-30: un rol desconocido (o vacío) no entra a nada que pida operador.
func TestCelular_RolDesconocidoNoPasa(t *testing.T) {
	mux, corrio, _ := muxCelular(`{}`)
	for _, rol := range []string{"", "OTRO", "encargado"} {
		for _, ruta := range []string{"/api/productos", "/api/clientes", "/api/salud/avisos"} {
			*corrio = ""
			w := pedirCelular(t, &celularFalso{op: operador.Operador{UsuarioID: 5, Rol: rol}}, permisos.Celular, mux, "GET", ruta, "")
			if w.Code != 403 || codigoError(w) != "sin_permiso" || *corrio != "" {
				t.Errorf("rol %q en %s: %d, corrió %q", rol, ruta, w.Code, *corrio)
			}
		}
	}
}

// CP-124: el Encargado ve costos y precios, pero nada de ganancias ni ventas, a cualquier nivel.
func TestCelular_FiltroDelEncargado(t *testing.T) {
	const sucia = `{"nombre":"Fiambre","costo_centavos":100,"costo_real":true,"precio_venta_centavos":200,"margen_estimado_pb":2500,
		"items":[{"costo_unitario_centavos":7,"ultimo_costo_centavos":8,"margen_objetivo_pb":1,"ganancia_centavos":2,
		"rentabilidad":3,"vendido_7_dias":4,"ventas_cantidad":5,"facturado_centavos":6,"sub":{"margen_pb":9,"ganancia":1}}]}`
	mux, _, _ := muxCelular(sucia)
	w := pedirCelular(t, &celularFalso{op: encargado}, permisos.Celular, mux, "GET", "/api/productos/1", "")
	if w.Code != 200 {
		t.Fatalf("%d %s", w.Code, w.Body.String())
	}
	var v any
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	cuerpo := w.Body.String()
	for _, mal := range []string{"margen", "ganancia", "rentabilidad", "vendid", "ventas_", "facturad"} {
		if strings.Contains(cuerpo, mal) {
			t.Errorf("trae %q: %s", mal, cuerpo)
		}
	}
	for _, bien := range []string{"nombre", "costo_centavos", "costo_real", "precio_venta_centavos", "costo_unitario_centavos",
		"ultimo_costo_centavos", "items", "sub"} {
		if !strings.Contains(cuerpo, `"`+bien+`"`) {
			t.Errorf("falta %q: %s", bien, cuerpo)
		}
	}
}

// RF-92: al Encargado no se le rechaza un costo en lo que manda (el alta lo acepta; las demás rutas decodifican estricto).
func TestCelular_EncargadoMandaCosto(t *testing.T) {
	mux, corrio, visto := muxCelular(`{}`)
	const cuerpo = `{"nombre":"Pan","costo_centavos":5}`
	w := pedirCelular(t, &celularFalso{op: encargado}, permisos.Celular, mux, "POST", "/api/celular/productos", cuerpo)
	if w.Code != 200 || *corrio == "" || *visto != cuerpo {
		t.Errorf("%d %s, manejador vio %q", w.Code, w.Body.String(), *visto)
	}
}

// CP-127 RN-30: la caja falla cerrada con cualquier rol que no sea Dueño o Cajero, también en /ws.
func TestPermisos_CajaFallaCerrada(t *testing.T) {
	m := nuevoMux()
	m.respuesta = `{}`
	for _, rol := range []string{operador.RolEncargado, "", "OTRO"} {
		for _, c := range []struct{ metodo, ruta string }{
			{"GET", "/ws"}, {"GET", "/api/productos"}, {"POST", "/api/caja/ticket/items"}, {"POST", "/api/otra"}, {"GET", "/api/cuits"},
		} {
			m.opVisto = operador.Operador{}
			w := m.pedir(t, operador.Operador{UsuarioID: 3, Rol: rol}, c.metodo, c.ruta, "", true)
			if w.Code != 403 || codigoError(w) != "sin_permiso" || m.opVisto.UsuarioID != 0 {
				t.Errorf("rol %q %s %s: %d %s", rol, c.metodo, c.ruta, w.Code, w.Body.String())
			}
		}
	}
	for _, op := range []operador.Operador{dueno, cajero} {
		for _, ruta := range []string{"/ws", "/api/productos"} {
			if w := m.pedir(t, op, "GET", ruta, "", true); w.Code != http.StatusOK {
				t.Errorf("%s en %s: %d %s", op.Rol, ruta, w.Code, w.Body.String())
			}
		}
	}
}
