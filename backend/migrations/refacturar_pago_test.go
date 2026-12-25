package migrations_test

import (
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

// RF-38 RN-04 (ADR 0124): sobre una base con datos, la factura anulada entera de un pago deja lugar a otra sin cambiar
// ninguna fila; sigue habiendo una sola que no esté anulada ni descartada.
func TestMigracionRefacturarPago(t *testing.T) {
	previas := fstest.MapFS{}
	nombres, err := fs.Glob(migrations.Archivos, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, nombre := range nombres {
		if strings.HasSuffix(nombre, "_refacturar_pago.sql") {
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
	caja := cajaPC(t, vieja)
	f := &fixtureCF{t: t, b: vieja, turno: nuevoTurno(t, vieja, usuario, caja, 0, ahora)}
	f.ventas = []int64{nuevaVenta(t, vieja, 1, f.turno, usuario, caja, "Confirmada")}
	for _, c := range []string{cuitA, cuitB} {
		debeAndar(t, vieja, `INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at) VALUES (?, 'Almacén', ?, ?)`, c, ahora, ahora)
	}
	pagoDe := func(id int64) int64 {
		return int64(contar(t, f.b, "SELECT pago_id FROM comprobante_fiscal WHERE id = ?", id))
	}
	otra := func(pago int64) error {
		_, err := f.insertar(m{"pago_id": pago, "cuit": cuitB, "punto_venta": 9})
		return err
	}
	anulada, vigente, parcial := f.llegarA("AnuladaConNC", 1), f.llegarA("FacturadaCAE", 2), f.llegarA("ConNCParcial", 3)
	if err := otra(pagoDe(anulada)); err == nil {
		t.Fatal("antes de la migración una anulada no deja lugar a otra")
	}
	const foto = `SELECT group_concat(id || estado || pago_id || updated_at) FROM comprobante_fiscal WHERE tipo_cbte = 11`
	leer := func() (s string) {
		if err := f.b.Lector().QueryRowContext(t.Context(), foto).Scan(&s); err != nil {
			t.Fatal(err)
		}
		return s
	}
	antes := leer()
	if err := vieja.Cerrar(); err != nil {
		t.Fatal(err)
	}
	b, err := db.Abrir(t.Context(), ruta, migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	f.b = b
	if s := leer(); s != antes {
		t.Fatalf("la migración cambió las facturas:\n%s\n%s", antes, s)
	}
	for _, id := range []int64{vigente, parcial} {
		if err := otra(pagoDe(id)); err == nil {
			t.Fatalf("la factura %d no está anulada entera: no admite otra", id)
		}
	}
	if err := otra(pagoDe(anulada)); err != nil {
		t.Fatalf("anulada entera, el pago admite otra factura: %v", err)
	}
	if err := otra(pagoDe(anulada)); err == nil {
		t.Fatal("dos facturas sin anular del mismo pago")
	}
	// El índice es el candado aunque falte el trigger.
	debeAndar(t, b, `DROP TRIGGER comprobante_fiscal_alta`)
	if err := otra(pagoDe(anulada)); err == nil || !strings.Contains(err.Error(), "UNIQUE") {
		t.Fatalf("sin el trigger = %v; quiero el índice único", err)
	}
}
