package dominio

import (
	"errors"

	"pos/backend/internal/shared/dinero"
)

// STUB de T-PC3-04 (F3, pruebas primero): imputación FIFO de abonos a deudas (RN-01, RF-86, propuesta 0029).

// DeudaCC es un movimiento con monto > 0 (CARGO, SALDO_INICIAL, AJUSTE+), en orden fecha_hora, id.
type DeudaCC struct {
	MovimientoID               int64
	Tipo                       TipoMovimientoCC
	MontoCentavos              dinero.Centavos
	ImputadoCentavos           dinero.Centavos // ya imputado por abonos anteriores (facturables o no)
	ImputadoFacturableCentavos dinero.Centavos // parte facturable de lo anterior
	Facturado                  bool            // movimiento_cc.facturado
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
}

// ResultadoImputacion es lo que se guarda y lo que se factura.
type ResultadoImputacion struct {
	Imputaciones       []Imputacion
	FacturableCentavos dinero.Centavos
	CargosCubiertos    []int64 // cargos que pasan a facturado = 1
}

// ErrAbonoSinDeuda: el abono supera el saldo de las deudas.
var ErrAbonoSinDeuda = errors.New("el abono supera la deuda")

// ImputarFIFO reparte el abono sobre las deudas en el orden dado.
func ImputarFIFO(deudas []DeudaCC, abono AbonoCC) (ResultadoImputacion, error) {
	return ResultadoImputacion{}, errors.New("no implementado")
}
