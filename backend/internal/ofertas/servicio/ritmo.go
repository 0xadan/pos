package servicio

import (
	"context"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Ritmo de venta, lo vendido y lo ganado con ofertas (T-NUE-32, RF-85 b). Todo se deriva al leer.

// DiasRitmo es la ventana de «venías vendiendo».
const DiasRitmo = 30

// VentasDetalle es la parte opcional del puerto Ventas que da lo vendido y lo ganado.
type VentasDetalle interface {
	VendidoPorOferta(ctx context.Context) (map[int64]dinero.Milesimas, error)
	VendidoDeProducto(ctx context.Context, productoID int64, desde, hasta time.Time) (dinero.Milesimas, error)
	GananciaDeOfertas(ctx context.Context, desde, hasta time.Time) (dinero.Centavos, bool, error)
}

// Ritmo es «venías vendiendo» y «necesitás N por día», en milésimas por día; Necesita en 0 = no aplica.
type Ritmo struct {
	VendiaPorDia   dinero.Milesimas
	NecesitaPorDia dinero.Milesimas
}

// ResumenLista es lo que la lista de ofertas suma a cada oferta: lo vendido y lo ganado este mes.
type ResumenLista struct {
	Vendido          map[int64]dinero.Milesimas
	GananciaMes      dinero.Centavos
	GananciaEstimada bool
}

// productoPrincipal es el producto cuyo ritmo se mira: el complemento de una venta cruzada o el primero.
func productoPrincipal(o dominio.Oferta) int64 {
	for _, it := range o.Items {
		if it.Rol == dominio.RolComplemento {
			return it.ProductoID
		}
	}
	if len(o.Items) == 0 {
		return 0
	}
	return o.Items[0].ProductoID
}

// ritmoDe mira los DiasRitmo días anteriores al inicio de la oferta (o a ahora, si todavía no empezó).
func (s *Servicio) ritmoDe(ctx context.Context, o dominio.Oferta, ev dominio.Evaluacion) (*Ritmo, error) {
	v, ok := s.ventas.(VentasDetalle)
	id := productoPrincipal(o)
	if !ok || id == 0 {
		return nil, nil
	}
	hasta := s.ahora()
	if o.VigenciaDesde.Before(hasta) {
		hasta = o.VigenciaDesde
	}
	ids := []int64{id}
	if o.DeGrupo() {
		ids = idsDe(o) // lo que vendía el grupo entero
	}
	var vendido dinero.Milesimas
	for _, p := range ids {
		n, err := v.VendidoDeProducto(ctx, p, hasta.AddDate(0, 0, -DiasRitmo), hasta)
		if err != nil {
			return nil, err
		}
		vendido += n
	}
	r := &Ritmo{VendiaPorDia: vendido / DiasRitmo}
	paso := dinero.Milesimas(1000)
	if o.PorKilo() {
		paso = 1
	}
	r.NecesitaPorDia, _ = dominio.NecesitaPorDia(r.VendiaPorDia, ev.MargenSinOfertaCentavos, ev.MargenCentavos, paso)
	return r, nil
}

// RitmoDeOferta es el ritmo de una oferta ya guardada; nil sin el puerto de ventas.
func (s *Servicio) RitmoDeOferta(ctx context.Context, o Oferta) (*Ritmo, error) {
	return s.ritmoDe(ctx, o.Oferta, o.Evaluacion)
}

// SimularConRitmo es Simular más el ritmo de venta y las ofertas que se le pisan.
func (s *Servicio) SimularConRitmo(ctx context.Context, p PedidoOferta) (dominio.Evaluacion, *Ritmo, []Conflicto, *string, error) {
	o, ev, err := s.simular(ctx, p)
	if err != nil {
		return ev, nil, nil, nil, err
	}
	r, err := s.ritmoDe(ctx, o, ev)
	if err != nil {
		return ev, nil, nil, nil, err
	}
	compra, err := s.CostoCompraFecha(ctx, o, ev)
	if err != nil {
		return ev, nil, nil, nil, err
	}
	pisa, err := s.SePisaCon(ctx, o, p.OfertaID)
	return ev, r, pisa, compra, err
}

// ResumenDeLista junta lo vendido por oferta y lo ganado en el mes en curso (hora de Argentina).
func (s *Servicio) ResumenDeLista(ctx context.Context) (*ResumenLista, error) {
	v, ok := s.ventas.(VentasDetalle)
	if !ok {
		return nil, nil
	}
	vendido, err := v.VendidoPorOferta(ctx)
	if err != nil {
		return nil, err
	}
	l := s.ahora().In(zonaLocal)
	mes := time.Date(l.Year(), l.Month(), 1, 0, 0, 0, 0, zonaLocal)
	ganancia, estimada, err := v.GananciaDeOfertas(ctx, mes.UTC(), mes.AddDate(0, 1, 0).UTC())
	if err != nil {
		return nil, err
	}
	if d, ok := s.ventas.(VentasPorUnidad); ok { // en porcentaje la lista no cuenta líneas de ajuste
		var gs []Guardada
		if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
			gs, err = s.repo.Listar(ctx, q, "")
			return err
		}); err != nil {
			return nil, err
		}
		for _, g := range gs {
			if g.Tipo == dominio.TipoMonto { // cuenta tickets con descuento, ×1000
				r, err := s.ventas.ResultadoVentas(ctx, g.ID, nil, g.MargenMinimoPB)
				if err != nil {
					return nil, err
				}
				vendido[g.ID] = dinero.Milesimas(r.VentasAsociadas) * 1000
				continue
			}
			if g.Tipo != dominio.TipoCategoria {
				continue
			}
			unidades, _, err := d.VendidoEnOferta(ctx, g.ID)
			if err != nil {
				return nil, err
			}
			vendido[g.ID] = unidades
		}
	}
	return &ResumenLista{Vendido: vendido, GananciaMes: ganancia, GananciaEstimada: estimada}, nil
}
