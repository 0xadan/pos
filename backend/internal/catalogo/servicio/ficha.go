package servicio

import (
	"context"
	"fmt"
	"slices"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Datos de solo lectura de la lista y la ficha de Productos (T-NUE-79 y T-NUE-80, RF-36, RF-45, RN-24):
// marcas, historial del precio de venta y la oferta vigente. Nada de esto lleva costos ni márgenes: lo ve
// el Cajero.

// Marcas son las marcas de los productos activos, sin repetir (sin mirar mayúsculas) y en orden alfabético.
func (s *Servicio) Marcas(ctx context.Context) ([]string, error) {
	out, err := s.repo.ListarMarcas(ctx, s.base.Lector())
	if err != nil {
		return nil, fmt.Errorf("listar marcas: %w", err)
	}
	return out, nil
}

// CambioDePrecioVenta es un renglón del historial del precio al público.
type CambioDePrecioVenta struct {
	Fecha          time.Time
	PrecioCentavos dinero.Centavos
	// AnteriorCentavos es nil en el primer precio del producto.
	AnteriorCentavos *dinero.Centavos
	Usuario          string
}

// HistorialPreciosVenta devuelve los cambios del precio al público (por kilo en un pesable), del más nuevo al
// más viejo. Los costos no salen (RN-24).
func (s *Servicio) HistorialPreciosVenta(ctx context.Context, productoID int64) ([]CambioDePrecioVenta, error) {
	var out []CambioDePrecioVenta
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		p, err := s.repo.LeerProducto(ctx, q, productoID)
		if err != nil {
			return err
		}
		campo := dominio.CampoPrecioVenta
		if p.Tipo == dominio.TipoPesable {
			campo = dominio.CampoPrecioKg
		}
		hs, err := s.repo.ListarHistorial(ctx, q, productoID)
		if err != nil {
			return err
		}
		out = []CambioDePrecioVenta{}
		for _, h := range hs {
			if h.Campo != campo || h.ValorNuevoCentavos == nil {
				continue
			}
			out = append(out, CambioDePrecioVenta{Fecha: h.FechaHora, PrecioCentavos: *h.ValorNuevoCentavos,
				AnteriorCentavos: h.ValorAnteriorCentavos, Usuario: h.Usuario})
		}
		slices.Reverse(out)
		return nil
	})
	return out, err
}

// OfertaDeProducto es la oferta que hoy aplica a un producto, sin piso de margen ni costos.
type OfertaDeProducto struct {
	ID     int64
	Titulo string
	Tipo   string
	// PrecioCentavos es el precio de la oferta (por CantidadMinima unidades en CANTIDAD, el del combo en
	// COMBO); nil en una venta cruzada, que es un descuento, y en una escalera, que lleva Escalones.
	PrecioCentavos *dinero.Centavos
	CantidadMinima int64
	Escalones      []EscalonDeProducto
	Hasta          time.Time
}

// EscalonDeProducto es un precio por unidad de una oferta por escalera.
type EscalonDeProducto struct {
	CantidadDesde  int64
	PrecioCentavos dinero.Centavos
}

// OfertasVigentes es el puerto a las ofertas que rigen hoy.
type OfertasVigentes interface {
	// OfertaDeProducto devuelve nil sin error si el producto no está en ninguna.
	OfertaDeProducto(ctx context.Context, q db.Ejecutor, productoID int64) (*OfertaDeProducto, error)
}

// ConOfertasVigentes conecta las ofertas (se arman después del catálogo).
func (s *Servicio) ConOfertasVigentes(o OfertasVigentes) { s.ofertas = o }

// ResumenFicha es «Ventas y compras» de la ficha del Cajero.
type ResumenFicha struct {
	ResumenVentas
	// Vendido7Dias es lo vendido hoy y los 6 días anteriores (hora local), neto de devoluciones.
	Vendido7Dias dinero.Milesimas
	Oferta       *OfertaDeProducto
}

// ResumenFichaProducto suma a ResumenVentasProducto la oferta vigente.
func (s *Servicio) ResumenFichaProducto(ctx context.Context, productoID int64) (ResumenFicha, error) {
	v, err := s.ResumenVentasProducto(ctx, productoID)
	if err != nil {
		return ResumenFicha{}, err
	}
	out := ResumenFicha{ResumenVentas: v}
	hoy := s.ahora().In(zonaCompras)
	desde := time.Date(hoy.Year(), hoy.Month(), hoy.Day()-6, 0, 0, 0, 0, zonaCompras)
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		semana, err := s.repo.ResumenVentasProducto(ctx, q, productoID, desde.UTC())
		out.Vendido7Dias = semana.VendidoMes // el repositorio suma desde la fecha que se le pide
		return err
	})
	if err != nil {
		return ResumenFicha{}, err
	}
	if s.ofertas == nil {
		return out, nil
	}
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		out.Oferta, err = s.ofertas.OfertaDeProducto(ctx, q, productoID)
		return err
	})
	if err != nil {
		return ResumenFicha{}, fmt.Errorf("oferta del producto %d: %w", productoID, err)
	}
	return out, nil
}
