// RF-10 RN-01 RF-86 CP-47 @PC-3 (T-PC3-04, tanda 1): imputación FIFO de abonos a deudas (propuesta 0029).
// Importes en centavos ($8.000 = 800.000). Solo se factura lo imputado a CARGOS con facturado = 0 y con abono digital.
package dominio_test

import (
	"reflect"
	"testing"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
)

func cargo(id, monto int64) dominio.DeudaCC {
	return dominio.DeudaCC{MovimientoID: id, Tipo: dominio.MovCargo, MontoCentavos: dominioCent(monto)}
}

func imputar(t *testing.T, deudas []dominio.DeudaCC, abono dominio.AbonoCC) dominio.ResultadoImputacion {
	t.Helper()
	r, err := dominio.ImputarFIFO(deudas, abono)
	if err != nil {
		t.Fatalf("ImputarFIFO: %v", err)
	}
	return r
}

func exigirImputaciones(t *testing.T, r dominio.ResultadoImputacion, quiero []dominio.Imputacion, facturable int64, cubiertos []int64) {
	t.Helper()
	if !reflect.DeepEqual(r.Imputaciones, quiero) {
		t.Errorf("imputaciones = %+v\nquiero         %+v", r.Imputaciones, quiero)
	}
	if int64(r.FacturableCentavos) != facturable {
		t.Errorf("facturable = %d; quiero %d", r.FacturableCentavos, facturable)
	}
	if len(r.CargosCubiertos) != len(cubiertos) || (len(cubiertos) > 0 && !reflect.DeepEqual(r.CargosCubiertos, cubiertos)) {
		t.Errorf("cargos cubiertos = %v; quiero %v", r.CargosCubiertos, cubiertos)
	}
}

// RN-01: cargos $8.000 + $3.000, abono QR $5.000 -> 1 imputación de $5.000 al primero, facturable; sigue sin cubrirse.
func TestImputarFIFO(t *testing.T) {
	deudas := []dominio.DeudaCC{cargo(1, 800_000), cargo(2, 300_000)}
	r := imputar(t, deudas, dominio.AbonoCC{MovimientoID: 10, MontoCentavos: 500_000, Digital: true})
	exigirImputaciones(t, r, []dominio.Imputacion{{AbonoID: 10, CargoID: 1, MontoCentavos: 500_000, Facturable: true}}, 500_000, nil)
}

// RN-01 (decisión del Dueño delegado): lo imputado a SALDO_INICIAL o AJUSTE no se factura.
func TestImputarFIFO_SaldoInicialYAjusteNoSonFacturables(t *testing.T) {
	deudas := []dominio.DeudaCC{
		{MovimientoID: 1, Tipo: dominio.MovSaldoInicial, MontoCentavos: 200_000},
		{MovimientoID: 2, Tipo: dominio.MovAjuste, MontoCentavos: 100_000},
		cargo(3, 800_000),
	}
	r := imputar(t, deudas, dominio.AbonoCC{MovimientoID: 10, MontoCentavos: 500_000, Digital: true})
	exigirImputaciones(t, r, []dominio.Imputacion{
		{AbonoID: 10, CargoID: 1, MontoCentavos: 200_000, Facturable: false},
		{AbonoID: 10, CargoID: 2, MontoCentavos: 100_000, Facturable: false},
		{AbonoID: 10, CargoID: 3, MontoCentavos: 200_000, Facturable: true},
	}, 200_000, nil)
}

// RN-01: un abono en efectivo se imputa pero nunca es facturable.
func TestImputarFIFO_AbonoEfectivoNoFactura(t *testing.T) {
	r := imputar(t, []dominio.DeudaCC{cargo(1, 800_000)}, dominio.AbonoCC{MovimientoID: 10, MontoCentavos: 500_000, Digital: false})
	exigirImputaciones(t, r, []dominio.Imputacion{{AbonoID: 10, CargoID: 1, MontoCentavos: 500_000, Facturable: false}}, 0, nil)
}

// RF-86 / dec. 2: cargo $8.000, QR $5.000 (sigue facturado = 0, restan $3.000); 2º QR $3.000 lo cubre:
// se imputan $3.000 facturables, el cargo pasa a facturado y en total se facturó $8.000 una sola vez.
func TestImputarFIFO_CargoPagadoEnParte(t *testing.T) {
	primero := imputar(t, []dominio.DeudaCC{cargo(1, 800_000)}, dominio.AbonoCC{MovimientoID: 10, MontoCentavos: 500_000, Digital: true})
	exigirImputaciones(t, primero, []dominio.Imputacion{{AbonoID: 10, CargoID: 1, MontoCentavos: 500_000, Facturable: true}}, 500_000, nil)

	deuda := cargo(1, 800_000)
	deuda.ImputadoCentavos, deuda.ImputadoFacturableCentavos = 500_000, 500_000
	segundo := imputar(t, []dominio.DeudaCC{deuda}, dominio.AbonoCC{MovimientoID: 11, MontoCentavos: 300_000, Digital: true})
	exigirImputaciones(t, segundo, []dominio.Imputacion{{AbonoID: 11, CargoID: 1, MontoCentavos: 300_000, Facturable: true}}, 300_000, []int64{1})
	if total := primero.FacturableCentavos + segundo.FacturableCentavos; total != 800_000 {
		t.Errorf("facturado en total = %d; quiero 800000 (una sola vez)", total)
	}
}

// Riesgo del plan: cargo $8.000 con $3.000 pagados en efectivo (imputado sin facturar) y QR $5.000:
// se factura $5.000 y el cargo NO pasa a facturado (los cobros facturados suman $5.000, no $8.000).
func TestImputarFIFO_CargoPagadoPrimeroEnEfectivo(t *testing.T) {
	deuda := cargo(1, 800_000)
	deuda.ImputadoCentavos = 300_000
	r := imputar(t, []dominio.DeudaCC{deuda}, dominio.AbonoCC{MovimientoID: 11, MontoCentavos: 500_000, Digital: true})
	exigirImputaciones(t, r, []dominio.Imputacion{{AbonoID: 11, CargoID: 1, MontoCentavos: 500_000, Facturable: true}}, 500_000, nil)
}

// CP-47: cargos $3.000 + $5.000, QR $5.000 -> factura $5.000; 1er cargo facturado, 2º con $2.000 imputados facturables.
func TestImputarFIFO_CP47(t *testing.T) {
	r := imputar(t, []dominio.DeudaCC{cargo(1, 300_000), cargo(2, 500_000)}, dominio.AbonoCC{MovimientoID: 10, MontoCentavos: 500_000, Digital: true})
	exigirImputaciones(t, r, []dominio.Imputacion{
		{AbonoID: 10, CargoID: 1, MontoCentavos: 300_000, Facturable: true},
		{AbonoID: 10, CargoID: 2, MontoCentavos: 200_000, Facturable: true},
	}, 500_000, []int64{1})
}

// Decisión 4: un cargo que nació facturado (fiado con C) no se factura de nuevo: imputación no facturable.
func TestImputarFIFO_CargoYaFacturado(t *testing.T) {
	deuda := cargo(1, 800_000)
	deuda.Facturado = true
	r := imputar(t, []dominio.DeudaCC{deuda}, dominio.AbonoCC{MovimientoID: 10, MontoCentavos: 500_000, Digital: true})
	exigirImputaciones(t, r, []dominio.Imputacion{{AbonoID: 10, CargoID: 1, MontoCentavos: 500_000, Facturable: false}}, 0, nil)
}

// RF-86: un abono mayor que la deuda no se imputa (la validación abono <= saldo ya existe, esto es la red).
func TestImputarFIFO_AbonoMayorQueLaDeuda(t *testing.T) {
	if r, err := dominio.ImputarFIFO([]dominio.DeudaCC{cargo(1, 300_000)}, dominio.AbonoCC{MovimientoID: 10, MontoCentavos: 300_001, Digital: true}); err == nil {
		t.Fatalf("abono de $3.000,01 sobre $3.000 = %+v; quiero error", r)
	}
}

func dominioCent(v int64) dinero.Centavos { return dinero.Centavos(v) }
