package servicio

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
)

// AvisosPantalla son los avisos de salud más lo que no va en el Cierre Z: el turno sin cerrar, la hora de la PC
// sin confirmar, los lotes de tarjeta sin controlar (RN-22) y la deuda vencida (RF-86). El Cierre Z usa avisosDeSalud.
func (s *Servicio) AvisosPantalla(ctx context.Context) ([]dominio.Aviso, error) {
	out, err := s.Avisos(ctx)
	if err != nil {
		return nil, err
	}
	if t, err := s.repo.TurnoAbierto(ctx, s.base.Lector()); err != nil {
		omitida("turno", err)
	} else {
		if a := dominio.AvisoTurnoSinCerrar(t, s.reloj.Ahora()); a != nil {
			out = append(out, *a)
			ordenarAvisos(out)
		}
		if t != nil {
			if a, err := s.avisoHoraPosterior(ctx, s.base.Lector(), t.ID); err != nil {
				omitida("hora del turno", err)
			} else if a != nil {
				out = append(out, *a)
				ordenarAvisos(out)
			}
		}
	}
	if a, err := s.avisoReloj(ctx); err != nil {
		omitida("reloj", err)
	} else if a != nil {
		out = append(out, *a)
		ordenarAvisos(out)
	}
	if n, nombres, err := s.repo.BloqueosDePIN(ctx, s.base.Lector(), s.reloj.Ahora().Add(-dominio.HorasBloqueosPIN*time.Hour)); err != nil {
		omitida("bloqueos de PIN", err)
	} else if a := dominio.AvisoBloqueosPIN(n, nombres); a != nil {
		out = append(out, *a)
		ordenarAvisos(out)
	}
	if a, err := s.avisoLotes(ctx); err != nil {
		omitida("lotes de tarjeta", err)
	} else if a != nil {
		out = append(out, *a)
		ordenarAvisos(out)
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

// avisoHoraPosterior compara la hora de la PC con lo último anotado en el turno abierto (B-008, D7).
func (s *Servicio) avisoHoraPosterior(ctx context.Context, q db.Ejecutor, turnoID int64) (*dominio.Aviso, error) {
	ultimo, err := s.repo.UltimoRegistroTurno(ctx, q, turnoID)
	if err != nil {
		return nil, err
	}
	return dominio.AvisoHoraPosterior(s.reloj.Ahora(), ultimo), nil
}

// avisoReloj compara la hora de la PC con lo último registrado, salvo que ya esté confirmada por red.
func (s *Servicio) avisoReloj(ctx context.Context) (*dominio.Aviso, error) {
	if s.salud == nil || s.salud.reloj == nil {
		return nil, nil
	}
	confirmada, sabe := s.salud.reloj(ctx)
	if confirmada {
		return nil, nil
	}
	ultimo, err := s.repo.UltimoRegistro(ctx, s.base.Lector())
	if err != nil {
		return nil, err
	}
	return dominio.AvisoReloj(confirmada, sabe, s.reloj.Ahora(), ultimo), nil
}
