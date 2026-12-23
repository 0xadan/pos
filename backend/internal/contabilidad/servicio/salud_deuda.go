package servicio

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"pos/backend/internal/contabilidad/dominio"
)

// AvisosPantalla son los avisos de salud más lo que solo se mira en «Hoy»: la deuda vencida (RF-86). El Cierre Z usa
// Avisos.
func (s *Servicio) AvisosPantalla(ctx context.Context) ([]dominio.Aviso, error) {
	out, err := s.Avisos(ctx)
	if err != nil {
		return nil, err
	}
	deudores, err := s.ListarDeudores(ctx, 0, "")
	if err != nil {
		omitida("deuda vencida", err)
		return out, ctx.Err()
	}
	n := 0
	for _, d := range deudores {
		if d.Cliente.Antiguedad.VencidoCentavos > 0 {
			n++
		}
	}
	if n == 0 {
		return out, nil
	}
	texto := fmt.Sprintf("%d clientes con la deuda vencida.", n)
	if n == 1 {
		texto = "1 cliente con la deuda vencida."
	}
	out = append(out, dominio.Aviso{Codigo: dominio.CodigoDeudaVencida, Nivel: dominio.NivelAdvertencia, Texto: texto,
		Datos: map[string]any{"cantidad": n}})
	slices.SortStableFunc(out, func(a, b dominio.Aviso) int {
		if ga, gb := a.Nivel == dominio.NivelGrave, b.Nivel == dominio.NivelGrave; ga != gb {
			if ga {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Codigo, b.Codigo)
	})
	return out, nil
}
