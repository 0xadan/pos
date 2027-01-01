package servicio

import (
	"context"
	"pos/backend/internal/shared/operador"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// AgregarAjustePedido es la entrada del caso de uso de recargo (E) o descuento (D) manual.
type AgregarAjustePedido struct {
	Tipo        dominio.TipoAjuste
	Modo        dominio.ModoAjuste
	ItemID      *int64
	Valor       int64
	Descripcion string
	PIN         registro.Secreto
}

type detalleAjusteManual struct {
	VentaID         int64           `json:"venta_id"`
	NumeroTicket    int64           `json:"numero_ticket"`
	ItemID          int64           `json:"item_id"`
	ItemAjustadoID  *int64          `json:"item_ajustado_id,omitempty"`
	Tipo            string          `json:"tipo"`
	Modo            string          `json:"modo"`
	Valor           int64           `json:"valor"`
	ImporteCentavos dinero.Centavos `json:"importe_centavos"`
	Descripcion     string          `json:"descripcion"`
	PorPermiso      bool            `json:"por_permiso,omitempty"` // sin PIN, por el permiso del cajero
}

type snapshotItemTicket struct {
	id   int64
	cant dinero.Milesimas
	imp  dinero.Centavos
}

type snapshotTicket struct {
	ventaID int64
	bruto   dinero.Centavos
	ajustes dinero.Centavos
	total   dinero.Centavos
	items   []snapshotItemTicket
}

func tomarSnapshotTicket(v *dominio.Venta) snapshotTicket {
	items := make([]snapshotItemTicket, len(v.Items))
	for i, it := range v.Items {
		items[i] = snapshotItemTicket{
			id:   it.ID,
			cant: it.CantidadMilesimas,
			imp:  it.ImporteCentavos,
		}
	}
	return snapshotTicket{
		ventaID: v.ID,
		bruto:   v.TotalBrutoCentavos,
		ajustes: v.AjustesCentavos,
		total:   v.TotalFinalCentavos,
		items:   items,
	}
}

func coincideSnapshotTicket(snap snapshotTicket, v *dominio.Venta) bool {
	if v == nil || v.ID != snap.ventaID ||
		v.TotalBrutoCentavos != snap.bruto ||
		v.AjustesCentavos != snap.ajustes ||
		v.TotalFinalCentavos != snap.total ||
		len(v.Items) != len(snap.items) {
		return false
	}
	for i, it := range v.Items {
		if it.ID != snap.items[i].id || it.CantidadMilesimas != snap.items[i].cant || it.ImporteCentavos != snap.items[i].imp {
			return false
		}
	}
	return true
}

// PreviaAjuste es el resultado de calcular un ajuste sin aplicarlo (T-DIS-04).
type PreviaAjuste struct {
	TotalActualCentavos dinero.Centavos
	AjusteCentavos      dinero.Centavos // con signo: negativo en un descuento
	TotalNuevoCentavos  dinero.Centavos
	// OfertaBajoMargen nombra los renglones con oferta que el descuento deja bajo el margen (RN-31); nunca nil.
	OfertaBajoMargen []string
}

// PreviaAjuste calcula el recargo o descuento sobre una copia del ticket con
// la misma regla que AgregarAjuste (RN-08, redondeo en shared/dinero), sin
// guardar, sin PIN y sin auditar. Solo lectura (T-DIS-04).
func (s *Servicio) PreviaAjuste(ctx context.Context, p AgregarAjustePedido) (PreviaAjuste, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return PreviaAjuste{}, err
	}
	var out PreviaAjuste
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, q); err != nil {
			return err
		}
		v, err := s.ticketEditable(ctx, q, disp.ID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrTicketVacioCobro
		}
		copia := *v
		copia.Items = append([]dominio.ItemVenta(nil), v.Items...)
		item, err := copia.AgregarAjuste(dominio.PedidoAjuste{
			Tipo: p.Tipo, Modo: p.Modo, ItemID: copiarInt64Ptr(p.ItemID), Valor: p.Valor,
		}, s.ahora())
		if err != nil {
			return err
		}
		out = PreviaAjuste{
			TotalActualCentavos: v.TotalFinalCentavos,
			AjusteCentavos:      item.ImporteCentavos,
			TotalNuevoCentavos:  copia.TotalFinalCentavos,
			OfertaBajoMargen:    []string{},
		}
		if p.Tipo == dominio.AjusteDescuento {
			nombres, err := s.ofertasBajoMargen(ctx, q, v, &copia)
			if err != nil {
				return err
			}
			out.OfertaBajoMargen = append(out.OfertaBajoMargen, nombres...)
		}
		return nil
	})
	return out, err
}

// AgregarAjuste aplica un recargo (E, sin PIN, RECARGO_MANUAL) o descuento
// (D, con PIN del Dueño fuera de tx, DESCUENTO_MANUAL) al ticket EnCurso (RF-35, RN-08, RN-21).
func (s *Servicio) AgregarAjuste(ctx context.Context, p AgregarAjustePedido) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}

	reqDom := dominio.PedidoAjuste{
		Tipo:        p.Tipo,
		Modo:        p.Modo,
		ItemID:      copiarInt64Ptr(p.ItemID),
		Valor:       p.Valor,
		Descripcion: p.Descripcion,
	}

	var (
		requierePIN bool
		snap        snapshotTicket
		operadorID  int64
		aut         autorizacionRN21
	)
	faltaPIN := dominio.PINRequerido("Ingresá el PIN del Dueño para aplicar un descuento.")
	if p.Tipo == dominio.AjusteDescuento {
		requierePIN = true
		err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
			if _, err := s.turno.ExigirTurnoAbierto(ctx, q); err != nil {
				return err
			}
			v, err := s.ticketEditable(ctx, q, disp.ID)
			if err != nil {
				return err
			}
			if v == nil {
				return dominio.ErrTicketVacioCobro
			}
			snap = tomarSnapshotTicket(v)
			operadorID = operador.ID(ctx, v.UsuarioID)
			copia := *v
			copia.Items = append([]dominio.ItemVenta(nil), v.Items...)
			_, err = copia.AgregarAjuste(reqDom, s.ahora())
			return err
		})
		if err != nil {
			return dominio.Venta{}, err
		}

		aut, err = s.autorizarConPermiso(ctx, PermisoDescuentos, AccionDescuentoManual, operadorID, disp.ID, p.PIN, faltaPIN)
		if err != nil {
			return dominio.Venta{}, err
		}
	}

	var salida dominio.Venta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		v, err := s.ticketEditable(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if requierePIN {
			if !coincideSnapshotTicket(snap, v) {
				return dominio.ErrTicketModificado
			}
		} else if v == nil {
			return dominio.ErrTicketVacioCobro
		}

		if err := s.revalidarPermiso(ctx, tx, aut, PermisoDescuentos, faltaPIN); err != nil {
			return err
		}

		item, err := v.AgregarAjuste(reqDom, s.ahora())
		if err != nil {
			return err
		}
		if err := s.guardarItemYActualizarVenta(ctx, tx, v, item, false); err != nil {
			return err
		}

		accion := AccionRecargoManual
		if p.Tipo == dominio.AjusteDescuento {
			accion = AccionDescuentoManual
		}
		entID := v.ID
		itemPersistido := v.Items[len(v.Items)-1]
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operador.ID(ctx, v.UsuarioID),
			AutorizadoPor: aut.dueno,
			DispositivoID: disp.ID,
			Accion:        accion,
			Entidad:       entidadVenta,
			EntidadID:     &entID,
			Detalle: detalleAjusteManual{
				VentaID:         v.ID,
				NumeroTicket:    v.NumeroTicket,
				ItemID:          itemPersistido.ID,
				ItemAjustadoID:  itemPersistido.ItemAjustadoID,
				Tipo:            string(p.Tipo),
				Modo:            string(p.Modo),
				Valor:           p.Valor,
				ImporteCentavos: itemPersistido.ImporteCentavos,
				Descripcion:     itemPersistido.Descripcion,
				PorPermiso:      aut.porPermiso,
			},
		}); err != nil {
			return err
		}

		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		salida = *v
		return nil
	})
	if err != nil {
		return dominio.Venta{}, err
	}
	return salida, nil
}

// AgregarSenaOEnvase agrega una línea SENA o ENVASE al ticket EnCurso,
// creándolo si no existía (RF-35).
func (s *Servicio) AgregarSenaOEnvase(ctx context.Context, p dominio.PedidoSenaEnvase) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}
	var salida dominio.Venta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		turnoID, err := s.turno.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		v, err := s.obtenerOCrearEnCurso(ctx, tx, turnoID, disp.ID)
		if err != nil {
			return err
		}
		item, err := v.AgregarSenaOEnvase(p, s.ahora())
		if err != nil {
			return err
		}
		if err := s.guardarItemYActualizarVenta(ctx, tx, v, item, false); err != nil {
			return err
		}
		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		salida = *v
		return nil
	})
	if err != nil {
		return dominio.Venta{}, err
	}
	return salida, nil
}
