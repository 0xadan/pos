// Ayudas de las pruebas de la API del catálogo (plan T-PC1-05 a, "API"):
// mux real con las rutas del módulo, SQLite en t.TempDir() y reloj falso.
// RF-37 RF-54 RF-59. T-PC1-05 (a).
package http_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	catalogohttp "pos/backend/internal/catalogo/adaptadores/http"
	"pos/backend/internal/catalogo/adaptadores/sqlite"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

var inicio = time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)

// cajaPC es «Caja PC» (0001_inicial.sql: la primera fila de dispositivo).
var cajaPC = sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}

// conCaja hace de sesion.Exigir con la cookie de «Caja PC»: pone el
// dispositivo en el contexto de cada pedido (T-PC1-08 a: el dispositivo de
// la auditoría sale de la sesión).
func conCaja(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r.WithContext(sesion.ConDispositivo(r.Context(), cajaPC)))
	})
}

type api struct {
	t     *testing.T
	mux   http.Handler
	base  *db.Base
	reloj *reloj.Falso
	svc   *servicio.Servicio // T-PC1-20: para fijar el consultor EAN falso
	dueno int64
}

// nuevaAPI arma la API; con conDueno, el Dueño tiene PIN (resolución 1).
func nuevaAPI(t *testing.T, conDueno bool) *api {
	t.Helper()
	a := armarAPI(t, conDueno)
	if conDueno {
		// El servicio solo mira que haya un hash; el formato lo prueba usuarios.
		if _, err := a.base.Escritor().ExecContext(t.Context(),
			"UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", a.dueno); err != nil {
			t.Fatal(err)
		}
	}
	return a
}

// armarAPI arma la API; con conDueno crea el Dueño sin PIN, como el primer
// arranque real (T-PC1-04).
func armarAPI(t *testing.T, conDueno bool) *api {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(inicio)
	aud := auditoria.NuevoServicio(r, b, servicio.Acciones()...)
	svc := servicio.Nuevo(b, sqlite.NuevoRepositorio(b), r, aud)
	a := &api{t: t, base: b, reloj: r, svc: svc, mux: conCaja(servidor.NuevoMux("v-prueba", catalogohttp.Rutas(svc)))}
	if conDueno {
		u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		a.dueno = u.ID
	}
	return a
}

// respuesta es el resultado de un pedido.
type respuesta struct {
	codigo int
	cuerpo []byte
}

// pedir hace un pedido con un cuerpo JSON (string tal cual o valor a serializar).
func (a *api) pedir(metodo, ruta string, cuerpo any) respuesta {
	a.t.Helper()
	var lector *bytes.Reader
	switch c := cuerpo.(type) {
	case nil:
		lector = bytes.NewReader(nil)
	case string:
		lector = bytes.NewReader([]byte(c))
	default:
		b, err := json.Marshal(c)
		if err != nil {
			a.t.Fatal(err)
		}
		lector = bytes.NewReader(b)
	}
	req := httptest.NewRequest(metodo, ruta, lector)
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	a.mux.ServeHTTP(w, req)
	// Toda respuesta con cuerpo de las rutas del catálogo es JSON (también los
	// 404 de un id inexistente). El 405 lo arma el mux de la biblioteca.
	if w.Body.Len() > 0 && w.Code != http.StatusMethodNotAllowed {
		if mt, _, _ := mime.ParseMediaType(w.Header().Get("Content-Type")); mt != "application/json" {
			a.t.Errorf("%s %s: %d con Content-Type %q; quiero application/json", metodo, ruta, w.Code, w.Header().Get("Content-Type"))
		}
	}
	return respuesta{codigo: w.Code, cuerpo: w.Body.Bytes()}
}

// objeto decodifica la respuesta como objeto JSON (números como json.Number).
func (r respuesta) objeto(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	dec := json.NewDecoder(bytes.NewReader(r.cuerpo))
	dec.UseNumber()
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("respuesta %d no es un objeto JSON: %q", r.codigo, r.cuerpo)
	}
	return m
}

// lista decodifica la respuesta como arreglo JSON de objetos.
func (r respuesta) lista(t *testing.T) []map[string]any {
	t.Helper()
	var l []map[string]any
	dec := json.NewDecoder(bytes.NewReader(r.cuerpo))
	dec.UseNumber()
	if err := dec.Decode(&l); err != nil {
		t.Fatalf("respuesta %d no es un arreglo JSON: %q", r.codigo, r.cuerpo)
	}
	return l
}

// quiere exige el status.
func (r respuesta) quiere(t *testing.T, codigo int) respuesta {
	t.Helper()
	if r.codigo != codigo {
		t.Fatalf("status %d; quiero %d. Cuerpo: %s", r.codigo, codigo, r.cuerpo)
	}
	return r
}

// quiereError exige status y código de error con mensaje no vacío y sin jerga.
func (r respuesta) quiereError(t *testing.T, status int, cod string) {
	t.Helper()
	if r.codigo != status {
		t.Fatalf("status %d; quiero %d %s. Cuerpo: %s", r.codigo, status, cod, r.cuerpo)
	}
	var c struct {
		Error struct {
			Codigo  string `json:"codigo"`
			Mensaje string `json:"mensaje"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.cuerpo, &c); err != nil {
		t.Fatalf("error no es JSON: %q", r.cuerpo)
	}
	if c.Error.Codigo != cod {
		t.Errorf("codigo = %q; quiero %q (%s)", c.Error.Codigo, cod, r.cuerpo)
	}
	m := strings.ToLower(c.Error.Mensaje)
	if m == "" || strings.Contains(m, "sql") || strings.Contains(m, "constraint") || strings.Contains(m, "unique") {
		t.Errorf("mensaje %q vacío o con jerga técnica", c.Error.Mensaje)
	}
}

// num lee un campo numérico entero (falla si no es entero o no está).
func num(t *testing.T, m map[string]any, campo string) int64 {
	t.Helper()
	n, ok := m[campo].(json.Number)
	if !ok {
		t.Fatalf("campo %s = %#v; quiero un número", campo, m[campo])
	}
	v, err := n.Int64()
	if err != nil {
		t.Fatalf("campo %s = %s; quiero un entero", campo, n)
	}
	return v
}

func id(t *testing.T, m map[string]any) int64 { return num(t, m, "id") }

// categoria busca el id de una categoría por rubro y nombre usando la API.
func (a *api) categoria(rubro, nombre string) int64 {
	a.t.Helper()
	var rubroID int64
	for _, r := range a.pedir("GET", "/api/rubros", nil).quiere(a.t, 200).lista(a.t) {
		if r["nombre"] == rubro {
			rubroID = id(a.t, r)
		}
	}
	if rubroID == 0 {
		a.t.Fatalf("no está el rubro %s", rubro)
	}
	for _, c := range a.pedir("GET", fmt.Sprintf("/api/categorias?rubro_id=%d", rubroID), nil).quiere(a.t, 200).lista(a.t) {
		if c["nombre"] == nombre {
			return id(a.t, c)
		}
	}
	a.t.Fatalf("no está la categoría %s/%s", rubro, nombre)
	return 0
}

// producto es el cuerpo completo de POST/PUT (resolución 7: los opcionales van como null).
// proveedor_id es de la parte b (RF-66).
func producto(campos map[string]any) map[string]any {
	m := map[string]any{
		"referencia": nil, "nombre": "", "marca": nil, "categoria_id": 0, "proveedor_id": nil, "tipo": "NORMAL",
		"codigo_generico": nil, "plu": nil, "costo_centavos": 0, "precio_venta_centavos": nil,
		"precio_kg_centavos": nil, "margen_estimado_pb": nil,
	}
	for k, v := range campos {
		if _, ok := m[k]; !ok {
			panic("campo de producto desconocido en la prueba: " + k)
		}
		m[k] = v
	}
	return m
}

// jamon es HU-02: PLU 101 Jamón cocido a $12.000/kg en Fiambrería.
func (a *api) jamon() map[string]any {
	return producto(map[string]any{
		"nombre": "Jamón cocido", "categoria_id": a.categoria("Fiambrería", "Fiambrería"),
		"tipo": "PESABLE", "plu": 101, "precio_kg_centavos": 1_200_000,
	})
}

// yerba es un NORMAL de Almacén/General a $4.500.
func (a *api) yerba(ref string) map[string]any {
	return producto(map[string]any{
		"referencia": ref, "nombre": "Yerba Playadito 1 kg", "marca": "Playadito",
		"categoria_id": a.categoria("Almacén", "General"), "precio_venta_centavos": 450000,
	})
}

// cuerpoDe convierte un producto leído de la API en el cuerpo de un PUT.
func cuerpoDe(p map[string]any) map[string]any {
	c := producto(nil)
	for k := range c {
		c[k] = p[k]
	}
	return c
}
