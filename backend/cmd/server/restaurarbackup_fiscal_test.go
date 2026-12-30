// RN-04, RN-19, RN-23, RF-74 (auditoría 2026-12-22, A1; ADR 0083): la base restaurada no conoce lo facturado después del backup.
// Restaurar deja en pausa la facturación automática y detenidas las facturas en trámite que no tenían número.
package main

import (
	"database/sql"
	"strings"
	"testing"

	fiscalservicio "pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

func TestRestaurarBackup_PausaLaFacturacion(t *testing.T) {
	env, dir := envMigrada(t)
	fijarPINPrevio(t, env)
	dirBackups := crearDirBackups(t, dir)
	ventaID := sembrarVentaEnN(t, env, dir)
	const f = "2026-12-22T15:00:00.000Z"
	b := abrirBase(t, dir)
	for _, q := range []string{
		`INSERT INTO cuit_monotributo (cuit, razon_social, activo, punto_venta, created_at, updated_at) VALUES ('20123456786', 'A', 1, 1, '` + f + `', '` + f + `')`,
		`INSERT INTO cuenta_cobro (id, cuit, tipo, nombre, admite_transferencia, facturar_automatico, facturar_desde, rubro_id, created_at, updated_at)
			VALUES (51, '20123456786', 'MANUAL', 'Automática', 1, 1, '` + f + `', 1, '` + f + `', '` + f + `'),
			       (52, '20123456786', 'MANUAL', 'Pausada', 1, 0, NULL, NULL, '` + f + `', '` + f + `')`,
		`INSERT INTO comprobante_fiscal (id, venta_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor, monto_centavos, estado, intentos, created_at, updated_at)
			VALUES (61, ` + itoa(ventaID) + `, '20123456786', 1, 11, 99, '0', 5, 1000, 'PendienteCAE', 0, '` + f + `', '` + f + `')`,
		`INSERT INTO outbox (id, evento, payload_json, estado, intentos, proximo_intento, created_at) VALUES
			(9001, 'ComprobanteEmisionPedida', '{"comprobante_id":61}', 'EN_PROCESO', 1, '` + f + `', '` + f + `')`,
		`INSERT INTO intento_cobro (venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key, external_reference, estado, vence_en, imprimir, created_at)
			VALUES (` + itoa(ventaID) + `, 1, 'QR', 52, 1000, 'clave-1', 'venta-1-1', 'EsperandoPago', '` + f + `', 0, '` + f + `')`,
		`INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, created_at)
			SELECT 71, id, turno_id, 52, 'TRANSFERENCIA', 1000, 'APROBADO', 1, '` + f + `' FROM venta WHERE id = ` + itoa(ventaID),
		`INSERT INTO transferencia_a_elegir (pago_id, created_at) VALUES (71, '` + f + `')`,
	} {
		if _, err := b.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	if err := b.Cerrar(); err != nil {
		t.Fatal(err)
	}
	var out, errOut bufferSeguro
	if err := runCrearBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct, frasePruebaAct), &out, &errOut); err != nil {
		t.Fatalf("crear-backup: %v", err)
	}
	paquete := archivosBackup(t, dirBackups)[0]
	var sal, salErr bufferSeguro
	if err := runRestaurarBackup(t.Context(), entorno(env), nuevoLectorFalso(pinBueno, frasePruebaAct), []string{paquete}, &sal, &salErr); err != nil {
		t.Fatalf("restaurar: %v\n%s", err, salErr.String())
	}

	b = abrirBase(t, dir)
	defer b.Cerrar()
	var activas int
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT count(*) FROM cuenta_cobro WHERE facturar_automatico = 1`).Scan(&activas); err != nil || activas != 0 {
		t.Errorf("cuentas con facturación automática = %d (%v); quiero 0", activas, err)
	}
	var rubro sql.NullInt64
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT rubro_id FROM cuenta_cobro WHERE id = 51`).Scan(&rubro); err != nil || !rubro.Valid {
		t.Errorf("la cuenta en pausa perdió su rubro (%v)", err)
	}
	if n := filasAuditoria(t, b, "FACTURACION_COBROS_CAMBIADA"); n != 1 {
		t.Errorf("FACTURACION_COBROS_CAMBIADA = %d; quiero 1 (solo la que estaba activa)", n)
	}
	var estado, proximo string
	if err := b.Lector().QueryRowContext(t.Context(), `SELECT estado, proximo_intento FROM outbox WHERE id = 9001`).Scan(&estado, &proximo); err != nil {
		t.Fatal(err)
	}
	if estado != "PENDIENTE" || proximo != db.Fecha(fiscalservicio.EmisionDetenida) {
		t.Errorf("emisión sin número = %s %s; quiero PENDIENTE y detenida", estado, proximo)
	}
	for _, s := range []string{"Automática", "en pausa", "1 factura", "Destrabar", "sin terminar", "esperan que elijas"} {
		if !strings.Contains(sal.String(), s) {
			t.Errorf("la salida no dice %q:\n%s", s, sal.String())
		}
	}
}
