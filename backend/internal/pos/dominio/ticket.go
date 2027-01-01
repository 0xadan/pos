package dominio

import (
	"math"
	"slices"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Límites del módulo pos.
const (
	MaxCodigo        = 20
	MaxMultiplicador = int64(1000)
	MaxGramosPesable = dinero.Milesimas(1_000_000)
)

// OrigenCodigo indica si la lectura vino del lector de barras o por teclado (RN-20).
type OrigenCodigo string

const (
	OrigenLector  OrigenCodigo = "lector"
	OrigenTeclado OrigenCodigo = "teclado"
)

// Valido indica si el origen es lector o teclado.
func (o OrigenCodigo) Valido() bool {
	return o == OrigenLector || o == OrigenTeclado
}

// DestinoBusqueda es el camino de búsqueda que ordena RN-20.
type DestinoBusqueda string

const (
	BuscarCodigoBarra            DestinoBusqueda = "CODIGO_BARRA"
	BuscarGenerico               DestinoBusqueda = "GENERICO"
	BuscarPLUReservado           DestinoBusqueda = "PLU_RESERVADO"
	BuscarCodigoBarraOReferencia DestinoBusqueda = "CODIGO_BARRA_O_REFERENCIA"
)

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

// ClasificarCodigo aplica las reglas de búsqueda de RN-20:
//   - Origen lector: busca únicamente en CODIGO_BARRA (no interpreta 01–09 ni 100–399).
//   - Origen teclado: 01–09 → genérico; 100–399 → PLU reservado; resto → CODIGO_BARRA y luego referencia.
func ClasificarCodigo(codigo string, origen OrigenCodigo) (DestinoBusqueda, error) {
	if !origen.Valido() {
		return "", DatosInvalidos("El origen del código no es válido.")
	}
	if !soloDigitos(codigo) || len(codigo) > MaxCodigo {
		return "", DatosInvalidos("El código lleva solo números, hasta 20 dígitos.")
	}
	if origen == OrigenLector {
		return BuscarCodigoBarra, nil
	}
	if len(codigo) == 2 && codigo[0] == '0' && codigo[1] >= '1' && codigo[1] <= '9' {
		return BuscarGenerico, nil
	}
	if len(codigo) == 3 && codigo[0] >= '1' && codigo[0] <= '3' {
		return BuscarPLUReservado, nil
	}
	return BuscarCodigoBarraOReferencia, nil
}

// ValidarMultiplicador exige un multiplicador entero N* en el rango 1..1000 (RF-27).
func ValidarMultiplicador(n int64) error {
	if n < 1 || n > MaxMultiplicador {
		return DatosInvalidos("El multiplicador tiene que ser un entero entre 1 y 1000.")
	}
	return nil
}

// ValidarCantidadNormal exige un entero positivo de unidades (en milésimas) para NORMAL.
func ValidarCantidadNormal(m dinero.Milesimas) error {
	if m < 1000 || m > dinero.Milesimas(MaxMultiplicador)*1000 || m%1000 != 0 {
		return DatosInvalidos("La cantidad tiene que ser un entero entre 1 y 1000.")
	}
	return nil
}

// TipoItem es ITEM_VENTA.tipo (7.2).
type TipoItem string

const (
	ItemProducto TipoItem = "PRODUCTO"
	ItemGenerico TipoItem = "GENERICO"
	ItemPesable  TipoItem = "PESABLE"
	ItemAjuste   TipoItem = "AJUSTE"
	ItemSena     TipoItem = "SENA"
	ItemEnvase   TipoItem = "ENVASE"
)

// ProductoTicket es la vista de producto que necesita pos para armar líneas de venta.
type ProductoTicket struct {
	ProductoID          int64
	RubroID             int64
	RubroNombre         string
	CategoriaNombre     string
	Nombre              string
	Tipo                string
	CodigoGenerico      *string
	PLU                 *int64
	PrecioVentaCentavos *dinero.Centavos
	PrecioKgCentavos    *dinero.Centavos
	CostoCentavos       dinero.Centavos
	CostoReal           bool
	UnidadesPorPack     int64
	PrecioPackCentavos  *dinero.Centavos
	VenceEl             string // AAAA-MM-DD; "" = sin fecha (RF-36)

	// T-PC5-01: la oferta que le toca a la línea que nace (ConOferta, RN-18).
	OfertaID   *int64
	OfertaTipo TipoOferta
	// apagadas son las ofertas apagadas que nombran al producto (lo anota ConOferta): la unidad nueva no se junta en
	// una línea que alguna de ellas ajusta.
	apagadas []int64

	// EnOferta es el precio de oferta que se muestra al lado del normal en las consultas (propuesta 0130); nil = no hay.
	EnOferta *PrecioOferta
	// PorCantidad es la oferta «2 por $3.500» que se muestra con el precio (propuesta 0146); nil = no hay.
	PorCantidad *PorCantidad
	// PorEscalera es el primer escalón que mejora el precio de hoy (RF-14); nil = no hay.
	PorEscalera *PorEscalera

	// T-PC4-01: solo el consultor V con una etiqueta de la balanza (RF-03).
	ImporteEtiquetaCentavos *dinero.Centavos
	GramosEtiquetaMilesimas *dinero.Milesimas

	// MontoOfertas son las ofertas por monto vigentes en las que participa al cargarlo (RN-31).
	MontoOfertas MarcasMonto

	// T-PC6-04 (RF-19): stock opcional. StockMilesimas vale solo si ControlaStockEfectivo.
	ControlaStockEfectivo bool
	StockMilesimas        dinero.Milesimas
}

// ItemVenta es una línea de ITEM_VENTA (7.2) con datos congelados al vender (RN-17).
type ItemVenta struct {
	ID          int64
	VentaID     int64
	ProductoID  *int64
	RubroID     *int64
	RubroNombre string // solo lectura: nombre del rubro para la insignia del ticket
	OfertaID    *int64
	OfertaTipo  TipoOferta // solo lectura: el tipo de la oferta de OfertaID ("" = sin oferta)
	// Solo lectura, en el AJUSTE de una oferta CANTIDAD o COMBO: lo que cuesta un juego y cuánto pide del producto de la
	// línea ajustada. Con eso se sabe cuántas veces entró (VecesDeOferta).
	OfertaPrecioCentavos   dinero.Centavos
	OfertaPideMilesimas    dinero.Milesimas
	VenceEl                string // solo lectura: la fecha de vencimiento de la ficha, AAAA-MM-DD ("" = sin fecha; RF-36)
	PorImporte             bool   // pesable cargado por importe o con una etiqueta que lo trae (RN-06)
	ItemAjustadoID         *int64
	Tipo                   TipoItem
	Descripcion            string
	CantidadMilesimas      dinero.Milesimas
	UnidadesPorPack        int64
	PrecioUnitarioCentavos dinero.Centavos
	ImporteCentavos        dinero.Centavos
	CostoUnitarioCentavos  dinero.Centavos
	CostoEstimado          bool
	DevueltoMilesimas      dinero.Milesimas
	TieneAjuste            bool
	CreatedAt              time.Time
	// MontoOfertas es la marca de la línea: en qué ofertas por monto participaba al cargarla.
	MontoOfertas MarcasMonto
	// La regla del descuento por monto, solo en su AJUSTE: la devolución usa esta (RN-18).
	MontoMinimoCentavos dinero.Centavos
	MontoDescuentoPB    dinero.PuntosBasicos
	// EnPausa: descuento a mano al total que hoy no suma porque el de monto es mayor. Cantidad e importe en 0; su valor
	// queda en PrecioUnitarioCentavos (negativo).
	EnPausa bool
}

// ClienteVenta es el resumen del cliente asignado al ticket de caja (RF-21, RF-71).
type ClienteVenta struct {
	ID             int64
	Nombre         string
	Telefono       *string
	LimiteCentavos dinero.Centavos
	SaldoCentavos  dinero.Centavos
	EstadoDeuda    string
}

// Venta es el ticket (7.2) con sus líneas y estado en curso.
type Venta struct {
	ID                 int64
	NumeroTicket       int64
	TurnoID            int64
	UsuarioID          int64
	DispositivoID      int64
	ClienteID          *int64
	Cliente            *ClienteVenta
	FechaHora          time.Time
	TotalBrutoCentavos dinero.Centavos
	AjustesCentavos    dinero.Centavos
	TotalFinalCentavos dinero.Centavos
	Estado             EstadoVenta
	FacturarManual     bool
	MotivoCancelacion  *string
	Nota               *string // nota corta del ticket (11.1)
	Sena               *string // para reconocerlo en espera (RF-02); no sale impresa
	CreatedAt          time.Time
	Items              []ItemVenta
	UltimoItemID       *int64
	// bajadas son los AJUSTE de oferta que anuló el último Supr de una unidad, como estaban: para una oferta apagada
	// siguen siendo «lo puesto» cuando se recalcula (RN-25). No se guarda.
	bajadas []ItemVenta
}

// OfertasBajadas son las ofertas que perdieron un AJUSTE en el último Supr de una unidad.
func (v *Venta) OfertasBajadas() []int64 {
	var ids []int64
	for _, a := range v.bajadas {
		ids = append(ids, *a.OfertaID)
	}
	return ids
}

// puestos son las líneas del ticket más lo que anuló el último Supr de una unidad. Solo para las apagadas.
func (v *Venta) puestos() []ItemVenta {
	return slices.Concat(v.Items, v.bajadas)
}

// AsignarCliente asigna o quita (nil) el cliente de una venta EnCurso (7.4, RF-21).
func (v *Venta) AsignarCliente(clienteID *int64) error {
	if v.Estado != VentaEnCurso {
		return ErrTransicionInvalida
	}
	if clienteID == nil {
		v.ClienteID = nil
		v.Cliente = nil
		return nil
	}
	id := *clienteID
	v.ClienteID = &id
	return nil
}

func multiplicarEnteros(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	return dinero.MultiplicarDividir(a, b, 1)
}

func sumarCentavos(a, b dinero.Centavos) (dinero.Centavos, error) {
	if (b > 0 && a > dinero.Centavos(math.MaxInt64)-b) || (b < 0 && a < dinero.Centavos(math.MinInt64)-b) {
		return 0, dinero.ErrDesborde
	}
	return a + b, nil
}

func mismaOferta(a, b *int64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func (v *Venta) siguienteItemID() int64 {
	var maxID int64
	for _, it := range v.Items {
		if it.ID > maxID {
			maxID = it.ID
		}
	}
	return maxID + 1
}

func (v *Venta) itemNoAjusteActivo(id int64) bool {
	for _, it := range v.Items {
		if it.ID == id && it.Tipo != ItemAjuste && it.CantidadMilesimas > 0 {
			return true
		}
	}
	return false
}

func (v *Venta) ultimoItemNoAjusteActivoID() *int64 {
	for i := len(v.Items) - 1; i >= 0; i-- {
		if v.Items[i].Tipo != ItemAjuste && v.Items[i].CantidadMilesimas > 0 {
			id := v.Items[i].ID
			return &id
		}
	}
	return nil
}

func (v *Venta) tieneItemsNoAjusteActivos() bool {
	if v == nil {
		return false
	}
	for _, it := range v.Items {
		if it.Tipo != ItemAjuste && it.CantidadMilesimas > 0 {
			return true
		}
	}
	return false
}

func (v *Venta) actualizarTieneAjuste(itemID int64) {
	tiene := false
	for _, it := range v.Items {
		// Solo cuentan los ajustes propios del cajero: el de una oferta no (RF-60).
		if it.Tipo == ItemAjuste && it.CantidadMilesimas > 0 && it.OfertaID == nil &&
			it.ItemAjustadoID != nil && *it.ItemAjustadoID == itemID {
			tiene = true
			break
		}
	}
	for i := range v.Items {
		if v.Items[i].ID == itemID {
			v.Items[i].TieneAjuste = tiene
			return
		}
	}
}

func (v *Venta) agregarItem(nuevo ItemVenta) (ItemVenta, error) {
	prevLen := len(v.Items)
	prevUlt := v.UltimoItemID
	v.Items = append(v.Items, nuevo)
	id := nuevo.ID
	v.UltimoItemID = &id
	if err := v.RecalcularTotales(); err != nil {
		v.Items = v.Items[:prevLen]
		v.UltimoItemID = prevUlt
		return ItemVenta{}, err
	}
	return nuevo, nil
}

// AgregarProducto suma un producto NORMAL (suelto o en pack RF-34) al ticket
// EnCurso, agrupando escaneos no consecutivos si agrupar es true (RF-60).
func (v *Venta) AgregarProducto(p ProductoTicket, multiplicador int64, agrupar bool, ahora time.Time) (ItemVenta, bool, error) {
	if v.Estado != VentaEnCurso {
		return ItemVenta{}, false, ErrTransicionInvalida
	}
	if err := ValidarMultiplicador(multiplicador); err != nil {
		return ItemVenta{}, false, err
	}
	if p.Tipo != "NORMAL" || p.PrecioVentaCentavos == nil {
		return ItemVenta{}, false, DatosInvalidos("Ese producto no se puede agregar por código.")
	}
	if *p.PrecioVentaCentavos < 0 {
		return ItemVenta{}, false, DatosInvalidos("El precio no puede ser negativo.")
	}
	if p.CostoCentavos < 0 {
		return ItemVenta{}, false, DatosInvalidos("El costo no puede ser negativo.")
	}

	unidadesPack := p.UnidadesPorPack
	if unidadesPack < 1 {
		unidadesPack = 1
	}

	var (
		cantidadAgregar      dinero.Milesimas
		unidadesPorPackLinea int64
		precioUnitario       dinero.Centavos
		costoUnitario        dinero.Centavos
	)
	if p.PrecioPackCentavos != nil {
		if *p.PrecioPackCentavos < 0 {
			return ItemVenta{}, false, DatosInvalidos("El precio de pack no puede ser negativo.")
		}
		cantidadAgregar = dinero.Milesimas(multiplicador * 1000)
		unidadesPorPackLinea = unidadesPack
		precioUnitario = *p.PrecioPackCentavos
		costoPack, err := multiplicarEnteros(int64(p.CostoCentavos), unidadesPorPackLinea)
		if err != nil {
			return ItemVenta{}, false, err
		}
		costoUnitario = dinero.Centavos(costoPack)
	} else {
		totalU, err := multiplicarEnteros(multiplicador, unidadesPack)
		if err != nil {
			return ItemVenta{}, false, err
		}
		cantM, err := multiplicarEnteros(totalU, 1000)
		if err != nil {
			return ItemVenta{}, false, err
		}
		cantidadAgregar = dinero.Milesimas(cantM)
		unidadesPorPackLinea = 1
		precioUnitario = *p.PrecioVentaCentavos
		costoUnitario = p.CostoCentavos
	}
	// Un pack o un producto sin costo no reciben descuento por monto (RN-31).
	var marca MarcasMonto
	if p.PrecioPackCentavos == nil && p.CostoReal {
		marca = p.MontoOfertas
	}

	if agrupar {
		for i := range v.Items {
			it := v.Items[i]
			if it.Tipo != ItemProducto || it.CantidadMilesimas <= 0 {
				continue
			}
			if it.ProductoID == nil || *it.ProductoID != p.ProductoID {
				continue
			}
			if it.PrecioUnitarioCentavos != precioUnitario || it.UnidadesPorPack != unidadesPorPackLinea {
				continue
			}
			if !mismaOferta(it.OfertaID, p.OfertaID) || it.TieneAjuste || it.MontoOfertas != marca {
				continue
			}
			if slices.ContainsFunc(p.apagadas, func(id int64) bool { return v.ajustaLinea(id, it.ID) }) {
				continue
			}
			if it.CantidadMilesimas > dinero.Milesimas(math.MaxInt64)-cantidadAgregar {
				return ItemVenta{}, false, dinero.ErrDesborde
			}
			nuevaCant := it.CantidadMilesimas + cantidadAgregar
			nuevoImporte, err := dinero.ImporteLinea(it.PrecioUnitarioCentavos, nuevaCant)
			if err != nil {
				return ItemVenta{}, false, err
			}
			prevItem := v.Items[i]
			prevUlt := v.UltimoItemID
			v.Items[i].CantidadMilesimas = nuevaCant
			v.Items[i].ImporteCentavos = nuevoImporte
			id := v.Items[i].ID
			v.UltimoItemID = &id
			if err := v.RecalcularTotales(); err != nil {
				v.Items[i] = prevItem
				v.UltimoItemID = prevUlt
				return ItemVenta{}, false, err
			}
			return v.Items[i], true, nil
		}
	}

	importe, err := dinero.ImporteLinea(precioUnitario, cantidadAgregar)
	if err != nil {
		return ItemVenta{}, false, err
	}
	prodID := p.ProductoID
	rubroID := p.RubroID
	nuevo := ItemVenta{
		ID:                     v.siguienteItemID(),
		VentaID:                v.ID,
		ProductoID:             &prodID,
		RubroID:                &rubroID,
		RubroNombre:            p.RubroNombre,
		VenceEl:                p.VenceEl,
		OfertaID:               p.OfertaID,
		OfertaTipo:             p.OfertaTipo,
		Tipo:                   ItemProducto,
		Descripcion:            p.Nombre,
		CantidadMilesimas:      cantidadAgregar,
		UnidadesPorPack:        unidadesPorPackLinea,
		PrecioUnitarioCentavos: precioUnitario,
		ImporteCentavos:        importe,
		CostoUnitarioCentavos:  costoUnitario,
		CostoEstimado:          !p.CostoReal,
		CreatedAt:              ahora.UTC().Truncate(time.Millisecond),
		MontoOfertas:           marca,
	}
	it, err := v.agregarItem(nuevo)
	return it, false, err
}

// AgregarGenerico agrega un producto genérico (01–09) con importe directo al ticket (CP-01).
func (v *Venta) AgregarGenerico(p ProductoTicket, importe dinero.Centavos, multiplicador int64, ahora time.Time) (ItemVenta, error) {
	if v.Estado != VentaEnCurso {
		return ItemVenta{}, ErrTransicionInvalida
	}
	if err := ValidarMultiplicador(multiplicador); err != nil {
		return ItemVenta{}, err
	}
	if p.Tipo != "PRECIO_LIBRE" {
		return ItemVenta{}, DatosInvalidos("Ese producto no es un genérico.")
	}
	if p.CostoCentavos < 0 {
		return ItemVenta{}, DatosInvalidos("El costo no puede ser negativo.")
	}
	if importe <= 0 {
		return ItemVenta{}, DatosInvalidos("El importe tiene que ser mayor a $0.")
	}
	if importe > dinero.MaxImporteCentavos {
		return ItemVenta{}, DatosInvalidos("El importe no puede superar $100.000.000.")
	}
	cant := dinero.Milesimas(multiplicador * 1000)
	impTotal, err := dinero.ImporteLinea(importe, cant)
	if err != nil {
		return ItemVenta{}, err
	}
	prodID := p.ProductoID
	rubroID := p.RubroID
	nuevo := ItemVenta{
		ID:                     v.siguienteItemID(),
		VentaID:                v.ID,
		ProductoID:             &prodID,
		RubroID:                &rubroID,
		RubroNombre:            p.RubroNombre,
		VenceEl:                p.VenceEl,
		Tipo:                   ItemGenerico,
		Descripcion:            p.Nombre,
		CantidadMilesimas:      cant,
		UnidadesPorPack:        1,
		PrecioUnitarioCentavos: importe,
		ImporteCentavos:        impTotal,
		CostoUnitarioCentavos:  p.CostoCentavos,
		CostoEstimado:          !p.CostoReal,
		CreatedAt:              ahora.UTC().Truncate(time.Millisecond),
	}
	return v.agregarItem(nuevo)
}

// validarPesableParaVenta valida las precondiciones comunes para agregar un pesable.
func (v *Venta) validarPesableParaVenta(p ProductoTicket) (dinero.Centavos, error) {
	if v.Estado != VentaEnCurso {
		return 0, ErrTransicionInvalida
	}
	if p.Tipo != "PESABLE" {
		return 0, DatosInvalidos("Ese producto no es un pesable.")
	}
	if p.PrecioKgCentavos == nil || *p.PrecioKgCentavos <= 0 {
		return 0, ErrPesableSinPrecio
	}
	if p.CostoCentavos < 0 {
		return 0, DatosInvalidos("El costo no puede ser negativo.")
	}
	return *p.PrecioKgCentavos, nil
}

// AgregarPesablePorGramos agrega un ítem PESABLE indicando gramos enteros (1..1.000.000, RN-06, RF-60).
func (v *Venta) AgregarPesablePorGramos(p ProductoTicket, gramos dinero.Milesimas, ahora time.Time) (ItemVenta, error) {
	precioKg, err := v.validarPesableParaVenta(p)
	if err != nil {
		return ItemVenta{}, err
	}
	if gramos < 1 || gramos > MaxGramosPesable {
		return ItemVenta{}, DatosInvalidos("Ingresá entre 1 y 1.000.000 gramos.")
	}
	importe, err := dinero.ImporteLinea(precioKg, gramos)
	if err != nil {
		return ItemVenta{}, err
	}
	prodID := p.ProductoID
	rubroID := p.RubroID
	nuevo := ItemVenta{
		ID:                     v.siguienteItemID(),
		VentaID:                v.ID,
		ProductoID:             &prodID,
		RubroID:                &rubroID,
		RubroNombre:            p.RubroNombre,
		VenceEl:                p.VenceEl,
		OfertaID:               p.OfertaID,
		OfertaTipo:             p.OfertaTipo,
		Tipo:                   ItemPesable,
		Descripcion:            p.Nombre,
		CantidadMilesimas:      gramos,
		UnidadesPorPack:        1,
		PrecioUnitarioCentavos: precioKg,
		ImporteCentavos:        importe,
		CostoUnitarioCentavos:  p.CostoCentavos,
		CostoEstimado:          !p.CostoReal,
		CreatedAt:              ahora.UTC().Truncate(time.Millisecond),
	}
	if p.CostoReal {
		nuevo.MontoOfertas = p.MontoOfertas
	}
	return v.agregarItem(nuevo)
}

// AgregarPesablePorImporte agrega un ítem PESABLE por importe directo preservando
// el importe exacto sin recalcular (CP-40, RF-29, RN-06, RF-60).
func (v *Venta) AgregarPesablePorImporte(p ProductoTicket, importe dinero.Centavos, ahora time.Time) (ItemVenta, error) {
	precioKg, err := v.validarPesableParaVenta(p)
	if err != nil {
		return ItemVenta{}, err
	}
	if importe <= 0 {
		return ItemVenta{}, DatosInvalidos("El importe tiene que ser mayor a $0.")
	}
	if importe > dinero.MaxImporteCentavos {
		return ItemVenta{}, DatosInvalidos("El importe no puede superar $100.000.000.")
	}
	gramos, err := dinero.GramosPorImporte(importe, precioKg)
	if err != nil {
		return ItemVenta{}, err
	}
	if gramos < 1 {
		return ItemVenta{}, DatosInvalidos("Ese importe da menos de 1 gramo.")
	}
	prodID := p.ProductoID
	rubroID := p.RubroID
	nuevo := ItemVenta{
		ID:                     v.siguienteItemID(),
		VentaID:                v.ID,
		ProductoID:             &prodID,
		RubroID:                &rubroID,
		RubroNombre:            p.RubroNombre,
		VenceEl:                p.VenceEl,
		OfertaID:               p.OfertaID,
		OfertaTipo:             p.OfertaTipo,
		PorImporte:             true,
		Tipo:                   ItemPesable,
		Descripcion:            p.Nombre,
		CantidadMilesimas:      gramos,
		UnidadesPorPack:        1,
		PrecioUnitarioCentavos: precioKg,
		ImporteCentavos:        importe,
		CostoUnitarioCentavos:  p.CostoCentavos,
		CostoEstimado:          !p.CostoReal,
		CreatedAt:              ahora.UTC().Truncate(time.Millisecond),
	}
	return v.agregarItem(nuevo)
}

// ItemSumable valida que la línea itemID se pueda sumar con «+»: venta EnCurso,
// línea existente y con cantidad > 0, de tipo PRODUCTO (suelto o pack). El resto
// de los tipos se rechaza con un mensaje corto. No muta la venta; la suma real
// la hace AgregarProducto con multiplicador 1, igual que un re-escaneo.
func (v *Venta) ItemSumable(itemID int64) (ItemVenta, error) {
	if v.Estado != VentaEnCurso {
		return ItemVenta{}, ErrTransicionInvalida
	}
	for _, it := range v.Items {
		if it.ID != itemID {
			continue
		}
		if it.CantidadMilesimas <= 0 {
			return ItemVenta{}, ErrNoExiste
		}
		switch it.Tipo {
		case ItemProducto:
			if it.ProductoID == nil {
				return ItemVenta{}, DatosInvalidos("Esa línea no se puede sumar.")
			}
			return it, nil
		case ItemPesable:
			return ItemVenta{}, DatosInvalidos("A un pesable no se le suma una unidad: pesalo de nuevo.")
		case ItemGenerico:
			return ItemVenta{}, DatosInvalidos("Un importe libre no se suma: cargalo de nuevo.")
		default:
			return ItemVenta{}, DatosInvalidos("Esa línea no se puede sumar.")
		}
	}
	return ItemVenta{}, ErrNoExiste
}

// SuprimirItem decrementa en 1 unidad un producto > 1 o borra la línea completa
// (y siempre la línea completa en PESABLE, GENERICO, SENA, ENVASE y AJUSTE, RN-21 /
// solo agregado), anula los AJUSTE vinculados al ítem (y los globales si no quedan
// ítems no-ajuste), rechaza si el total restante sería <= 0 sin mutar, y recalcula
// totales y destacado.
func (v *Venta) SuprimirItem(itemID int64) (ItemVenta, error) {
	return v.suprimir(itemID, false)
}

// QuitarItem es SuprimirItem con la línea completa, tenga las unidades que tenga.
func (v *Venta) QuitarItem(itemID int64) (ItemVenta, error) {
	return v.suprimir(itemID, true)
}

func (v *Venta) suprimir(itemID int64, completa bool) (ItemVenta, error) {
	if v.Estado != VentaEnCurso {
		return ItemVenta{}, ErrTransicionInvalida
	}
	for i := range v.Items {
		if v.Items[i].ID != itemID {
			continue
		}
		if v.Items[i].CantidadMilesimas <= 0 && !v.Items[i].EnPausa {
			return ItemVenta{}, ErrNoExiste
		}
		if v.Items[i].Tipo == ItemAjuste && v.Items[i].OfertaID != nil {
			return ItemVenta{}, DatosInvalidos(MsgAjusteOfertaSupr)
		}
		prevItems := make([]ItemVenta, len(v.Items))
		copy(prevItems, v.Items)
		prevUlt := v.UltimoItemID
		prevBruto := v.TotalBrutoCentavos
		prevAjustes := v.AjustesCentavos
		prevFinal := v.TotalFinalCentavos
		v.bajadas = nil

		restaurar := func() {
			v.bajadas = nil
			v.Items = prevItems
			v.UltimoItemID = prevUlt
			v.TotalBrutoCentavos = prevBruto
			v.AjustesCentavos = prevAjustes
			v.TotalFinalCentavos = prevFinal
		}

		if v.Items[i].Tipo == ItemAjuste {
			ajustadoID := v.Items[i].ItemAjustadoID
			v.Items[i].CantidadMilesimas = 0
			v.Items[i].ImporteCentavos = 0
			v.Items[i].EnPausa = false
			if ajustadoID != nil {
				v.actualizarTieneAjuste(*ajustadoID)
			}
			if v.UltimoItemID == nil || *v.UltimoItemID == itemID || !v.itemNoAjusteActivo(*v.UltimoItemID) {
				v.UltimoItemID = v.ultimoItemNoAjusteActivoID()
			}
		} else {
			esLineaCompleta := completa || v.Items[i].Tipo == ItemPesable || v.Items[i].Tipo == ItemGenerico ||
				v.Items[i].Tipo == ItemSena || v.Items[i].Tipo == ItemEnvase
			if !esLineaCompleta && v.Items[i].CantidadMilesimas > 1000 {
				for _, a := range v.Items {
					if a.Tipo == ItemAjuste && a.CantidadMilesimas > 0 && a.OfertaID != nil &&
						a.ItemAjustadoID != nil && *a.ItemAjustadoID == itemID {
						v.bajadas = append(v.bajadas, a)
					}
				}
				v.Items[i].CantidadMilesimas -= 1000
				imp, err := dinero.ImporteLinea(v.Items[i].PrecioUnitarioCentavos, v.Items[i].CantidadMilesimas)
				if err != nil {
					restaurar()
					return ItemVenta{}, err
				}
				v.Items[i].ImporteCentavos = imp
				id := v.Items[i].ID
				v.UltimoItemID = &id
			} else {
				v.Items[i].CantidadMilesimas = 0
				v.Items[i].ImporteCentavos = 0
				if v.UltimoItemID == nil || *v.UltimoItemID == itemID || !v.itemNoAjusteActivo(*v.UltimoItemID) {
					v.UltimoItemID = v.ultimoItemNoAjusteActivoID()
				}
			}

			// Anular AJUSTE vinculados al ítem suprimido/decrementado sin borrar filas.
			for j := range v.Items {
				if v.Items[j].Tipo == ItemAjuste && v.Items[j].CantidadMilesimas > 0 &&
					v.Items[j].ItemAjustadoID != nil && *v.Items[j].ItemAjustadoID == itemID {
					v.Items[j].CantidadMilesimas = 0
					v.Items[j].ImporteCentavos = 0
				}
			}
			v.Items[i].TieneAjuste = false

			// Si no quedan ítems no-ajuste activos, anular también los AJUSTE globales.
			if !v.tieneItemsNoAjusteActivos() {
				for j := range v.Items {
					if v.Items[j].Tipo == ItemAjuste && (v.Items[j].CantidadMilesimas > 0 || v.Items[j].EnPausa) &&
						v.Items[j].ItemAjustadoID == nil {
						v.Items[j].CantidadMilesimas = 0
						v.Items[j].ImporteCentavos = 0
						v.Items[j].EnPausa = false
					}
				}
				v.UltimoItemID = nil
			}
		}

		if err := v.RecalcularTotales(); err != nil {
			restaurar()
			return ItemVenta{}, err
		}
		if v.tieneItemsNoAjusteActivos() && v.TotalFinalCentavos <= 0 {
			restaurar()
			return ItemVenta{}, DatosInvalidos("No podés quitar ese ítem porque el descuento dejaría el ticket en $0 o menos.")
		}
		return v.Items[i], nil
	}
	return ItemVenta{}, ErrNoExiste
}

// Unidades devuelve el contador total de unidades del ticket (RF-68, HU-18):
//   - PRODUCTO: unidades × unidades_por_pack;
//   - PESABLE y GENERICO: 1 por línea activa.
//
// Si la suma supera math.MaxInt64, satura en math.MaxInt64 sin desbordar.
func (v *Venta) Unidades() int64 {
	var total int64
	for _, it := range v.Items {
		if it.CantidadMilesimas <= 0 {
			continue
		}
		switch it.Tipo {
		case ItemProducto:
			pack := it.UnidadesPorPack
			if pack < 1 {
				pack = 1
			}
			cant := int64(it.CantidadMilesimas) / 1000
			unidadesLinea, err := multiplicarEnteros(cant, pack)
			if err != nil || total > math.MaxInt64-unidadesLinea {
				return math.MaxInt64
			}
			total += unidadesLinea
		case ItemPesable, ItemGenerico:
			if total == math.MaxInt64 {
				return math.MaxInt64
			}
			total++
		}
	}
	return total
}

// RecalcularTotales recalcula total_bruto_centavos, ajustes_centavos y total_final_centavos.
func (v *Venta) RecalcularTotales() error {
	var bruto, ajustes dinero.Centavos
	for _, it := range v.Items {
		if it.CantidadMilesimas <= 0 {
			continue
		}
		var err error
		if it.Tipo == ItemAjuste {
			ajustes, err = sumarCentavos(ajustes, it.ImporteCentavos)
		} else {
			bruto, err = sumarCentavos(bruto, it.ImporteCentavos)
		}
		if err != nil {
			return err
		}
	}
	totalFinal, err := sumarCentavos(bruto, ajustes)
	if err != nil {
		return err
	}
	v.TotalBrutoCentavos = bruto
	v.AjustesCentavos = ajustes
	v.TotalFinalCentavos = totalFinal
	return nil
}

// TieneItemsActivos indica si la venta tiene al menos una línea con cantidad
// positiva (excluye líneas suprimidas con CantidadMilesimas == 0, RF-02, RNF-12).
func (v *Venta) TieneItemsActivos() bool {
	if v == nil {
		return false
	}
	for _, it := range v.Items {
		if it.CantidadMilesimas > 0 {
			return true
		}
	}
	return false
}

// Pausar pasa una venta EnCurso con ítems activos a Pausada conservando sus
// líneas y actualiza FechaHora en UTC truncada a milisegundos (RF-02, 7.4).
func (v *Venta) Pausar(ahora time.Time) error {
	nuevo, err := v.Estado.Aplicar(EvPausar)
	if err != nil {
		return err
	}
	if !v.TieneItemsActivos() {
		return ErrTicketVacio
	}
	v.Estado = nuevo
	v.FechaHora = ahora.UTC().Truncate(time.Millisecond)
	return nil
}

// Retomar pasa una venta Pausada a EnCurso conservando sus líneas y actualiza
// FechaHora en UTC truncada a milisegundos (RF-02, 7.4).
func (v *Venta) Retomar(ahora time.Time) error {
	nuevo, err := v.Estado.Aplicar(EvRetomar)
	if err != nil {
		return err
	}
	v.Estado = nuevo
	v.FechaHora = ahora.UTC().Truncate(time.Millisecond)
	return nil
}

// CancelarVacia cierra como Cancelada sin motivo una venta EnCurso sin ítems
// activos (p. ej. vaciada con Supr antes de retomar otra, RF-02, RNF-14, 7.4).
func (v *Venta) CancelarVacia(ahora time.Time) error {
	nuevo, err := v.Estado.Aplicar(EvCancelar)
	if err != nil {
		return err
	}
	if v.TieneItemsActivos() {
		return DatosInvalidos("No se puede cancelar como vacío un ticket con ítems activos.")
	}
	v.Estado = nuevo
	v.MotivoCancelacion = nil
	v.FechaHora = ahora.UTC().Truncate(time.Millisecond)
	return nil
}
