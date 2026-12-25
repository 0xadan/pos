package main

import (
	"context"

	contadom "pos/backend/internal/contabilidad/dominio"
	contabilidad "pos/backend/internal/contabilidad/servicio"
	fiscalservicio "pos/backend/internal/fiscal/servicio"
)

// avisosTopeSinCargar avisa en «Hoy» qué CUIT no tiene tope o no tiene lo facturado afuera: sin eso la alerta del
// 80 % y el 95 % (RN-02) no sale, o sale tarde.
func avisosTopeSinCargar(svc *fiscalservicio.Servicio) contabilidad.FuenteAvisos {
	return func(ctx context.Context) ([]contadom.Aviso, error) {
		faltan, err := svc.FaltantesTope(ctx)
		if err != nil {
			return nil, err
		}
		var out []contadom.Aviso
		for _, f := range faltan {
			datos := map[string]any{"cuit": f.CUIT}
			if f.FaltaTope {
				out = append(out, contadom.Aviso{Codigo: contadom.CodigoTopeSinCargar, Nivel: contadom.NivelAdvertencia,
					Texto: "A " + f.RazonSocial + " le falta el tope anual.", Datos: datos})
			}
			if f.FaltaAfuera {
				out = append(out, contadom.Aviso{Codigo: contadom.CodigoAfueraSinCargar, Nivel: contadom.NivelAdvertencia,
					Texto: "Falta cargar lo que " + f.RazonSocial + " facturó afuera en los últimos 12 meses.", Datos: datos})
			}
		}
		return out, nil
	}
}
