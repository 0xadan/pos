package servicio

import (
	"context"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Comisiones es el puerto a las tarifas de comisión de cobro del módulo pagos (RN-26).
type Comisiones interface {
	Tarifas(ctx context.Context) ([]dominio.TarifaComision, error)
}

// ConComisiones configura el puerto Comisiones y los umbrales del mapa (T-PC5-06).
func (s *Servicio) ConComisiones(c Comisiones, cfg dominio.ConfigRentabilidad) *Servicio {
	s.comisiones, s.cfgMapa = c, cfg
	return s
}

// ResultadoRentabilidad es la rentabilidad del período con las fechas que se usaron.
type ResultadoRentabilidad struct {
	Desde, Hasta string
	dominio.Rentabilidad
}

// ResultadoMapa es el mapa de productos de los últimos días.
type ResultadoMapa struct {
	Dias                   int
	Desde, Hasta           string
	TicketPromedioCentavos int64
	Umbrales               dominio.ConfigRentabilidad
	Productos              []dominio.FilaMapa
	Avisos                 []dominio.AvisoComision
}

func (s *Servicio) rentabilidadEntre(ctx context.Context, ini, fin time.Time) (dominio.Rentabilidad, error) {
	var (
		tarifas []dominio.TarifaComision
		err     error
	)
	if s.comisiones != nil {
		if tarifas, err = s.comisiones.Tarifas(ctx); err != nil {
			return dominio.Rentabilidad{}, err
		}
	}
	var acum *dominio.AcumuladorRentabilidad
	// Toda la lectura va en una sola transacción: las ventas de cada tramo se suman y se sueltan (B-016).
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		datos, err := s.repo.DatosRentabilidadSinVentas(ctx, q, ini, fin)
		if err != nil {
			return err
		}
		datos.Tarifas, datos.Zona = tarifas, zonaInformes
		acum = dominio.NuevoAcumuladorRentabilidad(datos)
		return porTramos(ini, fin, func(desde, hasta time.Time) error {
			ventas, err := s.repo.VentasRentabilidad(ctx, q, desde, hasta)
			if err != nil {
				return err
			}
			return acum.Ventas(ventas)
		})
	})
	if err != nil {
		return dominio.Rentabilidad{}, err
	}
	return acum.Cerrar()
}

// Rentabilidad arma el ranking por producto y rubro de los días locales desde..hasta,
// ambos incluidos, con la comisión de cada pago digital descontada (RF-22, RN-26).
func (s *Servicio) Rentabilidad(ctx context.Context, desde, hasta string) (ResultadoRentabilidad, error) {
	if _, err := dispositivoDe(ctx); err != nil {
		return ResultadoRentabilidad{}, err
	}
	ini, fin, err := rangoDias(desde, hasta)
	if err != nil {
		return ResultadoRentabilidad{}, err
	}
	if ini == nil || fin == nil {
		return ResultadoRentabilidad{}, dominio.DatosInvalidos("Elegí desde y hasta qué fecha.")
	}
	r, err := s.rentabilidadEntre(ctx, *ini, *fin)
	return ResultadoRentabilidad{Desde: desde, Hasta: hasta, Rentabilidad: r}, err
}

// MapaProductos clasifica los productos de hoy y los dias−1 anteriores (30 o 60).
func (s *Servicio) MapaProductos(ctx context.Context, dias int) (ResultadoMapa, error) {
	if _, err := dispositivoDe(ctx); err != nil {
		return ResultadoMapa{}, err
	}
	if dias != 30 && dias != 60 {
		return ResultadoMapa{}, dominio.DatosInvalidos("Elegí 30 o 60 días.")
	}
	ahora := s.reloj.Ahora()
	hoy := ahora.In(zonaInformes)
	finDia := time.Date(hoy.Year(), hoy.Month(), hoy.Day()+1, 0, 0, 0, 0, zonaInformes)
	ini := finDia.AddDate(0, 0, -dias)
	r, err := s.rentabilidadEntre(ctx, ini, finDia)
	if err != nil {
		return ResultadoMapa{}, err
	}
	var prods []dominio.ProductoMapa
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		prods, err = s.repo.ProductosMapa(ctx, q)
		return err
	})
	if err != nil {
		return ResultadoMapa{}, err
	}
	if s.stock == nil || !s.stock.ControlGlobal() {
		for i := range prods {
			prods[i].ControlaStock = false
		}
	}
	cfg := s.cfgMapa
	if cfg == (dominio.ConfigRentabilidad{}) {
		cfg = dominio.ConfigRentabilidadPorDefecto()
	}
	filas, err := dominio.ClasificarMapa(r, prods, cfg, ahora)
	if err != nil {
		return ResultadoMapa{}, err
	}
	var prom int64
	if r.TicketsTotales > 0 {
		if prom, err = dinero.MultiplicarDividir(int64(r.TicketsSumaCentavos), 1, int64(r.TicketsTotales)); err != nil {
			return ResultadoMapa{}, err
		}
	}
	return ResultadoMapa{Dias: dias, Desde: ini.Format(time.DateOnly), Hasta: hoy.Format(time.DateOnly),
		TicketPromedioCentavos: prom, Umbrales: cfg, Productos: filas, Avisos: r.Avisos}, nil
}
