package servicio

import (
	"context"
	"errors"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
)

type detalleSinVenta struct {
	VentaID       int64           `json:"venta_id"`
	NumeroTicket  int64           `json:"numero_ticket"`
	CuentaCobroID int64           `json:"cuenta_cobro_id"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	IDExterno     string          `json:"id_externo"`
	Motivo        string          `json:"motivo,omitempty"`
}

func (s *Servicio) publicarQR(i IntentoQR) {
	// Si nadie escucha, la pantalla lo lee con CobroQRActual.
	v := s.vistaQR(i)
	for k := range v.Candidatas {
		v.Candidatas[k].NombrePagador = "" // ADR 0100: el nombre no va en avisos
	}
	_ = s.avisadorQR.Publicar(avisoCobroQR, v)
	s.publicarCobroVisor(i)
}

// VisorQR es el mensaje WS cobro_visor: sin el nombre de la cuenta, mensajes ni datos del cliente.
type VisorQR struct {
	VentaID int64  `json:"venta_id"`
	Medio   string `json:"medio"`
	// Destino es el alias (o, sin alias, el CVU) mientras se espera una transferencia; si no, vacío.
	Destino       string          `json:"destino"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	Estado        string          `json:"estado"`
	VenceEn       time.Time       `json:"vence_en"`
}

func codigoDe(err error) string {
	if e, ok := errors.AsType[*dominio.Error](err); ok {
		return e.Codigo
	}
	return ""
}

// fallo anota una consulta sin respuesta y avisa al habilitarse Manual.
func (s *Servicio) fallo(i IntentoQR) {
	s.marcar(i.ID, func(m *marcaQR) { m.fallos++ })
	if s.marca(i.ID).fallos == fallosSinConexion {
		s.publicarQR(i)
	}
}

// margenVencida: pasado esto tras vence_en, una orden que sigue pendiente se
// cargó tarde (Mercado Pago ya habría vencido una normal) y se cancela.
const margenVencida = 30 * time.Second

// avanzar acerca un intento a su resultado. Actualiza i.
func (s *Servicio) avanzar(ctx context.Context, i *IntentoQR) error {
	if esTransferencia(*i) {
		return s.avanzarTransferencia(ctx, i)
	}
	if esPoint(*i) {
		return s.avanzarPoint(ctx, i)
	}
	if i.OrdenID == "" {
		o, err := s.enviarOrden(ctx, i, false)
		if err != nil || o == nil {
			return err
		}
		// Un envío tardío no puede dejar una orden vieja cargada en la caja.
		if i.Estado == intentoTimeout ||
			(i.Estado == intentoEsperando && o.Resultado == "" && s.reloj.Ahora().After(i.VenceEn)) {
			return s.cerrarPendiente(ctx, i, *o)
		}
		return nil
	}
	o, err := s.consultarOrden(ctx, *i)
	if err != nil {
		switch codigoDe(err) {
		case "":
			return err
		case "mp_limite":
			return nil // Mercado Pago pide esperar: no es un corte ni suma fallos
		}
		s.fallo(*i)
		return nil
	}
	s.marcar(i.ID, func(m *marcaQR) { m.fallos = 0 })
	if i.Estado == intentoTimeout || (o.Resultado == "" && s.reloj.Ahora().After(i.VenceEn.Add(margenVencida))) {
		return s.cerrarPendiente(ctx, i, o)
	}
	return s.aplicar(ctx, i, o)
}

// cerrarPendiente resuelve un Timeout o una orden vencida: si la orden sigue pendiente se cancela y
// se vuelve a consultar.
func (s *Servicio) cerrarPendiente(ctx context.Context, i *IntentoQR, o OrdenQR) error {
	if o.Resultado != "" {
		return s.aplicar(ctx, i, o)
	}
	err := s.cancelarYConsultar(ctx, i)
	if codigoDe(err) != "" {
		return nil // se reintenta en la próxima vuelta
	}
	return err
}

// cancelarYConsultar pide cancelar con la clave del intento y siempre consulta.
func (s *Servicio) cancelarYConsultar(ctx context.Context, i *IntentoQR) error {
	errCancelar := s.cancelarOrden(ctx, *i)
	if codigoDe(errCancelar) == "mp_limite" {
		return errCancelar // Mercado Pago pidió esperar: no se consulta a ciegas
	}
	o, err := s.consultarOrden(ctx, *i)
	if err != nil {
		switch codigoDe(err) {
		case "":
			return err
		case "mp_limite":
			return err
		}
		s.fallo(*i)
		return errMPNoResponde
	}
	if o.Resultado != "" {
		return s.aplicar(ctx, i, o)
	}
	if codigoDe(errCancelar) == "mp_orden_bloqueada" {
		return errCancelar
	}
	return errNoSeCancelo
}

// enviarOrden carga la orden (siempre la misma clave y el mismo cuerpo) y
// devuelve la orden si Mercado Pago contestó. Solo para intentos sin orden.
//
// primero es el envío de Iniciar. En cualquier otro puede haber quedado uno
// anterior sin respuesta (o un corte): un rechazo ya no prueba que no haya
// orden.
func (s *Servicio) enviarOrden(ctx context.Context, i *IntentoQR, primero bool) (*OrdenQR, error) {
	o, err := s.crearOrden(ctx, *i)
	if err == nil {
		hacia := i.Estado
		if hacia == intentoCreado {
			hacia = intentoEsperando
		}
		if err := s.cambiar(ctx, i, hacia, o.ID, ""); err != nil {
			return nil, err
		}
		s.marcar(i.ID, func(m *marcaQR) { m.fallos, m.envios = 0, 0 })
		s.publicarQR(*i)
		if i.Estado == intentoEsperando && o.Resultado != "" {
			return &o, s.aplicar(ctx, i, o)
		}
		return &o, nil
	}

	codigo := codigoDe(err)
	rechazo := codigo == "mp_orden_rechazada" || codigo == "mp_token_rechazado"
	switch {
	case codigo == "":
		return nil, err
	case i.Estado == intentoCreado && primero && rechazo:
		de, _ := errors.AsType[*dominio.Error](err)
		return nil, s.fallar(ctx, i, intentoRechazado, de.Mensaje)
	case i.Estado == intentoTimeout && (codigo == "mp_orden_rechazada" ||
		(codigo == "mp_clave_usada" && s.reloj.Ahora().After(i.VenceEn))):
		return nil, s.sinConfirmar(ctx, i)
	// R2-1: pasado vence_en + margen la orden ya venció en Mercado Pago y no
	// puede entrar un pago nuevo: se cierra aunque no haya respuesta o sea 429.
	case i.Estado == intentoTimeout && s.reloj.Ahora().After(i.VenceEn.Add(margenVencida)) &&
		(codigo == "mp_token_rechazado" || codigo == "no_disponible" || codigo == "mp_limite"):
		return nil, s.sinConfirmar(ctx, i)
	case codigo == "mp_limite":
		return nil, nil // no es rechazo ni envío fallido: se repite el mismo pedido cuando toque
	}
	s.marcar(i.ID, func(m *marcaQR) { m.envios++; m.fallos++ })
	if i.Estado == intentoCreado && (s.marca(i.ID).envios >= enviosMaximos || codigo == "mp_clave_usada" || rechazo) {
		if err := s.cambiar(ctx, i, intentoTimeout, "", ""); err != nil {
			return nil, err
		}
		s.publicarQR(*i)
	} else if s.marca(i.ID).fallos == fallosSinConexion {
		s.publicarQR(*i)
	}
	return nil, nil
}

func (s *Servicio) cambiar(ctx context.Context, i *IntentoQR, hacia, ordenID, respuesta string) error {
	ctx = context.WithoutCancel(ctx)
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return s.qr.CambiarIntento(ctx, tx, i.ID, i.Estado, hacia, ordenID, respuesta)
	})
	if err == nil {
		i.Estado = hacia
		if ordenID != "" {
			i.OrdenID = ordenID
		}
		if respuesta != "" {
			i.Respuesta = respuesta
		}
	}
	return err
}

// volverATicket devuelve a EnCurso la venta que esperaba el pago; si ya no
// esperaba (Manual), no hace nada. Con un tramo ya aprobado la venta sigue
// EsperandoPago (esperando el resto): este es el único camino a EnCurso (T-PC2-07).
func (s *Servicio) volverATicket(ctx context.Context, tx db.Ejecutor, ventaID int64) error {
	v, err := s.repo.LeerVentaPorID(ctx, tx, ventaID)
	if err != nil || v == nil || v.Estado != dominio.VentaEsperandoPago {
		return err
	}
	intentos, err := s.intentosDe(ctx, tx, ventaID)
	if err != nil || hayAprobado(intentos) {
		return err
	}
	if v.Estado, err = v.Estado.Aplicar(dominio.EvPagoFallido); err != nil {
		return err
	}
	return s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEsperandoPago)
}

// fallar cierra el intento sin cobro, guarda el motivo y devuelve el ticket.
func (s *Servicio) fallar(ctx context.Context, i *IntentoQR, hacia, motivo string) error {
	ctx = context.WithoutCancel(ctx)
	r := respuestaDe(*i)
	r.Motivo, r.Revisar = motivo, false
	respuesta, err := r.texto()
	if err != nil {
		return err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if err := s.qr.CambiarIntento(ctx, tx, i.ID, i.Estado, hacia, "", respuesta); err != nil {
			return err
		}
		return s.volverATicket(ctx, tx, i.VentaID)
	})
	if err != nil {
		return err
	}
	i.Estado, i.Respuesta = hacia, respuesta
	s.publicarQR(*i)
	return nil
}

// sinConfirmar cancela un intento del que no se puede saber si se pagó (un Timeout sin orden, o uno vencido con el token
// rechazado): se audita y queda el aviso para revisarlo a mano.
func (s *Servicio) sinConfirmar(ctx context.Context, i *IntentoQR) error {
	ctx = context.WithoutCancel(ctx)
	que := "cobro QR"
	if esPoint(*i) {
		que = "cobro con tarjeta"
	}
	aviso := "No pudimos confirmar el " + que + " de " + dinero.FormatearPantalla(i.MontoCentavos) + ": revisá en Mercado Pago."
	r := respuestaDe(*i)
	r.Motivo, r.Aviso, r.SinConfirmar = aviso, aviso, true
	respuesta, err := r.texto()
	if err != nil {
		return err
	}
	var vista PagoQRSinVenta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		v, err := s.repo.LeerVentaPorID(ctx, tx, i.VentaID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrNoExiste
		}
		if err := s.qr.CambiarIntento(ctx, tx, i.ID, i.Estado, intentoCancelado, "", respuesta); err != nil {
			return err
		}
		vista = vistaSinVenta(*i, v, i.MontoCentavos, aviso)
		if err := s.auditarQR(ctx, tx, AccionCobroQRSinConfirmar, v, *i, i.MontoCentavos, ""); err != nil {
			return err
		}
		return s.volverATicket(ctx, tx, i.VentaID)
	})
	if err != nil {
		return err
	}
	i.Estado, i.Respuesta = intentoCancelado, respuesta
	s.publicarQR(*i)
	_ = s.avisadorQR.Publicar(avisoSinVenta, vista)
	return nil
}

func (s *Servicio) auditarQR(ctx context.Context, tx db.Ejecutor, accion string, v *dominio.Venta, i IntentoQR,
	monto dinero.Centavos, idExterno string) error {
	return s.auditarQRMotivo(ctx, tx, accion, v, i, monto, idExterno, "")
}

func (s *Servicio) auditarQRMotivo(ctx context.Context, tx db.Ejecutor, accion string, v *dominio.Venta, i IntentoQR,
	monto dinero.Centavos, idExterno, motivo string) error {
	entID := v.ID
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID:     operador.ID(ctx, v.UsuarioID), // RN-21: quien lo hizo; los workers no traen operador
		DispositivoID: v.DispositivoID,
		Accion:        accion,
		Entidad:       entidadVenta,
		EntidadID:     &entID,
		Detalle: detalleSinVenta{VentaID: v.ID, NumeroTicket: v.NumeroTicket, CuentaCobroID: i.CuentaCobroID,
			MontoCentavos: monto, IDExterno: idExterno, Motivo: motivo},
	})
	return err
}

// aplicar lleva al intento el resultado de la orden.
func (s *Servicio) aplicar(ctx context.Context, i *IntentoQR, o OrdenQR) error {
	switch o.Resultado {
	case "":
		return nil
	case intentoAprobado:
		return s.cobrado(ctx, i, o)
	}
	mensaje := map[string]string{intentoVencido: mensajeVencido, intentoRechazado: "El pago fue devuelto",
		intentoCancelado: "El cobro se canceló."}[o.Resultado]
	if o.Resultado == intentoCancelado && s.reloj.Ahora().After(i.VenceEn) {
		mensaje = mensajeVencido
	}
	hacia := o.Resultado
	if i.Estado == intentoTimeout {
		hacia = intentoCancelado // 7.4: Timeout solo pasa a Aprobado o Cancelado
	}
	return s.fallar(ctx, i, hacia, mensaje)
}

// cobrado registra un pago de Mercado Pago en una sola transacción: aprueba el tramo de la
// venta que lo esperaba (y la confirma si con él queda cubierta) o, tras pasar a Manual, lo
// avisa (D6), lo vincula o lo marca sin venta (D1). Decide dentro de la transacción, releyendo
// el intento y la venta.
func (s *Servicio) cobrado(ctx context.Context, i *IntentoQR, o OrdenQR) error {
	if o.PagoID == "" {
		s.fallo(*i)
		return nil
	}
	ctx = context.WithoutCancel(ctx)
	idExterno := "mp:" + o.PagoID
	var res resolucionPago
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		res = resolucionPago{}
		cur, ok, err := s.qr.LeerIntento(ctx, tx, i.ID)
		if err != nil {
			return err
		}
		if !ok || !intentoAbierto(cur) {
			return nil // ya lo resolvió otra vuelta
		}
		v, err := s.repo.LeerVentaPorID(ctx, tx, cur.VentaID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrNoExiste
		}
		usado, err := s.qr.PagoExternoUsado(ctx, tx, idExterno)
		if err != nil {
			return err
		}
		recibido := respuestaDe(cur)
		recibido.Status, recibido.PagoID, recibido.MontoCentavos = "processed", o.PagoID, o.MontoCentavos
		res, err = s.resolverPago(ctx, tx, pagoLlegado{cur: cur, v: v, recibido: recibido, idExterno: idExterno,
			monto: o.MontoCentavos, coincide: o.MontoCentavos == cur.MontoCentavos, usado: usado})
		return err
	})
	if err != nil {
		return err
	}
	return s.publicarResolucion(i, res, "")
}

// publicarResolucion actualiza el intento en memoria y avisa a las pantallas tras resolver un pago.
func (s *Servicio) publicarResolucion(i *IntentoQR, res resolucionPago, ordenID string) error {
	if res.sinCobrar != nil {
		i.Respuesta = res.guardado
		_ = s.avisadorQR.Publicar(avisoPagado, *res.sinCobrar)
		return nil
	}
	if res.guardado == "" {
		return nil // ya estaba anotado
	}
	i.Estado, i.Respuesta = res.hacia, res.guardado
	if ordenID != "" {
		i.OrdenID = ordenID
	}
	if res.parcial {
		s.marcar(i.ID, func(m *marcaQR) { m.parcial, m.restante = true, res.restante })
	}
	if res.confirmada {
		s.outbox.Despertar()
	}
	s.publicarQR(*i)
	if res.confirmada && !s.ventaDeUnCelular(i.VentaID) {
		// La venta se confirmó sin pedido de caja: el visor vuelve a vacío (RF-52).
		s.avisarVisorVacio()
	}
	if res.sinVenta != nil {
		_ = s.avisadorQR.Publicar(avisoSinVenta, *res.sinVenta)
	}
	if res.cuotas != nil {
		_ = s.avisadorQR.Publicar(avisoCuotas, *res.cuotas)
	}
	return nil
}
