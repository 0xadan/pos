// RF-62 y HU-05 @PC-1 "Categorización asistida": POST
// /api/ia/categorizacion/sugerir (plan T-PC1-07, "API" y "Ajustes"):
//
//	{"categoria_id":null,"desde_id":0,"limite":null}
//	→ 200 {"sugerencias":[{"producto_id","nombre","marca_actual",
//	        "categoria_actual":{"id","nombre","rubro_id"},
//	        "sugerencia":{"rubro_id","rubro","categoria_id","categoria","marca","confianza_pb"},
//	        "aplicar_categoria","aplicar_marca"}],
//	       "sin_sugerencia":[{"producto_id","nombre","motivo"}],"siguiente_desde_id"}
//
// categoria_id null en la sugerencia = categoría nueva; marca_actual null =
// sin marca; las listas van siempre como arreglo. Errores: ia_desactivada
// 409, ia_sin_clave 409 (también clave dañada, con otro mensaje),
// ia_clave_rechazada 502, ia_no_disponible 503, ia_respuesta_invalida 502.
// RNF-04: ninguna respuesta ni el registro llevan la clave. Mux real, SQLite
// en t.TempDir(), LLM falso y lector real del catálogo. T-PC1-07 (b).
package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"testing"

	catfotos "pos/backend/internal/catalogo/adaptadores/fotos"
	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catservicio "pos/backend/internal/catalogo/servicio"
	lectorcat "pos/backend/internal/compras_ia/adaptadores/catalogo"
	"pos/backend/internal/compras_ia/adaptadores/falso"
	iahttp "pos/backend/internal/compras_ia/adaptadores/http"
	"pos/backend/internal/compras_ia/adaptadores/sqlite"
	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/compras_ia/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const (
	rutaSugerir    = "/api/ia/categorizacion/sugerir"
	pedidoSugerir  = `{"categoria_id":null,"desde_id":0,"limite":null}`
	fechaDatos     = "2026-12-01T12:00:00.000Z"
	msjRespInvalid = "La IA contestó algo que no se entendió. Probá de nuevo."
)

type apiCat struct {
	*api
	llm      *falso.LLM
	cat      *catservicio.Servicio
	cifrador *cifrado.Cifrador
}

// nuevaAPICat es nuevaAPI con el lector del catálogo y el LLM a mano.
func nuevaAPICat(t *testing.T, iaHabilitada bool) *apiCat {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(inicio)
	aud := auditoria.NuevoServicio(r, b, append(usuarios.Acciones(), auditoria.AccionConfiguracionCambiada)...)
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var caja int64
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}
	c, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	a := &apiCat{api: &api{t: t, base: b, aut: &autorizadorFalso{dueno: u.ID}, log: &bytes.Buffer{}}, llm: falso.Nuevo(), cifrador: c}
	logger := slog.New(slog.NewTextHandler(a.log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	catSvc := catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, auditoria.NuevoServicio(r, b, catservicio.Acciones()...))
	catSvc.FijarArchivosFoto(catfotos.Nuevo(filepath.Join(t.TempDir(), "fotos")))
	a.cat = catSvc
	svc := servicio.Nuevo(servicio.Deps{
		Base: b, Reloj: r, Auditoria: aud, Almacen: sqlite.NuevoAlmacenClave(c), Catalogo: lectorcat.NuevoLector(catSvc), Fotos: lectorcat.NuevoFotos(catSvc),
		LLM: a.llm, Autorizador: a.aut, Config: servicio.ConfigPorDefecto(), IAHabilitada: iaHabilitada,
		DuenoID: u.ID, Logger: logger, UsosFondo: sqlite.NuevoUsosFondo(b),
	})
	mux := http.NewServeMux()
	iahttp.Rutas(svc, logger)(mux)
	a.mux = conCaja(mux)
	return a
}

func (a *apiCat) cargarClave() {
	a.t.Helper()
	if s, b := a.pedir("PUT", "/api/ia/clave", a.json(map[string]string{"clave": centinela, "pin": pinBueno})); s != http.StatusNoContent {
		a.t.Fatalf("PUT /api/ia/clave = %d %s", s, b)
	}
}

func (a *apiCat) idDe(q string, args ...any) int64 {
	a.t.Helper()
	var id int64
	if err := a.base.Lector().QueryRowContext(a.t.Context(), q, args...).Scan(&id); err != nil {
		a.t.Fatalf("%s %v: %v", q, args, err)
	}
	return id
}

func (a *apiCat) categoriaID(rubro, nombre string) int64 {
	return a.idDe(`SELECT c.id FROM categoria c JOIN rubro r ON r.id = c.rubro_id
		WHERE r.nombre = ? AND c.nombre = ? AND c.deleted_at IS NULL`, rubro, nombre)
}

func (a *apiCat) producto(nombre, marca string, categoriaID int64) int64 {
	a.t.Helper()
	var m any
	if marca != "" {
		m = marca
	}
	res, err := a.base.Escritor().ExecContext(a.t.Context(), `INSERT INTO producto (nombre, marca, categoria_id, tipo,
		precio_venta_centavos, precio_actualizado_en, activo, created_at, updated_at)
		VALUES (?, ?, ?, 'NORMAL', 100000, ?, 1, ?, ?)`, nombre, m, categoriaID, fechaDatos, fechaDatos, fechaDatos)
	if err != nil {
		a.t.Fatal(err)
	}
	id, _ := res.LastInsertId()
	return id
}

// objetoJSON decodifica con números como json.Number.
func objetoJSON(t *testing.T, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("no es un objeto JSON: %q", b)
	}
	return m
}

func claves(m map[string]any) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func entero(t *testing.T, v any) int64 {
	t.Helper()
	n, ok := v.(json.Number)
	if !ok {
		t.Fatalf("%#v no es un número", v)
	}
	i, err := n.Int64()
	if err != nil {
		t.Fatalf("%s no es entero", n)
	}
	return i
}

// RF-62 HU-05 RNF-04: forma de la respuesta, paginación y errores.
func TestAPI_Sugerir(t *testing.T) {
	a := nuevaAPICat(t, true)
	a.cargarClave()
	general := a.categoriaID("Almacén", "General")
	catAlmacen := a.categoriaID("Almacén", "Almacén")
	almacen := a.idDe("SELECT id FROM rubro WHERE nombre = 'Almacén'")
	yerba := a.producto("Yerba Playadito 1kg", "", general)
	leche := a.producto("Leche entera 1L", "La Serenísima", general)
	galletitas := a.producto("Galletitas Criollitas", "", general)

	a.llm.Responder = func(_ context.Context, _ registro.Secreto, _ dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error) {
		return []dominio.SugerenciaCruda{
			{ProductoID: yerba, RubroID: almacen, Categoria: "Yerbas", Marca: "Playadito", ConfianzaPct: 90},
			{ProductoID: leche, RubroID: almacen, Categoria: "almacén", Marca: "", ConfianzaPct: 50},
		}, nil
	}

	t.Run("forma", func(t *testing.T) {
		s, b := a.pedir("POST", rutaSugerir, pedidoSugerir)
		if s != http.StatusOK {
			t.Fatalf("POST %s = %d %s", rutaSugerir, s, b)
		}
		m := objetoJSON(t, b)
		if got := claves(m); !reflect.DeepEqual(got, []string{"siguiente_desde_id", "sin_sugerencia", "sugerencias"}) {
			t.Errorf("claves = %v", got)
		}
		if v, ok := m["siguiente_desde_id"]; !ok || v != nil {
			t.Errorf("siguiente_desde_id = %v; quiero null", v)
		}
		sugs, _ := m["sugerencias"].([]any)
		if len(sugs) != 2 {
			t.Fatalf("sugerencias = %v; quiero 2", m["sugerencias"])
		}

		y, _ := sugs[0].(map[string]any)
		if got := claves(y); !reflect.DeepEqual(got, []string{"aplicar_categoria", "aplicar_marca", "categoria_actual", "marca_actual", "nombre", "producto_id", "sugerencia"}) {
			t.Errorf("claves de una sugerencia = %v", got)
		}
		if entero(t, y["producto_id"]) != yerba || y["nombre"] != "Yerba Playadito 1kg" || y["marca_actual"] != nil ||
			y["aplicar_categoria"] != true || y["aplicar_marca"] != true {
			t.Errorf("yerba = %v", y)
		}
		ca, _ := y["categoria_actual"].(map[string]any)
		if !reflect.DeepEqual(claves(ca), []string{"id", "nombre", "rubro_id"}) ||
			entero(t, ca["id"]) != general || ca["nombre"] != "General" || entero(t, ca["rubro_id"]) != almacen {
			t.Errorf("categoria_actual = %v", ca)
		}
		sg, _ := y["sugerencia"].(map[string]any)
		if !reflect.DeepEqual(claves(sg), []string{"categoria", "categoria_id", "confianza_pb", "marca", "rubro", "rubro_id"}) {
			t.Errorf("claves de sugerencia = %v", claves(sg))
		}
		if v, ok := sg["categoria_id"]; !ok || v != nil || sg["categoria"] != "Yerbas" || entero(t, sg["rubro_id"]) != almacen ||
			sg["rubro"] != "Almacén" || sg["marca"] != "Playadito" || entero(t, sg["confianza_pb"]) != 9000 {
			t.Errorf("sugerencia de la yerba = %v; quiero «Yerbas» nueva (categoria_id null), 9000 pb", sg)
		}

		l, _ := sugs[1].(map[string]any)
		sl, _ := l["sugerencia"].(map[string]any)
		if entero(t, l["producto_id"]) != leche || l["marca_actual"] != "La Serenísima" || l["aplicar_categoria"] != true ||
			l["aplicar_marca"] != false || entero(t, sl["categoria_id"]) != catAlmacen || sl["categoria"] != "Almacén" ||
			entero(t, sl["confianza_pb"]) != 5000 {
			t.Errorf("leche = %v", l)
		}

		sin, ok := m["sin_sugerencia"].([]any)
		if !ok || len(sin) != 1 {
			t.Fatalf("sin_sugerencia = %v; quiero 1", m["sin_sugerencia"])
		}
		g, _ := sin[0].(map[string]any)
		if !reflect.DeepEqual(claves(g), []string{"motivo", "nombre", "producto_id"}) || entero(t, g["producto_id"]) != galletitas || g["motivo"] != "sin_respuesta" {
			t.Errorf("sin_sugerencia = %v", g)
		}
	})

	t.Run("listas vacías como arreglo", func(t *testing.T) {
		s, b := a.pedir("POST", rutaSugerir, `{"categoria_id":`+jsonNum(catAlmacen)+`,"desde_id":0,"limite":null}`)
		if s != http.StatusOK {
			t.Fatalf("= %d %s", s, b)
		}
		m := objetoJSON(t, b)
		if s, ok := m["sugerencias"].([]any); !ok || len(s) != 0 {
			t.Errorf("sugerencias = %#v; quiero []", m["sugerencias"])
		}
		if s, ok := m["sin_sugerencia"].([]any); !ok || len(s) != 0 {
			t.Errorf("sin_sugerencia = %#v; quiero []", m["sin_sugerencia"])
		}
	})

	t.Run("siguiente_desde_id", func(t *testing.T) {
		s, b := a.pedir("POST", rutaSugerir, `{"categoria_id":null,"desde_id":0,"limite":1}`)
		if s != http.StatusOK {
			t.Fatalf("= %d %s", s, b)
		}
		m := objetoJSON(t, b)
		if sig := entero(t, m["siguiente_desde_id"]); sig < yerba {
			t.Errorf("siguiente_desde_id = %d; quiero ≥ %d", sig, yerba)
		}
		s, b = a.pedir("POST", rutaSugerir, `{"categoria_id":null,"desde_id":`+jsonNum(leche)+`,"limite":null}`)
		m = objetoJSON(t, b)
		sin, _ := m["sin_sugerencia"].([]any)
		if s != http.StatusOK || len(sin) != 1 {
			t.Errorf("desde la leche = %d %s; quiero solo las galletitas", s, b)
		}
	})

	t.Run("límite de 1 a 100", func(t *testing.T) {
		if s, b := a.pedir("POST", rutaSugerir, `{"categoria_id":null,"desde_id":0,"limite":100}`); s != http.StatusOK {
			t.Errorf("límite 100 = %d %s; quiero 200", s, b)
		}
	})

	t.Run("datos inválidos", func(t *testing.T) {
		for _, cuerpo := range []string{`{"categoria_id":null`, `{"categoria_id":null,"desde_id":0,"limite":null,"otro":1}`, `{"desde_id":"x"}`,
			`{"categoria_id":null,"desde_id":0,"limite":0}`, `{"categoria_id":null,"desde_id":0,"limite":101}`,
			`{"categoria_id":null,"desde_id":-1,"limite":null}`, `{"categoria_id":0,"desde_id":0,"limite":null}`} {
			s, b := a.pedir("POST", rutaSugerir, cuerpo)
			if cod, _ := codigoError(t, b); s != http.StatusBadRequest || cod != "datos_invalidos" {
				t.Errorf("%s = %d %s; quiero 400 datos_invalidos", cuerpo, s, b)
			}
		}
	})

	errores := []struct {
		err     error
		estado  int
		codigo  string
		mensaje string
	}{
		{dominio.ErrLLMClaveRechazada, http.StatusBadGateway, "ia_clave_rechazada", "La IA rechazó la clave. Revisala en Configuración."},
		{dominio.ErrLLMNoDisponible, http.StatusServiceUnavailable, "ia_no_disponible", "No se pudo conectar con la IA. Probá más tarde."},
		{dominio.ErrLLMRespuestaInvalida, http.StatusBadGateway, "ia_respuesta_invalida", msjRespInvalid},
	}
	for _, c := range errores {
		t.Run(c.codigo, func(t *testing.T) {
			a.llm.Responder = func(context.Context, registro.Secreto, dominio.PedidoCategorizacion) ([]dominio.SugerenciaCruda, error) {
				return nil, c.err
			}
			s, b := a.pedir("POST", rutaSugerir, pedidoSugerir)
			cod, msj := codigoError(t, b)
			if s != c.estado || cod != c.codigo || msj != c.mensaje {
				t.Errorf("= %d %q %q; quiero %d %q %q", s, cod, msj, c.estado, c.codigo, c.mensaje)
			}
		})
	}

	if strings.Contains(a.respuestas.String(), centinela) {
		t.Error("alguna respuesta tiene la clave")
	}
	if strings.Contains(a.log.String(), centinela) {
		t.Error("el registro (slog) tiene la clave")
	}
}

func jsonNum(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

// RNF-10 RNF-04: IA desactivada, sin clave y clave dañada (409, sin llamar).
func TestAPI_Sugerir_SinIA(t *testing.T) {
	t.Run("desactivada", func(t *testing.T) {
		a := nuevaAPICat(t, false)
		a.cargarClave()
		a.producto("Yerba Playadito 1kg", "", a.categoriaID("Almacén", "General"))
		s, b := a.pedir("POST", rutaSugerir, pedidoSugerir)
		cod, msj := codigoError(t, b)
		if s != http.StatusConflict || cod != "ia_desactivada" || msj != "La IA está desactivada." {
			t.Errorf("= %d %q %q; quiero 409 ia_desactivada", s, cod, msj)
		}
		if n := len(a.llm.Llamadas()); n != 0 {
			t.Errorf("el LLM se llamó %d veces", n)
		}
	})
	t.Run("sin clave", func(t *testing.T) {
		a := nuevaAPICat(t, true)
		a.producto("Yerba Playadito 1kg", "", a.categoriaID("Almacén", "General"))
		s, b := a.pedir("POST", rutaSugerir, pedidoSugerir)
		cod, msj := codigoError(t, b)
		if s != http.StatusConflict || cod != "ia_sin_clave" || msj != "Falta cargar la clave de la IA." {
			t.Errorf("= %d %q %q; quiero 409 ia_sin_clave", s, cod, msj)
		}
		if n := len(a.llm.Llamadas()); n != 0 {
			t.Errorf("el LLM se llamó %d veces", n)
		}
	})
	t.Run("clave dañada", func(t *testing.T) {
		a := nuevaAPICat(t, true)
		a.cargarClave()
		a.producto("Yerba Playadito 1kg", "", a.categoriaID("Almacén", "General"))
		v, err := a.cifrador.Cifrar([]byte(centinela), "otro.proposito")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE secreto SET valor_cifrado = ? WHERE proposito = ?", v, proposito); err != nil {
			t.Fatal(err)
		}
		s, b := a.pedir("POST", rutaSugerir, pedidoSugerir)
		cod, msj := codigoError(t, b)
		if s != http.StatusConflict || cod != "ia_sin_clave" || msj != "Volvé a cargar la clave de la IA." {
			t.Errorf("= %d %q %q; quiero 409 ia_sin_clave «Volvé a cargar la clave de la IA.»", s, cod, msj)
		}
		if n := len(a.llm.Llamadas()); n != 0 {
			t.Errorf("el LLM se llamó %d veces", n)
		}
		if strings.Contains(a.respuestas.String(), centinela) || strings.Contains(a.log.String(), centinela) {
			t.Error("la clave aparece en una respuesta o en el registro")
		}
	})
}
