// T-AND2-04 (RF-95, RN-28), migración 0138: la clave de una venta sin sistema es única y no cambia; quién la pasó, de solo agregado.
package migrations_test

import (
	"strings"
	"testing"
)

func TestMigracionVentasSinSistema(t *testing.T) {
	f := nuevoFixtureCF(t)
	alta := func(verbo, origen string, clave any) error {
		return exec(t, f.b, verbo+` INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, total_bruto_centavos,
				ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at, origen, clave_contingencia)
			SELECT max(numero_ticket) + 1, turno_id, usuario_id, dispositivo_id, fecha_hora, 100, 0, 100, 'Confirmada', 0, created_at, ?, ? FROM venta`, origen, clave)
	}
	if n := contar(t, f.b, "SELECT count(*) FROM venta WHERE origen <> 'CAJA' OR clave_contingencia IS NOT NULL"); n != 0 {
		t.Errorf("las ventas que ya estaban = %d sin origen CAJA", n)
	}
	if err := alta("INSERT", "CONTINGENCIA", "k-1"); err != nil {
		t.Fatalf("una venta sin sistema válida: %v", err)
	}
	for nombre, c := range map[string]struct {
		verbo, origen string
		clave         any
	}{
		"clave repetida":        {"INSERT", "CONTINGENCIA", "k-1"},
		"reemplazar la clave":   {"INSERT OR REPLACE", "CONTINGENCIA", "k-1"},
		"sin clave":             {"INSERT", "CONTINGENCIA", nil},
		"clave en una de caja":  {"INSERT", "CAJA", "k-2"},
		"clave de 101":          {"INSERT", "CONTINGENCIA", strings.Repeat("x", 101)},
		"origen que no existe":  {"INSERT", "CELULAR", "k-3"},
		"clave vacía, sin nada": {"INSERT", "CONTINGENCIA", ""},
	} {
		if alta(c.verbo, c.origen, c.clave) == nil {
			t.Errorf("%s: se aceptó", nombre)
		}
	}
	const pase = ` INTO venta_contingencia (venta_id, huella, sin_comprobar, pasada_por, pasada_en)
		SELECT id, ?, 1, usuario_id, created_at FROM venta WHERE origen = ?`
	huella := strings.Repeat("a", 64)
	if err := exec(t, f.b, "INSERT"+pase, huella, "CONTINGENCIA"); err != nil {
		t.Fatalf("anotar el pase: %v", err)
	}
	if exec(t, f.b, "INSERT"+pase, huella, "CAJA") == nil {
		t.Error("se anotó el pase de una venta de la caja")
	}
	if exec(t, f.b, "INSERT OR REPLACE"+pase, strings.Repeat("b", 64), "CONTINGENCIA") == nil {
		t.Error("se reemplazó el pase")
	}
	for nombre, q := range map[string]string{
		"cambiar el origen": "UPDATE venta SET origen = 'CAJA', clave_contingencia = NULL WHERE clave_contingencia = 'k-1'",
		"cambiar la clave":  "UPDATE venta SET clave_contingencia = 'k-9' WHERE clave_contingencia = 'k-1'",
		"cambiar el pase":   "UPDATE venta_contingencia SET sin_comprobar = 0",
		"borrar el pase":    "DELETE FROM venta_contingencia",
	} {
		if exec(t, f.b, q) == nil {
			t.Errorf("%s: se aceptó", nombre)
		}
	}
	if n := contar(t, f.b, "SELECT count(*) FROM venta_contingencia WHERE huella = ? AND sin_comprobar = 1", huella); n != 1 {
		t.Errorf("pases intactos = %d; quiero 1", n)
	}
}
