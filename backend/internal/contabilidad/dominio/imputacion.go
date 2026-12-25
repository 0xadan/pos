package dominio

import (
	"errors"
	"slices"

	"pos/backend/internal/shared/dinero"
)

// Imputación FIFO de abonos a deudas (RN-01, RF-86, propuesta 0029).

// DeudaCC es un movimiento con monto > 0 (CARGO, SALDO_INICIAL, AJUSTE+), en orden fecha_hora, id.
type DeudaCC struct {
	MovimientoID               int64
	Tipo                       TipoMovimientoCC
	MontoCentavos              dinero.Centavos
	ImputadoCentavos           dinero.Centavos // ya imputado por abonos anteriores (facturables o no)
	ImputadoFacturableCentavos dinero.Centavos // parte facturable de lo anterior
	Facturado                  bool            // movimiento_cc.facturado
	// RefacturableCentavos: cargo facturado cuya «C» se anuló con Nota de Crédito; hasta este monto, un pago que se
	// factura vuelve a facturarlo (ADR 0109).
	RefacturableCentavos dinero.Centavos
	// Inicial: es la deuda inicial o una corrección que la subió (ADR 0120).
	Inicial bool
}

// AbonoCC es un abono nuevo (monto en positivo).
type AbonoCC struct {
	MovimientoID  int64
	MontoCentavos dinero.Centavos
	Digital       bool // Transferencia, QR o Tarjeta
}

// Imputacion es una fila de imputacion_cc.
type Imputacion struct {
	AbonoID       int64
	CargoID       int64
	MontoCentavos dinero.Centavos
	Facturable    bool
	// RefacturadoCentavos es la parte que se factura de un cargo cuya «C» se anuló (ADR 0109).
	RefacturadoCentavos dinero.Centavos
}

// ResultadoImputacion es lo que se guarda y lo que se factura.
type ResultadoImputacion struct {
	Imputaciones       []Imputacion
	FacturableCentavos dinero.Centavos
	CargosCubiertos    []int64 // cargos que pasan a facturado = 1
	// SobreFacturadoCentavos es lo que un abono que se factura (o ya se facturó) le paga a cargos que ya tienen factura.
	SobreFacturadoCentavos dinero.Centavos
}

// Sumar agrega otro reparto. Lo del mismo abono a la misma deuda y del mismo tipo se junta en una sola imputación.
func (r *ResultadoImputacion) Sumar(otro ResultadoImputacion) {
	for _, im := range otro.Imputaciones {
		i := slices.IndexFunc(r.Imputaciones, func(x Imputacion) bool {
			return x.AbonoID == im.AbonoID && x.CargoID == im.CargoID && x.Facturable == im.Facturable
		})
		if i < 0 {
			r.Imputaciones = append(r.Imputaciones, im)
			continue
		}
		r.Imputaciones[i].MontoCentavos += im.MontoCentavos
		r.Imputaciones[i].RefacturadoCentavos += im.RefacturadoCentavos
	}
	r.FacturableCentavos += otro.FacturableCentavos
	r.SobreFacturadoCentavos += otro.SobreFacturadoCentavos
	r.CargosCubiertos = append(r.CargosCubiertos, otro.CargosCubiertos...)
}

// ErrAbonoSinDeuda: el abono supera el saldo de las deudas.
var ErrAbonoSinDeuda = errors.New("el abono supera la deuda")

// ImputarFIFO reparte el abono sobre las deudas en el orden dado. Solo es facturable lo imputado a un CARGO con
// facturado = 0 por un abono digital; un cargo pasa a facturado cuando lo facturable imputado lo cubre entero.
func ImputarFIFO(deudas []DeudaCC, abono AbonoCC) (ResultadoImputacion, error) {
	var r ResultadoImputacion
	resto := abono.MontoCentavos
	if resto <= 0 {
		return r, errors.New("el abono tiene que ser mayor que cero")
	}
	for _, d := range deudas {
		if resto == 0 {
			break
		}
		libre := d.MontoCentavos - d.ImputadoCentavos
		if libre <= 0 {
			continue
		}
		toma := libre
		if resto < toma {
			toma = resto
		}
		fact := abono.Digital && d.Tipo == MovCargo && !d.Facturado
		var refact dinero.Centavos
		if abono.Digital && d.Tipo == MovCargo && d.Facturado {
			refact = max(min(toma, d.RefacturableCentavos), 0)
			r.FacturableCentavos += refact
			r.SobreFacturadoCentavos += toma - refact
		}
		r.Imputaciones = append(r.Imputaciones, Imputacion{AbonoID: abono.MovimientoID, CargoID: d.MovimientoID,
			MontoCentavos: toma, Facturable: fact, RefacturadoCentavos: refact})
		if fact {
			r.FacturableCentavos += toma
			if d.ImputadoFacturableCentavos+toma == d.MontoCentavos {
				r.CargosCubiertos = append(r.CargosCubiertos, d.MovimientoID)
			}
		}
		resto -= toma
	}
	if resto > 0 {
		return ResultadoImputacion{}, ErrAbonoSinDeuda
	}
	return r, nil
}
