package migrations_test

import (
	"strings"
	"testing"
)

// RF-21 RN-01 CP-81 (7.2): CORRECCION_DEUDA_INICIAL es de solo agregado y sus montos cierran con el AJUSTE y con la
// deuda inicial vigente del cliente.
func TestMigracionCorreccionDeudaInicial(t *testing.T) {
	f := nuevoFixtureImp(t)
	corregir := func(mov, cliente, anterior, nueva int64, motivo, clave string) error {
		return exec(t, f.b, `INSERT INTO correccion_deuda_inicial
			(movimiento_id, cliente_id, anterior_centavos, nueva_centavos, motivo, clave_solicitud, usuario_id, autorizado_por, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`, mov, cliente, anterior, nueva, motivo, clave, f.usuario, f.usuario, ahora)
	}
	f.mov("SALDO_INICIAL", 5_000_000)
	aj := f.mov("AJUSTE", -4_500_000)
	pago := f.mov("PAGO", -4_500_000)
	otro := nuevoClienteSQL(t, f.b, "Pepe", nil, nil, 0)
	for _, c := range []struct {
		que string
		err error
	}{
		{"monto que no cierra", corregir(aj, f.cliente, 5_000_000, 600_000, "x", "a")},
		{"anterior que no es la vigente", corregir(aj, f.cliente, 4_900_000, 400_000, "x", "a")},
		{"movimiento de otro cliente", corregir(aj, otro, 5_000_000, 500_000, "x", "a")},
		{"un PAGO", corregir(pago, f.cliente, 5_000_000, 500_000, "x", "a")},
		{"sin motivo", corregir(aj, f.cliente, 5_000_000, 500_000, "", "a")},
		{"motivo largo", corregir(aj, f.cliente, 5_000_000, 500_000, strings.Repeat("ñ", 121), "a")},
		{"sin clave", corregir(aj, f.cliente, 5_000_000, 500_000, "x", "")},
	} {
		f.debeFallar(c.err, c.que)
	}
	if err := corregir(aj, f.cliente, 5_000_000, 500_000, strings.Repeat("ñ", 120), "a"); err != nil {
		t.Fatalf("corrección válida: %v", err)
	}
	// La siguiente parte de la vigente ($5.000) y puede subir.
	sube := f.mov("AJUSTE", 300_000)
	f.debeFallar(corregir(sube, f.cliente, 500_000, 800_000, "x", "a"), "clave repetida")
	f.debeFallar(exec(t, f.b, `INSERT OR REPLACE INTO correccion_deuda_inicial
		SELECT ?, cliente_id, 500000, 800000, motivo, clave_solicitud, usuario_id, autorizado_por, created_at FROM correccion_deuda_inicial`, sube), "REPLACE por la clave")
	if err := corregir(sube, f.cliente, 500_000, 800_000, "x", "b"); err != nil {
		t.Fatalf("segunda corrección: %v", err)
	}
	f.debeFallar(exec(t, f.b, `UPDATE correccion_deuda_inicial SET motivo = 'otro'`), "UPDATE")
	f.debeFallar(exec(t, f.b, `DELETE FROM correccion_deuda_inicial`), "DELETE")
	if n := contar(t, f.b, `SELECT count(*) FROM correccion_deuda_inicial`); n != 2 {
		t.Errorf("correcciones = %d; quiero 2", n)
	}
}
