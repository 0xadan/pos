// Package eancomun tiene lo que comparten los adaptadores de las fuentes de
// códigos de barras (RF-12, ADR 0080): el tope de pedidos por minuto, la
// limpieza de los textos que llegan de afuera y el User-Agent genérico.
package eancomun

import (
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"pos/backend/internal/shared/reloj"
)

// MaxRunasCampo es el tope por campo de texto: la fila de CACHE_EAN (≤16 KiB)
// siempre entra.
const MaxRunasCampo = 100

// UserAgent es el User-Agent genérico de toda consulta de códigos: sin
// contacto ni datos del comercio.
func UserAgent(version string) string { return "POS-Almacen/" + version }

// Tope cuenta los pedidos del último minuto. El cero no sirve: usar NuevoTope.
type Tope struct {
	mu       sync.Mutex
	reloj    reloj.Reloj
	maximo   int
	enviados []time.Time
}

// NuevoTope arma un tope de maximo pedidos por minuto (reloj nil = sistema).
func NuevoTope(r reloj.Reloj, maximo int) *Tope {
	if r == nil {
		r = reloj.Sistema{}
	}
	return &Tope{reloj: r, maximo: maximo}
}

// Reservar anota un pedido si no se pasó el tope del último minuto.
func (t *Tope) Reservar() bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	ahora := t.reloj.Ahora()
	vigentes := t.enviados[:0]
	for _, e := range t.enviados {
		if ahora.Sub(e) < time.Minute {
			vigentes = append(vigentes, e)
		}
	}
	t.enviados = vigentes
	if len(t.enviados) >= t.maximo {
		return false
	}
	t.enviados = append(t.enviados, ahora)
	return true
}

// Limpiar saca UTF-8 inválido (y el U+FFFD con que lo reemplaza
// encoding/json), cambia los espacios de control y U+2028/U+2029 por un
// espacio, descarta los demás controles C0, DEL y C1 y los caracteres de
// formato Unicode (Cf: bidi, ancho cero, BOM), y recorta a MaxRunasCampo runas.
func Limpiar(s string) string {
	s = strings.ToValidUTF8(s, "")
	var b strings.Builder
	n := 0
	for _, r := range s {
		if n >= MaxRunasCampo {
			break
		}
		switch {
		case r == '\t' || r == '\n' || r == '\v' || r == '\f' || r == '\r' || r == 0x85 || r == 0x2028 || r == 0x2029:
			r = ' '
		case r < 0x20 || (r >= 0x7f && r <= 0x9f) || r == utf8.RuneError || unicode.Is(unicode.Cf, r):
			continue
		}
		b.WriteRune(r)
		n++
	}
	return strings.TrimSpace(b.String())
}
