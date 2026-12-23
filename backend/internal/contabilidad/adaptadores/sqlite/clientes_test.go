// RF-06, RF-21 (ABM clientes, saldo = SUM(movimiento_cc), cobros CC y ventas como PAGO),
// RF-71 (límite y lista de deudores ordenada por mayor deuda), RN-22 (suma de
// efectivo esperado del turno), CP-29, CP-34, RNF-12 (enteros en centavos), RNF-14,
// RNF-15 (UTC): pruebas de integración del repositorio SQLite de contabilidad.
// Plan T-PC1-15 y T-PC1-16.
//
// Contrato que asumen estas pruebas (backend/internal/contabilidad/adaptadores/sqlite + dominio):
//
//	dominio:
//		type Cliente struct {
//			ID             int64
//			Nombre         string
//			Telefono       *string
//			DocNro         *string
//			LimiteCentavos dinero.Centavos
//			SaldoCentavos  dinero.Centavos
//			EstadoDeuda    EstadoDeuda
//			Activo         bool
//			CreatedAt      time.Time
//			UpdatedAt      time.Time
//			DeletedAt      *time.Time
//		}
//		type TipoMovimientoCC string // "CARGO" | "PAGO" | "AJUSTE" | "SALDO_INICIAL"
//		type MovimientoCC struct {
//			ID            int64
//			ClienteID     int64
//			VentaID       *int64
//			TurnoID       *int64
//			UsuarioID     int64
//			Tipo          TipoMovimientoCC
//			MontoCentavos dinero.Centavos
//			Facturado     bool
//			Nota          *string
//			FechaHora     time.Time
//			CreatedAt     time.Time
//		}
//		type Pago struct {
//			ID             int64
//			VentaID        *int64
//			MovimientoCCID *int64
//			DevolucionID   *int64
//			TurnoID        int64
//			Medio          string
//			MontoCentavos  dinero.Centavos
//			VueltoCentavos dinero.Centavos
//			Estado         string
//			CreatedAt      time.Time
//		}
//		type Deudor struct {
//			Cliente          Cliente
//			UltimoMovimiento time.Time
//			DiasDeuda        int
//		}
//		type EfectivoEsperadoTurno struct {
//			TurnoID                      int64
//			FondoFijoCentavos            dinero.Centavos
//			PagosEfectivoVentasCentavos  dinero.Centavos
//			CobrosCCEfectivoCentavos     dinero.Centavos
//			DevolucionesEfectivoCentavos dinero.Centavos
//			EsperadoEfectivoCentavos     dinero.Centavos
//		}
//
//	sqlite.Repositorio:
//		InsertarCliente(ctx, q, d dominio.DatosCliente, ahora time.Time) (int64, error)
//		ObtenerClientePorID(ctx, q, id int64) (dominio.Cliente, error)
//		ListarClientes(ctx, q, incluirBajas bool, texto string) ([]dominio.Cliente, error)
//		ActualizarCliente(ctx, q, id int64, d dominio.DatosCliente, ahora time.Time) error
//		DarDeBajaCliente(ctx, q, id int64, ahora time.Time) error
//		ReactivarCliente(ctx, q, id int64, ahora time.Time) error
//		InsertarMovimientoCC(ctx, q, m dominio.MovimientoCC) (int64, error)
//		ListarMovimientosCC(ctx, q, clienteID int64) ([]dominio.MovimientoCC, error) // fecha_hora DESC, id DESC
//		ListarDeudores(ctx, q) ([]dominio.Deudor, error) // activos con saldo > 0, saldo DESC, id ASC
//		InsertarPagoCC(ctx, q, p dominio.Pago) (int64, error)
//		InsertarPagoVenta(ctx, q, p dominio.Pago) (int64, error)                  // T-PC1-16
//		ListarPagosDeVenta(ctx, q, ventaID int64) ([]dominio.Pago, error)         // T-PC1-16
//		EfectivoEsperadoTurno(ctx, q, turnoID int64) (dominio.EfectivoEsperadoTurno, error)
package sqlite_test

import (
	"errors"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/migrations"
)

func ptr[T any](v T) *T { return &v }

func abrirBase(t *testing.T) (*db.Base, int64, int64) {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	const ahora = "2026-12-02T00:30:00.000Z"
	r, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO usuario
		(nombre, rol, intentos_fallidos, activo, created_at, updated_at) VALUES ('Dueño', 'DUENO', 0, 1, ?, ?)`, ahora, ahora)
	if err != nil {
		t.Fatal(err)
	}
	usuario, _ := r.LastInsertId()
	var caja int64
	if err := b.Escritor().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}
	return b, usuario, caja
}

// RF-21, RF-71, RNF-14, RNF-15: ABM de clientes, doc_nro único solo entre
// activos, búsqueda normalizada sin mayúsculas ni tildes, baja y reactivación.
func TestSQLiteClientes_CRUDUnicidadYBusqueda(t *testing.T) {
	b, usuario, caja := abrirBase(t)
	repo := sqlite.NuevoRepositorio(b)
	t0 := time.Date(2026, 12, 2, 0, 30, 0, 0, time.UTC)

	juanID, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{
		Nombre:         "Juan Pérez",
		Telefono:       ptr("11-5555-1234"),
		DocNro:         ptr("30111222"),
		LimiteCentavos: 2_000_000,
	}, t0)
	if err != nil {
		t.Fatalf("InsertarCliente Juan: %v", err)
	}
	anaID, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{
		Nombre: "Ana Álvarez",
	}, t0)
	if err != nil {
		t.Fatalf("InsertarCliente Ana sin doc: %v", err)
	}
	// Segundo cliente sin doc_nro no choca.
	sinDocID, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{
		Nombre: "Carlos Gómez",
	}, t0)
	if err != nil {
		t.Fatalf("InsertarCliente Carlos sin doc: %v", err)
	}
	// Doc repetido entre activos falla con ErrDocRepetido.
	if _, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{
		Nombre: "Duplicado",
		DocNro: ptr("30111222"),
	}, t0); !errors.Is(err, dominio.ErrDocRepetido) {
		t.Fatalf("doc duplicado = %v; quiero ErrDocRepetido", err)
	}

	// Obtener por ID y inexistente.
	juan, err := repo.ObtenerClientePorID(t.Context(), b.Lector(), juanID)
	if err != nil {
		t.Fatalf("ObtenerClientePorID: %v", err)
	}
	if juan.Nombre != "Juan Pérez" || juan.LimiteCentavos != 2_000_000 || !juan.Activo || juan.SaldoCentavos != 0 {
		t.Errorf("juan = %+v", juan)
	}
	if _, err := repo.ObtenerClientePorID(t.Context(), b.Lector(), 9999); !errors.Is(err, dominio.ErrClienteNoExiste) {
		t.Errorf("inexistente = %v; quiero ErrClienteNoExiste", err)
	}

	// Búsqueda normalizada por nombre (sin tildes ni mayúsculas), DNI y teléfono.
	for _, q := range []string{"perez", "JUAN", "30111", "5555"} {
		res, err := repo.ListarClientes(t.Context(), b.Lector(), false, q)
		if err != nil {
			t.Fatalf("ListarClientes(%q): %v", q, err)
		}
		if len(res) != 1 || res[0].ID != juanID {
			t.Errorf("ListarClientes(%q) = %+v; quiero solo Juan (%d)", q, res, juanID)
		}
	}
	if res, err := repo.ListarClientes(t.Context(), b.Lector(), false, "alvarez"); err != nil || len(res) != 1 || res[0].ID != anaID {
		t.Errorf("ListarClientes(alvarez) = %+v, %v", res, err)
	}

	// Actualizar cliente y validar doc_nro repetido al editar.
	t1 := t0.Add(time.Minute)
	if err := repo.ActualizarCliente(t.Context(), b.Escritor(), sinDocID, dominio.DatosCliente{
		Nombre: "Carlos Gómez",
		DocNro: ptr("30111222"),
	}, t1); !errors.Is(err, dominio.ErrDocRepetido) {
		t.Errorf("editar con doc ajeno = %v; quiero ErrDocRepetido", err)
	}
	if err := repo.ActualizarCliente(t.Context(), b.Escritor(), juanID, dominio.DatosCliente{
		Nombre:         "Juan Carlos Pérez",
		Telefono:       ptr("11-4444-0000"),
		DocNro:         ptr("30111222"),
		LimiteCentavos: 3_000_000,
	}, t1); err != nil {
		t.Fatalf("ActualizarCliente: %v", err)
	}

	// Dar de baja con saldo 0 OK; inactivo no aparece salvo incluirBajas=true; su doc_nro queda libre.
	if err := repo.DarDeBajaCliente(t.Context(), b.Escritor(), juanID, t1); err != nil {
		t.Fatalf("DarDeBajaCliente sin saldo: %v", err)
	}
	if err := repo.DarDeBajaCliente(t.Context(), b.Escritor(), juanID, t1); !errors.Is(err, dominio.ErrClienteInactivo) {
		t.Errorf("segunda baja = %v; quiero ErrClienteInactivo", err)
	}
	if err := repo.ActualizarCliente(t.Context(), b.Escritor(), juanID, dominio.DatosCliente{Nombre: "X"}, t1); !errors.Is(err, dominio.ErrClienteInactivo) {
		t.Errorf("editar inactivo = %v; quiero ErrClienteInactivo", err)
	}
	activos, err := repo.ListarClientes(t.Context(), b.Lector(), false, "")
	if err != nil || len(activos) != 2 {
		t.Errorf("activos = %d, %v; quiero 2", len(activos), err)
	}
	todos, err := repo.ListarClientes(t.Context(), b.Lector(), true, "")
	if err != nil || len(todos) != 3 {
		t.Errorf("todos = %d, %v; quiero 3", len(todos), err)
	}

	// Otro cliente activo toma el doc_nro del dado de baja; luego reactivar Juan falla con ErrDocRepetido.
	if err := repo.ActualizarCliente(t.Context(), b.Escritor(), anaID, dominio.DatosCliente{
		Nombre: "Ana Álvarez",
		DocNro: ptr("30111222"),
	}, t1); err != nil {
		t.Fatalf("reusar doc de inactivo: %v", err)
	}
	if err := repo.ReactivarCliente(t.Context(), b.Escritor(), juanID, t1); !errors.Is(err, dominio.ErrDocRepetido) {
		t.Errorf("reactivar con doc tomado = %v; quiero ErrDocRepetido", err)
	}
	// Liberar doc de Ana y reactivar Juan OK.
	if err := repo.ActualizarCliente(t.Context(), b.Escritor(), anaID, dominio.DatosCliente{Nombre: "Ana Álvarez"}, t1); err != nil {
		t.Fatal(err)
	}
	if err := repo.ReactivarCliente(t.Context(), b.Escritor(), juanID, t1); err != nil {
		t.Fatalf("ReactivarCliente: %v", err)
	}
	if err := repo.ReactivarCliente(t.Context(), b.Escritor(), juanID, t1); !errors.Is(err, dominio.ErrClienteYaActivo) {
		t.Errorf("reactivar activo = %v; quiero ErrClienteYaActivo", err)
	}

	// Baja con saldo != 0 devuelve ErrClienteConSaldo.
	if _, err := repo.InsertarMovimientoCC(t.Context(), b.Escritor(), dominio.MovimientoCC{
		ClienteID: juanID, UsuarioID: usuario, Tipo: dominio.MovSaldoInicial,
		MontoCentavos: 500_000, FechaHora: t1, CreatedAt: t1,
	}); err != nil {
		t.Fatal(err)
	}
	if err := repo.DarDeBajaCliente(t.Context(), b.Escritor(), juanID, t1); !errors.Is(err, dominio.ErrClienteConSaldo) {
		t.Errorf("baja con saldo = %v; quiero ErrClienteConSaldo", err)
	}
	_ = caja
}

// RF-21, RF-71, RN-22, CP-29, RNF-12, RNF-14: saldo como SUM(movimiento_cc),
// lista de deudores ordenada por mayor deuda y fórmula RN-22 de efectivo esperado.
func TestSQLiteClientes_MovimientosDeudoresYEfectivoEsperadoRN22(t *testing.T) {
	b, usuario, caja := abrirBase(t)
	repo := sqlite.NuevoRepositorio(b)
	t0 := time.Date(2026, 12, 2, 0, 30, 0, 0, time.UTC)

	// Turno 1 cerrado con un pago de efectivo viejo que NO debe entrar en el turno 2.
	t1ID, err := repo.InsertarTurno(t.Context(), b.Escritor(), usuario, caja, dominio.Turno{
		Estado: dominio.EstadoAbierto, FondoFijoCentavos: 1_000_000, Apertura: t0,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(t.Context(),
		"UPDATE caja_turno SET estado = 'CERRADO', cierre = ?, esperado_efectivo_centavos = 0, contado_efectivo_centavos = 0, diferencia_centavos = 0 WHERE id = ?", db.Fecha(t0.Add(time.Minute)), t1ID); err != nil {
		t.Fatal(err)
	}

	// Turno 2 abierto con fondo $20.000.
	t2Ap := t0.Add(2 * time.Minute)
	t2ID, err := repo.InsertarTurno(t.Context(), b.Escritor(), usuario, caja, dominio.Turno{
		Estado: dominio.EstadoAbierto, FondoFijoCentavos: 2_000_000, Apertura: t2Ap,
	})
	if err != nil {
		t.Fatal(err)
	}

	juanID, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{
		Nombre: "Juan Pérez", LimiteCentavos: 2_000_000,
	}, t0)
	if err != nil {
		t.Fatal(err)
	}
	mariaID, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{
		Nombre: "María Gómez", LimiteCentavos: 2_000_000,
	}, t0)
	if err != nil {
		t.Fatal(err)
	}
	carlosID, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{
		Nombre: "Carlos Al Día",
	}, t0)
	if err != nil {
		t.Fatal(err)
	}

	// Juan: +$15.000 inicial y -$10.000 pago -> saldo $5.000.
	if _, err := repo.InsertarMovimientoCC(t.Context(), b.Escritor(), dominio.MovimientoCC{
		ClienteID: juanID, UsuarioID: usuario, Tipo: dominio.MovSaldoInicial,
		MontoCentavos: 1_500_000, FechaHora: t0.Add(-48 * time.Hour), CreatedAt: t0,
	}); err != nil {
		t.Fatal(err)
	}
	movPagoJuan, err := repo.InsertarMovimientoCC(t.Context(), b.Escritor(), dominio.MovimientoCC{
		ClienteID: juanID, TurnoID: &t2ID, UsuarioID: usuario, Tipo: dominio.MovPago,
		MontoCentavos: -1_000_000, Nota: ptr("Abono parcial"), FechaHora: t2Ap.Add(time.Minute), CreatedAt: t2Ap.Add(time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.InsertarPagoCC(t.Context(), b.Escritor(), dominio.Pago{
		MovimientoCCID: &movPagoJuan, TurnoID: t2ID, Medio: "EFECTIVO",
		MontoCentavos: 1_000_000, VueltoCentavos: 1_000_000, Estado: "APROBADO", CreatedAt: t2Ap.Add(time.Minute),
	}); err != nil {
		t.Fatal(err)
	}

	// María: +$12.000 -> saldo $12.000 (mayor deuda que Juan).
	if _, err := repo.InsertarMovimientoCC(t.Context(), b.Escritor(), dominio.MovimientoCC{
		ClienteID: mariaID, UsuarioID: usuario, Tipo: dominio.MovSaldoInicial,
		MontoCentavos: 1_200_000, FechaHora: t0.Add(-240 * time.Hour), CreatedAt: t0,
	}); err != nil {
		t.Fatal(err)
	}
	// Carlos: +$5.000 y -$5.000 -> saldo $0 (no aparece en deudores).
	if _, err := repo.InsertarMovimientoCC(t.Context(), b.Escritor(), dominio.MovimientoCC{
		ClienteID: carlosID, UsuarioID: usuario, Tipo: dominio.MovSaldoInicial,
		MontoCentavos: 500_000, FechaHora: t0, CreatedAt: t0,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.InsertarMovimientoCC(t.Context(), b.Escritor(), dominio.MovimientoCC{
		ClienteID: carlosID, TurnoID: &t2ID, UsuarioID: usuario, Tipo: dominio.MovPago,
		MontoCentavos: -500_000, FechaHora: t2Ap.Add(2 * time.Minute), CreatedAt: t2Ap.Add(2 * time.Minute),
	}); err != nil {
		t.Fatal(err)
	}

	// Movimientos de Juan: orden fecha_hora DESC, id DESC.
	movs, err := repo.ListarMovimientosCC(t.Context(), b.Lector(), juanID)
	if err != nil {
		t.Fatalf("ListarMovimientosCC: %v", err)
	}
	if len(movs) != 2 || movs[0].Tipo != dominio.MovPago || movs[0].MontoCentavos != -1_000_000 ||
		movs[1].Tipo != dominio.MovSaldoInicial || movs[1].MontoCentavos != 1_500_000 {
		t.Errorf("movimientos = %+v", movs)
	}

	// Deudores: [María $12.000, Juan $5.000]; Carlos fuera.
	deudores, err := repo.ListarDeudores(t.Context(), b.Lector())
	if err != nil {
		t.Fatalf("ListarDeudores: %v", err)
	}
	if len(deudores) != 2 || deudores[0].Cliente.ID != mariaID || deudores[0].Cliente.SaldoCentavos != 1_200_000 ||
		deudores[1].Cliente.ID != juanID || deudores[1].Cliente.SaldoCentavos != 500_000 {
		t.Errorf("deudores = %+v; quiero [María $12.000, Juan $5.000]", deudores)
	}

	// Sembrar pagos adicionales en SQL para verificar filtros RN-22:
	// - venta en efectivo APROBADO ($3.000) -> suma
	// - devolución en efectivo APROBADO (-$500) -> suma (resta)
	// - transferencia APROBADO ($5.000) -> NO suma
	// - efectivo PENDIENTE ($4.000) -> NO suma
	// - efectivo ANULADO ($2.000) -> NO suma
	// - efectivo APROBADO en turno 1 ($9.000) -> NO suma
	fStr := db.Fecha(t2Ap.Add(3 * time.Minute))
	rV, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO venta
		(numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (1, ?, ?, ?, ?, 300000, 0, 300000, 'Confirmada', 0, ?)`, t2ID, usuario, caja, fStr, fStr)
	if err != nil {
		t.Fatal(err)
	}
	ventaID, _ := rV.LastInsertId()
	for _, q := range []struct {
		sql  string
		args []any
	}{
		{`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, ?, 'EFECTIVO', 300000, 200000, 'APROBADO', ?)`, []any{ventaID, t2ID, fStr}},
		{`INSERT INTO pago (devolucion_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (1, ?, 'EFECTIVO', -50000, 0, 'APROBADO', ?)`, []any{t2ID, fStr}},
		{`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, ?, 'TRANSFERENCIA', 500000, 0, 'APROBADO', ?)`, []any{ventaID, t2ID, fStr}},
		{`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, ?, 'EFECTIVO', 400000, 0, 'PENDIENTE', ?)`, []any{ventaID, t2ID, fStr}},
		{`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, ?, 'EFECTIVO', 200000, 0, 'ANULADO', ?)`, []any{ventaID, t2ID, fStr}},
		{`INSERT INTO pago (venta_id, turno_id, medio, monto_centavos, vuelto_centavos, estado, created_at) VALUES (?, ?, 'EFECTIVO', 900000, 0, 'APROBADO', ?)`, []any{ventaID, t1ID, fStr}},
	} {
		if _, err := b.Escritor().ExecContext(t.Context(), q.sql, q.args...); err != nil {
			t.Fatal(err)
		}
	}

	esp, err := repo.EfectivoEsperadoTurno(t.Context(), b.Lector(), t2ID)
	if err != nil {
		t.Fatalf("EfectivoEsperadoTurno: %v", err)
	}
	// 2.000.000 + 300.000 + 1.000.000 - 50.000 = 3.250.000 ($32.500)
	if esp.TurnoID != t2ID ||
		esp.FondoFijoCentavos != 2_000_000 ||
		esp.PagosEfectivoVentasCentavos != 300_000 ||
		esp.CobrosCCEfectivoCentavos != 1_000_000 ||
		esp.DevolucionesEfectivoCentavos != -50_000 ||
		esp.EsperadoEfectivoCentavos != 3_250_000 {
		t.Errorf("EfectivoEsperadoTurno = %+v; quiero fondo=2000000 ventas=300000 cc=1000000 dev=-50000 esperado=3250000", esp)
	}
}

// RF-06, RF-21, RF-71, RN-22, CP-29, CP-34, RNF-12, RNF-14, RNF-15, Sec. 7.2 (T-PC1-16):
// InsertarPagoVenta y ListarPagosDeVenta sobre 0007_clientes_cc_pagos.sql (EFECTIVO
// neto + vuelto, FIADO con autorizado_por y vuelto = 0), triggers de solo agregado,
// fechas UTC y cálculo RN-22 excluyendo FIADO y ventas Cancelada.
func TestSQLiteClientes_PagosVentaYEfectivoEsperadoRN22(t *testing.T) {
	b, usuario, caja := abrirBase(t)
	repo := sqlite.NuevoRepositorio(b)
	t0 := time.Date(2026, 12, 5, 14, 10, 0, 0, time.UTC)

	turnoID, err := repo.InsertarTurno(t.Context(), b.Escritor(), usuario, caja, dominio.Turno{
		Estado: dominio.EstadoAbierto, FondoFijoCentavos: 2_000_000, Apertura: t0,
	})
	if err != nil {
		t.Fatal(err)
	}

	juanID, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{
		Nombre: "Juan Pérez", LimiteCentavos: 2_000_000,
	}, t0)
	if err != nil {
		t.Fatal(err)
	}

	fStr := db.Fecha(t0)
	insVenta := func(num int64, total int64, estado string) int64 {
		t.Helper()
		r, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO venta
			(numero_ticket, turno_id, usuario_id, dispositivo_id, cliente_id, fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, ?, 0, ?)`, num, turnoID, usuario, caja, juanID, fStr, total, total, estado, fStr)
		if err != nil {
			t.Fatal(err)
		}
		id, _ := r.LastInsertId()
		return id
	}

	v1 := insVenta(1, 495_000, "Confirmada") // $4.950 efectivo
	v2 := insVenta(2, 600_000, "Confirmada") // $6.000 mixto ($3.000 efectivo + $3.000 fiado)
	v3 := insVenta(3, 150_000, "Cancelada")  // cancelada: sin pagos

	// Venta 1: EFECTIVO neto $4.950, vuelto $50.
	p1ID, err := repo.InsertarPagoVenta(t.Context(), b.Escritor(), dominio.Pago{
		VentaID:        &v1,
		TurnoID:        turnoID,
		Medio:          "EFECTIVO",
		MontoCentavos:  495_000,
		VueltoCentavos: 5_000,
		Estado:         "APROBADO",
		CreatedAt:      t0,
	})
	if err != nil {
		t.Fatalf("InsertarPagoVenta v1 EFECTIVO: %v", err)
	}
	if p1ID <= 0 {
		t.Fatalf("pago ID = %d; quiero > 0", p1ID)
	}

	// Venta 2: mixto EFECTIVO ($3.000 con $5.000 -> vuelto $2.000) + FIADO ($3.000 autorizado por Dueño).
	p2EfID, err := repo.InsertarPagoVenta(t.Context(), b.Escritor(), dominio.Pago{
		VentaID:        &v2,
		TurnoID:        turnoID,
		Medio:          "EFECTIVO",
		MontoCentavos:  300_000,
		VueltoCentavos: 200_000,
		Estado:         "APROBADO",
		CreatedAt:      t0.Add(time.Second),
	})
	if err != nil {
		t.Fatalf("InsertarPagoVenta v2 EFECTIVO: %v", err)
	}
	p2FiID, err := repo.InsertarPagoVenta(t.Context(), b.Escritor(), dominio.Pago{
		VentaID:        &v2,
		TurnoID:        turnoID,
		Medio:          "FIADO",
		MontoCentavos:  300_000,
		VueltoCentavos: 0,
		Estado:         "APROBADO",
		AutorizadoPor:  &usuario,
		CreatedAt:      t0.Add(time.Second),
	})
	if err != nil {
		t.Fatalf("InsertarPagoVenta v2 FIADO: %v", err)
	}

	// Cobro CC en efectivo $10.000.
	movCC, err := repo.InsertarMovimientoCC(t.Context(), b.Escritor(), dominio.MovimientoCC{
		ClienteID: juanID, TurnoID: &turnoID, UsuarioID: usuario, Tipo: dominio.MovPago,
		MontoCentavos: -1_000_000, FechaHora: t0.Add(2 * time.Second), CreatedAt: t0.Add(2 * time.Second),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.InsertarPagoCC(t.Context(), b.Escritor(), dominio.Pago{
		MovimientoCCID: &movCC, TurnoID: turnoID, Medio: "EFECTIVO",
		MontoCentavos: 1_000_000, VueltoCentavos: 0, Estado: "APROBADO", CreatedAt: t0.Add(2 * time.Second),
	}); err != nil {
		t.Fatal(err)
	}

	// ListarPagosDeVenta: orden por ID, campos completos, UTC y vacío en cancelada.
	pagosV2, err := repo.ListarPagosDeVenta(t.Context(), b.Lector(), v2)
	if err != nil {
		t.Fatalf("ListarPagosDeVenta v2: %v", err)
	}
	if len(pagosV2) != 2 ||
		pagosV2[0].ID != p2EfID || pagosV2[0].Medio != "EFECTIVO" || pagosV2[0].MontoCentavos != 300_000 ||
		pagosV2[0].VueltoCentavos != 200_000 || pagosV2[0].AutorizadoPor != nil || pagosV2[0].AprobadoManual ||
		pagosV2[1].ID != p2FiID || pagosV2[1].Medio != "FIADO" || pagosV2[1].MontoCentavos != 300_000 ||
		pagosV2[1].VueltoCentavos != 0 || pagosV2[1].AutorizadoPor == nil || *pagosV2[1].AutorizadoPor != usuario {
		t.Fatalf("pagos v2 = %+v", pagosV2)
	}
	if pagosV2[0].CreatedAt.Location() != time.UTC || db.Fecha(pagosV2[0].CreatedAt) != "2026-12-05T14:10:01.000Z" {
		t.Errorf("CreatedAt sin UTC exacto: %v", pagosV2[0].CreatedAt)
	}
	pagosV3, err := repo.ListarPagosDeVenta(t.Context(), b.Lector(), v3)
	if err != nil || len(pagosV3) != 0 {
		t.Errorf("pagos v3 cancelada = %+v, %v; quiero slice vacío", pagosV3, err)
	}

	// Solo agregado (triggers 0007): DELETE y UPDATE inmutables bloqueados.
	if _, err := b.Escritor().ExecContext(t.Context(), "DELETE FROM pago WHERE id = ?", p1ID); err == nil {
		t.Error("DELETE sobre pago debió ser bloqueado por trigger")
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE pago SET monto_centavos = 1 WHERE id = ?", p1ID); err == nil {
		t.Error("UPDATE monto_centavos sobre pago debió ser bloqueado por trigger")
	}
	// CHECK de SQLite bloquea FIADO con vuelto > 0.
	if _, err := repo.InsertarPagoVenta(t.Context(), b.Escritor(), dominio.Pago{
		VentaID: &v1, TurnoID: turnoID, Medio: "FIADO", MontoCentavos: 100_000, VueltoCentavos: 5_000, Estado: "APROBADO", CreatedAt: t0,
	}); err == nil {
		t.Error("InsertarPagoVenta FIADO con vuelto > 0 debió fallar por CHECK")
	}

	// RN-22: $20.000 fondo + ($4.950 + $3.000) ventas EFECTIVO neto + $10.000 CC = $37.950 (excluye FIADO $3.000 y Cancelada).
	esp, err := repo.EfectivoEsperadoTurno(t.Context(), b.Lector(), turnoID)
	if err != nil {
		t.Fatalf("EfectivoEsperadoTurno: %v", err)
	}
	if esp.PagosEfectivoVentasCentavos != 795_000 || esp.CobrosCCEfectivoCentavos != 1_000_000 ||
		esp.EsperadoEfectivoCentavos != 3_795_000 {
		t.Errorf("RN-22 = %+v; quiero ventas=795000 cc=1000000 esperado=3795000", esp)
	}
}

// RF-04 RF-47 11.1 (T-PC1-17): SaldoHastaVenta es el saldo del cliente
// sumando sus movimientos hasta el CARGO de esa venta, inclusive (lo que
// imprime el ticket del fiado y lo que vuelve a imprimir una reimpresión).
// Sin CARGO de esa venta para ese cliente: encontrado = false.
//
//	sqlite.Repositorio:
//		SaldoHastaVenta(ctx, q, clienteID, ventaID int64) (dinero.Centavos, bool, error)
func TestSQLiteClientes_SaldoHastaVenta(t *testing.T) {
	b, usuario, caja := abrirBase(t)
	repo := sqlite.NuevoRepositorio(b)
	t0 := time.Date(2026, 12, 5, 17, 30, 0, 0, time.UTC)

	turno, err := repo.InsertarTurno(t.Context(), b.Escritor(), usuario, caja, dominio.Turno{
		Estado: dominio.EstadoAbierto, FondoFijoCentavos: 2_000_000, Apertura: t0,
	})
	if err != nil {
		t.Fatal(err)
	}
	venta := func(numero int64, total int64, fecha time.Time) int64 {
		t.Helper()
		r, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO venta (numero_ticket, turno_id, usuario_id,
			dispositivo_id, fecha_hora, total_bruto_centavos, total_final_centavos, estado, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 'Confirmada', ?)`,
			numero, turno, usuario, caja, db.Fecha(fecha), total, total, db.Fecha(fecha))
		if err != nil {
			t.Fatal(err)
		}
		id, _ := r.LastInsertId()
		return id
	}
	mov := func(cli int64, ventaID *int64, tipo dominio.TipoMovimientoCC, monto int64, fecha time.Time) {
		t.Helper()
		m := dominio.MovimientoCC{ClienteID: cli, VentaID: ventaID, UsuarioID: usuario, Tipo: tipo,
			MontoCentavos: dinero.Centavos(monto), FechaHora: fecha, CreatedAt: fecha}
		if tipo == dominio.MovCargo || tipo == dominio.MovPago {
			m.TurnoID = &turno
		}
		if _, err := repo.InsertarMovimientoCC(t.Context(), b.Escritor(), m); err != nil {
			t.Fatal(err)
		}
	}

	maria, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{Nombre: "María Gómez", LimiteCentavos: 3_000_000}, t0)
	if err != nil {
		t.Fatal(err)
	}
	otro, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{Nombre: "Juan Pérez", LimiteCentavos: 3_000_000}, t0)
	if err != nil {
		t.Fatal(err)
	}

	va := venta(125, 690_000, t0.Add(time.Minute))
	vb := venta(126, 120_000, t0.Add(3*time.Minute))
	vEfectivo := venta(127, 50_000, t0.Add(4*time.Minute))

	mov(maria, nil, dominio.MovSaldoInicial, 1_150_000, t0)             // $11.500
	mov(otro, nil, dominio.MovSaldoInicial, 900_000, t0)                // otro cliente: no suma
	mov(maria, &va, dominio.MovCargo, 690_000, t0.Add(time.Minute))     // → $18.400
	mov(maria, nil, dominio.MovPago, -500_000, t0.Add(2*time.Minute))   // → $13.400
	mov(maria, &vb, dominio.MovCargo, 120_000, t0.Add(3*time.Minute))   // → $14.600
	mov(maria, nil, dominio.MovAjuste, -100_000, t0.Add(5*time.Minute)) // → $13.600 (después de todo)

	casos := []struct {
		nombre     string
		cli, venta int64
		saldo      int64
		encontrado bool
	}{
		{"primera venta: saldo inicial + su cargo", maria, va, 1_840_000, true},
		{"segunda venta: con el pago intermedio", maria, vb, 1_460_000, true},
		{"venta sin cargo (efectivo)", maria, vEfectivo, 0, false},
		{"cargo de otro cliente", otro, va, 0, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			saldo, ok, err := repo.SaldoHastaVenta(t.Context(), b.Lector(), c.cli, c.venta)
			if err != nil {
				t.Fatalf("SaldoHastaVenta: %v", err)
			}
			if ok != c.encontrado || int64(saldo) != c.saldo {
				t.Fatalf("SaldoHastaVenta = %d, %v; quiero %d, %v", saldo, ok, c.saldo, c.encontrado)
			}
		})
	}
}

// RF-33, RN-22, HU-17 @PC-1 (T-PC1-19): PAGO negativo con devolucion_id
// imputado al turno actual (incluyendo ventas de turnos cerrados), MOVIMIENTO_CC
// AJUSTE negativo en cuenta corriente y disponible por medio de la venta.
//
//	sqlite.Repositorio:
//		InsertarPagoDevolucion(ctx context.Context, q db.Ejecutor, p dominio.Pago) (int64, error)
//		DisponiblePorMedioDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (map[string]dinero.Centavos, error)
func TestSQLite_DevolucionesYContabilidad(t *testing.T) {
	b, usuario, caja := abrirBase(t)
	repo := sqlite.NuevoRepositorio(b)
	t0 := time.Date(2026, 12, 6, 10, 0, 0, 0, time.UTC)

	turno1, err := repo.InsertarTurno(t.Context(), b.Escritor(), usuario, caja, dominio.Turno{
		Estado: dominio.EstadoAbierto, FondoFijoCentavos: 2_000_000, Apertura: t0,
	})
	if err != nil {
		t.Fatal(err)
	}
	cliID, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{
		Nombre: "Rosa", LimiteCentavos: 2_000_000,
	}, t0)
	if err != nil {
		t.Fatal(err)
	}

	r, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO venta
		(numero_ticket, turno_id, usuario_id, dispositivo_id, cliente_id, fecha_hora,
		 total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, created_at)
		VALUES (1, ?, ?, ?, ?, ?, 1000000, 0, 1000000, 'Confirmada', ?)`,
		turno1, usuario, caja, cliID, db.Fecha(t0), db.Fecha(t0))
	if err != nil {
		t.Fatal(err)
	}
	ventaID, _ := r.LastInsertId()

	// Venta mixta $10.000 = $6.000 EFECTIVO + $4.000 FIADO.
	if _, err := repo.InsertarPagoVenta(t.Context(), b.Escritor(), dominio.Pago{
		VentaID: &ventaID, TurnoID: turno1, Medio: "EFECTIVO",
		MontoCentavos: 600_000, Estado: "APROBADO", CreatedAt: t0,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.InsertarPagoVenta(t.Context(), b.Escritor(), dominio.Pago{
		VentaID: &ventaID, TurnoID: turno1, Medio: "FIADO",
		MontoCentavos: 400_000, Estado: "APROBADO", CreatedAt: t0,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.InsertarMovimientoCC(t.Context(), b.Escritor(), dominio.MovimientoCC{
		ClienteID: cliID, VentaID: &ventaID, TurnoID: &turno1, UsuarioID: usuario,
		Tipo: dominio.MovCargo, MontoCentavos: 400_000, FechaHora: t0, CreatedAt: t0,
	}); err != nil {
		t.Fatal(err)
	}

	// Cerrar Turno 1 y abrir Turno 2 con fondo $20.000.
	if err := repo.CerrarTurno(t.Context(), b.Escritor(), turno1, 2_600_000, 2_600_000, 0, t0.Add(time.Hour), ""); err != nil {
		t.Fatal(err)
	}
	t2 := t0.Add(2 * time.Hour)
	turno2, err := repo.InsertarTurno(t.Context(), b.Escritor(), usuario, caja, dominio.Turno{
		Estado: dominio.EstadoAbierto, FondoFijoCentavos: 2_000_000, Apertura: t2,
	})
	if err != nil {
		t.Fatal(err)
	}

	// Insertar devolución (en SQL) y registrar PAGO negativo (-$3.000 EFECTIVO) en Turno 2 + AJUSTE CC (-$4.000 FIADO).
	rDev, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO devolucion
		(venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
		VALUES (?, 'VENTA', ?, ?, 'Devolución mixta', 0, 700000, ?, ?)`,
		ventaID, usuario, usuario, db.Fecha(t2), db.Fecha(t2))
	if err != nil {
		t.Fatal(err)
	}
	devID, _ := rDev.LastInsertId()

	pagoID, err := repo.InsertarPagoDevolucion(t.Context(), b.Escritor(), dominio.Pago{
		DevolucionID:  &devID,
		TurnoID:       turno2,
		Medio:         "EFECTIVO",
		MontoCentavos: -300_000,
		Estado:        "APROBADO",
		AutorizadoPor: &usuario,
		CreatedAt:     t2,
	})
	if err != nil || pagoID <= 0 {
		t.Fatalf("InsertarPagoDevolucion = %d, %v", pagoID, err)
	}

	if _, err := repo.InsertarMovimientoCC(t.Context(), b.Escritor(), dominio.MovimientoCC{
		ClienteID:     cliID,
		VentaID:       &ventaID,
		TurnoID:       &turno2,
		UsuarioID:     usuario,
		Tipo:          dominio.MovAjuste,
		MontoCentavos: -400_000,
		Nota:          ptr("Devolución mixta"),
		FechaHora:     t2,
		CreatedAt:     t2,
	}); err != nil {
		t.Fatal(err)
	}

	// RN-22: Turno 2 refleja -$3.000; Turno 1 no cambia.
	esp1, err := repo.EfectivoEsperadoTurno(t.Context(), b.Lector(), turno1)
	if err != nil {
		t.Fatal(err)
	}
	if esp1.DevolucionesEfectivoCentavos != 0 || esp1.EsperadoEfectivoCentavos != 2_600_000 {
		t.Fatalf("turno 1 alterado = %+v", esp1)
	}
	esp2, err := repo.EfectivoEsperadoTurno(t.Context(), b.Lector(), turno2)
	if err != nil {
		t.Fatal(err)
	}
	if esp2.DevolucionesEfectivoCentavos != -300_000 || esp2.EsperadoEfectivoCentavos != 1_700_000 {
		t.Fatalf("turno 2 RN-22 = %+v; quiero devoluciones=-300000 esperado=1700000", esp2)
	}

	// Saldo del cliente baja a 0.
	cli, err := repo.ObtenerClientePorID(t.Context(), b.Lector(), cliID)
	if err != nil {
		t.Fatal(err)
	}
	if cli.SaldoCentavos != 0 {
		t.Fatalf("saldo CC = %d; quiero 0", cli.SaldoCentavos)
	}

	// Disponible por medio: EFECTIVO $3.000, FIADO $0.
	disp, err := repo.DisponiblePorMedioDeVenta(t.Context(), b.Lector(), ventaID)
	if err != nil {
		t.Fatal(err)
	}
	if disp["EFECTIVO"] != 300_000 || disp["FIADO"] != 0 {
		t.Fatalf("DisponiblePorMedioDeVenta = %+v; quiero EFECTIVO=300000, FIADO=0", disp)
	}
}

// RF-86, 7.2 (T-PC4-07): plazo_dias ida y vuelta, sin CambiarPlazo no cambia y movimientos para antigüedad
// ordenados por fecha_hora, id.
//
// Contrato asumido: Repositorio.MovimientosParaAntiguedad(ctx, q, ids []int64) (map[int64][]dominio.MovimientoCC, error),
// de más viejo a más nuevo (fecha_hora ASC, id ASC), solo con los ids pedidos.
func TestRepositorio_PlazoYMovimientosAntiguedad(t *testing.T) {
	b, usuario, caja := abrirBase(t)
	repo := sqlite.NuevoRepositorio(b)
	t0 := time.Date(2026, 12, 2, 0, 30, 0, 0, time.UTC)
	// CARGO y PAGO exigen turno (CHECK de movimiento_cc).
	turnoMov, err := repo.InsertarTurno(t.Context(), b.Escritor(), usuario, caja, dominio.Turno{
		Estado: dominio.EstadoAbierto, FondoFijoCentavos: 0, Apertura: t0,
	})
	if err != nil {
		t.Fatal(err)
	}

	sinPlazo, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{Nombre: "General"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	conPlazo, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{
		Nombre: "Propio", PlazoDias: ptr(45), CambiarPlazo: true,
	}, t0)
	if err != nil {
		t.Fatal(err)
	}
	otro, err := repo.InsertarCliente(t.Context(), b.Escritor(), dominio.DatosCliente{Nombre: "Otro"}, t0)
	if err != nil {
		t.Fatal(err)
	}

	plazo := func(id int64) *int {
		t.Helper()
		c, err := repo.ObtenerClientePorID(t.Context(), b.Lector(), id)
		if err != nil {
			t.Fatal(err)
		}
		return c.PlazoDias
	}
	if p := plazo(sinPlazo); p != nil {
		t.Errorf("plazo sin plazo = %d; quiero nil", *p)
	}
	if p := plazo(conPlazo); p == nil || *p != 45 {
		t.Errorf("plazo propio = %v; quiero 45", p)
	}

	// Sin CambiarPlazo, actualizar otros datos no toca plazo_dias.
	if err := repo.ActualizarCliente(t.Context(), b.Escritor(), conPlazo, dominio.DatosCliente{Nombre: "Propio 2"}, t0); err != nil {
		t.Fatal(err)
	}
	if p := plazo(conPlazo); p == nil || *p != 45 {
		t.Errorf("plazo tras actualizar sin CambiarPlazo = %v; quiero 45", p)
	}
	// Con CambiarPlazo y nil vuelve al general; con valor lo fija.
	if err := repo.ActualizarCliente(t.Context(), b.Escritor(), conPlazo, dominio.DatosCliente{Nombre: "Propio 2", CambiarPlazo: true}, t0); err != nil {
		t.Fatal(err)
	}
	if p := plazo(conPlazo); p != nil {
		t.Errorf("plazo tras CambiarPlazo con nil = %d; quiero nil", *p)
	}
	if err := repo.ActualizarCliente(t.Context(), b.Escritor(), conPlazo, dominio.DatosCliente{Nombre: "Propio 2", PlazoDias: ptr(90), CambiarPlazo: true}, t0); err != nil {
		t.Fatal(err)
	}
	if p := plazo(conPlazo); p == nil || *p != 90 {
		t.Errorf("plazo tras fijar 90 = %v; quiero 90", p)
	}
	// Las listas también lo traen.
	lista, err := repo.ListarClientes(t.Context(), b.Lector(), false, "Propio")
	if err != nil || len(lista) != 1 || lista[0].PlazoDias == nil || *lista[0].PlazoDias != 90 {
		t.Errorf("ListarClientes = %+v, %v; quiero plazo 90", lista, err)
	}

	// Movimientos: insertados fuera de orden, con empate de fecha_hora.
	ins := func(cli int64, tipo dominio.TipoMovimientoCC, monto int64, f time.Time) int64 {
		t.Helper()
		id, err := repo.InsertarMovimientoCC(t.Context(), b.Escritor(), dominio.MovimientoCC{
			ClienteID: cli, TurnoID: &turnoMov, UsuarioID: usuario, Tipo: tipo, MontoCentavos: dinero.Centavos(monto), FechaHora: f, CreatedAt: t0,
		})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	reciente := ins(conPlazo, dominio.MovCargo, 300_000, t0)
	viejoB := ins(conPlazo, dominio.MovCargo, 100_000, t0.Add(-72*time.Hour))
	viejoA := ins(conPlazo, dominio.MovSaldoInicial, 200_000, t0.Add(-72*time.Hour))
	pago := ins(conPlazo, dominio.MovPago, -50_000, t0.Add(time.Hour))
	delOtro := ins(otro, dominio.MovCargo, 70_000, t0)

	mapa, err := repo.MovimientosParaAntiguedad(t.Context(), b.Lector(), []int64{conPlazo, sinPlazo})
	if err != nil {
		t.Fatalf("MovimientosParaAntiguedad: %v", err)
	}
	if _, hay := mapa[otro]; hay {
		t.Errorf("el mapa trae un cliente no pedido (%d, mov %d)", otro, delOtro)
	}
	var ids []int64
	for _, m := range mapa[conPlazo] {
		ids = append(ids, m.ID)
	}
	want := []int64{viejoB, viejoA, reciente, pago}
	if len(ids) != len(want) {
		t.Fatalf("ids = %v; quiero %v", ids, want)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("ids = %v; quiero %v (fecha_hora ASC, id ASC)", ids, want)
		}
	}
	if len(mapa[sinPlazo]) != 0 {
		t.Errorf("movimientos del cliente sin movimientos = %v; quiero vacío", mapa[sinPlazo])
	}
	if got, err := repo.MovimientosParaAntiguedad(t.Context(), b.Lector(), nil); err != nil || len(got) != 0 {
		t.Errorf("sin ids = %v, %v; quiero vacío", got, err)
	}
}
