// RF-62 y HU-05 @PC-1 "Categorización asistida": POST
// /api/catalogo/categorizacion/aplicar (plan T-PC1-07, "API"):
//
//	{"items":[{"producto_id","categoria_id_actual","marca_actual","categoria_id",
//	  "categoria_nueva":{"rubro_id","nombre"},"marca"}]}   (1 a 100 ítems)
//	→ 200 {"aplicados":[ids],"categorias_creadas":[{"id","rubro_id","nombre"}],
//	       "rechazados":[{"producto_id","motivo","mensaje"}]}
//
// categoria_id y categoria_nueva son excluyentes; marca null = no cambia;
// marca_actual null = sin marca. Mux real, SQLite en t.TempDir(). T-PC1-07 (b).
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strings"
	"testing"

	"pos/backend/internal/shared/servidor"
)

const rutaAplicar = "/api/catalogo/categorizacion/aplicar"

// item arma un ítem completo (los opcionales en null).
func item(productoID, categoriaActual int64, marcaActual any, campos map[string]any) map[string]any {
	m := map[string]any{
		"producto_id": productoID, "categoria_id_actual": categoriaActual, "marca_actual": marcaActual,
		"categoria_id": nil, "categoria_nueva": nil, "marca": nil,
	}
	for k, v := range campos {
		if _, ok := m[k]; !ok {
			panic("campo de ítem desconocido en la prueba: " + k)
		}
		m[k] = v
	}
	return m
}

func clavesOrdenadas(m map[string]any) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

// RF-62 HU-05: límites del lote, forma de la respuesta y mensaje "cambiado".
func TestAPI_Aplicar(t *testing.T) {
	a := nuevaAPI(t, true)
	general := a.categoria("Almacén", "General")
	catAlmacen := a.categoria("Almacén", "Almacén")
	var almacen int64
	for _, r := range a.pedir("GET", "/api/rubros", nil).quiere(t, 200).lista(t) {
		if r["nombre"] == "Almacén" {
			almacen = id(t, r)
		}
	}
	sinMarca := func(ref, nombre string) int64 {
		p := a.yerba(ref)
		p["nombre"], p["marca"] = nombre, nil
		return id(t, a.pedir("POST", "/api/productos", p).quiere(t, 201).objeto(t))
	}
	yerba := sinMarca("4001", "Yerba Playadito 1kg")
	leche := sinMarca("4002", "Leche entera 1L")
	galletitas := sinMarca("4003", "Galletitas Criollitas")

	t.Run("sin ítems", func(t *testing.T) {
		a.pedir("POST", rutaAplicar, map[string]any{"items": []any{}}).quiereError(t, http.StatusBadRequest, "datos_invalidos")
		a.pedir("POST", rutaAplicar, `{"items":null}`).quiereError(t, http.StatusBadRequest, "datos_invalidos")
	})
	t.Run("101 ítems", func(t *testing.T) {
		items := make([]any, 101)
		for i := range items {
			items[i] = item(int64(900001+i), general, nil, map[string]any{"categoria_id": catAlmacen})
		}
		a.pedir("POST", rutaAplicar, map[string]any{"items": items}).quiereError(t, http.StatusBadRequest, "datos_invalidos")
	})
	// Peor caso del tope (revisión ronda 1): 100 ítems con IDs de 19 cifras,
	// marca actual y nueva de 60 letras y categoría nueva de 100, todo con
	// tildes (2 bytes en UTF-8), entran en servidor.MaxCuerpo (64 KiB).
	t.Run("100 ítems en el peor caso se aceptan", func(t *testing.T) {
		marcaLarga := strings.Repeat("á", 60)
		nombreLargo := strings.Repeat("ñ", 100)
		items := make([]any, 100)
		for i := range items {
			items[i] = item(int64(9_000_000_000_000_000_001+i), 9_000_000_000_000_000_001, marcaLarga, map[string]any{
				"categoria_nueva": map[string]any{"rubro_id": int64(9_000_000_000_000_000_001), "nombre": nombreLargo},
				"marca":           marcaLarga,
			})
		}
		cuerpo, err := json.Marshal(map[string]any{"items": items})
		if err != nil {
			t.Fatal(err)
		}
		if len(cuerpo) > servidor.MaxCuerpo {
			t.Fatalf("el cuerpo de prueba mide %d bytes; no entra en %d", len(cuerpo), servidor.MaxCuerpo)
		}
		m := a.pedir("POST", rutaAplicar, string(cuerpo)).quiere(t, http.StatusOK).objeto(t)
		if r, _ := m["rechazados"].([]any); len(r) != 100 {
			t.Errorf("rechazados = %d; quiero 100 (productos inexistentes)", len(r))
		}
	})
	t.Run("producto repetido", func(t *testing.T) {
		a.pedir("POST", rutaAplicar, map[string]any{"items": []any{
			item(yerba, general, nil, map[string]any{"categoria_id": catAlmacen}),
			item(yerba, general, nil, map[string]any{"marca": "Playadito"}),
		}}).quiereError(t, http.StatusBadRequest, "datos_invalidos")
	})
	t.Run("JSON inválido o campo desconocido", func(t *testing.T) {
		a.pedir("POST", rutaAplicar, `{"items":[`).quiereError(t, http.StatusBadRequest, "datos_invalidos")
		a.pedir("POST", rutaAplicar, map[string]any{"items": []any{item(yerba, general, nil, map[string]any{"categoria_id": catAlmacen})}, "otro": 1}).
			quiereError(t, http.StatusBadRequest, "datos_invalidos")
		malo := item(yerba, general, nil, map[string]any{"categoria_id": catAlmacen})
		malo["precio_venta_centavos"] = 1
		a.pedir("POST", rutaAplicar, map[string]any{"items": []any{malo}}).quiereError(t, http.StatusBadRequest, "datos_invalidos")
	})

	t.Run("cambiado", func(t *testing.T) {
		m := a.pedir("POST", rutaAplicar, map[string]any{"items": []any{
			item(galletitas, catAlmacen, nil, map[string]any{"categoria_id": catAlmacen, "marca": "Bagley"}),
		}}).quiere(t, http.StatusOK).objeto(t)
		rs, _ := m["rechazados"].([]any)
		if len(rs) != 1 {
			t.Fatalf("rechazados = %v; quiero 1", m["rechazados"])
		}
		r, _ := rs[0].(map[string]any)
		if !reflect.DeepEqual(clavesOrdenadas(r), []string{"mensaje", "motivo", "producto_id"}) ||
			num(t, r, "producto_id") != galletitas || r["motivo"] != "cambiado" ||
			r["mensaje"] != "El producto cambió mientras revisabas. Volvé a pedir la sugerencia." {
			t.Errorf("rechazo = %v", r)
		}
		if ap, ok := m["aplicados"].([]any); !ok || len(ap) != 0 {
			t.Errorf("aplicados = %#v; quiero []", m["aplicados"])
		}
	})

	t.Run("forma de la respuesta", func(t *testing.T) {
		m := a.pedir("POST", rutaAplicar, map[string]any{"items": []any{
			item(yerba, general, nil, map[string]any{"categoria_id": catAlmacen, "marca": "Playadito"}),
			item(leche, general, nil, map[string]any{"categoria_nueva": map[string]any{"rubro_id": almacen, "nombre": "Lácteos"}}),
		}}).quiere(t, http.StatusOK).objeto(t)
		if got := clavesOrdenadas(m); !reflect.DeepEqual(got, []string{"aplicados", "categorias_creadas", "rechazados"}) {
			t.Errorf("claves = %v", got)
		}
		ap, _ := m["aplicados"].([]any)
		if len(ap) != 2 || fmt.Sprint(ap) != fmt.Sprint([]any{json.Number(fmt.Sprint(yerba)), json.Number(fmt.Sprint(leche))}) {
			t.Errorf("aplicados = %v; quiero [%d %d]", m["aplicados"], yerba, leche)
		}
		if rs, ok := m["rechazados"].([]any); !ok || len(rs) != 0 {
			t.Errorf("rechazados = %#v; quiero []", m["rechazados"])
		}
		cs, _ := m["categorias_creadas"].([]any)
		if len(cs) != 1 {
			t.Fatalf("categorias_creadas = %v; quiero 1", m["categorias_creadas"])
		}
		c, _ := cs[0].(map[string]any)
		if !reflect.DeepEqual(clavesOrdenadas(c), []string{"id", "nombre", "rubro_id"}) ||
			num(t, c, "rubro_id") != almacen || c["nombre"] != "Lácteos" || id(t, c) <= 0 {
			t.Errorf("categoría creada = %v", c)
		}

		y := a.pedir("GET", fmt.Sprintf("/api/productos/%d", yerba), nil).quiere(t, 200).objeto(t)
		if num(t, y, "categoria_id") != catAlmacen || y["marca"] != "Playadito" {
			t.Errorf("yerba = %v", y)
		}
		l := a.pedir("GET", fmt.Sprintf("/api/productos/%d", leche), nil).quiere(t, 200).objeto(t)
		if num(t, l, "categoria_id") != id(t, c) || l["marca"] != nil {
			t.Errorf("leche = %v", l)
		}
		g := a.pedir("GET", fmt.Sprintf("/api/productos/%d", galletitas), nil).quiere(t, 200).objeto(t)
		if num(t, g, "categoria_id") != general || g["marca"] != nil {
			t.Errorf("galletitas cambió: %v", g)
		}
	})

	t.Run("método equivocado", func(t *testing.T) {
		if r := a.pedir("GET", rutaAplicar, nil); r.codigo != http.StatusMethodNotAllowed {
			t.Errorf("GET = %d; quiero 405", r.codigo)
		}
	})
}
