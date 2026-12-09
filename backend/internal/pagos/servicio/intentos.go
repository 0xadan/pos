package servicio

import (
	"context"
	"crypto/rand"
	"fmt"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

// ConOrdenesMP configura el puerto de órdenes del QR (RF-08).
func (s *Servicio) ConOrdenesMP(o dominio.OrdenesMP) *Servicio {
	s.ordenes = o
	return s
}

// ConPagosMP configura el puerto de búsqueda de pagos (T-PC2-05).
func (s *Servicio) ConPagosMP(p dominio.PagosMP) *Servicio {
	s.pagosMP = p
	return s
}

// sinCobroAbierto impide cambiar la conexión de una cuenta con un cobro sin
// resolver (D5).
func (s *Servicio) sinCobroAbierto(ctx context.Context, q db.Ejecutor, cuentaID int64) error {
	hay, err := s.repo.CuentaTieneIntentoAbierto(ctx, q, cuentaID)
	if err == nil && hay {
		err = dominio.ErrCuentaConCobroQR
	}
	return err
}

// CajaQR devuelve la caja de Mercado Pago de la cuenta.
func (s *Servicio) CajaQR(ctx context.Context, q db.Ejecutor, cuentaID int64) (string, error) {
	c, err := s.cuentaConectada(ctx, q, cuentaID)
	if err != nil {
		return "", err
	}
	if c.MPExternalPosID == nil {
		return "", dominio.ErrCuentaSinCajaMP
	}
	return *c.MPExternalPosID, nil
}

func uuidNuevo() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // nunca falla
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}

// CrearIntento guarda un intento Creado con número, clave y referencia nuevos
// (RN-03). Se llama antes de pedirle nada a Mercado Pago.
func (s *Servicio) CrearIntento(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos,
	vencimiento time.Duration, imprimir bool) (dominio.IntentoCobro, error) {
	return s.crearIntento(ctx, tx, ventaID, cuentaID, monto, vencimiento, imprimir, dominio.MedioIntentoQR)
}

func (s *Servicio) crearIntento(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos,
	vencimiento time.Duration, imprimir bool, medio string) (dominio.IntentoCobro, error) {
	if err := s.sinCobroAbierto(ctx, tx, cuentaID); err != nil {
		return dominio.IntentoCobro{}, err
	}
	ultimo, _, err := s.repo.UltimoIntento(ctx, tx, ventaID)
	if err != nil {
		return dominio.IntentoCobro{}, err
	}
	if ultimo.Estado.Abierto() {
		return dominio.IntentoCobro{}, dominio.ErrCuentaConCobroQR
	}
	ahora := s.ahora()
	return s.repo.InsertarIntento(ctx, tx, dominio.IntentoCobro{
		VentaID:           ventaID,
		Numero:            ultimo.Numero + 1,
		CuentaCobroID:     cuentaID,
		Monto:             monto,
		ClaveIdempotencia: uuidNuevo(),
		ReferenciaExterna: dominio.ReferenciaExterna(ventaID, ultimo.Numero+1),
		Estado:            dominio.IntentoCreado,
		VenceEn:           ahora.Add(vencimiento),
		Imprimir:          imprimir,
		Medio:             medio,
		CreadoEn:          ahora,
	})
}

// IntentosAbiertos devuelve los intentos sin resolver.
func (s *Servicio) IntentosAbiertos(ctx context.Context, q db.Ejecutor) ([]dominio.IntentoCobro, error) {
	return s.repo.IntentosAbiertos(ctx, q)
}

// IntentosConAviso devuelve los intentos con un aviso pendiente.
func (s *Servicio) IntentosConAviso(ctx context.Context, q db.Ejecutor) ([]dominio.IntentoCobro, error) {
	return s.repo.IntentosConAviso(ctx, q)
}

// MarcarAvisoVisto anota que el aviso del intento ya se vio.
func (s *Servicio) MarcarAvisoVisto(ctx context.Context, tx db.Ejecutor, id int64) error {
	return s.repo.MarcarAvisoVisto(ctx, tx, id, s.ahora())
}

// LeerIntento lee un intento por ID en su propia lectura.
func (s *Servicio) LeerIntento(ctx context.Context, id int64) (i dominio.IntentoCobro, err error) {
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var ok bool
		if i, ok, err = s.repo.IntentoPorID(ctx, q, id); err == nil && !ok {
			err = fmt.Errorf("pagos: no existe el intento %d", id)
		}
		return err
	})
	return i, err
}

// IntentoPorID lee un intento dentro del ejecutor indicado.
func (s *Servicio) IntentoPorID(ctx context.Context, q db.Ejecutor, id int64) (dominio.IntentoCobro, bool, error) {
	return s.repo.IntentoPorID(ctx, q, id)
}

// UltimoIntento devuelve el intento de mayor número de la venta.
func (s *Servicio) UltimoIntento(ctx context.Context, q db.Ejecutor, ventaID int64) (dominio.IntentoCobro, bool, error) {
	return s.repo.UltimoIntento(ctx, q, ventaID)
}

// CambiarIntento pasa el intento de desde a hacia (iguales: solo anota la
// orden o la respuesta).
func (s *Servicio) CambiarIntento(ctx context.Context, tx db.Ejecutor, id int64, desde, hacia dominio.EstadoIntento, ordenID, respuesta string) error {
	if desde != hacia {
		if _, err := desde.CambiarA(hacia); err != nil {
			return err
		}
	}
	return s.repo.CambiarIntento(ctx, tx, id, desde, hacia, ordenID, respuesta)
}

// PagoExternoUsado indica si ese pago externo ya está en un PAGO (RN-12).
func (s *Servicio) PagoExternoUsado(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error) {
	return s.repo.PagoExternoUsado(ctx, q, idExterno)
}

// VincularPagoManualQR le pone el ID externo al QR cobrado a mano de esa
// venta, cuenta y monto (D1).
func (s *Servicio) VincularPagoManualQR(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos, idExterno string) (bool, error) {
	return s.repo.VincularPagoManualQR(ctx, tx, ventaID, cuentaID, monto, idExterno)
}

// tokenDe lee el token fuera de la llamada a Mercado Pago. No exige cuenta
// activa: una orden abierta se tiene que poder resolver igual.
func (s *Servicio) tokenDe(ctx context.Context, cuentaID int64) (token registro.Secreto, caja string, err error) {
	if s.ordenes == nil {
		return "", "", dominio.ErrMPSinConexion
	}
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		c, ok, err := s.repo.ObtenerCuenta(ctx, q, cuentaID)
		switch {
		case err != nil:
			return err
		case !ok || c.MPExternalPosID == nil:
			return dominio.ErrCuentaSinCajaMP
		}
		caja = *c.MPExternalPosID
		token, err = s.repo.LeerTokenMP(ctx, q, cuentaID)
		return err
	})
	return token, caja, err
}

// CrearOrden envía la orden del intento. El pedido sale solo del intento: al
// repetirlo viajan la misma clave y el mismo cuerpo. No usar dentro de una
// transacción.
func (s *Servicio) CrearOrden(ctx context.Context, i dominio.IntentoCobro) (dominio.OrdenMP, error) {
	token, caja, err := s.tokenDe(context.WithoutCancel(ctx), i.CuentaCobroID)
	if err != nil {
		return dominio.OrdenMP{}, err
	}
	return s.ordenes.CrearOrdenQR(ctx, token, dominio.PedidoOrdenQR{
		ClaveIdempotencia: i.ClaveIdempotencia,
		ReferenciaExterna: i.ReferenciaExterna,
		ExternalPosID:     caja,
		Monto:             i.Monto,
		Vencimiento:       i.VenceEn.Sub(i.CreadoEn),
	})
}

// ConsultarOrden lee la orden del intento.
func (s *Servicio) ConsultarOrden(ctx context.Context, i dominio.IntentoCobro) (dominio.OrdenMP, error) {
	token, _, err := s.tokenDe(context.WithoutCancel(ctx), i.CuentaCobroID)
	if err != nil {
		return dominio.OrdenMP{}, err
	}
	return s.ordenes.ConsultarOrden(ctx, token, i.OrdenID)
}

// CancelarOrden pide cancelar la orden; el resultado se confirma consultando.
func (s *Servicio) CancelarOrden(ctx context.Context, i dominio.IntentoCobro) error {
	token, _, err := s.tokenDe(context.WithoutCancel(ctx), i.CuentaCobroID)
	if err != nil {
		return err
	}
	return s.ordenes.CancelarOrden(ctx, token, i.OrdenID, dominio.ClaveCancelacion(i.ClaveIdempotencia))
}
