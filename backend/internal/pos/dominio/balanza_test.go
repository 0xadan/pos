// RF-03 (etiquetas EAN-13 de la balanza), RN-06 (el importe manda), RN-20
// (orden de búsqueda; el dominio solo lee la etiqueta), CLAUDE.md (dinero
// entero, sin float). Plan T-PC4-01, Tanda 1: pruebas puras de tabla.
//
// Contrato que asumen estas pruebas (backend/internal/pos/dominio):
//
//	type FormatoBalanza struct { Prefijos []string; PLUDigitos int; Valor string; ValorDigitos, Decimales int }
//	type EtiquetaBalanza struct { PLU int64; ImporteCentavos *dinero.Centavos; GramosMilesimas *dinero.Milesimas }
//	func LeerEtiquetaBalanza(codigo string, f FormatoBalanza) (EtiquetaBalanza, bool, error)
//	func DigitoVerificadorEAN13(doce string) int // dígito de control de los primeros 12
//	func EAN13Valido(codigo string) bool          // 13 dígitos con verificador correcto
//	var ErrEtiquetaBalanzaInvalida, ErrEtiquetaBalanzaSinValor *Error
//	const CodigoEtiquetaBalanzaInvalida = "etiqueta_balanza_invalida"
package dominio_test

import (
	"errors"
	"strconv"
	"testing"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

func formatoImporte() dominio.FormatoBalanza {
	return dominio.FormatoBalanza{Prefijos: []string{"20"}, PLUDigitos: 5, Valor: "importe", ValorDigitos: 5, Decimales: 0}
}

func formatoPeso() dominio.FormatoBalanza {
	return dominio.FormatoBalanza{Prefijos: []string{"20"}, PLUDigitos: 5, Valor: "peso", ValorDigitos: 5, Decimales: 3}
}

// refVerificador es una implementación independiente del dígito EAN-13 para armar códigos.
func refVerificador(doce string) string {
	suma := 0
	for i, c := range doce {
		d := int(c - '0')
		if i%2 == 1 {
			d *= 3
		}
		suma += d
	}
	return strconv.Itoa((10 - suma%10) % 10)
}

// RF-03
func TestDigitoVerificadorEAN13_RF03(t *testing.T) {
	tabla := []struct {
		doce string
		want int
	}{
		{"200010101200", 9}, {"200010100150", 8}, {"200010101250", 4},
		{"200010100000", 6}, {"200010199999", 7}, {"210010101200", 6},
	}
	for _, c := range tabla {
		if got := dominio.DigitoVerificadorEAN13(c.doce); got != c.want {
			t.Errorf("DigitoVerificadorEAN13(%s) = %d; quiero %d", c.doce, got, c.want)
		}
	}
	if !dominio.EAN13Valido("4006381333931") {
		t.Error("EAN13Valido(4006381333931) = false; es un EAN real")
	}
	if dominio.EAN13Valido("4006381333932") {
		t.Error("EAN13Valido(4006381333932) = true; verificador incorrecto")
	}
}

// RF-03 RN-06 @PC-4 HU-02 "Etiqueta de balanza por importe"
func TestLeerEtiquetaBalanza_ImporteEscenario_PC4HU02(t *testing.T) {
	e, es, err := dominio.LeerEtiquetaBalanza("2000101012009", formatoImporte())
	if err != nil || !es {
		t.Fatalf("LeerEtiquetaBalanza = (_, %v, %v); quiero (_, true, nil)", es, err)
	}
	if e.PLU != 101 {
		t.Errorf("PLU = %d; quiero 101", e.PLU)
	}
	if e.ImporteCentavos == nil || *e.ImporteCentavos != 120000 {
		t.Errorf("ImporteCentavos = %v; quiero 120000 ($1.200)", e.ImporteCentavos)
	}
	if e.GramosMilesimas != nil {
		t.Errorf("GramosMilesimas = %v; quiero nil", *e.GramosMilesimas)
	}
}

// RF-03: interpretación de `decimales` y largos de campo distintos.
func TestLeerEtiquetaBalanza_Decimales(t *testing.T) {
	armar := func(f dominio.FormatoBalanza, plu, valor string) string {
		doce := f.Prefijos[0] + plu + valor
		return doce + refVerificador(doce)
	}
	for _, c := range []struct {
		dec  int
		want dinero.Centavos
	}{{0, 15000}, {1, 1500}, {2, 150}} {
		f := formatoImporte()
		f.Decimales = c.dec
		e, es, err := dominio.LeerEtiquetaBalanza(armar(f, "00101", "00150"), f)
		if err != nil || !es || e.ImporteCentavos == nil || *e.ImporteCentavos != c.want {
			t.Errorf("importe decimales=%d: (%+v, %v, %v); quiero %d c", c.dec, e, es, err, c.want)
		}
	}
	for _, c := range []struct {
		dec  int
		want dinero.Milesimas
	}{{3, 1250}, {2, 12500}, {0, 1250000}} {
		f := formatoPeso()
		f.Decimales = c.dec
		e, es, err := dominio.LeerEtiquetaBalanza(armar(f, "00101", "01250"), f)
		if err != nil || !es || e.GramosMilesimas == nil || *e.GramosMilesimas != c.want {
			t.Errorf("peso decimales=%d: (%+v, %v, %v); quiero %d milésimas", c.dec, e, es, err, c.want)
		}
	}
	// 2 + 4 + 6 + 1 = 13
	f := dominio.FormatoBalanza{Prefijos: []string{"20"}, PLUDigitos: 4, Valor: "importe", ValorDigitos: 6, Decimales: 0}
	e, es, err := dominio.LeerEtiquetaBalanza(armar(f, "0101", "001500"), f)
	if err != nil || !es || e.PLU != 101 || e.ImporteCentavos == nil || *e.ImporteCentavos != 150000 {
		t.Errorf("plu_digitos=4 valor_digitos=6: (%+v, %v, %v); quiero PLU 101 y 150000 c", e, es, err)
	}
}

// RF-03 RN-06
func TestLeerEtiquetaBalanza_PesoEmbebido_RF03(t *testing.T) {
	e, es, err := dominio.LeerEtiquetaBalanza("2000101012504", formatoPeso())
	if err != nil || !es {
		t.Fatalf("LeerEtiquetaBalanza = (_, %v, %v); quiero (_, true, nil)", es, err)
	}
	if e.GramosMilesimas == nil || *e.GramosMilesimas != 1250 {
		t.Errorf("GramosMilesimas = %v; quiero 1250 (1,250 kg)", e.GramosMilesimas)
	}
	if e.ImporteCentavos != nil {
		t.Errorf("ImporteCentavos = %v; quiero nil", *e.ImporteCentavos)
	}
}

// RN-20 hueco 9: el dominio no filtra el rango de PLU (lo hace el servicio).
func TestLeerEtiquetaBalanza_PLUPorEntero(t *testing.T) {
	for _, c := range []struct {
		codigo string
		want   int64
	}{
		{"2000101012009", 101}, {"2000100012000", 100}, {"2000399012002", 399},
		{"2000099012005", 99}, {"2000400012007", 400},
	} {
		e, es, err := dominio.LeerEtiquetaBalanza(c.codigo, formatoImporte())
		if err != nil || !es || e.PLU != c.want {
			t.Errorf("%s: (PLU %d, %v, %v); quiero PLU %d", c.codigo, e.PLU, es, err, c.want)
		}
	}
}

// RN-20.1: lo que no es etiqueta devuelve (_, false, nil) y sigue la búsqueda normal.
func TestLeerEtiquetaBalanza_NoEsEtiqueta(t *testing.T) {
	for _, codigo := range []string{
		"200010101200", "20001010120099", "20001010120AB", "", "2100101012006",
		"7790001000019", "20123456789",
	} {
		_, es, err := dominio.LeerEtiquetaBalanza(codigo, formatoImporte())
		if es || err != nil {
			t.Errorf("%q: (_, %v, %v); quiero (_, false, nil)", codigo, es, err)
		}
	}
}

// RN-20, decisión 6: dígito verificador inválido = rechazo.
func TestLeerEtiquetaBalanza_VerificadorInvalido(t *testing.T) {
	e, es, err := dominio.LeerEtiquetaBalanza("2000101012008", formatoImporte())
	if !es {
		t.Error("es = false; quiero true (tiene prefijo y 13 dígitos)")
	}
	if !errors.Is(err, dominio.ErrEtiquetaBalanzaInvalida) {
		t.Fatalf("err = %v; quiero ErrEtiquetaBalanzaInvalida", err)
	}
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != "etiqueta_balanza_invalida" {
		t.Errorf("código = %v; quiero etiqueta_balanza_invalida", err)
	}
	if e.PLU != 0 || e.ImporteCentavos != nil || e.GramosMilesimas != nil {
		t.Errorf("etiqueta = %+v; quiero vacía", e)
	}
}

// RN-06
func TestLeerEtiquetaBalanza_SinValor(t *testing.T) {
	if _, es, err := dominio.LeerEtiquetaBalanza("2000101000006", formatoImporte()); !es || !errors.Is(err, dominio.ErrEtiquetaBalanzaSinValor) {
		t.Errorf("importe 0: (_, %v, %v); quiero (_, true, ErrEtiquetaBalanzaSinValor)", es, err)
	}
	if _, es, err := dominio.LeerEtiquetaBalanza("2000101000006", formatoPeso()); !es || !errors.Is(err, dominio.ErrEtiquetaBalanzaSinValor) {
		t.Errorf("peso 0: (_, %v, %v); quiero (_, true, ErrEtiquetaBalanzaSinValor)", es, err)
	}
	f := formatoImporte()
	f.Decimales = 2
	e, es, err := dominio.LeerEtiquetaBalanza("2000101000013", f)
	if err != nil || !es || e.ImporteCentavos == nil || *e.ImporteCentavos != 1 {
		t.Errorf("importe 1 c: (%+v, %v, %v); quiero 1 c válido", e, es, err)
	}
}

// RF-03
func TestLeerEtiquetaBalanza_MultiplesPrefijos(t *testing.T) {
	f := formatoImporte()
	f.Prefijos = []string{"20", "21"}
	e, es, err := dominio.LeerEtiquetaBalanza("2100101012006", f)
	if err != nil || !es || e.PLU != 101 {
		t.Errorf("prefijo 21: (%+v, %v, %v); quiero etiqueta PLU 101", e, es, err)
	}
	doce := "220010101200"
	if _, es, err := dominio.LeerEtiquetaBalanza(doce+refVerificador(doce), f); es || err != nil {
		t.Errorf("prefijo 22: (_, %v, %v); quiero (_, false, nil)", es, err)
	}
}

// CLAUDE.md dinero: enteros, sin float ni desborde.
func TestLeerEtiquetaBalanza_SinFloat_RNdinero(t *testing.T) {
	e, es, err := dominio.LeerEtiquetaBalanza("2000101999997", formatoImporte())
	if err != nil || !es || e.ImporteCentavos == nil || *e.ImporteCentavos != 9999900 {
		t.Errorf("99999 pesos: (%+v, %v, %v); quiero 9.999.900 c", e, es, err)
	}
}
