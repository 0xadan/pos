package servicio

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"slices"
	"sort"
	"time"

	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

func (s *Servicio) exigirFiado() error {
	if !s.fiadoEnabled() {
		return dominio.ErrFiadoDeshabilitado
	}
	return nil
}

// CrearCliente crea un cliente activo y, si saldo_inicial_centavos > 0, registra
// el movimiento SALDO_INICIAL en la misma transacción (RF-21, RF-71).
func (s *Servicio) CrearCliente(ctx context.Context, d dominio.DatosCliente) (dominio.Cliente, error) {
	validado, err := dominio.ValidarCliente(d)
	if err != nil {
		return dominio.Cliente{}, err
	}
	// Con el fiado apagado los clientes se cargan igual; una deuda inicial es fiar.
	if validado.SaldoInicialCentavos > 0 {
		if err := s.exigirFiado(); err != nil {
			return dominio.Cliente{}, err
		}
	}
	// El límite de partida es el que fijó el Dueño: tomarlo no pide PIN y salirse de él (también a «sin límite»), sí.
	defecto, err := s.repo.LimiteFiadoDefecto(ctx, s.base.Lector())
	if err != nil {
		return dominio.Cliente{}, err
	}
	var partida dinero.Centavos
	if defecto != nil {
		partida = *defecto
	}
	if validado.LimitePorDefecto {
		validado.LimiteCentavos = partida
	}
	autoriza, err := s.autorizarCambioLimite(ctx, validado.LimiteCentavos, partida, validado.PIN)
	if err != nil {
		return dominio.Cliente{}, err
	}
	var out dominio.Cliente
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var usuarioID int64
		if validado.SaldoInicialCentavos > 0 {
			var err error
			usuarioID, err = s.repo.DuenoConPIN(ctx, tx)
			if err != nil {
				return err
			}
			usuarioID = operador.ID(ctx, usuarioID)
		}
		ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		id, err := s.repo.InsertarCliente(ctx, tx, validado, ahora)
		if err != nil {
			return err
		}
		if err := s.auditarLimite(ctx, tx, id, partida, validado.LimiteCentavos, autoriza); err != nil {
			return err
		}
		if validado.SaldoInicialCentavos > 0 {
			if _, err := s.repo.InsertarMovimientoCC(ctx, tx, dominio.MovimientoCC{
				ClienteID:     id,
				TurnoID:       nil,
				UsuarioID:     usuarioID,
				Tipo:          dominio.MovSaldoInicial,
				MontoCentavos: validado.SaldoInicialCentavos,
				Facturado:     false,
				FechaHora:     ahora,
				CreatedAt:     ahora,
			}); err != nil {
				return err
			}
		}
		cli, err := s.repo.ObtenerClientePorID(ctx, tx, id)
		if err != nil {
			return err
		}
		cs, err := s.conAntiguedad(ctx, tx, []dominio.Cliente{cli})
		if err != nil {
			return err
		}
		out = cs[0]
		return nil
	})
	if err != nil {
		return dominio.Cliente{}, err
	}
	return out, nil
}

// ObtenerCliente devuelve la ficha de un cliente con su saldo actual.
func (s *Servicio) ObtenerCliente(ctx context.Context, id int64) (dominio.Cliente, error) {
	if id <= 0 {
		return dominio.Cliente{}, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	q := s.base.Lector()
	cli, err := s.repo.ObtenerClientePorID(ctx, q, id)
	if err != nil {
		return dominio.Cliente{}, err
	}
	cs, err := s.conAntiguedad(ctx, q, []dominio.Cliente{cli})
	if err != nil {
		return dominio.Cliente{}, err
	}
	return cs[0], nil
}

// conAntiguedad llena el plazo efectivo y la antigüedad (RF-86) de cada cliente con saldo > 0, leyendo sus
// movimientos con el ejecutor q de quien llama (lector o transacción). Devuelve una copia.
func (s *Servicio) conAntiguedad(ctx context.Context, q db.Ejecutor, clientes []dominio.Cliente) ([]dominio.Cliente, error) {
	out := make([]dominio.Cliente, len(clientes))
	copy(out, clientes)
	general := s.plazoGeneral()
	var ids []int64
	for i := range out {
		out[i].PlazoEfectivoDias = general
		if out[i].PlazoDias != nil {
			out[i].PlazoEfectivoDias = *out[i].PlazoDias
		}
		if out[i].SaldoCentavos > 0 {
			ids = append(ids, out[i].ID)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	movs, err := s.repo.MovimientosParaAntiguedad(ctx, q, ids)
	if err != nil {
		return nil, err
	}
	ahora := s.reloj.Ahora().UTC()
	for i := range out {
		if out[i].SaldoCentavos > 0 {
			out[i].Antiguedad = dominio.CalcularAntiguedad(movs[out[i].ID], out[i].PlazoEfectivoDias, ahora)
		}
	}
	return out, nil
}

// ListarClientes devuelve los clientes filtrados por estado y búsqueda normalizada.
func (s *Servicio) ListarClientes(ctx context.Context, incluirBajas bool, texto string) ([]dominio.Cliente, error) {
	q := s.base.Lector()
	lista, err := s.repo.ListarClientes(ctx, q, incluirBajas, texto)
	if err != nil {
		return nil, err
	}
	return s.conAntiguedad(ctx, q, lista)
}

// ClientesParaCopia son los clientes activos que guarda el celular (RF-24); ninguno con el fiado apagado.
func (s *Servicio) ClientesParaCopia(ctx context.Context) ([]dominio.Cliente, error) {
	if !s.fiadoEnabled() {
		return nil, nil
	}
	return s.repo.ListarClientes(ctx, s.base.Lector(), false, "")
}

// ActualizarCliente edita nombre, teléfono, documento y límite de un cliente activo.
func (s *Servicio) ActualizarCliente(ctx context.Context, id int64, d dominio.DatosCliente) (dominio.Cliente, error) {
	if id <= 0 {
		return dominio.Cliente{}, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	validado, err := dominio.ValidarCliente(d)
	if err != nil {
		return dominio.Cliente{}, err
	}
	previo, err := s.repo.ObtenerClientePorID(ctx, s.base.Lector(), id)
	if err != nil {
		return dominio.Cliente{}, err
	}
	autoriza, err := s.autorizarCambioLimite(ctx, validado.LimiteCentavos, previo.LimiteCentavos, validado.PIN)
	if err != nil {
		return dominio.Cliente{}, err
	}
	var out dominio.Cliente
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		if err := s.repo.ActualizarCliente(ctx, tx, id, validado, ahora); err != nil {
			return err
		}
		if err := s.auditarLimite(ctx, tx, id, previo.LimiteCentavos, validado.LimiteCentavos, autoriza); err != nil {
			return err
		}
		cli, err := s.repo.ObtenerClientePorID(ctx, tx, id)
		if err != nil {
			return err
		}
		cs, err := s.conAntiguedad(ctx, tx, []dominio.Cliente{cli})
		if err != nil {
			return err
		}
		out = cs[0]
		return nil
	})
	if err != nil {
		return dominio.Cliente{}, err
	}
	return out, nil
}

// DarDeBajaCliente da de baja lógica un cliente activo cuyo saldo sea cero.
func (s *Servicio) DarDeBajaCliente(ctx context.Context, id int64) error {
	if id <= 0 {
		return dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		return s.repo.DarDeBajaCliente(ctx, tx, id, ahora)
	})
}

// ReactivarCliente vuelve a activar un cliente dado de baja.
func (s *Servicio) ReactivarCliente(ctx context.Context, id int64) error {
	if id <= 0 {
		return dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		return s.repo.ReactivarCliente(ctx, tx, id, ahora)
	})
}

// MovimientosCliente devuelve el cliente y el historial de sus movimientos CC.
func (s *Servicio) MovimientosCliente(ctx context.Context, id int64) (dominio.Cliente, []dominio.MovimientoCC, error) {
	if id <= 0 {
		return dominio.Cliente{}, nil, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	var (
		cli  dominio.Cliente
		movs []dominio.MovimientoCC
	)
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		cli, err = s.repo.ObtenerClientePorID(ctx, q, id)
		if err != nil {
			return err
		}
		cs, err := s.conAntiguedad(ctx, q, []dominio.Cliente{cli})
		if err != nil {
			return err
		}
		cli = cs[0]
		if cli.DeudaInicialPagadaCentavos, err = s.deudaInicialPagada(ctx, q, cli); err != nil {
			return err
		}
		if movs, err = s.repo.ListarMovimientosCC(ctx, q, id); err != nil {
			return err
		}
		for i := range movs {
			if movs[i].PagoID == nil {
				continue
			}
			p, ok, err := s.repo.CobroCCPorPago(ctx, q, *movs[i].PagoID)
			if err != nil {
				return err
			}
			if ok {
				if movs[i].Anulacion == nil {
					f, err := s.repo.FacturaParaAnular(ctx, q, *movs[i].PagoID)
					if err != nil {
						return err
					}
					if b := f.Bloqueo(); b != nil {
						movs[i].BloqueoAnulacion = b.Codigo
					}
				}
				if movs[i].Factura, err = s.facturaDe(ctx, q, *movs[i].PagoID, p.FacturableCentavos); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return dominio.Cliente{}, nil, err
	}
	return cli, dominio.ConSaldoCorrido(movs), nil
}

// ListarDeudores devuelve los clientes activos con saldo > 0 y al menos minDias de deuda
// (días de calendario de Buenos Aires de su deuda más vieja, RF-86). orden: "" o "saldo" (saldo DESC, id ASC) o
// "antiguedad" (deuda más vieja DESC, saldo DESC, id ASC).
func (s *Servicio) ListarDeudores(ctx context.Context, minDias int, orden string) ([]dominio.Deudor, error) {
	if minDias < 0 {
		return nil, dominio.DatosInvalidos("Los días mínimos no son válidos.")
	}
	if orden != "" && orden != "saldo" && orden != "antiguedad" {
		return nil, dominio.DatosInvalidos("El orden de la lista no es válido.")
	}
	var out []dominio.Deudor
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		todos, err := s.repo.ListarDeudores(ctx, q)
		if err != nil {
			return err
		}
		clientes := make([]dominio.Cliente, len(todos))
		for i, d := range todos {
			clientes[i] = d.Cliente
		}
		clientes, err = s.conAntiguedad(ctx, q, clientes)
		if err != nil {
			return err
		}
		ahora := s.reloj.Ahora().UTC()
		out = make([]dominio.Deudor, 0, len(todos))
		for i, d := range todos {
			d.Cliente = clientes[i]
			d.DiasDeuda = dominio.CalcularDiasDeudaBA(d.UltimoMovimiento, ahora)
			if d.Cliente.Antiguedad.DiasDeudaMasVieja >= minDias {
				out = append(out, d)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if orden == "antiguedad" {
		sort.SliceStable(out, func(i, j int) bool {
			a, b := out[i].Cliente, out[j].Cliente
			if a.Antiguedad.DiasDeudaMasVieja != b.Antiguedad.DiasDeudaMasVieja {
				return a.Antiguedad.DiasDeudaMasVieja > b.Antiguedad.DiasDeudaMasVieja
			}
			if a.SaldoCentavos != b.SaldoCentavos {
				return a.SaldoCentavos > b.SaldoCentavos
			}
			return a.ID < b.ID
		})
	}
	return out, nil
}

// CobrarCuentaCorriente registra en una transacción un pago de CC, en efectivo o digital
// (MOVIMIENTO_CC tipo PAGO + PAGO del turno abierto, RF-21, RN-22, CP-29). Con ClaveSolicitud, repetir el mismo envío
// devuelve el primer cobro sin escribir nada, aunque la caja, la deuda o el cliente hayan cambiado (ADR 0062).
func (s *Servicio) CobrarCuentaCorriente(ctx context.Context, clienteID int64, p dominio.PedidoCobroCC) (dominio.ResultadoCobroCC, error) {
	if clienteID <= 0 {
		return dominio.ResultadoCobroCC{}, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	if err := dominio.ValidarClaveSolicitud(p.ClaveSolicitud); err != nil {
		return dominio.ResultadoCobroCC{}, err
	}
	// Como en una venta: con tarjeta, solo en la caja (T-AND1-02).
	if _, celular := celularDe(ctx); celular && p.Medio == "TARJETA" {
		return dominio.ResultadoCobroCC{}, dominio.ErrTarjetaEnLaCaja
	}
	var autorizo *int64
	if op, ok := operador.De(ctx); ok && op.Rol == operador.RolCajero && p.Medio != "" && p.Medio != "EFECTIVO" {
		if err := s.preguntarAntesDelPIN(ctx, p); err != nil {
			return dominio.ResultadoCobroCC{}, err
		}
		id, err := s.autorizarCobroManual(ctx, op.UsuarioID, p.PIN)
		if err != nil {
			return dominio.ResultadoCobroCC{}, err
		}
		autorizo = &id
	}
	// Desde un celular el comprobante sale solo a pedido (T-AND1-02).
	if _, celular := celularDe(ctx); celular {
		p.Imprimir = false
	}
	var out dominio.ResultadoCobroCC
	err := s.base.EnTransaccion(ctx, func(tx db.Ejecutor) (err error) {
		out, err = s.cobrarEnTx(ctx, tx, clienteID, p, autorizo, nil)
		return err
	})
	if err != nil {
		return dominio.ResultadoCobroCC{}, err
	}
	if out.Pago.Medio == "EFECTIVO" && !out.Repetido {
		s.pub.Despertar() // el cajón se abre ya, sin esperar al próximo tick
	}
	if out.Pago.IDExterno != nil && !out.Repetido {
		s.avisarCambioCC() // era un pago tardío: el aviso de la caja se va
	}
	return out, nil
}

// cobroIntegrado es un pago que Mercado Pago ya aprobó: la transferencia que confirmó el cajero (ADR 0102) o el QR de la
// caja (ADR 0128). La plata ya llegó, así que no pide PIN ni vuelve a validar la deuda, la cuenta ni el receptor.
type cobroIntegrado struct {
	idExterno string
	comision  *dinero.Centavos
	accion    string           // de RN-21
	tope      *dinero.Centavos // el congelado al abrir; nil = el vigente
}

// cobrarEnTx registra el cobro de cuenta dentro de la transacción de quien llama.
func (s *Servicio) cobrarEnTx(ctx context.Context, tx db.Ejecutor, clienteID int64, p dominio.PedidoCobroCC,
	autorizo *int64, integ *cobroIntegrado) (dominio.ResultadoCobroCC, error) {
	var out dominio.ResultadoCobroCC
	err := func() error {
		// Primero la clave: la única conexión de escritura pone en fila dos envíos a la vez.
		if p.ClaveSolicitud != nil {
			primero, ok, err := s.repo.CobroCCPorClave(ctx, tx, *p.ClaveSolicitud)
			if err != nil {
				return err
			}
			if ok {
				sinTope := s.receptorCableado() && s.topeReceptor() == 0
				// Sin receptor en el pedido, el guardado pudo salir de la ficha (ADR 0104).
				if p.Receptor == nil && primero.Movimiento.Receptor != nil && primero.Movimiento.ClienteID == clienteID &&
					!(s.receptorCableado() && s.exigeReceptor(primero.FacturableCentavos, s.topeReceptor())) {
					cli, err := s.repo.ObtenerClientePorID(ctx, tx, clienteID)
					if err != nil {
						return err
					}
					if r, ok := dominio.ReceptorDeDocumento(cli.DocNro); ok {
						p.Receptor = &r
					}
				}
				if !dominio.EsMismoCobroCC(primero, clienteID, p, sinTope) {
					return dominio.ErrClaveCobroRepetida
				}
				if primero.Factura, err = s.facturaDe(ctx, tx, primero.Pago.ID, primero.FacturableCentavos); err != nil {
					return err
				}
				primero.Cliente, err = s.clienteConAntiguedad(ctx, tx, clienteID)
				primero.Repetido = true
				out = primero
				return err
			}
			if integ == nil {
				if _, usada, err := s.repo.IntentoCCPorClave(ctx, tx, *p.ClaveSolicitud); err != nil {
					return err
				} else if usada {
					return dominio.ErrClaveCobroRepetida
				}
				// Una clave vale para una sola forma de cobrar: tampoco si la usó una espera de transferencia.
				if _, usada, err := s.repo.EsperaPorClave(ctx, tx, *p.ClaveSolicitud); err != nil {
					return err
				} else if usada {
					return dominio.ErrClaveCobroRepetida
				}
			}
		}
		if integ == nil {
			if err := s.sinPagoSinAnotar(ctx, tx, clienteID); err != nil {
				return err
			}
			if err := s.sinCobroEsperando(ctx, tx, clienteID); err != nil {
				return err
			}
			if err := s.sinEsperaAjena(ctx, tx, clienteID); err != nil {
				return err
			}
		}
		turnoID, err := s.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		usuarioID, err := s.repo.DuenoConPIN(ctx, tx)
		if err != nil {
			return err
		}
		usuarioID = operador.ID(ctx, usuarioID)
		cliAntes, err := s.repo.ObtenerClientePorID(ctx, tx, clienteID)
		if err != nil {
			return err
		}
		if !cliAntes.Activo && integ == nil {
			return dominio.ErrClienteInactivo
		}
		var val dominio.ResultadoValidacionCobroCC
		if integ == nil {
			if val, err = dominio.ValidarCobroCC(cliAntes.SaldoCentavos, p); err != nil {
				return err
			}
			if s.controlaLotes() {
				if err := p.ExigirLoteYCupon(); err != nil {
					return err
				}
			}
		} else {
			val = dominio.ResultadoValidacionCobroCC{Medio: p.Medio, MontoCentavos: p.MontoCentavos,
				EfectivoRecibidoCentavos: p.MontoCentavos, Nota: p.Nota}
		}
		digital := val.Medio != "EFECTIVO"
		pideFactura := p.Facturar && !digital
		facturaElAbono := digital || pideFactura // el abono se imputa como facturable
		var cuitFactura string
		var cuitCuenta string
		var disp sesion.Dispositivo
		var tope, facturablePrevio dinero.Centavos
		var receptor *dominio.ReceptorCC
		if digital {
			// Alt+W digital en modo Manual (RF-77): la cuenta existe, está activa y admite el medio. Puede ser de Mercado Pago:
			// el cobro no pasa por su API, y la transferencia se liga más abajo con su cobro recibido (RN-23.3).
			cuenta, ok, err := s.repo.CuentaCobroParaCC(ctx, tx, *p.CuentaCobroID)
			if err != nil {
				return err
			}
			if integ == nil && (!ok || !cuenta.Admite(val.Medio)) {
				return dominio.DatosInvalidos("Elegí una cuenta de cobro válida.")
			}
			cuitCuenta = cuenta.CUIT
			if disp, ok = sesion.DispositivoDe(ctx); !ok {
				return ErrSinDispositivo
			}
		}
		if pideFactura {
			if cuitFactura, err = s.cuitDeFactura(ctx, tx, p.CuitFactura); err != nil {
				return err
			}
		}
		if facturaElAbono {
			if s.pub == nil {
				return errSinOutbox
			}
			if !s.receptorCableado() {
				return errSinReceptorCC
			}
			if tope = s.topeReceptor(); integ != nil && integ.tope != nil {
				tope = *integ.tope
			}
			facturablePrevio, err = s.facturableDe(ctx, tx, clienteID, val.MontoCentavos, true)
			if err != nil {
				return err
			}
			if pideFactura && facturablePrevio == 0 {
				return dominio.ErrNadaParaFacturar
			}
			if integ == nil {
				if receptor, err = s.receptorDelCobro(ctx, tx, cliAntes, facturablePrevio, tope, p.Receptor); err != nil {
					return err
				}
			} else if facturablePrevio > 0 {
				// Ya se validó al abrir la espera y la plata llegó, no se rechaza; sin uno guardado, el de la ficha.
				if receptor = p.Receptor; receptor == nil {
					if receptor, err = s.receptorDeFicha(ctx, tx, cliAntes); err != nil {
						return err
					}
				}
			}
		}

		var parecidas []dominio.TransferenciaParecida
		if integ == nil {
			if parecidas, err = s.decidirAMano(ctx, tx, p); err != nil {
				return err
			}
		}

		// Antes de anotar el cobro: ¿lo que paga tiene algo para facturar, fuera cual fuera el medio?
		hipotetico := facturablePrevio
		if !facturaElAbono {
			if hipotetico, err = s.facturableDe(ctx, tx, clienteID, val.MontoCentavos, true); err != nil {
				return err
			}
		}

		ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
		mov := dominio.MovimientoCC{
			ClienteID:     clienteID,
			TurnoID:       &turnoID,
			UsuarioID:     usuarioID,
			Tipo:          dominio.MovPago,
			MontoCentavos: -val.MontoCentavos,
			Facturado:     false,
			Nota:          val.Nota,
			FechaHora:     ahora,
			CreatedAt:     ahora,
			Receptor:      receptor,
		}
		movID, err := s.repo.InsertarMovimientoCC(ctx, tx, mov)
		if err != nil {
			return err
		}
		mov.ID = movID

		pago := dominio.Pago{
			MovimientoCCID: &movID,
			TurnoID:        turnoID,
			Medio:          val.Medio,
			MontoCentavos:  val.MontoCentavos,
			VueltoCentavos: val.VueltoCentavos,
			Estado:         "APROBADO",
			ClaveSolicitud: p.ClaveSolicitud,
			CreatedAt:      ahora,
		}
		if digital {
			pago.CuentaCobroID, pago.AprobadoManual, pago.AutorizadoPor = p.CuentaCobroID, integ == nil, autorizo
			if integ != nil {
				pago.IDExterno, pago.ComisionRealCentavos = &integ.idExterno, integ.comision
			}
			if val.Medio == "TARJETA" {
				pago.MarcaTarjeta, pago.Cuotas, pago.Lote, pago.Cupon = p.MarcaTarjeta, p.Cuotas, p.Lote, p.Cupon
			}
		}
		// Si Mercado Pago ya había informado ese pago, este cobro es ese y no otro (RN-03).
		var tardio *dominio.IntentoCobroCC
		if digital && integ == nil {
			if tardio, err = s.tardioSinAnotar(ctx, tx, clienteID, *p.CuentaCobroID, val.Medio, val.MontoCentavos); err != nil {
				return err
			}
			if tardio != nil {
				id := respuestaDeCC(*tardio).IDExterno
				pago.IDExterno = &id
			}
		}
		pagoID, err := s.repo.InsertarPagoCC(ctx, tx, pago)
		if err != nil {
			return err
		}
		pago.ID = pagoID
		if celular, ok := celularDe(ctx); ok && integ == nil {
			if err := s.repo.InsertarPagoCelular(ctx, tx, pagoID, celular); err != nil {
				return err
			}
		}
		if tardio != nil {
			if err := s.unirTardioCC(ctx, tx, *tardio, pagoID, usuarioID, disp.ID, autorizo); err != nil {
				return err
			}
		}
		if pideFactura {
			if err := s.repo.InsertarCobroCCFactura(ctx, tx, pagoID, cuitFactura, ahora); err != nil {
				return err
			}
		}

		facturable, sobra, err := s.imputar(ctx, tx, clienteID, mov.ID, val.MontoCentavos, facturaElAbono, ahora)
		if err != nil {
			return err
		}
		// Sin pagar de más no puede sobrar nada: si sobra, las deudas no cierran con el saldo.
		if sobra > 0 && val.MontoCentavos <= cliAntes.SaldoCentavos {
			return dominio.DatosInvalidos("El cobro supera lo que debe el cliente.")
		}
		if sobra > 0 {
			if err := s.repo.InsertarExcedenteCC(ctx, tx, pagoID, sobra, facturaElAbono, ahora); err != nil {
				return err
			}
			if facturaElAbono {
				facturable += sobra // el pago digital se factura entero (RN-04)
			}
		}
		if facturaElAbono && facturable != facturablePrevio {
			return fmt.Errorf("contabilidad: lo facturable calculado (%d) difiere del imputado (%d)", facturablePrevio, facturable)
		}
		if digital {
			entID := pagoID
			accion := AccionCobroDigitalManual
			if integ != nil {
				accion = integ.accion
			}
			if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID:     usuarioID,
				AutorizadoPor: autorizo,
				DispositivoID: disp.ID,
				Accion:        accion,
				Entidad:       "pago",
				EntidadID:     &entID,
				Detalle: detalleCobroDigitalCC{ClienteID: clienteID, MovimientoID: movID, Medio: val.Medio,
					CuentaCobroID: *p.CuentaCobroID, MontoCentavos: val.MontoCentavos, CUIT: cuitCuenta},
			}); err != nil {
				return err
			}
			if err := s.auditarOtra(ctx, tx, mov, pagoID, disp.ID, parecidas, nil); err != nil {
				return err
			}
			if integ != nil && s.transf != nil {
				if err := s.anotarTransferencia(ctx, tx, pagoID, usuarioID, disp.ID); err != nil {
					return err
				}
			} else if integ == nil && tardio == nil { // transferencia, QR o tarjeta a mano (ADR 0114)
				if err := s.vincularCobroRecibido(ctx, tx, pagoID, usuarioID, disp.ID); err != nil {
					return err
				}
			}
		}
		// El pulso va primero, como en la venta (RF-39, ADR 0018).
		// Desde un celular la plata entra igual al turno, pero no se abre el cajón (T-AND1-02).
		d, hayDisp := sesion.DispositivoDe(ctx)
		if !digital && (!hayDisp || d.Tipo != sesion.TipoPWA) {
			if !hayDisp {
				return ErrSinDispositivo
			}
			if s.pub == nil {
				return errSinOutbox
			}
			if _, err := s.pub.Publicar(ctx, tx, EventoCajonAperturaPedida, payloadCajon{
				PagoID: pagoID, DispositivoID: d.ID, VenceEn: ahora.Add(VentanaCajon),
			}); err != nil {
				return err
			}
		}
		var eventoFactura int64
		if facturable > 0 {
			topeEvento := int64(tope)
			if eventoFactura, err = s.pub.Publicar(ctx, tx, EventoCobroCCFacturacionPedida,
				payloadFacturacionCC{PagoID: pagoID, TopeCentavos: &topeEvento}); err != nil {
				return err
			}
		}
		// El comprobante va después del pedido de factura, en la misma transacción: nunca se imprime dentro de ella.
		if p.Imprimir {
			d, ok := sesion.DispositivoDe(ctx)
			if !ok {
				return ErrSinDispositivo
			}
			if err := s.pedirImpresionCobro(ctx, tx, pagoID, d.ID, eventoFactura, false, ahora); err != nil {
				return err
			}
		}
		factura, err := s.facturaDe(ctx, tx, pagoID, facturable)
		if err != nil {
			return err
		}

		// Un cobro anotado por otro camino deja sin sentido la espera abierta del mismo cliente.
		if integ == nil {
			if err := s.repo.CancelarEsperas(ctx, tx, clienteID); err != nil {
				return err
			}
		}
		cliDespues, err := s.clienteConAntiguedad(ctx, tx, clienteID)
		if err != nil {
			return err
		}
		out = dominio.ResultadoCobroCC{
			Cliente:                  cliDespues,
			Movimiento:               mov,
			Pago:                     pago,
			EfectivoRecibidoCentavos: val.EfectivoRecibidoCentavos,
			SaldoAnteriorCentavos:    cliAntes.SaldoCentavos,
			SaldoActualCentavos:      cliDespues.SaldoCentavos,
			FacturableCentavos:       facturable,
			FacturaPedida:            pideFactura,
			CuitFactura:              cuitFactura,
			Factura:                  factura,
			NadaParaFacturar:         factura == nil && hipotetico == 0,
		}
		return nil
	}()
	return out, err
}

// cuitDeFactura resuelve el CUIT de la factura de un cobro en efectivo, como la tecla C (RN-16).
func (s *Servicio) cuitDeFactura(ctx context.Context, q db.Ejecutor, elegido string) (string, error) {
	if s.cuitsFactura == nil {
		return "", dominio.ErrSinCuitFacturable
	}
	cuits, err := s.cuitsFactura(ctx, q)
	if err != nil {
		return "", err
	}
	switch {
	case len(cuits) == 0:
		return "", dominio.ErrSinCuitFacturable
	case elegido != "" && slices.Contains(cuits, elegido):
		return elegido, nil
	case elegido != "":
		return "", dominio.ErrCuitFacturaInvalido
	case len(cuits) == 1:
		return cuits[0], nil
	}
	return "", dominio.ErrCuitFacturaRequerido
}

// vincularCobroRecibido liga el PAGO con su cobro recibido antes de pedir la factura (RN-23.3, RN-04). Si falla, se
// deshace solo el vínculo y queda auditado: la deuda ya se cobró.
func (s *Servicio) vincularCobroRecibido(ctx context.Context, tx db.Ejecutor, pagoID, usuarioID, dispositivoID int64) error {
	if s.vincular == nil {
		return nil
	}
	err := db.EnSavepoint(ctx, tx, "vinculo_cc", func() error { return s.vincular(ctx, tx, pagoID) })
	if err == nil || errors.Is(err, db.ErrSavepointRoto) {
		return err
	}
	slog.WarnContext(ctx, "no se pudo vincular el cobro recibido con el cobro de deuda; el cobro queda registrado",
		"pago_id", pagoID, "error", err)
	entID := pagoID
	_, err = s.aud.Registrar(ctx, tx, auditoriaVinculo(usuarioID, dispositivoID, &entID, pagoID))
	return err
}

// clienteConAntiguedad lee la ficha vigente con su saldo y antigüedad (RF-86).
func (s *Servicio) clienteConAntiguedad(ctx context.Context, q db.Ejecutor, id int64) (dominio.Cliente, error) {
	cli, err := s.repo.ObtenerClientePorID(ctx, q, id)
	if err != nil {
		return dominio.Cliente{}, err
	}
	cs, err := s.conAntiguedad(ctx, q, []dominio.Cliente{cli})
	if err != nil {
		return dominio.Cliente{}, err
	}
	return cs[0], nil
}

// autorizarCambioLimite pide el PIN del Dueño si un Cajero fija o cambia el límite de fiado (RN-21).
// Devuelve quién autorizó (nil si no hubo cambio o si opera el Dueño).
func (s *Servicio) autorizarCambioLimite(ctx context.Context, nuevo, previo dinero.Centavos, pin registro.Secreto) (*int64, error) {
	if nuevo == previo {
		return nil, nil
	}
	op, ok := operador.De(ctx)
	if !ok || op.Rol != operador.RolCajero {
		return nil, nil
	}
	id, err := s.autorizarLimiteFiado(ctx, op.UsuarioID, pin)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

type detalleLimiteFiado struct {
	ClienteID        int64           `json:"cliente_id"`
	AnteriorCentavos dinero.Centavos `json:"anterior_centavos"`
	NuevoCentavos    dinero.Centavos `json:"nuevo_centavos"`
}

// auditarLimite deja LIMITE_FIADO_CAMBIADO en la tx cuando un Cajero cambió el límite con el PIN del Dueño (RN-21).
func (s *Servicio) auditarLimite(ctx context.Context, tx db.Ejecutor, clienteID int64, previo, nuevo dinero.Centavos, autorizo *int64) error {
	if nuevo == previo || autorizo == nil {
		return nil // solo el cambio de un Cajero deja rastro; el del Dueño no (RN-21)
	}
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return ErrSinDispositivo
	}
	usuarioID, err := s.repo.DuenoConPIN(ctx, tx)
	if err != nil {
		return err
	}
	usuarioID = operador.ID(ctx, usuarioID)
	_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID: usuarioID, AutorizadoPor: autorizo, DispositivoID: disp.ID,
		Accion: AccionLimiteFiadoCambiado, Entidad: "cliente", EntidadID: &clienteID,
		Detalle: detalleLimiteFiado{ClienteID: clienteID, AnteriorCentavos: previo, NuevoCentavos: nuevo},
	})
	return err
}

// detalleCobroDigitalCC es el detalle de auditoría de COBRO_DIGITAL_MANUAL (sin datos de tarjeta).
type detalleCobroDigitalCC struct {
	ClienteID     int64           `json:"cliente_id"`
	MovimientoID  int64           `json:"movimiento_id"`
	Medio         string          `json:"medio"`
	CuentaCobroID int64           `json:"cuenta_cobro_id"`
	CUIT          string          `json:"cuit"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
}

// imputar reparte el abono nuevo FIFO sobre las deudas del cliente (RF-86, RN-01) en la tx del cobro. Antes
// regulariza los abonos anteriores con remanente. Devuelve lo facturable y lo que sobró, que queda a favor (ADR 0097).
// El orden es fecha_hora, id.
func (s *Servicio) imputar(ctx context.Context, tx db.Ejecutor, clienteID, abonoID int64, monto dinero.Centavos,
	digital bool, ahora time.Time) (facturable, sobra dinero.Centavos, err error) {
	deudas, err := s.repo.DeudasConSaldo(ctx, tx, clienteID)
	if err != nil {
		return 0, 0, err
	}
	if _, err := s.aplicarRemanentes(ctx, tx, clienteID, abonoID, deudas, ahora); err != nil {
		return 0, 0, err
	}
	toma := min(monto, sinImputar(deudas))
	if toma <= 0 {
		return 0, monto, nil
	}
	facturable, err = s.aplicarAbono(ctx, tx, deudas, dominio.AbonoCC{MovimientoID: abonoID, MontoCentavos: toma, Digital: digital}, ahora)
	return facturable, monto - toma, err
}

func sinImputar(deudas []dominio.DeudaCC) (libre dinero.Centavos) {
	for _, d := range deudas {
		libre += d.MontoCentavos - d.ImputadoCentavos
	}
	return libre
}

// aplicarRemanentes usa lo que quedó sin imputar de abonos anteriores. Solo es facturable (ya facturado) el sobrante de
// un cobro que salió en su factura: así el cargo queda marcado y no se factura de nuevo. Devuelve lo que repartió.
func (s *Servicio) aplicarRemanentes(ctx context.Context, tx db.Ejecutor, clienteID, excluir int64,
	deudas []dominio.DeudaCC, ahora time.Time) (total dominio.ResultadoImputacion, err error) {
	pendientes, err := s.repo.AbonosConRemanente(ctx, tx, clienteID)
	if err != nil {
		return total, err
	}
	for _, a := range pendientes {
		if a.MovimientoID == excluir {
			continue
		}
		resto := min(a.RemanenteCentavos, sinImputar(deudas))
		if resto <= 0 {
			continue
		}
		abono := dominio.AbonoCC{MovimientoID: a.MovimientoID, MontoCentavos: resto, Digital: a.YaFacturado}
		r, err := repartirAbono(deudas, abono)
		if err != nil {
			return total, err
		}
		total.Sumar(r) // un mismo saldo a favor puede venir en dos partes
	}
	return total, s.guardarImputaciones(ctx, tx, total, ahora)
}

// aplicarAbono guarda las imputaciones de un abono y actualiza deudas en memoria.
func (s *Servicio) aplicarAbono(ctx context.Context, tx db.Ejecutor, deudas []dominio.DeudaCC, a dominio.AbonoCC,
	ahora time.Time) (dinero.Centavos, error) {
	r, err := repartirAbono(deudas, a)
	if err != nil {
		return 0, err
	}
	return r.FacturableCentavos, s.guardarImputaciones(ctx, tx, r, ahora)
}

// repartirAbono reparte el abono FIFO y actualiza deudas en memoria, sin guardar.
func repartirAbono(deudas []dominio.DeudaCC, a dominio.AbonoCC) (dominio.ResultadoImputacion, error) {
	r, err := dominio.ImputarFIFO(deudas, a)
	if errors.Is(err, dominio.ErrAbonoSinDeuda) {
		return r, dominio.DatosInvalidos("El cobro supera lo que debe el cliente.")
	}
	if err != nil {
		return r, err
	}
	for _, im := range r.Imputaciones {
		for i := range deudas {
			if deudas[i].MovimientoID == im.CargoID {
				deudas[i].ImputadoCentavos += im.MontoCentavos
				if im.Facturable {
					deudas[i].ImputadoFacturableCentavos += im.MontoCentavos
				}
				deudas[i].RefacturableCentavos -= im.RefacturadoCentavos
			}
		}
	}
	for _, id := range r.CargosCubiertos {
		for i := range deudas {
			if deudas[i].MovimientoID == id {
				deudas[i].Facturado = true
			}
		}
	}
	return r, nil
}

// guardarImputaciones guarda lo repartido y marca los cargos que quedaron facturados enteros.
func (s *Servicio) guardarImputaciones(ctx context.Context, tx db.Ejecutor, r dominio.ResultadoImputacion, ahora time.Time) error {
	for _, im := range r.Imputaciones {
		if err := s.repo.InsertarImputacion(ctx, tx, im, ahora); err != nil {
			return err
		}
	}
	for _, id := range r.CargosCubiertos {
		if err := s.repo.MarcarCargoFacturado(ctx, tx, id); err != nil {
			return err
		}
	}
	return nil
}

// EfectivoEsperadoTurnoAbierto calcula el efectivo esperado (RN-22) del turno abierto.
func (s *Servicio) EfectivoEsperadoTurnoAbierto(ctx context.Context) (dominio.EfectivoEsperadoTurno, error) {
	var out dominio.EfectivoEsperadoTurno
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		turnoID, err := s.ExigirTurnoAbierto(ctx, q)
		if err != nil {
			return err
		}
		out, err = s.repo.EfectivoEsperadoTurno(ctx, q, turnoID)
		return err
	})
	if err != nil {
		return dominio.EfectivoEsperadoTurno{}, err
	}
	return out, nil
}

// ResumenClienteEn lee un cliente y su estado activo dentro del ejecutor de
// quien llama (puerto de lectura para el módulo pos).
func (s *Servicio) ResumenClienteEn(ctx context.Context, q db.Ejecutor, clienteID int64) (dominio.Cliente, bool, error) {
	if q == nil {
		q = s.base.Lector()
	}
	cli, err := s.repo.ObtenerClientePorID(ctx, q, clienteID)
	if err != nil {
		return dominio.Cliente{}, false, err
	}
	return cli, cli.Activo, nil
}

// SaldoHastaVentaEn devuelve el saldo del cliente hasta el CARGO de esa venta
// (ticket del fiado, 11.1), dentro del ejecutor de quien llama (nil = lector).
func (s *Servicio) SaldoHastaVentaEn(ctx context.Context, q db.Ejecutor, clienteID, ventaID int64) (dinero.Centavos, bool, error) {
	if q == nil {
		q = s.base.Lector()
	}
	return s.repo.SaldoHastaVenta(ctx, q, clienteID, ventaID)
}

// RegistrarCobroVentaEnTx registra dentro de la transacción de pos los pagos
// de una venta (EFECTIVO y/o FIADO) y, si hubo fiado, el CARGO en cuenta
// corriente tras validar cliente activo, fiado_enabled y límite (RF-06, RF-21,
// RF-40, RF-71, CP-29, CP-34, CP-43).
func (s *Servicio) RegistrarCobroVentaEnTx(ctx context.Context, tx db.Ejecutor, p dominio.PedidoCobroVentaTx) (dominio.ResultadoCobroVenta, error) {
	for _, tr := range p.Tramos {
		if tr.Medio == "FIADO" && p.VendidaEn == nil {
			if err := s.exigirFiado(); err != nil {
				return dominio.ResultadoCobroVenta{}, err
			}
			break
		}
	}

	res, err := dominio.ValidarCobroVenta(p)
	if err != nil {
		return dominio.ResultadoCobroVenta{}, err
	}

	ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
	if res.MontoFiadoCentavos > 0 {
		cliAntes, err := s.repo.ObtenerClientePorID(ctx, tx, *p.ClienteID)
		if err != nil {
			return dominio.ResultadoCobroVenta{}, err
		}
		if !cliAntes.Activo && p.VendidaEn == nil {
			return dominio.ResultadoCobroVenta{}, dominio.ErrClienteInactivo
		}
		fechaCargo := ahora
		if p.VendidaEn != nil {
			fechaCargo = p.VendidaEn.UTC().Truncate(time.Millisecond)
		}
		supero := dominio.SuperaLimite(cliAntes.SaldoCentavos, cliAntes.LimiteCentavos, res.MontoFiadoCentavos)
		if supero && (p.AutorizadoPor == nil || *p.AutorizadoPor <= 0) {
			return dominio.ResultadoCobroVenta{}, dominio.ErrAutorizacionRequerida
		}
		res.SuperoLimite = supero

		vID := p.VentaID
		tID := p.TurnoID
		mov := dominio.MovimientoCC{
			ClienteID:     cliAntes.ID,
			VentaID:       &vID,
			TurnoID:       &tID,
			UsuarioID:     p.UsuarioID,
			Tipo:          dominio.MovCargo,
			MontoCentavos: res.MontoFiadoCentavos,
			FechaHora:     fechaCargo,
			CreatedAt:     ahora,
		}
		movID, err := s.repo.InsertarMovimientoCC(ctx, tx, mov)
		if err != nil {
			return dominio.ResultadoCobroVenta{}, err
		}
		mov.ID = movID
		// El saldo a favor se consume primero (ADR 0097). Con «C», el cargo queda marcado después: lo que ya estaba
		// facturado por adelantado lo descuenta fiscal de la «C».
		if cliAntes.SaldoCentavos < 0 {
			deudas, err := s.repo.DeudasConSaldo(ctx, tx, cliAntes.ID)
			if err != nil {
				return dominio.ResultadoCobroVenta{}, err
			}
			if _, err := s.aplicarRemanentes(ctx, tx, cliAntes.ID, 0, deudas, ahora); err != nil {
				return dominio.ResultadoCobroVenta{}, err
			}
			for _, d := range deudas {
				if d.MovimientoID == movID {
					mov.Facturado = d.Facturado
				}
			}
		}
		if p.FacturarManual && !mov.Facturado {
			if err := s.repo.MarcarCargoFacturado(ctx, tx, movID); err != nil {
				return dominio.ResultadoCobroVenta{}, err
			}
			mov.Facturado = true
		}
		res.MovimientoCC = &mov
	}

	for i := range res.Pagos {
		res.Pagos[i].CreatedAt = ahora
		if res.Pagos[i].Medio == "FIADO" && res.SuperoLimite && p.AutorizadoPor != nil {
			aut := *p.AutorizadoPor
			res.Pagos[i].AutorizadoPor = &aut
		}
		pagoID, err := s.repo.InsertarPagoVenta(ctx, tx, res.Pagos[i])
		if err != nil {
			return dominio.ResultadoCobroVenta{}, err
		}
		res.Pagos[i].ID = pagoID
	}

	if res.MontoFiadoCentavos > 0 {
		cliDespues, err := s.repo.ObtenerClientePorID(ctx, tx, *p.ClienteID)
		if err != nil {
			return dominio.ResultadoCobroVenta{}, err
		}
		res.Cliente = &cliDespues
	}
	return res, nil
}

// DisponiblePorMedioDeVentaEn devuelve el remanente devolvible por medio de
// pago de una venta dentro del ejecutor indicado (nil = lector).
func (s *Servicio) DisponiblePorMedioDeVentaEn(ctx context.Context, q db.Ejecutor, ventaID int64) (map[string]dinero.Centavos, error) {
	if q == nil {
		q = s.base.Lector()
	}
	return s.repo.DisponiblePorMedioDeVenta(ctx, q, ventaID)
}

// ListarPagosDeVentaEn devuelve los pagos asociados a una venta dentro del
// ejecutor indicado (nil = lector).
func (s *Servicio) ListarPagosDeVentaEn(ctx context.Context, q db.Ejecutor, ventaID int64) ([]dominio.Pago, error) {
	if q == nil {
		q = s.base.Lector()
	}
	return s.repo.ListarPagosDeVenta(ctx, q, ventaID)
}

// RegistrarDevolucionEnTx persiste dentro de la transacción de pos el PAGO
// negativo en el turno abierto actual (si hay EFECTIVO) y el MOVIMIENTO_CC AJUSTE
// negativo con nota = motivo (si hay FIADO) (RF-33, RF-35, RN-22, HU-17).
func (s *Servicio) RegistrarDevolucionEnTx(ctx context.Context, tx db.Ejecutor, p dominio.PedidoDevolucionTx) error {
	if p.DevolucionID <= 0 || p.UsuarioID <= 0 || len(p.Tramos) == 0 {
		return dominio.DatosInvalidos("Los datos de la devolución no son válidos.")
	}
	ahora := s.reloj.Ahora().UTC().Truncate(time.Millisecond)
	var turnoAbiertoID *int64
	t, err := s.repo.TurnoAbierto(ctx, tx)
	if err != nil {
		return err
	}
	if t != nil {
		id := t.ID
		turnoAbiertoID = &id
	}

	var (
		pagos    []dominio.PagoDevolvible
		devuelto map[string]map[int64]dinero.Centavos
	)
	if p.VentaID != nil {
		if pagos, devuelto, err = s.repo.PagosDevolvibles(ctx, tx, *p.VentaID); err != nil {
			return err
		}
	}

	for _, tr := range p.Tramos {
		if tr.MontoCentavos <= 0 || tr.MontoCentavos > dinero.MaxImporteCentavos {
			return dominio.DatosInvalidos("El monto a devolver tiene que ser mayor a $0 y hasta $100.000.000.")
		}
		switch tr.Medio {
		case "EFECTIVO", "TRANSFERENCIA", "QR", "TARJETA":
			if turnoAbiertoID == nil {
				return dominio.ErrSinTurno
			}
			type parte struct {
				cuenta *int64
				monto  dinero.Centavos
			}
			partes := []parte{{tr.CuentaCobroID, tr.MontoCentavos}}
			if tr.CuentaCobroID == nil && tr.Medio != "EFECTIVO" {
				if rep := dominio.RepartirDevolucion(tr, pagos, devuelto[tr.Medio]); len(rep) > 0 {
					partes = partes[:0]
					for _, r := range rep {
						partes = append(partes, parte{&r.CuentaCobroID, r.MontoCentavos})
						if devuelto[tr.Medio] == nil {
							devuelto[tr.Medio] = map[int64]dinero.Centavos{}
						}
						devuelto[tr.Medio][r.CuentaCobroID] += r.MontoCentavos // el próximo tramo del mismo pedido ya lo cuenta
					}
				}
			}
			devID := p.DevolucionID
			for _, pa := range partes {
				if _, err := s.repo.InsertarPagoDevolucion(ctx, tx, dominio.Pago{
					DevolucionID:   &devID,
					TurnoID:        *turnoAbiertoID,
					CuentaCobroID:  pa.cuenta,
					Medio:          tr.Medio,
					MontoCentavos:  -pa.monto,
					Estado:         "APROBADO",
					AprobadoManual: tr.Medio != "EFECTIVO",
					AutorizadoPor:  p.AutorizadoPor,
					CreatedAt:      ahora,
				}); err != nil {
					return err
				}
			}
		case "FIADO":
			if p.ClienteID == nil || *p.ClienteID <= 0 {
				return dominio.DatosInvalidos("La venta no tiene un cliente asignado para ajustar la cuenta corriente.")
			}
			if _, err := s.repo.ObtenerClientePorID(ctx, tx, *p.ClienteID); err != nil {
				return err
			}
			nota := p.Motivo
			var notaPtr *string
			if nota != "" {
				notaPtr = &nota
			}
			ajusteID, err := s.repo.InsertarMovimientoCC(ctx, tx, dominio.MovimientoCC{
				ClienteID:     *p.ClienteID,
				VentaID:       p.VentaID,
				TurnoID:       turnoAbiertoID,
				UsuarioID:     p.UsuarioID,
				Tipo:          dominio.MovAjuste,
				MontoCentavos: -tr.MontoCentavos,
				Facturado:     false,
				Nota:          notaPtr,
				FechaHora:     ahora,
				CreatedAt:     ahora,
			})
			if err != nil {
				return err
			}
			// El ajuste se imputa primero al cargo de su propia venta, sin facturar (T-PC3-07, V1, ADR 0040 punto 7):
			// si no, el FIFO lo aplicaría a la deuda más vieja y un cobro posterior facturaría un cargo ya devuelto.
			if p.VentaID != nil {
				cargoID, libre, ok, err := s.repo.CargoDeVenta(ctx, tx, *p.VentaID)
				if err != nil {
					return err
				}
				if monto := min(tr.MontoCentavos, libre); ok && monto > 0 {
					if err := s.repo.InsertarImputacion(ctx, tx, dominio.Imputacion{AbonoID: ajusteID, CargoID: cargoID, MontoCentavos: monto}, ahora); err != nil {
						return err
					}
				}
				// Lo que queda a favor y ya había salido en una factura no se factura de nuevo (ADR 0109).
				if resto := tr.MontoCentavos - max(min(tr.MontoCentavos, libre), 0); ok && resto > 0 {
					if err := s.repo.AnotarAjusteFacturado(ctx, tx, ajusteID, cargoID, resto, ahora); err != nil {
						return err
					}
				}
			}
		default:
			return dominio.DatosInvalidos("Ese medio de pago no está habilitado para devoluciones.")
		}
	}
	return nil
}

// simulacion es la imputación de un abono nuevo sin escribir nada: la misma secuencia que imputar.
type simulacion struct {
	// Abiertas son las deudas con saldo, después de regularizar los remanentes anteriores y antes del abono nuevo.
	Abiertas   []dominio.DeudaCC
	Pagado     map[int64]dinero.Centavos // lo que el abono nuevo le paga a cada deuda
	Facturable dinero.Centavos
	Sobra      dinero.Centavos // lo que no tiene deuda donde ir
}

func (s *Servicio) simular(ctx context.Context, q db.Ejecutor, clienteID int64, monto dinero.Centavos, digital bool) (simulacion, error) {
	orig, err := s.repo.DeudasConSaldo(ctx, q, clienteID)
	if err != nil {
		return simulacion{}, err
	}
	deudas := slices.Clone(orig)
	pendientes, err := s.repo.AbonosConRemanente(ctx, q, clienteID)
	if err != nil {
		return simulacion{}, err
	}
	libre := func() (t dinero.Centavos) {
		for _, d := range deudas {
			t += d.MontoCentavos - d.ImputadoCentavos
		}
		return t
	}
	aplicar := func(a dominio.AbonoCC) (dominio.ResultadoImputacion, error) {
		r, err := dominio.ImputarFIFO(deudas, a)
		if err != nil {
			return r, err
		}
		for _, im := range r.Imputaciones {
			for i := range deudas {
				if deudas[i].MovimientoID == im.CargoID {
					deudas[i].ImputadoCentavos += im.MontoCentavos
					if im.Facturable {
						deudas[i].ImputadoFacturableCentavos += im.MontoCentavos
					}
					deudas[i].RefacturableCentavos -= im.RefacturadoCentavos
				}
			}
		}
		for _, id := range r.CargosCubiertos {
			for i := range deudas {
				if deudas[i].MovimientoID == id {
					deudas[i].Facturado = true
				}
			}
		}
		return r, nil
	}
	for _, a := range pendientes {
		resto := min(a.RemanenteCentavos, libre())
		if resto <= 0 {
			continue
		}
		abono := dominio.AbonoCC{MovimientoID: a.MovimientoID, MontoCentavos: resto, Digital: a.YaFacturado}
		if _, err := aplicar(abono); err != nil {
			return simulacion{}, err
		}
	}
	out := simulacion{Pagado: map[int64]dinero.Centavos{}}
	for _, d := range deudas {
		if d.MontoCentavos > d.ImputadoCentavos {
			out.Abiertas = append(out.Abiertas, d)
		}
	}
	toma := min(monto, libre())
	out.Sobra = monto - toma
	if toma > 0 {
		r, err := aplicar(dominio.AbonoCC{MontoCentavos: toma, Digital: digital})
		if err != nil {
			return simulacion{}, err
		}
		out.Facturable = r.FacturableCentavos
		for _, im := range r.Imputaciones {
			out.Pagado[im.CargoID] += im.MontoCentavos
		}
	}
	if digital {
		out.Facturable += out.Sobra // lo que sobra de un pago que se factura también sale en la factura (ADR 0097)
	}
	return out, nil
}

// facturableDe calcula, sin escribir, lo facturable de un abono nuevo.
func (s *Servicio) facturableDe(ctx context.Context, q db.Ejecutor, clienteID int64, monto dinero.Centavos, digital bool) (dinero.Centavos, error) {
	sim, err := s.simular(ctx, q, clienteID, monto, digital)
	return sim.Facturable, err
}

// AptitudCobroCC dice, sin escribir nada, si un cobro de cuenta de ese medio y monto exige receptor (RN-09).
// Medio vacío es EFECTIVO (facturable 0).
func (s *Servicio) AptitudCobroCC(ctx context.Context, clienteID int64, medio string, monto dinero.Centavos) (dominio.AptitudCobroCC, error) {
	if !s.receptorCableado() {
		return dominio.AptitudCobroCC{}, errSinReceptorCC
	}
	if clienteID <= 0 {
		return dominio.AptitudCobroCC{}, dominio.DatosInvalidos("Ese cliente no es válido.")
	}
	if monto <= 0 || monto > dinero.MaxImporteCentavos {
		return dominio.AptitudCobroCC{}, dominio.DatosInvalidos("El monto a cobrar tiene que ser mayor a $0 y hasta $100.000.000.")
	}
	digital := false
	switch medio {
	case "", "EFECTIVO":
	case "TRANSFERENCIA", "QR", "TARJETA":
		digital = true
	default:
		return dominio.AptitudCobroCC{}, dominio.DatosInvalidos("Ese medio de pago no es válido.")
	}
	tope := s.topeReceptor()
	out := dominio.AptitudCobroCC{TopeCentavos: tope}
	if !digital {
		return out, nil
	}
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.repo.ObtenerClientePorID(ctx, q, clienteID); err != nil {
			return err
		}
		f, err := s.facturableDe(ctx, q, clienteID, monto, true)
		if err != nil {
			return err
		}
		out.FacturableCentavos = f
		out.ExigeReceptor = f > 0 && s.exigeReceptor(f, tope)
		return nil
	})
	if err != nil {
		return dominio.AptitudCobroCC{}, err
	}
	return out, nil
}

// receptorDelCobro decide a nombre de quién sale la factura de un cobro de cuenta (RN-09, ADR 0104): el receptor
// pedido, validado, o el documento de la ficha del cliente. Desde el tope hay que mandarlo. Nunca consulta ARCA.
func (s *Servicio) receptorDelCobro(ctx context.Context, q db.Ejecutor, cli dominio.Cliente, facturable, tope dinero.Centavos,
	pedido *dominio.ReceptorCC) (*dominio.ReceptorCC, error) {
	if facturable <= 0 {
		return nil, nil
	}
	if pedido == nil {
		if s.exigeReceptor(facturable, tope) {
			return nil, dominio.ErrFaltaReceptor
		}
		return s.receptorDeFicha(ctx, q, cli)
	}
	if err := s.validarReceptor(ctx, q, *pedido); err != nil {
		if e, ok := errors.AsType[*dominio.Error](err); ok {
			return nil, e
		}
		// Un error de la base u otro inesperado: 500, sin eco del documento.
		return nil, fmt.Errorf("contabilidad: validar el receptor del cobro: %w", err)
	}
	r := *pedido
	return &r, nil
}

// receptorDeFicha arma el receptor Consumidor Final con el documento cargado del cliente; nil sin documento o si
// no sirve (no frena el cobro: sale a Consumidor Final sin identificar).
func (s *Servicio) receptorDeFicha(ctx context.Context, q db.Ejecutor, cli dominio.Cliente) (*dominio.ReceptorCC, error) {
	r, ok := dominio.ReceptorDeDocumento(cli.DocNro)
	if !ok {
		return nil, nil
	}
	if err := s.validarReceptor(ctx, q, r); err != nil {
		if _, ok := errors.AsType[*dominio.Error](err); ok {
			return nil, nil
		}
		return nil, fmt.Errorf("contabilidad: validar el documento del cliente: %w", err)
	}
	return &r, nil
}

// auditoriaVinculo es el rastro de un cobro que no se pudo ligar con su cobro recibido (RN-23).
func auditoriaVinculo(usuarioID, dispositivoID int64, entID *int64, pagoID int64) auditoria.Entrada {
	return auditoria.Entrada{UsuarioID: usuarioID, DispositivoID: dispositivoID, Accion: AccionVinculoCobroFallido,
		Entidad: "pago", EntidadID: entID,
		Detalle: struct {
			PagoID int64 `json:"pago_id"`
		}{pagoID}}
}
