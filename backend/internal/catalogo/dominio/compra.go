package dominio

import (
	"strings"
	"time"
	"unicode/utf8"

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
	// Neto es el precio sin impuestos de la boleta (por unidad o del pack); nil si el costo ya es el precio final.
	// Solo se muestra: el costo del producto sigue siendo CostoUnitario / CostoPack (RN-17).
	Neto *dinero.Centavos
}

// ItemCompra es lo que se guarda (COMPRA_ITEM, 7.2).
type ItemCompra struct {
	ProductoID int64
	// Descripcion es el nombre del producto al momento de la compra.
	Descripcion     string
	Cantidad        dinero.Milesimas
	UnidadesPorPack int64
	CostoUnitario   dinero.Centavos
	// CostoNetoUnitario es el costo de una unidad sin impuestos; nil si no se sumaron aparte.
	CostoNetoUnitario *dinero.Centavos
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
	// PedidoID es el pedido del proveedor al que responde hoy la compra (RF-90); nil si no hay.
	PedidoID *int64
	// PedidoOriginalID es el elegido al cargarla; solo al leer. Sirve para reconocer la repetición del alta.
	PedidoOriginalID *int64
	CreatedAt        time.Time
	Items            []ItemCompra
	// IVACentavos y PercepcionesCentavos van incluidos en el total; nil = sin desglose (T-NUE-35).
	IVACentavos          *dinero.Centavos
	PercepcionesCentavos *dinero.Centavos
	// DescuentoCentavos es la bonificación de la boleta, ya restada del total; nil = sin descuento.
	DescuentoCentavos *dinero.Centavos
	// Solo al leer: quién la cargó y, anulada, quién y cuándo.
	UsuarioNombre string
	AnuladaPor    string
	AnuladaEn     *time.Time
	// Pago dice cómo se paga la compra (RF-65, RF-43); nil = compra sin el dato. Al leer sale del pago de
	// la agenda ligado; al insertar solo se mira Estado (PAGADA o PENDIENTE).
	Pago *PagoCompra
	// Anulada: se anuló por mal cargada (propuesta 0067). Sigue guardada, pero no cuenta.
	Anulada bool
}

// Estados del pago de una compra.
const (
	PagoCompraPagada    = "PAGADA"
	PagoCompraPendiente = "PENDIENTE"
)

// PagoCompra es cómo está pagada una compra. Vence (YYYY-MM-DD) solo va con PENDIENTE.
type PagoCompra struct {
	Estado string
	Vence  *string
}

// ConceptoPagoCompra es el concepto del pago de agenda nacido de una compra: «Compra del 20/12 · factura
// 0001-123» (sin número: «Compra del 20/12»). Entra en los 120 caracteres del concepto.
func ConceptoPagoCompra(fecha string, numero *string) string {
	f := fecha
	if t, err := time.Parse(time.DateOnly, fecha); err == nil {
		f = t.Format("02/01")
	}
	c := "Compra del " + f
	if numero == nil || strings.TrimSpace(*numero) == "" {
		return c
	}
	c += " · factura "
	n := []rune(strings.TrimSpace(*numero))
	if hueco := 120 - utf8.RuneCountInString(c); len(n) > hueco {
		n = n[:max(hueco, 0)]
	}
	return c + string(n)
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
		if err := validarNeto(l.Neto, l.CostoUnitario); err != nil {
			return ItemCompra{}, err
		}
		return ItemCompra{ProductoID: l.ProductoID, Cantidad: l.Cantidad,
			UnidadesPorPack: 1, CostoUnitario: l.CostoUnitario, CostoNetoUnitario: l.Neto}, nil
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
	if err := validarNeto(l.Neto, l.CostoPack); err != nil {
		return ItemCompra{}, err
	}
	var neto *dinero.Centavos
	if l.Neto != nil {
		n, err := dinero.MultiplicarDividir(int64(*l.Neto), 1, l.UnidadesPorPack)
		if err != nil {
			return ItemCompra{}, DatosInvalidos("El costo del pack no es válido.")
		}
		c := dinero.Centavos(n)
		neto = &c
	}
	return ItemCompra{
		ProductoID:        l.ProductoID,
		Cantidad:          dinero.Milesimas(l.Packs * l.UnidadesPorPack * milesimasPorUnidad),
		UnidadesPorPack:   l.UnidadesPorPack,
		CostoUnitario:     dinero.Centavos(unitario),
		CostoNetoUnitario: neto,
	}, nil
}

// validarNeto: los impuestos solo suman, así que el neto va de cero al costo final.
func validarNeto(neto *dinero.Centavos, final dinero.Centavos) error {
	if neto != nil && (*neto < 0 || *neto > final) {
		return DatosInvalidos("El costo sin impuestos no puede superar el costo final.")
	}
	return nil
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

// ValidarDesglose exige que IVA y percepciones no sean negativos ni pasen el total que los incluye.
func ValidarDesglose(total dinero.Centavos, iva, percepciones *dinero.Centavos) error {
	resto := total
	for _, v := range []*dinero.Centavos{iva, percepciones} {
		if v == nil {
			continue
		}
		if *v < 0 || *v > resto {
			return DatosInvalidos("El IVA y las percepciones no pueden superar el total.")
		}
		resto -= *v
	}
	return nil
}

// DesgloseConBonificacion recibe IVA y percepciones calculados sobre la suma de las líneas (bruto) y los devuelve en
// proporción al total que queda después de la bonificación (RF-41, RN-08).
func DesgloseConBonificacion(bruto, total dinero.Centavos, iva, percepciones *dinero.Centavos) (*dinero.Centavos, *dinero.Centavos, error) {
	if err := ValidarDesglose(bruto, iva, percepciones); err != nil {
		return nil, nil, err
	}
	if total == bruto || (iva == nil && percepciones == nil) {
		return iva, percepciones, nil
	}
	pesos := []dinero.Centavos{0, 0, bruto}
	for i, v := range []*dinero.Centavos{iva, percepciones} {
		if v != nil {
			pesos[i], pesos[2] = *v, pesos[2]-*v
		}
	}
	partes, err := dinero.Prorratear(total, pesos)
	if err != nil {
		return nil, nil, err
	}
	if iva != nil {
		iva = &partes[0]
	}
	if percepciones != nil {
		percepciones = &partes[1]
	}
	return iva, percepciones, nil
}
