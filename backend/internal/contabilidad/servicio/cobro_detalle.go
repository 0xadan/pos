package servicio

import (
	"context"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

// Comprobante interno del cobro de cuenta y su factura (T-NUE-43, RF-21, RF-47).

// impresionCobroCC es el payload de CajaImpresionPedida para el cobro de cuenta.
type impresionCobroCC struct {
	Tipo                string     `json:"tipo"`
	PagoID              int64      `json:"pago_id"`
	DispositivoID       int64      `json:"dispositivo_id"`
	Reimpresion         bool       `json:"reimpresion"`
	FacturacionEventoID int64      `json:"facturacion_evento_id,omitempty"`
	EsperaCAEHasta      *time.Time `json:"espera_cae_hasta,omitempty"`
	VenceEn             time.Time  `json:"vence_en"`
}

// ImpresionCobroCC es el tipo de impreso del cobro de cuenta.
const ImpresionCobroCC = "COBRO_CC"

// esperaCAECobro es lo que el comprobante espera la factura (el mismo tope que el ticket, ADR 0043).
const esperaCAECobro = 10 * time.Second

func (s *Servicio) pedirImpresionCobro(ctx context.Context, tx db.Ejecutor, pagoID, dispositivoID, eventoFactura int64,
	reimpresion bool, ahora time.Time) error {
	if s.pub == nil {
		return errSinOutbox
	}
	p := impresionCobroCC{Tipo: ImpresionCobroCC, PagoID: pagoID, DispositivoID: dispositivoID, Reimpresion: reimpresion,
		FacturacionEventoID: eventoFactura, VenceEn: ahora.Add(VentanaImpresion)}
	if eventoFactura != 0 {
		h := ahora.Add(esperaCAECobro)
		p.EsperaCAEHasta = &h
	}
	_, err := s.pub.Publicar(ctx, tx, EventoCajaImpresionPedida, p)
	return err
}

// DetallePagoCC lee un cobro de cuenta ya registrado con su factura; clienteID 0 = cualquiera.
func (s *Servicio) DetallePagoCC(ctx context.Context, clienteID, pagoID int64) (dominio.ResultadoCobroCC, error) {
	var out dominio.ResultadoCobroCC
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		out, err = s.detallePagoCC(ctx, q, clienteID, pagoID)
		return err
	})
	return out, err
}

func (s *Servicio) detallePagoCC(ctx context.Context, q db.Ejecutor, clienteID, pagoID int64) (dominio.ResultadoCobroCC, error) {
	r, ok, err := s.repo.CobroCCPorPago(ctx, q, pagoID)
	if err != nil {
		return dominio.ResultadoCobroCC{}, err
	}
	if !ok || (clienteID != 0 && r.Movimiento.ClienteID != clienteID) {
		return dominio.ResultadoCobroCC{}, dominio.ErrPagoCCNoExiste
	}
	if r.Cliente, err = s.clienteConAntiguedad(ctx, q, r.Movimiento.ClienteID); err != nil {
		return dominio.ResultadoCobroCC{}, err
	}
	r.Factura, err = s.facturaDe(ctx, q, pagoID, r.FacturableCentavos)
	return r, err
}

// facturaDe es el comprobante del cobro; sin él y con algo facturable, está en trámite. nil = no lleva factura.
func (s *Servicio) facturaDe(ctx context.Context, q db.Ejecutor, pagoID int64, facturable dinero.Centavos) (*dominio.FacturaCobro, error) {
	f, hay, err := s.repo.FacturaDePagoCC(ctx, q, pagoID)
	if err != nil {
		return nil, err
	}
	if hay {
		return f, nil
	}
	if facturable > 0 {
		// Sin el receptor obligatorio no va a salir: queda en «Omitidos» de Facturación pendiente.
		if s.exigeReceptor != nil {
			conReceptor, tope, err := s.repo.ReceptorDePagoCC(ctx, q, pagoID)
			if err != nil {
				return nil, err
			}
			if !conReceptor && tope != nil && s.exigeReceptor(facturable, dinero.Centavos(*tope)) {
				return nil, nil
			}
		}
		return &dominio.FacturaCobro{Estado: dominio.FacturaCobroEnTramite, MontoCentavos: facturable}, nil
	}
	return nil, nil
}

type detalleCobroReimpreso struct {
	PagoID    int64 `json:"pago_id"`
	ClienteID int64 `json:"cliente_id"`
}

// ReimprimirCobroCC vuelve a pedir el comprobante del cobro (con su factura si ya tiene CAE).
func (s *Servicio) ReimprimirCobroCC(ctx context.Context, clienteID, pagoID int64) error {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return ErrSinDispositivo
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		r, err := s.detallePagoCC(ctx, tx, clienteID, pagoID)
		if err != nil {
			return err
		}
		if r.Anulacion != nil {
			return dominio.ErrCobroAnulado // el comprobante no puede volver a salir como si valiera
		}
		// RN-21: la reimpresión se audita sin PIN, igual que la de un ticket o un cierre (auditoría 2026-12-26, B-027).
		usuario, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		cliente := r.Cliente.ID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: operador.ID(ctx, usuario), DispositivoID: disp.ID, Accion: AccionCobroCCReimpreso,
			Entidad: "cliente", EntidadID: &cliente, Detalle: detalleCobroReimpreso{PagoID: pagoID, ClienteID: cliente},
		}); err != nil {
			return err
		}
		return s.pedirImpresionCobro(ctx, tx, pagoID, disp.ID, 0, true, s.reloj.Ahora().UTC().Truncate(time.Millisecond))
	})
}
