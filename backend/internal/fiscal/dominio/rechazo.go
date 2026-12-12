package dominio

import (
	"encoding/xml"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Texto de ARCA para mostrar (T-PC3-08, decisión 7): documentos enmascarados y largo acotado.

const (
	maxMotivos      = 10
	maxLetrasMotivo = 300
)

// MotivoARCA es un error u observación de ARCA ya saneado.
type MotivoARCA struct {
	Codigo  int
	Mensaje string
}

// Enmascarar deja visibles solo los 3 últimos dígitos de toda corrida de 7 o más dígitos. Una corrida admite un
// separador suelto (punto, guion o espacio) entre dígitos: «30.123.456» y «30-12345678-9» cuentan como un número. Los
// separadores se conservan.
func Enmascarar(s string) string {
	b := []byte(s)
	esDigito := func(i int) bool { return i < len(b) && b[i] >= '0' && b[i] <= '9' }
	esSep := func(c byte) bool { return c == '.' || c == '-' || c == ' ' }
	for i := 0; i < len(b); {
		if !esDigito(i) {
			i++
			continue
		}
		j, n := i, 0
		for j < len(b) {
			if esDigito(j) {
				n++
				j++
			} else if esSep(b[j]) && esDigito(j+1) {
				j++
			} else {
				break
			}
		}
		if n >= 7 {
			quedan := 3 // dígitos que se muestran, contados desde el final
			for k := j - 1; k >= i; k-- {
				if !esDigito(k) {
					continue
				}
				if quedan > 0 {
					quedan--
					continue
				}
				b[k] = '*'
			}
		}
		i = j
	}
	return string(b)
}

// EnmascararDocumento es el documento del receptor para mostrar: con 7 o más dígitos solo los 3 últimos; con menos, todo
// enmascarado. El 0 del consumidor final no es un documento y se muestra tal cual.
func EnmascararDocumento(nro string) string {
	if nro == "0" || nro == "" {
		return nro
	}
	r := []rune(nro)
	for i := range r {
		if len(r)-i > 3 || len(r) < 7 {
			r[i] = '*'
		}
	}
	return string(r)
}

// MotivosRechazo saca los Errors y luego las Obs de la respuesta de FECAESolicitar (máx. 10). XML roto: nil.
func MotivosRechazo(respXML string) []MotivoARCA {
	d := xml.NewDecoder(strings.NewReader(respXML))
	var errs, obs []MotivoARCA
	var destino *[]MotivoARCA
	var cur MotivoARCA
	var campo string
	var texto strings.Builder
	for {
		t, err := d.Token()
		if err != nil {
			if err == io.EOF && destino == nil && campo == "" {
				break
			}
			return nil
		}
		switch x := t.(type) {
		case xml.StartElement:
			switch x.Name.Local {
			case "Err":
				destino, cur = &errs, MotivoARCA{}
			case "Obs":
				destino, cur = &obs, MotivoARCA{}
			case "Code", "Msg":
				if destino != nil {
					campo = x.Name.Local
					texto.Reset()
				}
			}
		case xml.CharData:
			if campo != "" {
				texto.Write(x)
			}
		case xml.EndElement:
			switch x.Name.Local {
			case "Code", "Msg":
				if campo == x.Name.Local {
					if campo == "Code" {
						cur.Codigo, _ = strconv.Atoi(strings.TrimSpace(texto.String()))
					} else {
						cur.Mensaje = recortar(Enmascarar(strings.TrimSpace(texto.String())))
					}
					campo = ""
				}
			case "Err", "Obs":
				if destino != nil {
					*destino = append(*destino, cur)
					destino = nil
				}
			}
		}
	}
	out := append(errs, obs...)
	if len(out) > maxMotivos {
		out = out[:maxMotivos]
	}
	return out
}

func recortar(s string) string {
	if utf8.RuneCountInString(s) <= maxLetrasMotivo {
		return s
	}
	return string([]rune(s)[:maxLetrasMotivo])
}
