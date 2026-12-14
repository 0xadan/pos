package servicio

import (
	"context"
	"log/slog"
	"time"

	"pos/backend/internal/pos/dominio"
)

// InformeImpreso es lo que se manda a imprimir del informe de ventas (T-DIS-04).
// Desde y Hasta son los días locales pedidos (00:00 en Buenos Aires).
type InformeImpreso struct {
	Titulo       string
	Desde, Hasta time.Time
	Impreso      time.Time
	Informe      dominio.Informe
	Filas        []dominio.FilaVistaInforme
}

// ImpresoraInforme imprime el informe de ventas a pedido, sin outbox ni
// reintento y sin pulso de cajón (T-DIS-04, RF-64).
type ImpresoraInforme interface {
	ImprimirInformeVentas(ctx context.Context, d InformeImpreso) error
}

// FijarImpresoraInforme fija el adaptador de impresión del informe.
func (s *Servicio) FijarImpresoraInforme(i ImpresoraInforme) { s.impInforme = i }

// ImprimirInformeVentas arma el informe del período (como GET
// /api/informes/ventas) y lo imprime con la vista pedida. La lectura termina
// antes de imprimir: la impresora nunca queda dentro de una transacción.
// RF-64, T-DIS-04.
func (s *Servicio) ImprimirInformeVentas(ctx context.Context, desde, hasta, vista string) error {
	titulo, ok := dominio.TituloVistaInforme(vista)
	if !ok {
		return dominio.DatosInvalidos("Esa vista del informe no existe.")
	}
	inf, err := s.InformeVentas(ctx, desde, hasta)
	if err != nil {
		return err
	}
	if s.impInforme == nil {
		return &dominio.Error{Codigo: dominio.CodigoNoDisponible, Mensaje: "No hay impresora para el informe."}
	}
	ini, fin, err := rangoDias(desde, hasta)
	if err != nil {
		return err
	}
	d := InformeImpreso{
		Titulo:  titulo,
		Desde:   *ini,
		Hasta:   fin.AddDate(0, 0, -1),
		Impreso: s.ahora(),
		Informe: inf,
		Filas:   dominio.FilasVistaInforme(inf, vista),
	}
	if err := s.impInforme.ImprimirInformeVentas(ctx, d); err != nil {
		slog.Warn("informe: falló la impresión", "error", err)
		return &dominio.Error{Codigo: dominio.CodigoNoDisponible,
			Mensaje: "No se pudo imprimir el informe. Revisá la impresora y probá de nuevo."}
	}
	return nil
}
