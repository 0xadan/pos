package servicio

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
)

// Salir de un cobro mixto devolviendo lo ya cobrado (RF-06, RF-33, RN-21, ADR 0094). Solo lo integrado
// tiene plata cobrada antes de confirmar la venta: el efectivo, el fiado y los medios a mano se registran al
// final. QR y Point se devuelven por la API de órdenes; una transferencia queda para devolver a mano. La venta
// vuelve a EnCurso en la misma transacción que anota las devoluciones; la llamada a Mercado Pago va después.

// Auditoría de las devoluciones de partes (RN-21).
const (
	AccionPartesDevueltas    = "PARTES_COBRO_DEVUELTAS"
	AccionParteDevueltaAMano = "PARTE_COBRO_DEVUELTA_A_MANO"
	AccionParteNoSalio       = "PARTE_COBRO_DEVOLUCION_NO_SALIO"
)

// Estados y modos de una devolución de parte.
const (
	DevolucionPendiente  = "PENDIENTE" // pedida por API sin confirmación
	DevolucionDevuelta   = "DEVUELTA"
	DevolucionAMano      = "A_MANO" // hay que devolver la plata a mano
	DevolucionHechaAMano = "HECHA_A_MANO"

	devolucionPorAPI  = "API"
	devolucionManual  = "MANUAL"
	entidadDevolTramo = "devolucion_tramo"
)

// DevolucionTramo es la devolución de una parte ya cobrada.
type DevolucionTramo struct {
	ID                int64
	VentaID           int64
	VentaNumeroTicket int64
	IntentoID         int64
	TurnoID           int64
	DispositivoID     int64
	UsuarioID         int64
	AutorizadoPor     int64
	CuentaCobroID     int64
	CuentaNombre      string
	Medio             string
	MontoCentavos     dinero.Centavos
	Modo              string
	Estado            string
	Clave             string
	CreadaEn          time.Time
}

var (
	errParteFacturada = &dominio.Error{Codigo: "parte_facturada", Mensaje: "Esa transferencia ya tiene factura. Hacé la nota de crédito antes de devolverla."}
	errSinPartes      = &dominio.Error{Codigo: "sin_partes", Mensaje: "No hay nada cobrado para devolver."}
	errDevolucionYa   = &dominio.Error{Codigo: "devolucion_resuelta", Mensaje: "Esa devolución ya está resuelta."}
	errNoEsAMano      = &dominio.Error{Codigo: "devolucion_en_curso", Mensaje: "Todavía no sabemos si Mercado Pago la devolvió. Reintentá primero."}
)

type detalleParteDevuelta struct {
	Medio         string          `json:"medio"`
	CuentaCobroID int64           `json:"cuenta_cobro_id"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	Modo          string          `json:"modo"`
}

type detallePartesDevueltas struct {
	VentaID      int64                  `json:"venta_id"`
	NumeroTicket int64                  `json:"numero_ticket"`
	Partes       []detalleParteDevuelta `json:"partes"`
}

// DevolverPartesYSalir devuelve las partes ya cobradas de la venta que espera el resto y la deja EnCurso, con
// PIN del Dueño. Repetirlo sobre la misma venta no devuelve de nuevo: reintenta solo lo que quedó en duda.
func (s *Servicio) DevolverPartesYSalir(ctx context.Context, ventaID int64, pin registro.Secreto) ([]DevolucionTramo, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return nil, err
	}
	if s.qr == nil || ventaID <= 0 {
		return nil, errSinPartes
	}
	var previas []DevolucionTramo
	var usuarioID int64
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if previas, err = s.repo.DevolucionesTramoDeVenta(ctx, q, ventaID); err != nil {
			return err
		}
		v, err := s.repo.LeerEsperandoPago(ctx, q, disp.ID)
		if err != nil {
			return err
		}
		if v != nil && v.ID == ventaID {
			previas, usuarioID = nil, operador.ID(ctx, v.UsuarioID)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if usuarioID == 0 { // ya no espera: o se repite el pedido o no había nada
		if len(previas) == 0 || previas[0].DispositivoID != disp.ID {
			return nil, errSinPartes
		}
		return s.completarDevoluciones(ctx, ventaID)
	}
	dueno, err := s.autorizarDueno(ctx, "devolver_partes", usuarioID, disp.ID, pin, dominio.ErrPINRequerido)
	if err != nil {
		return nil, err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return s.anotarDevoluciones(ctx, tx, disp.ID, ventaID, dueno)
	})
	if errors.Is(err, errSinPartes) { // doble toque: el otro pedido ya las anotó
		l, errL := s.repo.DevolucionesTramoDeVenta(ctx, s.base.Lector(), ventaID)
		if errL == nil && len(l) > 0 && l[0].DispositivoID == disp.ID {
			return s.completarDevoluciones(ctx, ventaID)
		}
	}
	if err != nil {
		return nil, err
	}
	return s.completarDevoluciones(ctx, ventaID)
}

func (s *Servicio) anotarDevoluciones(ctx context.Context, tx db.Ejecutor, dispositivoID, ventaID, dueno int64) error {
	turnoID, err := s.turno.ExigirTurnoAbierto(ctx, tx)
	if err != nil {
		return err
	}
	v, err := s.repo.LeerEsperandoPago(ctx, tx, dispositivoID)
	if err != nil {
		return err
	}
	if v == nil || v.ID != ventaID {
		return errSinPartes
	}
	intentos, err := s.intentosDe(ctx, tx, v.ID)
	if err != nil {
		return err
	}
	if hayAbierto(intentos) {
		return dominio.ErrCobroEnCurso
	}
	if !hayAprobado(intentos) {
		return errSinPartes
	}
	usuario, ahora := operador.ID(ctx, v.UsuarioID), s.ahora()
	detalle := detallePartesDevueltas{VentaID: v.ID, NumeroTicket: v.NumeroTicket}
	var recargos []dinero.Centavos
	for _, i := range intentos {
		if i.Estado != intentoAprobado {
			continue
		}
		// La plata no puede volver dejando viva una factura (ADR 0044). Un pedido de factura todavía en cola no
		// la va a emitir: el worker omite lo que ya cerró un intento.
		facturada, err := s.repo.IntentoConFacturaVigente(ctx, tx, i.ID)
		if err != nil {
			return err
		}
		if facturada {
			return errParteFacturada
		}
		clave, err := s.qr.ClaveDevolucion(ctx, i.ID)
		if err != nil {
			return err
		}
		d := DevolucionTramo{VentaID: v.ID, IntentoID: i.ID, TurnoID: turnoID, DispositivoID: dispositivoID,
			UsuarioID: usuario, AutorizadoPor: dueno, CuentaCobroID: i.CuentaCobroID, Medio: string(medioDe(i)),
			MontoCentavos: i.MontoCentavos, Modo: devolucionPorAPI, Estado: DevolucionPendiente, Clave: clave, CreadaEn: ahora}
		r := respuestaDe(i)
		if esTransferencia(i) || r.PasadoManual || i.OrdenID == "" {
			d.Modo, d.Estado = devolucionManual, DevolucionAMano
		}
		if esPoint(i) && r.RecargoCentavos > 0 {
			recargos = append(recargos, r.RecargoCentavos)
		}
		if r.CuotasDistintas { // el recargo se devuelve: el aviso ya no vale (la auditoría queda)
			if err := s.qr.MarcarAvisoVisto(ctx, tx, i.ID); err != nil {
				return err
			}
		}
		if err := s.repo.InsertarDevolucionTramo(ctx, tx, d); err != nil {
			return err
		}
		detalle.Partes = append(detalle.Partes, detalleParteDevuelta{Medio: d.Medio, CuentaCobroID: d.CuentaCobroID,
			MontoCentavos: d.MontoCentavos, Modo: d.Modo})
	}
	if v.Estado, err = v.Estado.Aplicar(dominio.EvPagoFallido); err != nil {
		return err
	}
	if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEsperandoPago); err != nil {
		return err
	}
	if err := s.quitarRecargos(ctx, tx, v, recargos); err != nil {
		return err
	}
	_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID:     usuario,
		AutorizadoPor: &dueno,
		DispositivoID: dispositivoID,
		Accion:        AccionPartesDevueltas,
		Entidad:       entidadVenta,
		EntidadID:     &v.ID,
		Detalle:       detalle,
	})
	return err
}

// quitarRecargos anula las líneas de recargo por cuotas de las partes con Point que se devuelven: el ticket
// vuelve a su total sin esa tarjeta.
func (s *Servicio) quitarRecargos(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, recargos []dinero.Centavos) error {
	for _, recargo := range recargos {
		for _, it := range v.Items {
			if it.Tipo != dominio.ItemAjuste || it.CantidadMilesimas <= 0 || it.ImporteCentavos != recargo ||
				!strings.HasPrefix(it.Descripcion, "Recargo tarjeta") {
				continue
			}
			anulado, err := v.SuprimirItem(it.ID)
			if err != nil {
				return err
			}
			if err := s.repo.ActualizarCantidadItem(ctx, tx, anulado); err != nil {
				return err
			}
			if err := s.repo.ActualizarTotalesVenta(ctx, tx, *v); err != nil {
				return err
			}
			break
		}
	}
	return nil
}

// completarDevoluciones pide por API las que siguen PENDIENTE y devuelve cómo quedaron todas.
func (s *Servicio) completarDevoluciones(ctx context.Context, ventaID int64) ([]DevolucionTramo, error) {
	ctx = context.WithoutCancel(ctx)
	lista, err := s.repo.DevolucionesTramoDeVenta(ctx, s.base.Lector(), ventaID)
	if err != nil {
		return nil, err
	}
	for k := range lista {
		if err := s.completarDevolucion(ctx, &lista[k]); err != nil {
			return nil, err
		}
	}
	return lista, nil
}

// bloquearDevolucion serializa lo que se hace con la devolución de un intento.
func (s *Servicio) bloquearDevolucion(intentoID int64) (soltar func()) {
	v, _ := s.devolucionesEnCurso.LoadOrStore(intentoID, &sync.Mutex{})
	m := v.(*sync.Mutex)
	m.Lock()
	return m.Unlock
}

// completarDevolucion consulta y pide la devolución de una PENDIENTE. Un corte la deja PENDIENTE: no es un
// error del pedido. d queda como está en la base.
func (s *Servicio) completarDevolucion(ctx context.Context, d *DevolucionTramo) error {
	if d.Estado != DevolucionPendiente {
		return nil
	}
	defer s.bloquearDevolucion(d.IntentoID)()
	actual, err := s.devolucionTramo(ctx, s.base.Lector(), d.ID)
	if err != nil {
		return err
	}
	*d = actual
	if d.Estado != DevolucionPendiente {
		return nil
	}
	devuelta, aMano, err := s.qr.ReembolsarIntento(ctx, d.IntentoID)
	switch {
	case devuelta:
		return s.resolverPendiente(ctx, d, DevolucionDevuelta)
	case aMano:
		return s.resolverPendiente(ctx, d, DevolucionAMano)
	}
	slog.WarnContext(ctx, "devolución de parte sin confirmar; se consulta de nuevo al reintentar",
		"devolucion_id", d.ID, "error", err)
	return nil
}

// resolverPendiente saca una devolución de PENDIENTE; si ya no estaba, d queda con lo que dice la base.
func (s *Servicio) resolverPendiente(ctx context.Context, d *DevolucionTramo, hacia string) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		cambio, err := s.repo.CambiarDevolucionTramo(ctx, tx, d.ID, DevolucionPendiente, hacia, s.ahora())
		if err != nil {
			return err
		}
		if !cambio {
			*d, err = s.devolucionTramo(ctx, tx, d.ID)
			return err
		}
		d.Estado = hacia
		return nil
	})
}

// ParteDevolucionNoSalio es la salida de una PENDIENTE que no se puede resolver por API (token revocado, cuenta
// desconectada): el Dueño confirma en Mercado Pago que no salió y queda para devolver a mano, con PIN y
// auditoría. Si la consulta todavía funciona y dice que sí salió, queda DEVUELTA.
func (s *Servicio) ParteDevolucionNoSalio(ctx context.Context, id int64, pin registro.Secreto) (DevolucionTramo, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return DevolucionTramo{}, err
	}
	d, err := s.devolucionTramo(ctx, s.base.Lector(), id)
	if err != nil {
		return d, err
	}
	usuario := operador.ID(ctx, d.UsuarioID)
	dueno, err := s.autorizarDueno(ctx, "devolver_partes", usuario, disp.ID, pin, dominio.ErrPINRequerido)
	if err != nil {
		return DevolucionTramo{}, err
	}
	ctx = context.WithoutCancel(ctx)
	defer s.bloquearDevolucion(d.IntentoID)()
	if d, err = s.devolucionTramo(ctx, s.base.Lector(), id); err != nil {
		return d, err
	}
	switch d.Estado {
	case DevolucionDevuelta:
		return d, errDevolucionYa
	case DevolucionAMano, DevolucionHechaAMano:
		return d, nil
	}
	if s.qr != nil {
		if devuelta, err := s.qr.ReembolsoHecho(ctx, d.IntentoID); err == nil && devuelta {
			err = s.resolverPendiente(ctx, &d, DevolucionDevuelta)
			return d, err
		}
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		cambio, err := s.repo.CambiarDevolucionTramo(ctx, tx, d.ID, DevolucionPendiente, DevolucionAMano, s.ahora())
		if err != nil || !cambio {
			return err
		}
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     usuario,
			AutorizadoPor: &dueno,
			DispositivoID: disp.ID,
			Accion:        AccionParteNoSalio,
			Entidad:       entidadDevolTramo,
			EntidadID:     &d.ID,
			Detalle: detalleParteDevuelta{Medio: d.Medio, CuentaCobroID: d.CuentaCobroID,
				MontoCentavos: d.MontoCentavos, Modo: d.Modo},
		})
		return err
	})
	if err != nil {
		return DevolucionTramo{}, err
	}
	return s.devolucionTramo(ctx, s.base.Lector(), id)
}

// DevolucionesPendientes son las partes que todavía no volvieron al cliente, para el aviso de la caja.
func (s *Servicio) DevolucionesPendientes(ctx context.Context) ([]DevolucionTramo, error) {
	return s.repo.DevolucionesTramoSinResolver(ctx, s.base.Lector())
}

func (s *Servicio) devolucionTramo(ctx context.Context, q db.Ejecutor, id int64) (DevolucionTramo, error) {
	d, ok, err := s.repo.LeerDevolucionTramo(ctx, q, id)
	if err == nil && !ok {
		err = dominio.ErrNoExiste
	}
	return d, err
}

// ReintentarDevolucionParte vuelve a consultar y, si hace falta, a pedir una devolución en duda.
func (s *Servicio) ReintentarDevolucionParte(ctx context.Context, id int64) (DevolucionTramo, error) {
	d, err := s.devolucionTramo(ctx, s.base.Lector(), id)
	if err != nil {
		return d, err
	}
	if d.Estado != DevolucionPendiente {
		return d, nil
	}
	err = s.completarDevolucion(context.WithoutCancel(ctx), &d)
	return d, err
}

// MarcarParteDevueltaAMano anota que la plata de una parte A_MANO ya se le devolvió al cliente. Repetirlo no
// cambia nada.
func (s *Servicio) MarcarParteDevueltaAMano(ctx context.Context, id int64) (DevolucionTramo, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return DevolucionTramo{}, err
	}
	var d DevolucionTramo
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if d, err = s.devolucionTramo(ctx, tx, id); err != nil {
			return err
		}
		switch d.Estado {
		case DevolucionHechaAMano:
			return nil
		case DevolucionPendiente:
			return errNoEsAMano
		case DevolucionDevuelta:
			return errDevolucionYa
		}
		if _, err := s.repo.CambiarDevolucionTramo(ctx, tx, d.ID, DevolucionAMano, DevolucionHechaAMano, s.ahora()); err != nil {
			return err
		}
		d.Estado = DevolucionHechaAMano
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operador.ID(ctx, d.UsuarioID),
			DispositivoID: disp.ID,
			Accion:        AccionParteDevueltaAMano,
			Entidad:       entidadDevolTramo,
			EntidadID:     &d.ID,
			Detalle: detalleParteDevuelta{Medio: d.Medio, CuentaCobroID: d.CuentaCobroID,
				MontoCentavos: d.MontoCentavos, Modo: d.Modo},
		})
		return err
	})
	return d, err
}
