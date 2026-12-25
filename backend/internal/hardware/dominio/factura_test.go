// T-PC3-06 (RF-55, RN-04, RN-13, 11.1 "Factura C", CP-23): contenido de la
// Factura C impresa y de la leyenda "Comprobante en trámite" del ticket.
//
// Contrato que asumen estas pruebas (package dominio de hardware):
//
//	type DatosFactura struct {
//		Comercio          Comercio         // fantasía, dirección y teléfono (comercio.json)
//		RazonSocial, CUIT, IIBB, Domicilio string
//		InicioActividades string           // AAAA-MM-DD; se imprime dd/mm/aaaa
//		PuntoVenta        int
//		Numero            int64
//		FechaCbte         time.Time        // día del comprobante (mediodía UTC = mismo día en Buenos Aires)
//		DocTipo           int              // 80 CUIT, 86 CUIL, 96 DNI, 99 sin identificar
//		DocNro            int64
//		CondicionIVAID    int              // 5 = Consumidor Final
//		CondicionIVA      string           // nombre ya resuelto (caché o respaldo)
//		NumeroTicket      int64
//		MontoCentavos     dinero.Centavos
//		CAE, CAEVto       string           // CAEVto AAAA-MM-DD
//		URLQR             string
//	}
//	func ComponerFactura(d DatosFactura, columnas int) ([]Linea, error)
//	func ImpresoFactura(d DatosFactura, columnas int) ([]byte, error)  // ESC @ … un solo corte; nunca pulso
//	var ErrFacturaSinCAE error                                         // sin CAE no se imprime
//	DatosTicket.ComprobanteEnTramite bool                              // agrega la leyenda
//
// Líneas (texto exacto, cada una seguida de LF), en este orden:
//
//	razón social (centrada, negrita) · fantasía/dirección/"Tel. …" de Comercio si están ·
//	"CUIT: <cuit>" · "Ing. Brutos: <iibb>" · "Domicilio: <dom>" · "Inicio de actividades: dd/mm/aaaa" ·
//	"Responsable Monotributo" (fijo) · separador · "FACTURA C" (centrada, negrita, doble alto) ·
//	"Cód. 011" (centrada) · fila("Nº 00002-00000123", "05/12/2026") · separador ·
//	"A CONSUMIDOR FINAL" (solo condición 5) · "DNI|CUIT|CUIL: <número completo>" (solo documento ≠ 99) ·
//	"Cond. IVA: <nombre>" · separador · "Según ticket Nº <n>" · fila("TOTAL", "$4.950,00") (negrita, doble alto) ·
//	separador · "CAE: <cae>" · "Vto. CAE: dd/mm/aaaa" · QR (centrado, última línea).
//
// Un dato vacío del emisor (IIBB, domicilio, inicio) no imprime su línea
// (decisión 5). La leyenda del ticket es "Comprobante en trámite", centrada,
// justo después de "Documento no válido como factura".
package dominio_test

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"pos/backend/internal/hardware/dominio"
)

const urlQRFactura = "https://www.arca.gob.ar/fe/qr/?p=eyJ2ZXIiOjEsImZlY2hhIjoiMjAyNi0xMi0wNSJ9"

var fechaFactura = time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)

// datosFacturaCF es la Factura C del ticket Nº 123 (CP-04: $4.950,00) a
// consumidor final, del Monotributo de Pérez.
func datosFacturaCF() dominio.DatosFactura {
	return dominio.DatosFactura{
		Comercio:          comercioEjemplo,
		RazonSocial:       "Pérez Juan Carlos",
		CUIT:              "20123456786",
		IIBB:              "901-123456-7",
		Domicilio:         "Calle Falsa 123, Peñaflor",
		InicioActividades: "2019-03-01",
		PuntoVenta:        2, Numero: 123, FechaCbte: fechaFactura,
		DocTipo: 99, DocNro: 0, CondicionIVAID: 5, CondicionIVA: "Consumidor Final",
		NumeroTicket: 123, MontoCentavos: 495000,
		CAE: "70123456789012", CAEVto: "2026-12-15", URLQR: urlQRFactura,
	}
}

func datosFacturaDNI() dominio.DatosFactura {
	d := datosFacturaCF()
	d.Numero, d.DocTipo, d.DocNro = 124, 96, 30123456
	return d
}

func datosFacturaCUITRI() dominio.DatosFactura {
	d := datosFacturaCF()
	d.Numero, d.DocTipo, d.DocNro = 125, 80, 30712345678
	d.CondicionIVAID, d.CondicionIVA = 1, "IVA Responsable Inscripto"
	d.MontoCentavos = 1234500
	return d
}

func datosFacturaSinDatosEmisor() dominio.DatosFactura {
	d := datosFacturaCF()
	d.IIBB, d.Domicilio, d.InicioActividades = "", "", ""
	return d
}

// textos devuelve el texto de las líneas, sin las de QR.
func textosFactura(ls []dominio.Linea) []string {
	var out []string
	for _, l := range ls {
		if l.QR == "" {
			out = append(out, l.Texto)
		}
	}
	return out
}

func indice(textos []string, s string) int {
	for i, t := range textos {
		if t == s {
			return i
		}
	}
	return -1
}

// RF-55 RN-04 11.1 CP-23: la Factura C de consumidor final, a 42 y 48 columnas.
func TestComponerFactura_ConsumidorFinal(t *testing.T) {
	for _, n := range []int{42, 48} {
		ls, err := dominio.ComponerFactura(datosFacturaCF(), n)
		if err != nil {
			t.Fatalf("ComponerFactura(%d): %v", n, err)
		}
		tx := textosFactura(ls)
		orden := []string{
			"Pérez Juan Carlos", "Almacén La Esquina", "CUIT: 20123456786", "Ing. Brutos: 901-123456-7",
			"Domicilio: Calle Falsa 123, Peñaflor", "Inicio de actividades: 01/03/2019", "Responsable Monotributo",
			"FACTURA C", "Cód. 011", fila("Nº 00002-00000123", "05/12/2026", n),
			"A CONSUMIDOR FINAL", "Cond. IVA: Consumidor Final",
			"Según ticket Nº 123", fila("TOTAL", "$4.950,00", n),
			"CAE: 70123456789012", "Vto. CAE: 15/12/2026",
		}
		ant := -1
		for _, s := range orden {
			i := indice(tx, s)
			if i < 0 {
				t.Errorf("%d cols: falta la línea %q en %q", n, s, tx)
				continue
			}
			if i <= ant {
				t.Errorf("%d cols: %q está fuera de orden", n, s)
			}
			ant = i
		}
		for _, l := range ls {
			if utf8.RuneCountInString(l.Texto) > n {
				t.Errorf("%d cols: la línea %q pasa del ancho", n, l.Texto)
			}
		}
		if ult := ls[len(ls)-1]; ult.QR != urlQRFactura || ult.Alineacion != dominio.AlinearCentro {
			t.Errorf("%d cols: la última línea tiene que ser el QR centrado, es %+v", n, ult)
		}
		if i := indice(tx, "FACTURA C"); i >= 0 {
			for _, l := range ls {
				if l.Texto == "FACTURA C" && (!l.DobleAlto || l.Alineacion != dominio.AlinearCentro) {
					t.Errorf("FACTURA C tiene que ir centrada y en doble alto: %+v", l)
				}
			}
		}
		if bytes.Contains(bytesFacturaCF(t, n), []byte("Cobro de cuenta")) {
			t.Error("11.1 / enmienda 1: nunca 'Cobro de cuenta'")
		}
	}
}

// bytesFacturaCF arma los bytes de la Factura C de ejemplo.
func bytesFacturaCF(t *testing.T, n int) []byte {
	t.Helper()
	b, err := dominio.ImpresoFactura(datosFacturaCF(), n)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// RF-55 11.1 (decisión 8): el documento completo, con su etiqueta, sin mascarar.
func TestComponerFactura_Receptor(t *testing.T) {
	casos := []struct {
		nombre   string
		datos    dominio.DatosFactura
		quiero   []string
		noQuiero []string
	}{
		{"DNI con condición CF", datosFacturaDNI(),
			[]string{"A CONSUMIDOR FINAL", "DNI: 30123456", "Cond. IVA: Consumidor Final"}, []string{"CUIT: 30712345678"}},
		{"CUIT de Responsable Inscripto", datosFacturaCUITRI(),
			[]string{"CUIT: 30712345678", "Cond. IVA: IVA Responsable Inscripto"}, []string{"A CONSUMIDOR FINAL"}},
		{"CUIL", func() dominio.DatosFactura {
			d := datosFacturaCF()
			d.DocTipo, d.DocNro = 86, 20301234567
			return d
		}(), []string{"CUIL: 20301234567"}, nil},
	}
	for _, c := range casos {
		ls, err := dominio.ComponerFactura(c.datos, 42)
		if err != nil {
			t.Fatalf("%s: %v", c.nombre, err)
		}
		tx := textosFactura(ls)
		for _, s := range c.quiero {
			if indice(tx, s) < 0 {
				t.Errorf("%s: falta %q en %q", c.nombre, s, tx)
			}
		}
		for _, s := range c.noQuiero {
			if indice(tx, s) >= 0 {
				t.Errorf("%s: no tendría que estar %q", c.nombre, s)
			}
		}
	}
	// Consumidor final sin documento: no hay línea de documento.
	ls, _ := dominio.ComponerFactura(datosFacturaCF(), 42)
	for _, s := range textosFactura(ls) {
		if strings.HasPrefix(s, "DNI:") || strings.HasPrefix(s, "CUIL:") || strings.HasPrefix(s, "CUIT: 0") {
			t.Errorf("CF sin documento no imprime documento: %q", s)
		}
	}
}

// RF-55 11.1 (decisión 5): el dato faltante del emisor se omite; el resto sale.
func TestComponerFactura_SinDatosEmisor(t *testing.T) {
	ls, err := dominio.ComponerFactura(datosFacturaSinDatosEmisor(), 42)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range textosFactura(ls) {
		for _, pref := range []string{"Ing. Brutos", "Domicilio:", "Inicio de actividades"} {
			if strings.HasPrefix(s, pref) {
				t.Errorf("imprimió %q sin el dato", s)
			}
		}
	}
	tx := textosFactura(ls)
	for _, s := range []string{"Pérez Juan Carlos", "CUIT: 20123456786", "Responsable Monotributo", "CAE: 70123456789012"} {
		if indice(tx, s) < 0 {
			t.Errorf("falta %q", s)
		}
	}
}

// RF-55 11.1 (auditoría M174): fuera de producción, la factura y la nota de crédito dicen que no valen.
func TestComponerFactura_ModoPrueba(t *testing.T) {
	const leyenda = "PRUEBA - SIN VALIDEZ FISCAL"
	for _, c := range []struct {
		titulo string
		datos  dominio.DatosFactura
	}{{"FACTURA C", datosFacturaCF()}, {"NOTA DE CRÉDITO C", datosNotaCredito()}} {
		for _, n := range []int{42, 48} {
			ls, err := dominio.ComponerFactura(c.datos, n)
			if err != nil {
				t.Fatal(err)
			}
			if indice(textosFactura(ls), leyenda) >= 0 {
				t.Errorf("%s: en producción no lleva la leyenda de prueba", c.titulo)
			}
			c.datos.Prueba = true
			if ls, err = dominio.ComponerFactura(c.datos, n); err != nil {
				t.Fatal(err)
			}
			c.datos.Prueba = false
			tx := textosFactura(ls)
			i := indice(tx, leyenda)
			if i < 0 || i+1 != indice(tx, c.titulo) {
				t.Errorf("%s a %d: falta %q justo antes del título en %q", c.titulo, n, leyenda, tx)
			}
		}
	}
}

// RF-55 RN-13 11.1: nunca una factura sin CAE; columnas inválidas.
func TestImpresoFactura_Errores(t *testing.T) {
	d := datosFacturaCF()
	d.CAE, d.CAEVto = "", ""
	if _, err := dominio.ImpresoFactura(d, 42); !errors.Is(err, dominio.ErrFacturaSinCAE) {
		t.Errorf("sin CAE: error = %v; quiero ErrFacturaSinCAE", err)
	}
	if _, err := dominio.ComponerFactura(d, 42); !errors.Is(err, dominio.ErrFacturaSinCAE) {
		t.Errorf("ComponerFactura sin CAE: error = %v; quiero ErrFacturaSinCAE", err)
	}
	if _, err := dominio.ImpresoFactura(datosFacturaCF(), 40); !errors.Is(err, dominio.ErrColumnasInvalidas) {
		t.Errorf("40 columnas: error = %v; quiero ErrColumnasInvalidas", err)
	}
}

// RN-13 11.1: la factura no abre el cajón y termina con UN corte.
func TestImpresoFactura_SinPulsoUnCorte(t *testing.T) {
	b, err := dominio.ImpresoFactura(datosFacturaCF(), 48)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.HasPrefix(b, prefijoTicket) || !bytes.HasSuffix(b, cmdCorte) || bytes.Count(b, cmdCorte) != 1 {
		t.Errorf("tiene que ser ESC @ ESC t 19 … un solo corte:\n%s", volcar(b))
	}
	if bytes.Contains(b, prefijoPulso) {
		t.Errorf("la factura no abre el cajón:\n%s", volcar(b))
	}
	if !bytes.Contains(b, cmdQRGuardar(urlQRFactura)) {
		t.Errorf("falta el QR con la URL de ARCA:\n%s", volcar(b))
	}
	if !bytes.Contains(b, pc858Ref("Pérez Juan Carlos\n")) {
		t.Errorf("la razón social con tilde no salió en PC858:\n%s", volcar(b))
	}
}

// RN-13 11.1: leyenda "Comprobante en trámite" solo si hay PendienteCAE, justo
// después de "Documento no válido como factura". Sin la marca, el ticket no
// cambia ni un byte (goldens PC-1 intactos).
func TestTicket_ComprobanteEnTramite(t *testing.T) {
	d := datosEfectivoVuelto()
	sin, err := dominio.ImpresoTicket(d, 48)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(sin, pc858Ref("Comprobante en trámite")) {
		t.Error("sin pendientes no hay leyenda")
	}
	d.ComprobanteEnTramite = true
	con, err := dominio.ImpresoTicket(d, 48)
	if err != nil {
		t.Fatal(err)
	}
	quiero := pc858Ref("Documento no válido como factura\n")
	i := bytes.Index(con, quiero)
	if i < 0 || !bytes.Contains(con[i:], pc858Ref("Comprobante en trámite\n")) {
		t.Errorf("la leyenda tiene que ir después de 'Documento no válido como factura':\n%s", volcar(con))
	}
	if bytes.Count(con, cmdCorte) != 1 || bytes.Contains(con, prefijoPulso) {
		t.Errorf("un corte y sin pulso:\n%s", volcar(con))
	}
}
