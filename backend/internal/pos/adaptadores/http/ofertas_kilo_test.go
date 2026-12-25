// RF-14 RF-30 RF-63 @PC-5 HU-11, propuesta 0130 (T-NUE-135): el panel, la búsqueda, el código y el consultor dan el precio
// normal y el de la oferta; la línea del ticket dice de qué tipo es la oferta.
package http_test

import (
	"encoding/json"
	"net/http"
	"testing"

	ofcatalogo "pos/backend/internal/ofertas/adaptadores/catalogo"
	ofsqlite "pos/backend/internal/ofertas/adaptadores/sqlite"
	ofservicio "pos/backend/internal/ofertas/servicio"
	posofertas "pos/backend/internal/pos/adaptadores/ofertas"
	"pos/backend/internal/shared/reloj"
)

func (a *api) json(ruta string) map[string]any {
	a.t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(a.get(ruta).quiere(a.t, http.StatusOK).cuerpo), &m); err != nil {
		a.t.Fatal(err)
	}
	return m
}

func (a *api) oferta(tipo string, precio int64, minima any, producto int64) int64 {
	a.t.Helper()
	r, err := a.base.Escritor().ExecContext(a.t.Context(), `INSERT INTO oferta (titulo, tipo, estado, precio_centavos, cantidad_minima,
		margen_minimo_pb, vigencia_desde, vigencia_hasta, created_at, updated_at)
		VALUES ('Oferta', ?, 'ACTIVA', ?, ?, 0, '2020-01-01T03:00:00.000Z', '2099-01-03T03:00:00.000Z', '2020-01-01T03:00:00.000Z', '2020-01-01T03:00:00.000Z')`,
		tipo, precio, minima)
	if err != nil {
		a.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	if _, err := a.base.Escritor().ExecContext(a.t.Context(), "INSERT INTO oferta_item (oferta_id, producto_id, cantidad_milesimas, rol) VALUES (?, ?, 1000, 'ITEM')", id, producto); err != nil {
		a.t.Fatal(err)
	}
	return id
}

// productoCon siembra un producto por unidad y devuelve su id.
func (a *api) productoCon(nombre string, precio int64, cod string) (id int64) {
	a.t.Helper()
	a.sembrarProducto(nombre, precio, cod)
	if err := a.base.Lector().QueryRowContext(a.t.Context(), "SELECT id FROM producto WHERE nombre = ?", nombre).Scan(&id); err != nil {
		a.t.Fatal(err)
	}
	return id
}

func TestPrecioDeOferta_EnLasLecturasDeLaCaja(t *testing.T) {
	a := nuevaAPI(t, true)
	a.pos.ConOfertas(posofertas.Nuevo(ofservicio.Nuevo(a.base, ofsqlite.NuevoRepositorio(a.base), ofcatalogo.Nuevo(a.cat), reloj.NuevoFalso(fechaRef), nil, nil, 0)))
	tomate := a.sembrarPesable("Tomate redondo", 300, 200_000, a.categoriaPorNombre("Verdulería", "Verdulería"))
	papa := a.sembrarPesable("Papa negra", 301, 110_000, a.categoriaPorNombre("Verdulería", "Verdulería"))
	coca := a.productoCon("Coca-Cola 2,25 L", 310_000, "7790895000997")
	yogur := a.productoCon("Yogur", 190_000, "7790895000980")
	kilo := a.oferta("PRECIO", 150_000, nil, tomate)
	a.oferta("PRECIO", 120_000, nil, papa) // más cara que el precio normal: no conviene, no se muestra
	unidad := a.oferta("PRECIO", 280_000, nil, coca)
	a.oferta("CANTIDAD", 300_000, 2, yogur) // no baja el precio de uno

	quiere := func(donde string, m map[string]any, normal string, precioNormal float64, precio any, oferta any) {
		t.Helper()
		if m == nil {
			t.Errorf("%s: no está", donde)
			return
		}
		if id, ok := oferta.(int64); ok {
			oferta = float64(id)
		}
		if m[normal] != precioNormal || m["precio_oferta_centavos"] != precio || m["oferta_id"] != oferta {
			t.Errorf("%s: normal %v, oferta %v (%v); quiero %v, %v (%v)", donde, m[normal], m["precio_oferta_centavos"], m["oferta_id"], precioNormal, precio, oferta)
		}
		if _, hay := m["precio_oferta_centavos"]; !hay {
			t.Errorf("%s: falta la clave precio_oferta_centavos", donde)
		}
	}
	buscar := func(lista any, id int64) map[string]any {
		for _, p := range lista.([]any) {
			if m := p.(map[string]any); m["producto_id"] == float64(id) {
				return m
			}
		}
		return nil
	}

	for _, c := range a.json("/api/caja/panel")["categorias"].([]any) {
		if cat := c.(map[string]any); cat["categoria_nombre"] == "Verdulería" {
			quiere("panel tomate", buscar(cat["productos"], tomate), "precio_kg_centavos", 200_000, 150_000.0, kilo)
			quiere("panel papa", buscar(cat["productos"], papa), "precio_kg_centavos", 110_000, nil, nil)
		}
	}
	quiere("búsqueda tomate", buscar(a.json("/api/caja/busqueda?tipo=articulo&texto=tomate")["resultados"], tomate), "precio_kg_centavos", 200_000, 150_000.0, kilo)
	quiere("búsqueda coca", buscar(a.json("/api/caja/busqueda?tipo=articulo&texto=coca")["resultados"], coca), "precio_venta_centavos", 310_000, 280_000.0, unidad)
	quiere("búsqueda yogur", buscar(a.json("/api/caja/busqueda?tipo=articulo&texto=yogur")["resultados"], yogur), "precio_venta_centavos", 190_000, nil, nil)
	quiere("consultor por nombre", buscar(a.json("/api/caja/consultor?q=tomate")["resultados"], tomate), "precio_kg_centavos", 200_000, 150_000.0, kilo)
	quiere("código 300", a.json("/api/caja/ticket/codigo/300")["producto"].(map[string]any), "precio_kg_centavos", 200_000, 150_000.0, kilo)
	quiere("consultor 300", a.json("/api/caja/consultor/300?origen=teclado")["producto"].(map[string]any), "precio_kg_centavos", 200_000, 150_000.0, kilo)
	quiere("consultor coca", a.json("/api/caja/consultor/7790895000997?origen=lector")["producto"].(map[string]any), "precio_venta_centavos", 310_000, 280_000.0, unidad)
	if o := a.json("/api/caja/consultor/300/extra?origen=teclado")["oferta"]; o != "$1.500 el kilo hasta el 02/01" {
		t.Errorf("texto del consultor = %v", o)
	}

	a.post("/api/caja/ticket/escanear", `{"codigo":"7790895000997","origen":"lector"}`).quiere(t, http.StatusOK)
	a.post("/api/caja/ticket/escanear", `{"codigo":"7790895000980","origen":"lector","multiplicador":2}`).quiere(t, http.StatusOK)
	a.post("/api/caja/ticket/escanear", `{"codigo":"301","origen":"teclado","gramos_milesimas":500}`).quiere(t, http.StatusOK)
	cuerpo := a.post("/api/caja/ticket/escanear", `{"codigo":"300","origen":"teclado","gramos_milesimas":640}`).quiere(t, http.StatusOK).cuerpo
	var respuesta map[string]any
	if err := json.Unmarshal([]byte(cuerpo), &respuesta); err != nil {
		t.Fatal(err)
	}
	// Lo mismo recién cargado que releído de la base.
	for donde, venta := range map[string]any{"al cargar": respuesta["venta"], "releído": a.json("/api/caja/ticket")["venta"]} {
		var tipos []any
		for _, it := range venta.(map[string]any)["items"].([]any) {
			tipos = append(tipos, it.(map[string]any)["oferta_tipo"])
		}
		if len(tipos) != 5 || tipos[0] != "PRECIO" || tipos[1] != "CANTIDAD" || tipos[2] != "CANTIDAD" || tipos[3] != nil || tipos[4] != "PRECIO" {
			t.Errorf("%s: oferta_tipo por línea = %v; quiero PRECIO, CANTIDAD, CANTIDAD (ajuste), nada, PRECIO", donde, tipos)
		}
	}
}
