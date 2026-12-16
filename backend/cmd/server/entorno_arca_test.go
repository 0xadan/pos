// RF-09 RF-10 RF-11 (T-PC6-16, tanda 2): run() compara POS_ARCA con el entorno guardado en la base.
// Los casos que no arrancan cortan antes de la red; nunca se arranca con produccion/homologacion un caso que arrancaría.
package main

import (
	"context"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
	"pos/backend/migrations"
)

var fechaEntorno = db.Fecha(time.Date(2026, 12, 15, 12, 0, 0, 0, time.UTC))

// baseSembrada crea la base con un arranque en falso, guarda el entorno y siembra con sembrar(ejecutar).
func baseSembrada(t *testing.T, guardado string, sembrar func(ejecutar func(q string, args ...any))) (map[string]string, string) {
	t.Helper()
	env, dir := envBase(t)
	env["POS_ARCA"] = "falso"
	apagar(t, arrancar(t, env))
	b, err := db.Abrir(t.Context(), filepath.Join(dir, "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := b.Cerrar(); err != nil {
			t.Fatal(err)
		}
	}()
	conn, err := b.Escritor().Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ej := func(q string, args ...any) {
		t.Helper()
		if _, err := conn.ExecContext(t.Context(), q, args...); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	ej(`PRAGMA foreign_keys = OFF`)
	ej(`INSERT OR REPLACE INTO entorno_arca (id, entorno, actualizado_en) VALUES (1, ?, ?)`, guardado, fechaEntorno)
	sembrar(ej)
	return env, dir
}

func eventoPendiente(nombre, payload string) func(func(string, ...any)) {
	return func(ej func(string, ...any)) {
		ej(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at) VALUES (?, ?, 'PENDIENTE', 0, ?, ?)`,
			nombre, payload, fechaEntorno, fechaEntorno)
	}
}

func comprobanteSembrado(ej func(string, ...any)) {
	ej(`INSERT INTO comprobante_fiscal (venta_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) VALUES (999, '20123456786', 2, 11, 99, '0', 5, 100000, 'PendienteCAE', 0, ?, ?)`,
		fechaEntorno, fechaEntorno)
}

// noArranca corre run con el entorno dado y verifica el mensaje y que el evento siga intacto.
func noArranca(t *testing.T, env map[string]string, dir, evento string) string {
	t.Helper()
	salida := esperarError(t, env)
	if !strings.Contains(salida, "no arranca") {
		t.Errorf("stderr sin \"no arranca\":\n%s", salida)
	}
	if evento != "" {
		b, err := db.Abrir(context.Background(), filepath.Join(dir, "pos.db"), migrations.Archivos)
		if err != nil {
			t.Fatal(err)
		}
		defer b.Cerrar()
		var n int
		if err := b.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM outbox WHERE evento = ? AND estado = 'PENDIENTE' AND intentos = 0`, evento).Scan(&n); err != nil || n != 1 {
			t.Errorf("evento %s PENDIENTE con intentos=0: n=%d err=%v", evento, n, err)
		}
	}
	return salida
}

func TestEntornoARCA_A1_ComprobanteHomologacionConProduccion(t *testing.T) {
	env, dir := baseSembrada(t, "homologacion", comprobanteSembrado)
	env["POS_ARCA"] = "produccion"
	salida := noArranca(t, env, dir, "")
	if !strings.Contains(salida, "produccion-arca.md") {
		t.Errorf("stderr sin la referencia al runbook:\n%s", salida)
	}
}

func TestEntornoARCA_A3_VentaFacturacionPedidaPendiente(t *testing.T) {
	env, dir := baseSembrada(t, "homologacion", eventoPendiente("VentaFacturacionPedida", `{"venta_id":999}`))
	env["POS_ARCA"] = "produccion"
	salida := noArranca(t, env, dir, "VentaFacturacionPedida")
	if !strings.Contains(salida, "produccion-arca.md") {
		t.Errorf("stderr sin la referencia al runbook:\n%s", salida)
	}
}

func TestEntornoARCA_A3b_VentaConfirmadaConPolitica(t *testing.T) {
	env, dir := baseSembrada(t, "homologacion", eventoPendiente("VentaConfirmada", `{"venta_id":999,"politica":"AUTOMATICA"}`))
	env["POS_ARCA"] = "produccion"
	salida := noArranca(t, env, dir, "VentaConfirmada")
	if !strings.Contains(salida, "produccion-arca.md") {
		t.Errorf("stderr sin la referencia al runbook:\n%s", salida)
	}
}

func TestEntornoARCA_A4_ProduccionGuardadoConOtroModo(t *testing.T) {
	for _, modo := range []string{"homologacion", "falso"} {
		t.Run(modo, func(t *testing.T) {
			env, dir := baseSembrada(t, "produccion", eventoPendiente("VentaFacturacionPedida", `{"venta_id":999}`))
			env["POS_ARCA"] = modo
			noArranca(t, env, dir, "VentaFacturacionPedida")
		})
	}
}

func TestEntornoARCA_A2_BaseNuevaConFalsoQuedaFalso(t *testing.T) {
	env, dir := envBase(t)
	env["POS_ARCA"] = "falso"
	apagar(t, arrancar(t, env))
	b, err := db.Abrir(t.Context(), filepath.Join(dir, "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Cerrar()
	var modo string
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT entorno FROM entorno_arca WHERE id = 1`).Scan(&modo); err != nil || modo != "falso" {
		t.Errorf("entorno_arca = %q (err %v); quiero falso", modo, err)
	}
}
