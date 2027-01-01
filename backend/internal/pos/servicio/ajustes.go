package servicio

import (
	"context"
	"pos/backend/internal/shared/operador"
	"slices"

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
	// Vale es ValeMano o ValeMonto cuando compiten el descuento a mano al total y el de monto; "" si no.
	// DescuentoMontoCentavos es el de monto en juego (negativo): el que queda, o el que se pierde.
	Vale                   string
	DescuentoMontoCentavos dinero.Centavos
	// HayMonto dice si hay una oferta por monto vigente o si alguna venta ya compitió por una; en un local que nunca
	// la usó, la respuesta no trae los dos campos de arriba.
	HayMonto bool
}

// Quién gana entre el descuento a mano al total y el de monto.
const (
	ValeMano  = "MANO"
	ValeMonto = "MONTO"
)

// ofertasParaAjuste lee las ofertas del ticket, que un recargo o descuento a mano necesita si hay una por monto, y le
// suma a v los descuentos anulados; quitar los vuelve a sacar.
func (s *Servicio) ofertasParaAjuste(ctx context.Context, q db.Ejecutor, v *dominio.Venta) ([]dominio.OfertaTicket, func(), error) {
	ofertas, err := s.ofertasDelTicket(ctx, q, v)
	if err != nil {
		return nil, nil, err
	}
	quitar, err := s.conAnulados(ctx, q, v)
	return ofertas, quitar, err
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
		ofertas, quitar, err := s.ofertasParaAjuste(ctx, q, v)
		if err != nil {
			return err
		}
		defer quitar()
		copia := *v
		copia.Items = append([]dominio.ItemVenta(nil), v.Items...)
		item, err := copia.AgregarAjuste(dominio.PedidoAjuste{
			Tipo: p.Tipo, Modo: p.Modo, ItemID: copiarInt64Ptr(p.ItemID), Valor: p.Valor,
		}, s.ahora(), ofertas...)
		if err != nil {
			return err
		}
		out = PreviaAjuste{
			TotalActualCentavos: v.TotalFinalCentavos,
			AjusteCentavos:      item.ImporteCentavos,
			TotalNuevoCentavos:  copia.TotalFinalCentavos,
			OfertaBajoMargen:    []string{},
			HayMonto:            slices.ContainsFunc(ofertas, func(o dominio.OfertaTicket) bool { return o.Tipo == dominio.OfertaMonto }),
		}
		if !out.HayMonto {
			if out.HayMonto, err = s.repo.HuboDescuentoPorMonto(ctx, q); err != nil {
				return err
			}
		}
		// «Vale» dice quién gana entre el descuento a mano al total y el de monto (CP-137). Uno en pausa no suma, pero
		// AjusteCentavos trae igual lo que se pidió.
		antes, despues := v.DescuentoMonto(), copia.DescuentoMonto()
		switch {
		case item.EnPausa:
			out.AjusteCentavos, out.Vale = item.PrecioUnitarioCentavos, ValeMonto
			if despues != nil {
				out.DescuentoMontoCentavos = despues.ImporteCentavos
			}
		case p.Tipo == dominio.AjusteDescuento && p.ItemID == nil && antes != nil && despues == nil:
			out.Vale, out.DescuentoMontoCentavos = ValeMano, antes.ImporteCentavos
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
			ofertas, quitar, err := s.ofertasParaAjuste(ctx, q, v)
			if err != nil {
				return err
			}
			defer quitar()
			copia := *v
			copia.Items = append([]dominio.ItemVenta(nil), v.Items...)
			_, err = copia.AgregarAjuste(reqDom, s.ahora(), ofertas...)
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

		ofertas, quitar, err := s.ofertasParaAjuste(ctx, tx, v)
		if err != nil {
			return err
		}
		foto := fotoItems(v)
		if _, err := v.AgregarAjuste(reqDom, s.ahora(), ofertas...); err != nil {
			return err
		}
		// La primera nueva es el ajuste a mano; atrás van las que haya puesto el descuento por monto.
		nuevas, err := s.guardarCambios(ctx, tx, v, foto)
		if err != nil {
			return err
		}
		quitar()

		accion := AccionRecargoManual
		if p.Tipo == dominio.AjusteDescuento {
			accion = AccionDescuentoManual
		}
		entID := v.ID
		itemPersistido := v.Items[slices.IndexFunc(v.Items, func(it dominio.ItemVenta) bool { return it.ID == nuevas[0] })]
		v.UltimoItemID = &nuevas[0]
		// En pausa queda en $0: se audita lo que se pidió.
		importe := itemPersistido.ImporteCentavos
		if itemPersistido.EnPausa {
			importe = itemPersistido.PrecioUnitarioCentavos
		}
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
				ImporteCentavos: importe,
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
