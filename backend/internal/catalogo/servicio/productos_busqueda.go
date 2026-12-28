package servicio

import (
	"context"
	"slices"
	"strings"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
)

// CandidatoLista es lo que la búsqueda de la lista de Productos mira de un producto (activo o de baja).
type CandidatoLista struct {
	ProductoID  int64
	Nombre      string
	Marca       *string
	CategoriaID int64
	Referencia  *string
}

// listarProductos es repo.ListarProductos; con Buscar, la página sale en el orden de la búsqueda (T-DIS-20).
func (s *Servicio) listarProductos(ctx context.Context, q db.Ejecutor, f FiltroProductos) ([]dominio.Producto, error) {
	if strings.TrimSpace(f.Buscar) == "" {
		return s.repo.ListarProductos(ctx, q, f)
	}
	ids, err := s.idsBuscados(ctx, q, f)
	if err != nil {
		return nil, err
	}
	pagina := paginaBuscada(ids, f.DesdeID, f.Limite)
	if len(pagina) == 0 {
		return []dominio.Producto{}, nil
	}
	ps, err := s.repo.ListarProductos(ctx, q, FiltroProductos{IncluirBajas: true, IDs: pagina})
	if err != nil {
		return nil, err
	}
	lugar := make(map[int64]int, len(pagina))
	for i, id := range pagina {
		lugar[id] = i
	}
	slices.SortFunc(ps, func(a, b dominio.Producto) int { return lugar[a.ID] - lugar[b.ID] })
	return ps, nil
}

// paginaBuscada corta la lista ordenada: lo que sigue al id desde (0 = desde el principio; un id que ya no está
// en la lista no trae nada) y hasta limite filas (0 = sin tope).
func paginaBuscada(ids []int64, desde int64, limite int) []int64 {
	if desde != 0 {
		i := slices.Index(ids, desde)
		if i < 0 {
			return nil
		}
		ids = ids[i+1:]
	}
	if limite > 0 && len(ids) > limite {
		ids = ids[:limite]
	}
	return ids
}

// idsBuscados devuelve, en orden, los productos del filtro que coinciden con f.Buscar según el motor de la caja
// (RF-87, tipo artículo): palabras en nombre y marca (con errores de tipeo y sinónimos si busqueda.tolerante está
// prendida) o, con solo dígitos, referencia o CODIGO_BARRA igual o que empieza con el texto. Orden de
// dominio.OrdenarYRecortar (coincidencia, más vendidos, nombre, id), sin tope. A diferencia de la caja, mira
// también los dados de baja si el filtro los incluye. No escribe.
func (s *Servicio) idsBuscados(ctx context.Context, q db.Ejecutor, f FiltroProductos) ([]int64, error) {
	texto := strings.TrimSpace(f.Buscar)
	palabras := dominio.Palabras(texto)
	tolerante := s.busqueda().Tolerante
	var sinon dominio.Sinonimos
	if tolerante {
		lista, err := s.repo.ListarSinonimos(ctx, q, true)
		if err != nil {
			return nil, err
		}
		sinon = dominio.ArmarSinonimos(lista)
	}
	vendidos, err := s.masVendidos(ctx, q, 0)
	if err != nil {
		return nil, err
	}
	digitos := soloDigitos(texto)
	porBarra := map[int64]bool{}
	if digitos {
		if porBarra, err = s.repo.ProductosPorPrefijoBarra(ctx, q, texto); err != nil {
			return nil, err
		}
	}
	candidatos, err := s.repo.ListarCandidatosLista(ctx, q, f)
	if err != nil {
		return nil, err
	}
	cands := make([]dominio.Candidato, 0, len(candidatos))
	for _, c := range candidatos {
		normal := dominio.NormalizarTexto(c.Nombre)
		exacto, enBarra := porBarra[c.ProductoID]
		ref := ""
		if digitos && c.Referencia != nil {
			ref = *c.Referencia
		}
		var co dominio.Coincidencia
		switch {
		case exacto || (ref != "" && ref == texto):
			co = dominio.CoincidenciaCodigoExacto
		case enBarra || (ref != "" && strings.HasPrefix(ref, texto)):
			co = dominio.CoincidenciaCodigoPrefijo
		default:
			var ok bool
			pb := dominio.NuevoProductoBuscable(normal, c.Marca, c.CategoriaID)
			if co, ok = dominio.CoincidenciaNombrePorPalabras(palabras, pb, tolerante, sinon); !ok {
				continue
			}
		}
		cands = append(cands, dominio.Candidato{ProductoID: c.ProductoID, Nombre: c.Nombre, Coincidencia: co, Normal: normal, Vendidos: vendidos[c.ProductoID]})
	}
	elegidos, _ := dominio.OrdenarYRecortar(cands, len(cands))
	ids := make([]int64, len(elegidos))
	for i, c := range elegidos {
		ids[i] = c.ProductoID
	}
	return ids, nil
}
