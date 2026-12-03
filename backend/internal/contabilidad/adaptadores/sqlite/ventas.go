package sqlite

import (
	"context"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/db"
)

// SinVentas cumple servicio.VentasRecientes mientras no existan las tablas
// de venta (decisión 7): no hay ventas, así que Más usados sale solo con el
// relleno de genéricos y pesables (RF-63). T-PC1-10 lo reemplaza por la
// consulta real (ventas Confirmada/DevueltaParcial, ítems
// PRODUCTO/GENERICO/PESABLE no devueltos por completo).
type SinVentas struct{}

var _ servicio.VentasRecientes = SinVentas{}

// Listar no devuelve filas.
func (SinVentas) Listar(context.Context, db.Ejecutor, time.Time, time.Time) ([]dominio.VentaProducto, error) {
	return nil, nil
}
