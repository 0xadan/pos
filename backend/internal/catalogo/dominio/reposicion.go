package dominio

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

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
	// StockMilesimas es lo que queda en el local (nil si el producto no controla stock) y StockAvisoMilesimas
	// el límite de aviso, que es «Avisar con»: nil sin mínimo (RF-18, RF-19).
	StockMilesimas      *dinero.Milesimas
	StockAvisoMilesimas *dinero.Milesimas
	// StockMinimoMilesimas es «Avisar con»; si está, es el límite de aviso y con ese stock o menos el producto
	// entra en la lista aunque no se haya vendido (ADR 0086). nil sin control de stock.
	StockMinimoMilesimas *dinero.Milesimas
	// Anotado es la marca «Se acabó» vigente; nil si nadie lo anotó.
	Anotado *Faltante
}

// GrupoReposicion son los productos de un proveedor.
type GrupoReposicion struct {
	ProveedorID     int64
	ProveedorNombre string
	Activo          bool
	Telefono        *string
	Items           []ItemReposicion
	// Anotados son los productos con «Se acabó»; FueraDelBorrador, cuántos de esos le faltan al pedido en borrador.
	Anotados         int
	FueraDelBorrador int
	// Dias que se miraron en este proveedor; DesdeUltimaCompra si arrancan en su última compra.
	Dias              int
	DesdeUltimaCompra bool
}

// Reposicion es la lista sugerida de una ventana de días (fechas YYYY-MM-DD, día local, inclusivas).
type Reposicion struct {
	Dias int
	// DesdeUltimaCompra: la ventana arranca el día de la última compra al proveedor.
	DesdeUltimaCompra bool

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

// SugeridaEnPacks lleva lo sugerido a packs enteros, hacia arriba (RF-18): se pide como viene.
func SugeridaEnPacks(cantidad dinero.Milesimas, unidadesPorPack int64) dinero.Milesimas {
	if unidadesPorPack <= 1 || unidadesPorPack > MaxPackPedido || cantidad <= 0 {
		return cantidad
	}
	pack := dinero.Milesimas(unidadesPorPack * 1000)
	n := (cantidad + pack - 1) / pack
	return min(n, MaxCantidadPedido/pack) * pack
}

// DatosItemPedido es lo que carga el Dueño en un renglón del pedido.
type DatosItemPedido struct {
	ProductoID      int64
	Cantidad        dinero.Milesimas
	UnidadesPorPack int64
	// Sugerida es la cantidad que sugirió la lista; nil si el renglón es manual.
	Sugerida *dinero.Milesimas
	// Piezas: cuántas piezas se piden de un pesable; nil si se pide solo por peso.
	Piezas *int64
	// Motivo es por qué está en el pedido; vacío si se agregó a mano (RF-78).
	// Vacío no entra en la huella de un pedido del celular: así valen las claves de antes.
	Motivo MotivoPedido `json:",omitempty"`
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
	Piezas          *int64
	Motivo          MotivoPedido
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
	// Del proveedor, para el saludo y la fecha de llegada.
	ProveedorContacto   *string
	ProveedorDiasVisita *string
	// Lo que quedó al enviar (nil en un borrador y en los enviados antes de guardarlo).
	TotalEnviado  *dinero.Centavos
	ContactoEnvio *string
	MedioEnvio    *string
	Llega         *string // AAAA-MM-DD
	Encargado     bool    // se mandó al celular de quien compra (RF-78)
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
	// TotalEstimado: el guardado al enviar o, en un borrador, el de los costos de hoy.
	TotalEstimado *dinero.Centavos
	Llega         *string
	// Encargo: nil si no se mandó al celular de quien compra (RF-78).
	Encargo *ResumenEncargo
	// Recepcion: lo recibido con el celular que todavía no se cargó en una compra (RF-98); nil si no hay.
	Recepcion *ResumenRecepcion
}

// ResumenEncargo dice cómo va una compra encargada.
type ResumenEncargo struct {
	CompradorNombre string
	Respondidos     int64
	Terminada       bool
	ConCompra       bool // ya hay una compra sin anular de ese pedido
}

// UltimaCompra es la compra más nueva de un producto.
type UltimaCompra struct {
	ProveedorNombre       string
	Fecha                 string // AAAA-MM-DD
	CostoUnitarioCentavos dinero.Centavos
}

// Medios por los que se manda un pedido.
const (
	MedioWhatsApp = "WHATSAPP"
	MedioCopiado  = "COPIADO"
)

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
		if it.Piezas != nil && (*it.Piezas < 1 || *it.Piezas > 9999) {
			return DatosInvalidos("Las piezas no son válidas.")
		}
		if it.Motivo != "" && !it.Motivo.Valido() {
			return DatosInvalidos("El motivo no es válido.")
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
		if it.Piezas != nil {
			return DatosInvalidos("Solo los pesables se piden por pieza.")
		}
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
	Piezas          *int64
}

// TotalPedido es la suma de costo × cantidad de los renglones con costo; nil si ninguno lo tiene.
func TotalPedido(lineas []LineaTexto) (*dinero.Centavos, error) {
	var suma dinero.Centavos
	hay := false
	for _, l := range lineas {
		if l.UltimoCosto <= 0 {
			continue
		}
		importe, err := dinero.ImporteLinea(l.UltimoCosto, l.Cantidad)
		if err != nil || importe > dinero.MaxImporteCentavos || suma > dinero.MaxImporteCentavos-importe {
			return nil, DatosInvalidos("El total del pedido es demasiado grande.")
		}
		suma += importe
		hay = true
	}
	if !hay {
		return nil, nil
	}
	return &suma, nil
}

// TextoPedido arma el texto de WhatsApp (RF-90, CP-70): saludo, un renglón por producto y «Gracias.».
// Sin costos no hay ningún importe; con costos, cada renglón con costo lleva «último costo» y al final el
// total estimado. total es nil si ningún renglón tiene costo o si no se incluyen.
func TextoPedido(comercio, contacto string, incluyeCostos bool, lineas []LineaTexto) (texto string, total *dinero.Centavos, err error) {
	var b strings.Builder
	b.WriteString("Hola")
	if n := strings.Fields(contacto); len(n) > 0 {
		b.WriteString(" " + n[0])
	}
	b.WriteString(", te paso el pedido")
	if c := strings.TrimSpace(comercio); c != "" {
		b.WriteString(" de " + c)
	}
	b.WriteString(":")
	for _, l := range lineas {
		b.WriteString("\n• " + renglonTexto(l))
		if incluyeCostos && l.UltimoCosto > 0 {
			b.WriteString(", último costo " + dinero.FormatearPantalla(l.UltimoCosto))
		}
	}
	if incluyeCostos {
		if total, err = TotalPedido(lineas); err != nil {
			return "", nil, err
		}
		if total != nil {
			b.WriteString("\n\nTotal estimado: " + dinero.FormatearPantalla(*total))
		}
	}
	b.WriteString("\nGracias.")
	return b.String(), total, nil
}

// renglonTexto: «8 packs Coca» (múltiplo exacto del pack), «6 u. Salame», «9 kg Jamón» y, por pieza,
// «2 piezas Jamón (9 kg)».
func renglonTexto(l LineaTexto) string {
	if l.Tipo == TipoPesable {
		peso := decimalAR(int64(l.Cantidad)) + " kg"
		if l.Cantidad < 1000 {
			peso = strconv.FormatInt(int64(l.Cantidad), 10) + " g"
		}
		if l.Piezas != nil {
			return plural(*l.Piezas, "pieza", "piezas") + " " + l.Nombre + " (" + peso + ")"
		}
		return peso + " " + l.Nombre
	}
	if l.Cantidad%1000 == 0 && l.UnidadesPorPack > 1 && int64(l.Cantidad)/1000%l.UnidadesPorPack == 0 {
		return plural(int64(l.Cantidad)/1000/l.UnidadesPorPack, "pack", "packs") + " " + l.Nombre
	}
	return decimalAR(int64(l.Cantidad)) + " u. " + l.Nombre
}

func plural(n int64, uno, varios string) string {
	if n == 1 {
		return "1 " + uno
	}
	return strconv.FormatInt(n, 10) + " " + varios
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

var diasSemana = map[string]time.Weekday{
	"domingo": time.Sunday, "domingos": time.Sunday, "lunes": time.Monday, "martes": time.Tuesday, "miercoles": time.Wednesday, "miércoles": time.Wednesday,
	"jueves": time.Thursday, "viernes": time.Friday, "sabado": time.Saturday, "sábado": time.Saturday, "sabados": time.Saturday, "sábados": time.Saturday,
}

// ProximaVisita es el primer día posterior a desde que el proveedor visita, según su texto libre
// («martes y viernes»); nil si el texto no nombra ningún día. desde ya viene en hora local.
func ProximaVisita(diasVisita string, desde time.Time) *string {
	visita := map[time.Weekday]bool{}
	for _, p := range strings.FieldsFunc(strings.ToLower(diasVisita), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if d, ok := diasSemana[p]; ok {
			visita[d] = true
		}
	}
	for i := 1; i <= 7; i++ {
		if f := desde.AddDate(0, 0, i); visita[f.Weekday()] {
			t := f.Format(time.DateOnly)
			return &t
		}
	}
	return nil
}
