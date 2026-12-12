// T-PC3-04 tanda 2: migración 0020_imputacion_cc.sql (propuesta 0029). RF-10 RN-01 RF-86 RN-04 CP-47 @PC-3 HU-08.
// imputacion_cc es de solo agregado y controla sumas, signos y tipos; el comprobante C (pago_id NULL) es único
// por venta pero las Notas de Crédito (tipo 13, también con pago_id NULL) no se ven afectadas.
// Estas pruebas fallan hoy por tabla o índice inexistente (la migración 0020 todavía no está).
package migrations_test

import (
	"strings"
	"testing"

	"pos/backend/internal/shared/db"
)

type fixtureImp struct {
	t       *testing.T
	b       *db.Base
	usuario int64
	turno   int64
	cliente int64
}

func nuevoFixtureImp(t *testing.T) *fixtureImp {
	t.Helper()
	b := abrir(t)
	usuario := nuevoUsuario(t, b)
	caja := cajaPC(t, b)
	turno := nuevoTurno(t, b, usuario, caja, 0, ahora)
	return &fixtureImp{t: t, b: b, usuario: usuario, turno: turno, cliente: nuevoClienteSQL(t, b, "Juan Pérez", nil, nil, 0)}
}

func (f *fixtureImp) mov(tipo string, monto int64) int64 {
	f.t.Helper()
	return nuevoMovCC(f.t, f.b, f.cliente, nil, &f.turno, f.usuario, tipo, monto)
}

func (f *fixtureImp) imputar(abono, deuda, monto int64, facturable int) error {
	f.t.Helper()
	return exec(f.t, f.b, `INSERT INTO imputacion_cc (abono_movimiento_id, cargo_movimiento_id, monto_centavos, facturable, created_at)
		VALUES (?, ?, ?, ?, ?)`, abono, deuda, monto, facturable, ahora)
}

func (f *fixtureImp) debeImputar(abono, deuda, monto int64, facturable int) {
	f.t.Helper()
	if err := f.imputar(abono, deuda, monto, facturable); err != nil {
		f.t.Fatalf("imputar(%d→%d, %d, %d): %v", abono, deuda, monto, facturable, err)
	}
}

func (f *fixtureImp) debeFallar(err error, motivo string) {
	f.t.Helper()
	if err == nil {
		f.t.Fatalf("%s: quiero error y anduvo", motivo)
	}
	if strings.Contains(err.Error(), "no such table") {
		f.t.Fatalf("%s: falla por tabla inexistente (falta 0020), no por la regla: %v", motivo, err)
	}
}

// RN-01: una imputación válida entra; el abono es PAGO (−) y la deuda CARGO (+).
func TestMigracion0020_AltaValida(t *testing.T) {
	f := nuevoFixtureImp(t)
	cargo, pago := f.mov("CARGO", 800_000), f.mov("PAGO", -500_000)
	f.debeImputar(pago, cargo, 500_000, 1)
	if n := contar(t, f.b, `SELECT count(*) FROM imputacion_cc WHERE monto_centavos = 500000 AND facturable = 1`); n != 1 {
		t.Fatalf("imputaciones = %d; quiero 1", n)
	}
}

// RN-21 (registros de solo agregado): sin UPDATE, DELETE ni REPLACE, y UNIQUE(abono, cargo).
func TestMigracion0020_SoloAgregado(t *testing.T) {
	f := nuevoFixtureImp(t)
	cargo, pago := f.mov("CARGO", 800_000), f.mov("PAGO", -500_000)
	f.debeImputar(pago, cargo, 300_000, 1)
	f.debeFallar(exec(t, f.b, `UPDATE imputacion_cc SET monto_centavos = 400000`), "UPDATE")
	f.debeFallar(exec(t, f.b, `UPDATE imputacion_cc SET facturable = 0`), "UPDATE de facturable")
	f.debeFallar(exec(t, f.b, `DELETE FROM imputacion_cc`), "DELETE")
	f.debeFallar(exec(t, f.b, `INSERT OR REPLACE INTO imputacion_cc (abono_movimiento_id, cargo_movimiento_id, monto_centavos, facturable, created_at)
		VALUES (?, ?, 100000, 1, ?)`, pago, cargo, ahora), "REPLACE sobre el mismo par")
	f.debeFallar(f.imputar(pago, cargo, 100_000, 1), "mismo par abono-cargo dos veces")
	if n := contar(t, f.b, `SELECT count(*) FROM imputacion_cc WHERE monto_centavos = 300000`); n != 1 {
		t.Fatalf("la fila original cambió: %d", n)
	}
}

// RF-86: Σ por deuda <= monto de la deuda y Σ por abono <= |monto del abono|; el monto es > 0.
func TestMigracion0020_Sumas(t *testing.T) {
	f := nuevoFixtureImp(t)
	cargo := f.mov("CARGO", 800_000)
	pago1, pago2 := f.mov("PAGO", -500_000), f.mov("PAGO", -500_000)
	f.debeImputar(pago1, cargo, 500_000, 1)
	f.debeFallar(f.imputar(pago2, cargo, 300_001, 1), "Σ por deuda 800.001 > 800.000")
	f.debeImputar(pago2, cargo, 300_000, 1)

	otro := f.mov("CARGO", 900_000)
	f.debeFallar(f.imputar(pago1, otro, 1, 1), "Σ por abono 500.001 > 500.000")
	f.debeFallar(f.imputar(pago2, otro, 0, 0), "monto 0")
	f.debeFallar(f.imputar(pago2, otro, -1, 0), "monto negativo")
	f.debeImputar(pago2, otro, 200_000, 0)
}

// RF-86: abono < 0 y deuda > 0, del mismo cliente.
func TestMigracion0020_SignosYCliente(t *testing.T) {
	f := nuevoFixtureImp(t)
	cargo, pago := f.mov("CARGO", 800_000), f.mov("PAGO", -500_000)
	f.debeFallar(f.imputar(cargo, pago, 100_000, 0), "abono y deuda invertidos")
	f.debeFallar(f.imputar(cargo, cargo, 100_000, 0), "deuda como abono")
	ajusteMas := f.mov("AJUSTE", 100_000)
	f.debeFallar(f.imputar(ajusteMas, cargo, 100_000, 0), "abono con monto positivo")

	ajena := nuevoClienteSQL(t, f.b, "Ana Gómez", nil, nil, 0)
	cargoAjeno := nuevoMovCC(t, f.b, ajena, nil, &f.turno, f.usuario, "CARGO", 700_000)
	f.debeFallar(f.imputar(pago, cargoAjeno, 100_000, 0), "abono de un cliente sobre la deuda de otro")
}

// RN-01: facturable = 1 solo con abono PAGO sobre deuda CARGO; SALDO_INICIAL y AJUSTE entran con 0.
func TestMigracion0020_FacturableSoloPagoSobreCargo(t *testing.T) {
	f := nuevoFixtureImp(t)
	cargo, pago := f.mov("CARGO", 800_000), f.mov("PAGO", -500_000)
	saldo := nuevoMovCC(t, f.b, f.cliente, nil, nil, f.usuario, "SALDO_INICIAL", 200_000)
	ajusteMas := f.mov("AJUSTE", 100_000)
	ajusteMenos := f.mov("AJUSTE", -100_000)

	f.debeFallar(f.imputar(pago, saldo, 100_000, 1), "facturable sobre SALDO_INICIAL")
	f.debeFallar(f.imputar(pago, ajusteMas, 100_000, 1), "facturable sobre AJUSTE")
	f.debeFallar(f.imputar(ajusteMenos, cargo, 100_000, 1), "facturable con abono AJUSTE")
	f.debeImputar(pago, saldo, 100_000, 0)
	f.debeImputar(pago, ajusteMas, 100_000, 0)
	f.debeImputar(ajusteMenos, cargo, 100_000, 0)
	f.debeFallar(f.imputar(pago, cargo, 2, 2), "facturable fuera de 0/1")
}

// Fixture del comprobante: reusa el de 0019 (ventas, pagos, CUIT).
// RN-04: un comprobante C (tipo 11, pago_id NULL, cobro_recibido_id NULL) por venta, no descartado.
func TestMigracion0020_UnComprobanteCPorVenta(t *testing.T) {
	f := nuevoFixtureCF(t)
	primera := f.debeInsertar(m{"pago_id": nil, "monto_centavos": 700_000})
	if _, err := f.insertar(m{"pago_id": nil, "monto_centavos": 700_000}); err == nil {
		t.Fatal("segundo comprobante C de la misma venta: quiero error (índice único de 0020)")
	}
	// Otra venta sí; un comprobante por pago en la misma venta convive con la C.
	f.debeInsertar(m{"pago_id": nil, "venta_id": f.ventas[1], "monto_centavos": 700_000})
	f.debeInsertar(m{"monto_centavos": 1_300_000})
	// Descartada la primera, se puede crear otra (como el índice de pago de 0019).
	f.debeActualizar(primera, m{"estado": "RechazadaARCA"})
	f.debeActualizar(primera, m{"estado": "Descartado"})
	f.debeInsertar(m{"pago_id": nil, "monto_centavos": 700_000})
}

// T-PC3-07 (NC): una NC (tipo 13) y dos NC parciales con venta_id y pago_id NULL sobre la misma venta con C
// se insertan sin error: el índice único tiene que filtrar por tipo 11.
func TestMigracion0020_PermiteNC(t *testing.T) {
	f := nuevoFixtureCF(t)
	c := f.debeInsertar(m{"pago_id": nil, "monto_centavos": 700_000})
	f.facturar(c, 1) // 0025: la NC cuelga de una factura con CAE
	for _, monto := range []int64{200_000, 150_000, 100_000} {
		f.debeInsertar(m{"pago_id": nil, "tipo_cbte": 13, "cbte_asociado_id": c, "monto_centavos": monto})
	}
	if n := contar(t, f.b, `SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13 AND venta_id = ? AND pago_id IS NULL`, f.ventas[0]); n != 3 {
		t.Fatalf("NC = %d; quiero 3", n)
	}
	// El índice de 0020 solo existe si la migración está: la C ya inserta, pero la segunda C tiene que fallar.
	if _, err := f.insertar(m{"pago_id": nil, "monto_centavos": 1}); err == nil {
		t.Fatal("con NC presentes, una segunda C de la venta tiene que seguir fallando")
	}
}
