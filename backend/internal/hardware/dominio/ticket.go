package dominio

import (
	"fmt"
	"pos/backend/internal/shared/reloj"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// lineasDescripcion es el máximo de renglones de la descripción de un ítem.
const lineasDescripcion = 2

// lineasNota alcanza para las 120 letras de la nota a 42 columnas.
const lineasNota = 6

// lineasOferta alcanza para el título de una oferta con «(N veces)».
const lineasOferta = 3

var locBuenosAires = reloj.ZonaAR()

// DatosTicket es lo que lleva el ticket no fiscal de una venta confirmada.
// RF-04 11.1.
type DatosTicket struct {
	Comercio       Comercio
	NumeroTicket   int64
	FechaHora      time.Time // confirmación; se imprime en Buenos Aires
	Operador       string
	Items          []ItemTicket
	Ajustes        []AjusteTicket
	TotalCentavos  dinero.Centavos
	Pagos          []PagoTicket
	VueltoCentavos dinero.Centavos
	Cliente        *ClienteTicket // si hubo fiado
	Reimpresion    bool           // RF-47
	// ComprobanteEnTramite agrega la leyenda "Comprobante en trámite" cuando la venta tiene una factura sin CAE
	// todavía (RN-13, T-PC3-06).
	ComprobanteEnTramite bool
	Nota                 string // nota del ticket, al pie
}

// ItemTicket es un ítem activo. El importe se imprime tal cual (RN-06).
type ItemTicket struct {
	Descripcion            string
	Pesable                bool
	CantidadMilesimas      dinero.Milesimas
	PrecioUnitarioCentavos dinero.Centavos
	ImporteCentavos        dinero.Centavos
	Ofertas                []AjusteTicket // descuentos de oferta, debajo del ítem
}

// AjusteTicket es un descuento o recargo sobre el total.
type AjusteTicket struct {
	Descripcion     string
	ImporteCentavos dinero.Centavos
}

// PagoTicket es un pago por medio. Si RecibidoCentavos supera al monto (efectivo
// con vuelto), se imprime lo recibido.
type PagoTicket struct {
	Medio            string
	MontoCentavos    dinero.Centavos
	RecibidoCentavos dinero.Centavos
}

// ClienteTicket es el cliente del fiado con su saldo después de la venta.
type ClienteTicket struct {
	Nombre        string
	SaldoCentavos dinero.Centavos
}

// ImpresoTicket compone y codifica el ticket.
func ImpresoTicket(d DatosTicket, columnas int) ([]byte, error) {
	lineas, err := ComponerTicket(d, columnas)
	if err != nil {
		return nil, err
	}
	return CodificarLineas(lineas), nil
}

// ComponerTicket arma las líneas del ticket a columnas (42 o 48). Ninguna
// línea pasa del ancho (contado en caracteres). RF-04 RF-47 11.1.
func ComponerTicket(d DatosTicket, columnas int) ([]Linea, error) {
	if err := validarColumnas(columnas); err != nil {
		return nil, fmt.Errorf("componer ticket: %w", err)
	}
	n := columnas
	l := encabezadoComercio(d.Comercio, n)
	if d.Reimpresion {
		l = append(l, Linea{Texto: "REIMPRESIÓN", Alineacion: AlinearCentro, Negrita: true})
	}
	l = append(l, separadorLinea(n))
	l = append(l, datosVenta(d, n)...)
	l = append(l, separadorLinea(n))
	l = append(l, renglonesVenta(d, n)...)
	l = append(l, separadorLinea(n), lineaTotal(d.TotalCentavos, n))
	l = append(l, pagosVenta(d, n)...)
	l = append(l,
		separadorLinea(n),
		Linea{Texto: "Documento no válido como factura", Alineacion: AlinearCentro},
	)
	if d.ComprobanteEnTramite {
		l = append(l, Linea{Texto: "Comprobante en trámite", Alineacion: AlinearCentro})
	}
	return append(l, pieVenta(d, n)...), nil
}

// datosVenta: número de ticket con fecha y hora, y operador.
func datosVenta(d DatosTicket, n int) []Linea {
	fecha := d.FechaHora.In(locBuenosAires).Format("02/01/2006 15:04")
	l := []Linea{izquierda(dosColumnas("Ticket Nº "+strconv.FormatInt(d.NumeroTicket, 10), fecha, n))}
	if op := strings.TrimSpace(d.Operador); op != "" {
		l = append(l, izquierda(recortar("Operador: "+op, n)))
	}
	return l
}

// renglonesVenta: los ítems con sus ofertas y las líneas de ajuste.
func renglonesVenta(d DatosTicket, n int) []Linea {
	var l []Linea
	for _, it := range d.Items {
		for _, r := range partirPorPalabra(it.Descripcion, n, lineasDescripcion) {
			l = append(l, izquierda(r))
		}
		l = append(l, izquierda(dosColumnas(detalleItem(it), dinero.FormatearImpreso(it.ImporteCentavos), n)))
		for _, o := range it.Ofertas {
			l = append(l, renglonesOferta(o, n)...)
		}
	}
	for _, a := range d.Ajustes {
		l = append(l, izquierda(dosColumnas(normalizar(a.Descripcion), dinero.FormatearImpreso(a.ImporteCentavos), n)))
	}
	return l
}

func lineaTotal(total dinero.Centavos, n int) Linea {
	return Linea{Texto: dosColumnas("TOTAL", dinero.FormatearImpreso(total), n), Negrita: true, DobleAlto: true}
}

// pagosVenta: pagos por medio, vuelto y cliente con su saldo.
func pagosVenta(d DatosTicket, n int) []Linea {
	var l []Linea
	for _, p := range d.Pagos {
		monto := p.MontoCentavos
		if p.RecibidoCentavos > monto {
			monto = p.RecibidoCentavos
		}
		l = append(l, izquierda(dosColumnas(normalizar(p.Medio), dinero.FormatearImpreso(monto), n)))
	}
	if d.VueltoCentavos > 0 {
		l = append(l, izquierda(dosColumnas("Vuelto", dinero.FormatearImpreso(d.VueltoCentavos), n)))
	}
	if d.Cliente != nil {
		l = append(l,
			izquierda(recortar("Cliente: "+normalizar(d.Cliente.Nombre), n)),
			izquierda(dosColumnas("Saldo", dinero.FormatearImpreso(d.Cliente.SaldoCentavos), n)),
		)
	}
	return l
}

// pieVenta: la nota del ticket y el mensaje al pie del comercio.
func pieVenta(d DatosTicket, n int) []Linea {
	var l []Linea
	if nota := normalizar(d.Nota); nota != "" {
		l = append(l, separadorLinea(n))
		for _, r := range partirPorPalabra("Nota: "+nota, n, lineasNota) {
			l = append(l, izquierda(r))
		}
	}
	if pie := strings.TrimSpace(d.Comercio.MensajePie); pie != "" {
		l = append(l, Linea{Texto: recortar(pie, n), Alineacion: AlinearCentro})
	}
	return l
}

// encabezadoComercio: nombre centrado en negrita, dirección y "Tel. …"
// centrados; el dato vacío no tiene línea.
func encabezadoComercio(c Comercio, n int) []Linea {
	var l []Linea
	if s := strings.TrimSpace(c.NombreFantasia); s != "" {
		l = append(l, Linea{Texto: recortar(s, n), Alineacion: AlinearCentro, Negrita: true})
	}
	if s := strings.TrimSpace(c.Direccion); s != "" {
		l = append(l, Linea{Texto: recortar(s, n), Alineacion: AlinearCentro})
	}
	if s := strings.TrimSpace(c.Telefono); s != "" {
		l = append(l, Linea{Texto: recortar("Tel. "+s, n), Alineacion: AlinearCentro})
	}
	return l
}

// renglonesOferta parte el título largo para que no se corte, con el importe en el último renglón.
func renglonesOferta(o AjusteTicket, n int) []Linea {
	importe := dinero.FormatearImpreso(o.ImporteCentavos)
	rs := partirPorPalabra(o.Descripcion, n-utf8.RuneCountInString(importe)-1, lineasOferta)
	if len(rs) == 0 {
		rs = []string{""}
	}
	var l []Linea
	for _, r := range rs[:len(rs)-1] {
		l = append(l, izquierda(r))
	}
	return append(l, izquierda(dosColumnas(rs[len(rs)-1], importe, n)))
}

func detalleItem(it ItemTicket) string {
	precio := dinero.FormatearImpreso(it.PrecioUnitarioCentavos)
	if it.Pesable {
		return "  " + cantidad(it.CantidadMilesimas, true) + " kg x " + precio + "/kg"
	}
	return "  " + cantidad(it.CantidadMilesimas, false) + " x " + precio
}

// cantidad formatea milésimas: "0,350" (siempre tres decimales en pesables),
// "3" si es entera y no pesable.
func cantidad(m dinero.Milesimas, pesable bool) string {
	v := int64(m)
	signo := ""
	if v < 0 {
		signo, v = "-", -v
	}
	ent, frac := v/1000, v%1000
	if !pesable && frac == 0 {
		return signo + strconv.FormatInt(ent, 10)
	}
	return fmt.Sprintf("%s%d,%03d", signo, ent, frac)
}

func izquierda(texto string) Linea { return Linea{Texto: texto} }

func separadorLinea(n int) Linea { return Linea{Texto: strings.Repeat("-", n)} }

// dosColumnas pone izq a la izquierda y der a la derecha con al menos un
// espacio; si no entra, recorta izq.
func dosColumnas(izq, der string, n int) string {
	der = recortar(der, n)
	lugar := n - utf8.RuneCountInString(der) - 1
	if lugar < 0 {
		return der
	}
	izq = recortar(izq, lugar)
	return izq + strings.Repeat(" ", n-utf8.RuneCountInString(izq)-utf8.RuneCountInString(der)) + der
}

// recortar deja s en a lo sumo n caracteres.
func recortar(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:max(n, 0)])
}

// NombreMedioTicket devuelve el rótulo impreso de cada medio de pago (RF-04, RF-06).
func NombreMedioTicket(medio string) string {
	switch strings.ToUpper(strings.TrimSpace(medio)) {
	case "EFECTIVO":
		return "Efectivo"
	case "TRANSFERENCIA":
		return "Transferencia"
	case "QR":
		return "QR"
	case "TARJETA":
		return "Tarjeta"
	case "FIADO":
		return "Fiado"
	default:
		return medio
	}
}

// normalizar saca espacios de más.
func normalizar(s string) string { return strings.Join(strings.Fields(s), " ") }

// partirPorPalabra corta s en renglones de hasta n caracteres, por palabra
// (una palabra más larga que n se corta), y se queda con los primeros max.
func partirPorPalabra(s string, n, maxRenglones int) []string {
	var renglones []string
	var actual []rune
	for _, palabra := range strings.Fields(s) {
		p := []rune(palabra)
		for len(p) > 0 {
			sep := 0
			if len(actual) > 0 {
				sep = 1
			}
			libre := n - len(actual) - sep
			if len(p) <= libre {
				if sep == 1 {
					actual = append(actual, ' ')
				}
				actual = append(actual, p...)
				p = nil
				continue
			}
			if len(actual) > 0 {
				renglones = append(renglones, string(actual))
				actual = nil
				continue
			}
			renglones = append(renglones, string(p[:n]))
			p = p[n:]
		}
		if len(renglones) >= maxRenglones {
			break
		}
	}
	if len(actual) > 0 {
		renglones = append(renglones, string(actual))
	}
	if len(renglones) > maxRenglones {
		renglones = renglones[:maxRenglones]
	}
	return renglones
}
