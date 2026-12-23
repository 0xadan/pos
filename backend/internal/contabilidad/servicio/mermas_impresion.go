package servicio

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
)

// Mermas impresas a pedido (RF-51): sin outbox ni pulso de cajón.

// FilaImpresa es un renglón ya formateado.
type FilaImpresa struct{ Rotulo, Detalle, Valor string }

// MermasImpresas es el informe de mermas del período.
type MermasImpresas struct {
	Desde, Hasta, Impreso time.Time
	Resumen, Filas        []FilaImpresa
}

// ImpresoraMermas imprime el informe de mermas.
type ImpresoraMermas interface {
	ImprimirMermas(ctx context.Context, d MermasImpresas) error
}

// ConImpresoraMermas conecta la impresora.
func (s *Servicio) ConImpresoraMermas(i ImpresoraMermas) { s.impMermas = i }

// UnidadMerma es "kg" o "u.".
func UnidadMerma(pesable bool) string {
	if pesable {
		return "kg"
	}
	return "u."
}

// ImprimirMermas imprime las bajas del período con lo perdido al costo.
func (s *Servicio) ImprimirMermas(ctx context.Context, desde, hasta string) error {
	lista, res, err := s.ListarMermas(ctx, desde, hasta)
	if err != nil {
		return err
	}
	if s.impMermas == nil {
		return dominio.ErrImpresionMermas
	}
	zona := reloj.ZonaAR()
	d := MermasImpresas{Impreso: s.reloj.Ahora(), Resumen: []FilaImpresa{
		{Rotulo: "Perdido al costo", Valor: dinero.FormatearImpreso(res.CostoTotal)},
		{Rotulo: "De eso, uso del local", Valor: dinero.FormatearImpreso(res.CostoConsumo)},
	}}
	if d.Desde, err = time.ParseInLocation(time.DateOnly, res.Desde, zona); err != nil {
		return err
	}
	if d.Hasta, err = time.ParseInLocation(time.DateOnly, res.Hasta, zona); err != nil {
		return err
	}
	for _, m := range lista {
		c, err := m.Costo()
		if err != nil {
			return err
		}
		d.Filas = append(d.Filas, FilaImpresa{
			Rotulo:  m.FechaHora.In(zona).Format("02/01") + " " + m.Producto,
			Detalle: strings.TrimSpace(dinero.FormatearCantidadCSV(m.Cantidad) + " " + UnidadMerma(m.Pesable) + " " + m.Motivo),
			Valor:   dinero.FormatearImpreso(c),
		})
	}
	if err := s.impMermas.ImprimirMermas(ctx, d); err != nil {
		slog.Warn("mermas: falló la impresión", "error", err)
		return dominio.ErrImpresionMermas
	}
	return nil
}
