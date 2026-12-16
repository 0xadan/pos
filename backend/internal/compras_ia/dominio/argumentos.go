package dominio

import (
	"fmt"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Argumentos son los argumentos de una función ya validados contra su declaración.
type Argumentos map[string]any

// Texto devuelve un argumento de texto o fecha ("" si no vino).
func (a Argumentos) Texto(n string) string { s, _ := a[n].(string); return s }

// Fecha devuelve un argumento de fecha AAAA-MM-DD ("" si no vino).
func (a Argumentos) Fecha(n string) string { return a.Texto(n) }

// Entero devuelve un argumento entero y si vino.
func (a Argumentos) Entero(n string) (int64, bool) { v, ok := a[n].(int64); return v, ok }

// ListaEnteros devuelve un argumento de lista de enteros en el orden recibido
// (nil si no vino).
func (a Argumentos) ListaEnteros(n string) []int64 { l, _ := a[n].([]int64); return l }

func invalido(f string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrArgumentosInvalidos, fmt.Sprintf(f, a...))
}

// ValidarArgumentos controla lo que mandó el modelo contra la declaración: sin
// campos de más, obligatorios presentes, enteros con tope, fechas AAAA-MM-DD y
// texto de hasta 100 letras sin caracteres de control. Los números tienen que
// llegar como int64 (un decimal es inválido). El error nunca repite los valores.
func ValidarArgumentos(d Declaracion, crudo map[string]any) (Argumentos, error) {
	conocidos := make(map[string]Parametro, len(d.Parametros))
	for _, p := range d.Parametros {
		conocidos[p.Nombre] = p
	}
	for k := range crudo {
		if _, ok := conocidos[k]; !ok {
			return nil, invalido("campo no declarado")
		}
	}
	out := make(Argumentos, len(crudo))
	for _, p := range d.Parametros {
		v, hay := crudo[p.Nombre]
		if !hay {
			if p.Obligatorio {
				return nil, invalido("falta %s", p.Nombre)
			}
			continue
		}
		switch p.Tipo {
		case TipoEntero:
			n, ok := v.(int64)
			if !ok {
				return nil, invalido("%s tiene que ser un entero", p.Nombre)
			}
			if n < p.Min || n > p.Max {
				return nil, invalido("%s fuera de %d a %d", p.Nombre, p.Min, p.Max)
			}
			out[p.Nombre] = n
		case TipoListaEnteros:
			l, ok := v.([]any)
			if !ok {
				return nil, invalido("%s tiene que ser una lista de enteros", p.Nombre)
			}
			if int64(len(l)) < p.Min || int64(len(l)) > p.Max {
				return nil, invalido("%s tiene que tener de %d a %d elementos", p.Nombre, p.Min, p.Max)
			}
			vistos := make(map[int64]struct{}, len(l))
			nums := make([]int64, 0, len(l))
			for _, e := range l {
				n, ok := e.(int64)
				if !ok || n <= 0 {
					return nil, invalido("%s tiene que tener enteros positivos", p.Nombre)
				}
				if _, rep := vistos[n]; rep {
					return nil, invalido("%s tiene elementos repetidos", p.Nombre)
				}
				vistos[n] = struct{}{}
				nums = append(nums, n)
			}
			out[p.Nombre] = nums
		case TipoFecha:
			s, ok := v.(string)
			if !ok {
				return nil, invalido("%s tiene que ser una fecha", p.Nombre)
			}
			t, err := time.Parse(time.DateOnly, s)
			if err != nil || t.Format(time.DateOnly) != s {
				return nil, invalido("%s tiene que ser AAAA-MM-DD", p.Nombre)
			}
			out[p.Nombre] = s
		case TipoTexto:
			s, ok := v.(string)
			if !ok {
				return nil, invalido("%s tiene que ser texto", p.Nombre)
			}
			s = strings.TrimSpace(s)
			if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > MaxTextoArgumento {
				return nil, invalido("%s tiene que tener de 1 a %d letras", p.Nombre, MaxTextoArgumento)
			}
			if strings.IndexFunc(s, unicode.IsControl) >= 0 {
				return nil, invalido("%s tiene caracteres no válidos", p.Nombre)
			}
			out[p.Nombre] = s
		default:
			return nil, invalido("parámetro %s de tipo desconocido", p.Nombre)
		}
	}
	return out, nil
}
