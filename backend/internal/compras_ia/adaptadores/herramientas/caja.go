package herramientas

import (
	"context"

	"pos/backend/internal/compras_ia/dominio"
	condominio "pos/backend/internal/contabilidad/dominio"
)

// Turnos es la lectura de contabilidad/servicio del turno de caja.
type Turnos interface {
	TurnoAbierto(ctx context.Context) (*condominio.Turno, error)
}

// cajaTurnoActual dice si hay turno abierto y desde cuándo. Nunca el fondo, el
// efectivo esperado ni el cajero: el arqueo es ciego (RN-22).
func cajaTurnoActual(d Dependencias) dominio.Herramienta {
	return nueva(dominio.HerrCajaTurnoActual,
		"Dice si hay un turno de caja abierto y desde qué hora.", nil,
		func(ctx context.Context, _ dominio.Argumentos) (dominio.Resultado, error) {
			t, err := d.Turnos.TurnoAbierto(ctx)
			if err != nil {
				return dominio.Resultado{}, err
			}
			if t == nil {
				return dominio.Resultado{Datos: map[string]any{"abierto": false}, Filas: 0}, nil
			}
			return dominio.Resultado{Datos: map[string]any{"abierto": true, "abierto_desde": fechaHora(t.Apertura)}, Filas: 1}, nil
		})
}
