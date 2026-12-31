package dominio

import (
	"cmp"
	"slices"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Informe básico de ventas (RF-64).
const (
	// MedioSenasEnvases es el renglón que descuenta de los medios lo cobrado
	// por señas y envases, que no son ventas (RF-35).
	MedioSenasEnvases MedioPago = "SENAS_ENVASES"

	NombreSinRubro               = "Sin rubro"
	NombreDevolucionesSinDetalle = "Devoluciones sin detalle"
)

// DatosInforme son los registros del período, ya filtrados por fecha.
type DatosInforme struct {
	Zona         *time.Location
	Ventas       []VentaInforme
	Devoluciones []DevolucionInforme // solo las de tipo VENTA
	Rubros       map[int64]string
}

// VentaInforme es una venta con sus pagos aprobados, sin el vuelto.
type VentaInforme struct {
	Venta Venta
	Pagos []TramoDevolucion
}

// DevolucionInforme es una devolución; sin Lineas si es anterior a la migración 0012.
type DevolucionInforme struct {
	FechaHora     time.Time
	MontoCentavos dinero.Centavos
	Lineas        []LineaDevolucionInforme
	Tramos        []TramoDevolucion
}

// LineaDevolucionInforme es un ítem devuelto.
type LineaDevolucionInforme struct {
	Tipo              TipoItem
	ProductoID        *int64
	RubroID           *int64
	Descripcion       string
	CantidadMilesimas dinero.Milesimas
	UnidadesPorPack   int64
	MontoCentavos     dinero.Centavos
}

// Informe tiene los totales y las cuatro vistas, todas con el mismo neto (CP-42).
type Informe struct {
	Tickets              int
	VentasCentavos       dinero.Centavos
	DevolucionesCentavos dinero.Centavos
	NetoCentavos         dinero.Centavos
	// TicketPromedioCentavos = VentasCentavos / Tickets, mitad lejos de cero; 0 sin ventas (T-DIS-04).
	TicketPromedioCentavos dinero.Centavos
	// TicketPromedioPesos = VentasCentavos / (Tickets × 100), en pesos enteros, redondeado una sola vez desde el
	// promedio exacto con shared/dinero (mitad lejos de cero); 0 sin ventas. Es lo que muestra el Informe.
	TicketPromedioPesos int64
	Dias                []FilaDiaInforme
	Medios              []FilaMedioInforme
	Productos           []FilaProductoInforme
	Rubros              []FilaRubroInforme
	// HoraPico: la franja de dos horas con más ventas netas; nil sin ventas.
	HoraPico *HoraPico
	// Neto y ventas (tickets) por hora local, de 0 a 23.
	NetoPorHora    [24]dinero.Centavos
	TicketsPorHora [24]int
}

// HoraPico es la franja [HoraDesde, HoraHasta) en hora local y su parte del neto del período.
type HoraPico struct {
	HoraDesde    int
	HoraHasta    int
	PorcentajePB dinero.PuntosBasicos
}

// FilaDiaInforme resume un día local ("AAAA-MM-DD").
type FilaDiaInforme struct {
	Fecha                string
	Tickets              int
	VentasCentavos       dinero.Centavos
	DevolucionesCentavos dinero.Centavos
	NetoCentavos         dinero.Centavos
}

// FilaMedioInforme es lo cobrado menos lo reintegrado por un medio.
type FilaMedioInforme struct {
	Medio         MedioPago
	MontoCentavos dinero.Centavos
	// Cobros: cuántos pagos de ventas hubo por el medio; una devolución no resta ni suma.
	Cobros int
}

// FilaProductoInforme es lo vendido neto de un producto, en unidades o kilos.
type FilaProductoInforme struct {
	ProductoID        *int64
	Nombre            string
	CantidadMilesimas dinero.Milesimas
	Unidad            string // "u" o "kg"; vacío en las devoluciones sin detalle
	MontoCentavos     dinero.Centavos
}

// FilaRubroInforme es lo vendido neto de un rubro.
type FilaRubroInforme struct {
	RubroID       *int64
	Nombre        string
	MontoCentavos dinero.Centavos
}

// claveInforme agrupa productos y rubros: por ID, por descripción si no hay ID,
// o en el renglón de devoluciones sin detalle.
type claveInforme struct {
	id         int64
	nombre     string
	sinDetalle bool
}

type acumInforme struct {
	inf       Informe
	dias      map[string]*FilaDiaInforme
	medios    map[MedioPago]dinero.Centavos
	productos map[claveInforme]*FilaProductoInforme
	rubros    map[claveInforme]*FilaRubroInforme
	nombres   map[int64]string
	cobros    map[MedioPago]int
	horas     [24]dinero.Centavos // neto por hora local
	vendio    [24]bool            // hubo alguna venta en la hora
	err       error               // primer desborde
}

func (a *acumInforme) sumar(dst *dinero.Centavos, v dinero.Centavos) {
	s, err := sumarCentavos(*dst, v)
	if err != nil {
		a.err = cmp.Or(a.err, err)
		return
	}
	*dst = s
}

func (a *acumInforme) medio(m MedioPago, v dinero.Centavos) {
	total := a.medios[m]
	a.sumar(&total, v)
	a.medios[m] = total
}

func (a *acumInforme) dia(fecha string, tickets int, ventas, devoluciones dinero.Centavos) {
	if tickets == 0 && ventas == 0 && devoluciones == 0 {
		return
	}
	f := a.dias[fecha]
	if f == nil {
		f = &FilaDiaInforme{Fecha: fecha}
		a.dias[fecha] = f
	}
	f.Tickets += tickets
	a.inf.Tickets += tickets
	for _, dst := range []*dinero.Centavos{&f.VentasCentavos, &a.inf.VentasCentavos} {
		a.sumar(dst, ventas)
	}
	for _, dst := range []*dinero.Centavos{&f.DevolucionesCentavos, &a.inf.DevolucionesCentavos} {
		a.sumar(dst, devoluciones)
	}
	for _, dst := range []*dinero.Centavos{&f.NetoCentavos, &a.inf.NetoCentavos} {
		a.sumar(dst, ventas-devoluciones)
	}
}

// mercaderia suma (o resta, con valores negativos) en producto y rubro.
func (a *acumInforme) mercaderia(tipo TipoItem, productoID, rubroID *int64, desc string, cant dinero.Milesimas, unidadesPorPack int64, monto dinero.Centavos) {
	unidades, err := dinero.MultiplicarDividir(int64(cant), max(unidadesPorPack, 1), 1)
	if err != nil {
		a.err = cmp.Or(a.err, err)
		return
	}

	clave := claveInforme{nombre: desc}
	if productoID != nil {
		clave = claveInforme{id: *productoID}
	}
	p := a.producto(clave, productoID, desc)
	p.CantidadMilesimas += dinero.Milesimas(unidades)
	p.Unidad = "u"
	if tipo == ItemPesable {
		p.Unidad = "kg"
	}
	a.sumar(&p.MontoCentavos, monto)

	clave, nombre := claveInforme{}, NombreSinRubro
	var id *int64
	if rubroID != nil {
		if n, ok := a.nombres[*rubroID]; ok {
			clave, nombre, id = claveInforme{id: *rubroID}, n, rubroID
		}
	}
	a.sumar(&a.rubro(clave, id, nombre).MontoCentavos, monto)
}

func (a *acumInforme) producto(clave claveInforme, id *int64, nombre string) *FilaProductoInforme {
	f := a.productos[clave]
	if f == nil {
		f = &FilaProductoInforme{ProductoID: id, Nombre: nombre}
		a.productos[clave] = f
	}
	return f
}

func (a *acumInforme) rubro(clave claveInforme, id *int64, nombre string) *FilaRubroInforme {
	f := a.rubros[clave]
	if f == nil {
		f = &FilaRubroInforme{RubroID: id, Nombre: nombre}
		a.rubros[clave] = f
	}
	return f
}

func esSenaOEnvase(t TipoItem) bool { return t == ItemSena || t == ItemEnvase }

func (a *acumInforme) venta(v VentaInforme, fecha string, hora int) error {
	switch v.Venta.Estado {
	case VentaConfirmada, VentaDevueltaParcial, VentaAnulada:
	default:
		return nil
	}
	valores, err := ProrratearItemsVenta(&v.Venta)
	if err != nil {
		return err
	}
	porID := make(map[int64]ItemVenta, len(v.Venta.Items))
	for _, it := range v.Venta.Items {
		porID[it.ID] = it
	}

	tickets := 0
	var total dinero.Centavos
	for _, val := range valores {
		if esSenaOEnvase(val.Tipo) {
			a.medio(MedioSenasEnvases, -val.ValorTotalCentavos)
			continue
		}
		it := porID[val.ItemID]
		tickets = 1
		a.sumar(&total, val.ValorTotalCentavos)
		a.mercaderia(it.Tipo, it.ProductoID, it.RubroID, it.Descripcion, it.CantidadMilesimas, it.UnidadesPorPack, val.ValorTotalCentavos)
	}
	for _, p := range v.Pagos {
		a.medio(p.Medio, p.MontoCentavos)
		a.cobros[p.Medio]++
	}
	a.sumar(&a.horas[hora], total)
	a.inf.TicketsPorHora[hora] += tickets
	a.vendio[hora] = a.vendio[hora] || total > 0
	a.dia(fecha, tickets, total, 0)
	return nil
}

func (a *acumInforme) devolucion(d DevolucionInforme, fecha string, hora int) {
	var total dinero.Centavos
	resto := d.MontoCentavos // lo que las líneas no explican
	for _, l := range d.Lineas {
		a.sumar(&resto, -l.MontoCentavos)
		if esSenaOEnvase(l.Tipo) {
			a.medio(MedioSenasEnvases, l.MontoCentavos)
			continue
		}
		a.sumar(&total, l.MontoCentavos)
		a.mercaderia(l.Tipo, l.ProductoID, l.RubroID, l.Descripcion, -l.CantidadMilesimas, l.UnidadesPorPack, -l.MontoCentavos)
	}
	if resto != 0 {
		clave := claveInforme{sinDetalle: true}
		a.sumar(&total, resto)
		a.sumar(&a.producto(clave, nil, NombreDevolucionesSinDetalle).MontoCentavos, -resto)
		a.sumar(&a.rubro(clave, nil, NombreDevolucionesSinDetalle).MontoCentavos, -resto)
	}
	for _, t := range d.Tramos {
		a.medio(t.Medio, -t.MontoCentavos)
	}
	a.sumar(&a.horas[hora], -total)
	a.dia(fecha, 0, 0, total)
}

// horaPico prueba las 23 franjas de dos horas seguidas y toma la de más neto. Ante un empate, la que empieza con
// ventas y después la más temprana. nil si el período o la franja no dejan neto positivo.
func (a *acumInforme) horaPico() (*HoraPico, error) {
	mejor, desde := dinero.Centavos(0), -1
	for ini := range len(a.horas) - 1 {
		franja, err := sumarCentavos(a.horas[ini], a.horas[ini+1])
		if err != nil {
			return nil, err
		}
		empate := desde >= 0 && franja == mejor && a.vendio[ini] && !a.vendio[desde]
		if franja > mejor || empate {
			mejor, desde = franja, ini
		}
	}
	if desde < 0 || a.inf.NetoCentavos <= 0 {
		return nil, nil
	}
	pb, err := dinero.MultiplicarDividir(int64(mejor), 10_000, int64(a.inf.NetoCentavos))
	if err != nil {
		return nil, err
	}
	// Las devoluciones de otras horas pueden dejar la franja por encima del neto total.
	return &HoraPico{desde, desde + 2, dinero.PuntosBasicos(min(pb, 10_000))}, nil
}

// ArmarInforme calcula el informe de ventas (RF-64). Producto y rubro usan el
// valor con ajustes prorrateados (RN-08); las devoluciones restan en su fecha.
// Señas y envases no son ventas (RF-35).
func ArmarInforme(d DatosInforme) (Informe, error) {
	x := NuevoAcumuladorInforme(d.Zona, d.Rubros)
	if err := x.Ventas(d.Ventas); err != nil {
		return Informe{}, err
	}
	x.Devoluciones(d.Devoluciones)
	return x.Cerrar()
}

// AcumuladorInforme arma el mismo informe que ArmarInforme recibiendo las ventas de a tramos, para no tener en memoria
// las de todo el período (auditoría 2026-12-26, B-016). El orden es el de siempre: todas las ventas, por fecha, y
// después las devoluciones.
type AcumuladorInforme struct {
	a    *acumInforme
	zona *time.Location
}

// NuevoAcumuladorInforme recibe la zona horaria y los nombres de los rubros.
func NuevoAcumuladorInforme(zona *time.Location, rubros map[int64]string) *AcumuladorInforme {
	return &AcumuladorInforme{zona: zona, a: &acumInforme{
		dias:      map[string]*FilaDiaInforme{},
		medios:    map[MedioPago]dinero.Centavos{},
		productos: map[claveInforme]*FilaProductoInforme{},
		rubros:    map[claveInforme]*FilaRubroInforme{},
		cobros:    map[MedioPago]int{},
		nombres:   rubros,
	}}
}

func (x *AcumuladorInforme) fecha(t time.Time) string { return t.In(x.zona).Format(time.DateOnly) }

// Ventas suma un tramo de ventas; los tramos van en orden de fecha.
func (x *AcumuladorInforme) Ventas(ventas []VentaInforme) error {
	for _, v := range ventas {
		if err := x.a.venta(v, x.fecha(v.Venta.FechaHora), v.Venta.FechaHora.In(x.zona).Hour()); err != nil {
			return err
		}
	}
	return nil
}

// Devoluciones resta las devoluciones del período; va después de la última venta.
func (x *AcumuladorInforme) Devoluciones(devoluciones []DevolucionInforme) {
	for _, dev := range devoluciones {
		x.a.devolucion(dev, x.fecha(dev.FechaHora), dev.FechaHora.In(x.zona).Hour())
	}
}

// Cerrar ordena las vistas y devuelve el informe.
func (x *AcumuladorInforme) Cerrar() (Informe, error) {
	a := x.a
	if a.err != nil {
		return Informe{}, a.err
	}
	if a.inf.Tickets > 0 {
		prom, err := dinero.MultiplicarDividir(int64(a.inf.VentasCentavos), 1, int64(a.inf.Tickets))
		if err != nil {
			return Informe{}, err
		}
		a.inf.TicketPromedioCentavos = dinero.Centavos(prom)
		pesos, err := dinero.MultiplicarDividir(int64(a.inf.VentasCentavos), 1, int64(a.inf.Tickets)*100)
		if err != nil {
			return Informe{}, err
		}
		a.inf.TicketPromedioPesos = pesos
	}

	for _, f := range a.dias {
		a.inf.Dias = append(a.inf.Dias, *f)
	}
	slices.SortFunc(a.inf.Dias, func(x, y FilaDiaInforme) int { return cmp.Compare(x.Fecha, y.Fecha) })

	// Un medio devuelto entero queda en cero pero conserva sus cobros.
	for m, monto := range a.medios {
		if monto != 0 || a.cobros[m] > 0 {
			a.inf.Medios = append(a.inf.Medios, FilaMedioInforme{Medio: m, MontoCentavos: monto, Cobros: a.cobros[m]})
		}
	}
	// El renglón de señas y envases va al final.
	slices.SortFunc(a.inf.Medios, func(x, y FilaMedioInforme) int {
		if (x.Medio == MedioSenasEnvases) != (y.Medio == MedioSenasEnvases) {
			if x.Medio == MedioSenasEnvases {
				return 1
			}
			return -1
		}
		return cmp.Compare(x.Medio, y.Medio)
	})

	// Producto y rubro: de mayor a menor importe.
	for _, f := range a.productos {
		a.inf.Productos = append(a.inf.Productos, *f)
	}
	slices.SortFunc(a.inf.Productos, func(x, y FilaProductoInforme) int {
		return cmp.Or(cmp.Compare(y.MontoCentavos, x.MontoCentavos), cmp.Compare(x.Nombre, y.Nombre),
			cmp.Compare(idOCero(x.ProductoID), idOCero(y.ProductoID)))
	})
	for _, f := range a.rubros {
		a.inf.Rubros = append(a.inf.Rubros, *f)
	}
	slices.SortFunc(a.inf.Rubros, func(x, y FilaRubroInforme) int {
		return cmp.Or(cmp.Compare(y.MontoCentavos, x.MontoCentavos), cmp.Compare(x.Nombre, y.Nombre),
			cmp.Compare(idOCero(x.RubroID), idOCero(y.RubroID)))
	})
	pico, err := a.horaPico()
	if err != nil {
		return Informe{}, err
	}
	a.inf.HoraPico = pico
	a.inf.NetoPorHora = a.horas
	return a.inf, nil
}

func idOCero(id *int64) int64 {
	if id == nil {
		return 0
	}
	return *id
}
