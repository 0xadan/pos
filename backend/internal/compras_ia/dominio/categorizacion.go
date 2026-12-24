package dominio

import (
	"strings"
	"unicode/utf8"

	catdominio "pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// ProductoCatalogo es un producto del catálogo tal como se lee para
// categorizarlo (RF-62). Marca "" = sin marca.
type ProductoCatalogo struct {
	ID          int64
	Nombre      string
	Marca       string
	CategoriaID int64
	Categoria   string
	RubroID     int64
}

// CategoriaCatalogo es una categoría activa de un rubro.
type CategoriaCatalogo struct {
	ID     int64
	Nombre string
}

// RubroCatalogo es un rubro activo con sus categorías activas.
type RubroCatalogo struct {
	ID         int64
	Nombre     string
	Categorias []CategoriaCatalogo
}

// Motivos de un producto sin sugerencia.
const (
	MotivoSinRespuesta = "sin_respuesta"
	MotivoInvalida     = "invalida"
)

// Sugerencia es una fila del LLM ya validada (RF-62, HU-05).
type Sugerencia struct {
	Producto         ProductoCatalogo // como estaba al pedir
	RubroID          int64
	Rubro            string
	CategoriaID      int64 // 0 = categoría nueva
	Categoria        string
	Marca            string
	ConfianzaPB      dinero.PuntosBasicos
	AplicarCategoria bool
	AplicarMarca     bool
}

// SinSugerencia es un producto del lote que quedó sin sugerencia válida.
type SinSugerencia struct {
	ProductoID int64
	// Nombre es el del producto del lote, para mostrarlo en la lista de sugerencias.
	Nombre string
	Motivo string
}

// ValidarSugerencias valida la salida cruda del LLM contra el lote y los
// rubros activos. Devuelve las válidas y las descartadas, ambas en el orden
// del lote. No modifica la entrada. generalID es la categoría "General" de
// "Almacén" (la preselección de categoría solo aplica desde ahí).
func ValidarSugerencias(lote []ProductoCatalogo, rubros []RubroCatalogo, crudas []SugerenciaCruda, generalID int64) ([]Sugerencia, []SinSugerencia) {
	if len(lote) == 0 {
		return nil, nil
	}
	enLote := make(map[int64]bool, len(lote))
	for _, p := range lote {
		enLote[p.ID] = true
	}
	filas := make(map[int64][]SugerenciaCruda, len(crudas))
	for _, c := range crudas {
		if enLote[c.ProductoID] {
			filas[c.ProductoID] = append(filas[c.ProductoID], c)
		}
	}
	porRubro := make(map[int64]RubroCatalogo, len(rubros))
	for _, r := range rubros {
		porRubro[r.ID] = r
	}

	var ok []Sugerencia
	var sin []SinSugerencia
	for _, p := range lote {
		fs := filas[p.ID]
		switch {
		case len(fs) == 0:
			sin = append(sin, SinSugerencia{ProductoID: p.ID, Nombre: p.Nombre, Motivo: MotivoSinRespuesta})
		case len(fs) > 1:
			sin = append(sin, SinSugerencia{ProductoID: p.ID, Nombre: p.Nombre, Motivo: MotivoInvalida})
		default:
			s, valida := validarFila(p, fs[0], porRubro, generalID)
			if valida {
				ok = append(ok, s)
			} else {
				sin = append(sin, SinSugerencia{ProductoID: p.ID, Nombre: p.Nombre, Motivo: MotivoInvalida})
			}
		}
	}
	return ok, sin
}

func validarFila(p ProductoCatalogo, c SugerenciaCruda, porRubro map[int64]RubroCatalogo, generalID int64) (Sugerencia, bool) {
	rubro, hay := porRubro[c.RubroID]
	if !hay {
		return Sugerencia{}, false
	}
	categoria := strings.TrimSpace(c.Categoria)
	if categoria == "" || utf8.RuneCountInString(categoria) > catdominio.MaxNombre {
		return Sugerencia{}, false
	}
	marca := strings.TrimSpace(c.Marca)
	if utf8.RuneCountInString(marca) > catdominio.MaxMarca {
		return Sugerencia{}, false
	}
	var categoriaID int64
	for _, cat := range rubro.Categorias {
		if catdominio.MismoNombre(cat.Nombre, categoria) {
			categoriaID, categoria = cat.ID, cat.Nombre
			break
		}
	}
	return Sugerencia{
		Producto:         p,
		RubroID:          rubro.ID,
		Rubro:            rubro.Nombre,
		CategoriaID:      categoriaID,
		Categoria:        categoria,
		Marca:            marca,
		ConfianzaPB:      confianzaPB(c.ConfianzaPct),
		AplicarCategoria: p.CategoriaID == generalID && categoriaID != p.CategoriaID,
		AplicarMarca:     marca != "" && p.Marca == "",
	}, true
}

func confianzaPB(pct int) dinero.PuntosBasicos {
	switch {
	case pct <= 0:
		return 0
	case pct >= 100:
		return 10000
	}
	return dinero.PuntosBasicos(pct) * 100
}
