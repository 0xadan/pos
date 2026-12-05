// RF-21 (ABM clientes, SALDO_INICIAL sin turno, cobro CC en efectivo como PAGO
// del turno), RF-05 (offline), RF-20 (turno abierto), RF-46 / RN-21 (sin filas
// extra en log_auditoria), RF-71 (límite, lista semanal de deudores >= 7 días),
// RN-22 (efectivo esperado), CP-29, @PC-1 HU-07, RNF-03, RNF-10 (fiado_enabled),
// RNF-12 (enteros en centavos), RNF-14, RNF-15 (UTC y días BA): pruebas de
// integración del servicio de clientes y cuenta corriente con SQLite temporal y
// reloj falso. Plan T-PC1-15.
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
//		func (s *Servicio) ListarDeudores(ctx context.Context, minDias int) ([]dominio.Deudor, error)
//		func (s *Servicio) CobrarCuentaCorriente(ctx context.Context, clienteID int64, p dominio.PedidoCobroCC) (dominio.ResultadoCobroCC, error)
//		func (s *Servicio) EfectivoEsperadoTurnoAbierto(ctx context.Context) (dominio.EfectivoEsperadoTurno, error)
//		func (s *Servicio) ResumenClienteEn(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.Cliente, bool, error)
package servicio_test

import (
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

	todosDeudores, err := e.svc.ListarDeudores(conCaja(t), 0)
	if err != nil {
		t.Fatalf("ListarDeudores(0): %v", err)
	}
	if len(todosDeudores) != 2 || todosDeudores[0].Cliente.ID != pedro.ID || todosDeudores[1].Cliente.ID != juan.ID {
		t.Fatalf("deudores(0) = %+v; quiero [Pedro $25.000, Juan $15.000]", todosDeudores)
	}
	if todosDeudores[0].DiasDeuda != 1 || todosDeudores[1].DiasDeuda != 8 {
		t.Errorf("días deuda = [%d, %d]; quiero [1, 8]", todosDeudores[0].DiasDeuda, todosDeudores[1].DiasDeuda)
	}

	semanal, err := e.svc.ListarDeudores(conCaja(t), 7)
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
	e := armarClientes(t, duenoConPIN, true)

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

	// Feature flag fiado_enabled = false rechaza mutaciones y cobros CC con ErrFiadoDeshabilitado (no_disponible).
	eOff := armarClientes(t, duenoConPIN, false)
	eOff.abrir(2_000_000)
	if _, err := eOff.svc.CrearCliente(conCaja(t), dominio.DatosCliente{Nombre: "Bloqueado"}); !errors.Is(err, dominio.ErrFiadoDeshabilitado) {
		t.Errorf("CrearCliente con fiado_enabled=false = %v; quiero ErrFiadoDeshabilitado", err)
	}
	if err := eOff.svc.DarDeBajaCliente(conCaja(t), 1); !errors.Is(err, dominio.ErrFiadoDeshabilitado) {
		t.Errorf("DarDeBaja con fiado_enabled=false = %v; quiero ErrFiadoDeshabilitado", err)
	}
	if _, err := eOff.svc.CobrarCuentaCorriente(conCaja(t), 1, dominio.PedidoCobroCC{MontoCentavos: 10_000}); !errors.Is(err, dominio.ErrFiadoDeshabilitado) {
		t.Errorf("CobrarCC con fiado_enabled=false = %v; quiero ErrFiadoDeshabilitado", err)
	}
}
