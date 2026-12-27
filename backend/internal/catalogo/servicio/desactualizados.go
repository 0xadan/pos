package servicio

import (
	"context"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// diasDesactualizadoPorDefecto es X si nadie lo fijó (features.json).
const diasDesactualizadoPorDefecto = 30

// MaxDiasDesactualizado es el plazo más largo que se puede pedir.
const MaxDiasDesactualizado = 3650

// FijarDiasPrecioDesactualizado fija de dónde se lee X (precio_desactualizado_dias).
// Se consulta en cada pedido: el cambio aplica al instante (RF-45).
func (s *Servicio) FijarDiasPrecioDesactualizado(f func() int) { s.diasDesact = f }

func (s *Servicio) diasPrecioDesactualizado() int {
	if s.diasDesact != nil {
		if d := s.diasDesact(); d > 0 {
			return d
		}
	}
	return diasDesactualizadoPorDefecto
}

// ProductoDesactualizado es una fila de la lista de precios desactualizados.
type ProductoDesactualizado struct {
	ProductoID          int64
	Nombre              string
	Marca               *string
	Referencia          *string
	Tipo                dominio.Tipo
	CategoriaID         int64
	CategoriaNombre     string
	RubroNombre         string
	PrecioVentaCentavos *dinero.Centavos
	PrecioKgCentavos    *dinero.Centavos
	PrecioActualizadoEn time.Time
	DiasSinCambio       int
	// CostoVariacionPB: cuánto subió el costo desde el último cambio de precio; nil sin compras.
	CostoVariacionPB *dinero.PuntosBasicos
}

// ListaDesactualizados es la respuesta de PreciosDesactualizados. Total ignora desde y limite.
type ListaDesactualizados struct {
	Dias               int
	ActualizadoAntesDe time.Time
	Total              int
	Productos          []ProductoDesactualizado
}

// PreciosDesactualizados lista los productos activos vendibles cuyo precio no
// cambia hace más de X días, el más viejo primero (RF-45). X es el configurado.
func (s *Servicio) PreciosDesactualizados(ctx context.Context, desde, limite int) (ListaDesactualizados, error) {
	return s.PreciosDesactualizadosEn(ctx, s.diasPrecioDesactualizado(), desde, limite)
}

// PreciosDesactualizadosEn es la misma lista con un plazo elegido para esta consulta; no cambia la configuración.
func (s *Servicio) PreciosDesactualizadosEn(ctx context.Context, dias, desde, limite int) (ListaDesactualizados, error) {
	if dias < 1 || dias > MaxDiasDesactualizado || desde < 0 || limite < 1 {
		return ListaDesactualizados{}, dominio.DatosInvalidos("Ese número no es válido.")
	}
	ahora := s.ahora()
	corte := dominio.DesdeParaDesactualizado(ahora, dias)
	l := ListaDesactualizados{Dias: dias, ActualizadoAntesDe: corte}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		if l.Total, err = s.repo.ContarDesactualizados(ctx, q, corte); err != nil {
			return err
		}
		l.Productos, err = s.repo.ListarDesactualizados(ctx, q, corte, desde, limite)
		return err
	})
	if err != nil {
		return ListaDesactualizados{}, err
	}
	for i := range l.Productos {
		l.Productos[i].DiasSinCambio = dominio.DiasSinCambio(l.Productos[i].PrecioActualizadoEn, ahora)
	}
	return l, nil
}

// CambiarVencimiento guarda o borra la fecha de vencimiento (RF-36). No toca
// el precio ni su fecha.
func (s *Servicio) CambiarVencimiento(ctx context.Context, id int64, fecha *string) (dominio.Producto, error) {
	v, err := dominio.ValidarVenceEl(fecha)
	if err != nil {
		return dominio.Producto{}, err
	}
	var p dominio.Producto
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		actual, err := s.repo.LeerProducto(ctx, tx, id)
		if err != nil {
			return err
		}
		// RF-36: controlando stock y sin nada no hay qué fechar. Sin movimientos todavía no se contó: el 0 no dice nada.
		if v != nil && actual.StockMilesimas <= 0 && s.completarStock(actual).ControlaStockEfectivo {
			contado, err := s.repo.TieneMovimientosStock(ctx, tx, id)
			if err != nil {
				return err
			}
			if contado {
				return dominio.DatosInvalidos("Sin stock no hay nada que venza.")
			}
		}
		if err := s.repo.FijarVenceEl(ctx, tx, id, v, s.ahora()); err != nil {
			return err
		}
		p, err = s.repo.LeerProducto(ctx, tx, id)
		return err
	})
	return p, err
}
