package dominio

import (
	"slices"

	"pos/backend/internal/shared/dinero"
)

// Listas de precios de corredores (RF-17, CU-03, RN-24, T-PC6-01). Lo que dice el LLM es texto literal
// y dato hostil: Go lo convierte y lo valida. Una lista no trae cantidad (se cotiza, no se compra).

// MaxLineasLista es el tope de líneas que se aceptan de una lista; el resto se descarta.
const MaxLineasLista = 500

const (
	maxDescripcionLista = 200
	maxCodigoLista      = 64
)

// DocumentoEntrada es el archivo de la lista que se le manda al LLM: application/pdf, image/jpeg o
// image/png (ya validado por su magia de bytes).
type DocumentoEntrada struct {
	Modelo   string // "" = el de ia.json
	MimeType string
	Datos    []byte
}

// LineaListaCruda es una línea tal como la dijo el LLM: texto literal, sin convertir ni validar.
// Confianza nil = faltaba o no era un entero.
type LineaListaCruda struct {
	Descripcion, Codigo, PrecioTexto, PackTexto string
	Confianza                                   *int
}

// LineaLista es una línea ya validada y convertida por Go. Los punteros nil son campos vacíos o
// inválidos. Motivos usa los mismos de las boletas (sin_cantidad y unidad_distinta no aplican).
type LineaLista struct {
	Indice                         int // posición (desde 0) en lo que devolvió el LLM
	Descripcion                    string
	Codigo, PrecioTexto, PackTexto *string
	UnidadPack                     *int64
	PrecioCostoCentavos            *dinero.Centavos
	Confianza                      *int
	Dudosa, Tildable               bool
	Motivos                        []string
}

// LecturaLista es el resultado de validar lo que devolvió el LLM.
type LecturaLista struct {
	Lineas      []LineaLista
	Descartadas int
}

// ValidarLecturaLista convierte y valida las líneas crudas (RN-24). Una línea sin descripción se
// descarta; pasadas MaxLineasLista, el resto también. Los campos inválidos quedan en nil y la línea,
// dudosa. Un pack escrito que no se entiende deja la línea con pack_invalido (no se puede tildar:
// el costo por unidad no se podría calcular).
func ValidarLecturaLista(crudas []LineaListaCruda, confianzaMinima int) LecturaLista {
	var r LecturaLista
	for i, c := range crudas {
		if len(r.Lineas) >= MaxLineasLista {
			r.Descartadas++
			continue
		}
		desc := limpiarTexto(c.Descripcion, maxDescripcionLista)
		if desc == "" {
			r.Descartadas++
			continue
		}
		l := LineaLista{Indice: i, Descripcion: desc, Tildable: true}
		if t := textoNumero(c.Codigo); t != nil && len(*t) <= maxCodigoLista {
			l.Codigo = t
		}
		if c.Confianza != nil && *c.Confianza >= 0 && *c.Confianza <= 100 {
			v := *c.Confianza
			l.Confianza = &v
		}
		l.PrecioTexto = textoNumero(c.PrecioTexto)
		if l.PrecioTexto != nil {
			if cent, err := dinero.ParsearImporteAR(*l.PrecioTexto); err == nil && cent > 0 && cent <= dinero.MaxImporteCentavos {
				l.PrecioCostoCentavos = &cent
			}
		}
		l.PackTexto = textoNumero(c.PackTexto)
		packInvalido := false
		if l.PackTexto != nil {
			if p, err := ParsearPack(*l.PackTexto); err == nil {
				l.UnidadPack = &p
			} else {
				packInvalido = true
			}
		} else if limpiarTexto(c.PackTexto, 1) != "" {
			packInvalido = true // había algo escrito pero no se puede mostrar
		}
		if packInvalido {
			l.Motivos = []string{MotivoPackInvalido}
		}
		r.Lineas = append(r.Lineas, ClasificarLineaLista(l, ContextoLinea{}, confianzaMinima))
	}
	return r
}

// ClasificarLineaLista suma a los motivos de la lectura los del cruce y de la revisión de costo.
// Dudosa = tiene motivos; no se puede tildar si está repetida o su pack es inválido (incluye un
// pesable con pack de 2 o más). No duplica motivos.
func ClasificarLineaLista(l LineaLista, c ContextoLinea, confianzaMinima int) LineaLista {
	motivos := slices.Clone(l.Motivos)
	agregar := func(m string) {
		if !slices.Contains(motivos, m) {
			motivos = append(motivos, m)
		}
	}
	if l.Confianza == nil || *l.Confianza < confianzaMinima {
		agregar(MotivoConfianzaBaja)
	}
	if l.PrecioCostoCentavos == nil {
		agregar(MotivoSinCosto)
	}
	switch c.Cruce {
	case MotivoSinCruce, MotivoAmbiguo, MotivoCodigoSinNombre, MotivoRepetido:
		agregar(c.Cruce)
	}
	if c.Pesable && l.UnidadPack != nil && *l.UnidadPack >= 2 {
		agregar(MotivoPackInvalido)
	}
	if c.VariacionGrande {
		agregar(MotivoVariacionGrande)
	}
	if c.FactorSospechoso {
		agregar(MotivoFactorSospechoso)
	}
	l.Motivos = motivos
	l.Dudosa = len(motivos) > 0
	l.Tildable = !slices.Contains(motivos, MotivoRepetido) && !slices.Contains(motivos, MotivoPackInvalido)
	return l
}
