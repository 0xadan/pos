// RF-06, RF-21 (ABM clientes, SALDO_INICIAL sin turno, cobro CC en efectivo y cobro
// de venta EFECTIVO/FIADO como PAGO del turno), RF-05 (offline), RF-20 (turno abierto),
// RF-40 (sin redondeo), RF-46 / RN-21 (sin filas extra en log_auditoria), RF-71 (límite,
// lista semanal de deudores >= 7 días), RN-22 (efectivo esperado), CP-29, CP-34, CP-43,
// @PC-1 HU-07, RNF-03, RNF-10 (fiado_enabled), RNF-12 (enteros en centavos), RNF-14,
// RNF-15 (UTC y días BA): pruebas de integración del servicio de clientes y cuenta
// corriente con SQLite temporal y reloj falso. Plan T-PC1-15 y T-PC1-16.
//
// Contrato que asumen estas pruebas (backend/internal/contabilidad/servicio + dominio):
//
//	dominio:
//		type ResultadoCobroCC struct {
//			Cliente                  Cliente
//			Movimiento               MovimientoCC
//			Pago                     Pago
//			EfectivoRecibidoCentavos dinero.Centavos
//			SaldoAnteriorCentavos    dinero.Centavos
//			SaldoActualCentavos      dinero.Centavos
//		}
//
//	servicio:
//		func NuevoConFlags(b *db.Base, repo Repositorio, ventas VentasRecientes, r reloj.Reloj,
//			aud *auditoria.Servicio, cfg flags.MasUsados, fiadoEnabled bool) (*Servicio, error)
//		func (s *Servicio) CrearCliente(ctx context.Context, d dominio.DatosCliente) (dominio.Cliente, error)
//		func (s *Servicio) ObtenerCliente(ctx context.Context, id int64) (dominio.Cliente, error)
//		func (s *Servicio) ListarClientes(ctx context.Context, incluirBajas bool, texto string) ([]dominio.Cliente, error)
//		func (s *Servicio) ActualizarCliente(ctx context.Context, id int64, d dominio.DatosCliente) (dominio.Cliente, error)
//		func (s *Servicio) DarDeBajaCliente(ctx context.Context, id int64) error
//		func (s *Servicio) ReactivarCliente(ctx context.Context, id int64) error
//		func (s *Servicio) MovimientosCliente(ctx context.Context, id int64) (dominio.Cliente, []dominio.MovimientoCC, error)
//		func (s *Servicio) ListarDeudores(ctx context.Context, minDias int, orden string) ([]dominio.Deudor, error)
//		func (s *Servicio) CobrarCuentaCorriente(ctx context.Context, clienteID int64, p dominio.PedidoCobroCC) (dominio.ResultadoCobroCC, error)
//		func (s *Servicio) RegistrarCobroVentaEnTx(ctx context.Context, tx db.Ejecutor, p dominio.PedidoCobroVentaTx) (dominio.ResultadoCobroVenta, error) // T-PC1-16
//		func (s *Servicio) EfectivoEsperadoTurnoAbierto(ctx context.Context) (dominio.EfectivoEsperadoTurno, error)
//		func (s *Servicio) ResumenClienteEn(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.Cliente, bool, error)
package servicio_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/falso"
	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

func ptr[T any](v T) *T { return &v }

func centPtr(v int64) *dinero.Centavos {
	c := dinero.Centavos(v)
	return &c
}

func armarClientes(t *testing.T, modo modoDueno, fiadoEnabled bool) *entorno {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(apertura)
	aud := auditoria.NuevoServicio(r, b, servicio.Acciones()...)
	e := &entorno{t: t, base: b, reloj: r, ventas: falso.NuevoVentas()}
	e.svc, err = servicio.NuevoConFlags(b, sqlite.NuevoRepositorio(b), e.ventas, r, aud, porDefecto, fiadoEnabled)
	if err != nil {
		t.Fatalf("NuevoConFlags: %v", err)
	}
	if err := b.Lector().QueryRowContext(t.Context(),
		"SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&e.caja); err != nil {
		t.Fatal(err)
	}
	if modo != sinDueno {
		u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		e.dueno = u.ID
	}
	if modo == duenoConPIN {
		e.exec("UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", e.dueno)
	}
	return e
}

// RF-21, RF-05, RF-71, RNF-03, RNF-12, RNF-14, RNF-15: ABM de clientes sin
// turno abierto, SALDO_INICIAL atómico en la misma transacción, baja impedida
// con saldo != 0, deudores con filtro min_dias = 7 y ResumenClienteEn.
func TestServicioClientes_ABMSaldoInicialYBaja(t *testing.T) {
	e := armarClientes(t, duenoConPIN, true)

	// Sin turno abierto: alta con SALDO_INICIAL de $15.000 y límite $20.000 funciona.
	juan, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{
		Nombre:               "Juan Pérez",
		Telefono:             ptr("11 5555-1234"),
		DocNro:               ptr("30111222"),
		LimiteCentavos:       2_000_000,
		SaldoInicialCentavos: 1_500_000,
	})
	if err != nil {
		t.Fatalf("CrearCliente Juan: %v", err)
	}
	if juan.SaldoCentavos != 1_500_000 || juan.EstadoDeuda != dominio.EstadoDentroLimite || !juan.Activo {
		t.Errorf("juan = %+v", juan)
	}
	if n := e.contar("SELECT count(*) FROM movimiento_cc WHERE cliente_id = ? AND tipo = 'SALDO_INICIAL' AND turno_id IS NULL AND monto_centavos = 1500000", juan.ID); n != 1 {
		t.Errorf("SALDO_INICIAL sin turno = %d filas; quiero 1", n)
	}

	// Alta con saldo inicial $0 no crea fila en movimiento_cc.
	carlos, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{
		Nombre:               "Carlos Cero",
		LimiteCentavos:       1_000_000,
		SaldoInicialCentavos: 0,
	})
	if err != nil {
		t.Fatalf("CrearCliente Carlos: %v", err)
	}
	if n := e.contar("SELECT count(*) FROM movimiento_cc WHERE cliente_id = ?", carlos.ID); n != 0 {
		t.Errorf("movimientos de Carlos con saldo 0 = %d; quiero 0", n)
	}

	// Baja bloqueada si saldo != 0.
	if err := e.svc.DarDeBajaCliente(conCaja(t), juan.ID); !errors.Is(err, dominio.ErrClienteConSaldo) {
		t.Fatalf("DarDeBaja con saldo = %v; quiero ErrClienteConSaldo", err)
	}

	// Baja y reactivación con saldo $0 OK.
	if err := e.svc.DarDeBajaCliente(conCaja(t), carlos.ID); err != nil {
		t.Fatalf("DarDeBaja Carlos: %v", err)
	}
	if err := e.svc.ReactivarCliente(conCaja(t), carlos.ID); err != nil {
		t.Fatalf("Reactivar Carlos: %v", err)
	}

	// Editar datos sin alterar saldo ni movimientos.
	editado, err := e.svc.ActualizarCliente(conCaja(t), juan.ID, dominio.DatosCliente{
		Nombre:         "Juan A. Pérez",
		Telefono:       ptr("11 5555-9999"),
		DocNro:         ptr("30111222"),
		LimiteCentavos: 1_500_000, // borde saldo == límite -> limite_superado
	})
	if err != nil {
		t.Fatalf("ActualizarCliente: %v", err)
	}
	if editado.SaldoCentavos != 1_500_000 || editado.EstadoDeuda != dominio.EstadoLimiteSuperado {
		t.Errorf("editado = %+v; quiero saldo=1500000 y limite_superado", editado)
	}

	// Sembrar otros dos deudores en distintas fechas BA para probar min_dias = 7.
	// apertura = 2026-12-02T00:30:00Z = 2026-12-01 21:30 BA (día 0 para Juan).
	e.reloj.Avanzar(7 * 24 * time.Hour) // 2026-12-08 21:30 BA (Juan tiene 7 días)
	pedro, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{
		Nombre:               "Pedro Reciente",
		SaldoInicialCentavos: 2_500_000,
	})
	if err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(24 * time.Hour) // 2026-12-09 21:30 BA: Juan = 8 días, Pedro = 1 día

	todosDeudores, err := e.svc.ListarDeudores(conCaja(t), 0, "")
	if err != nil {
		t.Fatalf("ListarDeudores(0): %v", err)
	}
	if len(todosDeudores) != 2 || todosDeudores[0].Cliente.ID != pedro.ID || todosDeudores[1].Cliente.ID != juan.ID {
		t.Fatalf("deudores(0) = %+v; quiero [Pedro $25.000, Juan $15.000]", todosDeudores)
	}
	if todosDeudores[0].DiasDeuda != 1 || todosDeudores[1].DiasDeuda != 8 {
		t.Errorf("días deuda = [%d, %d]; quiero [1, 8]", todosDeudores[0].DiasDeuda, todosDeudores[1].DiasDeuda)
	}

	semanal, err := e.svc.ListarDeudores(conCaja(t), 7, "")
	if err != nil {
		t.Fatalf("ListarDeudores(7): %v", err)
	}
	if len(semanal) != 1 || semanal[0].Cliente.ID != juan.ID || semanal[0].DiasDeuda != 8 {
		t.Errorf("deudores(>=7) = %+v; quiero solo Juan", semanal)
	}

	// ResumenClienteEn en transacción de lectura externa (para pos).
	if err := e.base.EnLectura(t.Context(), func(q db.Ejecutor) error {
		cli, activo, err := e.svc.ResumenClienteEn(t.Context(), q, juan.ID)
		if err != nil || !activo || cli.SaldoCentavos != 1_500_000 {
			t.Errorf("ResumenClienteEn(Juan) = %+v, activo=%v, err=%v", cli, activo, err)
		}
		if _, _, err := e.svc.ResumenClienteEn(t.Context(), q, 999_999); !errors.Is(err, dominio.ErrClienteNoExiste) {
			t.Errorf("ResumenClienteEn(inexistente) = %v; quiero ErrClienteNoExiste", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	// Sin Dueño con PIN: crear cliente con saldo inicial falla con ErrFaltaDueno.
	eSinDueno := armarClientes(t, duenoSinPIN, true)
	if _, err := eSinDueno.svc.CrearCliente(conCaja(t), dominio.DatosCliente{
		Nombre:               "Sin Dueño",
		SaldoInicialCentavos: 100_000,
	}); !errors.Is(err, dominio.ErrFaltaDueno) {
		t.Errorf("sin Dueño con PIN = %v; quiero ErrFaltaDueno", err)
	}
}

// RF-21, RF-20, RF-46, RN-21, RN-22, CP-29, @PC-1 HU-07, RNF-10, RNF-12:
// $20.000 fondo + $10.000 CC (recibido $20.000 -> vuelto $10.000) deja saldo
// $5.000, esperado $30.000 y sin auditoría extra; rechazos sin turno, sin
// deuda, abono > deuda, cliente inactivo y fiado_enabled=false.
func TestServicioClientes_CobroCC_EfectivoRN22YRechazos(t *testing.T) {
	e := nuevaCajaDe(t, armarClientes(t, duenoConPIN, true))

	juan, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{
		Nombre:               "Juan Pérez",
		Telefono:             ptr("11 5555-1234"),
		LimiteCentavos:       2_000_000,
		SaldoInicialCentavos: 1_500_000,
	})
	if err != nil {
		t.Fatal(err)
	}
	sinDeuda, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Al Día"})
	if err != nil {
		t.Fatal(err)
	}
	inactivo, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Inactivo"})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.svc.DarDeBajaCliente(conCaja(t), inactivo.ID); err != nil {
		t.Fatal(err)
	}

	// Sin turno abierto -> ErrSinTurno en cobro y efectivo esperado.
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), juan.ID, dominio.PedidoCobroCC{MontoCentavos: 1_000_000}); !errors.Is(err, dominio.ErrSinTurno) {
		t.Fatalf("cobrar sin turno = %v; quiero ErrSinTurno", err)
	}
	if _, err := e.svc.EfectivoEsperadoTurnoAbierto(conCaja(t)); !errors.Is(err, dominio.ErrSinTurno) {
		t.Fatalf("efectivo esperado sin turno = %v; quiero ErrSinTurno", err)
	}

	// Abrir turno con $20.000.
	tu := e.abrir(2_000_000)
	e.reloj.Avanzar(5 * time.Minute)

	// Cobro Alt+W de $10.000 con $20.000 recibidos -> vuelto $10.000, saldo $5.000.
	res, err := e.svc.CobrarCuentaCorriente(conCaja(t), juan.ID, dominio.PedidoCobroCC{
		MontoCentavos:            1_000_000,
		EfectivoRecibidoCentavos: centPtr(2_000_000),
		Nota:                     ptr("Abono parcial HU-07"),
	})
	if err != nil {
		t.Fatalf("CobrarCuentaCorriente: %v", err)
	}
	if res.SaldoAnteriorCentavos != 1_500_000 || res.SaldoActualCentavos != 500_000 ||
		res.EfectivoRecibidoCentavos != 2_000_000 ||
		res.Cliente.SaldoCentavos != 500_000 || res.Cliente.EstadoDeuda != dominio.EstadoDentroLimite {
		t.Errorf("res cliente/saldos = %+v", res)
	}
	if res.Movimiento.Tipo != dominio.MovPago || res.Movimiento.MontoCentavos != -1_000_000 ||
		res.Movimiento.TurnoID == nil || *res.Movimiento.TurnoID != tu.ID {
		t.Errorf("movimiento = %+v", res.Movimiento)
	}
	if res.Pago.Medio != "EFECTIVO" || res.Pago.MontoCentavos != 1_000_000 ||
		res.Pago.VueltoCentavos != 1_000_000 || res.Pago.Estado != "APROBADO" ||
		res.Pago.TurnoID != tu.ID || res.Pago.MovimientoCCID == nil || *res.Pago.MovimientoCCID != res.Movimiento.ID {
		t.Errorf("pago = %+v", res.Pago)
	}

	// RN-22: $20.000 fondo + $10.000 CC = $30.000 esperado.
	esp, err := e.svc.EfectivoEsperadoTurnoAbierto(conCaja(t))
	if err != nil {
		t.Fatalf("EfectivoEsperadoTurnoAbierto: %v", err)
	}
	if esp.TurnoID != tu.ID || esp.FondoFijoCentavos != 2_000_000 ||
		esp.CobrosCCEfectivoCentavos != 1_000_000 || esp.EsperadoEfectivoCentavos != 3_000_000 {
		t.Errorf("esperado RN-22 = %+v; quiero esperado=3000000", esp)
	}

	// Rechazos de dominio en cobro CC.
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), sinDeuda.ID, dominio.PedidoCobroCC{MontoCentavos: 10_000}); !errors.Is(err, dominio.ErrSinDeuda) {
		t.Errorf("sin deuda = %v; quiero ErrSinDeuda", err)
	}
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), juan.ID, dominio.PedidoCobroCC{MontoCentavos: 600_000}); !errors.Is(err, dominio.ErrAbonoSuperaDeuda) {
		t.Errorf("abono > deuda = %v; quiero ErrAbonoSuperaDeuda", err)
	}
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), inactivo.ID, dominio.PedidoCobroCC{MontoCentavos: 10_000}); !errors.Is(err, dominio.ErrClienteInactivo) {
		t.Errorf("cliente inactivo = %v; quiero ErrClienteInactivo", err)
	}
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), 999_999, dominio.PedidoCobroCC{MontoCentavos: 10_000}); !errors.Is(err, dominio.ErrClienteNoExiste) {
		t.Errorf("cliente inexistente = %v; quiero ErrClienteNoExiste", err)
	}
	if _, err := e.svc.CobrarCuentaCorriente(conCaja(t), juan.ID, dominio.PedidoCobroCC{
		MontoCentavos: 100_000, EfectivoRecibidoCentavos: centPtr(50_000),
	}); err == nil {
		t.Error("efectivo_recibido < monto debió fallar")
	}

	// RN-21: ninguna fila extra en log_auditoria (solo TURNO_ABIERTO).
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion <> 'TURNO_ABIERTO'"); n != 0 {
		t.Errorf("log_auditoria tiene %d filas inesperadas", n)
	}

	// Con el fiado apagado los clientes se cargan, editan y dan de baja; solo se bloquea fiar (RF-21).
	eOff := armarClientes(t, duenoConPIN, false)
	eOff.abrir(2_000_000)
	cliOff, err := eOff.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Para la factura"})
	if err != nil {
		t.Fatalf("CrearCliente con fiado_enabled=false = %v", err)
	}
	if _, err := eOff.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Con deuda", SaldoInicialCentavos: 100}); !errors.Is(err, dominio.ErrFiadoDeshabilitado) {
		t.Errorf("saldo inicial con fiado_enabled=false = %v; quiero ErrFiadoDeshabilitado", err)
	}
	if _, err := eOff.svc.CobrarCuentaCorriente(conCaja(t), cliOff.ID, dominio.PedidoCobroCC{MontoCentavos: 10_000}); !errors.Is(err, dominio.ErrSinDeuda) {
		t.Errorf("CobrarCC sin deuda = %v; quiero ErrSinDeuda", err)
	}
	if err := eOff.svc.DarDeBajaCliente(conCaja(t), cliOff.ID); err != nil {
		t.Errorf("DarDeBaja con fiado_enabled=false = %v", err)
	}
	if err := eOff.svc.ReactivarCliente(conCaja(t), cliOff.ID); err != nil {
		t.Errorf("Reactivar con fiado_enabled=false = %v", err)
	}
}

// RF-06, RF-21, RF-40, RF-71, RN-21, RN-22, CP-29, CP-34, CP-43, @PC-1 HU-07,
// RNF-08, RNF-10, RNF-12, RNF-14, Sec. 7.2 (T-PC1-16): RegistrarCobroVentaEnTx
// dentro de la transacción de pos (EFECTIVO, FIADO, mixto, borde == límite,
// sobre límite sin/con autorizante, fiado_enabled=false, cliente inactivo/inexistente
// y cero redondeo).
func TestServicioClientes_RegistrarCobroVentaEnTx(t *testing.T) {
	e := armarClientes(t, duenoConPIN, true)
	tu := e.abrir(2_000_000)

	juan, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{
		Nombre:               "Juan Pérez",
		LimiteCentavos:       2_000_000, // $20.000
		SaldoInicialCentavos: 1_500_000, // $15.000
	})
	if err != nil {
		t.Fatal(err)
	}
	inactivo, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Inactivo"})
	if err != nil {
		t.Fatal(err)
	}
	if err := e.svc.DarDeBajaCliente(conCaja(t), inactivo.ID); err != nil {
		t.Fatal(err)
	}

	sembrarVenta := func(ent *entorno, turnoID, num int64, cliID *int64, total int64) int64 {
		t.Helper()
		fStr := db.Fecha(ent.reloj.Ahora())
		var cArg any
		if cliID != nil {
			cArg = *cliID
		}
		return ent.exec(`INSERT INTO venta
			(numero_ticket, turno_id, usuario_id, dispositivo_id, cliente_id, fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, 0, ?, 'Confirmada', 0, ?)`,
			num, turnoID, ent.dueno, ent.caja, cArg, fStr, total, total, fStr)
	}

	// 1) EFECTIVO puro: $4.950 recibido $5.000 -> vuelto $50, sin movimiento_cc.
	v1 := sembrarVenta(e, tu.ID, 1, nil, 495_000)
	var res1 dominio.ResultadoCobroVenta
	err = e.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error {
		var err error
		res1, err = e.svc.RegistrarCobroVentaEnTx(conCaja(t), tx, dominio.PedidoCobroVentaTx{
			VentaID: v1, TurnoID: tu.ID, UsuarioID: e.dueno, TotalFinalCentavos: 495_000,
			Tramos: []dominio.TramoPagoVenta{
				{Medio: "EFECTIVO", MontoCentavos: 495_000, EfectivoRecibidoCentavos: centPtr(500_000)},
			},
		})
		return err
	})
	if err != nil {
		t.Fatalf("RegistrarCobroVentaEnTx EFECTIVO: %v", err)
	}
	if res1.VueltoCentavos != 5_000 || res1.EfectivoRecibidoCentavos != 500_000 || res1.MontoFiadoCentavos != 0 ||
		len(res1.Pagos) != 1 || res1.Pagos[0].Medio != "EFECTIVO" || res1.Pagos[0].MontoCentavos != 495_000 ||
		res1.Pagos[0].VueltoCentavos != 5_000 || res1.MovimientoCC != nil || res1.SuperoLimite {
		t.Errorf("res1 = %+v", res1)
	}

	// 2) FIADO CP-29 ($3.000 sobre $15.000 -> saldo $18.000, CARGO positivo facturado=0).
	v2 := sembrarVenta(e, tu.ID, 2, &juan.ID, 300_000)
	var res2 dominio.ResultadoCobroVenta
	err = e.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error {
		var err error
		res2, err = e.svc.RegistrarCobroVentaEnTx(conCaja(t), tx, dominio.PedidoCobroVentaTx{
			VentaID: v2, TurnoID: tu.ID, UsuarioID: e.dueno, ClienteID: &juan.ID, TotalFinalCentavos: 300_000,
			Tramos: []dominio.TramoPagoVenta{{Medio: "FIADO", MontoCentavos: 300_000}},
		})
		return err
	})
	if err != nil {
		t.Fatalf("RegistrarCobroVentaEnTx FIADO CP-29: %v", err)
	}
	if res2.MovimientoCC == nil || res2.MovimientoCC.Tipo != dominio.MovCargo ||
		res2.MovimientoCC.MontoCentavos != 300_000 || res2.MovimientoCC.Facturado ||
		res2.Cliente == nil || res2.Cliente.SaldoCentavos != 1_800_000 ||
		len(res2.Pagos) != 1 || res2.Pagos[0].Medio != "FIADO" || res2.Pagos[0].VueltoCentavos != 0 ||
		res2.Pagos[0].AutorizadoPor != nil || res2.SuperoLimite {
		t.Errorf("res2 CP-29 = %+v", res2)
	}

	// 3) CP-34 ($18.000 + $5.000 > $20.000): sin AutorizadoPor -> ErrAutorizacionRequerida sin insertar filas.
	v3 := sembrarVenta(e, tu.ID, 3, &juan.ID, 500_000)
	pagosAntes := e.contar("SELECT count(*) FROM pago")
	movsAntes := e.contar("SELECT count(*) FROM movimiento_cc")
	err = e.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error {
		_, err := e.svc.RegistrarCobroVentaEnTx(conCaja(t), tx, dominio.PedidoCobroVentaTx{
			VentaID: v3, TurnoID: tu.ID, UsuarioID: e.dueno, ClienteID: &juan.ID, TotalFinalCentavos: 500_000,
			Tramos: []dominio.TramoPagoVenta{{Medio: "FIADO", MontoCentavos: 500_000}},
		})
		return err
	})
	if !errors.Is(err, dominio.ErrAutorizacionRequerida) {
		t.Fatalf("CP-34 sin autorizante = %v; quiero ErrAutorizacionRequerida", err)
	}
	if e.contar("SELECT count(*) FROM pago") != pagosAntes || e.contar("SELECT count(*) FROM movimiento_cc") != movsAntes {
		t.Error("CP-34 sin autorizante insertó filas indebidas")
	}

	// Mixto EFECTIVO + FIADO en borde exacto: saldo $18.000 + fiado $2.000 == límite $20.000 -> OK sin AutorizadoPor!
	// Además prueba CP-43: $1.130 efectivo (recibido $2.000 -> vuelto $870) + $2.000 fiado = $3.130 exacto sin redondeo.
	v4 := sembrarVenta(e, tu.ID, 4, &juan.ID, 313_000)
	var res4 dominio.ResultadoCobroVenta
	err = e.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error {
		var err error
		res4, err = e.svc.RegistrarCobroVentaEnTx(conCaja(t), tx, dominio.PedidoCobroVentaTx{
			VentaID: v4, TurnoID: tu.ID, UsuarioID: e.dueno, ClienteID: &juan.ID, TotalFinalCentavos: 313_000,
			Tramos: []dominio.TramoPagoVenta{
				{Medio: "EFECTIVO", MontoCentavos: 113_000, EfectivoRecibidoCentavos: centPtr(200_000)},
				{Medio: "FIADO", MontoCentavos: 200_000},
			},
		})
		return err
	})
	if err != nil {
		t.Fatalf("mixto borde == limite: %v", err)
	}
	if res4.VueltoCentavos != 87_000 || res4.Cliente.SaldoCentavos != 2_000_000 ||
		res4.Cliente.EstadoDeuda != dominio.EstadoLimiteSuperado || res4.SuperoLimite || len(res4.Pagos) != 2 {
		t.Errorf("res4 mixto = %+v", res4)
	}

	// CP-34 con AutorizadoPor: ahora Juan debe $20.000 (en el tope), nueva compra fiada de $5.000 con AutorizadoPor -> guarda autorizado_por.
	v5 := sembrarVenta(e, tu.ID, 5, &juan.ID, 500_000)
	var res5 dominio.ResultadoCobroVenta
	err = e.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error {
		var err error
		res5, err = e.svc.RegistrarCobroVentaEnTx(conCaja(t), tx, dominio.PedidoCobroVentaTx{
			VentaID: v5, TurnoID: tu.ID, UsuarioID: e.dueno, ClienteID: &juan.ID, TotalFinalCentavos: 500_000,
			Tramos:        []dominio.TramoPagoVenta{{Medio: "FIADO", MontoCentavos: 500_000}},
			AutorizadoPor: &e.dueno,
		})
		return err
	})
	if err != nil {
		t.Fatalf("CP-34 con autorizante: %v", err)
	}
	if !res5.SuperoLimite || res5.Cliente.SaldoCentavos != 2_500_000 ||
		len(res5.Pagos) != 1 || res5.Pagos[0].AutorizadoPor == nil || *res5.Pagos[0].AutorizadoPor != e.dueno {
		t.Errorf("res5 CP-34 = %+v", res5)
	}

	// Rechazos por cliente inactivo e inexistente.
	v6 := sembrarVenta(e, tu.ID, 6, &inactivo.ID, 100_000)
	if err := e.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error {
		_, err := e.svc.RegistrarCobroVentaEnTx(conCaja(t), tx, dominio.PedidoCobroVentaTx{
			VentaID: v6, TurnoID: tu.ID, UsuarioID: e.dueno, ClienteID: &inactivo.ID, TotalFinalCentavos: 100_000,
			Tramos: []dominio.TramoPagoVenta{{Medio: "FIADO", MontoCentavos: 100_000}},
		})
		return err
	}); !errors.Is(err, dominio.ErrClienteInactivo) {
		t.Errorf("cliente inactivo = %v; quiero ErrClienteInactivo", err)
	}

	noExiste := int64(999_999)
	if err := e.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error {
		_, err := e.svc.RegistrarCobroVentaEnTx(conCaja(t), tx, dominio.PedidoCobroVentaTx{
			VentaID: v6, TurnoID: tu.ID, UsuarioID: e.dueno, ClienteID: &noExiste, TotalFinalCentavos: 100_000,
			Tramos: []dominio.TramoPagoVenta{{Medio: "FIADO", MontoCentavos: 100_000}},
		})
		return err
	}); !errors.Is(err, dominio.ErrClienteNoExiste) {
		t.Errorf("cliente inexistente = %v; quiero ErrClienteNoExiste", err)
	}

	// fiado_enabled = false: EFECTIVO sigue funcionando, FIADO falla con ErrFiadoDeshabilitado.
	eOff := armarClientes(t, duenoConPIN, false)
	tuOff := eOff.abrir(2_000_000)
	fStr := db.Fecha(eOff.reloj.Ahora())
	cliOffID := eOff.exec(`INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at) VALUES ('Cli', 2000000, 1, ?, ?)`, fStr, fStr)
	vOffEf := sembrarVenta(eOff, tuOff.ID, 1, nil, 113_000)
	if err := eOff.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error {
		_, err := eOff.svc.RegistrarCobroVentaEnTx(conCaja(t), tx, dominio.PedidoCobroVentaTx{
			VentaID: vOffEf, TurnoID: tuOff.ID, UsuarioID: eOff.dueno, TotalFinalCentavos: 113_000,
			Tramos: []dominio.TramoPagoVenta{{Medio: "EFECTIVO", MontoCentavos: 113_000, EfectivoRecibidoCentavos: centPtr(113_000)}},
		})
		return err
	}); err != nil {
		t.Errorf("EFECTIVO con fiado_enabled=false falló: %v", err)
	}
	vOffFi := sembrarVenta(eOff, tuOff.ID, 2, &cliOffID, 100_000)
	if err := eOff.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error {
		_, err := eOff.svc.RegistrarCobroVentaEnTx(conCaja(t), tx, dominio.PedidoCobroVentaTx{
			VentaID: vOffFi, TurnoID: tuOff.ID, UsuarioID: eOff.dueno, ClienteID: &cliOffID, TotalFinalCentavos: 100_000,
			Tramos: []dominio.TramoPagoVenta{{Medio: "FIADO", MontoCentavos: 100_000}},
		})
		return err
	}); !errors.Is(err, dominio.ErrFiadoDeshabilitado) {
		t.Errorf("FIADO con fiado_enabled=false = %v; quiero ErrFiadoDeshabilitado", err)
	}
}

// repoSinDeudas simula una inconsistencia: el cliente debe pero no hay deudas imputables.
type repoSinDeudas struct{ *sqlite.Repositorio }

func (repoSinDeudas) DeudasConSaldo(context.Context, db.Ejecutor, int64) ([]dominio.DeudaCC, error) {
	return nil, nil
}

// RF-86: ErrAbonoSinDeuda no sale crudo (500): se informa como datos inválidos.
func TestServicioClientes_AbonoSinDeudaEsDatosInvalidos(t *testing.T) {
	e := armarClientes(t, duenoConPIN, true)
	cli, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Juan", SaldoInicialCentavos: 100_000})
	if err != nil {
		t.Fatal(err)
	}
	e.abrir(0)
	svc, err := servicio.NuevoConFlags(e.base, repoSinDeudas{sqlite.NuevoRepositorio(e.base)}, e.ventas, e.reloj,
		auditoria.NuevoServicio(e.reloj, e.base, servicio.Acciones()...), porDefecto, true)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.CobrarCuentaCorriente(conCaja(t), cli.ID, dominio.PedidoCobroCC{MontoCentavos: 50_000})
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos || errors.Is(err, dominio.ErrAbonoSinDeuda) {
		t.Fatalf("err = %v; quiero DatosInvalidos", err)
	}
}

// RF-21 ADR 0097: el saldo a favor se consume con el próximo fiado; lo ya facturado queda marcado y lo demás no.
func TestSaldoAFavor_SeUsaEnElProximoFiado(t *testing.T) {
	for nombre, facturado := range map[string]bool{"sobrante sin factura": false, "sobrante facturado": true} {
		t.Run(nombre, func(t *testing.T) {
			e := nuevaCajaDe(t, armarClientes(t, duenoConPIN, true))
			cli, err := e.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Juan", SaldoInicialCentavos: 100_000})
			if err != nil {
				t.Fatal(err)
			}
			tu := e.abrir(0)
			res, err := e.svc.CobrarCuentaCorriente(conCaja(t), cli.ID, dominio.PedidoCobroCC{MontoCentavos: 150_000, AFavor: true})
			if err != nil || res.SaldoActualCentavos != -50_000 {
				t.Fatalf("cobro = %d, %v; quiero -50000", res.SaldoActualCentavos, err)
			}
			if facturado { // como si el sobrante hubiera salido en una factura
				if _, err := e.base.Escritor().Exec(`DROP TRIGGER cobro_cc_excedente_sin_update`); err != nil {
					t.Fatal(err)
				}
				if _, err := e.base.Escritor().Exec(`UPDATE cobro_cc_excedente SET facturado = 1`); err != nil {
					t.Fatal(err)
				}
			}
			f := db.Fecha(e.reloj.Ahora())
			v := e.exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, cliente_id, fecha_hora,
				total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
				VALUES (1, ?, ?, ?, ?, ?, 50000, 0, 50000, 'Confirmada', 0, ?)`, tu.ID, e.dueno, e.caja, cli.ID, f, f)
			if err := e.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error {
				_, err := e.svc.RegistrarCobroVentaEnTx(conCaja(t), tx, dominio.PedidoCobroVentaTx{VentaID: v, TurnoID: tu.ID, UsuarioID: e.dueno,
					ClienteID: &cli.ID, TotalFinalCentavos: 50_000, AutorizadoPor: &e.dueno,
					Tramos: []dominio.TramoPagoVenta{{Medio: "FIADO", MontoCentavos: 50_000}}})
				return err
			}); err != nil {
				t.Fatal(err)
			}
			var imputado, facturable, marcado int
			if err := e.base.Lector().QueryRow(`SELECT coalesce(sum(i.monto_centavos), 0), coalesce(sum(i.monto_centavos * i.facturable), 0), max(m.facturado)
				FROM imputacion_cc i JOIN movimiento_cc m ON m.id = i.cargo_movimiento_id WHERE m.tipo = 'CARGO'`).Scan(&imputado, &facturable, &marcado); err != nil {
				t.Fatal(err)
			}
			quiero := 0
			if facturado {
				quiero = 50_000
			}
			if imputado != 50_000 || facturable != quiero || (marcado == 1) != facturado {
				t.Errorf("imputado %d, facturable %d, marcado %d", imputado, facturable, marcado)
			}
		})
	}
}
