package dominio

import (
	"cmp"
	"fmt"
	"slices"
	"time"

	"pos/backend/internal/shared/dinero"
)

// Rentabilidad neta por producto y rubro (RF-22, RN-26): ganancia (real o
// estimada) menos la comisión de cobro de cada pago digital.

// TarifaComision es una fila de la comisión de una cuenta de cobro (RN-26).
type TarifaComision struct {
	ID            int64
	CuentaCobroID int64
	Medio         MedioPago
	Cuotas        *int // solo Tarjeta; nil = 1 pago
	PB            dinero.PuntosBasicos
	VigenteDesde  time.Time
}

// PagoRentabilidad es un pago aprobado con lo necesario para calcular su comisión.
type PagoRentabilidad struct {
	Medio         MedioPago
	CuentaCobroID *int64
	Cuotas        *int
	MontoCentavos dinero.Centavos
	ComisionReal  *dinero.Centavos // la que informó Mercado Pago; nil = se estima
	Fecha         time.Time
}

// VentaRentabilidad es una venta con sus ítems y sus pagos aprobados.
type VentaRentabilidad struct {
	Venta Venta
	Pagos []PagoRentabilidad
}

// LineaDevolucionRentabilidad es un ítem devuelto, con el costo congelado de su línea.
type LineaDevolucionRentabilidad struct {
	LineaDevolucionInforme
	CostoUnitarioCentavos dinero.Centavos
	CostoEstimado         bool
	OfertaID              *int64 // la oferta de la línea o la de su AJUSTE (RF-85 b)
}

// DevolucionRentabilidad es una devolución de venta con los pagos de la venta original.
type DevolucionRentabilidad struct {
	FechaHora     time.Time
	MontoCentavos dinero.Centavos
	Lineas        []LineaDevolucionRentabilidad
	Tramos        []TramoDevolucion
	PagosVenta    []PagoRentabilidad // todos los pagos aprobados de la venta original
}

// CobroRecibidoRentabilidad es un cobro de Mercado Pago sin venta (RN-23).
type CobroRecibidoRentabilidad struct {
	Tipo          string // TRANSFERENCIA_CVU, ENVIO_MP u OTRO_INGRESO
	CuentaCobroID int64
	MontoCentavos dinero.Centavos
	ComisionReal  *dinero.Centavos
	Fecha         time.Time
}

// DatosRentabilidad son los registros del período, ya filtrados por fecha.
type DatosRentabilidad struct {
	Zona            *time.Location
	Ventas          []VentaRentabilidad
	Devoluciones    []DevolucionRentabilidad
	PagosCC         []PagoRentabilidad
	CobrosRecibidos []CobroRecibidoRentabilidad
	Rubros          map[int64]string
	Margenes        map[int64]dinero.PuntosBasicos // margen estimado por producto (o el de su categoría)
	Tarifas         []TarifaComision
	Cuentas         map[int64]string
}

// ImportesRentabilidad son los importes de una fila; las marcas dicen si algo es estimado.
type ImportesRentabilidad struct {
	MontoCentavos      dinero.Centavos
	CostoCentavos      dinero.Centavos
	GananciaCentavos   dinero.Centavos
	ComisionCentavos   dinero.Centavos
	NetaCentavos       dinero.Centavos
	GananciaEstimada   bool
	ComisionEstimada   bool
	TuvoPagosDigitales bool
}

// FilaProductoRentabilidad es la rentabilidad de un producto.
type FilaProductoRentabilidad struct {
	ProductoID        *int64
	Nombre            string
	CantidadMilesimas dinero.Milesimas
	Unidad            string
	Tickets           int
	// SumaTicketsCentavos suma el total de mercadería de los tickets que lo incluyen.
	SumaTicketsCentavos dinero.Centavos
	// SinCostoCongelado: alguna línea no tenía costo y se estimó con el margen (RF-40).
	SinCostoCongelado bool
	ImportesRentabilidad
}

// FilaRubroRentabilidad es la rentabilidad de un rubro.
type FilaRubroRentabilidad struct {
	RubroID *int64
	Nombre  string
	ImportesRentabilidad
}

// AvisoComision avisa de una cuenta y medio sin comisión que se tomó como cero.
type AvisoComision struct {
	CuentaCobroID int64
	Cuenta        string
	Medio         MedioPago
	Cuotas        *int
	Mensaje       string
}

// Rentabilidad es el resultado del período.
type Rentabilidad struct {
	Totales                    ImportesRentabilidad
	Productos                  []FilaProductoRentabilidad
	Rubros                     []FilaRubroRentabilidad
	CuentaCorrienteCentavos    dinero.Centavos
	CobrosRecibidosCentavos    dinero.Centavos
	VentasSinProductosCentavos dinero.Centavos
	TicketsTotales             int
	TicketsSumaCentavos        dinero.Centavos
	Avisos                     []AvisoComision
}

type acumRent struct {
	imp ImportesRentabilidad
}

func (a *acumRent) sumar(monto, costo, comision dinero.Centavos, gEst, cEst, digital bool) error {
	var err error
	for _, p := range []struct {
		dst *dinero.Centavos
		v   dinero.Centavos
	}{{&a.imp.MontoCentavos, monto}, {&a.imp.CostoCentavos, costo}, {&a.imp.ComisionCentavos, comision}} {
		if *p.dst, err = sumarCentavos(*p.dst, p.v); err != nil {
			return err
		}
	}
	a.imp.GananciaEstimada = a.imp.GananciaEstimada || gEst
	a.imp.ComisionEstimada = a.imp.ComisionEstimada || cEst
	a.imp.TuvoPagosDigitales = a.imp.TuvoPagosDigitales || digital
	return nil
}

func (a *acumRent) cerrar() ImportesRentabilidad {
	a.imp.GananciaCentavos = a.imp.MontoCentavos - a.imp.CostoCentavos
	a.imp.NetaCentavos = a.imp.GananciaCentavos - a.imp.ComisionCentavos
	return a.imp
}

type calcRent struct {
	d      DatosRentabilidad
	avisos map[string]AvisoComision
	prods  map[claveInforme]*acumProd
	rubros map[claveInforme]*acumRubro
	r      Rentabilidad
	// incluir y incluirDev, si no son nil, dejan sumar solo las líneas que cumplen (la comisión
	// se reparte igual entre todas las líneas de la venta). T-PC5-12.
	incluir    func(ItemVenta) bool
	incluirDev func(LineaDevolucionRentabilidad) bool
}

type acumProd struct {
	sinCosto bool
	acumRent
	id      *int64
	nombre  string
	cant    dinero.Milesimas
	unidad  string
	tickets int
	suma    dinero.Centavos
}

type acumRubro struct {
	acumRent
	id     *int64
	nombre string
}

func nombreMedio(m MedioPago) string {
	switch m {
	case MedioTransferencia:
		return "Transferencia"
	case MedioTarjeta:
		return "Tarjeta"
	}
	return "QR"
}

func esDigital(m MedioPago) bool {
	return m == MedioTransferencia || m == MedioQR || m == MedioTarjeta
}

func cuotasEfectivas(m MedioPago, c *int) int {
	if m != MedioTarjeta || c == nil || *c < 1 {
		return 1
	}
	return *c
}

// tarifaVigente es la fila vigente en fecha para cuenta, medio y cuotas: la de
// vigencia más reciente, empate por id mayor; en Tarjeta sin fila para esas
// cuotas rige la de 1 pago (RN-26).
func tarifaVigente(filas []TarifaComision, cuenta int64, medio MedioPago, cuotas *int, fecha time.Time) (TarifaComision, bool) {
	buscar := func(c int) (TarifaComision, bool) {
		var mejor TarifaComision
		hay := false
		for _, f := range filas {
			if f.CuentaCobroID != cuenta || f.Medio != medio || cuotasEfectivas(f.Medio, f.Cuotas) != c || f.VigenteDesde.After(fecha) {
				continue
			}
			if !hay || f.VigenteDesde.After(mejor.VigenteDesde) || (f.VigenteDesde.Equal(mejor.VigenteDesde) && f.ID > mejor.ID) {
				mejor, hay = f, true
			}
		}
		return mejor, hay
	}
	c := cuotasEfectivas(medio, cuotas)
	if t, ok := buscar(c); ok {
		return t, true
	}
	if medio == MedioTarjeta && c != 1 {
		return buscar(1)
	}
	return TarifaComision{}, false
}

func (c *calcRent) avisar(cuenta int64, medio MedioPago, cuotas *int, anterior bool) {
	clave := fmt.Sprintf("%d/%s/%t", cuenta, medio, anterior)
	if _, ok := c.avisos[clave]; ok {
		return
	}
	nombre := c.d.Cuentas[cuenta]
	msg := fmt.Sprintf("La cuenta «%s» no tiene comisión de %s cargada: se toma como cero.", nombre, nombreMedio(medio))
	if anterior {
		msg = fmt.Sprintf("La cuenta «%s» tiene pagos de %s anteriores a su primera comisión: se toman como cero.", nombre, nombreMedio(medio))
	}
	c.avisos[clave] = AvisoComision{CuentaCobroID: cuenta, Cuenta: nombre, Medio: medio, Cuotas: cuotas, Mensaje: msg}
}

// comision devuelve la comisión de un pago y si es estimada. Efectivo y Fiado no tienen.
func (c *calcRent) comision(p PagoRentabilidad) (dinero.Centavos, bool, error) {
	if !esDigital(p.Medio) {
		return 0, false, nil
	}
	if p.ComisionReal != nil {
		return *p.ComisionReal, false, nil
	}
	if p.CuentaCobroID == nil {
		return 0, true, nil
	}
	t, ok := tarifaVigente(c.d.Tarifas, *p.CuentaCobroID, p.Medio, p.Cuotas, p.Fecha)
	if !ok {
		anterior := false
		for _, f := range c.d.Tarifas {
			if f.CuentaCobroID == *p.CuentaCobroID && f.Medio == p.Medio {
				anterior = true
				break
			}
		}
		c.avisar(*p.CuentaCobroID, p.Medio, p.Cuotas, anterior)
		return 0, true, nil
	}
	v, err := dinero.AplicarPorcentaje(p.MontoCentavos, t.PB)
	return v, true, err
}

// comisionPagos suma la comisión de los pagos y marca si alguna es estimada o si hubo pagos digitales.
func (c *calcRent) comisionPagos(pagos []PagoRentabilidad) (total dinero.Centavos, est, digital bool, err error) {
	for _, p := range pagos {
		v, e, err := c.comision(p)
		if err != nil {
			return 0, false, false, err
		}
		if total, err = sumarCentavos(total, v); err != nil {
			return 0, false, false, err
		}
		est = est || (esDigital(p.Medio) && e)
		digital = digital || esDigital(p.Medio)
	}
	return total, est, digital, nil
}

// costoLinea devuelve el costo de una línea y si es estimado: con costo
// congelado, costo × cantidad; sin él, el importe menos el margen estimado
// (⌈importe × 10000 / (10000 + margen)⌉, hacia arriba, RF-40); sin margen, ganancia 0.
func (c *calcRent) costoLinea(productoID *int64, costoUnit dinero.Centavos, costoEst bool, cantidad dinero.Milesimas, importe dinero.Centavos) (dinero.Centavos, bool, error) {
	if costoUnit > 0 {
		v, err := dinero.ImporteLinea(costoUnit, cantidad)
		return v, costoEst, err
	}
	var margen dinero.PuntosBasicos
	if productoID != nil {
		margen = c.d.Margenes[*productoID]
	}
	v, err := dinero.CostoEstimado(importe, margen)
	return v, true, err
}

func (c *calcRent) producto(clave claveInforme, id *int64, nombre string) *acumProd {
	p := c.prods[clave]
	if p == nil {
		p = &acumProd{id: id, nombre: nombre}
		c.prods[clave] = p
	}
	return p
}

func (c *calcRent) rubro(clave claveInforme, id *int64, nombre string) *acumRubro {
	p := c.rubros[clave]
	if p == nil {
		p = &acumRubro{id: id, nombre: nombre}
		c.rubros[clave] = p
	}
	return p
}

func (c *calcRent) claveRubro(rubroID *int64) (claveInforme, *int64, string) {
	if rubroID != nil {
		if n, ok := c.d.Rubros[*rubroID]; ok {
			return claveInforme{id: *rubroID}, rubroID, n
		}
	}
	return claveInforme{}, nil, NombreSinRubro
}

// linea suma una línea (con signo) en su producto y su rubro.
func (c *calcRent) linea(tipo TipoItem, productoID, rubroID *int64, desc string, cant dinero.Milesimas, upp int64,
	monto, costo, comision dinero.Centavos, gEst, cEst, digital bool) error {
	unidades, err := dinero.MultiplicarDividir(int64(cant), max(upp, 1), 1)
	if err != nil {
		return err
	}
	clave := claveInforme{nombre: desc}
	if productoID != nil {
		clave = claveInforme{id: *productoID}
	}
	p := c.producto(clave, productoID, desc)
	p.cant += dinero.Milesimas(unidades)
	p.unidad = "u"
	if tipo == ItemPesable {
		p.unidad = "kg"
	}
	if err := p.sumar(monto, costo, comision, gEst, cEst, digital); err != nil {
		return err
	}
	ck, id, nombre := c.claveRubro(rubroID)
	return c.rubro(ck, id, nombre).sumar(monto, costo, comision, gEst, cEst, digital)
}

// repartir prorratea total entre pesos (negativos o cero pesan cero); sin peso, todo a la primera.
func repartir(total dinero.Centavos, pesos []dinero.Centavos) ([]dinero.Centavos, error) {
	w := make([]dinero.Centavos, len(pesos))
	var suma dinero.Centavos
	for i, p := range pesos {
		w[i] = max(p, 0)
		suma += w[i]
	}
	if suma == 0 {
		out := make([]dinero.Centavos, len(pesos))
		out[0] = total
		return out, nil
	}
	return dinero.Prorratear(total, w)
}

func (c *calcRent) venta(v VentaRentabilidad) error {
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
	var lineas []ItemProrrateado
	for _, val := range valores {
		if !esSenaOEnvase(val.Tipo) {
			lineas = append(lineas, val)
		}
	}
	comTotal, cEst, digital, err := c.comisionPagos(v.Pagos)
	if err != nil {
		return err
	}
	if len(lineas) == 0 {
		c.r.VentasSinProductosCentavos, err = sumarCentavos(c.r.VentasSinProductosCentavos, comTotal)
		return err
	}
	pesos := make([]dinero.Centavos, len(lineas))
	var totalTicket dinero.Centavos
	for i, l := range lineas {
		pesos[i] = l.ValorTotalCentavos
		totalTicket += l.ValorTotalCentavos
	}
	partes, err := repartir(comTotal, pesos)
	if err != nil {
		return err
	}
	c.r.TicketsTotales++
	c.r.TicketsSumaCentavos += totalTicket
	vistos := map[claveInforme]bool{}
	for i, l := range lineas {
		it := porID[l.ItemID]
		if c.incluir != nil && !c.incluir(it) {
			continue
		}
		costo, gEst, err := c.costoLinea(it.ProductoID, it.CostoUnitarioCentavos, it.CostoEstimado, it.CantidadMilesimas, l.ValorTotalCentavos)
		if err != nil {
			return err
		}
		clave := claveInforme{nombre: it.Descripcion}
		if it.ProductoID != nil {
			clave = claveInforme{id: *it.ProductoID}
		}
		if err := c.linea(it.Tipo, it.ProductoID, it.RubroID, it.Descripcion, it.CantidadMilesimas, it.UnidadesPorPack,
			l.ValorTotalCentavos, costo, partes[i], gEst, cEst, digital); err != nil {
			return err
		}
		if it.CostoUnitarioCentavos <= 0 {
			c.producto(clave, it.ProductoID, it.Descripcion).sinCosto = true
		}
		if !vistos[clave] {
			vistos[clave] = true
			p := c.producto(clave, it.ProductoID, it.Descripcion)
			p.tickets++
			p.suma += totalTicket
		}
	}
	return nil
}

func (c *calcRent) devolucion(d DevolucionRentabilidad) error {
	// Comisión revertida: por cada tramo digital, la del pago original en proporción.
	var revertida dinero.Centavos
	var cEst, digital bool
	for _, t := range d.Tramos {
		if !esDigital(t.Medio) {
			continue
		}
		var pagos []PagoRentabilidad
		for _, p := range d.PagosVenta {
			if p.Medio == t.Medio {
				pagos = append(pagos, p)
			}
		}
		com, est, _, err := c.comisionPagos(pagos)
		if err != nil {
			return err
		}
		var monto dinero.Centavos
		for _, p := range pagos {
			monto += p.MontoCentavos
		}
		if monto <= 0 || com == 0 {
			digital = true
			cEst = cEst || est
			continue
		}
		parte, err := dinero.MultiplicarDividir(int64(com), int64(t.MontoCentavos), int64(monto))
		if err != nil {
			return err
		}
		revertida += dinero.Centavos(parte)
		cEst = cEst || est
		digital = true
	}

	resto := d.MontoCentavos
	var pesos []dinero.Centavos
	var lineas []LineaDevolucionRentabilidad
	for _, l := range d.Lineas {
		resto -= l.MontoCentavos
		if esSenaOEnvase(l.Tipo) {
			continue
		}
		lineas = append(lineas, l)
		pesos = append(pesos, l.MontoCentavos)
	}
	var partes []dinero.Centavos
	if len(lineas) > 0 {
		var err error
		if partes, err = repartir(revertida, pesos); err != nil {
			return err
		}
	}
	for i, l := range lineas {
		if c.incluirDev != nil && !c.incluirDev(l) {
			continue
		}
		costo, gEst, err := c.costoLinea(l.ProductoID, l.CostoUnitarioCentavos, l.CostoEstimado, l.CantidadMilesimas, l.MontoCentavos)
		if err != nil {
			return err
		}
		if err := c.linea(l.Tipo, l.ProductoID, l.RubroID, l.Descripcion, -l.CantidadMilesimas, l.UnidadesPorPack,
			-l.MontoCentavos, -costo, -partes[i], gEst, cEst, digital); err != nil {
			return err
		}
		if l.CostoUnitarioCentavos <= 0 {
			clave := claveInforme{nombre: l.Descripcion}
			if l.ProductoID != nil {
				clave = claveInforme{id: *l.ProductoID}
			}
			c.producto(clave, l.ProductoID, l.Descripcion).sinCosto = true
		}
	}
	if resto != 0 && c.incluirDev == nil {
		// Sin detalle de líneas: se resta el monto con costo y comisión cero salvo la comisión revertida.
		sobra := revertida
		if len(lineas) > 0 {
			sobra = 0
		}
		clave := claveInforme{sinDetalle: true}
		if err := c.producto(clave, nil, NombreDevolucionesSinDetalle).sumar(-resto, 0, -sobra, false, cEst, digital); err != nil {
			return err
		}
		if err := c.rubro(clave, nil, NombreDevolucionesSinDetalle).sumar(-resto, 0, -sobra, false, cEst, digital); err != nil {
			return err
		}
	}
	return nil
}

func (c *calcRent) cobroRecibido(cr CobroRecibidoRentabilidad) error {
	medio := MedioTransferencia
	if cr.Tipo == "OTRO_INGRESO" {
		medio = MedioQR
	}
	cuenta := cr.CuentaCobroID
	v, _, err := c.comision(PagoRentabilidad{Medio: medio, CuentaCobroID: &cuenta, MontoCentavos: cr.MontoCentavos, ComisionReal: cr.ComisionReal, Fecha: cr.Fecha})
	if err != nil {
		return err
	}
	c.r.CobrosRecibidosCentavos, err = sumarCentavos(c.r.CobrosRecibidosCentavos, v)
	return err
}

// ArmarRentabilidad calcula el ranking por producto y rubro con la comisión
// prorrateada (RN-08, RN-26). Producto y rubro usan la misma clave y el mismo
// valor con ajustes que el informe de ventas, así que los montos coinciden.
func ArmarRentabilidad(d DatosRentabilidad) (Rentabilidad, error) {
	x := NuevoAcumuladorRentabilidad(d)
	if err := x.Ventas(d.Ventas); err != nil {
		return Rentabilidad{}, err
	}
	return x.Cerrar()
}

// AcumuladorRentabilidad arma lo mismo que ArmarRentabilidad recibiendo las ventas de a tramos, para no tener en
// memoria las de todo el período (auditoría 2026-12-26, B-016). El orden es el de siempre: todas las ventas, por
// fecha, y después devoluciones, cobros de cuenta y cobros recibidos.
type AcumuladorRentabilidad struct{ c *calcRent }

// NuevoAcumuladorRentabilidad recibe los datos del período; las ventas de d no se miran: van por Ventas.
func NuevoAcumuladorRentabilidad(d DatosRentabilidad) *AcumuladorRentabilidad {
	d.Ventas = nil
	return &AcumuladorRentabilidad{c: &calcRent{d: d, avisos: map[string]AvisoComision{}, prods: map[claveInforme]*acumProd{}, rubros: map[claveInforme]*acumRubro{}}}
}

// Ventas suma un tramo de ventas; los tramos van en orden de fecha.
func (x *AcumuladorRentabilidad) Ventas(ventas []VentaRentabilidad) error {
	for _, v := range ventas {
		if err := x.c.venta(v); err != nil {
			return err
		}
	}
	return nil
}

// Cerrar suma lo que no son ventas, ordena y devuelve el resultado.
func (x *AcumuladorRentabilidad) Cerrar() (Rentabilidad, error) {
	c, d := x.c, x.c.d
	for _, dev := range d.Devoluciones {
		if err := c.devolucion(dev); err != nil {
			return Rentabilidad{}, err
		}
	}
	for _, p := range d.PagosCC {
		v, _, err := c.comision(p)
		if err != nil {
			return Rentabilidad{}, err
		}
		c.r.CuentaCorrienteCentavos += v
	}
	for _, cr := range d.CobrosRecibidos {
		if err := c.cobroRecibido(cr); err != nil {
			return Rentabilidad{}, err
		}
	}

	var tot acumRent
	for _, p := range c.prods {
		imp := p.cerrar()
		if err := tot.sumar(imp.MontoCentavos, imp.CostoCentavos, imp.ComisionCentavos, imp.GananciaEstimada, imp.ComisionEstimada, imp.TuvoPagosDigitales); err != nil {
			return Rentabilidad{}, err
		}
		c.r.Productos = append(c.r.Productos, FilaProductoRentabilidad{ProductoID: p.id, Nombre: p.nombre,
			CantidadMilesimas: p.cant, Unidad: p.unidad, Tickets: p.tickets, SumaTicketsCentavos: p.suma, SinCostoCongelado: p.sinCosto, ImportesRentabilidad: imp})
	}
	c.r.Totales = tot.cerrar()
	for _, r := range c.rubros {
		c.r.Rubros = append(c.r.Rubros, FilaRubroRentabilidad{RubroID: r.id, Nombre: r.nombre, ImportesRentabilidad: r.cerrar()})
	}
	slices.SortFunc(c.r.Productos, func(x, y FilaProductoRentabilidad) int {
		return cmp.Or(cmp.Compare(y.NetaCentavos, x.NetaCentavos), cmp.Compare(x.Nombre, y.Nombre), cmp.Compare(idOCero(x.ProductoID), idOCero(y.ProductoID)))
	})
	slices.SortFunc(c.r.Rubros, func(x, y FilaRubroRentabilidad) int {
		return cmp.Or(cmp.Compare(y.NetaCentavos, x.NetaCentavos), cmp.Compare(x.Nombre, y.Nombre), cmp.Compare(idOCero(x.RubroID), idOCero(y.RubroID)))
	})
	for _, a := range c.avisos {
		c.r.Avisos = append(c.r.Avisos, a)
	}
	slices.SortFunc(c.r.Avisos, func(x, y AvisoComision) int {
		return cmp.Or(cmp.Compare(x.CuentaCobroID, y.CuentaCobroID), cmp.Compare(x.Medio, y.Medio), cmp.Compare(x.Mensaje, y.Mensaje))
	})
	return c.r, nil
}

// FiltroOferta elige las líneas de una oferta (OfertaID 0 = sin filtro).
type FiltroOferta struct {
	OfertaID       int64
	Disparadores   []int64
	MargenMinimoPB dinero.PuntosBasicos
}

// ConjuntoOferta es lo vendido de la oferta más sus disparadores, con el piso de RN-25 aplicado a lo vendido.
type ConjuntoOferta struct {
	ImportesRentabilidad
	MargenRequeridoCentavos dinero.Centavos
	CumplePiso              bool
}

// RentabilidadOferta es el resultado de una oferta (RF-85 b).
type RentabilidadOferta struct {
	VentasAsociadas int
	Oferta          ImportesRentabilidad
	Conjunto        ConjuntoOferta
	Avisos          []AvisoComision
}

// lineasDeOferta devuelve los ids de las líneas (no AJUSTE) de la venta que son de la oferta:
// con su oferta_id o ajustadas por un AJUSTE de la oferta.
func lineasDeOferta(v Venta, ofertaID int64) map[int64]bool {
	out := map[int64]bool{}
	for _, it := range v.Items {
		if it.Tipo == ItemAjuste {
			if it.OfertaID != nil && *it.OfertaID == ofertaID && it.ItemAjustadoID != nil && it.CantidadMilesimas > 0 {
				out[*it.ItemAjustadoID] = true
			}
			continue
		}
		if it.OfertaID != nil && *it.OfertaID == ofertaID {
			out[it.ID] = true
		}
	}
	return out
}

// ArmarRentabilidadOferta es ArmarRentabilidad con un filtro por oferta (RF-85 b, RN-25): la comisión
// de cada venta se reparte entre todas sus líneas y solo suman las de la oferta (y, en el conjunto,
// las de sus disparadores). Sin filtro coincide con ArmarRentabilidad.
func ArmarRentabilidadOferta(d DatosRentabilidad, f FiltroOferta) (RentabilidadOferta, error) {
	if f.OfertaID == 0 {
		r, err := ArmarRentabilidad(d)
		if err != nil {
			return RentabilidadOferta{}, err
		}
		res := RentabilidadOferta{VentasAsociadas: r.TicketsTotales, Oferta: r.Totales, Avisos: r.Avisos}
		res.Conjunto, err = cerrarConjunto(r.Totales, f.MargenMinimoPB)
		return res, err
	}
	disp := map[int64]bool{}
	for _, id := range f.Disparadores {
		disp[id] = true
	}
	var res RentabilidadOferta
	// Ventas asociadas: confirmadas o devueltas parcial con una línea de la oferta no devuelta del todo.
	asociadas := map[int64]map[int64]bool{} // venta → líneas de la oferta
	for _, v := range d.Ventas {
		if v.Venta.Estado != VentaConfirmada && v.Venta.Estado != VentaDevueltaParcial {
			continue
		}
		propias := lineasDeOferta(v.Venta, f.OfertaID)
		vivas := false
		for _, it := range v.Venta.Items {
			if propias[it.ID] && it.DevueltoMilesimas < it.CantidadMilesimas {
				vivas = true
			}
		}
		if vivas {
			res.VentasAsociadas++
		}
	}
	for _, v := range d.Ventas {
		asociadas[v.Venta.ID] = lineasDeOferta(v.Venta, f.OfertaID)
	}
	correr := func(conDisparadores bool) (ImportesRentabilidad, []AvisoComision, error) {
		c := &calcRent{d: d, avisos: map[string]AvisoComision{}, prods: map[claveInforme]*acumProd{}, rubros: map[claveInforme]*acumRubro{}}
		for _, v := range d.Ventas {
			propias := asociadas[v.Venta.ID]
			if len(propias) == 0 {
				continue
			}
			c.incluir = func(it ItemVenta) bool {
				if propias[it.ID] {
					return true
				}
				return conDisparadores && it.ProductoID != nil && disp[*it.ProductoID]
			}
			if err := c.venta(v); err != nil {
				return ImportesRentabilidad{}, nil, err
			}
		}
		c.incluirDev = func(l LineaDevolucionRentabilidad) bool {
			if l.OfertaID != nil && *l.OfertaID == f.OfertaID {
				return true
			}
			return conDisparadores && l.ProductoID != nil && disp[*l.ProductoID]
		}
		for _, dev := range d.Devoluciones {
			if err := c.devolucion(dev); err != nil {
				return ImportesRentabilidad{}, nil, err
			}
		}
		var tot acumRent
		for _, p := range c.prods {
			imp := p.cerrar()
			if err := tot.sumar(imp.MontoCentavos, imp.CostoCentavos, imp.ComisionCentavos, imp.GananciaEstimada, imp.ComisionEstimada, imp.TuvoPagosDigitales); err != nil {
				return ImportesRentabilidad{}, nil, err
			}
		}
		var avisos []AvisoComision
		for _, a := range c.avisos {
			avisos = append(avisos, a)
		}
		slices.SortFunc(avisos, func(x, y AvisoComision) int {
			return cmp.Or(cmp.Compare(x.CuentaCobroID, y.CuentaCobroID), cmp.Compare(x.Medio, y.Medio), cmp.Compare(x.Mensaje, y.Mensaje))
		})
		return tot.cerrar(), avisos, nil
	}
	var err error
	if res.Oferta, res.Avisos, err = correr(false); err != nil {
		return RentabilidadOferta{}, err
	}
	conj, _, err := correr(true)
	if err != nil {
		return RentabilidadOferta{}, err
	}
	res.Conjunto, err = cerrarConjunto(conj, f.MargenMinimoPB)
	return res, err
}

func cerrarConjunto(imp ImportesRentabilidad, pb dinero.PuntosBasicos) (ConjuntoOferta, error) {
	req, err := dinero.MargenRequerido(imp.CostoCentavos, pb)
	if err != nil {
		return ConjuntoOferta{}, err
	}
	return ConjuntoOferta{ImportesRentabilidad: imp, MargenRequeridoCentavos: req, CumplePiso: imp.GananciaCentavos >= req}, nil
}

// TicketProductos son los productos distintos de una venta, con ids ascendentes (RF-85 a).
type TicketProductos struct {
	VentaID     int64
	ProductoIDs []int64
}
