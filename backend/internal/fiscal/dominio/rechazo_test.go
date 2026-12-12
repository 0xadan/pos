// RN-10 CU-02 7.4 @PC-3 HU-08 (T-PC3-08, tanda 1, decisión 7): texto de ARCA y documentos enmascarados.
package dominio_test

import (
	"reflect"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/dominio"
)

// Decisión 7: todo documento o secuencia de 7 o más dígitos deja visibles solo los 3 últimos.
func TestEnmascarar(t *testing.T) {
	casos := []struct{ nombre, entra, quiero string }{
		{"DNI de 8", "12345678", "*****678"},
		{"CUIT de 11", "20123456786", "********786"},
		{"DNI de 7", "1234567", "****567"},
		{"consumidor final 0", "0", "0"},
		{"6 dígitos no se toca", "123456", "123456"},
		{"vacío", "", ""},
		{"en el texto", "DocNro 12345678 inválido para el CUIT 20123456786.", "DocNro *****678 inválido para el CUIT ********786."},
		{"dos dígitos sueltos", "Campo 10015 y 3 más", "Campo 10015 y 3 más"},
		{"sin dígitos largos", "Receptor sin identificar", "Receptor sin identificar"},
		{"corrida de 7 pegada a letras", "dni12345678x", "dni*****678x"},
	}
	for _, c := range casos {
		if got := dominio.Enmascarar(c.entra); got != c.quiero {
			t.Errorf("%s: Enmascarar(%q) = %q; quiero %q", c.nombre, c.entra, got, c.quiero)
		}
	}
}

const nsFE = `xmlns="http://ar.gov.afip.dif.FEV1/"`

func respuesta(cuerpo string) string {
	return `<soap:Envelope xmlns:soap="http://schemas.xmlsoap.org/soap/envelope/"><soap:Body>` +
		`<FECAESolicitarResponse ` + nsFE + `><FECAESolicitarResult>` + cuerpo +
		`</FECAESolicitarResult></FECAESolicitarResponse></soap:Body></soap:Envelope>`
}

// CU-02: los motivos salen de Errors y de las Obs, en ese orden, enmascarados y recortados.
func TestMotivosRechazo(t *testing.T) {
	largo := strings.Repeat("á", 305) // 305 letras: se recorta a 300 por letras, no por bytes
	var muchos strings.Builder
	muchos.WriteString("<Errors>")
	for i := 1; i <= 12; i++ {
		muchos.WriteString("<Err><Code>" + string(rune('0'+i%10)) + "00</Code><Msg>m</Msg></Err>")
	}
	muchos.WriteString("</Errors>")

	casos := []struct {
		nombre string
		xml    string
		quiero []dominio.MotivoARCA
	}{
		{"Errors", respuesta(`<Errors><Err><Code>10015</Code><Msg>DocNro invalido</Msg></Err></Errors>`),
			[]dominio.MotivoARCA{{Codigo: 10015, Mensaje: "DocNro invalido"}}},
		{"Obs del detalle", respuesta(`<FeDetResp><FECAEDetResponse><Resultado>R</Resultado><Observaciones><Obs>` +
			`<Code>10016</Code><Msg>Fecha fuera de rango</Msg></Obs></Observaciones></FECAEDetResponse></FeDetResp>`),
			[]dominio.MotivoARCA{{Codigo: 10016, Mensaje: "Fecha fuera de rango"}}},
		{"Errors antes que Obs", respuesta(`<FeDetResp><FECAEDetResponse><Observaciones><Obs><Code>2</Code><Msg>obs</Msg></Obs>` +
			`</Observaciones></FECAEDetResponse></FeDetResp><Errors><Err><Code>1</Code><Msg>err</Msg></Err></Errors>`),
			[]dominio.MotivoARCA{{Codigo: 1, Mensaje: "err"}, {Codigo: 2, Mensaje: "obs"}}},
		{"entidades XML", respuesta(`<Errors><Err><Code>5</Code><Msg>a &amp; b</Msg></Err></Errors>`),
			[]dominio.MotivoARCA{{Codigo: 5, Mensaje: "a & b"}}},
		{"enmascara el DNI del texto", respuesta(`<Errors><Err><Code>10015</Code><Msg>DocNro 12345678 no existe</Msg></Err></Errors>`),
			[]dominio.MotivoARCA{{Codigo: 10015, Mensaje: "DocNro *****678 no existe"}}},
		{"recorta a 300 letras", respuesta(`<Errors><Err><Code>9</Code><Msg>` + largo + `</Msg></Err></Errors>`),
			[]dominio.MotivoARCA{{Codigo: 9, Mensaje: strings.Repeat("á", 300)}}},
		{"sin errores ni obs", respuesta(`<FeDetResp><FECAEDetResponse><Resultado>A</Resultado></FECAEDetResponse></FeDetResp>`), nil},
		{"XML roto", `<soap:Envelope><Errors><Err><Code>1</Code><Msg>x`, nil},
		{"vacío", "", nil},
		{"no es XML", "error 500", nil},
	}
	for _, c := range casos {
		got := dominio.MotivosRechazo(c.xml)
		if len(got) == 0 && len(c.quiero) == 0 {
			continue
		}
		if !reflect.DeepEqual(got, c.quiero) {
			t.Errorf("%s: = %+v; quiero %+v", c.nombre, got, c.quiero)
		}
	}
	if got := dominio.MotivosRechazo(respuesta(muchos.String())); len(got) != 10 {
		t.Errorf("12 errores: devolvió %d; quiero el máximo de 10", len(got))
	}
}
