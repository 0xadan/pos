package servicio

import (
	"context"
	"errors"
	"strings"
	"sync"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// MedioPointCobro identifica el intento de cobro con terminal Mercado Pago Point.
const MedioPointCobro = "POINT"

var (
	errPointApagado      = &dominio.Error{Codigo: "no_disponible", Mensaje: "El cobro con Mercado Pago Point está apagado."}
	errPointSoloPorTotal = dominio.DatosInvalidos("El cobro con Point se hace por el total del ticket.")
)

// PedidoCobroPoint inicia un cobro integrado con Mercado Pago Point (RF-53).
type PedidoCobroPoint struct {
	CuentaCobroID int64
	MontoCentavos dinero.Centavos
	Cuotas        int
	RecargoPB     dinero.PuntosBasicos
	Imprimir      *bool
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
		abierta, err := s.repo.LeerEsperandoPago(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if abierta != nil {
			i, ok, err := s.qr.UltimoIntento(ctx, tx, abierta.ID)
			if err != nil {
				return err
			}
			if !ok || !esPoint(i) || i.CuentaCobroID != p.CuentaCobroID || p.Cuotas < 1 || p.RecargoPB < 0 {
				return dominio.ErrCobroEnCurso
			}
			recargo, err := dominio.CalcularRecargoCuotas(p.MontoCentavos, p.RecargoPB)
			if err != nil {
				return dominio.ErrCobroEnCurso
			}
			r := respuestaDe(i)
			if i.MontoCentavos != p.MontoCentavos+recargo || r.Cuotas != p.Cuotas || r.RecargoPB != p.RecargoPB {
				return dominio.ErrCobroEnCurso
			}
			intento, repetido = i, true
			return nil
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
		v, err := s.repo.LeerEnCurso(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if v == nil || !v.TieneItemsActivos() {
			return dominio.ErrTicketVacioCobro
		}
		if p.MontoCentavos != v.TotalFinalCentavos {
			return errPointSoloPorTotal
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
		if !cta.AdmiteTarjeta {
			return dominio.DatosInvalidos("Esa cuenta no admite cobros con tarjeta.")
		}
		if err := s.qr.CuentaPoint(ctx, tx, p.CuentaCobroID); err != nil {
			return err
		}
		if v.Estado, err = v.Estado.Aplicar(dominio.EvIniciarPagoIntegrado); err != nil {
			return err
		}
		if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEnCurso); err != nil {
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
	if codigo == "terminal_ocupada" || codigo == "mp_orden_rechazada" || codigo == "mp_token_rechazado" || codigo == "datos_invalidos" {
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
		hacia := intentoVencido
		if i.Estado == intentoTimeout {
			hacia = intentoCancelado
		}
		return s.fallarPoint(ctx, i, hacia, "El cobro venció.", "", "")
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
	if s.reloj.Ahora().After(i.VenceEn.Add(margenVencida)) && !r.CancelPendiente && i.OrdenID != "" {
		if err := s.cancelarYConsultarPoint(ctx, i); codigoDe(err) != "" {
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
	err := s.cancelarYConsultarPoint(ctx, i)
	if propio := errSiNoCoincide(*i); propio != nil {
		return propio
	}
	return err
}

func (s *Servicio) cancelarYConsultarPoint(ctx context.Context, i *IntentoQR) error {
	resCan, errCancelar := s.cancelarPoint(ctx, *i)
	if codigoDe(errCancelar) == "mp_limite" {
		return errCancelar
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
	if !s.vistaQR(*i).SinConexion && !r.RequiereAccion {
		return errMPSiResponde
	}
	o, err := s.consultarPoint(ctx, *i)
	if err == nil {
		if o.OrdenID != "" && i.OrdenID == "" {
			_ = s.cambiar(ctx, i, i.Estado, o.OrdenID, "")
		}
		if o.Resultado == intentoAprobado {
			return s.aplicarPoint(ctx, i, o)
		}
	}
	ctx = context.WithoutCancel(ctx)
	r.Motivo = "Cobro Point pasado a carga manual."
	r.Revisar = false
	r.RequiereAccion = false
	r.CancelPendiente = false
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
		estadoActual := i.Estado
		if estadoActual == intentoCreado {
			if err := s.qr.CambiarIntento(ctx, tx, i.ID, intentoCreado, intentoTimeout, "", ""); err != nil {
				return err
			}
			estadoActual = intentoTimeout
		}
		if err := s.qr.CambiarIntento(ctx, tx, i.ID, estadoActual, intentoCancelado, o.OrdenID, respuesta); err != nil {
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
	i.Estado, i.Respuesta = intentoCancelado, respuesta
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
		intentoVencido:   "El cobro venció.",
		intentoRechazado: "La terminal rechazó el cobro.",
		intentoCancelado: "El cobro se canceló.",
	}[o.Resultado]
	if o.Mensaje != "" && o.Resultado == intentoRechazado {
		mensaje = o.Mensaje
	}
	if o.Resultado == intentoCancelado && s.reloj.Ahora().After(i.VenceEn) {
		mensaje = "El cobro venció."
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
	var (
		hacia      = intentoAprobado
		confirmada bool
		guardado   string
	)
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		v, err := s.repo.LeerVentaPorID(ctx, tx, i.VentaID)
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
		coincide := o.MontoCentavos <= 0 || o.MontoCentavos == i.MontoCentavos
		montoRecibido := o.MontoCentavos
		if montoRecibido <= 0 {
			montoRecibido = i.MontoCentavos
		}
		recibido := respuestaDe(*i)
		recibido.Status = "processed"
		recibido.PagoID = o.PagoID
		recibido.MontoCentavos = montoRecibido
		recibido.RequiereAccion = false
		recibido.CancelPendiente = false

		if v.Estado != dominio.VentaEsperandoPago || usado || !coincide {
			hacia = intentoTimeout
			if recibido.Revisar {
				return nil
			}
			recibido.Revisar = true
			switch {
			case usado:
				recibido.Motivo = "Ese pago de Mercado Pago ya está en otra venta. Revisalo en Mercado Pago."
			case !coincide:
				recibido.Motivo = noCoincide(o.MontoCentavos, i.MontoCentavos)
			default:
				recibido.Motivo = "La venta ya no esperaba este cobro Point. Revisalo en Mercado Pago."
			}
			if err := s.auditarQR(ctx, tx, AccionPagoQRNoCoincide, v, *i, montoRecibido, idExterno); err != nil {
				return err
			}
			if guardado, err = recibido.texto(); err != nil {
				return err
			}
			return s.qr.CambiarIntento(ctx, tx, i.ID, i.Estado, hacia, o.OrdenID, guardado)
		}

		if err := s.confirmarPoint(ctx, tx, v, *i, o, idExterno); err != nil {
			return err
		}
		confirmada = true
		recibido.Revisar = false
		recibido.Motivo = ""
		if guardado, err = recibido.texto(); err != nil {
			return err
		}
		estadoActual := i.Estado
		if estadoActual == intentoCreado {
			if err := s.qr.CambiarIntento(ctx, tx, i.ID, intentoCreado, intentoEsperando, o.OrdenID, ""); err != nil {
				return err
			}
			estadoActual = intentoEsperando
		}
		return s.qr.CambiarIntento(ctx, tx, i.ID, estadoActual, intentoAprobado, o.OrdenID, guardado)
	})
	if err != nil {
		return err
	}
	if guardado == "" {
		return nil
	}
	i.Estado, i.Respuesta = hacia, guardado
	if o.OrdenID != "" {
		i.OrdenID = o.OrdenID
	}
	if confirmada {
		s.outbox.Despertar()
	}
	s.publicarQR(*i)
	return nil
}

func (s *Servicio) confirmarPoint(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, i IntentoQR, o OrdenPoint, idExterno string) error {
	turnoID, err := s.turno.ExigirTurnoAbierto(ctx, tx)
	if err != nil {
		return err
	}
	ahora := s.ahora()
	rec := respuestaDe(i)
	if rec.RecargoCentavos > 0 {
		cuotas := rec.Cuotas
		if cuotas < 1 {
			cuotas = o.Cuotas
		}
		itemAjuste, err := v.AgregarRecargoCobro(rec.RecargoCentavos, cuotas, ahora)
		if err != nil {
			return err
		}
		if _, err := s.repo.InsertarItem(ctx, tx, itemAjuste); err != nil {
			return err
		}
		if err := s.repo.ActualizarTotalesEnCobro(ctx, tx, *v); err != nil {
			return err
		}
	}
	if v.Estado, err = v.Estado.Aplicar(dominio.EvConfirmarIntegrado); err != nil {
		return err
	}
	v.FechaHora = ahora
	if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEsperandoPago); err != nil {
		return err
	}

	tramo := dominio.TramoCobro{
		Medio:         dominio.MedioTarjeta,
		MontoCentavos: i.MontoCentavos,
		CuentaCobroID: &i.CuentaCobroID,
	}
	if m := strings.TrimSpace(o.MarcaTarjeta); m != "" {
		tramo.MarcaTarjeta = &m
	}
	if o.Ultimos4 != nil && strings.TrimSpace(*o.Ultimos4) != "" {
		u := strings.TrimSpace(*o.Ultimos4)
		tramo.Ultimos4 = &u
	}
	cuotasPago := o.Cuotas
	if cuotasPago < 1 && rec.Cuotas > 0 {
		cuotasPago = rec.Cuotas
	}
	if cuotasPago > 0 {
		tramo.Cuotas = &cuotasPago
	}
	if l := strings.TrimSpace(o.Lote); l != "" {
		tramo.Lote = &l
	}
	if c := strings.TrimSpace(o.Cupon); c != "" {
		tramo.Cupon = &c
	}

	if _, err := s.cobros.RegistrarCobroVenta(ctx, tx, RegistroCobroVenta{
		VentaID:            v.ID,
		TurnoID:            turnoID,
		UsuarioID:          v.UsuarioID,
		ClienteID:          v.ClienteID,
		TotalFinalCentavos: v.TotalFinalCentavos,
		Tramos:             []dominio.TramoCobro{tramo},
		Integrado:          &CobroIntegrado{IntentoID: i.ID, IDExterno: idExterno},
	}); err != nil {
		return err
	}
	confirmadaEn := v.FechaHora.UTC()
	_, err = s.outbox.Publicar(ctx, tx, EventoVentaConfirmada, payloadVentaConfirmada{
		VentaID:        v.ID,
		NumeroTicket:   v.NumeroTicket,
		TurnoID:        turnoID,
		DispositivoID:  v.DispositivoID,
		Imprimir:       i.Imprimir,
		FacturarManual: v.FacturarManual,
		ConfirmadaEn:   &confirmadaEn,
	})
	return err
}
