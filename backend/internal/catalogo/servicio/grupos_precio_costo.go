package servicio

import (
	"context"
	"slices"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Costo sin impuestos de un grupo de precio (T-NUE-81, RF-92, RF-93). No se guarda en el grupo: es el que
// comparten sus productos, y cambiarlo desde el grupo lo escribe en todos ellos.

// DesgloseGrupo es el costo sin impuestos y lo que se le suma: impuestos con nombre o porcentajes sueltos.
type DesgloseGrupo struct {
	Neto        *dinero.Centavos
	ImpuestosID []int64
	Porcentajes *dominio.PorcentajesCosto
}

// desgloseComun devuelve el desglose de los productos que tienen uno, si todos coinciden; si no hay
// ninguno o difieren, nil (un desglose que ya no corresponde al costo se borra al cambiarlo).
func desgloseComun(ps []dominio.Producto) *DesgloseGrupo {
	var out *DesgloseGrupo
	for _, p := range ps {
		if !p.Activo || p.CostoNetoCentavos == nil {
			continue
		}
		d := &DesgloseGrupo{Neto: p.CostoNetoCentavos, ImpuestosID: p.CostoImpuestosIDs, Porcentajes: p.CostoPorcentajes}
		if out == nil {
			out = d
			continue
		}
		if *out.Neto != *d.Neto || !slices.Equal(out.ImpuestosID, d.ImpuestosID) ||
			(out.Porcentajes == nil) != (d.Porcentajes == nil) || (d.Porcentajes != nil && *out.Porcentajes != *d.Porcentajes) {
			return nil
		}
	}
	return out
}

// costoDelDesgloseTx devuelve el costo final pedido: con costo sin impuestos, el calculado.
func (s *Servicio) costoDelDesgloseTx(ctx context.Context, tx db.Ejecutor, d *DesgloseGrupo, costo *dinero.Centavos) (*dinero.Centavos, error) {
	if d == nil || d.Neto == nil {
		return costo, nil
	}
	var iva, otros dinero.PuntosBasicos
	switch {
	case d.Porcentajes != nil && len(d.ImpuestosID) == 0:
		iva, otros = d.Porcentajes.IVAPB, d.Porcentajes.OtrosPB
	case d.Porcentajes == nil && len(d.ImpuestosID) > 0:
		activos, err := s.repo.ListarImpuestosCompra(ctx, tx)
		if err != nil {
			return nil, err
		}
		var elegidos []dominio.ImpuestoCompra
		for _, id := range dominio.IDsUnicos(d.ImpuestosID) {
			i := slices.IndexFunc(activos, func(a dominio.ImpuestoCompra) bool { return a.ID == id })
			if i < 0 {
				return nil, dominio.DatosInvalidos(dominio.MsgRevisarImpuestos)
			}
			elegidos = append(elegidos, activos[i])
		}
		if iva, otros, err = dominio.SepararImpuestos(elegidos); err != nil {
			return nil, err
		}
	default:
		return nil, dominio.DatosInvalidos("Los datos del costo no son válidos.")
	}
	res, err := dominio.CalcularCostoConImpuestos(*d.Neto, iva, otros)
	if err != nil {
		return nil, err
	}
	if costo != nil && *costo != res.Final {
		return nil, dominio.DatosInvalidos(dominio.MsgCostoNoCoincide)
	}
	return &res.Final, nil
}

// fijarDesgloseGrupoTx escribe el desglose (o lo borra) en todos los productos activos del grupo.
func (s *Servicio) fijarDesgloseGrupoTx(ctx context.Context, tx db.Ejecutor, grupoID int64, d DesgloseGrupo) error {
	miembros, err := s.repo.ListarProductosDeGrupo(ctx, tx, grupoID, true)
	if err != nil {
		return err
	}
	if len(miembros) == 0 {
		return dominio.ErrGrupoVacio
	}
	ids := dominio.IDsUnicos(d.ImpuestosID)
	if d.Neto == nil {
		ids, d.Porcentajes = nil, nil
	}
	if len(ids) == 0 {
		ids = nil
	}
	for _, m := range miembros {
		if err := s.repo.FijarCostoNeto(ctx, tx, m.ID, d.Neto, ids, d.Porcentajes); err != nil {
			return err
		}
	}
	return nil
}
