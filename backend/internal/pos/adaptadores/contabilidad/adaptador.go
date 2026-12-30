// Package contabilidad conecta pos/servicio.VerificadorTurno con
// contabilidad/servicio.Servicio sin acoplar pos/dominio ni pos/servicio a
// contabilidad (RNF-07, RNF-08, ADR 0011).
package contabilidad

import (
	"context"
	"errors"

	contdominio "pos/backend/internal/contabilidad/dominio"
	contservicio "pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

// Adaptador implementa pos/servicio.VerificadorTurno y pos/servicio.Clientes
// sobre *contservicio.Servicio.
type Adaptador struct {
	svc *contservicio.Servicio
}

var (
	_ servicio.VerificadorTurno        = (*Adaptador)(nil)
	_ servicio.Clientes                = (*Adaptador)(nil)
	_ servicio.RegistradorCobros       = (*Adaptador)(nil)
	_ servicio.RegistradorDevoluciones = (*Adaptador)(nil)
)

// Nuevo arma el adaptador de contabilidad para pos.
func Nuevo(svc *contservicio.Servicio) *Adaptador {
	return &Adaptador{svc: svc}
}

func traducirError(err error) error {
	switch {
	case errors.Is(err, contdominio.ErrSinTurno):
		return dominio.ErrSinTurno
	case errors.Is(err, contdominio.ErrClienteNoExiste):
		return dominio.ErrClienteNoExiste
	case errors.Is(err, contdominio.ErrClienteInactivo):
		return dominio.ErrClienteInactivo
	case errors.Is(err, contdominio.ErrFiadoDeshabilitado):
		return dominio.ErrFiadoDeshabilitado
	case errors.Is(err, contdominio.ErrFaltaDueno):
		return dominio.ErrFaltaDueno
	case errors.Is(err, contdominio.ErrAutorizacionRequerida):
		return dominio.ErrPINRequerido
	case errors.Is(err, contdominio.ErrCuponRepetido):
		if c, ok := errors.AsType[*contdominio.CuponRepetido](err); ok {
			return &dominio.CuponRepetido{VentaNumeroTicket: c.VentaNumeroTicket}
		}
		return dominio.ErrCuponRepetido
	}
	if e, ok := errors.AsType[*contdominio.Error](err); ok {
		return &dominio.Error{Codigo: e.Codigo, Mensaje: e.Mensaje}
	}
	return err
}

// ExigirTurnoAbierto delega en contabilidad y traduce ErrSinTurno al dominio de pos.
func (a *Adaptador) ExigirTurnoAbierto(ctx context.Context, q db.Ejecutor) (int64, error) {
	id, err := a.svc.ExigirTurnoAbierto(ctx, q)
	if err != nil {
		return 0, traducirError(err)
	}
	return id, nil
}

// MasUsadosDeTurno devuelve los Más usados fijados al abrir el turno dentro del ejecutor externo.
func (a *Adaptador) MasUsadosDeTurno(ctx context.Context, q db.Ejecutor, turnoID int64) ([]servicio.MasUsadoTurno, error) {
	lista, err := a.svc.MasUsadosDeTurno(ctx, q, turnoID)
	if err != nil {
		return nil, traducirError(err)
	}
	out := make([]servicio.MasUsadoTurno, 0, len(lista))
	for _, p := range lista {
		out = append(out, servicio.MasUsadoTurno{
			Posicion:   p.Posicion,
			ProductoID: p.ProductoID,
			Activo:     p.Activo,
		})
	}
	return out, nil
}

// MasUsadosPrevistos devuelve la lista que tendría el turno si se abriera ahora (caja sin turno).
func (a *Adaptador) MasUsadosPrevistos(ctx context.Context, q db.Ejecutor) ([]servicio.MasUsadoTurno, error) {
	lista, err := a.svc.MasUsadosPrevistos(ctx, q)
	if err != nil {
		return nil, traducirError(err)
	}
	out := make([]servicio.MasUsadoTurno, 0, len(lista))
	for _, p := range lista {
		out = append(out, servicio.MasUsadoTurno{Posicion: p.Posicion, ProductoID: p.ProductoID, Activo: p.Activo})
	}
	return out, nil
}

// ObtenerCliente delega en contabilidad y traduce errores al dominio de pos.
func (a *Adaptador) ObtenerCliente(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.ClienteVenta, bool, error) {
	cli, activo, err := a.svc.ResumenClienteEn(ctx, q, clienteID)
	if err != nil {
		return dominio.ClienteVenta{}, false, traducirError(err)
	}
	telefono := cli.Telefono
	if d, ok := sesion.DispositivoDe(ctx); ok && d.Tipo == sesion.TipoPWA {
		telefono = nil // a un celular no le va: la pantalla no lo usa (T-AND1-02)
	}
	return dominio.ClienteVenta{
		ID:             cli.ID,
		Nombre:         cli.Nombre,
		Telefono:       telefono,
		LimiteCentavos: cli.LimiteCentavos,
		SaldoCentavos:  cli.SaldoCentavos,
		EstadoDeuda:    string(cli.EstadoDeuda),
	}, activo, nil
}

// RegistrarCobroVenta delega en contabilidad el registro atómico de pagos y
// cargo CC dentro de la transacción de venta de pos.
func (a *Adaptador) RegistrarCobroVenta(ctx context.Context, tx db.Ejecutor, pedido servicio.RegistroCobroVenta) ([]servicio.PagoRegistrado, error) {
	tramos := make([]contdominio.TramoPagoVenta, 0, len(pedido.Tramos))
	for _, tr := range pedido.Tramos {
		esDigital := tr.Medio == dominio.MedioTransferencia || tr.Medio == dominio.MedioQR || tr.Medio == dominio.MedioTarjeta
		tramos = append(tramos, contdominio.TramoPagoVenta{
			Medio:                    string(tr.Medio),
			MontoCentavos:            tr.MontoCentavos,
			EfectivoRecibidoCentavos: tr.EfectivoRecibidoCentavos,
			CuentaCobroID:            tr.CuentaCobroID,
			AprobadoManual:           esDigital,
			MarcaTarjeta:             tr.MarcaTarjeta,
			Ultimos4:                 tr.Ultimos4,
			Cuotas:                   tr.Cuotas,
			Lote:                     tr.Lote,
			Cupon:                    tr.Cupon,
		})
	}
	for _, in := range pedido.Integrados {
		if in.Tramo < 0 || in.Tramo >= len(tramos) {
			continue
		}
		intentoID, idExterno := in.IntentoID, in.IDExterno
		tramos[in.Tramo].AprobadoManual = false
		tramos[in.Tramo].IntentoCobroID, tramos[in.Tramo].IDExterno = &intentoID, &idExterno
		tramos[in.Tramo].ComisionRealCentavos = in.ComisionReal
	}
	res, err := a.svc.RegistrarCobroVentaEnTx(ctx, tx, contdominio.PedidoCobroVentaTx{
		VentaID:            pedido.VentaID,
		TurnoID:            pedido.TurnoID,
		UsuarioID:          pedido.UsuarioID,
		ClienteID:          pedido.ClienteID,
		TotalFinalCentavos: pedido.TotalFinalCentavos,
		Tramos:             tramos,
		AutorizadoPor:      pedido.AutorizadoPor,
		FacturarManual:     pedido.FacturarManual,
		VendidaEn:          pedido.VendidaEn,
	})
	if err != nil {
		return nil, traducirError(err)
	}
	out := make([]servicio.PagoRegistrado, 0, len(res.Pagos))
	for _, p := range res.Pagos {
		var ventaID int64
		if p.VentaID != nil {
			ventaID = *p.VentaID
		}
		out = append(out, servicio.PagoRegistrado{
			ID:             p.ID,
			VentaID:        ventaID,
			TurnoID:        p.TurnoID,
			CuentaCobroID:  p.CuentaCobroID,
			Medio:          dominio.MedioPago(p.Medio),
			MontoCentavos:  p.MontoCentavos,
			VueltoCentavos: p.VueltoCentavos,
			Estado:         p.Estado,
			AutorizadoPor:  p.AutorizadoPor,
			MarcaTarjeta:   p.MarcaTarjeta,
			Ultimos4:       p.Ultimos4,
			Cuotas:         p.Cuotas,
			Lote:           p.Lote,
			Cupon:          p.Cupon,
			CreatedAt:      p.CreatedAt,
		})
	}
	return out, nil
}

// SaldoHastaVenta delega en contabilidad el saldo del cliente hasta el cargo
// de esa venta (ticket del fiado, 11.1).
func (a *Adaptador) SaldoHastaVenta(ctx context.Context, q db.Ejecutor, clienteID, ventaID int64) (dinero.Centavos, bool, error) {
	saldo, ok, err := a.svc.SaldoHastaVentaEn(ctx, q, clienteID, ventaID)
	if err != nil {
		return 0, false, traducirError(err)
	}
	return saldo, ok, nil
}

// RegistrarDevolucion delega en contabilidad el registro atómico de pagos negativos
// y ajustes CC dentro de la transacción de devolución de pos.
func (a *Adaptador) RegistrarDevolucion(ctx context.Context, tx db.Ejecutor, pedido servicio.RegistroDevolucion) error {
	tramos := make([]contdominio.TramoDevolucion, 0, len(pedido.Tramos))
	for _, tr := range pedido.Tramos {
		tramos = append(tramos, contdominio.TramoDevolucion{
			Medio:          string(tr.Medio),
			MontoCentavos:  tr.MontoCentavos,
			ComprobanteID:  tr.ComprobanteID,
			SinNotaCredito: tr.SinNotaCredito,
		})
	}
	if err := a.svc.RegistrarDevolucionEnTx(ctx, tx, contdominio.PedidoDevolucionTx{
		DevolucionID:  pedido.DevolucionID,
		VentaID:       pedido.VentaID,
		UsuarioID:     pedido.UsuarioID,
		ClienteID:     pedido.ClienteID,
		AutorizadoPor: pedido.AutorizadoPor,
		Motivo:        pedido.Motivo,
		Tramos:        tramos,
	}); err != nil {
		return traducirError(err)
	}
	return nil
}

// DisponiblePorMedioDeVenta delega en contabilidad el cálculo de remanente devolvible por medio.
func (a *Adaptador) DisponiblePorMedioDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) (map[dominio.MedioPago]dinero.Centavos, error) {
	crudo, err := a.svc.DisponiblePorMedioDeVentaEn(ctx, q, ventaID)
	if err != nil {
		return nil, traducirError(err)
	}
	out := make(map[dominio.MedioPago]dinero.Centavos, len(crudo))
	for m, c := range crudo {
		out[dominio.MedioPago(m)] = c
	}
	return out, nil
}

// ListarPagosDeVenta delega en contabilidad la lectura de pagos de una venta.
func (a *Adaptador) ListarPagosDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]servicio.PagoRegistrado, error) {
	pagos, err := a.svc.ListarPagosDeVentaEn(ctx, q, ventaID)
	if err != nil {
		return nil, traducirError(err)
	}
	out := make([]servicio.PagoRegistrado, 0, len(pagos))
	for _, p := range pagos {
		var ventaID int64
		if p.VentaID != nil {
			ventaID = *p.VentaID
		}
		out = append(out, servicio.PagoRegistrado{
			ID:             p.ID,
			VentaID:        ventaID,
			TurnoID:        p.TurnoID,
			CuentaCobroID:  p.CuentaCobroID,
			Medio:          dominio.MedioPago(p.Medio),
			MontoCentavos:  p.MontoCentavos,
			VueltoCentavos: p.VueltoCentavos,
			Estado:         p.Estado,
			AutorizadoPor:  p.AutorizadoPor,
			MarcaTarjeta:   p.MarcaTarjeta,
			Ultimos4:       p.Ultimos4,
			Cuotas:         p.Cuotas,
			Lote:           p.Lote,
			Cupon:          p.Cupon,
			CreatedAt:      p.CreatedAt,
		})
	}
	return out, nil
}
