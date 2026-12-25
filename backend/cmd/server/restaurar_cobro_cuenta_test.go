// RF-25 RN-03 (T-NUE-124, propuesta 0131): con un cobro de cuenta esperando el pago no se reemplaza la base.
package main

import (
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

func TestImpedimentoRestaurar_CobroDeCuentaAbierto(t *testing.T) {
	ruta := filepath.Join(t.TempDir(), "pos.db")
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	const f = "2026-12-22T15:00:00.000Z"
	for _, q := range []string{
		`INSERT INTO usuario (id, nombre, rol, created_at, updated_at) VALUES (1, 'Dueño', 'DUENO', '` + f + `', '` + f + `')`,
		`INSERT INTO cliente (id, nombre, created_at, updated_at) VALUES (1, 'Marta', '` + f + `', '` + f + `')`,
		`INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at) VALUES ('20123456786', 'A', '` + f + `', '` + f + `')`,
		`INSERT INTO cuenta_cobro (id, cuit, tipo, nombre, admite_qr, created_at, updated_at) VALUES (1, '20123456786', 'MANUAL', 'A', 1, '` + f + `', '` + f + `')`,
		`INSERT INTO intento_cobro_cc (id, cliente_id, cuenta_cobro_id, medio, monto_centavos, clave_solicitud, idempotency_key, external_reference,
			estado, vence_en, tope_centavos, a_favor, imprimir, usuario_id, dispositivo_id, created_at)
			VALUES (1, 1, 1, 'QR', 1000, 'k', 'u', 'cuenta-1', 'Timeout', '` + f + `', 0, 0, 0, 1, 1, '` + f + `')`,
	} {
		if _, err := b.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	m, err := impedimentoRestaurar(t.Context(), b.Lector())
	if err != nil || !strings.Contains(m, "cobro sin terminar") {
		t.Fatalf("impedimento = %q, %v", m, err)
	}
	// Al restaurar una copia así, avisa que hay un cobro sin terminar.
	if f, err := frenarFacturacion(t.Context(), ruta); err != nil || f.Cobros != 1 {
		t.Fatalf("cobros sin terminar = %d, %v; quiero 1", f.Cobros, err)
	}
	if _, err := b.Escritor().ExecContext(t.Context(), `UPDATE intento_cobro_cc SET estado = 'Cancelado'`); err != nil {
		t.Fatal(err)
	}
	if m, err = impedimentoRestaurar(t.Context(), b.Lector()); err != nil || m != "" {
		t.Fatalf("resuelto = %q, %v", m, err)
	}
}
