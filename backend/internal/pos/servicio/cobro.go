package servicio

import (
	"context"
	"errors"
	"strings"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

const entidadVenta = "venta"

// CobrarPedido contiene los tramos de pago, intención de impresión y PIN opcional.
type CobrarPedido struct {
	Tramos   []dominio.TramoCobro
	Imprimir *bool
	PIN      registro.Secreto
}

// ResultadoCobro devuelve la venta confirmada, pagos creados, vuelto y decisión de impresión.
type ResultadoCobro struct {
	Venta                    dominio.Venta
	Pagos                    []PagoRegistrado
	EfectivoRecibidoCentavos dinero.Centavos
	VueltoCentavos           dinero.Centavos
	Imprimir                 bool
}

// payloadVentaConfirmada es VentaConfirmada. ConfirmadaEn (UTC, = fecha_hora
// de la venta) es nil en los eventos viejos (T-PC1-16): el repartidor no
// publica derivados sin ella.
type payloadVentaConfirmada struct {
	VentaID        int64      `json:"venta_id"`
	NumeroTicket   int64      `json:"numero_ticket"`
	TurnoID        int64      `json:"turno_id"`
	DispositivoID  int64      `json:"dispositivo_id"`
	Imprimir       bool       `json:"imprimir"`
	AbrirCajon     bool       `json:"abrir_cajon"`
	FacturarManual bool       `json:"facturar_manual"`
	ConfirmadaEn   *time.Time `json:"confirmada_en"`
}

type detalleFiadoSobreLimite struct {
	VentaID               int64           `json:"venta_id"`
	NumeroTicket          int64           `json:"numero_ticket"`
	ClienteID             *int64          `json:"cliente_id"`
	MontoFiadoCentavos    dinero.Centavos `json:"monto_fiado_centavos"`
	SaldoAnteriorCentavos dinero.Centavos `json:"saldo_anterior_centavos"`
	LimiteCentavos        dinero.Centavos `json:"limite_centavos"`
}

type detalleTicketCancelado struct {
	VentaID            int64           `json:"venta_id"`
	NumeroTicket       int64           `json:"numero_ticket"`
	Motivo             string          `json:"motivo"`
	TotalFinalCentavos dinero.Centavos `json:"total_final_centavos"`
}

func copiarInt64Ptr(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func mismoInt64Ptr(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

// CobrarTicket confirma la venta EnCurso del dispositivo en efectivo, fiado o
// mixto dentro de una única transacción SQLite (venta + pagos + cargo CC +
// auditoría + outbox VentaConfirmada), verificando PIN fuera de la transacción
// para evitar deadlock sobre la única conexión de escritura (RF-06, RF-21,
// RF-40, RF-47, RF-71, RN-21, RNF-08, CP-04, CP-29, CP-31, CP-34, CP-43).
func (s *Servicio) CobrarTicket(ctx context.Context, p CobrarPedido) (ResultadoCobro, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoCobro{}, err
	}

	var (
		preID         int64
		preBruto      dinero.Centavos
		preAjustes    dinero.Centavos
		preTotal      dinero.Centavos
		preClienteID  *int64
		preCantItems  int
		operadorID    int64
		superaLimite  bool
		clienteActivo bool
	)

	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, q); err != nil {
			return err
		}
		v, err := s.repo.LeerEnCurso(ctx, q, disp.ID)
		if err != nil {
			return err
		}
		if v == nil || !v.TieneItemsActivos() {
			return dominio.ErrTicketVacioCobro
		}
		if v.ClienteID != nil && s.clientes != nil {
			cli, activo, err := s.clientes.ObtenerCliente(ctx, q, *v.ClienteID)
			if err != nil {
				return err
			}
			v.Cliente = &cli
			clienteActivo = activo
		}
		resPre, err := dominio.ValidarCobro(v, p.Tramos, s.fiadoEnabled)
		if err != nil {
			return err
		}
		if resPre.IncluyeFiado && !clienteActivo {
			return dominio.ErrClienteInactivo
		}

		preID = v.ID
		preBruto = v.TotalBrutoCentavos
		preAjustes = v.AjustesCentavos
		preTotal = v.TotalFinalCentavos
		preClienteID = copiarInt64Ptr(v.ClienteID)
		preCantItems = len(v.Items)
		operadorID = v.UsuarioID
		superaLimite = resPre.SuperaLimiteFiado
		return nil
	})
	if err != nil {
		return ResultadoCobro{}, err
	}

	var autorizadoPor *int64
	if superaLimite {
		if strings.TrimSpace(string(p.PIN)) == "" {
			return ResultadoCobro{}, dominio.ErrPINRequerido
		}
		if s.pin == nil {
			return ResultadoCobro{}, dominio.ErrFaltaDueno
		}
		duenoID, err := s.pin.VerificarDueno(ctx, AccionFiadoSobreLimite, operadorID, disp.ID, p.PIN)
		if err != nil {
			return ResultadoCobro{}, err
		}
		autorizadoPor = &duenoID
	}

	var salida ResultadoCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if s.cobros == nil {
			return errors.New("pos: registrador de cobros sin configurar")
		}
		if s.outbox == nil {
			return errors.New("pos: publicador de outbox sin configurar")
		}

		turnoID, err := s.turno.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		v, err := s.repo.LeerEnCurso(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if v == nil || v.ID != preID || v.TotalBrutoCentavos != preBruto ||
			v.AjustesCentavos != preAjustes || v.TotalFinalCentavos != preTotal ||
			len(v.Items) != preCantItems || !mismoInt64Ptr(v.ClienteID, preClienteID) {
			return dominio.ErrTicketModificado
		}

		var activoTx bool
		var saldoAnterior, limiteCliente dinero.Centavos
		if v.ClienteID != nil && s.clientes != nil {
			cli, activo, err := s.clientes.ObtenerCliente(ctx, tx, *v.ClienteID)
			if err != nil {
				return err
			}
			v.Cliente = &cli
			activoTx = activo
			saldoAnterior = cli.SaldoCentavos
			limiteCliente = cli.LimiteCentavos
		}

		res, err := dominio.ValidarCobro(v, p.Tramos, s.fiadoEnabled)
		if err != nil {
			return err
		}
		if res.IncluyeFiado && !activoTx {
			return dominio.ErrClienteInactivo
		}
		if res.SuperaLimiteFiado && autorizadoPor == nil {
			return dominio.ErrPINRequerido
		}

		ahora := s.ahora()
		if err := v.ConfirmarDirecto(ahora); err != nil {
			return err
		}
		if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEnCurso); err != nil {
			return err
		}

		pagos, err := s.cobros.RegistrarCobroVenta(ctx, tx, RegistroCobroVenta{
			VentaID:            v.ID,
			TurnoID:            turnoID,
			UsuarioID:          v.UsuarioID,
			ClienteID:          v.ClienteID,
			TotalFinalCentavos: v.TotalFinalCentavos,
			Tramos:             res.Tramos,
			AutorizadoPor:      autorizadoPor,
		})
		if err != nil {
			return err
		}

		if res.SuperaLimiteFiado {
			entID := v.ID
			if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID:     v.UsuarioID,
				AutorizadoPor: autorizadoPor,
				DispositivoID: disp.ID,
				Accion:        AccionFiadoSobreLimite,
				Entidad:       entidadVenta,
				EntidadID:     &entID,
				Detalle: detalleFiadoSobreLimite{
					VentaID:               v.ID,
					NumeroTicket:          v.NumeroTicket,
					ClienteID:             v.ClienteID,
					MontoFiadoCentavos:    res.FiadoCentavos,
					SaldoAnteriorCentavos: saldoAnterior,
					LimiteCentavos:        limiteCliente,
				},
			}); err != nil {
				return err
			}
		}

		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}

		imprimir := dominio.ResolverImpresion(s.impresionModo, s.impresionDefault, p.Imprimir)
		confirmadaEn := v.FechaHora.UTC()
		if _, err := s.outbox.Publicar(ctx, tx, EventoVentaConfirmada, payloadVentaConfirmada{
			VentaID:        v.ID,
			NumeroTicket:   v.NumeroTicket,
			TurnoID:        turnoID,
			DispositivoID:  disp.ID,
			Imprimir:       imprimir,
			AbrirCajon:     res.IncluyeEfectivo,
			FacturarManual: v.FacturarManual,
			ConfirmadaEn:   &confirmadaEn,
		}); err != nil {
			return err
		}

		salida = ResultadoCobro{
			Venta:                    *v,
			Pagos:                    pagos,
			EfectivoRecibidoCentavos: res.EfectivoRecibidoCentavos,
			VueltoCentavos:           res.VueltoCentavos,
			Imprimir:                 imprimir,
		}
		return nil
	})
	if err != nil {
		return ResultadoCobro{}, err
	}

	s.outbox.Despertar()
	return salida, nil
}

// CancelarTicket cancela el ticket EnCurso del dispositivo (F11, HU-17, 7.4).
// Si tiene ítems activos exige motivo (1..500 caracteres) y audita
// TICKET_CANCELADO sin PIN; si quedó vacío (0 ítems activos) cancela directo
// sin motivo ni auditoría.
func (s *Servicio) CancelarTicket(ctx context.Context, motivo string) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}
	var salida dominio.Venta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		v, err := s.repo.LeerEnCurso(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrTicketVacioCobro
		}
		ahora := s.ahora()
		if v.TieneItemsActivos() {
			if err := v.CancelarConMotivo(motivo, ahora); err != nil {
				return err
			}
			if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEnCurso); err != nil {
				return err
			}
			entID := v.ID
			if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID:     v.UsuarioID,
				AutorizadoPor: nil, // RN-21: cancelar ticket con ítems se audita sin PIN
				DispositivoID: disp.ID,
				Accion:        AccionTicketCancelado,
				Entidad:       entidadVenta,
				EntidadID:     &entID,
				Detalle: detalleTicketCancelado{
					VentaID:            v.ID,
					NumeroTicket:       v.NumeroTicket,
					Motivo:             *v.MotivoCancelacion,
					TotalFinalCentavos: v.TotalFinalCentavos,
				},
			}); err != nil {
				return err
			}
		} else {
			if err := v.CancelarVacia(ahora); err != nil {
				return err
			}
			if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEnCurso); err != nil {
				return err
			}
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
