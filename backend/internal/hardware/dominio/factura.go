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
	n := columnas
	var l []Linea
	if s := strings.TrimSpace(d.RazonSocial); s != "" {
		l = append(l, Linea{Texto: recortar(s, n), Alineacion: AlinearCentro, Negrita: true})
	}
	l = append(l, encabezadoComercio(d.Comercio, n)...)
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
	l = append(l,
		izquierda("Responsable Monotributo"),
		separadorLinea(n),
		Linea{Texto: "FACTURA C", Alineacion: AlinearCentro, Negrita: true, DobleAlto: true},
		Linea{Texto: "Cód. 011", Alineacion: AlinearCentro},
		izquierda(dosColumnas(fmt.Sprintf("Nº %05d-%08d", d.PuntoVenta, d.Numero),
			d.FechaCbte.In(locBuenosAires).Format("02/01/2006"), n)),
		separadorLinea(n),
	)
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
		izquierda("Según ticket Nº "+strconv.FormatInt(d.NumeroTicket, 10)),
		Linea{Texto: dosColumnas("TOTAL", dinero.FormatearImpreso(d.MontoCentavos), n), Negrita: true, DobleAlto: true},
		separadorLinea(n),
		izquierda("CAE: "+d.CAE),
		izquierda("Vto. CAE: "+fechaDDMMAAAA(d.CAEVto)),
	)
	if d.URLQR != "" {
		l = append(l, Linea{QR: d.URLQR, Alineacion: AlinearCentro})
	}
	return l, nil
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
