package http_test

import (
	"fmt"
	"net/http"
	"testing"
)

// RF-87 (T-NUE-30): «Quitar» un sinónimo es una baja lógica y se puede volver a cargar.
func TestHTTP_QuitarSinonimo_RF87(t *testing.T) {
	a := nuevaAPI(t, true)
	s := map[string]any{"termino": "birra", "tipo": "PALABRA", "equivalente": "cerveza", "categoria_id": nil, "ambos_sentidos": true}
	x := a.pedir("POST", "/api/sinonimos", s).quiere(t, http.StatusCreated).objeto(t)
	ruta := fmt.Sprintf("/api/sinonimos/%d", id(t, x))
	a.pedir("DELETE", ruta, nil).quiere(t, http.StatusNoContent)
	if l := a.pedir("GET", "/api/sinonimos", nil).quiere(t, 200).lista(t); len(l) != 0 {
		t.Errorf("lista = %v", l)
	}
	a.pedir("POST", ruta+"/activar", nil).quiereError(t, http.StatusNotFound, "no_existe")
	a.pedir("DELETE", ruta, nil).quiereError(t, http.StatusNotFound, "no_existe")
	a.pedir("POST", "/api/sinonimos", s).quiere(t, http.StatusCreated)
}

// RF-63 (T-NUE-30): la lista de categorías dice cuántos productos tiene cada una, y el resumen de rubros
// cuántas categorías y por qué no se puede borrar.
func TestHTTP_CategoriasYRubrosConCuentas_RF63(t *testing.T) {
	a := nuevaAPI(t, true)
	total := func() (n int) {
		for _, c := range a.pedir("GET", "/api/categorias", nil).quiere(t, 200).lista(t) {
			n += int(num(t, c, "productos"))
		}
		return n
	}
	antes := total()
	a.normalGrupo("Coca-Cola 2,25 L", 395_000, 0)
	if d := total() - antes; d != 1 {
		t.Errorf("productos en categorías sumó %d; quiero 1", d)
	}
	motivos := 0
	for _, r := range a.pedir("GET", "/api/rubros/resumen", nil).quiere(t, 200).lista(t) {
		if _, ok := r["categorias"]; !ok {
			t.Fatalf("falta categorias: %v", r)
		}
		if r["no_borrable"] == "con_productos" {
			motivos++
		}
	}
	if motivos < 1 {
		t.Errorf("rubros con productos = %d; quiero al menos 1", motivos)
	}
}

// RF-13 RF-93 (T-NUE-31): «Mandar las etiquetas a la cola» destildado.
func TestHTTP_CambioDeGrupoSinEtiquetas_RF13(t *testing.T) {
	a := nuevaAPI(t, true)
	p1 := id(t, a.normalGrupo("Yogur frutilla", 120_000, 88_000))
	p2 := id(t, a.normalGrupo("Yogur vainilla", 125_000, 91_000))
	pendientes := func() (n int) {
		if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM cola_etiqueta WHERE estado = 'PENDIENTE'").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	// El alta ya dejó sus etiquetas: se descartan para mirar solo las de los cambios.
	if _, err := a.base.Escritor().ExecContext(t.Context(), "UPDATE cola_etiqueta SET estado = 'DESCARTADA'"); err != nil {
		t.Fatal(err)
	}
	g := a.pedir("POST", "/api/grupos-precio/juntar", map[string]any{"nombre": "Yogur", "producto_ids": []int64{p1, p2},
		"precio_centavos": 125_000, "mandar_etiquetas": false}).quiere(t, http.StatusCreated).objeto(t)
	a.pedir("PUT", fmt.Sprintf("/api/grupos-precio/%d", id(t, g)), map[string]any{"nombre": "Yogur", "precio_venta_centavos": 130_000,
		"costo_centavos": nil, "confirmar_grupo": true, "mandar_etiquetas": false}).quiere(t, http.StatusOK)
	if n := pendientes(); n != 0 {
		t.Errorf("etiquetas = %d; quiero 0", n)
	}
	a.pedir("PUT", fmt.Sprintf("/api/grupos-precio/%d", id(t, g)), map[string]any{"nombre": "Yogur", "precio_venta_centavos": 135_000,
		"costo_centavos": nil, "confirmar_grupo": true}).quiere(t, http.StatusOK)
	if n := pendientes(); n != 2 {
		t.Errorf("etiquetas = %d; quiero 2", n)
	}
}
