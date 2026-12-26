// Package manual implementa TerminalTarjeta de forma síncrona y sin red para
// cobros con tarjeta en modo Manual (RF-53, RF-77, RNF-08, PC-1).
package manual

import (
	"context"
	"strings"

	"pos/backend/internal/pagos/dominio"
)

// TerminalManual aprueba síncronamente los cobros con datos de cupón completos,
// sin comunicación externa ni esperas.
type TerminalManual struct{}

var _ dominio.TerminalTarjeta = (*TerminalManual)(nil)

// CobraSinIntento marca a la terminal Manual como apta para el cobro sin INTENTO_COBRO.
func (*TerminalManual) CobraSinIntento() {}

// NuevaTerminal devuelve una instancia de TerminalManual.
func NuevaTerminal() *TerminalManual {
	return &TerminalManual{}
}

// Cobrar valida los datos mínimos del cupón manual y aprueba en el acto.
func (*TerminalManual) Cobrar(ctx context.Context, p dominio.PedidoTerminalCobro) (dominio.RespuestaTerminal, error) {
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	if p.MontoCentavos <= 0 {
		return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("El monto del cobro con tarjeta tiene que ser mayor a cero.")
	}
	marca := strings.TrimSpace(p.MarcaTarjeta)
	if marca == "" {
		return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Ingresá la marca de la tarjeta.")
	}
	if p.Cuotas < 1 {
		return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Las cuotas tienen que ser al menos 1.")
	}
	// Van los dos o ninguno: si hacen falta lo decide la opción «Controlar lotes de tarjeta» (ADR 0132).
	lote, cupon := strings.TrimSpace(p.Lote), strings.TrimSpace(p.Cupon)
	if lote == "" && cupon != "" {
		return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Ingresá el número de lote.")
	}
	if cupon == "" && lote != "" {
		return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Ingresá el número de cupón.")
	}
	var ult4 *string
	if p.Ultimos4 != nil {
		limpio := strings.TrimSpace(*p.Ultimos4)
		if limpio != "" {
			if len(limpio) != 4 {
				return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Los últimos 4 dígitos de la tarjeta deben tener 4 números.")
			}
			for i := 0; i < 4; i++ {
				if limpio[i] < '0' || limpio[i] > '9' {
					return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Los últimos 4 dígitos de la tarjeta deben ser numéricos.")
				}
			}
			ult4 = &limpio
		}
	}
	return dominio.RespuestaTerminal{
		Estado:       dominio.TerminalAprobado,
		MarcaTarjeta: marca,
		Ultimos4:     ult4,
		Cuotas:       p.Cuotas,
		Lote:         lote,
		Cupon:        cupon,
	}, nil
}

// Consultar en modo Manual no consulta ninguna terminal externa.
func (*TerminalManual) Consultar(ctx context.Context, _ dominio.PedidoTerminalEstado) (dominio.RespuestaTerminal, error) {
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	return dominio.RespuestaTerminal{Estado: dominio.TerminalPendiente}, nil
}

// Cancelar en modo Manual confirma la cancelación local.
func (*TerminalManual) Cancelar(ctx context.Context, _ dominio.PedidoTerminalEstado) (dominio.RespuestaTerminal, error) {
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	return dominio.RespuestaTerminal{Estado: dominio.TerminalCancelado}, nil
}

// Devolver registra de forma síncrona el reintegro manual de tarjeta.
func (*TerminalManual) Devolver(ctx context.Context, p dominio.PedidoTerminalDevolucion) (dominio.RespuestaTerminal, error) {
	if err := ctx.Err(); err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	if p.MontoCentavos <= 0 {
		return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("El monto a devolver tiene que ser mayor a cero.")
	}
	return dominio.RespuestaTerminal{Estado: dominio.TerminalDevuelto}, nil
}
