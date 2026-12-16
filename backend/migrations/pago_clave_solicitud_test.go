// RF-21 RNF-13 (T-PC6-15, ADR 0062): pago.clave_solicitud es la clave por envío del cobro de cuenta corriente.
// Única, opcional, solo en cobros de cuenta y de solo agregado.
package migrations_test

import (
	"strings"
	"testing"
)

func TestMigracionPagoClaveSolicitud(t *testing.T) {
	f := nuevoFixtureReceptorCC(t)
	abono := func() int64 {
		t.Helper()
		id, err := f.mov(t, "PAGO", -1000, nil, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	insertar := func(verbo string, mov any, clave any) error {
		_, err := f.b.Escritor().ExecContext(t.Context(), verbo+` INTO pago (movimiento_cc_id, turno_id, medio, monto_centavos, vuelto_centavos,
			estado, aprobado_manual, clave_solicitud, created_at) VALUES (?, ?, 'EFECTIVO', 1000, 0, 'APROBADO', 0, ?, ?)`, mov, f.turno, clave, ahora)
		return err
	}
	for i, clave := range []any{nil, nil, "clave-1", "clave-2", strings.Repeat("x", 100)} {
		if err := insertar("INSERT", abono(), clave); err != nil {
			t.Fatalf("alta %d: %v", i, err)
		}
	}
	for nombre, clave := range map[string]any{"vacía": "", "larga": strings.Repeat("x", 101)} {
		if err := insertar("INSERT", abono(), clave); err == nil {
			t.Errorf("se aceptó la clave %s", nombre)
		}
	}
	// El mensaje es propio: no se confunde con el del cupón repetido.
	for _, verbo := range []string{"INSERT", "INSERT OR REPLACE"} {
		err := insertar(verbo, abono(), "clave-1")
		if err == nil || !strings.Contains(err.Error(), "clave de solicitud") {
			t.Errorf("%s con la clave usada = %v; quiero el rechazo del trigger", verbo, err)
		}
	}
	if n := contar(t, f.b, "SELECT count(*) FROM pago"); n != 5 {
		t.Errorf("pagos = %d; quiero 5", n)
	}
	for _, q := range []string{
		"UPDATE pago SET clave_solicitud = 'otra' WHERE clave_solicitud = 'clave-1'",
		"UPDATE pago SET clave_solicitud = NULL WHERE clave_solicitud = 'clave-1'",
		"UPDATE pago SET clave_solicitud = 'otra' WHERE id = 1",
		"UPDATE pago SET comision_real_centavos = 1 WHERE id = 1", // 0041 sigue valiendo
		"UPDATE pago SET monto_centavos = 1 WHERE id = 1",
	} {
		if _, err := f.b.Escritor().ExecContext(t.Context(), q); err == nil {
			t.Errorf("se aceptó: %s", q)
		}
	}
	// Con los triggers afuera, el índice único sigue frenando.
	if _, err := f.b.Escritor().ExecContext(t.Context(), "DROP TRIGGER pago_clave_solicitud_alta"); err != nil {
		t.Fatal(err)
	}
	if err := insertar("INSERT", abono(), "clave-1"); err == nil || !strings.Contains(err.Error(), "UNIQUE") {
		t.Errorf("sin trigger = %v; quiero UNIQUE", err)
	}
}

// Un pago de venta no lleva clave: es solo del cobro de cuenta.
func TestMigracionPagoClaveSolicitud_SoloCuentaCorriente(t *testing.T) {
	f := nuevoFixtureReceptorCC(t)
	venta := nuevaVenta(t, f.b, 1, f.turno, f.usuario, cajaPC(t, f.b), "EnCurso")
	for clave, quiero := range map[any]bool{nil: true, "clave-1": false} {
		_, err := f.b.Escritor().ExecContext(t.Context(), `INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos,
			estado, aprobado_manual, clave_solicitud, created_at) VALUES (?, ?, 'EFECTIVO', 1000, 0, 'APROBADO', 0, ?, ?)`, venta, f.turno, clave, ahora)
		if (err == nil) != quiero {
			t.Errorf("pago de venta con clave %v: error = %v", clave, err)
		}
	}
}
