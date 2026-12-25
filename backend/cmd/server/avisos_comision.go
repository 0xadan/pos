package main

import (
	"context"
	"fmt"

	contadom "pos/backend/internal/contabilidad/dominio"
	contabilidad "pos/backend/internal/contabilidad/servicio"
	ofdom "pos/backend/internal/ofertas/dominio"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagos "pos/backend/internal/pagos/servicio"
)

// avisosComision avisa en «Hoy» qué comisión de Mercado Pago se alejó de la cargada, o no está cargada (RN-26, RF-75).
func avisosComision(svc *pagos.Servicio) contabilidad.FuenteAvisos {
	return func(ctx context.Context) ([]contadom.Aviso, error) {
		l, err := svc.ComisionesParaRevisar(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]contadom.Aviso, 0, len(l))
		for _, c := range l {
			out = append(out, avisoComision(c))
		}
		return out, nil
	}
}

func avisoComision(c pagosdominio.ComparacionComision) contadom.Aviso {
	medio := "QR"
	switch {
	case c.Medio == pagosdominio.MedioComisionTransferencia:
		medio = "transferencia"
	case c.Medio == pagosdominio.MedioComisionTarjeta && c.Cuotas != nil:
		medio = fmt.Sprintf("tarjeta en %d cuotas", *c.Cuotas)
	case c.Medio == pagosdominio.MedioComisionTarjeta:
		medio = "tarjeta en 1 pago"
	}
	cargada := "no tenés cargada la comisión"
	datos := map[string]any{"cuenta_id": c.CuentaCobroID, "cuenta": c.CuentaNombre, "medio": c.Medio, "cuotas": c.Cuotas,
		"promedio_pb": int64(c.PromedioPB), "cargada_pb": nil}
	if c.CargadaPB != nil {
		cargada = "tenés cargado " + ofdom.FormatearPorcentaje(*c.CargadaPB)
		datos["cargada_pb"] = int64(*c.CargadaPB)
	}
	return contadom.Aviso{Codigo: contadom.CodigoComisionDistinta, Nivel: contadom.NivelAdvertencia, Datos: datos,
		Texto: fmt.Sprintf("En %s te cobran %s y %s. Cuenta %s.", medio, ofdom.FormatearPorcentaje(c.PromedioPB), cargada, c.CuentaNombre)}
}
