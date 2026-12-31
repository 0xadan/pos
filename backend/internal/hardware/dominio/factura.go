package dominio

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// ErrFacturaSinCAE: sin CAE no se imprime una factura (RN-13).
var ErrFacturaSinCAE = errors.New("hardware: la factura no tiene CAE")

// ErrNotaCreditoSinAsociado: una Nota de Crédito C no se imprime sin la factura que anula.
var ErrNotaCreditoSinAsociado = errors.New("hardware: la nota de crédito no tiene factura asociada")

// AsociadoFactura es la factura que anula una Nota de Crédito C.
type AsociadoFactura struct {
	TipoCbte, PuntoVenta int
	Numero               int64
}

const tipoCbteNotaCredito = 13

// DatosFactura es lo que lleva la Factura C impresa (11.1, RF-55). La arma el adaptador de fiscal; este paquete no
// conoce el módulo fiscal.
type DatosFactura struct {
	Comercio                           Comercio // fantasía, dirección y teléfono (comercio.json)
	RazonSocial, CUIT, IIBB, Domicilio string
	InicioActividades                  string // AAAA-MM-DD; se imprime dd/mm/aaaa
	PuntoVenta                         int
	Numero                             int64
	FechaCbte                          time.Time // día del comprobante
	DocTipo                            int       // 80 CUIT, 86 CUIL, 96 DNI, 99 sin identificar
	DocNro                             int64
	CondicionIVAID                     int    // 5 = Consumidor Final
	CondicionIVA                       string // nombre ya resuelto
	NumeroTicket                       int64
	MontoCentavos                      dinero.Centavos
	CAE, CAEVto                        string // CAEVto AAAA-MM-DD
	URLQR                              string
	TipoCbte                           int              // 0 u 11 = Factura C; 13 = Nota de Crédito C
	Asociado                           *AsociadoFactura // obligatorio con TipoCbte 13
	Prueba                             bool             // ARCA no está en producción: el CAE no vale (M174)
}

// ImpresoFactura compone y codifica la factura: un solo impreso con su corte y nunca el pulso del cajón.
func ImpresoFactura(d DatosFactura, columnas int) ([]byte, error) {
	lineas, err := ComponerFactura(d, columnas)
	if err != nil {
		return nil, err
	}
	return CodificarLineas(lineas), nil
}

// fechaDDMMAAAA pasa AAAA-MM-DD a dd/mm/aaaa; si no se puede, devuelve el texto tal cual.
func fechaDDMMAAAA(s string) string {
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return s
	}
	return t.Format("02/01/2006")
}

// ComponerFactura arma las líneas de la Factura C (11.1). El dato vacío del emisor no imprime su línea (decisión 5).
// Ninguna línea pasa del ancho.
func ComponerFactura(d DatosFactura, columnas int) ([]Linea, error) {
	if err := validarColumnas(columnas); err != nil {
		return nil, fmt.Errorf("componer factura: %w", err)
	}
	if d.CAE == "" {
		return nil, ErrFacturaSinCAE
	}
	esNC := d.TipoCbte == tipoCbteNotaCredito
	if esNC && d.Asociado == nil {
		return nil, ErrNotaCreditoSinAsociado
	}
	n := columnas
	l := encabezadoFactura(d, n, false)
	if d.NumeroTicket > 0 { // la factura de un cobro de cuenta no tiene ticket
		l = append(l, izquierda("Según ticket Nº "+strconv.FormatInt(d.NumeroTicket, 10)))
	}
	l = append(l, lineaTotal(d.MontoCentavos, n), separadorLinea(n))
	return append(l, autorizacionFactura(d)...), nil
}

// encabezadoFactura: emisor, tipo y número del comprobante y receptor; termina en un separador.
func encabezadoFactura(d DatosFactura, n int, reimpresion bool) []Linea {
	esNC := d.TipoCbte == tipoCbteNotaCredito
	var l []Linea
	if s := strings.TrimSpace(d.RazonSocial); s != "" {
		l = append(l, Linea{Texto: recortar(s, n), Alineacion: AlinearCentro, Negrita: true})
	}
	l = append(l, encabezadoComercio(d.Comercio, n)...)
	if reimpresion {
		l = append(l, Linea{Texto: "REIMPRESIÓN", Alineacion: AlinearCentro, Negrita: true})
	}
	l = append(l, izquierda(recortar("CUIT: "+d.CUIT, n)))
	if s := strings.TrimSpace(d.IIBB); s != "" {
		l = append(l, izquierda(recortar("Ing. Brutos: "+s, n)))
	}
	if s := strings.TrimSpace(d.Domicilio); s != "" {
		l = append(l, izquierda(recortar("Domicilio: "+s, n)))
	}
	if s := strings.TrimSpace(d.InicioActividades); s != "" {
		l = append(l, izquierda(recortar("Inicio de actividades: "+fechaDDMMAAAA(s), n)))
	}
	titulo, codigo := "FACTURA C", "Cód. 011"
	if esNC {
		titulo, codigo = "NOTA DE CRÉDITO C", "Cód. 013"
	}
	l = append(l,
		izquierda("Responsable Monotributo"),
		separadorLinea(n),
	)
	if d.Prueba {
		l = append(l, Linea{Texto: "PRUEBA - SIN VALIDEZ FISCAL", Alineacion: AlinearCentro, Negrita: true, DobleAlto: true})
	}
	l = append(l,
		Linea{Texto: titulo, Alineacion: AlinearCentro, Negrita: true, DobleAlto: true},
		Linea{Texto: codigo, Alineacion: AlinearCentro},
		izquierda(dosColumnas(fmt.Sprintf("Nº %05d-%08d", d.PuntoVenta, d.Numero),
			d.FechaCbte.In(locBuenosAires).Format("02/01/2006"), n)),
	)
	if esNC {
		l = append(l, izquierda(recortar(fmt.Sprintf("Asoc. Factura C Nº %05d-%08d", d.Asociado.PuntoVenta, d.Asociado.Numero), n)))
	}
	l = append(l, separadorLinea(n))
	if d.CondicionIVAID == 0 || d.CondicionIVAID == 5 {
		l = append(l, izquierda("A CONSUMIDOR FINAL"))
	}
	if d.DocTipo != 99 {
		etiqueta := EtiquetaDocFactura(d.DocTipo)
		l = append(l, izquierda(recortar(etiqueta+": "+strconv.FormatInt(d.DocNro, 10), n)))
	}
	if s := strings.TrimSpace(d.CondicionIVA); s != "" {
		l = append(l, izquierda(recortar("Cond. IVA: "+s, n)))
	}
	l = append(l,
		separadorLinea(n),
	)
	return l
}

// autorizacionFactura: CAE, vencimiento y QR.
func autorizacionFactura(d DatosFactura) []Linea {
	l := []Linea{
		izquierda("CAE: " + d.CAE),
		izquierda("Vto. CAE: " + fechaDDMMAAAA(d.CAEVto)),
	}
	if d.URLQR != "" {
		l = append(l, Linea{QR: d.URLQR, Alineacion: AlinearCentro})
	}
	return l
}

// EtiquetaDocFactura es el nombre del documento del receptor; "Doc." si no es DNI, CUIT ni CUIL.
func EtiquetaDocFactura(tipo int) string {
	switch tipo {
	case 80:
		return "CUIT"
	case 86:
		return "CUIL"
	case 96:
		return "DNI"
	}
	return "Doc."
}
