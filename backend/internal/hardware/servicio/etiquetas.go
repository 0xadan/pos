package servicio

import (
	"context"
	"errors"
	"fmt"
	"sync/atomic"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/shared/raster"
)

// ImpresoraEtiquetas imprime etiquetas de góndola a pedido: compone y llama
// una sola vez a Impresora.Enviar, sin outbox, ventana corta ni reintento (la
// cola de etiquetas del catálogo es el reintento). Nunca manda el pulso del
// cajón. RF-15.
type ImpresoraEtiquetas struct {
	imp      Impresora
	columnas atomic.Int64
}

// FijarConfig cambia el ancho de las etiquetas siguientes (RF-39).
func (e *ImpresoraEtiquetas) FijarConfig(cfg dominio.ConfigImpresora) error {
	if err := cfg.Validar(); err != nil {
		return err
	}
	e.columnas.Store(int64(cfg.Columnas))
	return nil
}

// NuevaImpresoraEtiquetas valida la impresora y la configuración.
func NuevaImpresoraEtiquetas(imp Impresora, cfg dominio.ConfigImpresora) (*ImpresoraEtiquetas, error) {
	if imp == nil {
		return nil, errors.New("impresora de etiquetas sin impresora")
	}
	e := &ImpresoraEtiquetas{imp: imp}
	if err := e.FijarConfig(cfg); err != nil {
		return nil, err
	}
	return e, nil
}

// ImprimirEtiqueta compone la etiqueta y la manda. Devuelve el error de
// Enviar envuelto (ErrNoEnviado / ErrIncierto). RF-15.
func (e *ImpresoraEtiquetas) ImprimirEtiqueta(ctx context.Context, d dominio.DatosEtiqueta) error {
	b, err := dominio.ImpresoEtiqueta(d, int(e.columnas.Load()))
	if err != nil {
		return err
	}
	if err := e.imp.Enviar(ctx, b); err != nil {
		return fmt.Errorf("imprimir etiqueta: %w", err)
	}
	return nil
}

// ImprimirInformeVentas compone el informe de ventas y lo manda una sola vez,
// con la misma impresora y ancho que las etiquetas: a pedido, sin outbox ni
// reintento y sin pulso de cajón. RF-64, T-DIS-04.
func (e *ImpresoraEtiquetas) ImprimirInformeVentas(ctx context.Context, d dominio.DatosInformeVentas) error {
	b, err := dominio.ImpresoInformeVentas(d, int(e.columnas.Load()))
	if err != nil {
		return err
	}
	if err := e.imp.Enviar(ctx, b); err != nil {
		return fmt.Errorf("imprimir informe: %w", err)
	}
	return nil
}

// ImprimirCartel manda UNA copia de un cartel de ofertas como imagen (GS v 0):
// un solo Enviar, sin pulso de cajón ni reintento. Las copias las encadena la
// cola de carteles, una llamada por copia, para ceder la impresora entre
// ellas. Devuelve el error de Enviar envuelto. RF-16, ADR 0068.
func (e *ImpresoraEtiquetas) ImprimirCartel(ctx context.Context, r *raster.Mapa) error {
	b, err := dominio.ImpresoImagen(r)
	if err != nil {
		return err
	}
	if err := e.imp.Enviar(ctx, b); err != nil {
		return fmt.Errorf("imprimir cartel: %w", err)
	}
	return nil
}

// ImprimirEtiquetaImagen manda UNA etiqueta con modelo del Dueño como imagen (GS v 0): un solo
// Enviar, sin pulso de cajón ni reintento. Devuelve el error de Enviar envuelto. RF-15, T-PC6-21.
func (e *ImpresoraEtiquetas) ImprimirEtiquetaImagen(ctx context.Context, r *raster.Mapa) error {
	b, err := dominio.ImpresoImagen(r)
	if err != nil {
		return err
	}
	if err := e.imp.Enviar(ctx, b); err != nil {
		return fmt.Errorf("imprimir etiqueta con modelo: %w", err)
	}
	return nil
}

// ImprimirDiagnostico manda el diagnóstico una sola vez, en el momento y sin outbox ni pulso de cajón (ADR 0092).
func (e *ImpresoraEtiquetas) ImprimirDiagnostico(ctx context.Context, d dominio.DatosDiagnostico) error {
	b, err := dominio.ImpresoDiagnostico(d, int(e.columnas.Load()))
	if err != nil {
		return err
	}
	if err := e.imp.Enviar(ctx, b); err != nil {
		return fmt.Errorf("imprimir diagnóstico: %w", err)
	}
	return nil
}

// ImprimirDeudores manda la lista de deudores una sola vez, a pedido y sin pulso de cajón (T-NUE-47, RF-71).
func (e *ImpresoraEtiquetas) ImprimirDeudores(ctx context.Context, d dominio.DatosDeudores) error {
	b, err := dominio.ImpresoDeudores(d, int(e.columnas.Load()))
	if err != nil {
		return err
	}
	if err := e.imp.Enviar(ctx, b); err != nil {
		return fmt.Errorf("imprimir deudores: %w", err)
	}
	return nil
}
