package servicio

import (
	"context"
	"slices"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
)

// Una transferencia no paga una venta y una deuda, ni dos deudas (RN-03, RN-12, T-NUE-155). Es el mismo control que en una
// venta (pos/servicio/transferencia_repetida.go, ADR 0146).

// AccionCobroOtraTransferencia: se dijo que la transferencia es otra que la de un cobro igual (RN-21).
const AccionCobroOtraTransferencia = "COBRO_OTRA_TRANSFERENCIA"

const ticketMaxPorDefecto = 12 * time.Hour

const errPINTransferenciaDeOtro = "Esta transferencia puede ser de otro pago cargado a mano. Para usarla acá, ingresá el PIN del Dueño."

// parecidas busca los cobros iguales desde TicketMax (12 h) antes de ref.
func (s *Servicio) parecidas(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, ref time.Time, sinUnir bool) ([]dominio.TransferenciaParecida, error) {
	if s.transf == nil {
		return nil, nil
	}
	antes := s.transf.config().TicketMax
	if antes <= 0 {
		antes = ticketMaxPorDefecto
	}
	return s.transf.puerto.Parecidas(ctx, q, cuentaID, monto, ref.Add(-antes), sinUnir)
}

// faltaDecidir frena si hay un cobro igual que todavía no se mostró: también el que apareció después de preguntar.
func faltaDecidir(parecidas []dominio.TransferenciaParecida, vistas []string) error {
	for _, p := range parecidas {
		if !slices.Contains(vistas, p.Clave) {
			return &dominio.TransferenciaRepetida{Parecidas: parecidas}
		}
	}
	return nil
}

// decidirAMano devuelve los cobros iguales a la transferencia que se carga a mano, o frena si falta decidir.
func (s *Servicio) decidirAMano(ctx context.Context, q db.Ejecutor, p dominio.PedidoCobroCC) ([]dominio.TransferenciaParecida, error) {
	if p.Medio != "TRANSFERENCIA" || p.CuentaCobroID == nil {
		return nil, nil
	}
	ps, err := s.parecidas(ctx, q, *p.CuentaCobroID, p.MontoCentavos, s.reloj.Ahora(), false)
	if err != nil {
		return nil, err
	}
	return ps, faltaDecidir(ps, p.TransferenciasVistas)
}

// preguntarAntesDelPIN es la misma mirada antes de pedirle el PIN al Cajero; la que vale se repite en la transacción. Un
// cobro ya hecho con esa clave no pregunta.
func (s *Servicio) preguntarAntesDelPIN(ctx context.Context, p dominio.PedidoCobroCC) error {
	return s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if p.ClaveSolicitud != nil {
			if _, hecho, err := s.repo.CobroCCPorClave(ctx, q, *p.ClaveSolicitud); err != nil || hecho {
				return err
			}
		}
		_, err := s.decidirAMano(ctx, q, p)
		return err
	})
}

// dudasDeEspera frena si hay un cobro igual sin decidir, y dice si la transferencia es candidata de otro pago cuya factura
// espera al Dueño: usarla acá suelta esa factura (RN-23, ADR 0084).
func (s *Servicio) dudasDeEspera(ctx context.Context, q db.Ejecutor, e dominio.EsperaTransferencia, c dominio.TransferenciaCC, vistas []string) ([]dominio.TransferenciaParecida, bool, error) {
	ps, err := s.parecidas(ctx, q, e.CuentaCobroID, e.MontoCentavos, c.Creado, true)
	if err != nil {
		return nil, false, err
	}
	if err := faltaDecidir(ps, vistas); err != nil {
		return nil, false, err
	}
	deOtro, err := s.transf.puerto.EsperaEleccion(ctx, q, dominio.IDExternoMP(c.ID))
	return ps, deOtro, err
}

// autorizarSiEsDeOtro pide el PIN del Dueño si hace falta, antes de la transacción. Devuelve quién autorizó. Lo que no se
// puede confirmar (cerrada, usada, no ofrecida) lo resuelve la transacción.
func (s *Servicio) autorizarSiEsDeOtro(ctx context.Context, clienteID, esperaID int64, p dominio.PedidoConfirmarEspera) (*int64, error) {
	var (
		deOtro     bool
		operadorID int64
	)
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		e, err := s.esperaDe(ctx, q, clienteID, esperaID)
		if err != nil || e.Estado != dominio.EsperaAbierta || deOtroEquipo(ctx, e.DispositivoID) {
			return err
		}
		i := slices.IndexFunc(e.Candidatas, func(c dominio.TransferenciaCC) bool { return c.ID == p.PagoMP })
		if i < 0 {
			return nil
		}
		if usada, err := s.transf.puerto.Usada(ctx, q, dominio.IDExternoMP(p.PagoMP)); err != nil || usada {
			return err
		}
		if operadorID, err = s.repo.DuenoConPIN(ctx, q); err != nil {
			return err
		}
		_, deOtro, err = s.dudasDeEspera(ctx, q, e, e.Candidatas[i], p.TransferenciasVistas)
		return err
	})
	if err != nil || !deOtro {
		return nil, err
	}
	id, err := s.autorizarConPIN(ctx, AccionCobroOtraTransferencia, errPINTransferenciaDeOtro, operador.ID(ctx, operadorID), p.PIN)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

type detalleOtraTransferenciaCC struct {
	ClienteID    int64    `json:"cliente_id"`
	MovimientoID int64    `json:"movimiento_id"`
	Parecidas    []string `json:"parecidas"`
	// EsperabaElegir: la transferencia era de las que el Dueño tenía que elegir para otro pago.
	EsperabaElegir bool `json:"esperaba_elegir,omitempty"`
}

// auditarOtra deja, sobre el pago de la deuda, quién dijo que es otra transferencia y, si hizo falta, qué Dueño lo autorizó
// (RN-21).
func (s *Servicio) auditarOtra(ctx context.Context, tx db.Ejecutor, mov dominio.MovimientoCC, pagoID, dispositivoID int64, parecidas []dominio.TransferenciaParecida, duenoID *int64) error {
	if len(parecidas) == 0 && duenoID == nil {
		return nil
	}
	det := detalleOtraTransferenciaCC{ClienteID: mov.ClienteID, MovimientoID: mov.ID, Parecidas: []string{}, EsperabaElegir: duenoID != nil}
	for _, p := range parecidas {
		det.Parecidas = append(det.Parecidas, p.Clave)
	}
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: mov.UsuarioID, AutorizadoPor: duenoID, DispositivoID: dispositivoID,
		Accion: AccionCobroOtraTransferencia, Entidad: "pago", EntidadID: &pagoID, Detalle: det})
	return err
}
