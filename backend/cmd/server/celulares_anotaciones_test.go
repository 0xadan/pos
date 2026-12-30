package main

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

const rutaAnotaciones = "/api/celular/anotaciones"

// CP-114 y CP-115 con el servidor entero: la nota y la etiqueta entran una sola vez y la rechazada dice por qué.
func TestAnotaciones_LoteDesdeElCelular_CP114_CP115(t *testing.T) {
	p, marta, _ := conEncargado(t)
	id, baja := p.producto("Aceite Natura 900 ml", "NORMAL", 320_000, 241_000), p.producto("Galletitas Express 3 u", "NORMAL", 150_000, 90_000)
	ejecutar(t, p.dir, "UPDATE producto SET activo = 0, deleted_at = updated_at WHERE id = ?", baja)
	ejecutar(t, p.dir, "UPDATE cola_etiqueta SET estado = 'DESCARTADA' WHERE estado = 'PENDIENTE'")
	hora := time.Now().UTC().Add(-time.Hour).Truncate(time.Second).Format(time.RFC3339)
	una := func(clave, tipo string, mas map[string]any) map[string]any {
		m := map[string]any{"clave": clave, "tipo": tipo, "hora": hora}
		for k, v := range mas {
			m[k] = v
		}
		return m
	}
	lote := map[string]any{"anotaciones": []map[string]any{
		una("a-1", "NOTA", map[string]any{"texto": "Llamar al de los fiambres", "usuario_id": p.anaID}),
		una("a-2", "ETIQUETA", map[string]any{"producto_id": id}),
		una("a-3", "ETIQUETA", map[string]any{"producto_id": baja}),
		una("a-4", "NOTA", map[string]any{"texto": "  "}),
	}}
	for vuelta, bien := range []string{"APLICADA", "REPETIDA"} {
		r, _ := p.anaTel.pide("POST", rutaAnotaciones, lote, http.StatusOK)
		rs := lista(t, r, "resultados")
		if len(rs) != 4 {
			t.Fatalf("resultados = %v", rs)
		}
		campos(t, "nota", rs[0], map[string]any{"clave": "a-1", "estado": bien})
		campos(t, "etiqueta", rs[1], map[string]any{"clave": "a-2", "estado": bien})
		campos(t, "de baja", rs[2], map[string]any{"clave": "a-3", "estado": "RECHAZADA", "motivo": "El producto está dado de baja."})
		campos(t, "nota vacía", rs[3], map[string]any{"clave": "a-4", "estado": "RECHAZADA", "motivo": "Escribí la nota."})
		if n := consultar(t, p.dir, "SELECT count(*) FROM nota_turno WHERE creada_por = ?", p.anaID); n != 1 {
			t.Errorf("vuelta %d: notas = %d; quiero 1", vuelta, n)
		}
		if n := consultar(t, p.dir, "SELECT count(*) FROM cola_etiqueta WHERE estado = 'PENDIENTE'"); n != 1 {
			t.Errorf("vuelta %d: etiquetas = %d; quiero 1", vuelta, n)
		}
	}
	// La nota queda con la hora en que se escribió.
	if n := consultar(t, p.dir, "SELECT count(*) FROM nota_turno WHERE strftime('%Y-%m-%dT%H:%M:%SZ', creada_en) = ?", hora); n != 1 {
		t.Errorf("notas con la hora del celular = %d; quiero 1", n)
	}
	// Un envío lleno con textos largos entra en el tope del pedido.
	lleno := make([]map[string]any, 50)
	for i := range lleno {
		lleno[i] = una(fmt.Sprintf("larga-%d", i), "NOTA", map[string]any{"texto": strings.Repeat("ñ", 200)})
	}
	todo, _ := p.anaTel.pide("POST", rutaAnotaciones, map[string]any{"anotaciones": lleno}, http.StatusOK)
	for _, x := range lista(t, todo, "resultados") {
		campos(t, "larga", x, map[string]any{"estado": "APLICADA"})
	}
	// El Encargado sube faltantes y etiquetas.
	r, _ := marta.pide("POST", rutaAnotaciones, map[string]any{"anotaciones": []map[string]any{una("a-5", "FALTANTE", map[string]any{"producto_id": id})}}, http.StatusOK)
	campos(t, "Encargado", lista(t, r, "resultados")[0], map[string]any{"estado": "APLICADA"})
	p.anaTel.rechazo("POST", rutaAnotaciones, map[string]any{"anotaciones": []any{}}, http.StatusBadRequest, "datos_invalidos", "")
	if s, b := p.post(rutaAnotaciones, lote); s != http.StatusNotFound {
		t.Errorf("desde la PC = %d %s; quiero 404", s, b)
	}
}
