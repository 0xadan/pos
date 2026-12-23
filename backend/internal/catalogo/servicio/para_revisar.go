package servicio

import (
	"context"
	"strconv"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// «Para revisar» del panel vacío de Productos (T-PC6-22, ADR 0086). Cada renglón es también un filtro de la
// lista (FiltroProductos.Revisar).

// Filtros de «Para revisar».
const (
	RevisarPorVencer   = "por_vencer" // con nota de vencimiento (RF-36: es texto libre, sin fecha)
	RevisarSinCosto    = "sin_costo"
	RevisarPrecioViejo = "precio_viejo" // RF-45: precio_desactualizado_dias
	RevisarSinFoto     = "sin_foto"
)

// FilaParaRevisar es un renglón del panel.
type FilaParaRevisar struct {
	Filtro   string
	Cantidad int
	Texto    string
}

// completarRevisar valida el filtro y fija su corte de fecha.
func (s *Servicio) completarRevisar(f *FiltroProductos) error {
	switch f.Revisar {
	case "", RevisarPorVencer, RevisarSinCosto, RevisarSinFoto:
	case RevisarPrecioViejo:
		f.PrecioAntes = dominio.DesdeParaDesactualizado(s.ahora(), s.diasPrecioDesactualizado())
	default:
		return dominio.DatosInvalidos("Ese filtro no existe.")
	}
	return nil
}

// ParaRevisar cuenta lo que conviene revisar; los renglones en cero no salen.
func (s *Servicio) ParaRevisar(ctx context.Context) ([]FilaParaRevisar, error) {
	textos := []struct{ filtro, texto string }{
		{RevisarPorVencer, "con nota de vencimiento"},
		{RevisarSinCosto, "sin costo cargado"},
		{RevisarPrecioViejo, "sin cambiar el precio hace más de " + strconv.Itoa(s.diasPrecioDesactualizado()) + " días"},
		{RevisarSinFoto, "sin foto"},
	}
	out := []FilaParaRevisar{}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		for _, t := range textos {
			f := FiltroProductos{Revisar: t.filtro}
			if err := s.completarRevisar(&f); err != nil {
				return err
			}
			n, err := s.repo.ContarProductos(ctx, q, f)
			if err != nil {
				return err
			}
			if n == 0 {
				continue
			}
			sujeto := "productos "
			if n == 1 {
				sujeto = "producto "
			}
			out = append(out, FilaParaRevisar{Filtro: t.filtro, Cantidad: n, Texto: sujeto + t.texto})
		}
		return nil
	})
	return out, err
}
