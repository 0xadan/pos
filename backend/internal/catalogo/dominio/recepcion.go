package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// Recepción por renglón (T-AND3-06, RF-98, CP-117): lo que llegó de un pedido enviado, anotado con el celular. No mueve
// stock ni costos: la compra se carga después, en la PC.

// RenglonRecibido es lo que manda el celular de un renglón.
type RenglonRecibido struct {
	ItemID int64
	// Esperada es la que veía quien recibió; si ya no es esa, tiene que mirar de nuevo.
	Esperada dinero.Milesimas
	// Recibida es 0 si no llegó.
	Recibida dinero.Milesimas
}

// ItemPorRecibir es un renglón del pedido con lo que falta: lo pedido menos lo ya cargado en compras.
type ItemPorRecibir struct {
	ItemPedido
	Esperada dinero.Milesimas
}

// Recepcion es una entrega anotada.
type Recepcion struct {
	ID         int64
	RecibidaEn time.Time
	Renglones  []RenglonRecepcion
}

// RenglonRecepcion es un renglón ya anotado.
type RenglonRecepcion struct {
	ItemID          int64
	ProductoID      int64
	UnidadesPorPack int64
	Esperada        dinero.Milesimas
	Recibida        dinero.Milesimas
}

// Faltaron cuenta los productos que no llegaron o llegaron de menos.
func (r Recepcion) Faltaron() (n int64) {
	for _, x := range r.Renglones {
		if x.Recibida < x.Esperada {
			n++
		}
	}
	return n
}

// ResumenRecepcion va en la lista de pedidos.
type ResumenRecepcion struct {
	RecibidaEn time.Time
	Faltaron   int64
}

// PorRecibir son los renglones a los que todavía les falta algo, en el orden del pedido.
func PorRecibir(pedido []ItemPedido, comprado []CantidadProducto) []ItemPorRecibir {
	ya := make(map[int64]dinero.Milesimas, len(comprado))
	for _, c := range comprado {
		ya[c.ProductoID] += c.Milesimas
	}
	out := make([]ItemPorRecibir, 0, len(pedido))
	for _, it := range pedido {
		if falta := it.Cantidad - ya[it.ProductoID]; falta > 0 {
			out = append(out, ItemPorRecibir{ItemPedido: it, Esperada: falta})
		}
	}
	return out
}

// ValidarRecepcion exige una respuesta por cada renglón que falta y que haya llegado algo. Puede llegar más que lo pedido.
func ValidarRecepcion(faltan []ItemPorRecibir, rs []RenglonRecibido) error {
	porID := make(map[int64]ItemPorRecibir, len(faltan))
	for _, f := range faltan {
		porID[f.ID] = f
	}
	if len(rs) != len(faltan) || len(rs) == 0 {
		return ErrRecepcionCambio
	}
	algo := false
	for _, r := range rs {
		it, hay := porID[r.ItemID]
		if !hay || it.Esperada != r.Esperada {
			return ErrRecepcionCambio
		}
		delete(porID, r.ItemID)
		if r.Recibida < 0 || r.Recibida > MaxCantidadPedido || (it.Tipo == TipoNormal && r.Recibida%1000 != 0) {
			return DatosInvalidos("La cantidad no es válida.")
		}
		algo = algo || r.Recibida > 0
	}
	if !algo {
		return DatosInvalidos("Marcá lo que llegó.")
	}
	return nil
}

// Errores de la recepción.
var (
	ErrRecepcionCambio    = &Error{"recepcion_cambio", "El pedido cambió mientras lo recibías. Revisalo de nuevo."}
	ErrRecepcionEncargada = &Error{"pedido_encargado", "Ese pedido se mandó a comprar: se responde en la compra."}
)
