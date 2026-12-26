package servicio

import (
	"context"
	"log/slog"
	"slices"
	"time"

	"pos/backend/internal/contabilidad/dominio"
)

// ListaDeudores es lo que se manda a imprimir (T-NUE-47, RF-71).
type ListaDeudores struct {
	Titulo   string
	Impreso  time.Time
	Deudores []dominio.Deudor
}

// ImpresoraDeudores imprime la lista a pedido, sin outbox ni reintento y sin pulso de cajón.
type ImpresoraDeudores interface {
	ImprimirDeudores(ctx context.Context, l ListaDeudores) error
}

// FijarImpresoraDeudores fija el adaptador de impresión.
func (s *Servicio) FijarImpresoraDeudores(i ImpresoraDeudores) { s.impDeudores = i }

// ImprimirDeudores imprime la lista con el filtro de la pantalla: "" o "todos", "vencidos" o "limite". La lectura
// termina antes de imprimir: la impresora nunca queda dentro de una transacción.
func (s *Servicio) ImprimirDeudores(ctx context.Context, filtro string) error {
	var titulo string
	var fuera func(dominio.Deudor) bool
	switch filtro {
	case "", "todos":
		titulo, fuera = "Todos", func(dominio.Deudor) bool { return false }
	case "vencidos":
		titulo, fuera = "Vencidos", func(d dominio.Deudor) bool { return d.Cliente.Antiguedad.VencidoCentavos <= 0 }
	case "limite":
		titulo, fuera = "Pasaron el límite", func(d dominio.Deudor) bool {
			return d.Cliente.LimiteCentavos <= 0 || d.Cliente.SaldoCentavos <= d.Cliente.LimiteCentavos
		}
	default:
		return dominio.DatosInvalidos("Ese filtro no existe.")
	}
	lista, err := s.ListarDeudores(ctx, 0, "antiguedad")
	if err != nil {
		return err
	}
	noSePudo := &dominio.Error{Codigo: "no_disponible", Mensaje: "No se pudo imprimir la lista. Revisá la impresora y probá de nuevo."}
	if s.impDeudores == nil {
		return noSePudo
	}
	l := ListaDeudores{Titulo: titulo, Impreso: s.reloj.Ahora().UTC(), Deudores: slices.DeleteFunc(lista, fuera)}
	if err := s.impDeudores.ImprimirDeudores(ctx, l); err != nil {
		slog.Warn("deudores: falló la impresión", "error", err)
		return noSePudo
	}
	return nil
}
