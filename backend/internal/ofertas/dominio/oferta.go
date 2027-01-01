// Package dominio contiene la entidad Oferta y el piso de margen (RF-14, RN-25).
// Es puro: sin base de datos ni red; todo el dinero va en enteros.
package dominio

import (
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// TipoOferta es el tipo de oferta (documento maestro 7.2).
type TipoOferta string

const (
	TipoPrecio   TipoOferta = "PRECIO"
	TipoCantidad TipoOferta = "CANTIDAD"
	TipoCombo    TipoOferta = "COMBO"
	TipoCruzada  TipoOferta = "CRUZADA"
	TipoEscalera TipoOferta = "ESCALERA"
	// TipoCategoria es un porcentaje sobre los productos de una categoría (ver participantes.go).
	TipoCategoria TipoOferta = "CATEGORIA"
	// TipoMonto es un porcentaje cuando la compra llega a un importe, sobre los productos que conservan su margen.
	TipoMonto TipoOferta = "MONTO"
)

// EnPorcentaje dice si la oferta es un porcentaje que pasa el piso producto por producto (RN-31): no tiene precios
// propios, no se fuerza con PIN y no se apaga entera.
func EnPorcentaje(t TipoOferta) bool { return t == TipoCategoria || t == TipoMonto }

// Rol de un producto dentro de la oferta.
type Rol string

const (
	RolItem        Rol = "ITEM"
	RolDisparador  Rol = "DISPARADOR"
	RolComplemento Rol = "COMPLEMENTO"
)

// Tipos de producto que entiende la oferta.
const (
	TipoProductoNormal      = "NORMAL"
	TipoProductoPesable     = "PESABLE"
	TipoProductoPrecioLibre = "PRECIO_LIBRE"
)

// ItemOferta es un producto de la oferta con los datos que hacen falta para
// validarla y evaluar el piso.
type ItemOferta struct {
	ProductoID           int64
	Nombre               string
	Rol                  Rol
	CantidadMilesimas    dinero.Milesimas // unidades (1000 = 1) o gramos (pesable: 1 = 1 g)
	TipoProducto         string
	PrecioNormalCentavos dinero.Centavos // por unidad o por kg
	CostoCentavos        dinero.Centavos // por unidad o por kg; vale solo si CostoReal
	CostoReal            bool
	MargenEstimadoPB     dinero.PuntosBasicos // margen del producto o de su categoría (RN-17)
	// Datos del cartel (RF-16): contenido neto (1 = 1 g o 1 ml; 0 = sin) con su unidad ("G", "ML") y el
	// primer código EAN-13/EAN-8 de unidad ("" = sin código). Solo los llena el adaptador de catálogo.
	ContenidoMilesimas int64
	UnidadContenido    string
	CodigoBarras       string
	// RubroNombre decide qué va en grande en el cartel de una oferta por kilo (propuesta 0130).
	RubroNombre string
	// CategoriaID es la categoría de hoy del producto (oferta por categoría).
	CategoriaID int64
	// Fuera es de una oferta por categoría leída para la caja: entró alguna vez y ya no participa (CP-135).
	Fuera bool
}

// DestacaCien dice si en grande van los 100 g y no el kilo: las ofertas por kilo de Fiambrería (propuesta 0130).
func (o Oferta) DestacaCien() bool {
	return o.PorKilo() && (strings.EqualFold(o.Items[0].RubroNombre, "Fiambrería") || strings.EqualFold(o.Items[0].RubroNombre, "Fiambreria"))
}

// PorKilo dice si es una oferta de precio de un producto por peso: el precio va por kilo (RN-18, propuesta 0130).
func (o Oferta) PorKilo() bool {
	return o.Tipo == TipoPrecio && len(o.Items) == 1 && o.Items[0].TipoProducto == TipoProductoPesable
}

// Oferta es la entidad; los ceros significan ausente.
type Oferta struct {
	Titulo            string
	Tipo              TipoOferta
	PrecioCentavos    dinero.Centavos // PRECIO, CANTIDAD (por N unidades), COMBO
	CantidadMinima    int64           // CANTIDAD: N
	DescuentoCentavos dinero.Centavos // CRUZADA, por juego
	DescuentoPB       dinero.PuntosBasicos
	MargenMinimoPB    dinero.PuntosBasicos
	VigenciaDesde     time.Time
	VigenciaHasta     time.Time
	// DiasSemana limita los días en que la caja la aplica (ver dias.go); 0 = todos.
	DiasSemana uint8
	Items      []ItemOferta
	// Grupo es el grupo de precio al que se aplica (propuesta 0144); en ese caso Items son sus productos.
	Grupo GrupoOferta
	// Escalones es de la oferta por escalera, ordenados; ahí PrecioCentavos, CantidadMinima y descuentos van en 0.
	Escalones []Escalon
	// CategoriaID es de la oferta por categoría (0 = sin): ahí el porcentaje es DescuentoPB e Items va vacío.
	CategoriaID int64
	// MontoMinimoCentavos es de la oferta por monto: desde qué importe vale (el porcentaje es DescuentoPB).
	MontoMinimoCentavos dinero.Centavos
	// Participantes son los productos que hoy entran en una oferta en porcentaje; solo los mira Evaluar.
	Participantes []ItemOferta
}

const (
	msgDescuento = "Indicá el descuento en pesos o en porcentaje, no los dos."
	msgPrecio    = "El precio de la oferta tiene que ser mayor a $0."
	msgRango     = "El descuento va de 0,01 % a 99,99 %."
)

// validarMonto: un importe y un porcentaje; sin productos, precios, grupo ni categoría (RF-14).
func (o Oferta) validarMonto() error {
	switch {
	case o.MontoMinimoCentavos <= 0:
		return &Error{Codigo: CodigoDatosInvalidos, Mensaje: "Escribí desde qué importe vale.", Campo: "monto_minimo_centavos"}
	case o.DescuentoPB <= 0 || o.DescuentoPB > 9999:
		return &Error{Codigo: CodigoDatosInvalidos, Mensaje: msgRango, Campo: "descuento_pb"}
	case o.CategoriaID != 0 || o.llevaOtrosDatos():
		return datosInvalidos("Una oferta por monto lleva solo el importe y el porcentaje.")
	}
	return nil
}

// llevaOtrosDatos dice si tiene algo de los tipos con precio: las de porcentaje no lo llevan.
func (o Oferta) llevaOtrosDatos() bool {
	return len(o.Items) != 0 || o.DeGrupo() || len(o.Escalones) != 0 || o.PrecioCentavos != 0 || o.CantidadMinima != 0 || o.DescuentoCentavos != 0
}

// validarCategoria: una categoría y un porcentaje; sin productos, precios ni grupo.
func (o Oferta) validarCategoria() error {
	switch {
	case o.CategoriaID <= 0:
		return &Error{Codigo: CodigoDatosInvalidos, Mensaje: "Elegí una categoría.", Campo: "categoria_id"}
	case o.DescuentoPB <= 0 || o.DescuentoPB > 9999:
		return &Error{Codigo: CodigoDatosInvalidos, Mensaje: msgRango, Campo: "descuento_pb"}
	case o.llevaOtrosDatos():
		return datosInvalidos("Una oferta por categoría lleva solo la categoría y el porcentaje.")
	}
	return nil
}

// Validar controla la forma de la oferta según su tipo, sin tocar la base.
func (o Oferta) Validar() error {
	if strings.TrimSpace(o.Titulo) == "" {
		return datosInvalidos("Poné un título.")
	}
	switch o.Tipo {
	case TipoPrecio, TipoCantidad, TipoCombo, TipoCruzada, TipoEscalera, TipoCategoria, TipoMonto:
	default:
		return datosInvalidos("Elegí un tipo de oferta válido.")
	}
	if !o.VigenciaHasta.After(o.VigenciaDesde) {
		return datosInvalidos("La vigencia tiene que terminar después de empezar.")
	}
	if o.MargenMinimoPB < 0 || o.MargenMinimoPB > 10_000 {
		return datosInvalidos("El margen mínimo va de 0 a 10000.")
	}
	if o.Tipo == TipoMonto {
		return o.validarMonto()
	}
	if o.MontoMinimoCentavos != 0 {
		return datosInvalidos("El importe mínimo solo va en una oferta por monto.")
	}
	if o.Tipo == TipoCategoria {
		return o.validarCategoria()
	}
	if o.CategoriaID != 0 {
		return datosInvalidos("La categoría solo va en una oferta por categoría.")
	}
	for _, it := range o.Items {
		if it.TipoProducto == TipoProductoPrecioLibre {
			return datosInvalidos("Un producto de precio libre no puede ir en una oferta.")
		}
	}
	if o.Tipo != TipoCruzada && o.Tipo != TipoPrecio && o.Tipo != TipoEscalera {
		for _, it := range o.Items {
			if it.TipoProducto == TipoProductoPesable {
				return datosInvalidos("Los productos por peso solo van en una oferta de precio o en una venta cruzada.")
			}
		}
	}
	if o.DeGrupo() {
		if o.Tipo != TipoPrecio && o.Tipo != TipoCantidad && o.Tipo != TipoEscalera {
			return datosInvalidos("Todo el grupo solo va en una oferta de precio o por cantidad.")
		}
		for _, it := range o.Items {
			if it.TipoProducto != TipoProductoNormal && o.Tipo != TipoEscalera { // la escalera lo dice con sus palabras
				return datosInvalidos("Los productos por peso no van en grupos de precio.")
			}
		}
	}
	if o.Tipo == TipoEscalera {
		return o.validarEscalera()
	}
	if len(o.Escalones) != 0 {
		return datosInvalidos("Los escalones solo van en una escalera.")
	}
	unidos := len(o.ComoUno().Items) // un grupo cuenta como un producto
	if o.Tipo != TipoCruzada && (o.DescuentoCentavos != 0 || o.DescuentoPB != 0) {
		return datosInvalidos(msgDescuento)
	}
	if o.Tipo != TipoCantidad && o.CantidadMinima != 0 {
		return datosInvalidos("La cantidad mínima solo va en una oferta por cantidad.")
	}
	switch o.Tipo {
	case TipoPrecio:
		if unidos != 1 {
			return datosInvalidos("Una oferta de precio lleva un solo producto.")
		}
		if o.PrecioCentavos <= 0 {
			return datosInvalidos(msgPrecio)
		}
	case TipoCantidad:
		if unidos != 1 || o.CantidadMinima < 2 {
			return datosInvalidos("Una oferta por cantidad lleva un producto y 2 o más unidades.")
		}
		if o.CantidadMinima > maxCantidadMinima {
			return datosInvalidos("Esa cantidad es demasiado grande.")
		}
		if o.PrecioCentavos <= 0 {
			return datosInvalidos(msgPrecio)
		}
	case TipoCombo:
		distintos := map[int64]bool{}
		for _, it := range o.Items {
			distintos[it.ProductoID] = true
		}
		if len(o.Items) < 2 || len(distintos) < 2 {
			return datosInvalidos("Un combo lleva al menos dos productos distintos.")
		}
		if o.PrecioCentavos <= 0 {
			return datosInvalidos(msgPrecio)
		}
	case TipoCruzada:
		var hayDisparador bool
		var complemento dinero.Centavos
		var hayComplemento bool
		for _, it := range o.Items {
			switch it.Rol {
			case RolDisparador:
				hayDisparador = true
			case RolComplemento:
				hayComplemento = true
				imp, err := dinero.ImporteLinea(it.PrecioNormalCentavos, it.CantidadMilesimas)
				if err != nil {
					return err
				}
				complemento += imp
			}
		}
		if !hayDisparador || !hayComplemento {
			return datosInvalidos("Una venta cruzada lleva al menos un disparador y un complemento.")
		}
		enPesos, enPB := o.DescuentoCentavos > 0, o.DescuentoPB > 0
		if o.PrecioCentavos != 0 || enPesos == enPB || o.DescuentoCentavos < 0 || o.DescuentoPB < 0 || o.DescuentoPB > 9999 {
			return datosInvalidos(msgDescuento)
		}
		if enPesos && o.DescuentoCentavos > complemento {
			return datosInvalidos("El descuento no puede ser mayor que el precio del complemento.")
		}
	}
	return nil
}
