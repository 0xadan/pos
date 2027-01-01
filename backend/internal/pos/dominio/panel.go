package dominio

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"pos/backend/internal/shared/dinero"
)

// ProductoPanel es un botón del panel lateral (Más usados o pestaña de categoría, RF-63).
type ProductoPanel struct {
	Posicion            int
	ProductoID          int64
	Nombre              string
	Tipo                string
	CodigoGenerico      *string
	PLU                 *int64
	PrecioVentaCentavos *dinero.Centavos
	PrecioKgCentavos    *dinero.Centavos
	EnOferta            *PrecioOferta // nil = sin precio de oferta (propuesta 0130)
	PorCantidad         *PorCantidad  // nil = sin oferta por cantidad (propuesta 0146)
	// PorEscalera es el primer escalón que mejora el precio de hoy (RF-14); nil = no hay.
	PorEscalera     *PorEscalera
	CategoriaID     int64
	CategoriaNombre string
	RubroID         int64
	RubroNombre     string
	Activo          bool
	FotoURL         *string // foto opcional del botón (RF-56, RF-63)
	// SinBotonEnCaja: su rubro no tiene pestaña en el panel (RF-54, ADR 0086); sigue en Más usados.
	SinBotonEnCaja bool
}

// CategoriaPanel agrupa los botones de una categoría activa en el panel lateral.
type CategoriaPanel struct {
	CategoriaID     int64
	CategoriaNombre string
	RubroID         int64
	RubroNombre     string
	Atajo           *string
	Productos       []ProductoPanel
}

// PanelLateral es el estado completo del panel lateral derecho para un turno abierto.
type PanelLateral struct {
	TurnoID    int64
	MasUsados  []ProductoPanel
	Categorias []CategoriaPanel
}

func prioridadCategoria(nombre string) int {
	switch strings.ToLower(nombre) {
	case "fiambrería":
		return 0
	case "panadería":
		return 1
	case "verdulería":
		return 2
	default:
		return 3
	}
}

func tipoOrdenPanel(tipo string) int {
	switch tipo {
	case "PRECIO_LIBRE":
		return 0
	case "PESABLE":
		return 1
	default:
		return 2
	}
}

func compararProductosCategoria(a, b ProductoPanel) int {
	if c := cmp.Compare(tipoOrdenPanel(a.Tipo), tipoOrdenPanel(b.Tipo)); c != 0 {
		return c
	}
	if a.Tipo == "PRECIO_LIBRE" {
		var ca, cb string
		if a.CodigoGenerico != nil {
			ca = *a.CodigoGenerico
		}
		if b.CodigoGenerico != nil {
			cb = *b.CodigoGenerico
		}
		if c := cmp.Compare(ca, cb); c != 0 {
			return c
		}
	}
	if a.Tipo == "PESABLE" {
		var pa, pb int64
		if a.PLU != nil {
			pa = *a.PLU
		}
		if b.PLU != nil {
			pb = *b.PLU
		}
		if c := cmp.Compare(pa, pb); c != 0 {
			return c
		}
	}
	if c := cmp.Compare(strings.ToLower(a.Nombre), strings.ToLower(b.Nombre)); c != 0 {
		return c
	}
	return cmp.Compare(a.ProductoID, b.ProductoID)
}

// ArmarPanelLateral ordena de forma pura y determinista la pestaña Más usados
// (en orden de posicion, conservando inactivos) y las categorías activas con
// al menos un PRECIO_LIBRE o PESABLE activo (Fiambrería, Panadería, Verdulería
// y el resto alfabético; Alt+2..Alt+5 para las primeras cuatro).
func ArmarPanelLateral(turnoID int64, masUsados, productos []ProductoPanel) PanelLateral {
	mu := make([]ProductoPanel, len(masUsados))
	copy(mu, masUsados)
	slices.SortFunc(mu, func(a, b ProductoPanel) int {
		if c := cmp.Compare(a.Posicion, b.Posicion); c != 0 {
			return c
		}
		return cmp.Compare(a.ProductoID, b.ProductoID)
	})

	porCat := make(map[int64]*CategoriaPanel)
	for _, p := range productos {
		if !p.Activo || p.SinBotonEnCaja || (p.Tipo != "PRECIO_LIBRE" && p.Tipo != "PESABLE") {
			continue
		}
		cat, ok := porCat[p.CategoriaID]
		if !ok {
			cat = &CategoriaPanel{
				CategoriaID:     p.CategoriaID,
				CategoriaNombre: p.CategoriaNombre,
				RubroID:         p.RubroID,
				RubroNombre:     p.RubroNombre,
			}
			porCat[p.CategoriaID] = cat
		}
		cat.Productos = append(cat.Productos, p)
	}

	cats := make([]CategoriaPanel, 0, len(porCat))
	for _, cat := range porCat {
		slices.SortFunc(cat.Productos, compararProductosCategoria)
		cats = append(cats, *cat)
	}

	slices.SortFunc(cats, func(a, b CategoriaPanel) int {
		if c := cmp.Compare(prioridadCategoria(a.CategoriaNombre), prioridadCategoria(b.CategoriaNombre)); c != 0 {
			return c
		}
		if c := cmp.Compare(strings.ToLower(a.CategoriaNombre), strings.ToLower(b.CategoriaNombre)); c != 0 {
			return c
		}
		return cmp.Compare(a.CategoriaID, b.CategoriaID)
	})

	for i := 0; i < len(cats) && i < 4; i++ {
		atajo := "Alt+" + strconv.Itoa(2+i)
		cats[i].Atajo = &atajo
	}

	return PanelLateral{
		TurnoID:    turnoID,
		MasUsados:  mu,
		Categorias: cats,
	}
}
