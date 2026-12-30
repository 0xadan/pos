// HU-05 @PC-1 "Categorización asistida" de punta a punta (plan T-PC1-07 b,
// cmd/server), con el servidor real y POS_LLM=falso (nunca el proveedor):
//
//	Dado que todos los artículos llegan en la categoría "General"   (importar)
//	Cuando solicito "Sugerir categorías"                             (sugerir)
//	Entonces la IA propone rubro, categoría y marca por artículo     (3 sugerencias)
//	y nada se guarda sin mi confirmación                             (base igual;
//	                                                                  aplicar 2 de 3)
//
// Rutas bajo ProtegerOrigen (ADR 0003). RF-62, RNF-04. T-PC1-07 (b).
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"
)

type sugerenciaAPI struct {
	ProductoID      int64   `json:"producto_id"`
	Nombre          string  `json:"nombre"`
	MarcaActual     *string `json:"marca_actual"`
	CategoriaActual struct {
		ID      int64  `json:"id"`
		Nombre  string `json:"nombre"`
		RubroID int64  `json:"rubro_id"`
	} `json:"categoria_actual"`
	Sugerencia struct {
		RubroID     int64  `json:"rubro_id"`
		Rubro       string `json:"rubro"`
		CategoriaID *int64 `json:"categoria_id"`
		Categoria   string `json:"categoria"`
		Marca       string `json:"marca"`
		ConfianzaPB int64  `json:"confianza_pb"`
	} `json:"sugerencia"`
	AplicarCategoria bool `json:"aplicar_categoria"`
	AplicarMarca     bool `json:"aplicar_marca"`
}

// fotoCatalogo junta lo que devuelve la API del catálogo (productos con
// updated_at y categorías de cada rubro): dos fotos iguales = nada cambió.
func fotoCatalogo(t *testing.T, c clienteAPI) string {
	t.Helper()
	var b strings.Builder
	s, p := c.pedir("GET", "/api/productos?incluir_bajas=true", nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET /api/productos = %d %s", s, p)
	}
	b.Write(p)
	s, r := c.pedir("GET", "/api/rubros?incluir_bajas=true", nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET /api/rubros = %d %s", s, r)
	}
	b.Write(r)
	var rubros []struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(r, &rubros); err != nil {
		t.Fatal(err)
	}
	for _, rb := range rubros {
		_, cs := c.pedir("GET", fmt.Sprintf("/api/categorias?rubro_id=%d&incluir_bajas=true", rb.ID), nil, nil)
		b.Write(cs)
	}
	return b.String()
}

func TestFlujo_SugerirYConfirmar_HU05(t *testing.T) {
	env, _ := envMigrada(t)
	env["POS_LLM"] = "falso"
	fijarPINPrevio(t, env)
	e := arrancar(t, env)
	c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 10 * time.Second}}
	c.cookie = sembrarSesion(t, env["POS_DIR_DATOS"])

	if s, b := c.pedir("PUT", "/api/ia/clave", map[string]string{"clave": claveCentinela, "pin": pinBueno}, nil); s != http.StatusNoContent {
		t.Fatalf("PUT /api/ia/clave = %d %s", s, b)
	}

	// Las sugerencias son solo del Dueño verificado.
	if s, b := c.pedir("POST", "/api/operador", map[string]any{"usuario_id": 1, "pin": pinBueno},
		map[string]string{"Origin": "http://" + e.addr}); s != http.StatusOK {
		t.Fatalf("verificar al Dueño = %d %s", s, b)
	}

	// Dado que todos los artículos llegan en "General" (importador StarPOS).
	csv := bytes.Join([][]byte{
		[]byte("referencia;nombre;barra;precio;costo;iva;tipo;activo"),
		[]byte("6001;Yerba Playadito 1kg;6001;4500.0;0.0;21.0;NORMAL;S"),
		[]byte("6002;Leche entera 1L;6002;1500.0;0.0;21.0;NORMAL;S"),
		[]byte("6003;Galletitas Criollitas;6003;900.0;0.0;21.0;NORMAL;S"),
	}, []byte("\n"))
	if s, b := c.pedirMultipart("/api/catalogo/importar/starpos", "ini.csv", csv, "", nil); s != http.StatusOK {
		t.Fatalf("importar = %d %s", s, b)
	}

	// Host u Origin ajenos: 403.
	if s, _ := c.pedir("POST", "/api/ia/categorizacion/sugerir", map[string]any{"categoria_id": nil, "desde_id": 0, "limite": nil},
		map[string]string{"Origin": "http://evil.example"}); s != http.StatusForbidden {
		t.Errorf("sugerir con Origin ajeno = %d; quiero 403", s)
	}
	if s, _ := c.pedir("POST", "/api/catalogo/categorizacion/aplicar", map[string]any{"items": []any{}},
		map[string]string{"Origin": "http://evil.example"}); s != http.StatusForbidden {
		t.Errorf("aplicar con Origin ajeno = %d; quiero 403", s)
	}

	antes := fotoCatalogo(t, c)

	// Cuando solicito "Sugerir categorías".
	s, b := c.pedir("POST", "/api/ia/categorizacion/sugerir", map[string]any{"categoria_id": nil, "desde_id": 0, "limite": nil},
		map[string]string{"Origin": "http://" + e.addr})
	if s != http.StatusOK {
		t.Fatalf("sugerir = %d %s", s, b)
	}
	var res struct {
		Sugerencias   []sugerenciaAPI  `json:"sugerencias"`
		SinSugerencia []map[string]any `json:"sin_sugerencia"`
		Siguiente     *int64           `json:"siguiente_desde_id"`
	}
	if err := json.Unmarshal(b, &res); err != nil {
		t.Fatalf("sugerir: %s (%v)", b, err)
	}
	// Entonces la IA propone rubro, categoría y marca por artículo.
	if len(res.Sugerencias) != 3 || len(res.SinSugerencia) != 0 || res.Siguiente != nil {
		t.Fatalf("sugerir = %s; quiero 3 sugerencias", b)
	}
	var nombres []string
	for _, sg := range res.Sugerencias {
		nombres = append(nombres, sg.Nombre)
		if sg.CategoriaActual.Nombre != "General" || sg.Sugerencia.Rubro != "Almacén" || sg.Sugerencia.Categoria != "Almacén" ||
			sg.Sugerencia.CategoriaID == nil || !sg.AplicarCategoria || sg.AplicarMarca || sg.Sugerencia.ConfianzaPB != 5000 {
			t.Errorf("sugerencia = %+v; quiero General → Almacén/Almacén (falso), tildada", sg)
		}
	}
	if !reflect.DeepEqual(nombres, []string{"Yerba Playadito 1kg", "Leche entera 1L", "Galletitas Criollitas"}) {
		t.Errorf("productos sugeridos = %v", nombres)
	}
	// ... y nada se guarda sin mi confirmación.
	if despues := fotoCatalogo(t, c); despues != antes {
		t.Fatalf("sugerir cambió el catálogo:\nantes   %s\ndespués %s", antes, despues)
	}

	// Confirmo solo las dos primeras.
	var items []map[string]any
	for _, sg := range res.Sugerencias[:2] {
		items = append(items, map[string]any{
			"producto_id": sg.ProductoID, "categoria_id_actual": sg.CategoriaActual.ID, "marca_actual": sg.MarcaActual,
			"categoria_id": *sg.Sugerencia.CategoriaID, "categoria_nueva": nil, "marca": nil,
		})
	}
	s, b = c.pedir("POST", "/api/catalogo/categorizacion/aplicar", map[string]any{"items": items},
		map[string]string{"Origin": "http://" + e.addr})
	if s != http.StatusOK {
		t.Fatalf("aplicar = %d %s", s, b)
	}
	var ap struct {
		Aplicados  []int64          `json:"aplicados"`
		Creadas    []map[string]any `json:"categorias_creadas"`
		Rechazados []map[string]any `json:"rechazados"`
	}
	if err := json.Unmarshal(b, &ap); err != nil || len(ap.Aplicados) != 2 || len(ap.Creadas) != 0 || len(ap.Rechazados) != 0 {
		t.Fatalf("aplicar = %s (%v); quiero 2 aplicados", b, err)
	}

	for i, sg := range res.Sugerencias {
		s, b := c.pedir("GET", fmt.Sprintf("/api/productos/%d", sg.ProductoID), nil, nil)
		var p struct {
			CategoriaID int64 `json:"categoria_id"`
		}
		if err := json.Unmarshal(b, &p); s != http.StatusOK || err != nil {
			t.Fatalf("GET producto = %d %s", s, b)
		}
		quiero := sg.CategoriaActual.ID
		if i < 2 {
			quiero = *sg.Sugerencia.CategoriaID
		}
		if p.CategoriaID != quiero {
			t.Errorf("%s: categoría %d; quiero %d", sg.Nombre, p.CategoriaID, quiero)
		}
	}
	apagar(t, e)

	if strings.Contains(e.stderr.String(), claveCentinela) {
		t.Error("el log del servidor tiene la clave")
	}
}
