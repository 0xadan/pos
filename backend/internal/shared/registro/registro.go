// Package registro arma el logger slog del servidor (UTC, filtro de secretos).
package registro

import (
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"unicode"
)

// Redactado es lo que se escribe en lugar de un valor sensible.
const Redactado = "[REDACTADO]"

// segmentosSensibles son los segmentos de clave cuyo valor nunca se escribe (RNF-04).
var segmentosSensibles = map[string]bool{
	"token": true, "clave": true, "secreto": true, "secret": true, "password": true,
	"contrasena": true, "pin": true, "frase": true, "cert": true, "certificado": true,
	"privada": true, "authorization": true, "apikey": true, "sign": true,
	"credencial": true, "credenciales": true, "contraseña": true, "pass": true,
	"passwd": true, "pwd": true, "cookie": true, "session": true, "pepper": true,
	"sesion": true,
}

// compuestosSensibles son pares de segmentos seguidos que juntos son
// sensibles ("api" + "key", "private" + "key"), aunque cada uno solo no lo sea.
var compuestosSensibles = map[string]bool{"apikey": true, "privatekey": true}

// Secreto es un valor que nunca se escribe en logs ni en salidas formateadas.
type Secreto string

// LogValue implementa slog.LogValuer.
func (Secreto) LogValue() slog.Value { return slog.StringValue(Redactado) }

// String implementa fmt.Stringer.
func (Secreto) String() string { return Redactado }

// GoString implementa fmt.GoStringer (%#v).
func (Secreto) GoString() string { return Redactado }

// Format implementa fmt.Formatter: ningún verbo revela el valor.
func (Secreto) Format(f fmt.State, verbo rune) {
	if verbo == 'q' {
		_, _ = io.WriteString(f, strconv.Quote(Redactado))
		return
	}
	_, _ = io.WriteString(f, Redactado)
}

// MarshalJSON implementa json.Marshaler.
func (Secreto) MarshalJSON() ([]byte, error) { return []byte(strconv.Quote(Redactado)), nil }

// Nuevo devuelve un logger que escribe en w con formato "json" o "texto".
// La hora sale en UTC y los valores de claves o grupos sensibles se redactan.
func Nuevo(w io.Writer, formato string, nivel slog.Level) (*slog.Logger, error) {
	op := &slog.HandlerOptions{Level: nivel, ReplaceAttr: reemplazar}
	switch formato {
	case "json":
		return slog.New(slog.NewJSONHandler(w, op)), nil
	case "texto":
		return slog.New(slog.NewTextHandler(w, op)), nil
	default:
		return nil, fmt.Errorf("formato de log desconocido: %q", formato)
	}
}

// reemplazar pasa la hora a UTC y redacta lo que esté bajo una clave o grupo sensible.
// No mira el texto del mensaje.
func reemplazar(grupos []string, a slog.Attr) slog.Attr {
	if len(grupos) == 0 && a.Key == slog.TimeKey && a.Value.Kind() == slog.KindTime {
		return slog.Time(a.Key, a.Value.Time().UTC())
	}
	if len(grupos) == 0 && (a.Key == slog.MessageKey || a.Key == slog.LevelKey) {
		return a
	}
	if esSensible(a.Key) {
		return slog.String(a.Key, Redactado)
	}
	for _, g := range grupos {
		if esSensible(g) {
			return slog.String(a.Key, Redactado)
		}
	}
	// Los errores suelen traer respuestas o URLs con secretos: se redactan
	// con la heurística de RedactarTexto.
	if a.Value.Kind() == slog.KindAny {
		if err, ok := a.Value.Any().(error); ok && err != nil {
			return slog.String(a.Key, RedactarTexto(err.Error()))
		}
	}
	return a
}

// esSensible indica si algún segmento de la clave es sensible, o dos
// segmentos seguidos forman un compuesto sensible ("api" + "key").
func esSensible(clave string) bool {
	anterior := ""
	for _, s := range segmentos(clave) {
		if segmentosSensibles[s] || anterior != "" && compuestosSensibles[anterior+s] {
			return true
		}
		anterior = s
	}
	return false
}

// segmentos parte la clave por _, -, ., espacios y por los cambios de camelCase
// (accessToken, mpAPIKey), en minúsculas.
func segmentos(clave string) []string {
	var b strings.Builder
	r := []rune(clave)
	for i, c := range r {
		if i > 0 && unicode.IsUpper(c) &&
			(unicode.IsLower(r[i-1]) || unicode.IsUpper(r[i-1]) && i+1 < len(r) && unicode.IsLower(r[i+1])) {
			b.WriteRune('_')
		}
		b.WriteRune(unicode.ToLower(c))
	}
	return strings.FieldsFunc(b.String(), func(c rune) bool {
		return c == '_' || c == '-' || c == '.' || unicode.IsSpace(c)
	})
}
