package servicio

import (
	"context"
	"slices"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
)

// Una transferencia no paga dos ventas (RN-03, RN-12, T-NUE-154). Un pago anotado a mano no tiene el ID de Mercado Pago:
// el UNIQUE no lo protege y hay que preguntar.

// parecidas busca los cobros iguales desde TicketMax (12 h) antes de ref.
func (s *Servicio) parecidas(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, ref time.Time, sinUnir bool) ([]dominio.TransferenciaParecida, error) {
	if s.pagos == nil {
		return nil, nil
	}
	antes := ticketMaxPorDefecto
	if s.qr != nil {
		if t := s.configQR().Ventana.TicketMax; t > 0 {
			antes = t
		}
	}
	return s.pagos.TransferenciasParecidas(ctx, q, cuentaID, monto, ref.Add(-antes), sinUnir)
}

// parecidasAMano junta los cobros iguales a cada transferencia que se está cargando a mano.
func (s *Servicio) parecidasAMano(ctx context.Context, q db.Ejecutor, tramos []dominio.TramoCobro) ([]dominio.TransferenciaParecida, error) {
	var out []dominio.TransferenciaParecida
	for _, tr := range tramos {
		if tr.Medio != dominio.MedioTransferencia || tr.CuentaCobroID == nil {
			continue
		}
		ps, err := s.parecidas(ctx, q, *tr.CuentaCobroID, tr.MontoCentavos, s.ahora(), false)
		if err != nil {
			return nil, err
		}
		out = append(out, ps...) // sin repetir: un cobro no admite dos transferencias a la misma cuenta
	}
	return out, nil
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

type detalleOtraTransferencia struct {
	VentaID      int64    `json:"venta_id"`
	NumeroTicket int64    `json:"numero_ticket"`
	Parecidas    []string `json:"parecidas"`
	// EsperabaElegir: la transferencia era de las que el Dueño tenía que elegir para otro pago.
	EsperabaElegir bool `json:"esperaba_elegir,omitempty"`
}

// PedidoConfirmarTransferencia es la transferencia elegida en la espera. TransferenciasVistas son las claves de los cobros
// iguales que ya se mostraron y de los que se dijo que son otra.
type PedidoConfirmarTransferencia struct {
	PagoID               int64
	TransferenciasVistas []string
	PIN                  registro.Secreto
}

var errPINTransferenciaDeOtro = dominio.PINRequerido("Esta transferencia puede ser de otro pago cargado a mano. Para usarla acá, ingresá el PIN del Dueño.")

// dudasAlConfirmar frena si hay un cobro igual sin decidir, y dice si la transferencia es candidata de otro pago cuya
// factura espera al Dueño: usarla acá suelta esa factura (RN-23, ADR 0084).
func (s *Servicio) dudasAlConfirmar(ctx context.Context, q db.Ejecutor, i *IntentoQR, c CandidataTransferencia, vistas []string) ([]dominio.TransferenciaParecida, bool, error) {
	parecidas, err := s.parecidas(ctx, q, i.CuentaCobroID, i.MontoCentavos, c.Creado, true)
	if err != nil {
		return nil, false, err
	}
	if err := faltaDecidir(parecidas, vistas); err != nil {
		return nil, false, err
	}
	if s.pagos == nil {
		return parecidas, false, nil
	}
	deOtro, err := s.pagos.EsperaEleccion(ctx, q, idExternoMP(c.ID))
	return parecidas, deOtro, err
}

// autorizarSiEsDeOtro pide el PIN del Dueño si hace falta, antes de la transacción. Devuelve quién autorizó.
func (s *Servicio) autorizarSiEsDeOtro(ctx context.Context, i *IntentoQR, c CandidataTransferencia, p PedidoConfirmarTransferencia) (*int64, error) {
	var (
		deOtro     bool
		operadorID int64
	)
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		// Una ya usada no tiene nada que decidir: lo resuelve la transacción.
		usado, err := s.qr.PagoExternoUsado(ctx, q, idExternoMP(c.ID))
		if err != nil || usado {
			return err
		}
		v, err := s.repo.LeerVentaPorID(ctx, q, i.VentaID)
		if err != nil || v == nil {
			return err
		}
		operadorID = operador.ID(ctx, v.UsuarioID)
		_, deOtro, err = s.dudasAlConfirmar(ctx, q, i, c, p.TransferenciasVistas)
		return err
	})
	if err != nil || !deOtro {
		return nil, err
	}
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return nil, err
	}
	id, err := s.autorizarDueno(ctx, AccionCobroOtraTransferencia, operadorID, disp.ID, p.PIN, errPINTransferenciaDeOtro)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

// decidirParecidas frena o, si ya se dijo que es otra transferencia, deja constancia (cobro a mano).
func (s *Servicio) decidirParecidas(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, parecidas []dominio.TransferenciaParecida, vistas []string) error {
	if err := faltaDecidir(parecidas, vistas); err != nil {
		return err
	}
	return s.auditarOtra(ctx, tx, v, parecidas, nil)
}

// auditarOtra deja quién dijo que es otra transferencia y, si hizo falta, qué Dueño lo autorizó (RN-21).
func (s *Servicio) auditarOtra(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, parecidas []dominio.TransferenciaParecida, duenoID *int64) error {
	if len(parecidas) == 0 && duenoID == nil {
		return nil
	}
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return err
	}
	det := detalleOtraTransferencia{VentaID: v.ID, NumeroTicket: v.NumeroTicket, Parecidas: []string{}, EsperabaElegir: duenoID != nil}
	for _, p := range parecidas {
		det.Parecidas = append(det.Parecidas, p.Clave)
	}
	entID := v.ID
	_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{UsuarioID: operador.ID(ctx, v.UsuarioID), AutorizadoPor: duenoID, DispositivoID: disp.ID,
		Accion: AccionCobroOtraTransferencia, Entidad: entidadVenta, EntidadID: &entID, Detalle: det})
	return err
}
