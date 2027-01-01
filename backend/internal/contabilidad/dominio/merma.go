package dominio

import (
	"strings"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// TipoMerma distingue una pérdida de un consumo del local (RF-51).
type TipoMerma string

const (
	TipoMermaPerdida   TipoMerma = "MERMA"
	TipoConsumoInterno TipoMerma = "CONSUMO_INTERNO"
)

// MaxMotivoMerma es el largo máximo del motivo.
const MaxMotivoMerma = 120

// MaxCantidadMerma es el tope de una baja: 1.000.000 de unidades o kilos (en milésimas).
const MaxCantidadMerma dinero.Milesimas = 1_000_000_000

// Errores de mermas y consumo interno.
var (
	ErrTipoMerma        = &Error{CodigoDatosInvalidos, "El tipo tiene que ser merma o consumo interno."}
	ErrCantidadMerma    = &Error{CodigoDatosInvalidos, "La cantidad tiene que ser mayor a cero."}
	ErrCantidadEntera   = &Error{CodigoDatosInvalidos, "Este producto se cuenta por unidad: poné una cantidad entera."}
	ErrMotivoMerma      = &Error{CodigoDatosInvalidos, "Escribí el motivo."}
	ErrMotivoMermaLargo = &Error{CodigoDatosInvalidos, "El motivo puede tener hasta 120 caracteres."}
	ErrProductoMerma    = &Error{CodigoDatosInvalidos, "Elegí un producto."}
	ErrProductoNoExiste = &Error{CodigoNoExiste, "Ese producto no existe."}
	ErrProductoInactivo = &Error{"producto_inactivo", "Ese producto está dado de baja."}
	ErrProductoSinStock = &Error{"producto_no_aplica", "Ese producto no se puede dar de baja: es de precio libre."}
	ErrImpresionMermas  = &Error{"no_disponible", "No se pudo imprimir el informe. Revisá la impresora y probá de nuevo."}
	ErrPeriodoMerma     = &Error{CodigoDatosInvalidos, "El período tiene que ser fechas AAAA-MM-DD, con «desde» no posterior a «hasta»."}
)

// ParsearTipoMerma valida el tipo.
func ParsearTipoMerma(s string) (TipoMerma, error) {
	switch t := TipoMerma(s); t {
	case TipoMermaPerdida, TipoConsumoInterno:
		return t, nil
	}
	return "", ErrTipoMerma
}

// ValidarMotivoMerma recorta y exige de 1 a 120 caracteres.
func ValidarMotivoMerma(m string) (string, error) {
	m = strings.TrimSpace(m)
	if m == "" {
		return "", ErrMotivoMerma
	}
	if utf8.RuneCountInString(m) > MaxMotivoMerma {
		return "", ErrMotivoMermaLargo
	}
	return m, nil
}

// ValidarCantidadMerma exige cantidad positiva y, si el producto es NORMAL (por unidad), entera.
func ValidarCantidadMerma(c dinero.Milesimas, porUnidad bool) error {
	if c <= 0 || c > MaxCantidadMerma {
		return ErrCantidadMerma
	}
	if porUnidad && c%1000 != 0 {
		return ErrCantidadEntera
	}
	return nil
}

// MermaConsumo es una baja de mercadería con el costo del momento (RF-51).
type MermaConsumo struct {
	ID            int64
	ProductoID    int64
	Producto      string
	Pesable       bool // tipo actual del producto (no el del momento de la baja)
	UsuarioID     int64
	Usuario       string
	Tipo          TipoMerma
	Cantidad      dinero.Milesimas
	CostoUnitario dinero.Centavos
	CostoReal     bool
	Motivo        string
	FechaHora     time.Time
	// ClaveSolicitud es la clave del envío; solo se usa al guardar (nil = sin clave).
	ClaveSolicitud *string
}

// Costo es la pérdida de esta baja: costo unitario × cantidad (RN-06, redondeo mitad lejos de cero).
func (m MermaConsumo) Costo() (dinero.Centavos, error) {
	return dinero.ImporteLinea(m.CostoUnitario, m.Cantidad)
}

// PedidoMerma es lo que carga el operador.
type PedidoMerma struct {
	ProductoID int64
	Tipo       TipoMerma
	Cantidad   dinero.Milesimas
	Motivo     string
	// ClaveSolicitud hace que repetir el envío devuelva la primera baja; nil = sin clave.
	ClaveSolicitud *string
}

// VistaPreviaMerma es lo que pasaría con un producto si se diera de baja. Stock y Queda son nil sin control de stock
// (Queda, también sin cantidad); Perdida, sin cantidad.
type VistaPreviaMerma struct {
	Stock, Queda *dinero.Milesimas
	Perdida      *dinero.Centavos
}

// ProductoMerma es lo que hace falta saber de un producto para darlo de baja.
type ProductoMerma struct {
	ControlaStock bool // marca propia o de la categoría; el interruptor general lo aplica el servicio
	Stock         dinero.Milesimas
	ID            int64
	Nombre        string
	Tipo          string
	Activo        bool
	Costo         dinero.Centavos
	CostoReal     bool
}

// ResumenMermas totaliza un período por tipo y por producto (RF-51, CP-15: la merma resta de la ganancia).
type ResumenMermas struct {
	Desde, Hasta  string
	CostoMerma    dinero.Centavos
	CostoConsumo  dinero.Centavos
	CostoTotal    dinero.Centavos
	CostoEstimado bool // alguna baja usó un costo estimado (no real)
	PorProducto   []MermaProducto
}

// MermaProducto es el total de un producto en el período.
type MermaProducto struct {
	ProductoID int64
	Producto   string
	Pesable    bool
	Tipo       TipoMerma
	Cantidad   dinero.Milesimas
	Costo      dinero.Centavos
}

// ParsearPeriodoMerma lee desde/hasta (AAAA-MM-DD, hora de Buenos Aires, ambos inclusivos) y devuelve el
// intervalo [desde, hasta+1 día) en UTC. Vacío: el mes en curso hasta hoy.
func ParsearPeriodoMerma(desde, hasta string, ahora time.Time) (d, h time.Time, ed, eh string, err error) {
	hoy := ahora.In(zonaBuenosAires)
	if desde == "" {
		desde = time.Date(hoy.Year(), hoy.Month(), 1, 0, 0, 0, 0, zonaBuenosAires).Format("2006-01-02")
	}
	if hasta == "" {
		hasta = hoy.Format("2006-01-02")
	}
	td, e1 := time.ParseInLocation("2006-01-02", desde, zonaBuenosAires)
	th, e2 := time.ParseInLocation("2006-01-02", hasta, zonaBuenosAires)
	if e1 != nil || e2 != nil || td.After(th) {
		return d, h, "", "", ErrPeriodoMerma
	}
	return td.UTC(), th.AddDate(0, 0, 1).UTC(), desde, hasta, nil
}

// ErrMermaNoExiste: la baja pedida no está.
var ErrMermaNoExiste = &Error{CodigoNoExiste, "Esa baja no existe."}
