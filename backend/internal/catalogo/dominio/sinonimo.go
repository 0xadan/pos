package dominio

import (
	"strings"
	"time"
	"unicode/utf8"
)

// TipoSinonimo es SINONIMO.tipo (7.2).
type TipoSinonimo string

// Tipos de sinónimo.
const (
	SinonimoPalabra   TipoSinonimo = "PALABRA"
	SinonimoCategoria TipoSinonimo = "CATEGORIA"
)

// Sinonimo es un sinónimo de búsqueda cargado por el Dueño (RF-87).
type Sinonimo struct {
	ID              int64
	Termino         string
	Tipo            TipoSinonimo
	Equivalente     string // solo PALABRA
	CategoriaID     int64  // solo CATEGORIA
	CategoriaNombre string // solo CATEGORIA, para mostrar
	AmbosSentidos   bool   // solo PALABRA
	Activo          bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// DatosSinonimo es lo que se carga al dar de alta un sinónimo. Los textos se
// normalizan al validar.
type DatosSinonimo struct {
	Termino       string
	Tipo          TipoSinonimo
	Equivalente   string
	CategoriaID   int64
	AmbosSentidos bool
}

// MaxPalabraSinonimo son las letras máximas de un término o equivalente.
const MaxPalabraSinonimo = 50

func unaPalabra(texto, campo string) (string, error) {
	n := NormalizarTexto(texto)
	if n == "" {
		return "", DatosInvalidos("Falta " + campo + ".")
	}
	if strings.Contains(n, " ") {
		return "", DatosInvalidos("Va una sola palabra en " + campo + ".")
	}
	if utf8.RuneCountInString(n) > MaxPalabraSinonimo {
		return "", DatosInvalidos("Es muy larga la palabra de " + campo + " (hasta 50 letras).")
	}
	return n, nil
}

// Validar normaliza y revisa los datos de un sinónimo (RF-87): una palabra por
// lado; PALABRA lleva otra palabra distinta; CATEGORIA lleva una categoría y
// un solo sentido.
func (d DatosSinonimo) Validar() (DatosSinonimo, error) {
	t, err := unaPalabra(d.Termino, "la palabra")
	if err != nil {
		return d, err
	}
	d.Termino = t
	switch d.Tipo {
	case SinonimoPalabra:
		e, err := unaPalabra(d.Equivalente, "la palabra equivalente")
		if err != nil {
			return d, err
		}
		if e == t {
			return d, DatosInvalidos("La palabra y su equivalente son la misma.")
		}
		d.Equivalente, d.CategoriaID = e, 0
	case SinonimoCategoria:
		if d.CategoriaID <= 0 {
			return d, DatosInvalidos("Elegí la categoría.")
		}
		d.Equivalente, d.AmbosSentidos = "", false
	default:
		return d, DatosInvalidos("El tipo de sinónimo tiene que ser PALABRA o CATEGORIA.")
	}
	return d, nil
}

// ArmarSinonimos junta los sinónimos activos para la búsqueda: los de PALABRA
// se expanden a los dos sentidos si corresponde.
func ArmarSinonimos(lista []Sinonimo) Sinonimos {
	s := Sinonimos{Palabras: map[string][]string{}, Categorias: map[string][]int64{}}
	for _, x := range lista {
		if !x.Activo {
			continue
		}
		switch x.Tipo {
		case SinonimoPalabra:
			s.Palabras[x.Termino] = append(s.Palabras[x.Termino], x.Equivalente)
			if x.AmbosSentidos {
				s.Palabras[x.Equivalente] = append(s.Palabras[x.Equivalente], x.Termino)
			}
		case SinonimoCategoria:
			s.Categorias[x.Termino] = append(s.Categorias[x.Termino], x.CategoriaID)
		}
	}
	return s
}
