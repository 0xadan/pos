package dominio

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Lista de reposición y pedidos al proveedor (T-PC6-02, RF-18, RF-90, CP-70, ADR 0064).

// Topes de un pedido (RNF-12: enteros acotados).
const (
	MaxCantidadPedido        dinero.Milesimas = 999_999_999
	MaxPackPedido            int64            = 9999
	MaxItemsPedido                            = 500
	DiasReposicionPorDefecto                  = 7
	DiasReposicionMaximo                      = 90
)

// EstadoPedido es PEDIDO_PROVEEDOR.estado (7.2). Es una columna simple, no una máquina de 7.4.
type EstadoPedido string

// Estados del pedido. RECIBIDO y ANULADO los usa T-PC6-03.
const (
	PedidoBorrador EstadoPedido = "BORRADOR"
	PedidoEnviado  EstadoPedido = "ENVIADO"
	PedidoRecibido EstadoPedido = "RECIBIDO"
	PedidoAnulado  EstadoPedido = "ANULADO"
)

// Valido dice si es uno de los cuatro estados.
func (e EstadoPedido) Valido() bool {
	return e == PedidoBorrador || e == PedidoEnviado || e == PedidoRecibido || e == PedidoAnulado
}

// ItemReposicion es un producto de la lista sugerida: lo vendido en la ventana, neto de devoluciones y en unidades.
type ItemReposicion struct {
	ProductoID      int64
	Nombre          string
	Marca           *string
	Tipo            Tipo
	RubroID         int64
	RubroNombre     string
	CategoriaID     int64
	CategoriaNombre string
	// Vendido son las milésimas vendidas (cantidad - devuelto) × pack; Sugerida es lo mismo (RF-18).
	Vendido          dinero.Milesimas
	CantidadSugerida dinero.Milesimas
	Tickets          int64
	UnidadesPorPack  int64
	UltimoCosto      dinero.Centavos
	CostoReal        bool
	// StockMilesimas es lo que queda en el local y StockAvisoMilesimas el límite de aviso (RF-18, RF-19);
	// nil si el producto no controla stock. Sin «Avisar con», el aviso es lo vendido en la ventana: con menos que eso
	// no alcanza para otro período igual.
	StockMilesimas      *dinero.Milesimas
	StockAvisoMilesimas *dinero.Milesimas
	// StockMinimoMilesimas es «Avisar con»; si está, es el límite de aviso y con ese stock o menos el producto
	// entra en la lista aunque no se haya vendido (ADR 0086). nil sin control de stock.
	StockMinimoMilesimas *dinero.Milesimas
}

// GrupoReposicion son los productos de un proveedor.
type GrupoReposicion struct {
	ProveedorID     int64
	ProveedorNombre string
	Activo          bool
	Telefono        *string
	Items           []ItemReposicion
}

// Reposicion es la lista sugerida de una ventana de días (fechas YYYY-MM-DD, día local, inclusivas).
type Reposicion struct {
	Dias         int
	DesdeFecha   string
	HastaFecha   string
	Grupos       []GrupoReposicion
	SinProveedor []ItemReposicion
}

// SugeridaPorMinimo es lo que falta para volver a «Avisar con», al menos una unidad (o un kilo); un
// producto normal se pide en unidades enteras.
func SugeridaPorMinimo(minimo, saldo dinero.Milesimas, tipo Tipo) dinero.Milesimas {
	falta := max(minimo-saldo, 1000)
	if tipo == TipoNormal {
		falta = (falta + 999) / 1000 * 1000
	}
	return min(falta, MaxCantidadPedido/1000*1000)
}

// DatosItemPedido es lo que carga el Dueño en un renglón del pedido.
type DatosItemPedido struct {
	ProductoID      int64
	Cantidad        dinero.Milesimas
	UnidadesPorPack int64
	// Sugerida es la cantidad que sugirió la lista; nil si el renglón es manual.
	Sugerida *dinero.Milesimas
}

// DatosPedido es el cuerpo de un borrador (alta y reemplazo completo).
type DatosPedido struct {
	ProveedorID   int64
	IncluyeCostos bool
	Items         []DatosItemPedido
}

// ItemPedido es un renglón guardado. UltimoCosto solo se informa en BORRADOR (en ENVIADO el texto es lo que vale).
type ItemPedido struct {
	ID              int64
	ProductoID      int64
	Tipo            Tipo
	Descripcion     string
	Cantidad        dinero.Milesimas
	UnidadesPorPack int64
	Sugerida        *dinero.Milesimas
	UltimoCosto     *dinero.Centavos
}

// Pedido es PEDIDO_PROVEEDOR con sus renglones.
type Pedido struct {
	ID                int64
	ProveedorID       int64
	ProveedorNombre   string
	ProveedorTelefono *string
	UsuarioID         int64
	UsuarioNombre     string
	Estado            EstadoPedido
	IncluyeCostos     bool
	TextoEnviado      *string
	EnviadoEn         *time.Time
	CerradoEn         *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
	Items             []ItemPedido
}

// ResumenPedido es una fila del historial de pedidos.
type ResumenPedido struct {
	ID              int64
	ProveedorID     int64
	ProveedorNombre string
	Telefono        *string
	UsuarioID       int64
	UsuarioNombre   string
	Estado          EstadoPedido
	IncluyeCostos   bool
	CantidadItems   int64
	EnviadoEn       *time.Time
	CerradoEn       *time.Time
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// ValidarPedido revisa la forma de un borrador: proveedor, renglones sin repetir y rangos. El tipo de
// cada producto se revisa con ValidarItemPedido.
func ValidarPedido(d DatosPedido) error {
	if d.ProveedorID <= 0 {
		return DatosInvalidos("Elegí un proveedor.")
	}
	if len(d.Items) == 0 {
		return DatosInvalidos("Cargá al menos un producto.")
	}
	if len(d.Items) > MaxItemsPedido {
		return DatosInvalidos(fmt.Sprintf("Un pedido no puede tener más de %d productos.", MaxItemsPedido))
	}
	vistos := make(map[int64]bool, len(d.Items))
	for _, it := range d.Items {
		if it.ProductoID <= 0 {
			return DatosInvalidos("Ese producto no es válido.")
		}
		if vistos[it.ProductoID] {
			return DatosInvalidos("Hay un producto repetido en el pedido.")
		}
		vistos[it.ProductoID] = true
		if it.Cantidad < 1 || it.Cantidad > MaxCantidadPedido {
			return DatosInvalidos("La cantidad no es válida.")
		}
		if it.UnidadesPorPack < 1 || it.UnidadesPorPack > MaxPackPedido {
			return DatosInvalidos("Las unidades por pack no son válidas.")
		}
		if it.Sugerida != nil && (*it.Sugerida < 1 || *it.Sugerida > MaxCantidadPedido) {
			return DatosInvalidos("La cantidad sugerida no es válida.")
		}
	}
	return nil
}

// ValidarItemPedido revisa un renglón contra el tipo de su producto: un precio libre no se repone,
// un normal se pide en unidades enteras y un pesable no lleva pack.
func ValidarItemPedido(tipo Tipo, it DatosItemPedido) error {
	switch tipo {
	case TipoNormal:
		if it.Cantidad%1000 != 0 {
			return DatosInvalidos("Ese producto se pide en unidades enteras.")
		}
	case TipoPesable:
		if it.UnidadesPorPack != 1 {
			return DatosInvalidos("Un producto pesable no lleva pack.")
		}
	default:
		return DatosInvalidos("Ese producto no se puede pedir.")
	}
	return nil
}

// LineaTexto es un renglón del texto de WhatsApp. UltimoCosto es por unidad (por kg en un pesable).
type LineaTexto struct {
	Nombre          string
	Tipo            Tipo
	Cantidad        dinero.Milesimas
	UnidadesPorPack int64
	UltimoCosto     dinero.Centavos
}

// TextoPedido arma el texto de WhatsApp (RF-90, CP-70, ADR 0064). Sin costos no hay ningún importe;
// con costos, cada renglón con costo lleva «último costo» y al final el total estimado, que es la suma de
// costo × cantidad (el pack solo se muestra). total es nil si ningún renglón tiene costo.
func TextoPedido(comercio string, fecha time.Time, incluyeCostos bool, lineas []LineaTexto) (texto string, total *dinero.Centavos, err error) {
	var b strings.Builder
	titulo := "Pedido " + fecha.Format("02/01/2006")
	if c := strings.TrimSpace(comercio); c != "" {
		titulo = c + " — " + titulo
	}
	b.WriteString(titulo)
	var suma dinero.Centavos
	conCosto := false
	for _, l := range lineas {
		b.WriteString("\n- ")
		b.WriteString(l.Nombre)
		b.WriteString(" x ")
		b.WriteString(cantidadTexto(l))
		if incluyeCostos && l.UltimoCosto > 0 {
			importe, err := dinero.ImporteLinea(l.UltimoCosto, l.Cantidad)
			if err != nil {
				return "", nil, DatosInvalidos("El total del pedido es demasiado grande.")
			}
			if importe > dinero.MaxImporteCentavos || suma > dinero.MaxImporteCentavos-importe {
				return "", nil, DatosInvalidos("El total del pedido es demasiado grande.")
			}
			suma += importe
			conCosto = true
			b.WriteString(", último costo " + dinero.FormatearPantalla(l.UltimoCosto))
		}
	}
	if incluyeCostos && conCosto {
		b.WriteString("\n\nTotal estimado: " + dinero.FormatearPantalla(suma))
		total = &suma
	}
	return b.String(), total, nil
}

// cantidadTexto: unidades enteras («36»), bultos si es múltiplo exacto del pack, y pesables en g o kg.
func cantidadTexto(l LineaTexto) string {
	if l.Tipo == TipoPesable {
		if l.Cantidad < 1000 {
			return strconv.FormatInt(int64(l.Cantidad), 10) + " g"
		}
		return decimalAR(int64(l.Cantidad)) + " kg"
	}
	if l.Cantidad%1000 != 0 {
		return decimalAR(int64(l.Cantidad))
	}
	unidades := int64(l.Cantidad) / 1000
	s := strconv.FormatInt(unidades, 10)
	if l.UnidadesPorPack > 1 && unidades%l.UnidadesPorPack == 0 {
		s += fmt.Sprintf(" (%d bultos x %d)", unidades/l.UnidadesPorPack, l.UnidadesPorPack)
	}
	return s
}

// decimalAR escribe milésimas con coma y sin ceros de sobra («1,5», «2»).
func decimalAR(m int64) string {
	ent, dec := m/1000, m%1000
	if dec == 0 {
		return strconv.FormatInt(ent, 10)
	}
	d := strings.TrimRight(fmt.Sprintf("%03d", dec), "0")
	return strconv.FormatInt(ent, 10) + "," + d
}
