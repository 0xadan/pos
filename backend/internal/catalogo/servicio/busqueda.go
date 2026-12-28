package servicio

import (
	"context"
	"strings"
	"unicode/utf8"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// FiltroBusqueda es el pedido de búsqueda por texto de la caja (A, M, B).
type FiltroBusqueda struct {
	Tipo  dominio.TipoBusqueda
	Texto string
	// TurnoID es el turno abierto de la caja (0 = sin turno, como el
	// consultor): los más vendidos se recalculan cuando cambia (RF-87).
	TurnoID int64
}

// FilaBusqueda es un producto encontrado, listo para mostrar y agregar.
type FilaBusqueda struct {
	ProductoID          int64
	Nombre              string
	Marca               *string
	Tipo                dominio.Tipo
	PrecioVentaCentavos *dinero.Centavos
	PrecioKgCentavos    *dinero.Centavos
	CodigoGenerico      *string
	PLU                 *int64
	Referencia          *string
	// Codigo: el CODIGO_BARRA igual al texto si CodigoExacto; si no, el
	// primer código del producto (nil si no tiene).
	Codigo *string
	// CodigoExacto: el texto es igual a un CODIGO_BARRA de este producto
	// (solo A). Entonces UnidadesPorPack y PrecioPackCentavos son los de ese
	// código; si no, 1 y nil (la unidad, RF-34).
	CodigoExacto       bool
	UnidadesPorPack    int64
	PrecioPackCentavos *dinero.Centavos
	RubroNombre        string
	CategoriaNombre    string
	// Stock opcional (RF-19, T-PC6-04): las marcas y el saldo salen de la base; el servicio calcula el efectivo con el
	// global. StockMilesimas queda en 0 si el control no es efectivo.
	MarcaStock, MarcaStockCategoria bool
	ControlaStockEfectivo           bool
	StockMilesimas                  dinero.Milesimas
}

// ResultadoBusqueda son las filas (nunca nil) y si había más que el tope.
type ResultadoBusqueda struct {
	Filas  []FilaBusqueda
	HayMas bool
}

// FiltroCandidatos pide los candidatos de una búsqueda. Palabras:
// normalizadas, todas tienen que estar en nombre o marca. PrefijoReferencia y
// PrefijoBarra: dígitos (vacío = no se busca por ese lado). Las tres
// condiciones se suman (OR).
type FiltroCandidatos struct {
	Palabras          []string
	PrefijoReferencia string
	PrefijoBarra      string
	// TodosPorNombre: con Palabras, devuelve todos los vendibles (búsqueda
	// tolerante, RF-87); el servicio confirma en Go.
	TodosPorNombre bool
}

// CandidatoBusqueda es un producto vendible que puede coincidir. PorCodigo:
// coincidió por prefijo de referencia o de CODIGO_BARRA.
type CandidatoBusqueda struct {
	ProductoID  int64
	Nombre      string
	Marca       *string
	CategoriaID int64
	PorCodigo   bool
}

// soloDigitos dice si s tiene solo dígitos ASCII (y al menos uno).
func soloDigitos(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// BuscarProductos busca productos activos por texto (RF-01): M por palabras
// en nombre y marca; B por referencia exacta o prefijo; A por lo de M o por
// dígitos exactos/prefijo de referencia o CODIGO_BARRA. Orden y tope de
// dominio.OrdenarYRecortar. q nil = pool de lectura. No escribe.
func (s *Servicio) BuscarProductos(ctx context.Context, q db.Ejecutor, f FiltroBusqueda) (ResultadoBusqueda, error) {
	if !f.Tipo.Valido() {
		return ResultadoBusqueda{}, dominio.DatosInvalidos("Elegí cómo buscar: artículo, nombre o referencia.")
	}
	texto := strings.TrimSpace(f.Texto)
	if texto == "" {
		return ResultadoBusqueda{}, dominio.DatosInvalidos("Escribí qué buscar.")
	}
	if utf8.RuneCountInString(texto) > dominio.MaxTextoBusqueda {
		return ResultadoBusqueda{}, dominio.DatosInvalidos("El texto a buscar es muy largo (hasta 100 letras).")
	}
	q = s.ejecutorLectura(q)

	// Una sola consulta de candidatos (como mucho una fila por producto) y
	// los exactos aparte, por índice (revisión F4, ronda 1).
	var f2 FiltroCandidatos
	porNombre := f.Tipo != dominio.BusquedaReferencia
	tolerante := porNombre && s.busqueda().Tolerante
	var (
		palabras []string
		sinon    dominio.Sinonimos
	)
	if porNombre {
		palabras = dominio.Palabras(texto)
		f2.Palabras = palabras
		f2.TodosPorNombre = tolerante
	}
	if tolerante {
		lista, err := s.repo.ListarSinonimos(ctx, q, true)
		if err != nil {
			return ResultadoBusqueda{}, err
		}
		sinon = dominio.ArmarSinonimos(lista)
	}
	vendidos, err := s.masVendidos(ctx, q, f.TurnoID)
	if err != nil {
		return ResultadoBusqueda{}, err
	}
	digitos := f.Tipo != dominio.BusquedaNombre && soloDigitos(texto)
	if digitos {
		f2.PrefijoReferencia = texto
		if f.Tipo == dominio.BusquedaArticulo {
			f2.PrefijoBarra = texto // B no mira CODIGO_BARRA
		}
	}
	candidatos, err := s.repo.ListarCandidatos(ctx, q, f2)
	if err != nil {
		return ResultadoBusqueda{}, err
	}

	// exactos: referencia (A y B) o CODIGO_BARRA (solo A) igual al texto.
	exactos := map[int64]bool{}
	var (
		exactoID   int64 // producto del CODIGO_BARRA exacto
		exactoPack ProductoParaVenta
	)
	if digitos {
		if pv, ok, err := s.repo.BuscarActivoPorReferencia(ctx, q, texto); err != nil {
			return ResultadoBusqueda{}, err
		} else if ok {
			exactos[pv.Producto.ID] = true
		}
		if f.Tipo == dominio.BusquedaArticulo {
			pv, ok, err := s.repo.BuscarActivoPorCodigoBarra(ctx, q, texto)
			if err != nil {
				return ResultadoBusqueda{}, err
			}
			if ok {
				exactos[pv.Producto.ID] = true
				exactoID, exactoPack = pv.Producto.ID, pv
			}
		}
	}

	cands := make([]dominio.Candidato, 0, len(candidatos))
	for _, c := range candidatos {
		normal := dominio.NormalizarTexto(c.Nombre)
		co := dominio.CoincidenciaNombre
		switch {
		case exactos[c.ProductoID]:
			co = dominio.CoincidenciaCodigoExacto
		case c.PorCodigo:
			co = dominio.CoincidenciaCodigoPrefijo
		default:
			if !porNombre {
				continue
			}
			var ok bool
			pb := dominio.NuevoProductoBuscable(normal, c.Marca, c.CategoriaID)
			if co, ok = dominio.CoincidenciaNombrePorPalabras(palabras, pb, tolerante, sinon); !ok {
				continue
			}
		}
		cands = append(cands, dominio.Candidato{ProductoID: c.ProductoID, Nombre: c.Nombre, Coincidencia: co, Normal: normal, Vendidos: vendidos[c.ProductoID]})
	}

	elegidos, hayMas := dominio.OrdenarYRecortar(cands, dominio.TopeBusqueda)
	salida := ResultadoBusqueda{Filas: make([]FilaBusqueda, 0, len(elegidos)), HayMas: hayMas}
	if len(elegidos) == 0 {
		return salida, nil
	}
	ids := make([]int64, len(elegidos))
	for i, c := range elegidos {
		ids[i] = c.ProductoID
	}
	filas, err := s.repo.LeerResultadosBusqueda(ctx, q, ids)
	if err != nil {
		return ResultadoBusqueda{}, err
	}
	porID := make(map[int64]FilaBusqueda, len(filas))
	for _, fl := range filas {
		porID[fl.ProductoID] = fl
	}
	for _, id := range ids {
		fl, ok := porID[id]
		if !ok {
			continue
		}
		fl.ControlaStockEfectivo = dominio.ControlaStockEfectivo(s.StockGlobal(), fl.MarcaStock, fl.MarcaStockCategoria, fl.Tipo)
		if !fl.ControlaStockEfectivo {
			fl.StockMilesimas = 0
		}
		if exactoID != 0 && id == exactoID {
			cod := texto
			fl.Codigo = &cod
			fl.CodigoExacto = true
			fl.UnidadesPorPack = exactoPack.UnidadesPorPack
			fl.PrecioPackCentavos = exactoPack.PrecioPackCentavos
		}
		salida.Filas = append(salida.Filas, fl)
	}
	return salida, nil
}
