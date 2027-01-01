package servicio

import (
	"context"
	"fmt"
	"slices"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Juntar, sugerir y avisar costo nuevo en los grupos de precio (T-PC6-22, RF-93, ADR 0086).

// maxJuntar es el tope de productos que se juntan de una vez.
const maxJuntar = 200

// JuntarEnGrupo crea un grupo con varios productos sueltos. precio tiene que ser el de alguno de ellos; el
// costo es el más alto. Los que cambian quedan con historial, auditoría y etiqueta (cambiarPreciosGrupoTx).
func (s *Servicio) JuntarEnGrupo(ctx context.Context, nombre string, ids []int64, precio dinero.Centavos) (int64, error) {
	n, err := dominio.ValidarNombreGrupo(nombre)
	if err != nil {
		return 0, err
	}
	unicos := slices.Clone(ids)
	slices.Sort(unicos)
	if unicos = slices.Compact(unicos); len(unicos) < 2 || len(unicos) != len(ids) || len(ids) > maxJuntar {
		return 0, dominio.DatosInvalidos("Elegí entre 2 y 200 productos, sin repetir.")
	}
	var grupoID int64
	err = s.enTxConPrecios(ctx, func(ctx context.Context, tx db.Ejecutor) error {
		var costo dinero.Centavos
		precioDeAlguno := false
		for _, id := range unicos {
			p, err := s.repo.LeerProducto(ctx, tx, id)
			if err != nil {
				return err
			}
			switch {
			case !p.Activo:
				return dominio.ErrProductoDeBaja
			case !dominio.PuedeAgruparse(p.Tipo):
				return dominio.ErrSoloNormales
			case p.GrupoPrecio != nil:
				return dominio.YaEnGrupo(p.GrupoPrecio.Nombre)
			}
			costo = max(costo, p.CostoCentavos)
			precioDeAlguno = precioDeAlguno || (p.PrecioVentaCentavos != nil && *p.PrecioVentaCentavos == precio)
		}
		if precio <= 0 || !precioDeAlguno {
			return dominio.DatosInvalidos("Elegí uno de los precios que ya tienen.")
		}
		if grupoID, err = s.repo.InsertarGrupoPrecio(ctx, tx, n, s.ahora()); err != nil {
			return err
		}
		if err := s.auditarGrupo(ctx, tx, AccionGrupoCreado, grupoID, detalleGrupo{Nombre: n}); err != nil {
			return err
		}
		for _, id := range unicos {
			if err := s.fijarGrupoTx(ctx, tx, id, &grupoID); err != nil {
				return err
			}
			pid := id
			if err := s.auditarGrupo(ctx, tx, AccionGrupoProductoSumado, grupoID, detalleGrupo{Nombre: n, ProductoID: &pid, Motivo: motivoGrupoManual}); err != nil {
				return err
			}
		}
		pedido := dominio.PreciosACambiar{PrecioVentaCentavos: &precio, CostoCentavos: &costo}
		_, err := s.cambiarPreciosGrupoTx(ctx, tx, grupoID, pedido, dominio.OrigenManual, "")
		return err
	})
	if err != nil {
		return 0, fmt.Errorf("juntar en un grupo de precio: %w", err)
	}
	return grupoID, nil
}

// GruposSugeridos propone grupos con los productos sueltos (dominio.SugerirGrupos).
func (s *Servicio) GruposSugeridos(ctx context.Context) ([]dominio.GrupoSugerido, error) {
	var out []dominio.GrupoSugerido
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		ps, err := s.repo.ListarSueltos(ctx, q)
		if err != nil {
			return err
		}
		gs, err := s.repo.ListarGruposPrecio(ctx, q, "")
		if err != nil {
			return err
		}
		usados := make(map[string]bool, len(gs))
		for _, g := range gs {
			usados[dominio.ClaveNombre(g.Nombre)] = true
		}
		out = dominio.SugerirGrupos(ps, usados)
		return nil
	})
	return out, err
}

// HistorialDeGrupo es el historial de costo y precio del producto de un grupo que tuvo la última compra.
type HistorialDeGrupo struct {
	GrupoID   int64
	Historial []dominio.HistorialPrecio
}

// CostoNuevo es un grupo cuyo costo subió con una compra, con el precio que conserva el margen.
type CostoNuevo struct {
	GrupoID int64
	dominio.SubaDeCosto
	// FechaCompra es el día local (YYYY-MM-DD).
	FechaCompra    string
	PrecioSugerido dinero.Centavos
}

// GruposConCostoNuevo devuelve los grupos a revisar. No escribe nada.
func (s *Servicio) GruposConCostoNuevo(ctx context.Context) ([]CostoNuevo, error) {
	out := []CostoNuevo{}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		historiales, err := s.repo.HistorialDeComprasPorGrupo(ctx, q)
		if err != nil || len(historiales) == 0 {
			return err
		}
		gs, err := s.repo.ListarGruposPrecio(ctx, q, "")
		if err != nil {
			return err
		}
		porID := make(map[int64]dominio.GrupoPrecio, len(gs))
		for _, g := range gs {
			porID[g.ID] = g
		}
		for _, h := range historiales {
			g := porID[h.GrupoID]
			suba, ok := dominio.SubaPendiente(h.Historial)
			if !ok || g.PrecioVentaCentavos == nil || g.CostoCentavos == nil || *g.CostoCentavos != suba.Nuevo {
				continue
			}
			precio, err := dominio.PrecioConElMismoMargen(*g.PrecioVentaCentavos, suba.Anterior, suba.Nuevo, s.multiplo())
			if err != nil || precio > dinero.MaxImporteCentavos || precio <= *g.PrecioVentaCentavos {
				continue
			}
			out = append(out, CostoNuevo{GrupoID: g.ID, SubaDeCosto: suba,
				FechaCompra: suba.Compra.In(zonaCompras).Format("2006-01-02"), PrecioSugerido: precio})
		}
		return nil
	})
	return out, err
}

// NombreGrupoEn devuelve el nombre del grupo de precio del producto ("" = sin grupo), con la conexión de
// quien llama (para el consultor de precios).
func (s *Servicio) NombreGrupoEn(ctx context.Context, q db.Ejecutor, productoID int64) (string, error) {
	p, err := s.repo.LeerProducto(ctx, s.ejecutorLectura(q), productoID)
	if err != nil || p.GrupoPrecio == nil {
		return "", err
	}
	return p.GrupoPrecio.Nombre, nil
}
