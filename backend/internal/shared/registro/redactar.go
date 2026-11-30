package registro

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"regexp"
	"strings"
)

// EsSensible indica si la clave es sensible (mismo criterio que el filtro de slog).
func EsSensible(clave string) bool { return esSensible(clave) }

// RedactarJSON reemplaza por Redactado el valor entero (texto, número, objeto
// o lista) que esté bajo una clave sensible, en cualquier nivel. Los números
// se conservan tal cual (sin pasar por float). Falla si b no es un único JSON.
func RedactarJSON(b []byte) ([]byte, error) {
	v, err := decodificarJSON(b)
	if err != nil {
		return nil, err
	}
	var out bytes.Buffer
	enc := json.NewEncoder(&out)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(redactarValor(v)); err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(out.Bytes(), []byte("\n")), nil
}

// TieneClaveSensible indica si el JSON tiene alguna clave sensible, en
// cualquier nivel. Falla si b no es un único JSON.
func TieneClaveSensible(b []byte) (bool, error) {
	v, err := decodificarJSON(b)
	if err != nil {
		return false, err
	}
	return tieneSensible(v), nil
}

// decodificarJSON lee un único valor JSON con los números como json.Number.
func decodificarJSON(b []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("JSON inválido: %w", err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("JSON inválido: sobra contenido después del valor")
	}
	return v, nil
}

func redactarValor(v any) any {
	switch x := v.(type) {
	case map[string]any:
		for k, hijo := range x {
			if esSensible(k) {
				x[k] = Redactado
			} else {
				x[k] = redactarValor(hijo)
			}
		}
	case []any:
		for i, hijo := range x {
			x[i] = redactarValor(hijo)
		}
	}
	return v
}

func tieneSensible(v any) bool {
	switch x := v.(type) {
	case map[string]any:
		for k, hijo := range x {
			if esSensible(k) || tieneSensible(hijo) {
				return true
			}
		}
	case []any:
		for _, hijo := range x {
			if tieneSensible(hijo) {
				return true
			}
		}
	}
	return false
}

// claveSeparador reconoce una clave seguida de ":" o "=" ("clave=",
// "clave: ", "\"clave\" : "). Solo la clave: el valor se lee aparte, así un
// par no sensible ("rechazado: token=x") no se come al siguiente.
var claveSeparador = regexp.MustCompile(`"?([\p{L}][\p{L}\p{N}_.\-]*)"?\s*[:=]\s*`)

// valorTexto lee el valor que sigue a una clave: entre comillas o suelto
// (con "Bearer"/"Basic" delante). Grupos: 1 entre comillas, 2 prefijo, 3 suelto.
// El valor suelto no empieza con "[" para no volver a redactar "[REDACTADO]".
var valorTexto = regexp.MustCompile(`^(?:("(?:[^"\\]|\\.)*")|((?i:bearer|basic)\s+)?([^\s&,;"'}\]\[][^\s&,;"'}\]]*))`)

// esquemaSuelto reconoce "Bearer xxx" sin clave delante ("basic" no, porque
// es una palabra común en mensajes).
var esquemaSuelto = regexp.MustCompile(`(?i)\b(bearer)(\s+)[A-Za-z0-9._~+/=\-]+`)

// urlConEsquema reconoce URLs con esquema en texto libre (por ejemplo, la de
// un *url.Error: Post "https://…?access_token=…": …).
var urlConEsquema = regexp.MustCompile("\\b[A-Za-z][A-Za-z0-9+.\\-]*://[^\\s\"'<>`]+")

// RedactarTexto redacta, con una heurística, los valores de claves sensibles
// en un texto libre (clave=valor, clave: valor, "clave":"valor", Bearer, la
// query y la clave de usuario de URLs con esquema). Es para mensajes de
// error: no garantiza encontrar todo secreto posible.
func RedactarTexto(s string) string {
	s = urlConEsquema.ReplaceAllStringFunc(s, redactarURL)
	var b strings.Builder
	ultimo := 0
	for _, m := range claveSeparador.FindAllStringSubmatchIndex(s, -1) {
		if m[0] < ultimo || !esSensible(s[m[2]:m[3]]) {
			continue // dentro de un valor ya redactado, o clave no sensible
		}
		v := valorTexto.FindStringSubmatchIndex(s[m[1]:])
		if v == nil {
			continue
		}
		b.WriteString(s[ultimo:m[1]])
		switch {
		case v[2] >= 0: // entre comillas
			b.WriteString(`"` + Redactado + `"`)
		case v[4] >= 0: // conserva "Bearer "
			b.WriteString(s[m[1]+v[4] : m[1]+v[5]])
			b.WriteString(Redactado)
		default:
			b.WriteString(Redactado)
		}
		ultimo = m[1] + v[1]
	}
	b.WriteString(s[ultimo:])
	return esquemaSuelto.ReplaceAllString(b.String(), "${1}${2}"+Redactado)
}

// redactarURL redacta la clave de usuario (usuario:clave@) y los valores de
// la query cuyas claves son sensibles. El resto de la URL queda igual.
func redactarURL(u string) string {
	inicio := strings.Index(u, "://") + len("://")
	finAutoridad := len(u)
	if i := strings.IndexAny(u[inicio:], "/?#"); i >= 0 {
		finAutoridad = inicio + i
	}
	autoridad := u[inicio:finAutoridad]
	if arroba := strings.LastIndex(autoridad, "@"); arroba >= 0 {
		if dos := strings.Index(autoridad[:arroba], ":"); dos >= 0 {
			autoridad = autoridad[:dos+1] + Redactado + autoridad[arroba:]
		}
	}
	resto := u[finAutoridad:]
	pregunta := strings.Index(resto, "?")
	if pregunta < 0 {
		return u[:inicio] + autoridad + resto
	}
	query := resto[pregunta+1:]
	fragmento := ""
	if i := strings.Index(query, "#"); i >= 0 {
		query, fragmento = query[:i], query[i:]
	}
	partes := strings.Split(query, "&")
	for i, p := range partes {
		igual := strings.Index(p, "=")
		if igual < 0 {
			continue
		}
		clave, err := url.QueryUnescape(p[:igual])
		if err != nil {
			clave = p[:igual]
		}
		if esSensible(clave) {
			partes[i] = p[:igual+1] + Redactado
		}
	}
	return u[:inicio] + autoridad + resto[:pregunta+1] + strings.Join(partes, "&") + fragmento
}
