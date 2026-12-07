package servicio

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // la zona de Argentina va dentro del binario

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// Compras manuales a proveedores (T-PC1-21, RF-65, RF-37, RN-17, RN-21).

// PedidoCompra es el alta de una compra. ClaveSolicitud la hace idempotente.
type PedidoCompra struct {
	ClaveSolicitud        string
	ProveedorID           int64
	Fecha                 string // YYYY-MM-DD, día local
	NumeroComprobante     *string
	AceptarNumeroRepetido bool
	Lineas                []dominio.LineaCompra
}

// FiltroCompras filtra la lista. Los ceros son "sin filtro"; Desde y Hasta
// (YYYY-MM-DD) son inclusivos.
type FiltroCompras struct {
	Desde       string
	Hasta       string
	ProveedorID int64
}

// zonaCompras es America/Argentina/Buenos_Aires.
var zonaCompras = func() *time.Location {
	loc, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		return time.FixedZone("America/Argentina/Buenos_Aires", -3*60*60)
	}
	return loc
}()

func fechaValida(f string) bool {
	_, err := time.Parse(time.DateOnly, f)
	return err == nil
}

// Compra devuelve una compra con sus ítems.
func (s *Servicio) Compra(ctx context.Context, id int64) (dominio.Compra, error) {
	return s.repo.LeerCompra(ctx, s.base.Lector(), id)
}

// Compras lista las compras (sin ítems), de la más nueva a la más vieja.
func (s *Servicio) Compras(ctx context.Context, f FiltroCompras) ([]dominio.Compra, error) {
	for _, d := range []string{f.Desde, f.Hasta} {
		if d != "" && !fechaValida(d) {
			return nil, dominio.DatosInvalidos("Esa fecha no es válida.")
		}
	}
	return s.repo.ListarCompras(ctx, s.base.Lector(), f)
}

// RegistrarCompra guarda la compra y actualiza los costos en una sola
// transacción. nueva es false si la clave ya se había usado: devuelve la
// compra guardada y no escribe nada.
func (s *Servicio) RegistrarCompra(ctx context.Context, p PedidoCompra) (c dominio.Compra, nueva bool, err error) {
	if p.ClaveSolicitud == "" {
		return dominio.Compra{}, false, dominio.DatosInvalidos("Falta la clave de la solicitud.")
	}
	var numero *string
	if p.NumeroComprobante != nil {
		if n := strings.TrimSpace(*p.NumeroComprobante); n != "" {
			numero = &n
		}
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		quien, err := s.actor(ctx, tx)
		if err != nil {
			return err
		}
		previa, ok, err := s.repo.LeerCompraPorClave(ctx, tx, p.ClaveSolicitud)
		if err != nil || ok {
			c = previa
			return err
		}
		if err := s.proveedorActivo(ctx, tx, p.ProveedorID); err != nil {
			return err
		}
		ahora := s.ahora()
		// El formato YYYY-MM-DD se puede comparar como texto.
		if !fechaValida(p.Fecha) || p.Fecha > ahora.In(zonaCompras).Format(time.DateOnly) {
			return dominio.DatosInvalidos("La fecha no es válida o es futura.")
		}
		if numero != nil && !p.AceptarNumeroRepetido {
			repetido, err := s.repo.ExisteNumeroCompra(ctx, tx, p.ProveedorID, *numero)
			if err != nil {
				return err
			}
			if repetido {
				return dominio.ErrNumeroRepetido
			}
		}
		items, err := s.itemsCompra(ctx, tx, p.Lineas)
		if err != nil {
			return err
		}
		total, err := dominio.TotalCompra(items)
		if err != nil {
			return err
		}
		id, err := s.repo.InsertarCompra(ctx, tx, dominio.Compra{
			ProveedorID: p.ProveedorID, UsuarioID: quien.UsuarioID, Fecha: p.Fecha,
			NumeroComprobante: numero, TotalCentavos: total, Origen: dominio.OrigenCompraManual,
			CreatedAt: ahora, Items: items,
		}, p.ClaveSolicitud)
		if err != nil {
			return err
		}
		lote := fmt.Sprintf("compra-%d", id)
		for _, it := range items {
			if it.CostoUnitario > 0 {
				costo := it.CostoUnitario
				if _, err := s.cambiarPreciosTx(ctx, tx, it.ProductoID,
					dominio.PreciosACambiar{CostoCentavos: &costo}, dominio.OrigenCompra, lote); err != nil {
					return err
				}
			}
			if err := s.repo.AsignarProveedorSiFalta(ctx, tx, it.ProductoID, p.ProveedorID, ahora); err != nil {
				return err
			}
		}
		nueva = true
		c, err = s.repo.LeerCompra(ctx, tx, id)
		return err
	})
	if err != nil {
		return dominio.Compra{}, false, fmt.Errorf("registrar compra: %w", err)
	}
	return c, nueva, nil
}

// itemsCompra valida cada línea contra su producto, que tiene que estar activo.
func (s *Servicio) itemsCompra(ctx context.Context, tx db.Ejecutor, lineas []dominio.LineaCompra) ([]dominio.ItemCompra, error) {
	items := make([]dominio.ItemCompra, 0, len(lineas))
	for _, l := range lineas {
		prod, err := s.repo.LeerProducto(ctx, tx, l.ProductoID)
		if errors.Is(err, dominio.ErrNoExiste) {
			return nil, dominio.DatosInvalidos("Ese producto no existe.")
		}
		if err != nil {
			return nil, err
		}
		if !prod.Activo {
			return nil, dominio.ErrProductoDeBaja
		}
		it, err := dominio.NormalizarLinea(l, prod.Tipo)
		if err != nil {
			return nil, err
		}
		it.Descripcion = prod.Nombre
		items = append(items, it)
	}
	return items, nil
}
