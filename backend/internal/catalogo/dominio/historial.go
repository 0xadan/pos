package dominio

import (
	"time"

	"pos/backend/internal/shared/dinero"
)

// CampoPrecio es HISTORIAL_PRECIO.campo (7.2).
type CampoPrecio string

// Campos con historial.
const (
	CampoPrecioVenta CampoPrecio = "PRECIO"
	CampoPrecioKg    CampoPrecio = "PRECIO_KG"
	CampoCosto       CampoPrecio = "COSTO"
)

// OrigenPrecio es HISTORIAL_PRECIO.origen (7.2).
type OrigenPrecio string

// Orígenes de un cambio de precio. Por HTTP siempre es MANUAL.
const (
	OrigenManual        OrigenPrecio = "MANUAL"
	OrigenAumentoMasivo OrigenPrecio = "AUMENTO_MASIVO"
	OrigenCompra        OrigenPrecio = "COMPRA"
	OrigenImportacion   OrigenPrecio = "IMPORTACION"
	OrigenBoletaIA      OrigenPrecio = "BOLETA_IA"
)

// Valido dice si el origen es uno de los cinco de 7.2.
func (o OrigenPrecio) Valido() bool {
	switch o {
	case OrigenManual, OrigenAumentoMasivo, OrigenCompra, OrigenImportacion, OrigenBoletaIA:
		return true
	}
	return false
}

// Precios son los importes de un producto que llevan historial. nil = no aplica.
type Precios struct {
	CostoCentavos       dinero.Centavos
	PrecioVentaCentavos *dinero.Centavos
	PrecioKgCentavos    *dinero.Centavos
}

// PreciosACambiar es lo que pide CambiarPrecios (importador, aumento
// masivo, compras): nil = ese importe no se modifica (ADR 0007).
type PreciosACambiar struct {
	CostoCentavos       *dinero.Centavos
	PrecioVentaCentavos *dinero.Centavos
	PrecioKgCentavos    *dinero.Centavos
}

// Con devuelve p con los importes enviados en pedido; los nil quedan igual.
func (p Precios) Con(pedido PreciosACambiar) Precios {
	if pedido.CostoCentavos != nil {
		p.CostoCentavos = *pedido.CostoCentavos
	}
	if pedido.PrecioVentaCentavos != nil {
		p.PrecioVentaCentavos = copiar(pedido.PrecioVentaCentavos)
	}
	if pedido.PrecioKgCentavos != nil {
		p.PrecioKgCentavos = copiar(pedido.PrecioKgCentavos)
	}
	return p
}

// CambioPrecio es un campo que cambió. nil = no aplicaba (cambio de tipo).
type CambioPrecio struct {
	Campo    CampoPrecio
	Anterior *dinero.Centavos
	Nuevo    *dinero.Centavos
}

// HistorialPrecio es una fila de HISTORIAL_PRECIO (RF-37).
type HistorialPrecio struct {
	ID                    int64
	ProductoID            int64
	UsuarioID             int64
	Campo                 CampoPrecio
	ValorAnteriorCentavos *dinero.Centavos
	ValorNuevoCentavos    *dinero.Centavos
	Origen                OrigenPrecio
	FechaHora             time.Time
	// CompraID es la compra que movió el precio o el costo; Compra*, Proveedor y Usuario solo al leer.
	CompraID     *int64
	CompraNumero *string
	Proveedor    string
	Usuario      string
}

// CambiosDePrecio devuelve un cambio por cada campo distinto entre antes y
// despues, en el orden PRECIO, PRECIO_KG, COSTO. Nada si no cambió ninguno.
func CambiosDePrecio(antes, despues Precios) []CambioPrecio {
	var cs []CambioPrecio
	if !iguales(antes.PrecioVentaCentavos, despues.PrecioVentaCentavos) {
		cs = append(cs, CambioPrecio{CampoPrecioVenta, copiar(antes.PrecioVentaCentavos), copiar(despues.PrecioVentaCentavos)})
	}
	if !iguales(antes.PrecioKgCentavos, despues.PrecioKgCentavos) {
		cs = append(cs, CambioPrecio{CampoPrecioKg, copiar(antes.PrecioKgCentavos), copiar(despues.PrecioKgCentavos)})
	}
	if antes.CostoCentavos != despues.CostoCentavos {
		a, n := antes.CostoCentavos, despues.CostoCentavos
		cs = append(cs, CambioPrecio{CampoCosto, &a, &n})
	}
	return cs
}

func iguales(a, b *dinero.Centavos) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func copiar(c *dinero.Centavos) *dinero.Centavos {
	if c == nil {
		return nil
	}
	v := *c
	return &v
}
