package dominio

import (
	"strings"
	"time"
	"unicode/utf8"
)

// MaxTextoNota es el largo máximo de una nota para el turno siguiente (RF-91).
const MaxTextoNota = 200

// NotaTurno es una nota o pendiente para quien abre el turno siguiente (RF-91).
// Pendiente mientras HechaPor sea 0; al marcarla quedan quién y cuándo.
type NotaTurno struct {
	ID          int64
	Texto       string
	CreadaPorID int64
	CreadaPor   string
	CreadaEn    time.Time
	// TurnoOrigenID es el turno abierto al escribirla; 0 si no había.
	TurnoOrigenID int64
	HechaPorID    int64
	HechaPor      string
	HechaEn       time.Time
}

// Hecha dice si la nota ya se marcó.
func (n NotaTurno) Hecha() bool { return n.HechaPorID != 0 }

// Errores de las notas del turno.
var (
	ErrNotaVacia    = &Error{CodigoDatosInvalidos, "Escribí la nota."}
	ErrNotaLarga    = &Error{CodigoDatosInvalidos, "La nota puede tener hasta 200 caracteres."}
	ErrNotaNoExiste = &Error{CodigoNoExiste, "Esa nota no existe."}
	ErrNotaYaHecha  = &Error{"nota_ya_hecha", "Esa nota ya está marcada como hecha."}
	ErrEstadoNotas  = &Error{CodigoDatosInvalidos, "El filtro de notas tiene que ser pendientes, hechas o todas."}
)

// ValidarTextoNota recorta los espacios y exige de 1 a 200 caracteres (RF-91).
func ValidarTextoNota(texto string) (string, error) {
	t := strings.TrimSpace(texto)
	if t == "" {
		return "", ErrNotaVacia
	}
	if utf8.RuneCountInString(t) > MaxTextoNota {
		return "", ErrNotaLarga
	}
	return t, nil
}

// FiltroNotas elige qué notas se listan.
type FiltroNotas string

const (
	NotasPendientes FiltroNotas = "pendientes"
	NotasHechas     FiltroNotas = "hechas"
	NotasTodas      FiltroNotas = "todas"
)

// ParsearFiltroNotas vacío es «pendientes».
func ParsearFiltroNotas(s string) (FiltroNotas, error) {
	switch f := FiltroNotas(s); f {
	case "":
		return NotasPendientes, nil
	case NotasPendientes, NotasHechas, NotasTodas:
		return f, nil
	}
	return "", ErrEstadoNotas
}
