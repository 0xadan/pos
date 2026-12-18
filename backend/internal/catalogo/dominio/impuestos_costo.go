package dominio

import (
	"errors"

	"pos/backend/internal/shared/dinero"
)

// Valores de IVA admitidos (puntos básicos) y valores por defecto de la
// preferencia de impuestos de un proveedor (RF-92, 7.2).
const (
	IVASinIVAPB    dinero.PuntosBasicos = 0
	IVAReducidoPB  dinero.PuntosBasicos = 1050
	IVAGeneralPB   dinero.PuntosBasicos = 2100
	maxOtrosImpPB  dinero.PuntosBasicos = 10_000
	msgIVAInvalido                      = "El IVA tiene que ser 21 %, 10,5 % o sin IVA."
	msgOtrosInval                       = "Los otros impuestos van de 0 a 100 %."
)

// PreferenciaImpuestos es lo que se recuerda de un proveedor para cargar sus
// costos: si el precio viene sin impuestos, y con qué IVA y otros impuestos.
type PreferenciaImpuestos struct {
	CostoSinImpuestos bool
	IVAPB             dinero.PuntosBasicos
	OtrosPB           dinero.PuntosBasicos
}

// PreferenciaPorDefecto es «Ya es el precio final», IVA 21 %, otros 0.
func PreferenciaPorDefecto() PreferenciaImpuestos {
	return PreferenciaImpuestos{IVAPB: IVAGeneralPB}
}

// ValidarIVA acepta solo 0, 10,5 % y 21 %.
func ValidarIVA(iva dinero.PuntosBasicos) error {
	switch iva {
	case IVASinIVAPB, IVAReducidoPB, IVAGeneralPB:
		return nil
	}
	return DatosInvalidos(msgIVAInvalido)
}

// ValidarOtrosImpuestos acepta de 0 a 100 %.
func ValidarOtrosImpuestos(otros dinero.PuntosBasicos) error {
	if otros < 0 || otros > maxOtrosImpPB {
		return DatosInvalidos(msgOtrosInval)
	}
	return nil
}

// ValidarPreferenciaImpuestos valida el IVA y los otros impuestos.
func ValidarPreferenciaImpuestos(p PreferenciaImpuestos) error {
	if err := ValidarIVA(p.IVAPB); err != nil {
		return err
	}
	return ValidarOtrosImpuestos(p.OtrosPB)
}

// CalcularCostoConImpuestos valida y calcula el costo final (RF-92); rechaza
// un final por encima de dinero.MaxImporteCentavos.
func CalcularCostoConImpuestos(neto dinero.Centavos, ivaPB, otrosPB dinero.PuntosBasicos) (dinero.DesgloseCosto, error) {
	if neto < 0 {
		return dinero.DesgloseCosto{}, DatosInvalidos("El costo no puede ser negativo.")
	}
	if err := ValidarIVA(ivaPB); err != nil {
		return dinero.DesgloseCosto{}, err
	}
	if err := ValidarOtrosImpuestos(otrosPB); err != nil {
		return dinero.DesgloseCosto{}, err
	}
	d, err := dinero.CostoConImpuestos(neto, ivaPB, otrosPB)
	if errors.Is(err, dinero.ErrDesborde) || (err == nil && d.Final > dinero.MaxImporteCentavos) {
		return dinero.DesgloseCosto{}, DatosInvalidos("El costo con impuestos es demasiado alto.")
	}
	if err != nil {
		return dinero.DesgloseCosto{}, DatosInvalidos("Los datos del costo no son válidos.")
	}
	return d, nil
}
