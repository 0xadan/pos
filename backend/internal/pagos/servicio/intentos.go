package servicio

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/cifrado"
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

// sinPlataPendiente, además, impide quitar Mercado Pago o dar de baja la cuenta con un pago tardío sin resolver: sin el
// token no se puede consultar ni anotar (B-031).
func (s *Servicio) sinPlataPendiente(ctx context.Context, q db.Ejecutor, cuentaID int64) error {
	if err := s.sinCobroAbierto(ctx, q, cuentaID); err != nil {
		return err
	}
	hay, err := s.repo.CuentaTieneTardioPendiente(ctx, q, cuentaID)
	if err == nil && hay {
		err = dominio.ErrCuentaConPagoSinAnotar
	}
	return err
}

// CuentaConCobroAbierto indica si la cuenta tiene un cobro sin resolver, de una venta o de una cuenta corriente (RN-03).
func (s *Servicio) CuentaConCobroAbierto(ctx context.Context, q db.Ejecutor, cuentaID int64) (bool, error) {
	return s.repo.CuentaTieneIntentoAbierto(ctx, q, cuentaID)
}

// NuevaClaveIdempotencia es la X-Idempotency-Key de un intento nuevo.
func NuevaClaveIdempotencia() string { return uuidNuevo() }

// CajaQR devuelve la caja de Mercado Pago de la cuenta.
func (s *Servicio) CajaQR(ctx context.Context, q db.Ejecutor, cuentaID int64) (string, error) {
	c, err := s.cuentaConectada(ctx, q, cuentaID)
	if err != nil {
		return "", err
	}
	if c.MPExternalPosID == nil {
		return "", dominio.ErrCuentaSinCajaMP
	}
	if err := s.tokenLegible(ctx, q, cuentaID); err != nil {
		return "", err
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
	return s.crearIntento(ctx, tx, ventaID, cuentaID, monto, vencimiento, imprimir, dominio.MedioIntentoQR, "")
}

// CrearIntentoPoint guarda un intento Creado de MP Point con sus metadatos de cuotas/recargo.
func (s *Servicio) CrearIntentoPoint(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos,
	vencimiento time.Duration, imprimir bool, respuestaJSON string) (dominio.IntentoCobro, error) {
	return s.crearIntento(ctx, tx, ventaID, cuentaID, monto, vencimiento, imprimir, dominio.MedioIntentoPoint, respuestaJSON)
}

func (s *Servicio) crearIntento(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, monto dinero.Centavos,
	vencimiento time.Duration, imprimir bool, medio, respuestaJSON string) (dominio.IntentoCobro, error) {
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
		Respuesta:         respuestaJSON,
		CreadoEn:          ahora,
	})
}

// CuentaPoint verifica que la cuenta MP esté conectada, admita tarjeta y tenga terminal Point elegida.
func (s *Servicio) CuentaPoint(ctx context.Context, q db.Ejecutor, cuentaID int64) (string, error) {
	c, err := s.cuentaConectada(ctx, q, cuentaID)
	if err != nil {
		return "", err
	}
	if !c.AdmiteTarjeta || c.SinPoint {
		return "", dominio.DatosInvalidos("Esa cuenta no admite cobros con tarjeta.")
	}
	if c.TerminalID == nil || strings.TrimSpace(*c.TerminalID) == "" {
		return "", dominio.DatosInvalidos("Esa cuenta no tiene una terminal Point elegida.")
	}
	if err := s.tokenLegible(ctx, q, cuentaID); err != nil {
		return "", err
	}
	return *c.TerminalID, nil
}

// tokenLegible avisa antes de abrir el cobro que el token guardado no se puede usar.
func (s *Servicio) tokenLegible(ctx context.Context, q db.Ejecutor, cuentaID int64) error {
	_, err := s.repo.LeerTokenMP(ctx, q, cuentaID)
	if errors.Is(err, cifrado.ErrSecretoDanado) || errors.Is(err, cifrado.ErrFormatoCifrado) {
		return dominio.ErrTokenIlegible
	}
	return err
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

// IntentosDeVenta devuelve los intentos de la venta, por número.
func (s *Servicio) IntentosDeVenta(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.IntentoCobro, error) {
	return s.repo.IntentosDeVenta(ctx, q, ventaID)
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

// VentaDePagoExterno es el número de la venta que usó ese pago externo, si fue una venta.
func (s *Servicio) VentaDePagoExterno(ctx context.Context, q db.Ejecutor, idExterno string) (int64, bool, error) {
	return s.repo.VentaDePagoExterno(ctx, q, idExterno)
}

// PagoExternoUsado indica si ese pago externo ya está en un PAGO (RN-12).
func (s *Servicio) PagoExternoUsado(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error) {
	return s.repo.PagoExternoUsado(ctx, q, idExterno)
}

// VincularPagoManual le pone el ID externo al pago cobrado a mano (QR,
// TRANSFERENCIA o TARJETA) de esa venta, cuenta y monto (D1).
func (s *Servicio) VincularPagoManual(ctx context.Context, tx db.Ejecutor, ventaID, cuentaID int64, medio string, monto dinero.Centavos, idExterno string) (bool, error) {
	return s.repo.VincularPagoManual(ctx, tx, ventaID, cuentaID, medio, monto, idExterno)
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
	o, err := s.ordenes.CrearOrdenQR(ctx, token, dominio.PedidoOrdenQR{
		ClaveIdempotencia: i.ClaveIdempotencia,
		ReferenciaExterna: i.ReferenciaExterna,
		ExternalPosID:     caja,
		Monto:             i.Monto,
		Vencimiento:       i.VenceEn.Sub(i.CreadoEn),
	})
	s.anotarMP(ctx, i.CuentaCobroID, err)
	return o, err
}

// ConsultarOrden lee la orden del intento.
func (s *Servicio) ConsultarOrden(ctx context.Context, i dominio.IntentoCobro) (dominio.OrdenMP, error) {
	token, _, err := s.tokenDe(context.WithoutCancel(ctx), i.CuentaCobroID)
	if err != nil {
		return dominio.OrdenMP{}, err
	}
	o, err := s.ordenes.ConsultarOrden(ctx, token, i.OrdenID)
	s.anotarMP(ctx, i.CuentaCobroID, err)
	return o, err
}

// CancelarOrden pide cancelar la orden; el resultado se confirma consultando.
func (s *Servicio) CancelarOrden(ctx context.Context, i dominio.IntentoCobro) error {
	token, _, err := s.tokenDe(context.WithoutCancel(ctx), i.CuentaCobroID)
	if err != nil {
		return err
	}
	err = s.ordenes.CancelarOrden(ctx, token, i.OrdenID, dominio.ClaveCancelacion(i.ClaveIdempotencia))
	s.anotarMP(ctx, i.CuentaCobroID, err)
	return err
}

func (s *Servicio) tokenPointDe(ctx context.Context, cuentaID int64) (token registro.Secreto, terminalID *string, err error) {
	if s.point == nil {
		return "", nil, dominio.ErrMPSinConexion
	}
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		c, ok, err := s.repo.ObtenerCuenta(ctx, q, cuentaID)
		switch {
		case err != nil:
			return err
		case !ok:
			return dominio.ErrCuentaNoExiste
		case c.TerminalID == nil || strings.TrimSpace(*c.TerminalID) == "":
			return dominio.DatosInvalidos("Esa cuenta no tiene una terminal Point elegida.")
		}
		terminalID = c.TerminalID
		token, err = s.repo.LeerTokenMP(ctx, q, cuentaID)
		return err
	})
	return token, terminalID, err
}

func (s *Servicio) pedidoPoint(i dominio.IntentoCobro, token registro.Secreto, terminalID *string, cuotas int) dominio.PedidoTerminalCobro {
	if cuotas < 1 {
		cuotas = 1
	}
	return dominio.PedidoTerminalCobro{
		ClaveIdempotencia: i.ClaveIdempotencia,
		CuentaCobroID:     i.CuentaCobroID,
		TerminalID:        terminalID,
		MontoCentavos:     i.Monto,
		Cuotas:            cuotas,
		Token:             token,
		ReferenciaExterna: i.ReferenciaExterna,
		Vencimiento:       i.VenceEn.Sub(i.CreadoEn),
	}
}

// CobrarPoint envía una orden de cobro a Mercado Pago Point fuera de toda transacción (RF-53).
func (s *Servicio) CobrarPoint(ctx context.Context, i dominio.IntentoCobro, cuotas int) (dominio.RespuestaTerminal, error) {
	token, terminalID, err := s.tokenPointDe(context.WithoutCancel(ctx), i.CuentaCobroID)
	if err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	r, err := s.point.Cobrar(ctx, s.pedidoPoint(i, token, terminalID, cuotas))
	s.anotarMP(ctx, i.CuentaCobroID, err)
	return r, err
}

// ConsultarPoint consulta el estado de la orden Point fuera de toda transacción.
// Si falta OrdenID (timeout en Cobrar, CP-22), adjunta PedidoOriginal para recuperar por clave.
func (s *Servicio) ConsultarPoint(ctx context.Context, i dominio.IntentoCobro, cuotas int) (dominio.RespuestaTerminal, error) {
	token, terminalID, err := s.tokenPointDe(context.WithoutCancel(ctx), i.CuentaCobroID)
	if err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	p := dominio.PedidoTerminalEstado{
		CuentaCobroID:     i.CuentaCobroID,
		OrdenID:           i.OrdenID,
		ClaveIdempotencia: i.ClaveIdempotencia,
		Token:             token,
	}
	if i.OrdenID == "" {
		orig := s.pedidoPoint(i, token, terminalID, cuotas)
		p.PedidoOriginal = &orig
	}
	r, err := s.point.Consultar(ctx, p)
	s.anotarMP(ctx, i.CuentaCobroID, err)
	return r, err
}

// CancelarPoint pide cancelar la orden Point fuera de toda transacción usando UUIDv5 del intento.
func (s *Servicio) CancelarPoint(ctx context.Context, i dominio.IntentoCobro) (dominio.RespuestaTerminal, error) {
	token, _, err := s.tokenPointDe(context.WithoutCancel(ctx), i.CuentaCobroID)
	if err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	r, err := s.point.Cancelar(ctx, dominio.PedidoTerminalEstado{
		CuentaCobroID:     i.CuentaCobroID,
		OrdenID:           i.OrdenID,
		ClaveIdempotencia: dominio.ClaveCancelacion(i.ClaveIdempotencia),
		Token:             token,
	})
	s.anotarMP(ctx, i.CuentaCobroID, err)
	return r, err
}

// ReembolsarIntento devuelve entera la orden de un intento aprobado (QR o Point), fuera de toda transacción.
// Primero la consulta (nunca se repite a ciegas) y, si no está devuelta, la pide con una clave idempotente
// propia del intento. No usa la caja ni la terminal: la orden ya existe. nil: la plata ya volvió.
// ErrOrdenMPRechazada: Mercado Pago rechazó la devolución y, consultada de nuevo, sigue sin devolver.
// Cualquier otro error deja la duda: se vuelve a consultar antes de reintentar. Comparte la espera ante 429 y el
// candado por cuenta con los pollers (ADR 0031).
func (s *Servicio) ReembolsarIntento(ctx context.Context, i dominio.IntentoCobro) error {
	ctx = context.WithoutCancel(ctx)
	if i.OrdenID == "" {
		return dominio.ErrOrdenMPRechazada
	}
	return s.conCuentaMP(ctx, i.CuentaCobroID, func() error {
		token, err := s.tokenDevolucion(ctx, i)
		if err != nil {
			return err
		}
		devuelta, err := s.ordenDevuelta(ctx, i, token)
		if err != nil || devuelta {
			return err
		}
		err = s.pedirDevolucion(ctx, i, token)
		if !errors.Is(err, dominio.ErrOrdenMPRechazada) {
			return err
		}
		// Un rechazo puede ser «ya estaba devuelta» (un pedido anterior): solo la consulta lo dice.
		devuelta, errConsulta := s.ordenDevuelta(ctx, i, token)
		if errConsulta != nil || devuelta {
			return errConsulta
		}
		return err
	})
}

// ReembolsoHecho solo consulta si la orden del intento ya figura devuelta. No pide nada.
func (s *Servicio) ReembolsoHecho(ctx context.Context, i dominio.IntentoCobro) (devuelta bool, err error) {
	ctx = context.WithoutCancel(ctx)
	if i.OrdenID == "" {
		return false, nil
	}
	err = s.conCuentaMP(ctx, i.CuentaCobroID, func() error {
		token, err := s.tokenDevolucion(ctx, i)
		if err != nil {
			return err
		}
		devuelta, err = s.ordenDevuelta(ctx, i, token)
		return err
	})
	return devuelta, err
}

// conCuentaMP serializa la llamada por cuenta y respeta la espera ante 429.
func (s *Servicio) conCuentaMP(ctx context.Context, cuentaID int64, llamar func() error) error {
	candado := s.limiteMP.LockCuenta(cuentaID)
	candado.Lock()
	defer candado.Unlock()
	if hasta, ok := s.limiteMP.PuedeConsultar(cuentaID, s.ahora()); !ok {
		return &dominio.LimiteMP{Espera: hasta.Sub(s.ahora())}
	}
	err := llamar()
	if limite, ok := errors.AsType[*dominio.LimiteMP](err); ok {
		s.limiteMP.Registrar429(cuentaID, s.ahora(), limite.Espera)
		return err
	}
	if err == nil {
		s.limiteMP.RegistrarExito(cuentaID)
	}
	s.anotarMP(ctx, cuentaID, err)
	return err
}

func (s *Servicio) tokenDevolucion(ctx context.Context, i dominio.IntentoCobro) (token registro.Secreto, err error) {
	if (i.Medio == dominio.MedioIntentoPoint && s.point == nil) || (i.Medio != dominio.MedioIntentoPoint && s.ordenes == nil) {
		return "", dominio.ErrMPSinConexion
	}
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		_, ok, err := s.repo.ObtenerCuenta(ctx, q, i.CuentaCobroID)
		switch {
		case err != nil:
			return err
		case !ok:
			return dominio.ErrCuentaNoExiste
		}
		token, err = s.repo.LeerTokenMP(ctx, q, i.CuentaCobroID)
		return err
	})
	return token, err
}

// ordenDevuelta consulta la orden. Un error de consulta, aunque sea un 400 o un 404, nunca es un rechazo de la
// devolución: no se sabe si salió.
func (s *Servicio) ordenDevuelta(ctx context.Context, i dominio.IntentoCobro, token registro.Secreto) (bool, error) {
	var devuelta bool
	var err error
	if i.Medio == dominio.MedioIntentoPoint {
		var r dominio.RespuestaTerminal
		r, err = s.point.Consultar(ctx, dominio.PedidoTerminalEstado{CuentaCobroID: i.CuentaCobroID, OrdenID: i.OrdenID,
			ClaveIdempotencia: i.ClaveIdempotencia, Token: token})
		devuelta = r.StatusMP == "refunded"
	} else {
		var o dominio.OrdenMP
		o, err = s.ordenes.ConsultarOrden(ctx, token, i.OrdenID)
		devuelta = o.Status == "refunded"
	}
	if errors.Is(err, dominio.ErrOrdenMPRechazada) {
		err = dominio.ErrMPSinConexion
	}
	return err == nil && devuelta, err
}

// pedirDevolucion pide la devolución total. Un Point que todavía no figura «refunded» queda en duda.
func (s *Servicio) pedirDevolucion(ctx context.Context, i dominio.IntentoCobro, token registro.Secreto) error {
	clave := dominio.ClaveDevolucionOrden(i.ClaveIdempotencia)
	if i.Medio == dominio.MedioIntentoPoint {
		r, err := s.point.Devolver(ctx, dominio.PedidoTerminalDevolucion{ClaveIdempotencia: clave,
			CuentaCobroID: i.CuentaCobroID, OrdenID: i.OrdenID, Token: token})
		if err == nil && r.Estado != dominio.TerminalDevuelto {
			return dominio.ErrMPSinConexion
		}
		return err
	}
	devolvedor, ok := s.ordenes.(dominio.ReembolsoOrdenes)
	if !ok {
		return dominio.ErrOrdenMPRechazada
	}
	return devolvedor.DevolverOrden(ctx, token, i.OrdenID, clave)
}
