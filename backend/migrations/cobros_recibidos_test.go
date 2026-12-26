// RF-80, RN-23, RF-07, 7.2, 7.4 @PC-2: migración 0016_cobros_recibidos.sql (T-PC2-09, tanda 1).
package migrations_test

import (
	"slices"
	"testing"
)

// RF-80, RN-23, RF-07
func TestMigracion0016_CobrosRecibidos_RF80_RN23(t *testing.T) {
	b := abrir(t)

	if n := contar(t, b, "SELECT count(*) FROM schema_migraciones WHERE version = 16 AND nombre = '0016_cobros_recibidos.sql'"); n != 1 {
		t.Fatal("falta 0016_cobros_recibidos.sql en schema_migraciones")
	}

	// Tablas STRICT y columnas esperadas.
	for _, tabla := range []string{"cobro_recibido", "cobro_recibido_consulta"} {
		var strict int
		if err := b.Escritor().QueryRowContext(t.Context(),
			"SELECT strict FROM pragma_table_list WHERE schema = 'main' AND name = ?", tabla).Scan(&strict); err != nil {
			t.Fatalf("buscar tabla %s: %v", tabla, err)
		}
		if strict != 1 {
			t.Errorf("la tabla %s no es STRICT", tabla)
		}
	}

	cols := func(tabla string) []string {
		filas, err := b.Escritor().QueryContext(t.Context(), "SELECT name FROM pragma_table_info(?)", tabla)
		if err != nil {
			t.Fatal(err)
		}
		defer filas.Close()
		var out []string
		for filas.Next() {
			var c string
			if err := filas.Scan(&c); err != nil {
				t.Fatal(err)
			}
			out = append(out, c)
		}
		return out
	}
	wantCR := []string{"id", "cuenta_cobro_id", "id_externo", "monto_centavos", "fecha_pago", "tipo", "estado", "pago_id", "e2e_fin", "created_at", "comision_real_centavos", "nombre_pagador", "medio", "monto_devuelto_centavos"}
	if got := cols("cobro_recibido"); !slices.Equal(got, wantCR) {
		t.Errorf("columnas cobro_recibido = %v; quiero %v", got, wantCR)
	}
	wantCRC := []string{"cuenta_cobro_id", "ultima_consulta_en", "ultimo_intento_en", "estado_consulta"}
	if got := cols("cobro_recibido_consulta"); !slices.Equal(got, wantCRC) {
		t.Errorf("columnas cobro_recibido_consulta = %v; quiero %v", got, wantCRC)
	}

	// Índice intento_cobro_order sobre intento_cobro(mp_order_id).
	if n := contar(t, b, "SELECT count(*) FROM pragma_index_list('intento_cobro') WHERE name = 'intento_cobro_order'"); n != 1 {
		t.Error("falta índice intento_cobro_order en intento_cobro")
	}
	var colIdx string
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT name FROM pragma_index_info('intento_cobro_order')").Scan(&colIdx); err != nil || colIdx != "mp_order_id" {
		t.Errorf("intento_cobro_order columna = %q, err=%v; quiero mp_order_id", colIdx, err)
	}

	// Datos base: usuario, caja, turno, venta, pago, cuit y cuentas MP.
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, caja, 0, ahora)
	ventaID := nuevaVenta(t, b, 1, turno, usuario, caja, "Confirmada")
	debeAndar(t, b, `INSERT INTO cuit_monotributo (cuit, razon_social, created_at, updated_at)
		VALUES ('20123456786', 'Almacén', ?, ?)`, ahora, ahora)
	cta1 := debeAndar(t, b, `INSERT INTO cuenta_cobro (cuit, tipo, nombre, token_cifrado, mp_user_id, admite_transferencia, created_at, updated_at)
		VALUES ('20123456786', 'MP', 'MP Principal', 'v1:a', '1001', 1, ?, ?)`, ahora, ahora)
	cta2 := debeAndar(t, b, `INSERT INTO cuenta_cobro (cuit, tipo, nombre, token_cifrado, mp_user_id, admite_transferencia, created_at, updated_at)
		VALUES ('20123456786', 'MP', 'MP Secundaria', 'v1:b', '1002', 1, ?, ?)`, ahora, ahora)
	pagoID := debeAndar(t, b, `INSERT INTO pago (venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, created_at)
		VALUES (?, ?, ?, 'TRANSFERENCIA', 50000, ?)`, ventaID, turno, cta1, ahora)

	// cuenta_cobro: defaults ver_cobros=0, sonido_cobros=1 y CHECK 0/1.
	var verCobros, sonidoCobros int
	if err := b.Escritor().QueryRowContext(t.Context(),
		"SELECT ver_cobros, sonido_cobros FROM cuenta_cobro WHERE id = ?", cta1).Scan(&verCobros, &sonidoCobros); err != nil {
		t.Fatal(err)
	}
	if verCobros != 0 || sonidoCobros != 1 {
		t.Errorf("defaults cuenta_cobro: ver_cobros=%d sonido_cobros=%d; quiero 0, 1", verCobros, sonidoCobros)
	}
	if err := exec(t, b, "UPDATE cuenta_cobro SET ver_cobros = 1, sonido_cobros = 0 WHERE id = ?", cta1); err != nil {
		t.Errorf("actualizar flags de cobros en cuenta_cobro: %v", err)
	}
	for _, mala := range []struct {
		nombre string
		sql    string
		args   []any
	}{
		{"ver_cobros = 2", "UPDATE cuenta_cobro SET ver_cobros = 2 WHERE id = ?", []any{cta1}},
		{"ver_cobros = -1", "UPDATE cuenta_cobro SET ver_cobros = -1 WHERE id = ?", []any{cta1}},
		{"sonido_cobros = 2", "UPDATE cuenta_cobro SET sonido_cobros = 2 WHERE id = ?", []any{cta1}},
		{"sonido_cobros = -1", "UPDATE cuenta_cobro SET sonido_cobros = -1 WHERE id = ?", []any{cta1}},
		{"insert ver_cobros = 2", `INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, ver_cobros, created_at, updated_at)
			VALUES ('20123456786', 'MANUAL', 'Mala1', 1, 2, ?, ?)`, []any{ahora, ahora}},
		{"insert sonido_cobros = 2", `INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, sonido_cobros, created_at, updated_at)
			VALUES ('20123456786', 'MANUAL', 'Mala2', 1, 2, ?, ?)`, []any{ahora, ahora}},
	} {
		t.Run("cuenta_cobro/"+mala.nombre, func(t *testing.T) {
			if exec(t, b, mala.sql, mala.args...) == nil {
				t.Errorf("se aceptó %s", mala.nombre)
			}
		})
	}

	// Inserciones válidas en cobro_recibido (múltiples pago_id NULL permitidos).
	id1 := debeAndar(t, b, `INSERT INTO cobro_recibido
		(cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, e2e_fin, created_at)
		VALUES (?, 'mp:9001', 150000, ?, 'TRANSFERENCIA_CVU', 'Recibido', NULL, 'AB1234', ?)`, cta1, ahora, ahora)
	id2 := debeAndar(t, b, `INSERT INTO cobro_recibido
		(cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, e2e_fin, created_at)
		VALUES (?, 'mp:9002', 250000, ?, 'ENVIO_MP', 'Recibido', NULL, NULL, ?)`, cta1, ahora, ahora)
	debeAndar(t, b, `INSERT INTO cobro_recibido
		(cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, e2e_fin, created_at)
		VALUES (?, 'mp:9003', 50000, ?, 'OTRO_INGRESO', 'ARevisar', ?, NULL, ?)`, cta1, ahora, pagoID, ahora)

	// Restricciones CHECK, UNIQUE y FK en cobro_recibido.
	rechazadas := []struct {
		nombre string
		sql    string
		args   []any
	}{
		{"id_externo duplicado", `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (?, 'mp:9001', 1000, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?)`, []any{cta1, ahora, ahora}},
		{"pago_id no NULL duplicado", `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, created_at)
			VALUES (?, 'mp:9004', 1000, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?, ?)`, []any{cta1, ahora, pagoID, ahora}},
		{"monto_centavos = 0", `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (?, 'mp:9005', 0, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?)`, []any{cta1, ahora, ahora}},
		{"monto_centavos negativo", `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (?, 'mp:9006', -500, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?)`, []any{cta1, ahora, ahora}},
		{"tipo desconocido", `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (?, 'mp:9007', 1000, ?, 'TARJETA', 'Recibido', ?)`, []any{cta1, ahora, ahora}},
		{"estado desconocido", `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (?, 'mp:9008', 1000, ?, 'TRANSFERENCIA_CVU', 'Pendiente', ?)`, []any{cta1, ahora, ahora}},
		{"cuenta_cobro_id inexistente", `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (9999, 'mp:9009', 1000, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?)`, []any{ahora, ahora}},
		{"pago_id inexistente", `INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, created_at)
			VALUES (?, 'mp:9010', 1000, ?, 'TRANSFERENCIA_CVU', 'Recibido', 9999, ?)`, []any{cta1, ahora, ahora}},
	}
	for _, r := range rechazadas {
		t.Run("restriccion/"+r.nombre, func(t *testing.T) {
			if exec(t, b, r.sql, r.args...) == nil {
				t.Errorf("se aceptó %s", r.nombre)
			}
		})
	}

	// Solo agregado en cobro_recibido: sin DELETE, sin INSERT OR REPLACE, sin mutar columnas inmutables.
	soloAgregado := []struct {
		nombre string
		sql    string
		args   []any
	}{
		{"DELETE", "DELETE FROM cobro_recibido WHERE id = ?", []any{id1}},
		{"INSERT OR REPLACE por id", `INSERT OR REPLACE INTO cobro_recibido
			(id, cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (?, ?, 'mp:9001', 999, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?)`, []any{id1, cta1, ahora, ahora}},
		{"INSERT OR REPLACE por id_externo", `INSERT OR REPLACE INTO cobro_recibido
			(cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (?, 'mp:9001', 999, ?, 'TRANSFERENCIA_CVU', 'Recibido', ?)`, []any{cta1, ahora, ahora}},
		{"UPDATE id", "UPDATE cobro_recibido SET id = id + 100 WHERE id = ?", []any{id1}},
		{"UPDATE cuenta_cobro_id", "UPDATE cobro_recibido SET cuenta_cobro_id = ? WHERE id = ?", []any{cta2, id1}},
		{"UPDATE id_externo", "UPDATE cobro_recibido SET id_externo = 'mp:otro' WHERE id = ?", []any{id1}},
		{"UPDATE monto_centavos", "UPDATE cobro_recibido SET monto_centavos = 1 WHERE id = ?", []any{id1}},
		{"UPDATE fecha_pago", "UPDATE cobro_recibido SET fecha_pago = ? WHERE id = ?", []any{luego, id1}},
		{"UPDATE tipo", "UPDATE cobro_recibido SET tipo = 'ENVIO_MP' WHERE id = ?", []any{id1}},
		{"UPDATE created_at", "UPDATE cobro_recibido SET created_at = ? WHERE id = ?", []any{luego, id1}},
	}
	for _, s := range soloAgregado {
		t.Run("solo_agregado/"+s.nombre, func(t *testing.T) {
			if exec(t, b, s.sql, s.args...) == nil {
				t.Errorf("se permitió %s", s.nombre)
			}
		})
	}

	// Máquina de estados 7.4 en SQLite: transiciones válidas e inválidas.
	// Válidas: Recibido -> ARevisar -> AFacturar; Recibido -> AFacturar; Recibido -> NoEsVenta -> ARevisar -> NoEsVenta.
	nuevaFila := func(ext, estado string) int64 {
		return debeAndar(t, b, `INSERT INTO cobro_recibido
			(cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (?, ?, 1000, ?, 'TRANSFERENCIA_CVU', ?, ?)`, cta1, ext, ahora, estado, ahora)
	}
	cambiarEstado := func(id int64, estado string) error {
		return exec(t, b, "UPDATE cobro_recibido SET estado = ? WHERE id = ?", estado, id)
	}

	// Camino 1: Recibido -> ARevisar -> AFacturar (y desde AFacturar no sale).
	if err := cambiarEstado(id1, "ARevisar"); err != nil {
		t.Fatalf("Recibido -> ARevisar: %v", err)
	}
	if err := cambiarEstado(id1, "Recibido"); err == nil {
		t.Error("se permitió ARevisar -> Recibido")
	}
	if err := cambiarEstado(id1, "AFacturar"); err != nil {
		t.Fatalf("ARevisar -> AFacturar: %v", err)
	}
	for _, inv := range []string{"Recibido", "ARevisar", "NoEsVenta"} {
		if err := cambiarEstado(id1, inv); err == nil {
			t.Errorf("se permitió AFacturar -> %s", inv)
		}
	}

	// Camino 2: Recibido -> AFacturar directo.
	if err := cambiarEstado(id2, "AFacturar"); err != nil {
		t.Fatalf("Recibido -> AFacturar: %v", err)
	}

	// Camino 3: Recibido -> NoEsVenta -> ARevisar -> NoEsVenta (y NoEsVenta no pasa a Recibido/AFacturar).
	id3 := nuevaFila("mp:9020", "Recibido")
	if err := cambiarEstado(id3, "NoEsVenta"); err != nil {
		t.Fatalf("Recibido -> NoEsVenta: %v", err)
	}
	for _, inv := range []string{"Recibido", "AFacturar"} {
		if err := cambiarEstado(id3, inv); err == nil {
			t.Errorf("se permitió NoEsVenta -> %s", inv)
		}
	}
	if err := cambiarEstado(id3, "ARevisar"); err != nil {
		t.Fatalf("NoEsVenta -> ARevisar: %v", err)
	}
	if err := cambiarEstado(id3, "NoEsVenta"); err != nil {
		t.Fatalf("ARevisar -> NoEsVenta: %v", err)
	}

	// cobro_recibido_consulta: estado offline / última consulta.
	debeAndar(t, b, `INSERT INTO cobro_recibido_consulta (cuenta_cobro_id, ultima_consulta_en, ultimo_intento_en, estado_consulta)
		VALUES (?, ?, ?, 'OK')`, cta1, ahora, ahora)
	debeAndar(t, b, `INSERT INTO cobro_recibido_consulta (cuenta_cobro_id, ultima_consulta_en, ultimo_intento_en, estado_consulta)
		VALUES (?, NULL, ?, 'SIN_CONEXION')`, cta2, ahora)
	if err := exec(t, b, `UPDATE cobro_recibido_consulta SET ultimo_intento_en = ?, estado_consulta = 'TOKEN_RECHAZADO' WHERE cuenta_cobro_id = ?`, luego, cta1); err != nil {
		t.Errorf("actualizar cobro_recibido_consulta: %v", err)
	}
	if err := exec(t, b, `INSERT INTO cobro_recibido_consulta (cuenta_cobro_id, ultima_consulta_en, ultimo_intento_en, estado_consulta)
		VALUES (9999, ?, ?, 'OK')`, ahora, ahora); err == nil {
		t.Error("se aceptó cobro_recibido_consulta con cuenta inexistente")
	}
	if err := exec(t, b, `UPDATE cobro_recibido_consulta SET estado_consulta = 'OTRO' WHERE cuenta_cobro_id = ?`, cta1); err == nil {
		t.Error("se aceptó estado_consulta inválido")
	}
}
