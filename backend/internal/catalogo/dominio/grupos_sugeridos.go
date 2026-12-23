package dominio

import (
	"cmp"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/shared/dinero"
)

// Grupos de precio que se pueden armar (RF-93, ADR 0086): productos con el mismo nombre y tamaño que solo
// cambian en la última palabra (el sabor). Es una sugerencia: el Dueño decide.

// MaxGruposSugeridos es el tope de la lista.
const MaxGruposSugeridos = 20

// GrupoSugerido es una sugerencia para «Crear grupo».
type GrupoSugerido struct {
	Nombre      string
	Detalle     string
	ProductoIDs []int64
}

var tamanoEnNombre = regexp.MustCompile(`(?i)(?:\bx\s*)?\b(\d+(?:[.,]\d+)?)\s*(kg|grs|gr|g|ml|cc|lts|lt|l|un|u)\b\.?`)

var unidadesTamano = map[string]string{"gr": "g", "grs": "g", "cc": "ml", "lt": "l", "lts": "l", "un": "u"}

type candidato struct {
	p      Producto
	sabor  string
	nombre string // nombre del grupo que saldría
}

// claveSugerido separa el nombre en prefijo, tamaño y sabor. ok=false si no alcanza para comparar: hace
// falta un tamaño (en el nombre o en el contenido neto) y al menos dos palabras antes del sabor.
func claveSugerido(p Producto) (clave string, c candidato, ok bool) {
	nombre, tamano, visible := p.Nombre, "", ""
	if m := tamanoEnNombre.FindStringSubmatchIndex(nombre); m != nil {
		unidad := strings.ToLower(nombre[m[4]:m[5]])
		if u, hay := unidadesTamano[unidad]; hay {
			unidad = u
		}
		tamano = strings.ReplaceAll(nombre[m[2]:m[3]], ",", ".") + unidad
		visible = strings.TrimSpace(nombre[m[0]:m[1]])
		nombre = nombre[:m[0]] + " " + nombre[m[1]:]
	} else if p.ContenidoMilesimas != nil && p.UnidadContenido != nil {
		tamano = strconv.FormatInt(*p.ContenidoMilesimas, 10) + *p.UnidadContenido
	}
	palabras := strings.Fields(nombre)
	if tamano == "" || len(palabras) < 3 {
		return "", c, false
	}
	prefijo := strings.Join(palabras[:len(palabras)-1], " ")
	marca := ""
	if p.Marca != nil {
		marca = ClaveNombre(*p.Marca)
	}
	clave = strconv.FormatInt(p.CategoriaID, 10) + "|" + marca + "|" + tamano + "|" + ClaveNombre(prefijo)
	return clave, candidato{p: p, sabor: palabras[len(palabras)-1], nombre: strings.TrimSpace(prefijo + " " + visible)}, true
}

// SugerirGrupos agrupa productos activos sin grupo que parecen del mismo precio. Deja afuera los que
// difieren más de un 25 % y los nombres que ya usa un grupo (usados, con ClaveNombre).
func SugerirGrupos(productos []Producto, usados map[string]bool) []GrupoSugerido {
	porClave := map[string][]candidato{}
	for _, p := range productos {
		if !PuedeAgruparse(p.Tipo) || p.PrecioVentaCentavos == nil || *p.PrecioVentaCentavos <= 0 {
			continue
		}
		if clave, c, ok := claveSugerido(p); ok {
			porClave[clave] = append(porClave[clave], c)
		}
	}
	out := []GrupoSugerido{}
	for _, cs := range porClave {
		slices.SortFunc(cs, func(a, b candidato) int { return cmp.Compare(a.p.ID, b.p.ID) })
		var sabores []string
		var ids []int64
		vistos := map[string]bool{}
		minimo, maximo := *cs[0].p.PrecioVentaCentavos, *cs[0].p.PrecioVentaCentavos
		for _, c := range cs {
			ids = append(ids, c.p.ID)
			minimo, maximo = min(minimo, *c.p.PrecioVentaCentavos), max(maximo, *c.p.PrecioVentaCentavos)
			if k := ClaveNombre(c.sabor); !vistos[k] {
				vistos[k] = true
				sabores = append(sabores, c.sabor)
			}
		}
		nombre := cs[0].nombre
		if len(sabores) < 2 || maximo-minimo > minimo/4 || usados[ClaveNombre(nombre)] || utf8.RuneCountInString(nombre) > MaxNombreGrupo {
			continue
		}
		precios := " · todos a " + dinero.FormatearPantalla(minimo)
		if minimo != maximo {
			precios = " · de " + dinero.FormatearPantalla(minimo) + " a " + dinero.FormatearPantalla(maximo)
		}
		out = append(out, GrupoSugerido{Nombre: nombre, Detalle: enumerar(sabores) + precios, ProductoIDs: ids})
	}
	slices.SortFunc(out, func(a, b GrupoSugerido) int {
		return cmp.Or(cmp.Compare(ClaveNombre(a.Nombre), ClaveNombre(b.Nombre)), cmp.Compare(a.ProductoIDs[0], b.ProductoIDs[0]))
	})
	return out[:min(len(out), MaxGruposSugeridos)]
}

// enumerar escribe «A, B y C».
func enumerar(s []string) string {
	if len(s) < 2 {
		return strings.Join(s, "")
	}
	return strings.Join(s[:len(s)-1], ", ") + " y " + s[len(s)-1]
}
