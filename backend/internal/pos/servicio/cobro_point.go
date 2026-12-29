package servicio

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// MedioPointCobro identifica el intento de cobro con terminal Mercado Pago Point.
const MedioPointCobro = "POINT"

var (
	errPointApagado = &dominio.Error{Codigo: "no_disponible", Mensaje: "El cobro con Mercado Pago Point está apagado."}
)

// PedidoCobroPoint inicia un cobro integrado con Mercado Pago Point (RF-53).
type PedidoCobroPoint struct {
	// VentaID es la venta que la pantalla estaba cobrando (N-39). nil = el ticket abierto, sin comprobar.
	VentaID *int64
	// TotalVisto es el total del ticket que se veía al confirmar (M6). nil = sin comprobar.
	TotalVisto    *dinero.Centavos
	CuentaCobroID int64
	MontoCentavos dinero.Centavos
	Cuotas        int
	RecargoPB     dinero.PuntosBasicos
	// RecargoPedido es el recargo que mandó la pantalla (nil: el de la tabla) y ErrorRecargo lo que dijo la
	// tabla vigente. Al repetir el pedido con el cobro abierto no importan: vuelve el mismo cobro.
	RecargoPedido *int64
	ErrorRecargo  error
	Imprimir      *bool
	// Receptor y ConfirmoRubro: validación al abrir el cobro (T-PC3-05, RN-09, RF-54).
	Receptor      *ReceptorPedido
	ConfirmoRubro bool
}

// OrdenPoint es el resultado normalizado que devuelve el puerto Point.
type OrdenPoint struct {
	OrdenID              string
	Resultado            string
	PagoID               string
	IDExterno            string
	MontoCentavos        dinero.Centavos
	StatusMP             string
	CancelacionPendiente bool
	RequiereAccion       bool
	MarcaTarjeta         string
	Ultimos4             *string
	Cuotas               int
	Lote                 string
	Cupon                string
	Mensaje              string
}

func esPoint(i IntentoQR) bool { return i.Medio == MedioPointCobro }

// IniciarCobroPoint valida flags, cuenta, terminal y recargo, guarda el intento
// en Creado sin tocar item_venta y envía la orden a Point fuera de la tx (RF-53, RN-03, RN-08).
func (s *Servicio) IniciarCobroPoint(ctx context.Context, p PedidoCobroPoint) (CobroQR, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return CobroQR{}, err
	}
	if s.qr == nil {
		return CobroQR{}, errPointApagado
	}
	var (
		intento  IntentoQR
		repetido bool
		tomado   *sync.Mutex
	)
	defer func() {
		if tomado != nil {
			tomado.Unlock()
		}
	}()
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if tomado != nil {
			tomado.Unlock()
			tomado = nil
		}
		v, intentos, rep, err := s.ventaDelTramo(ctx, tx, disp.ID, func(i IntentoQR) bool {
			if !esPoint(i) || i.CuentaCobroID != p.CuentaCobroID {
				return false
			}
			r := respuestaDe(i)
			return r.Cuotas == p.Cuotas && i.MontoCentavos-r.RecargoCentavos == p.MontoCentavos &&
				(p.RecargoPedido == nil || dinero.PuntosBasicos(*p.RecargoPedido) == r.RecargoPB)
		})
		if err != nil {
			return err
		}
		if err := pedidoDeOtraVenta(p.VentaID, p.TotalVisto, v, rep); err != nil {
			return err
		}
		if rep != nil {
			intento, repetido = *rep, true
			return nil
		}
		if p.ErrorRecargo != nil {
			return p.ErrorRecargo
		}
		cfg := s.configQR()
		if !cfg.Integrado || !cfg.Point {
			return errPointApagado
		}
		if p.Cuotas < 1 {
			return dominio.DatosInvalidos("Las cuotas tienen que ser al menos 1.")
		}
		if p.RecargoPB < 0 {
			return dominio.DatosInvalidos("El recargo por cuotas no puede ser negativo.")
		}
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		if v == nil || !v.TieneItemsActivos() {
			return dominio.ErrTicketVacioCobro
		}
		recargo, err := dominio.CalcularRecargoCuotas(p.MontoCentavos, p.RecargoPB)
		if err != nil {
			return err
		}
		montoTotal := p.MontoCentavos + recargo
		cta, ok, err := s.pagos.ObtenerCuenta(ctx, tx, p.CuentaCobroID)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.DatosInvalidos("Esa cuenta de cobro no existe.")
		}
		if !cta.Activo {
			return dominio.DatosInvalidos("Esa cuenta de cobro está dada de baja.")
		}
		if !cta.AdmiteTarjeta || cta.SinPoint {
			return dominio.DatosInvalidos("Esa cuenta no admite cobros con tarjeta.")
		}
		if err := s.exigirSinEspera(p.CuentaCobroID); err != nil {
			return err
		}
		tramo := dominio.TramoCobro{Medio: dominio.MedioTarjeta, MontoCentavos: p.MontoCentavos, CuentaCobroID: &p.CuentaCobroID}
		if err := s.validarTramo(ctx, tx, v, intentos, tramo); err != nil {
			return err
		}
		if err := s.aperturaIntegrada(ctx, tx, v, p.CuentaCobroID, montoTotal, p.Receptor, p.ConfirmoRubro); err != nil {
			return err
		}
		if err := s.qr.CuentaPoint(ctx, tx, p.CuentaCobroID); err != nil {
			return err
		}
		if err := s.iniciarPagoIntegrado(ctx, tx, v); err != nil {
			return err
		}
		respJSON, err := respuestaIntento{
			Cuotas:          p.Cuotas,
			RecargoPB:       p.RecargoPB,
			RecargoCentavos: recargo,
		}.texto()
		if err != nil {
			return err
		}
		modo, porDefecto := s.impresion()
		intento, err = s.qr.CrearIntentoPoint(ctx, tx, v.ID, p.CuentaCobroID, montoTotal, cfg.Vencimiento,
			dominio.ResolverImpresion(modo, porDefecto, p.Imprimir), respJSON)
		if err != nil {
			return err
		}
		tomado = s.poller.lock(intento.ID)
		tomado.Lock()
		return nil
	})
	if err != nil {
		return CobroQR{}, err
	}
	if !repetido {
		if s.coordMP != nil {
			mc := s.coordMP.LockCuenta(intento.CuentaCobroID)
			mc.Lock()
			defer mc.Unlock()
		}
		if err := s.enviarPoint(ctx, &intento, true); err != nil {
			return CobroQR{}, err
		}
	}
	return s.vistaQR(intento), nil
}

func (s *Servicio) cobrarPoint(ctx context.Context, i IntentoQR) (OrdenPoint, error) {
	o, err := s.qr.CobrarPoint(ctx, i.ID, respuestaDe(i).Cuotas)
	s.anotarMP(i, err)
	return o, err
}

func (s *Servicio) consultarPoint(ctx context.Context, i IntentoQR) (OrdenPoint, error) {
	o, err := s.qr.ConsultarPoint(ctx, i.ID, respuestaDe(i).Cuotas)
	s.anotarMP(i, err)
	return o, err
}

func (s *Servicio) cancelarPoint(ctx context.Context, i IntentoQR) (OrdenPoint, error) {
	o, err := s.qr.CancelarPoint(ctx, i.ID)
	s.anotarMP(i, err)
	return o, err
}

func (s *Servicio) enviarPoint(ctx context.Context, i *IntentoQR, primero bool) error {
	// Un reenvío sin saber qué pasó con el anterior (la PC se apagó al mandarlo): un rechazo ya no prueba que no haya
	// una orden viva en la terminal. Tras un 429 sí: Mercado Pago no la había tomado.
	enDuda := !primero && !s.marca(i.ID).sinOrden
	s.marcar(i.ID, func(m *marcaQR) { m.sinOrden = false }) // vale solo el último envío
	o, err := s.cobrarPoint(ctx, *i)
	if err == nil {
		s.marcar(i.ID, func(m *marcaQR) { m.fallos, m.envios = 0, 0 })
		if o.Resultado != "" {
			if err := s.cambiar(ctx, i, intentoEsperando, o.OrdenID, ""); err != nil {
				return err
			}
			return s.aplicarPoint(ctx, i, o)
		}
		var respText string
		if o.RequiereAccion {
			r := respuestaDe(*i)
			r.RequiereAccion = true
			if respText, err = r.texto(); err != nil {
				return err
			}
		}
		if err := s.cambiar(ctx, i, intentoEsperando, o.OrdenID, respText); err != nil {
			return err
		}
		s.publicarQR(*i)
		return nil
	}

	codigo := codigoDe(err)
	if codigo == "" {
		return err
	}
	if !enDuda && (codigo == "terminal_ocupada" || codigo == "mp_orden_rechazada" || codigo == "mp_token_rechazado" || codigo == "datos_invalidos") {
		if n := respuestaDe(*i).Cuotas; codigo == "mp_orden_rechazada" && n >= 2 {
			err = dominio.ErrCuotasNoAceptadas(n)
		}
		de, _ := errors.AsType[*dominio.Error](err)
		if fallarErr := s.fallarPoint(ctx, i, intentoRechazado, de.Mensaje, "", o.StatusMP); fallarErr != nil {
			return fallarErr
		}
		if primero {
			return err
		}
		return nil
	}
	if codigo == "mp_limite" {
		s.marcar(i.ID, func(m *marcaQR) { m.sinOrden = true }) // Mercado Pago no la tomó: no hay nada que revisar
		return nil
	}
	// Timeout o corte en Cobrar (CP-22): pasa a Timeout para recuperar por Consultar sin segundo Cobrar.
	s.marcar(i.ID, func(m *marcaQR) { m.envios++; m.fallos++ })
	if i.Estado == intentoCreado {
		if err := s.cambiar(ctx, i, intentoTimeout, "", ""); err != nil {
			return err
		}
		s.publicarQR(*i)
	} else if s.marca(i.ID).fallos == fallosSinConexion {
		s.publicarQR(*i)
	}
	return nil
}

func (s *Servicio) avanzarPoint(ctx context.Context, i *IntentoQR) error {
	if i.OrdenID == "" && s.reloj.Ahora().After(i.VenceEn.Add(margenVencida)) {
		if i.Estado == intentoCreado && s.marca(i.ID).sinOrden {
			return s.fallarPoint(ctx, i, intentoVencido, mensajeVencido, "", "")
		}
		// La orden pudo haber llegado a la terminal, también en Creado (la PC se apagó al mandarla): no se sabe si se pagó.
		return s.cerrarSinSaber(ctx, i)
	}
	if i.Estado == intentoCreado && i.OrdenID == "" && s.marca(i.ID).envios == 0 {
		return s.enviarPoint(ctx, i, false)
	}
	o, err := s.consultarPoint(ctx, *i)
	if err != nil {
		switch codigoDe(err) {
		case "":
			return err
		case "mp_limite":
			return nil
		}
		s.fallo(*i)
		return nil
	}
	recuperada := s.marca(i.ID).fallos >= fallosSinConexion
	s.marcar(i.ID, func(m *marcaQR) { m.fallos = 0 })

	if o.OrdenID != "" && i.OrdenID == "" {
		if err := s.cambiar(ctx, i, i.Estado, o.OrdenID, ""); err != nil {
			return err
		}
	}
	if o.Resultado != "" {
		return s.aplicarPoint(ctx, i, o)
	}
	r := respuestaDe(*i)
	pasadoAMano := i.Estado == intentoTimeout && r.PasadoManual
	if (pasadoAMano || s.reloj.Ahora().After(i.VenceEn.Add(margenVencida))) && !r.CancelPendiente && i.OrdenID != "" {
		if err := s.cancelarYConsultarPoint(ctx, i, false); codigoDe(err) != "" {
			return nil
		} else {
			return err
		}
	}
	if r.RequiereAccion != o.RequiereAccion || r.CancelPendiente != o.CancelacionPendiente {
		r.RequiereAccion = o.RequiereAccion
		r.CancelPendiente = o.CancelacionPendiente
		respText, err := r.texto()
		if err != nil {
			return err
		}
		if err := s.cambiar(ctx, i, i.Estado, o.OrdenID, respText); err != nil {
			return err
		}
		s.publicarQR(*i)
		return nil
	}
	if recuperada {
		s.publicarQR(*i)
	}
	return nil
}

func (s *Servicio) cancelarPointFlow(ctx context.Context, i *IntentoQR) error {
	if err := errSiNoCoincide(*i); err != nil {
		return err
	}
	if err := s.exigirSinEspera(i.CuentaCobroID); err != nil {
		return err
	}
	if i.OrdenID == "" {
		o, err := s.consultarPoint(ctx, *i)
		if err != nil {
			if codigoDe(err) == "mp_limite" || codigoDe(err) == "" {
				return err
			}
			s.fallo(*i)
			return errMPNoResponde
		}
		if o.OrdenID != "" {
			if err := s.cambiar(ctx, i, i.Estado, o.OrdenID, ""); err != nil {
				return err
			}
		}
		if o.Resultado != "" {
			return s.aplicarPoint(ctx, i, o)
		}
		if i.OrdenID == "" {
			return errMPNoResponde
		}
	}
	err := s.cancelarYConsultarPoint(ctx, i, true)
	if propio := errSiNoCoincide(*i); propio != nil {
		return propio
	}
	return err
}

// manual: la pidió el cajero; no cuenta contra el tope ni queda bloqueada por él.
func (s *Servicio) cancelarYConsultarPoint(ctx context.Context, i *IntentoQR, manual bool) error {
	var resCan OrdenPoint
	var errCancelar error
	if !manual && s.marca(i.ID).cancelaciones >= TopeCancelacionesPoint {
		// Tope agotado: no se insiste con la cancelación. La cuenta queda sin cobro integrado
		// hasta que Mercado Pago conteste (ADR 0035); se avisa una sola vez.
		if !s.marca(i.ID).cancelAgotada {
			s.marcar(i.ID, func(m *marcaQR) { m.cancelAgotada = true })
			slog.WarnContext(ctx, "se agotaron los pedidos de cancelación de la orden Point; la cuenta sigue sin cobro integrado hasta que Mercado Pago conteste",
				"intento_id", i.ID, "cuenta_cobro_id", i.CuentaCobroID, "pedidos", TopeCancelacionesPoint)
		}
		errCancelar = errNoSeCancelo
	} else {
		resCan, errCancelar = s.cancelarPoint(ctx, *i)
		switch {
		case codigoDe(errCancelar) == "mp_limite": // el 429 no cuenta: no se pidió nada
			return errCancelar
		case errCancelar == nil: // Mercado Pago contestó válido: se reinicia el contador
			s.marcar(i.ID, func(m *marcaQR) { m.cancelaciones, m.cancelAgotada = 0, false })
		case !manual:
			s.marcar(i.ID, func(m *marcaQR) { m.cancelaciones++ })
		}
	}
	o, err := s.consultarPoint(ctx, *i)
	if err != nil {
		switch codigoDe(err) {
		case "", "mp_limite":
			return err
		}
		s.fallo(*i)
		return errMPNoResponde
	}
	s.marcar(i.ID, func(m *marcaQR) { m.fallos = 0 })
	if o.Resultado != "" {
		return s.aplicarPoint(ctx, i, o)
	}
	if resCan.CancelacionPendiente || o.CancelacionPendiente {
		r := respuestaDe(*i)
		r.CancelPendiente = true
		r.RequiereAccion = o.RequiereAccion
		respText, err := r.texto()
		if err != nil {
			return err
		}
		if err := s.cambiar(ctx, i, i.Estado, o.OrdenID, respText); err != nil {
			return err
		}
		s.publicarQR(*i)
		return nil
	}
	if codigoDe(errCancelar) == "mp_orden_bloqueada" {
		return errCancelar
	}
	return errNoSeCancelo
}

func (s *Servicio) pasarPointAManual(ctx context.Context, i *IntentoQR) error {
	r := respuestaDe(*i)
	if !s.vistaQR(*i).SinConexion && !r.RequiereAccion && !r.Revisar {
		return errMPSiResponde
	}
	// RN-14: se consulta antes de pasar a mano. Una orden ya cerrada se resuelve como siempre.
	// Con un pago que no coincide (Revisar) ya se consultó y quedó anotado: se conserva Revisar.
	var o OrdenPoint
	var err error
	if !r.Revisar {
		o, err = s.consultarPoint(ctx, *i)
	}
	if err == nil && !r.Revisar {
		if o.OrdenID != "" && i.OrdenID == "" {
			// Si falla se guarda igual abajo, con el pase a mano.
			if err := s.cambiar(ctx, i, i.Estado, o.OrdenID, ""); err != nil {
				slog.Warn("cobro Point: no se pudo anotar la orden antes de pasarlo a mano", "intento_id", i.ID, "error", err)
			}
		}
		if o.Resultado != "" {
			return s.aplicarPoint(ctx, i, o)
		}
	}
	ctx = context.WithoutCancel(ctx)
	r.Motivo = "Cobro Point pasado a carga manual."
	r.RequiereAccion = false
	r.CancelPendiente = false
	r.PasadoManual = true
	respuesta, err := r.texto()
	if err != nil {
		return err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		v, err := s.repo.LeerVentaPorID(ctx, tx, i.VentaID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrNoExiste
		}
		if err := s.qr.CambiarIntento(ctx, tx, i.ID, i.Estado, intentoTimeout, o.OrdenID, respuesta); err != nil {
			return err
		}
		if err := s.auditarQR(ctx, tx, AccionCobroPointManual, v, *i, i.MontoCentavos, ""); err != nil {
			return err
		}
		return s.volverATicket(ctx, tx, i.VentaID)
	})
	if err != nil {
		return err
	}
	i.Estado, i.Respuesta = intentoTimeout, respuesta
	if o.OrdenID != "" && i.OrdenID == "" {
		i.OrdenID = o.OrdenID
	}
	s.publicarQR(*i)
	return nil
}

func (s *Servicio) aplicarPoint(ctx context.Context, i *IntentoQR, o OrdenPoint) error {
	switch o.Resultado {
	case "":
		return nil
	case intentoAprobado:
		return s.cobradoPoint(ctx, i, o)
	}
	mensaje := map[string]string{
		intentoVencido:   mensajeVencido,
		intentoRechazado: "La terminal rechazó el cobro.",
		intentoCancelado: "El cobro se canceló.",
	}[o.Resultado]
	if o.Mensaje != "" && o.Resultado == intentoRechazado {
		mensaje = o.Mensaje
	}
	if o.Resultado == intentoCancelado && s.reloj.Ahora().After(i.VenceEn) {
		mensaje = mensajeVencido
	}
	hacia := o.Resultado
	if i.Estado == intentoTimeout {
		hacia = intentoCancelado
	}
	return s.fallarPoint(ctx, i, hacia, mensaje, o.OrdenID, o.StatusMP)
}

func (s *Servicio) fallarPoint(ctx context.Context, i *IntentoQR, hacia, motivo, ordenID, statusMP string) error {
	ctx = context.WithoutCancel(ctx)
	r := respuestaDe(*i)
	r.Motivo = motivo
	r.Revisar = false
	r.RequiereAccion = false
	r.CancelPendiente = false
	if statusMP != "" {
		r.Status = statusMP
	}
	respuesta, err := r.texto()
	if err != nil {
		return err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		estadoActual := i.Estado
		if estadoActual == intentoCreado && hacia != intentoRechazado && hacia != intentoTimeout {
			if err := s.qr.CambiarIntento(ctx, tx, i.ID, intentoCreado, intentoEsperando, ordenID, ""); err != nil {
				return err
			}
			estadoActual = intentoEsperando
		}
		if err := s.qr.CambiarIntento(ctx, tx, i.ID, estadoActual, hacia, ordenID, respuesta); err != nil {
			return err
		}
		return s.volverATicket(ctx, tx, i.VentaID)
	})
	if err != nil {
		return err
	}
	i.Estado, i.Respuesta = hacia, respuesta
	if ordenID != "" {
		i.OrdenID = ordenID
	}
	s.publicarQR(*i)
	return nil
}

func (s *Servicio) cobradoPoint(ctx context.Context, i *IntentoQR, o OrdenPoint) error {
	idExterno := o.IDExterno
	if idExterno == "" && o.PagoID != "" {
		idExterno = "mp:" + o.PagoID
	}
	if idExterno == "" {
		s.fallo(*i)
		return nil
	}
	ctx = context.WithoutCancel(ctx)
	var res resolucionPago
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		res = resolucionPago{}
		// Todo se decide acá adentro: una segunda entrega del mismo pago (otra vuelta, otro
		// servicio tras un reinicio) encuentra el intento ya resuelto y no hace nada.
		cur, ok, err := s.qr.LeerIntento(ctx, tx, i.ID)
		if err != nil {
			return err
		}
		if !ok || !intentoAbierto(cur) {
			return nil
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
		montoRecibido := o.MontoCentavos
		if montoRecibido <= 0 {
			montoRecibido = cur.MontoCentavos
		}
		recibido := respuestaDe(cur)
		pedido := recibido
		recibido.Status = "processed"
		recibido.PagoID = o.PagoID
		recibido.MontoCentavos = montoRecibido
		recibido.RequiereAccion = false
		recibido.CancelPendiente = false
		recibido.Tarjeta = tarjetaDe(o, pedido)
		cuotas := pedido.Cuotas
		if cuotas < 1 {
			cuotas = o.Cuotas
		}
		res, err = s.resolverPago(ctx, tx, pagoLlegado{cur: cur, v: v, recibido: recibido, idExterno: idExterno,
			monto: montoRecibido, coincide: o.MontoCentavos <= 0 || o.MontoCentavos == cur.MontoCentavos, usado: usado,
			ordenID: o.OrdenID, recargo: pedido.RecargoCentavos, cuotas: cuotas, cuotasPagadas: o.Cuotas})
		return err
	})
	if err != nil {
		return err
	}
	return s.publicarResolucion(i, res, o.OrdenID)
}

// tarjetaDe junta los datos de la tarjeta que informó la terminal; las cuotas del pedido
// valen si la terminal no las informa.
func tarjetaDe(o OrdenPoint, pedido respuestaIntento) *tarjetaIntento {
	t := tarjetaIntento{Marca: strings.TrimSpace(o.MarcaTarjeta), Cuotas: o.Cuotas,
		Lote: strings.TrimSpace(o.Lote), Cupon: strings.TrimSpace(o.Cupon)}
	if o.Ultimos4 != nil {
		t.Ultimos4 = strings.TrimSpace(*o.Ultimos4)
	}
	if t.Cuotas < 1 && pedido.Cuotas > 0 {
		t.Cuotas = pedido.Cuotas
	}
	if t == (tarjetaIntento{}) {
		return nil
	}
	return &t
}
