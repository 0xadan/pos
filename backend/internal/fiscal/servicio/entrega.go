package servicio

import (
	"context"
	"log/slog"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
)

// ComprobanteVenta es un comprobante de una venta listo para la API: con la razón social del emisor y, si tiene CAE, la
// URL del QR de ARCA (RF-55, T-PC3-06).
type ComprobanteVenta struct {
	dominio.ComprobanteEmitido
	URLQR string
}

func armarComprobanteVenta(c dominio.ComprobanteEmitido) ComprobanteVenta {
	out := ComprobanteVenta{ComprobanteEmitido: c}
	if c.CAE != "" {
		// Un comprobante con CAE siempre tiene número y fecha (CHECK de 0019); si no, queda sin QR.
		u, err := dominio.URLQR(c.Comprobante)
		if err != nil {
			// Sin datos del receptor en el log: solo el id. La API devuelve url_qr null y la caja no ofrece el enlace.
			slog.Warn("fiscal: no se pudo armar el QR del comprobante", "comprobante", c.ID)
		}
		out.URLQR = u // vacío si falló: nunca una URL a medias
	}
	return out
}

// ComprobantesDeVenta lista los comprobantes de la venta, en orden de id. Vacío si no tiene.
func (s *Servicio) ComprobantesDeVenta(ctx context.Context, ventaID int64) ([]ComprobanteVenta, error) {
	var out []ComprobanteVenta
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		out, err = s.ComprobantesDeVentaEn(ctx, q, ventaID)
		return err
	})
	return out, err
}

// ComprobantesDeVentaEn es ComprobantesDeVenta dentro de una lectura ya abierta (mismo snapshot que otras consultas).
func (s *Servicio) ComprobantesDeVentaEn(ctx context.Context, q db.Ejecutor, ventaID int64) ([]ComprobanteVenta, error) {
	lista, err := s.repo.ListarComprobantesVenta(ctx, q, ventaID)
	if err != nil {
		return nil, err
	}
	var out []ComprobanteVenta
	for _, c := range lista {
		out = append(out, armarComprobanteVenta(c))
	}
	return out, nil
}

// FacturasDeCobrosDeVenta lista las facturas que ya tenían los cobros recibidos unidos a los pagos de la venta: por esos
// pagos no sale otra (RN-04, RN-23.3).
func (s *Servicio) FacturasDeCobrosDeVenta(ctx context.Context, ventaID int64) ([]ComprobanteVenta, error) {
	var out []ComprobanteVenta
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		lista, err := s.repo.ListarFacturasDeCobrosDeVenta(ctx, q, ventaID)
		for _, c := range lista {
			out = append(out, armarComprobanteVenta(c))
		}
		return err
	})
	return out, err
}

// ComprobanteDe devuelve un comprobante con los datos de su emisor (ErrComprobanteNoExiste si no está).
func (s *Servicio) ComprobanteDe(ctx context.Context, id int64) (ComprobanteVenta, error) {
	var out ComprobanteVenta
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		c, ok, err := s.repo.ObtenerComprobanteEmitido(ctx, q, id)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrComprobanteNoExiste
		}
		out = armarComprobanteVenta(c)
		return nil
	})
	return out, err
}

// NombreCondicionIVA da el nombre de la condición IVA del receptor que imprime la factura (caché o respaldo).
func (s *Servicio) NombreCondicionIVA(ctx context.Context, id int) (string, error) {
	var n string
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		n, err = s.repo.NombreCondicionIVA(ctx, q, id)
		return err
	})
	return n, err
}

// RegistrarEntrega guarda DIGITAL o RECHAZADO (acción deliberada: sobrescribe lo anterior). IMPRESO no entra por acá.
func (s *Servicio) RegistrarEntrega(ctx context.Context, id int64, e dominio.Entrega) error {
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		c, ok, err := s.repo.ObtenerComprobanteEmitido(ctx, tx, id)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrComprobanteNoExiste
		}
		if err := dominio.ValidarEntregaManual(e, c.Comprobante); err != nil {
			return err
		}
		return s.repo.FijarEntrega(ctx, tx, id, e, false, s.reloj.Ahora())
	})
}

// MarcarImpresos marca IMPRESO en la misma transacción que cierra el evento de impresión. sobrescribir=false
// (impresión automática y P) no pisa una entrega previa; true (botón "Imprimir factura") sí. Los ids sin CAE o
// inexistentes se saltean sin error. Idempotente.
func (s *Servicio) MarcarImpresos(ctx context.Context, tx db.Ejecutor, ids []int64, sobrescribir bool) error {
	ahora := s.reloj.Ahora()
	for _, id := range ids {
		if err := s.repo.FijarEntrega(ctx, tx, id, dominio.EntregaImpreso, !sobrescribir, ahora); err != nil {
			return err
		}
	}
	return nil
}

// ObtenerComprobante lee un comprobante con su emisor dentro de la conexión dada (para pos: pertenencia y CAE antes
// de reimprimir). ok=false si no existe.
func (s *Servicio) ObtenerComprobante(ctx context.Context, q db.Ejecutor, id int64) (dominio.ComprobanteEmitido, bool, error) {
	return s.repo.ObtenerComprobanteEmitido(ctx, q, id)
}
