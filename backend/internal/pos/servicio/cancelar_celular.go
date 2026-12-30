package servicio

import (
	"context"
	"fmt"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

// Lo de los celulares en la caja (T-AND1-02): lo que se cobra desde uno no abre el cajón, no imprime solo y no toca el
// visor, y la PC puede cancelar la venta que uno dejó a medio hacer.

var (
	errVentaNoEsDeCelular = &dominio.Error{Codigo: "venta_no_encontrada", Mensaje: "Esa venta ya no está abierta en un celular."}
	errVentaYaCobrada     = &dominio.Error{Codigo: "venta_ya_cobrada", Mensaje: "El pago llegó: la venta quedó cobrada."}
	errMPNoContesta       = &dominio.Error{Codigo: "mp_no_contesta", Mensaje: "Mercado Pago no contesta. No sabemos si pagó."}
)

// desdeCelular dice si el pedido viene de un celular vinculado.
func desdeCelular(ctx context.Context) bool {
	d, ok := sesion.DispositivoDe(ctx)
	return ok && d.Tipo == sesion.TipoPWA
}

// ventaDeUnCelular dice si la venta es de un celular, para lo que corre sin pedido (el poller). Si no se puede leer,
// dice que sí: es preferible no avisar al visor que pisar el ticket de la caja.
func (s *Servicio) ventaDeUnCelular(ventaID int64) bool {
	var es bool
	err := s.base.EnLectura(context.Background(), func(q db.Ejecutor) (err error) {
		_, es, err = s.repo.CelularDeVenta(context.Background(), q, ventaID)
		return err
	})
	return err != nil || es
}

// PedidoCancelarCelular: CancelarCobro cancela también el cobro que el celular esté esperando; CancelarIgual cancela
// igual si Mercado Pago no contesta (queda pasado a mano) o informa un pago que no coincide (queda «sin venta»).
type PedidoCancelarCelular struct {
	Motivo        string
	CancelarCobro bool
	CancelarIgual bool
}

// cierreDeCobro es cómo tiene que quedar el intento en la misma transacción que cancela la venta.
type cierreDeCobro struct {
	intentoID int64
	hacia     string
	respuesta string
	// pagoNoCoincide: hacia y respuesta no se usan; el pago se resuelve como «sin venta» con la venta ya cancelada.
	pagoNoCoincide bool
}

// CancelarTicketCelular cancela desde la PC la venta abierta en un celular (RF-33, RN-21). Mercado Pago se consulta
// siempre fuera de transacción (RN-03, CP-36); el cobro y la venta se cancelan juntos, releyendo todo.
func (s *Servicio) CancelarTicketCelular(ctx context.Context, ventaID int64, p PedidoCancelarCelular) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}
	// El motivo se valida antes de tocar Mercado Pago.
	if err := (&dominio.Venta{Estado: dominio.VentaEnCurso}).CancelarConMotivo(p.Motivo, s.ahora()); err != nil {
		return dominio.Venta{}, err
	}
	ctx = context.WithoutCancel(ctx)

	var cobro *IntentoQR
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		v, _, err := s.ventaACancelar(ctx, q, ventaID)
		if err != nil {
			return err
		}
		cobro, err = s.cobroACancelar(ctx, q, v)
		return err
	})
	if err != nil {
		return dominio.Venta{}, err
	}

	var cierre *cierreDeCobro
	if cobro != nil {
		if !p.CancelarCobro {
			return dominio.Venta{}, errCobroDeCelular(*cobro)
		}
		// Los mismos candados y en el mismo orden que la caja y el poller.
		m := s.poller.lock(cobro.ID)
		m.Lock()
		defer m.Unlock()
		if s.coordMP != nil {
			mc := s.coordMP.LockCuenta(cobro.CuentaCobroID)
			mc.Lock()
			defer mc.Unlock()
		}
		var (
			i  IntentoQR
			ok bool
		)
		err = s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
			i, ok, err = s.qr.LeerIntento(ctx, q, cobro.ID)
			return err
		})
		if err != nil {
			return dominio.Venta{}, err
		}
		if ok && abiertoActivo(i) {
			// Sin el operador de la PC, como el poller: un pago que entró es de quien vendió en el celular.
			if cierre, err = s.cerrarCobroDeCelular(context.Background(), &i, p.CancelarIgual); err != nil {
				return dominio.Venta{}, err
			}
			cobro = &i
		}
	}

	var salida dominio.Venta
	cerrado := false
	var sinVenta resolucionPago
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		cerrado, sinVenta = false, resolucionPago{}
		var noCoincide *pagoLlegado
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		v, celular, err := s.ventaACancelar(ctx, tx, ventaID)
		if err != nil {
			return err
		}
		abierto, err := s.cobroACancelar(ctx, tx, v)
		if err != nil {
			return err
		}
		if abierto != nil {
			// Un cobro que el celular abrió mientras tanto no se cancela sin consultarlo.
			if cierre == nil || cierre.intentoID != abierto.ID {
				return errCobroDeCelular(*abierto)
			}
			if cierre.pagoNoCoincide {
				recibido := respuestaDe(*abierto)
				idExterno := "mp:" + recibido.PagoID
				usado, err := s.qr.PagoExternoUsado(ctx, tx, idExterno)
				if err != nil {
					return err
				}
				recibido.CanceladaEnPC = true
				noCoincide = &pagoLlegado{cur: *abierto, v: v, recibido: recibido, idExterno: idExterno,
					monto: recibido.MontoCentavos, usado: usado}
			} else {
				if err := s.cambiarEnTx(ctx, tx, *abierto, cierre.hacia, "", cierre.respuesta); err != nil {
					return err
				}
				cerrado = true
			}
		}
		// 7.4: de EsperandoPago se vuelve a EnCurso y de ahí se cancela.
		if v.Estado == dominio.VentaEsperandoPago {
			if v.Estado, err = v.Estado.Aplicar(dominio.EvPagoFallido); err != nil {
				return err
			}
			if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEsperandoPago); err != nil {
				return err
			}
		}
		if err := v.CancelarConMotivo(p.Motivo, s.ahora()); err != nil {
			return err
		}
		if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEnCurso); err != nil {
			return err
		}
		entID := v.ID
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operador.ID(ctx, v.UsuarioID), // RN-21: sin PIN, como F11
			DispositivoID: disp.ID,
			Accion:        AccionTicketCancelado,
			Entidad:       entidadVenta,
			EntidadID:     &entID,
			Detalle: detalleTicketCancelado{VentaID: v.ID, NumeroTicket: v.NumeroTicket, Motivo: *v.MotivoCancelacion,
				TotalFinalCentavos: v.TotalFinalCentavos, Celular: celular},
		}); err != nil {
			return err
		}
		if noCoincide != nil {
			// La venta ya está Cancelada: resolverPago lo avisa y lo audita, como un pago que llega tarde.
			if sinVenta, err = s.resolverPago(ctx, tx, *noCoincide); err != nil {
				return err
			}
		}
		salida = *v
		return nil
	})
	if err != nil {
		return dominio.Venta{}, err
	}
	if cerrado {
		cobro.Estado, cobro.Respuesta = cierre.hacia, cierre.respuesta
		s.publicarQR(*cobro)
	}
	if sinVenta.guardado != "" {
		if err := s.publicarResolucion(cobro, sinVenta, ""); err != nil {
			return dominio.Venta{}, err
		}
	}
	return salida, nil
}

// ventaACancelar lee la venta abierta de un celular (también de uno dado de baja) y el nombre del celular.
func (s *Servicio) ventaACancelar(ctx context.Context, q db.Ejecutor, ventaID int64) (*dominio.Venta, string, error) {
	nombre, celular, err := s.repo.CelularDeVenta(ctx, q, ventaID)
	if err != nil {
		return nil, "", err
	}
	if !celular {
		return nil, "", errVentaNoEsDeCelular
	}
	v, err := s.repo.LeerVentaPorID(ctx, q, ventaID)
	if err != nil {
		return nil, "", err
	}
	if v == nil {
		return nil, "", errVentaNoEsDeCelular
	}
	switch v.Estado {
	case dominio.VentaEnCurso, dominio.VentaEsperandoPago:
		return v, nombre, nil
	case dominio.VentaConfirmada, dominio.VentaDevueltaParcial, dominio.VentaAnulada:
		return nil, "", errVentaYaCobrada
	}
	return nil, "", errVentaNoEsDeCelular
}

// cobroACancelar es el cobro que la venta está esperando (nil si no hay). Con una parte cobrada o un pago llegado sin
// cerrar la venta no se cancela.
func (s *Servicio) cobroACancelar(ctx context.Context, q db.Ejecutor, v *dominio.Venta) (*IntentoQR, error) {
	intentos, err := s.intentosDe(ctx, q, v.ID)
	if err != nil {
		return nil, err
	}
	if hayAprobado(intentos) {
		return nil, dominio.ErrCobroParcial
	}
	if i, r, ok := pagoSinCerrar(intentos); ok {
		return nil, errPagoSinCerrarDe(r, i)
	}
	for k := range intentos {
		if abiertoActivo(intentos[k]) {
			return &intentos[k], nil
		}
	}
	return nil, nil
}

func errCobroDeCelular(i IntentoQR) error {
	return &dominio.CobroDeCelularEnCurso{Medio: string(medioDe(i)), MontoCentavos: i.MontoCentavos}
}

// cerrarCobroDeCelular averigua en Mercado Pago cómo terminó el cobro, con los candados del intento tomados. Devuelve
// cómo cerrarlo; nil si ya quedó resuelto (lo decide la transacción final releyendo). Un pago que entró se registra
// como siempre. Sin respuesta, o con un pago que no coincide, no se cambia nada, salvo con igual.
func (s *Servicio) cerrarCobroDeCelular(ctx context.Context, i *IntentoQR, igual bool) (*cierreDeCobro, error) {
	// Una transferencia no tiene orden: se cierra sin consultar y, si llega, queda en cobros recibidos.
	if esTransferencia(*i) {
		r := respuestaDe(*i)
		r.Candidatas, r.Usadas = nil, nil
		return cerrarComo(*i, r, intentoCancelado, "El cobro se canceló.")
	}
	if esPoint(*i) { // un celular no cobra con Point; si hubiera uno, se cancela como en la caja
		return nil, s.cancelarPointFlow(ctx, i)
	}
	noSirve := func() (*cierreDeCobro, error) {
		err := errSiNoCoincide(*i)
		if err == nil || !igual {
			return nil, err
		}
		return &cierreDeCobro{intentoID: i.ID, pagoNoCoincide: true}, nil
	}
	if errSiNoCoincide(*i) != nil {
		return noSirve()
	}
	sinRespuesta := func() (*cierreDeCobro, error) {
		if !igual {
			return nil, errMPNoContesta
		}
		r := respuestaDe(*i)
		r.PasadoManual = true
		return cerrarComo(*i, r, intentoTimeout, "Cancelado desde la PC sin respuesta de Mercado Pago.")
	}
	if s.exigirSinEspera(i.CuentaCobroID) != nil {
		return sinRespuesta()
	}
	if i.OrdenID == "" {
		if _, err := s.enviarOrden(ctx, i, false); err != nil {
			return nil, err
		}
		if !intentoAbierto(*i) {
			return nil, nil
		}
		if errSiNoCoincide(*i) != nil {
			return noSirve()
		}
		if i.OrdenID == "" {
			return sinRespuesta()
		}
	}
	errCancelar := s.cancelarOrden(ctx, *i)
	if errCancelar != nil && codigoDe(errCancelar) == "" {
		return nil, errCancelar
	}
	if codigoDe(errCancelar) == "mp_limite" {
		return sinRespuesta()
	}
	o, err := s.consultarOrden(ctx, *i)
	if err != nil {
		if codigoDe(err) == "" {
			return nil, err
		}
		s.fallo(*i)
		return sinRespuesta()
	}
	switch o.Resultado {
	case "":
		if codigoDe(errCancelar) == "mp_orden_bloqueada" {
			return nil, errCancelar
		}
		return nil, errNoSeCancelo
	case intentoAprobado:
		if o.PagoID == "" {
			return nil, errNoSeCancelo // dice pagada: no se cancela aunque no informe el pago
		}
		if err := s.cobrado(ctx, i, o); err != nil {
			return nil, err
		}
		return noSirve()
	}
	hacia := o.Resultado
	if i.Estado == intentoTimeout {
		hacia = intentoCancelado // 7.4: Timeout solo pasa a Aprobado o Cancelado
	}
	return cerrarComo(*i, respuestaDe(*i), hacia, "El cobro se canceló.")
}

func cerrarComo(i IntentoQR, r respuestaIntento, hacia, motivo string) (*cierreDeCobro, error) {
	r.Motivo, r.Revisar, r.CancelPendiente, r.CanceladaEnPC = motivo, false, false, true
	texto, err := r.texto()
	if err != nil {
		return nil, fmt.Errorf("pos: guardar la respuesta del cobro: %w", err)
	}
	return &cierreDeCobro{intentoID: i.ID, hacia: hacia, respuesta: texto}, nil
}
