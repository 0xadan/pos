package main

// T-NUE-68 (RF-07, RF-75): el aviso de una cuenta de Mercado Pago que dejó de responder a su token.

import (
	"context"

	contadom "pos/backend/internal/contabilidad/dominio"
	contabilidad "pos/backend/internal/contabilidad/servicio"
	pagos "pos/backend/internal/pagos/servicio"
)

func avisosCuentasMP(svc *pagos.Servicio) contabilidad.FuenteAvisos {
	return func(ctx context.Context) ([]contadom.Aviso, error) {
		cuentas, err := svc.CuentasMPParaRevisar(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]contadom.Aviso, 0, len(cuentas))
		for _, c := range cuentas {
			out = append(out, contadom.Aviso{Codigo: contadom.CodigoCuentaMPRevisar, Nivel: contadom.NivelGrave,
				Texto: "Mercado Pago no reconoce la clave de «" + c.Nombre + "». Revisala en Cuentas de cobro.",
				Datos: map[string]any{"cuenta_id": c.ID, "cuenta": c.Nombre}})
		}
		return out, nil
	}
}
