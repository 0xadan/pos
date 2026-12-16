package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// ModoCompra dice cómo se cargó una línea de compra (RF-65).
type ModoCompra string

// Modos de carga.
const (
	ModoUnidad ModoCompra = "UNIDAD"
	ModoPack   ModoCompra = "PACK"
)

// LineaCompra es lo que carga el usuario. En UNIDAD se usan Cantidad y
// CostoUnitario (por kg en PESABLE); en PACK, Packs, UnidadesPorPack y
// CostoPack.
type LineaCompra struct {
	ProductoID      int64
	Modo            ModoCompra
	Cantidad        dinero.Milesimas
	CostoUnitario   dinero.Centavos
	Packs           int64
	UnidadesPorPack int64
	CostoPack       dinero.Centavos
}

// ItemCompra es lo que se guarda (COMPRA_ITEM, 7.2).
type ItemCompra struct {
	ProductoID int64
	// Descripcion es el nombre del producto al momento de la compra.
	Descripcion     string
	Cantidad        dinero.Milesimas
	UnidadesPorPack int64
	CostoUnitario   dinero.Centavos
}

// OrigenCompraManual es COMPRA.origen de la carga a mano (7.2).
const OrigenCompraManual = "MANUAL"

// OrigenCompraBoletaIA es COMPRA.origen de la carga a partir de la foto de una boleta leída
// por la IA (RF-41, T-PC5-09).
const OrigenCompraBoletaIA = "BOLETA_IA"

// Compra es una compra a un proveedor (COMPRA, 7.2).
type Compra struct {
	ID          int64
	ProveedorID int64
	UsuarioID   int64
	// Fecha es la del comprobante, en día local (YYYY-MM-DD).
	Fecha             string
	NumeroComprobante *string
	TotalCentavos     dinero.Centavos
	Origen            string
	// ArchivoPath es la foto de la boleta (relativa a la carpeta de datos); nil en la compra manual.
	ArchivoPath *string
	// PedidoID es el pedido ENVIADO del proveedor al que responde la compra (RF-90); nil si no hay.
	PedidoID  *int64
	CreatedAt time.Time
	Items       []ItemCompra
}

const milesimasPorUnidad = 1000

// Topes de cantidad (RF-65), los mismos que admite la pantalla: 4 cifras
// enteras. Con ellos las cantidades entran en un entero seguro del navegador.
const (
	maxCantidadMilesimas dinero.Milesimas = 9_999_999
	maxPacks             int64            = 9999
	maxUnidadesPorPack   int64            = 9999
)

// NormalizarLinea valida una línea según el tipo del producto y la lleva a
// cantidad y costo unitario. El pack es solo para productos NORMAL.
func NormalizarLinea(l LineaCompra, tipo Tipo) (ItemCompra, error) {
	if l.ProductoID <= 0 {
		return ItemCompra{}, DatosInvalidos("Falta el producto.")
	}
	if tipo != TipoNormal && tipo != TipoPesable {
		return ItemCompra{}, DatosInvalidos("Ese producto no se carga en compras.")
	}
	switch l.Modo {
	case ModoUnidad:
		if l.Cantidad <= 0 {
			return ItemCompra{}, DatosInvalidos("La cantidad tiene que ser mayor que cero.")
		}
		if l.Cantidad > maxCantidadMilesimas {
			return ItemCompra{}, DatosInvalidos("La cantidad es demasiado grande.")
		}
		if l.CostoUnitario < 0 {
			return ItemCompra{}, DatosInvalidos("El costo no puede ser negativo.")
		}
		if l.CostoUnitario > dinero.MaxImporteCentavos {
			return ItemCompra{}, DatosInvalidos("El costo es demasiado grande.")
		}
		return ItemCompra{ProductoID: l.ProductoID, Cantidad: l.Cantidad,
			UnidadesPorPack: 1, CostoUnitario: l.CostoUnitario}, nil
	case ModoPack:
		return normalizarPack(l, tipo)
	}
	return ItemCompra{}, DatosInvalidos("Elegí si cargás por unidad o por pack.")
}

func normalizarPack(l LineaCompra, tipo Tipo) (ItemCompra, error) {
	if tipo != TipoNormal {
		return ItemCompra{}, DatosInvalidos("Los pesables se cargan por kilo, no por pack.")
	}
	if l.Packs < 1 {
		return ItemCompra{}, DatosInvalidos("Poné cuántos packs son.")
	}
	if l.UnidadesPorPack < 2 {
		return ItemCompra{}, DatosInvalidos("Un pack trae 2 unidades o más.")
	}
	if l.CostoPack < 0 {
		return ItemCompra{}, DatosInvalidos("El costo no puede ser negativo.")
	}
	if l.CostoPack > dinero.MaxImporteCentavos {
		return ItemCompra{}, DatosInvalidos("El costo es demasiado grande.")
	}
	if l.Packs > maxPacks || l.UnidadesPorPack > maxUnidadesPorPack {
		return ItemCompra{}, DatosInvalidos("La cantidad es demasiado grande.")
	}
	unitario, err := dinero.MultiplicarDividir(int64(l.CostoPack), 1, l.UnidadesPorPack)
	if err != nil {
		return ItemCompra{}, DatosInvalidos("El costo del pack no es válido.")
	}
	return ItemCompra{
		ProductoID:      l.ProductoID,
		Cantidad:        dinero.Milesimas(l.Packs * l.UnidadesPorPack * milesimasPorUnidad),
		UnidadesPorPack: l.UnidadesPorPack,
		CostoUnitario:   dinero.Centavos(unitario),
	}, nil
}

// TotalCompra suma los importes de línea, redondeados una por una. Rechaza
// una compra sin líneas o con un producto repetido.
func TotalCompra(items []ItemCompra) (dinero.Centavos, error) {
	if len(items) == 0 {
		return 0, DatosInvalidos("Agregá al menos un producto.")
	}
	vistos := make(map[int64]bool, len(items))
	var total dinero.Centavos
	for _, it := range items {
		if vistos[it.ProductoID] {
			return 0, DatosInvalidos("Hay un producto repetido en la compra.")
		}
		vistos[it.ProductoID] = true
		importe, err := dinero.ImporteLinea(it.CostoUnitario, it.Cantidad)
		if err != nil || importe > dinero.MaxImporteCentavos-total {
			return 0, DatosInvalidos("El total es demasiado grande.")
		}
		total += importe
	}
	return total, nil
}
