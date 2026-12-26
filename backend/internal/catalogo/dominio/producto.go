package dominio

import (
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// Tipo de producto (7.2).
type Tipo string

// Tipos de PRODUCTO.tipo.
const (
	TipoNormal      Tipo = "NORMAL"
	TipoPrecioLibre Tipo = "PRECIO_LIBRE"
	TipoPesable     Tipo = "PESABLE"
)

// Valido dice si el tipo es uno de los de 7.2.
func (t Tipo) Valido() bool {
	return t == TipoNormal || t == TipoPrecioLibre || t == TipoPesable
}

// Rangos reservados (RN-20).
const (
	MaxReferencia = 20
	PLUMinimo     = 100
	PLUMaximo     = 399
)

// DatosProducto es lo que se escribe de un producto (PUT completo).
// Los punteros nil son "no aplica" (NULL en la base).
type DatosProducto struct {
	Referencia          *string
	Nombre              string
	Marca               *string
	CategoriaID         int64
	ProveedorID         *int64 // opcional (RF-66)
	Tipo                Tipo
	CodigoGenerico      *string
	PLU                 *int64
	CostoCentavos       dinero.Centavos
	PrecioVentaCentavos *dinero.Centavos
	PrecioKgCentavos    *dinero.Centavos
	MargenEstimadoPB    *dinero.PuntosBasicos
	// ControlaStock es la marca propia de stock (RF-19, T-PC6-04): nil = conserva (alta: false).
	ControlaStock *bool
	// StockExcluido es «No controlar»: el producto queda fuera aunque su categoría controle
	// (RF-19, T-NUE-27); nil = conserva.
	StockExcluido *bool
	// Contenido neto opcional (RF-16, 7.2): 1 = 1 g o 1 ml; las dos o ninguna; solo en NORMAL.
	// ContenidoEnPedido dice si el pedido trae el par (null y null lo saca); false = en un alta no
	// lleva y en una modificación se conserva el guardado. En un producto leído lleva el valor guardado.
	ContenidoMilesimas *int64
	UnidadContenido    *string
	ContenidoEnPedido  bool
	// ConfirmarGrupo es la confirmación del Dueño al cambiar el precio o el costo de un producto agrupado
	// (RF-93): sin ella, ModificarProducto da ErrConfirmarGrupo. Solo es un dato del pedido: no se guarda.
	ConfirmarGrupo bool
	// Costo sin impuestos y ids de impuesto_compra que se le suman (RF-92); nil = el costo es el final.
	CostoNetoCentavos *dinero.Centavos
	CostoImpuestosIDs []int64
	// CostoPorcentajes son los porcentajes sueltos sobre el costo neto, en vez de los impuestos con
	// nombre (RF-92, T-NUE-26); nil = no se usan.
	CostoPorcentajes *PorcentajesCosto
}

// PorcentajesCosto son el IVA y los otros impuestos de un costo, escritos en la ficha.
type PorcentajesCosto struct {
	IVAPB   dinero.PuntosBasicos
	OtrosPB dinero.PuntosBasicos
}

// Unidades del contenido neto y su tope (1.000.000 g o ml).
const (
	UnidadGramos          = "G"
	UnidadMililitros      = "ML"
	MaxContenidoMilesimas = 1_000_000
)

const (
	msgContenidoPar      = "Cargá el contenido y su unidad, o ninguno."
	msgContenidoInvalido = "El contenido neto no es válido."
	msgContenidoTipo     = "El contenido neto va solo en productos por unidad."
	// MsgContenidoAPesable lo usa el servicio al pasar a pesable un producto que ya lo tiene.
	MsgContenidoAPesable = "Sacá el contenido neto antes de pasarlo a pesable."
)

// validarContenido controla el contenido neto pedido (solo si vino en el pedido).
func validarContenido(d DatosProducto) error {
	if !d.ContenidoEnPedido {
		return nil
	}
	if (d.ContenidoMilesimas == nil) != (d.UnidadContenido == nil) {
		return DatosInvalidos(msgContenidoPar)
	}
	if d.ContenidoMilesimas == nil {
		return nil
	}
	if *d.ContenidoMilesimas < 1 || *d.ContenidoMilesimas > MaxContenidoMilesimas ||
		(*d.UnidadContenido != UnidadGramos && *d.UnidadContenido != UnidadMililitros) {
		return DatosInvalidos(msgContenidoInvalido)
	}
	if d.Tipo != TipoNormal {
		return DatosInvalidos(msgContenidoTipo)
	}
	return nil
}

// Opciones de «control_stock» de un producto (RF-19).
const (
	StockSegunCategoria = "categoria"
	StockSiempre        = "siempre"
	StockNoControlar    = "no_controlar"
)

// ModoStock es la opción elegida para el producto.
func (p Producto) ModoStock() string {
	switch {
	case p.StockExcluido:
		return StockNoControlar
	case p.ControlaStock:
		return StockSiempre
	}
	return StockSegunCategoria
}

// Producto es un PRODUCTO guardado (7.2), sin las columnas de etapas futuras.
type Producto struct {
	// StockMinimo es «Avisar con» (RF-18, RF-19): con ese stock o menos aparece en Reposición; nil = sin aviso.
	StockMinimo *dinero.Milesimas
	ID          int64
	DatosProducto
	CostoReal           bool
	PrecioActualizadoEn time.Time
	Activo              bool
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           *time.Time
	// FotoPath es el nombre del archivo de la foto en la carpeta de fotos (RF-56); nil = sin foto.
	FotoPath *string

	// Stock opcional (RF-19, RN-05, T-PC6-04). ControlaStock es la marca propia leída de la base (tapa a
	// DatosProducto.ControlaStock, que es el pedido de escritura). StockMilesimas es el saldo guardado;
	// CategoriaControlaStock, la marca de su categoría; ControlaStockEfectivo lo calcula el servicio con el global.
	ControlaStock          bool
	StockMilesimas         dinero.Milesimas
	CategoriaControlaStock bool
	StockExcluido          bool
	ControlaStockEfectivo  bool
	// VenceEl es el día de vencimiento "AAAA-MM-DD" (RF-36); nil = sin fecha.
	VenceEl *string
	// GrupoPrecioID y GrupoPrecio son el grupo de precio del producto (RF-93); nil = sin grupo. Solo
	// lectura: la pertenencia la escribe el servicio de grupos, nunca ActualizarProducto.
	GrupoPrecioID *int64
	GrupoPrecio   *GrupoDeProducto
}

// DiasPorVencer es la ventana de «Vence pronto»: lo ya vencido y lo que vence de hoy a esos días (RF-36).
const DiasPorVencer = 7

// ValidarVenceEl revisa la fecha de vencimiento "AAAA-MM-DD"; nil o vacía = sin fecha. Acepta fechas
// pasadas: el producto queda como vencido.
func ValidarVenceEl(v *string) (*string, error) {
	if v == nil {
		return nil, nil
	}
	s := strings.TrimSpace(*v)
	if s == "" {
		return nil, nil
	}
	t, ok := parseDia(s)
	if !ok || t.Year() < 2000 || t.Year() > 2100 {
		return nil, DatosInvalidos("Esa fecha de vencimiento no es válida.")
	}
	return &s, nil
}

// VenceHasta es el último día "AAAA-MM-DD" que entra en «Vence pronto».
func VenceHasta(ahora time.Time) string {
	return DiaLocal(ahora.AddDate(0, 0, DiasPorVencer))
}

// Precios devuelve los importes del producto que llevan historial.
func (d DatosProducto) Precios() Precios {
	return Precios{
		CostoCentavos:       d.CostoCentavos,
		PrecioVentaCentavos: d.PrecioVentaCentavos,
		PrecioKgCentavos:    d.PrecioKgCentavos,
	}
}

// ConPrecios devuelve una copia de d con los precios reemplazados.
func (d DatosProducto) ConPrecios(p Precios) DatosProducto {
	d.CostoCentavos = p.CostoCentavos
	d.PrecioVentaCentavos = p.PrecioVentaCentavos
	d.PrecioKgCentavos = p.PrecioKgCentavos
	return d
}

// soloDigitos dice si s tiene solo dígitos ASCII (y al menos uno).
func soloDigitos(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// esGenerico dice si s tiene la forma de un código genérico (01–09).
func esGenerico(s string) bool {
	return len(s) == 2 && s[0] == '0' && s[1] >= '1' && s[1] <= '9'
}

// esPLU dice si s tiene la forma de un PLU (tres dígitos, 100–399).
func esPLU(s string) bool {
	return len(s) == 3 && soloDigitos(s) && s[0] >= '1' && s[0] <= '3'
}

// ValidarReferencia exige de 1 a 20 dígitos fuera de los rangos reservados
// por cantidad de dígitos: 01–09 (genéricos) y 100–399 (PLU). RN-20.
func ValidarReferencia(ref string) error {
	if !soloDigitos(ref) || len(ref) > MaxReferencia {
		return DatosInvalidos("La referencia lleva solo números, hasta 20.")
	}
	if esGenerico(ref) {
		return DatosInvalidos("De 01 a 09 son códigos genéricos: usá otra referencia.")
	}
	if esPLU(ref) {
		return DatosInvalidos("De 100 a 399 son PLU de pesables: usá otra referencia.")
	}
	return nil
}

// ValidarProducto recorta nombre y marca y aplica las reglas por tipo
// (criterios 6, 16 y 18; RN-17; RN-20). Una marca en blanco queda nil.
func ValidarProducto(d DatosProducto) (DatosProducto, error) {
	n, err := ValidarNombre(d.Nombre)
	if err != nil {
		return d, err
	}
	d.Nombre = n
	if d.Marca != nil {
		m := strings.TrimSpace(*d.Marca)
		if utf8.RuneCountInString(m) > MaxMarca {
			return d, DatosInvalidos("La marca es muy larga (hasta 60 letras).")
		}
		if m == "" {
			d.Marca = nil
		} else {
			d.Marca = &m
		}
	}
	if d.Referencia != nil {
		if err := ValidarReferencia(*d.Referencia); err != nil {
			return d, err
		}
	}
	if d.CategoriaID <= 0 {
		return d, DatosInvalidos("Falta la categoría.")
	}
	if d.ProveedorID != nil && *d.ProveedorID <= 0 {
		return d, DatosInvalidos("Ese proveedor no existe.")
	}
	if d.CostoCentavos < 0 ||
		(d.PrecioVentaCentavos != nil && *d.PrecioVentaCentavos < 0) ||
		(d.PrecioKgCentavos != nil && *d.PrecioKgCentavos < 0) {
		return d, DatosInvalidos("Los importes no pueden ser negativos.")
	}
	if d.CostoCentavos > dinero.MaxImporteCentavos ||
		(d.PrecioVentaCentavos != nil && *d.PrecioVentaCentavos > dinero.MaxImporteCentavos) ||
		(d.PrecioKgCentavos != nil && *d.PrecioKgCentavos > dinero.MaxImporteCentavos) {
		return d, DatosInvalidos("Los importes no pueden superar $100.000.000.")
	}
	if d.MargenEstimadoPB != nil {
		if err := ValidarMargen(*d.MargenEstimadoPB); err != nil {
			return d, err
		}
	}
	if d.CodigoGenerico != nil && !esGenerico(*d.CodigoGenerico) {
		return d, DatosInvalidos("El código genérico va de 01 a 09.")
	}
	if d.PLU != nil && (*d.PLU < PLUMinimo || *d.PLU > PLUMaximo) {
		return d, DatosInvalidos("El PLU va de 100 a 399.")
	}
	if err := validarContenido(d); err != nil {
		return d, err
	}
	return d, validarTipo(d)
}

// validarTipo aplica las reglas de cada tipo (criterio 6).
func validarTipo(d DatosProducto) error {
	switch d.Tipo {
	case TipoNormal:
		switch {
		case d.PrecioVentaCentavos == nil:
			return DatosInvalidos("Falta el precio.")
		case d.CodigoGenerico != nil:
			return DatosInvalidos("Solo los de precio libre llevan código genérico.")
		case d.PLU != nil:
			return DatosInvalidos("Solo los pesables llevan PLU.")
		case d.PrecioKgCentavos != nil:
			return DatosInvalidos("Solo los pesables llevan precio por kilo.")
		}
	case TipoPrecioLibre:
		switch {
		case d.CodigoGenerico == nil:
			return DatosInvalidos("Falta el código genérico (01 a 09).")
		case d.MargenEstimadoPB == nil:
			return DatosInvalidos("Falta el margen estimado.")
		case d.PrecioVentaCentavos != nil || d.PrecioKgCentavos != nil:
			return DatosInvalidos("Un producto de precio libre no lleva precio.")
		case d.PLU != nil:
			return DatosInvalidos("Solo los pesables llevan PLU.")
		}
	case TipoPesable:
		switch {
		case d.PLU == nil:
			return DatosInvalidos("Falta el PLU (100 a 399).")
		case d.PrecioKgCentavos == nil:
			return DatosInvalidos("Falta el precio por kilo.")
		case d.PrecioVentaCentavos != nil:
			return DatosInvalidos("Un pesable lleva precio por kilo, no por unidad.")
		case d.CodigoGenerico != nil:
			return DatosInvalidos("Solo los de precio libre llevan código genérico.")
		}
	default:
		return DatosInvalidos("El tipo tiene que ser NORMAL, PRECIO_LIBRE o PESABLE.")
	}
	return nil
}
