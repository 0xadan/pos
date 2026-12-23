// ADR 0035 (deuda de índices), RF-80, RN-12 @PC-2 (T-PC2-08): medición de las tres consultas que
// recorren intento_cobro por json_extract(respuesta_json, '$.id_externo'). NO es una prueba de make
// test: solo corre con POS_MEDIR=1 y no asserta tiempos (la decisión la toma quien lee el informe;
// los 50 ms se miden en la PC de desarrollo, no en el HDD del local).
//
//	POS_MEDIR=1 go test -run TestMedicionIndices -v ./backend/internal/pagos/adaptadores/sqlite
package sqlite

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

const corridasMedicion = 20

func sembrarMedicion(t *testing.T, n int) (*db.Base, *Repositorio, int64) {
	t.Helper()
	ctx := t.Context()
	b, err := db.Abrir(ctx, filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	repo := NuevoRepositorio(b)
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	repo.ConCifrador(cif)
	ahora := time.Date(2026, 12, 11, 12, 0, 0, 0, time.UTC)
	var cuenta int64
	if err := b.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := repo.InsertarCuit(ctx, tx, dominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Almacén"}, ahora); err != nil {
			return err
		}
		c, err := repo.InsertarCuenta(ctx, tx, dominio.DatosCuentaCobro{CUIT: "20123456786", Tipo: dominio.TipoCuentaManual,
			Nombre: "MP", AdmiteTransferencia: true, AdmiteQR: true}, ahora)
		if err != nil {
			return err
		}
		u := "100001"
		d := c.DatosCuentaCobro
		d.Tipo, d.MPUserID = dominio.TipoCuentaMP, &u
		if _, err := repo.ConectarMP(ctx, tx, c.ID, d, "TEST-tok", ahora); err != nil {
			return err
		}
		cuenta = c.ID
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	const f = "2026-12-11T12:00:00.000Z"
	sql := []string{
		`WITH RECURSIVE s(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM s WHERE i < ?1)
			INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
			SELECT i, i, 1, 1, 1, '` + f + `', 'Confirmada', '` + f + `' FROM s`,
		// un intento Aprobado por venta, con el ID externo en el JSON (así lo mira la consulta)
		`WITH RECURSIVE s(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM s WHERE i < ?1)
			INSERT INTO intento_cobro (id, venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key, external_reference,
				mp_order_id, estado, respuesta_json, vence_en, imprimir, created_at)
			SELECT i, i, 1, 'QR', ?2, 495000, 'k' || i, 'venta-' || i || '-1', 'ORD' || i, 'Aprobado',
				'{"id_externo":"mp:' || i || '"}', '` + f + `', 1, '` + f + `' FROM s`,
		// un pago QR por venta con su ID externo
		`WITH RECURSIVE s(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM s WHERE i < ?1)
			INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, id_externo, created_at)
			SELECT i, i, 1, ?2, 'QR', 495000, 'APROBADO', 'mp:' || i, '` + f + `' FROM s`,
		// y una transferencia pasada a mano sin ID externo (pendiente de vínculo) por venta
		`WITH RECURSIVE s(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM s WHERE i < ?1)
			INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
			SELECT ?1 + i, i, 1, ?2, 'TRANSFERENCIA', 30000, 'APROBADO', 1, '` + f + `' FROM s`,
		// cobros recibidos: la mitad ya es de un intento (mp:i) y la mitad no
		`WITH RECURSIVE s(i) AS (SELECT 1 UNION ALL SELECT i + 1 FROM s WHERE i < ?1)
			INSERT INTO cobro_recibido (id, cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			SELECT i, ?2, CASE WHEN i % 2 = 0 THEN 'mp:' || i ELSE 'mp:x' || i END, 30000, '` + f + `', 'TRANSFERENCIA_CVU', 'Recibido', '` + f + `' FROM s`,
	}
	for _, q := range sql {
		if _, err := b.Escritor().ExecContext(ctx, q, n, cuenta); err != nil {
			t.Fatalf("sembrar: %v", err)
		}
	}
	return b, repo, cuenta
}

func mediana(ds []time.Duration) time.Duration {
	slices.Sort(ds)
	return ds[len(ds)/2]
}

func plan(t *testing.T, b *db.Base, q string, args ...any) {
	t.Helper()
	filas, err := b.Lector().QueryContext(t.Context(), "EXPLAIN QUERY PLAN "+q, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	for filas.Next() {
		var id, padre, x int
		var detalle string
		if err := filas.Scan(&id, &padre, &x, &detalle); err != nil {
			t.Fatal(err)
		}
		t.Logf("    EXPLAIN %d<-%d  %s", id, padre, detalle)
	}
}

// siempre son pagos cuya ventana y montos abarcan todos los cobros sembrados.
var siempre = []dominio.PagoTransferenciaManual{
	{Monto: 30000, InicioCobro: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), CreadoEn: time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)},
	{Monto: 1000, InicioCobro: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC), CreadoEn: time.Date(2100, 1, 1, 0, 0, 0, 0, time.UTC)},
}

func medir(t *testing.T, nombre string, f func(ctx context.Context) error) time.Duration {
	t.Helper()
	ds := make([]time.Duration, 0, corridasMedicion)
	corridas := corridasMedicion
	for i := 0; i < corridas; i++ {
		ini := time.Now()
		if err := f(t.Context()); err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		ds = append(ds, time.Since(ini))
		if i == 0 && ds[0] > time.Second {
			corridas = 1 // consulta cuadrática: una corrida basta para ver que no entra en 50 ms
		}
	}
	m := mediana(ds)
	t.Logf("%-18s mediana de %d corridas = %v", nombre, len(ds), m)
	return m
}

func TestMedicionIndices_ADR0035(t *testing.T) {
	if os.Getenv("POS_MEDIR") != "1" {
		t.Skip("medición manual: POS_MEDIR=1")
	}
	const (
		qSinVinculo = `SELECT cr.id FROM cobro_recibido cr JOIN cuenta_cobro cc ON cc.id = cr.cuenta_cobro_id
		WHERE cr.cuenta_cobro_id = ? AND cr.pago_id IS NULL AND cr.estado IN ('Recibido', 'ARevisar')
		AND NOT EXISTS (SELECT 1 FROM intento_cobro i WHERE i.estado = 'Aprobado'
			AND CAST(json_extract(i.respuesta_json, '$.id_externo') AS TEXT) = cr.id_externo)
		AND NOT EXISTS (SELECT 1 FROM pago p WHERE p.id_externo = cr.id_externo)
		ORDER BY cr.id`
		qPendientes = `SELECT p.id, COALESCE((SELECT MIN(i.created_at) FROM intento_cobro i WHERE i.venta_id = p.venta_id), p.created_at)
		FROM pago p WHERE p.venta_id IS NOT NULL AND p.medio = 'TRANSFERENCIA' AND p.aprobado_manual = 1
		AND p.estado = 'APROBADO' AND p.id_externo IS NULL AND p.cuenta_cobro_id IS NOT NULL AND p.cuenta_cobro_id = ? ORDER BY p.id`
		qUsado = `SELECT EXISTS (SELECT 1 FROM pago WHERE id_externo = ?)
		OR EXISTS (SELECT 1 FROM intento_cobro WHERE estado = 'Aprobado' AND CAST(json_extract(respuesta_json, '$.id_externo') AS TEXT) = ?)`
	)
	for _, n := range []int{50, 10_000} {
		t.Run(map[int]string{50: "50_filas", 10_000: "10000_filas"}[n], func(t *testing.T) {
			b, repo, cuenta := sembrarMedicion(t, n)
			q := b.Lector()
			t.Logf("filas: intento_cobro=%d pago=%d cobro_recibido=%d", n, 2*n, n)
			plan(t, b, qSinVinculo, cuenta)
			plan(t, b, qPendientes, cuenta)
			plan(t, b, qUsado, "mp:no-existe", "mp:no-existe")
			a := medir(t, "cobrosSinVinculo", func(ctx context.Context) error {
				_, err := repo.cobrosSinVinculo(ctx, q, cuenta, siempre, dominio.VentanaVinculo{})
				return err
			})
			p := medir(t, "pagosPendientes", func(ctx context.Context) error {
				_, err := pagosPendientes(ctx, q, "p.cuenta_cobro_id = ?", cuenta)
				return err
			})
			u := medir(t, "PagoExternoUsado(no)", func(ctx context.Context) error { _, err := repo.PagoExternoUsado(ctx, q, "mp:no-existe"); return err })
			medir(t, "PagoExternoUsado(si)", func(ctx context.Context) error { _, err := repo.PagoExternoUsado(ctx, q, "mp:77"); return err })
			veredicto := "TODAS < 50 ms con el índice de la migración 0017"
			if a >= 50*time.Millisecond || p >= 50*time.Millisecond || u >= 50*time.Millisecond {
				veredicto = "ALGUNA >= 50 ms con 0017: ver ADR 0036 (la lista devuelve miles de filas sintéticas)"
			}
			t.Logf("veredicto con %d filas: %s", n, veredicto)
		})
	}
}
