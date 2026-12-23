package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// activoVendible es la condición de producto vendible en caja: activo, con
// categoría y rubro sin baja (igual que buscarActivoPor).
const activoVendible = `p.activo = 1 AND p.deleted_at IS NULL AND c.deleted_at IS NULL AND r.deleted_at IS NULL`

// Partes de la consulta de candidatos (constantes para que la prueba de
// EXPLAIN mire el SQL real). Parámetros numerados: ?1 prefijo de
// referencia, ?2 prefijo de CODIGO_BARRA, ?3… un patrón LIKE por palabra.
const (
	selectCandidatos = `SELECT p.id, p.nombre, p.marca, p.categoria_id, `
	fromCandidatos   = `
		FROM producto p
		JOIN categoria c ON c.id = p.categoria_id
		JOIN rubro r ON r.id = c.rubro_id
		WHERE ` + activoVendible + ` AND (`
	// condReferencia: prefijo de referencia (índice parcial
	// producto_referencia_activo cuando va sola, en B).
	condReferencia = `(p.referencia IS NOT NULL AND p.referencia GLOB ?1)`
	// condBarra: subselect no correlacionado; SQLite lo resuelve una sola vez
	// por consulta con la PK de codigo_barra (rango del GLOB) y deja una fila
	// por producto aunque tenga muchos códigos.
	condBarra = `p.id IN (SELECT cb.producto_id FROM codigo_barra cb WHERE cb.codigo GLOB ?2)`
	// barraDeProducto: el mismo prefijo, correlacionado por el índice
	// codigo_barra_producto. Solo se evalúa para filas que también pasan por
	// palabras (las demás llegaron por código seguro), así el IN de arriba
	// se calcula una sola vez.
	barraDeProducto = `EXISTS (SELECT 1 FROM codigo_barra cb WHERE cb.producto_id = p.id AND cb.codigo GLOB ?2)`
	condPalabra     = `(p.nombre LIKE ?%d ESCAPE '\' OR p.marca LIKE ?%d ESCAPE '\')`
)

// consultaCandidatos arma la consulta única de candidatos: como mucho una fila
// por producto vendible, con por_codigo = coincidió por prefijo de referencia
// o de CODIGO_BARRA. Sin filtro devuelve "" (no hay candidatos).
func consultaCandidatos(f servicio.FiltroCandidatos) (string, []any) {
	conRef := prefijoValido(f.PrefijoReferencia)
	conBarra := prefijoValido(f.PrefijoBarra)
	args := []any{nil, nil} // ?1 y ?2 siempre existen (NULL si no se usan)
	if conRef {
		args[0] = f.PrefijoReferencia + "*"
	}
	if conBarra {
		args[1] = f.PrefijoBarra + "*"
	}
	var palabras []string
	for _, w := range f.Palabras {
		if w == "" {
			continue
		}
		args = append(args, patronLike(w))
		n := len(args)
		palabras = append(palabras, fmt.Sprintf(condPalabra, n, n))
	}
	if !conRef && !conBarra && len(palabras) == 0 {
		return "", nil
	}
	porPalabras := ""
	if len(palabras) > 0 {
		porPalabras = "(" + strings.Join(palabras, " AND ") + ")"
	}
	if f.TodosPorNombre && len(palabras) > 0 {
		// Búsqueda tolerante (RF-87): un error de tipeo o un sinónimo no se
		// prefiltra con LIKE; pasan todos los vendibles y confirma el servicio.
		porPalabras = "1"
	}

	// por_codigo (SELECT) y alternativas (WHERE).
	var porCodigo, alternativas []string
	if conRef {
		porCodigo = append(porCodigo, condReferencia)
		alternativas = append(alternativas, condReferencia)
	}
	if conBarra {
		alternativas = append(alternativas, condBarra)
		if porPalabras == "" {
			porCodigo = append(porCodigo, "1") // solo pudo llegar por código
		} else {
			porCodigo = append(porCodigo, "CASE WHEN "+porPalabras+" THEN "+barraDeProducto+" ELSE 1 END")
		}
	}
	if porPalabras != "" {
		alternativas = append(alternativas, porPalabras)
	}
	sel := "0"
	if len(porCodigo) > 0 {
		sel = "(" + strings.Join(porCodigo, " OR ") + ")"
	}
	return selectCandidatos + sel + fromCandidatos + strings.Join(alternativas, " OR ") + ")", args
}

// ListarCandidatos devuelve, una vez por producto vendible (activo, con
// categoría y rubro sin baja), los que empiezan con PrefijoReferencia o
// tienen un CODIGO_BARRA que empieza con PrefijoBarra (PorCodigo) o pasan el
// prefiltro de Palabras. El prefiltro deja pasar de más, nunca de menos (cada
// letra de dominio.LetrasConVariante y runa no ASCII es comodín): el filtro
// exacto sin acentos lo hace el servicio en Go (RF-01, RNF-01).
func (*Repositorio) ListarCandidatos(ctx context.Context, q db.Ejecutor, f servicio.FiltroCandidatos) ([]servicio.CandidatoBusqueda, error) {
	out := []servicio.CandidatoBusqueda{}
	consulta, args := consultaCandidatos(f)
	if consulta == "" {
		return out, nil
	}
	filas, err := q.QueryContext(ctx, consulta, args...)
	if err != nil {
		return nil, fmt.Errorf("listar candidatos de búsqueda: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var (
			c         servicio.CandidatoBusqueda
			marca     sql.NullString
			porCodigo int64
		)
		if err := filas.Scan(&c.ProductoID, &c.Nombre, &marca, &c.CategoriaID, &porCodigo); err != nil {
			return nil, fmt.Errorf("leer candidato de búsqueda: %w", err)
		}
		c.Marca = textoNulo(marca)
		c.PorCodigo = porCodigo == 1
		out = append(out, c)
	}
	return out, filas.Err()
}

// patronLike arma el patrón LIKE de una palabra ya normalizada. LIKE no
// distingue mayúsculas ASCII; las letras de dominio.LetrasConVariante y toda
// runa no ASCII van como «_» (un carácter UTF-8), así «jamon» encuentra
// «Jamón». % _ y \ del usuario se escapan.
func patronLike(palabra string) string {
	var b strings.Builder
	b.WriteByte('%')
	for _, r := range palabra {
		switch {
		case r >= 0x80, strings.ContainsRune(dominio.LetrasConVariante, r):
			b.WriteByte('_')
		case r == '%' || r == '_' || r == '\\':
			b.WriteByte('\\')
			b.WriteRune(r)
		default:
			b.WriteRune(r)
		}
	}
	b.WriteByte('%')
	return b.String()
}

// prefijoValido: 1..20 dígitos ASCII. Así el patrón GLOB nunca lleva
// comodines del usuario y SQLite puede usar el índice (RNF-01).
func prefijoValido(p string) bool {
	if len(p) == 0 || len(p) > 20 {
		return false
	}
	for i := 0; i < len(p); i++ {
		if p[i] < '0' || p[i] > '9' {
			return false
		}
	}
	return true
}

// selectResultados es la ficha de búsqueda de los productos vendibles; el
// primer código de unidad sale por el índice codigo_barra_producto.
const selectResultados = `SELECT p.id, p.nombre, p.marca, p.tipo,
		p.precio_venta_centavos, p.precio_kg_centavos, p.codigo_generico, p.plu, p.referencia,
		(SELECT cb.codigo FROM codigo_barra cb WHERE cb.producto_id = p.id
			AND cb.unidades_por_pack = 1 ORDER BY cb.codigo LIMIT 1),
		r.nombre, c.nombre, p.controla_stock, c.controla_stock AND p.stock_excluido = 0, p.stock_milesimas
		FROM producto p
		JOIN categoria c ON c.id = p.categoria_id
		JOIN rubro r ON r.id = c.rubro_id
		WHERE ` + activoVendible

// LeerResultadosBusqueda lee las fichas de búsqueda de los productos
// vendibles indicados, con su primer código de unidad (unidades_por_pack = 1,
// por código; nil si solo tiene códigos de pack) y la unidad (sin pack). Los ids que no estén activos no vuelven.
func (*Repositorio) LeerResultadosBusqueda(ctx context.Context, q db.Ejecutor, ids []int64) ([]servicio.FilaBusqueda, error) {
	out := []servicio.FilaBusqueda{}
	if len(ids) == 0 {
		return out, nil
	}
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	marcas := strings.Repeat("?,", len(ids)-1) + "?"
	filas, err := q.QueryContext(ctx, selectResultados+` AND p.id IN (`+marcas+`)`, args...)
	if err != nil {
		return nil, fmt.Errorf("leer resultados de búsqueda: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var (
			f                                 servicio.FilaBusqueda
			tipo                              string
			marca, gen, ref, codigo           sql.NullString
			precio, precioKg, plu             sql.NullInt64
			marcaStock, marcaCategoria, stock int64
		)
		if err := filas.Scan(&f.ProductoID, &f.Nombre, &marca, &tipo, &precio, &precioKg, &gen, &plu, &ref,
			&codigo, &f.RubroNombre, &f.CategoriaNombre, &marcaStock, &marcaCategoria, &stock); err != nil {
			return nil, fmt.Errorf("leer fila de búsqueda: %w", err)
		}
		f.Marca = textoNulo(marca)
		f.Tipo = dominio.Tipo(tipo)
		f.PrecioVentaCentavos = enteroNulo[dinero.Centavos](precio)
		f.PrecioKgCentavos = enteroNulo[dinero.Centavos](precioKg)
		f.CodigoGenerico = textoNulo(gen)
		f.PLU = enteroNulo[int64](plu)
		f.Referencia = textoNulo(ref)
		f.Codigo = textoNulo(codigo)
		f.UnidadesPorPack = 1
		f.MarcaStock, f.MarcaStockCategoria, f.StockMilesimas = marcaStock == 1, marcaCategoria == 1, dinero.Milesimas(stock)
		out = append(out, f)
	}
	return out, filas.Err()
}
