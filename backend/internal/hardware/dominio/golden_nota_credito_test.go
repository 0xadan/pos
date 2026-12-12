// T-PC3-07 (RF-38, CP-11, 11.1 "Factura C" + propuesta 0032 "Nota de crédito C impresa"): la Nota de Crédito C impresa
// desde Alt+T, a 42 y 48 columnas, con golden ESC/POS. Sin pulso de cajón y con un solo corte.
//
// Contrato fijado (lo implementa dev-backend en hardware/dominio/factura.go; es nuevo):
//
//	DatosFactura.TipoCbte int                    // 0 u 11 = Factura C (sin cambios); 13 = Nota de Crédito C
//	DatosFactura.Asociado *AsociadoFactura       // obligatorio con TipoCbte 13; si falta, ComponerFactura devuelve ErrNotaCreditoSinAsociado
//	type AsociadoFactura struct{ TipoCbte, PuntoVenta int; Numero int64 }
//	var ErrNotaCreditoSinAsociado error
//
// Con TipoCbte 13 cambian solo tres líneas del layout de la Factura C: el título "NOTA DE CRÉDITO C" (centrado, negrita,
// doble alto), "Cód. 013" y, justo después de la fila del número y la fecha, "Asoc. Factura C Nº 00002-00000124"
// (izquierda). El resto (emisor, receptor, "Según ticket Nº", TOTAL, CAE, QR) es el de la Factura C.
//
// Los archivos testdata/escpos/nota-credito-c-{42,48}.{bin,txt} los genera el implementador y se revisa el volcado:
//
//	go test ./internal/hardware/dominio -run 'TestComponerNotaCredito' -args -actualizar
//
// Hasta entonces fallan con "falta ...bin" (a propósito); el contenido clave se verifica sin depender del golden.
package dominio_test

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/hardware/dominio"
)

// QR con tipoCmp 13: {"ver":1,"fecha":"2026-12-05","cuit":20123456786,"ptoVta":2,"tipoCmp":13,"nroCmp":7,...}
const urlQRNotaCredito = "https://www.afip.gob.ar/fe/qr/?p=eyJ2ZXIiOjEsImZlY2hhIjoiMjAyNi0xMi0wNSIsImN1aXQiOjIwMTIzNDU2Nzg2LCJwdG9WdGEiOjIsInRpcG9DbXAiOjEzLCJucm9DbXAiOjd9"

// datosNotaCredito es la NC Nº 00002-00000007 de $1.200,00 contra la Factura C Nº 00002-00000124 (DNI 30123456).
func datosNotaCredito() dominio.DatosFactura {
	d := datosFacturaDNI()
	d.TipoCbte = 13
	d.Asociado = &dominio.AsociadoFactura{TipoCbte: 11, PuntoVenta: 2, Numero: 124}
	d.Numero, d.MontoCentavos = 7, 120000
	d.CAE, d.CAEVto, d.URLQR = "70123456789099", "2026-12-15", urlQRNotaCredito
	return d
}

func casoNotaCredito(n int) casoGolden {
	return casoGolden{
		nombre:  "nota-credito-c-" + map[int]string{42: "42", 48: "48"}[n],
		generar: factura(datosNotaCredito, n), ticket: true,
		contiene: []string{"NOTA DE CRÉDITO C", "Cód. 013", "Asoc. Factura C Nº 00002-00000124",
			fila("Nº 00002-00000007", "05/12/2026", n), "A CONSUMIDOR FINAL", "DNI: 30123456",
			fila("TOTAL", "$1.200,00", n), "CAE: 70123456789099", "Vto. CAE: 15/12/2026", "Pérez Juan Carlos", "CUIT: 20123456786"},
	}
}

// RF-38 CP-11 11.1: contenido, orden y límites de la NC, sin depender del golden.
func TestComponerNotaCredito_Contenido(t *testing.T) {
	for _, n := range []int{42, 48} {
		ls, err := dominio.ComponerFactura(datosNotaCredito(), n)
		if err != nil {
			t.Fatalf("ComponerFactura(%d): %v", n, err)
		}
		textos := textosFactura(ls)
		titulo := indice(textos, "NOTA DE CRÉDITO C")
		codigo := indice(textos, "Cód. 013")
		fila := indice(textos, fila("Nº 00002-00000007", "05/12/2026", n))
		asoc := indice(textos, "Asoc. Factura C Nº 00002-00000124")
		if titulo < 0 || codigo != titulo+1 || fila != codigo+1 || asoc != fila+1 {
			t.Errorf("%d col: orden título/código/número/asociado = %d/%d/%d/%d; quiero consecutivos\n%v", n, titulo, codigo, fila, asoc, textos)
		}
		for _, no := range []string{"FACTURA C", "Cód. 011"} {
			if indice(textos, no) >= 0 {
				t.Errorf("%d col: la NC no puede decir %q", n, no)
			}
		}
		for i, l := range ls {
			if l.Texto != "" && len([]rune(l.Texto)) > n {
				t.Errorf("%d col: la línea %d pasa del ancho: %q", n, i, l.Texto)
			}
		}
		ult := ls[len(ls)-1]
		if ult.QR != urlQRNotaCredito {
			t.Errorf("%d col: la última línea tiene que ser el QR de la NC; vino %+v", n, ult)
		}
	}
}

// RF-38 11.1: la NC sin su factura asociada no se imprime; la Factura C sigue igual.
func TestComponerNotaCredito_SinAsociadoYFacturaIntacta(t *testing.T) {
	d := datosNotaCredito()
	d.Asociado = nil
	if _, err := dominio.ComponerFactura(d, 42); !errors.Is(err, dominio.ErrNotaCreditoSinAsociado) {
		t.Errorf("error = %v; quiero ErrNotaCreditoSinAsociado", err)
	}
	f := datosFacturaCF()
	f.TipoCbte = 11
	conTipo, err1 := dominio.ImpresoFactura(f, 42)
	sinTipo, err2 := dominio.ImpresoFactura(datosFacturaCF(), 42)
	if err1 != nil || err2 != nil || !bytes.Equal(conTipo, sinTipo) {
		t.Errorf("TipoCbte 0 y 11 tienen que imprimir la misma Factura C (err %v, %v)", err1, err2)
	}
	if ls, _ := dominio.ComponerFactura(datosFacturaCF(), 42); indice(textosFactura(ls), "Cód. 011") < 0 {
		t.Error("la Factura C sigue diciendo Cód. 011")
	}
}

func goldenNotaCredito(t *testing.T, n int) {
	t.Helper()
	c := casoNotaCredito(n)
	got, err := c.generar()
	if err != nil {
		t.Fatalf("generar: %v", err)
	}
	verificarContenido(t, c, got) // ESC @ ESC t 19, un solo corte, sin pulso del cajón
	rutaBin := filepath.Join(dirEscpos, c.nombre+".bin")
	rutaTxt := filepath.Join(dirEscpos, c.nombre+".txt")
	if *actualizar {
		if err := os.WriteFile(rutaBin, got, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(rutaTxt, []byte(volcar(got)), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(rutaBin)
	if errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("falta %s; generalo con -args -actualizar y revisá el volcado.\nVolcado actual:\n%s", rutaBin, volcar(got))
	}
	if err != nil {
		t.Fatal(err)
	}
	txt, err := os.ReadFile(rutaTxt)
	if err != nil {
		t.Fatalf("falta el volcado %s: %v", rutaTxt, err)
	}
	if volcar(want) != string(txt) {
		t.Errorf("%s no es el volcado de %s (se editó uno sin el otro)", rutaTxt, rutaBin)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("bytes distintos del golden %s.\n%s", rutaBin, diferenciaVolcados(volcar(got), volcar(want)))
	}
	if !strings.Contains(string(want), "NOTA") {
		t.Errorf("el golden no parece una nota de crédito")
	}
}

// RF-38 CP-11 11.1: golden de la NC a 42 columnas.
func TestComponerNotaCredito42(t *testing.T) { goldenNotaCredito(t, 42) }

// RF-38 CP-11 11.1: golden de la NC a 48 columnas.
func TestComponerNotaCredito48(t *testing.T) { goldenNotaCredito(t, 48) }
