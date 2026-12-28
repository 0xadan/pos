package servicio

import (
	"context"
	"errors"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Revisión de costos (T-PC5-09, RF-72, RF-41): la cuenta de «subió tanto» y «margen bajo» sin
// guardar nada. La usan la compra, la vista previa y la revisión de una boleta.

// maxLineasRevisionCostos es el tope de líneas de una vista previa.
const maxLineasRevisionCostos = 200

// LineaRevisionCosto es un costo unitario a revisar (por kg en un pesable).
type LineaRevisionCosto struct {
	ProductoID    int64
	CostoUnitario dinero.Centavos
}

// ResultadoRevisionCostos trae la revisión de cada línea, en el mismo orden, con el umbral y el
// múltiplo de redondeo que se usaron.
type ResultadoRevisionCostos struct {
	UmbralPB         dinero.PuntosBasicos
	MultiploCentavos dinero.Centavos
	Revisiones       []dominio.RevisionCosto
}

// RevisarCostos calcula, línea por línea, cómo quedaría cada costo contra el vigente. Solo lectura:
// no cambia costos, historial ni auditoría. De 1 a 200 líneas.
func (s *Servicio) RevisarCostos(ctx context.Context, lineas []LineaRevisionCosto) (ResultadoRevisionCostos, error) {
	if len(lineas) == 0 {
		return ResultadoRevisionCostos{}, dominio.DatosInvalidos("Agregá al menos un producto.")
	}
	if len(lineas) > maxLineasRevisionCostos {
		return ResultadoRevisionCostos{}, dominio.DatosInvalidos("Son demasiados productos para revisar juntos.")
	}
	res := ResultadoRevisionCostos{UmbralPB: s.alertaCostoPB, MultiploCentavos: s.multiplo(),
		Revisiones: make([]dominio.RevisionCosto, 0, len(lineas))}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		for _, l := range lineas {
			if l.CostoUnitario < 0 {
				return dominio.DatosInvalidos("El costo no puede ser negativo.")
			}
			if l.CostoUnitario > dinero.MaxImporteCentavos {
				return dominio.DatosInvalidos("El costo es demasiado grande.")
			}
			prod, err := s.repo.LeerProducto(ctx, q, l.ProductoID)
			if err != nil {
				if errors.Is(err, dominio.ErrNoExiste) {
					return dominio.DatosInvalidos("Ese producto no existe.")
				}
				return err
			}
			r, err := s.revisarProducto(ctx, q, prod, l.CostoUnitario)
			if err != nil {
				return err
			}
			res.Revisiones = append(res.Revisiones, r)
		}
		return nil
	})
	if err != nil {
		return ResultadoRevisionCostos{}, err
	}
	return res, nil
}

// revisarProducto compara un costo nuevo con el vigente del producto (leído antes de aplicarlo).
// El precio de referencia es el de venta, o el del kilo en un pesable; el margen objetivo es el de su categoría.
func (s *Servicio) revisarProducto(ctx context.Context, q db.Ejecutor, prod dominio.Producto, nuevo dinero.Centavos) (dominio.RevisionCosto, error) {
	cat, err := s.repo.LeerCategoria(ctx, q, prod.CategoriaID)
	if err != nil {
		return dominio.RevisionCosto{}, err
	}
	precio := prod.PrecioVentaCentavos
	if prod.Tipo == dominio.TipoPesable {
		precio = prod.PrecioKgCentavos
	}
	r := dominio.RevisarCosto(prod.CostoCentavos, nuevo, s.alertaCostoPB, precio, cat.MargenObjetivoPB, s.multiplo())
	r.ProductoID = prod.ID
	return r, nil
}
