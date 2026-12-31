// RF-97 (T-AND3-05): un solo conteo abierto, que se cierra una vez; sus renglones son de solo agregado.
package migrations_test

import "testing"

const insRenglonConteo = `INTO conteo_stock_renglon (id, conteo_id, producto_id, clave_solicitud, modo, cantidad_milesimas,
	contado_milesimas, sistema_milesimas, tras_movimiento_id, usuario_id, dispositivo_id, created_at)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?)`

func TestConteoStock_Reglas(t *testing.T) {
	b := abrir(t)
	u := debeAndar(t, b, "INSERT INTO usuario (nombre, rol, activo, created_at, updated_at) VALUES ('Ana', 'CAJERO', 1, ?, ?)", ahora, ahora)
	p, _ := productoNormalDePrueba(t, b)
	debeAndar(t, b, "INSERT INTO conteo_stock (id, usuario_id, created_at) VALUES (1, ?, ?)", u, ahora)
	debeAndar(t, b, "INSERT "+insRenglonConteo, 1, 1, p, "k-1", "CONTAR", 4000, 4000, 6000, 0, u, ahora)
	debeAndar(t, b, "INSERT "+insRenglonConteo, 2, 1, p, "k-2", "SACAR", 0, nil, 6000, 0, u, ahora)
	for nombre, args := range map[string][]any{
		"fila pisada":           {1, 1, p, "k-9", "CONTAR", 1000, 1000, 0, 0, u, ahora},
		"clave repetida":        {9, 1, p, "k-1", "CONTAR", 1000, 1000, 0, 0, u, ahora},
		"modo raro":             {9, 1, p, "k-9", "PISAR", 1000, 1000, 0, 0, u, ahora},
		"contar sin total":      {9, 1, p, "k-9", "CONTAR", 1000, nil, 0, 0, u, ahora},
		"sacar con total":       {9, 1, p, "k-9", "SACAR", 0, 1000, 0, 0, u, ahora},
		"total negativo":        {9, 1, p, "k-9", "SUMAR", -1000, -1000, 0, 0, u, ahora},
		"conteo que no existe":  {9, 7, p, "k-9", "CONTAR", 1000, 1000, 0, 0, u, ahora},
		"producto que no está":  {9, 1, 999, "k-9", "CONTAR", 1000, 1000, 0, 0, u, ahora},
		"fecha que no es fecha": {9, 1, p, "k-9", "CONTAR", 1000, 1000, 0, 0, u, "hoy"},
	} {
		for _, como := range []string{"INSERT ", "INSERT OR REPLACE "} {
			if err := exec(t, b, como+insRenglonConteo, args...); err == nil {
				t.Errorf("%s con %s: se aceptó", nombre, como)
			}
		}
	}
	noAnda := func(q string, args ...any) {
		t.Helper()
		if err := exec(t, b, q, args...); err == nil {
			t.Errorf("se aceptó %s", q)
		}
	}
	noAnda("UPDATE conteo_stock_renglon SET contado_milesimas = 1")
	noAnda("DELETE FROM conteo_stock_renglon")
	noAnda("DELETE FROM conteo_stock")
	noAnda("INSERT INTO conteo_stock (usuario_id, created_at) VALUES (?, ?)", u, ahora)
	noAnda("INSERT OR REPLACE INTO conteo_stock (id, usuario_id, created_at) VALUES (1, ?, ?)", u, ahora)
	noAnda("UPDATE conteo_stock SET usuario_id = usuario_id")
	const cerrar = "UPDATE conteo_stock SET cierre = ?, cerrado_por = ?, autorizado_por = ?, cerrado_en = ? WHERE id = 1"
	noAnda(cerrar, "APLICADO", u, nil, ahora) // sin quién puso el PIN
	noAnda(cerrar, "DESCARTADO", u, u, ahora)
	noAnda(cerrar, "APLICADO", nil, u, ahora)
	noAnda(cerrar, "APLICADO", u, u, nil)
	noAnda(cerrar, "PERDIDO", u, nil, ahora)
	debeAndar(t, b, cerrar, "APLICADO", u, u, ahora)
	noAnda(cerrar, "DESCARTADO", u, nil, ahora)
	noAnda("INSERT "+insRenglonConteo, 9, 1, p, "k-9", "CONTAR", 1000, 1000, 0, 0, u, ahora)
	debeAndar(t, b, "INSERT INTO conteo_stock (usuario_id, created_at) VALUES (?, ?)", u, ahora)
	if n := contar(t, b, "SELECT count(*) FROM conteo_stock_renglon WHERE id = 1 AND contado_milesimas = 4000"); n != 1 {
		t.Errorf("filas = %d", n)
	}
}
