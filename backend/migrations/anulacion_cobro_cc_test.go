package migrations_test

import (
	"io/fs"
	"path/filepath"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

const altaAnulacion = `INSERT INTO anulacion_cobro_cc (pago_id, movimiento_cc_id, turno_id, monto_centavos, motivo, usuario_id, autorizado_por, clave_solicitud, created_at)
	VALUES (?, ?, ?, ?, 'x', ?, ?, ?, ?)`

func (f *fixtureImp) anular(pago, ajuste, monto int64, clave string) error {
	f.t.Helper()
	return exec(f.t, f.b, altaAnulacion, pago, ajuste, f.turno, monto, f.usuario, f.usuario, clave, ahora)
}

func (f *fixtureImp) cobro(monto int64) (mov, pago int64) {
	f.t.Helper()
	mov = f.mov("PAGO", -monto)
	if err := exec(f.t, f.b, `INSERT INTO pago (movimiento_cc_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at)
		VALUES (?, ?, 'EFECTIVO', ?, 0, 'APROBADO', ?)`, mov, f.turno, monto, ahora); err != nil {
		f.t.Fatal(err)
	}
	return mov, int64(contar(f.t, f.b, `SELECT max(id) FROM pago`))
}

// RF-21 RN-01 (0116, ADR 0126): las imputaciones que ya había quedan iguales, y un cobro anulado deja de contar sin borrar nada.
func TestMigracion0116_AnulacionCobroCC(t *testing.T) {
	previas := fstest.MapFS{}
	nombres, err := fs.Glob(migrations.Archivos, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range nombres {
		if nombre[5:] == "anulacion_cobro_cc.sql" {
			break
		}
		raw, err := fs.ReadFile(migrations.Archivos, nombre)
		if err != nil {
			t.Fatal(err)
		}
		previas[nombre] = &fstest.MapFile{Data: raw}
	}
	ruta := filepath.Join(t.TempDir(), "pos.db")
	vieja, err := db.Abrir(t.Context(), ruta, previas)
	if err != nil {
		t.Fatal(err)
	}
	usuario := nuevoUsuario(t, vieja)
	f := &fixtureImp{t: t, b: vieja, usuario: usuario, turno: nuevoTurno(t, vieja, usuario, cajaPC(t, vieja), 0, ahora),
		cliente: nuevoClienteSQL(t, vieja, "Juan Pérez", nil, nil, 0)}
	cargo := f.mov("CARGO", 800_000)
	mov, pago := f.cobro(500_000)
	otroMov, otroPago := f.cobro(300_000)
	f.debeImputar(mov, cargo, 500_000, 1)
	f.debeImputar(otroMov, cargo, 200_000, 0)
	if err := exec(t, vieja, `INSERT INTO imputacion_cc_refacturada (imputacion_id, monto_centavos, created_at) VALUES (2, 150000, ?)`, ahora); err != nil {
		t.Fatal(err)
	}
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}

	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	f.b = b
	if n := contar(t, b, `SELECT count(*) FROM imputacion_cc_vigente i LEFT JOIN imputacion_cc_refacturada r ON r.imputacion_id = i.id
		WHERE (i.id = 1 AND i.abono_movimiento_id = ? AND i.monto_centavos = 500000 AND i.facturable = 1 AND r.imputacion_id IS NULL)
		OR (i.id = 2 AND i.abono_movimiento_id = ? AND i.monto_centavos = 200000 AND i.facturable = 0 AND r.monto_centavos = 150000)`, mov, otroMov); n != 2 {
		t.Fatalf("imputaciones viejas iguales = %d; quiero 2", n)
	}
	if n := contar(t, b, `SELECT count(*) FROM pragma_foreign_key_check`); n != 0 {
		t.Fatalf("claves foráneas rotas: %d", n)
	}
	f.debeFallar(f.imputar(otroMov, cargo, 1, 0), "el mismo abono y la misma deuda, sin ninguna anulación")

	ajuste := f.mov("AJUSTE", 500_000)
	f.debeFallar(f.anular(pago, ajuste, 400_000, "a"), "otro monto")
	f.debeFallar(f.anular(pago, cargo, 500_000, "a"), "un CARGO no es el ajuste")
	f.debeFallar(f.anular(otroPago, ajuste, 500_000, "a"), "otro cobro")
	if err := f.anular(pago, ajuste, 500_000, "a"); err != nil {
		t.Fatal(err)
	}
	f.debeFallar(f.anular(pago, f.mov("AJUSTE", 500_000), 500_000, "b"), "dos veces el mismo cobro")
	f.debeFallar(exec(t, b, `INSERT INTO imputacion_cc_anulada VALUES (2, 1, ?)`, ahora), "una imputación de otro cobro")
	if err := exec(t, b, `INSERT INTO imputacion_cc_anulada VALUES (1, 1, ?)`, ahora); err != nil {
		t.Fatal(err)
	}
	f.debeFallar(f.imputar(mov, cargo, 1, 1), "imputar desde un cobro anulado")
	f.debeFallar(f.imputar(otroMov, ajuste, 1, 0), "imputar al ajuste de una anulación")
	f.debeFallar(f.imputar(otroMov, cargo, 100_001, 0), "por encima de lo que le queda al abono")
	f.debeImputar(otroMov, cargo, 100_000, 0)
	if n := contar(t, b, `SELECT SUM(monto_centavos) FROM imputacion_cc_vigente WHERE cargo_movimiento_id = ?`, cargo); n != 300_000 {
		t.Errorf("lo que cuenta = %d; quiero 300000", n)
	}
	if n := contar(t, b, `SELECT count(*) FROM imputacion_cc`); n != 3 {
		t.Errorf("filas = %d; quiero 3 (nada se borra)", n)
	}
	for _, q := range []string{
		`UPDATE anulacion_cobro_cc SET motivo = 'y'`, `DELETE FROM anulacion_cobro_cc`,
		`UPDATE imputacion_cc_anulada SET created_at = created_at`, `DELETE FROM imputacion_cc_anulada`,
		`INSERT OR REPLACE INTO imputacion_cc_anulada SELECT * FROM imputacion_cc_anulada`,
		`INSERT OR REPLACE INTO anulacion_cobro_cc SELECT * FROM anulacion_cobro_cc`,
		`UPDATE imputacion_cc SET monto_centavos = 1`, `DELETE FROM imputacion_cc`,
	} {
		f.debeFallar(exec(t, b, q), q)
	}
}

// RN-22: se anula en un turno abierto.
func TestMigracion0116_TurnoAbierto(t *testing.T) {
	f := nuevoFixtureImp(t)
	_, pago := f.cobro(500_000)
	ajuste := f.mov("AJUSTE", 500_000)
	if err := exec(t, f.b, `UPDATE caja_turno SET estado = 'CERRADO', cierre = ?, esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0`, ahora); err != nil {
		t.Fatal(err)
	}
	f.debeFallar(f.anular(pago, ajuste, 500_000, "a"), "turno cerrado")
}
