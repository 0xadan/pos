package servicio

import (
	"context"
	"sort"
	"strings"
	"unicode"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// Cruce de las líneas de una boleta con el catálogo (T-PC5-09, CU-03 paso 3, RN-24).
// El cruce nunca elige solo entre varios y el código solo cruza si el nombre concuerda.

// Motivos de un cruce que no es exacto.
const (
	MotivoCruceSinCruce        = "sin_cruce"
	MotivoCruceAmbiguo         = "ambiguo"
	MotivoCruceCodigoSinNombre = "codigo_sin_nombre"
	MotivoCruceRepetido        = "repetido"
)

// maxCandidatosCruce es el tope de candidatos por línea.
const maxCandidatosCruce = 5

// minLetrasPalabra es el largo mínimo de una palabra que cuenta para «el nombre concuerda».
const minLetrasPalabra = 3

// EntradaCruce es una línea de la boleta: Codigo "" = sin código.
type EntradaCruce struct {
	Codigo      string
	Descripcion string
}

// CandidatoCruce es un producto que podría ser el de la línea.
type CandidatoCruce struct {
	ID     int64
	Nombre string
}

// ResultadoCruce es el cruce de una línea. Producto es el cruce exacto (o el repetido); nil si no cruzó.
type ResultadoCruce struct {
	Producto   *dominio.Producto
	Candidatos []CandidatoCruce
	// Motivo: "" | "sin_cruce" | "ambiguo" | "codigo_sin_nombre" | "repetido".
	Motivo string
}

type nombreProducto struct {
	prod     dominio.Producto
	norm     string
	palabras map[string]bool
}

// CruzarBoleta cruza cada entrada con el catálogo, en el mismo orden. La 2ª entrada y siguientes
// que cruzan al mismo producto quedan «repetido» (dec. 19).
func (s *Servicio) CruzarBoleta(ctx context.Context, entradas []EntradaCruce) ([]ResultadoCruce, error) {
	out := make([]ResultadoCruce, len(entradas))
	if len(entradas) == 0 {
		return out, nil
	}
	var catalogo []nombreProducto
	cargado := false
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		cargar := func() error {
			if cargado {
				return nil
			}
			cargado = true
			var err error
			catalogo, err = s.nombresVendibles(ctx, q)
			return err
		}
		vistos := map[int64]bool{}
		for i, e := range entradas {
			desc := dominio.NormalizarTexto(e.Descripcion)
			palabras := palabrasDe(desc)
			r := ResultadoCruce{}
			codigo := strings.TrimSpace(e.Codigo)
			resuelto := false
			if codigo != "" {
				pv, ok, err := s.repo.BuscarActivoPorCodigoBarra(ctx, q, codigo)
				if err != nil {
					return err
				}
				if ok && (pv.Producto.Tipo == dominio.TipoNormal || pv.Producto.Tipo == dominio.TipoPesable) {
					if hayPalabraComun(palabras, palabrasDe(dominio.NormalizarTexto(pv.Producto.Nombre))) {
						p := pv.Producto
						r.Producto = &p
					} else {
						r.Motivo = MotivoCruceCodigoSinNombre
						r.Candidatos = []CandidatoCruce{{ID: pv.Producto.ID, Nombre: pv.Producto.Nombre}}
					}
					resuelto = true
				}
			}
			if !resuelto {
				if err := cargar(); err != nil {
					return err
				}
				r = cruzarPorNombre(desc, palabras, catalogo)
			}
			if r.Producto != nil {
				if vistos[r.Producto.ID] {
					r.Motivo = MotivoCruceRepetido
				}
				vistos[r.Producto.ID] = true
			}
			out[i] = r
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// nombresVendibles lee los productos activos NORMAL y PESABLE con su nombre normalizado.
func (s *Servicio) nombresVendibles(ctx context.Context, q db.Ejecutor) ([]nombreProducto, error) {
	var out []nombreProducto
	for _, t := range []dominio.Tipo{dominio.TipoNormal, dominio.TipoPesable} {
		desde := int64(0)
		for {
			ps, err := s.repo.ListarProductos(ctx, q, FiltroProductos{Tipo: t, DesdeID: desde, Limite: 1000})
			if err != nil {
				return nil, err
			}
			for _, p := range ps {
				n := dominio.NormalizarTexto(p.Nombre)
				out = append(out, nombreProducto{prod: p, norm: n, palabras: palabrasDe(n)})
			}
			if len(ps) < 1000 {
				break
			}
			desde = ps[len(ps)-1].ID
		}
	}
	return out, nil
}

func cruzarPorNombre(desc string, palabras map[string]bool, catalogo []nombreProducto) ResultadoCruce {
	if desc == "" {
		return ResultadoCruce{Motivo: MotivoCruceSinCruce}
	}
	var iguales []nombreProducto
	for _, c := range catalogo {
		if c.norm == desc {
			iguales = append(iguales, c)
		}
	}
	switch len(iguales) {
	case 1:
		p := iguales[0].prod
		return ResultadoCruce{Producto: &p}
	case 0:
		return ResultadoCruce{Motivo: MotivoCruceSinCruce, Candidatos: parecidos(palabras, catalogo)}
	}
	return ResultadoCruce{Motivo: MotivoCruceAmbiguo, Candidatos: aCandidatos(iguales)}
}

// parecidos devuelve hasta 5 productos con palabras en común, los de más coincidencias primero.
func parecidos(palabras map[string]bool, catalogo []nombreProducto) []CandidatoCruce {
	type puntaje struct {
		c nombreProducto
		n int
	}
	var ps []puntaje
	for _, c := range catalogo {
		n := 0
		for p := range palabras {
			if c.palabras[p] {
				n++
			}
		}
		if n > 0 {
			ps = append(ps, puntaje{c, n})
		}
	}
	sort.SliceStable(ps, func(i, j int) bool { return ps[i].n > ps[j].n })
	if len(ps) > maxCandidatosCruce {
		ps = ps[:maxCandidatosCruce]
	}
	out := make([]CandidatoCruce, len(ps))
	for i, p := range ps {
		out[i] = CandidatoCruce{ID: p.c.prod.ID, Nombre: p.c.prod.Nombre}
	}
	return out
}

func aCandidatos(cs []nombreProducto) []CandidatoCruce {
	if len(cs) > maxCandidatosCruce {
		cs = cs[:maxCandidatosCruce]
	}
	out := make([]CandidatoCruce, len(cs))
	for i, c := range cs {
		out[i] = CandidatoCruce{ID: c.prod.ID, Nombre: c.prod.Nombre}
	}
	return out
}

// palabrasDe devuelve las palabras de solo letras de 3 o más letras (los números no cuentan).
func palabrasDe(normalizado string) map[string]bool {
	out := map[string]bool{}
	for _, p := range strings.FieldsFunc(normalizado, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) }) {
		soloLetras := true
		n := 0
		for _, r := range p {
			if !unicode.IsLetter(r) {
				soloLetras = false
				break
			}
			n++
		}
		if soloLetras && n >= minLetrasPalabra {
			out[p] = true
		}
	}
	return out
}

func hayPalabraComun(a, b map[string]bool) bool {
	for p := range a {
		if b[p] {
			return true
		}
	}
	return false
}
