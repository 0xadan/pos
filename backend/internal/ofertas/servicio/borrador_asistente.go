package servicio

import (
	"context"
	"fmt"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/shared/db"
)

// RegistrarOfertaAsistente guarda el paso del asistente en la transacción de la oferta y devuelve su id.
// Recibe la oferta tal como quedó (id, datos y evaluación).
type RegistrarOfertaAsistente func(ctx context.Context, tx db.Ejecutor, o Oferta) (pasoID int64, err error)

// CrearBorradorAsistente deja una oferta en BORRADOR armada por el asistente IA (T-PC6-09, RF-83, RN-25).
// Siempre BORRADOR y origen ASISTENTE; nunca fuerza el piso de margen, no pide PIN y usa el margen mínimo
// del flag (el modelo no lo elige). El solape contra ofertas ACTIVAS y en BORRADOR se controla dentro de
// la transacción de escritura. Insertar, registrar el paso y fijarlo en la oferta es una sola transacción.
func (s *Servicio) CrearBorradorAsistente(ctx context.Context, p PedidoOferta, registrar RegistrarOfertaAsistente) (Oferta, error) {
	p.Estado, p.ForzarBajoPiso, p.PIN, p.MargenMinimoPB = EstadoBorrador, false, "", nil
	solape := func(tx db.Ejecutor, o dominio.Oferta) error {
		cs, err := s.repo.Solapadas(ctx, tx, idsDe(o), o.VigenciaDesde, o.VigenciaHasta, 0, true)
		if err != nil || len(cs) == 0 {
			return err
		}
		for _, it := range o.Items {
			for _, c := range cs {
				if c.ProductoID == it.ProductoID {
					return dominio.NuevoError(dominio.CodigoOfertaSolapada, fmt.Sprintf(
						`%s ya está en la oferta "%s" en esas fechas.`, it.Nombre, c.Titulo))
				}
			}
		}
		return nil
	}
	tras := func(tx db.Ejecutor, id int64, o dominio.Oferta, ev dominio.Evaluacion) error {
		if registrar == nil {
			return nil
		}
		paso, err := registrar(ctx, tx, Oferta{ID: id, Oferta: o, Estado: EstadoBorrador, Origen: "ASISTENTE", Evaluacion: ev})
		if err != nil {
			return err
		}
		return s.repo.FijarPasoAsistente(ctx, tx, id, paso)
	}
	return s.crear(ctx, p, "ASISTENTE", solape, tras)
}
