package main

// T-NUE-67 (ADR 0087): lo que une la guía del primer uso con el catálogo y con los avisos de «Hoy».

import (
	"context"

	catalogodom "pos/backend/internal/catalogo/dominio"
	catalogo "pos/backend/internal/catalogo/servicio"
	contadom "pos/backend/internal/contabilidad/dominio"
	contabilidad "pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/configuracion"
	"pos/backend/internal/shared/db"
)

var textoPasoPendiente = map[string]string{
	"local":     "Te falta cargar los datos de tu local.",
	"cobros":    "Todavía no sumaste ningún cobro además del efectivo.",
	"usuarios":  "Todavía no cargaste cajeros.",
	"productos": "Todavía no cargaste tus productos.",
}

func conectarPrimerUso(cfg *configuracion.Servicio, cat *catalogo.Servicio, cont *contabilidad.Servicio) {
	cat.AlImportarStarPOS(func(ctx context.Context, tx db.Ejecutor, t catalogodom.TotalesImportacion) error {
		return configuracion.AnotarStarPOS(ctx, tx, configuracion.ResultadoStarPOS{
			Importados: t.Importados, ParaRevisar: t.Duplicados + t.Errores + t.Advertencias})
	})
	cont.ConAvisosExtra(avisosPrimerUso(cfg))
}

// avisosPrimerUso avisa en «Hoy» cada paso saltado que sigue sin hacer.
func avisosPrimerUso(cfg *configuracion.Servicio) contabilidad.FuenteAvisos {
	return func(ctx context.Context) ([]contadom.Aviso, error) {
		pasos, err := cfg.PasosPendientes(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]contadom.Aviso, 0, len(pasos))
		for _, p := range pasos {
			out = append(out, contadom.Aviso{Codigo: contadom.CodigoPrimerUsoPendiente, Nivel: contadom.NivelAdvertencia,
				Texto: textoPasoPendiente[p], Datos: map[string]any{"paso": p}})
		}
		return out, nil
	}
}
