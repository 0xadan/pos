package servicio

import (
	"context"
	"errors"
	"fmt"
	"pos/backend/internal/shared/operador"
	"strings"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

const entidadVenta = "venta"

// CobrarPedido contiene los tramos de pago, intención de impresión y PIN opcional.
type CobrarPedido struct {
	// VentaID es la venta que la pantalla estaba cobrando (N-31). nil = el ticket abierto, sin comprobar.
	VentaID *int64
	// TotalVisto es el total del ticket que se veía al confirmar (M6). nil = sin comprobar.
	TotalVisto *dinero.Centavos
	Tramos     []dominio.TramoCobro
	Imprimir   *bool
	PIN        registro.Secreto
	// CUITFactura es el CUIT elegido para facturar la parte efectivo/fiado con C (T-PC3-04, RN-16).
	CUITFactura string
	// Receptor y confirmaciones de rubro: validación al abrir el cobro (T-PC3-05, RN-09, RF-54, RN-16). La confirmación
	// vale solo para lo que nombra: RubrosConfirmados son ids de cuenta de los tramos digitales y RubrosConfirmadosC los
	// CUIT emisores de la C (parte efectivo/fiado).
	Receptor           *ReceptorPedido
	RubrosConfirmados  []int64
	RubrosConfirmadosC []string
	// TransferenciasVistas: claves de los cobros iguales que ya se mostraron y de los que se dijo que son otra (RN-03).
	TransferenciasVistas []string
	// SoloTotal lo pone la entrada de celulares: un medio, por el total y sin tarjeta (T-AND1-02).
	SoloTotal bool
}

// cambioElTotal dice si el total que mostraba la pantalla ya no es el del ticket (M6): lo cambiaron desde otra pestaña.
func cambioElTotal(visto *dinero.Centavos, v *dominio.Venta) bool {
	return visto != nil && *visto != v.TotalFinalCentavos
}

// ResultadoCobro devuelve la venta confirmada, pagos creados, vuelto, recargo
// por cuotas en tarjeta y decisión de impresión.
type ResultadoCobro struct {
	Venta                    dominio.Venta
	Pagos                    []PagoRegistrado
	EfectivoRecibidoCentavos dinero.Centavos
	VueltoCentavos           dinero.Centavos
	RecargoTarjetaCentavos   dinero.Centavos
	Imprimir                 bool
}

// payloadVentaConfirmada es VentaConfirmada. ConfirmadaEn (UTC, = fecha_hora
// de la venta) es nil en los eventos viejos (T-PC1-16): el repartidor no
// publica derivados sin ella.
type payloadVentaConfirmada struct {
	VentaID        int64      `json:"venta_id"`
	NumeroTicket   int64      `json:"numero_ticket"`
	TurnoID        int64      `json:"turno_id"`
	DispositivoID  int64      `json:"dispositivo_id"`
	Imprimir       bool       `json:"imprimir"`
	AbrirCajon     bool       `json:"abrir_cajon"`
	FacturarManual bool       `json:"facturar_manual"`
	ConfirmadaEn   *time.Time `json:"confirmada_en"`
	// Politica (T-PC3-04) marca los eventos nuevos: sin ella (eventos viejos) no se factura nunca.
	Politica    string `json:"politica,omitempty"`
	CuitFactura string `json:"cuit_factura,omitempty"`
	// TopeCentavos es el tope de RN-09 congelado al abrir el cobro (T-PC3-05, dec. 12): ausente = evento viejo
	// (se factura 99/"0"/5); 0 = tope apagado.
	TopeCentavos *int64 `json:"tope_centavos,omitempty"`
	// ImpresionSorteoID es el cupón que el repartidor pide imprimir después del ticket (0 = no participa).
	ImpresionSorteoID int64 `json:"impresion_sorteo_id,omitempty"`
}

type detalleFiadoSobreLimite struct {
	VentaID               int64           `json:"venta_id"`
	NumeroTicket          int64           `json:"numero_ticket"`
	ClienteID             *int64          `json:"cliente_id"`
	MontoFiadoCentavos    dinero.Centavos `json:"monto_fiado_centavos"`
	SaldoAnteriorCentavos dinero.Centavos `json:"saldo_anterior_centavos"`
	LimiteCentavos        dinero.Centavos `json:"limite_centavos"`
}

type detalleTicketCancelado struct {
	VentaID            int64           `json:"venta_id"`
	NumeroTicket       int64           `json:"numero_ticket"`
	Motivo             string          `json:"motivo"`
	TotalFinalCentavos dinero.Centavos `json:"total_final_centavos"`
	EnEspera           bool            `json:"en_espera,omitempty"` // descartado sin retomarlo
	Celular            string          `json:"celular,omitempty"`   // cancelada desde la PC
}

func copiarInt64Ptr(p *int64) *int64 {
	if p == nil {
		return nil
	}
	v := *p
	return &v
}

func mismoInt64Ptr(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

type detalleCobroDigital struct {
	VentaID      int64                 `json:"venta_id"`
	NumeroTicket int64                 `json:"numero_ticket"`
	Tramos       []detalleTramoDigital `json:"tramos"`
}

type detalleTramoDigital struct {
	Medio         string          `json:"medio"`
	CuentaCobroID *int64          `json:"cuenta_cobro_id,omitempty"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	MarcaTarjeta  *string         `json:"marca_tarjeta,omitempty"`
	Cuotas        *int            `json:"cuotas,omitempty"`
	Lote          *string         `json:"lote,omitempty"`
	Cupon         *string         `json:"cupon,omitempty"`
}

func (s *Servicio) cargarCuentasCobro(ctx context.Context, q db.Ejecutor, tramos []dominio.TramoCobro) (map[int64]dominio.CuentaCobro, error) {
	var cuentas map[int64]dominio.CuentaCobro
	for _, tr := range tramos {
		if tr.CuentaCobroID == nil || *tr.CuentaCobroID <= 0 {
			continue
		}
		if s.pagos == nil {
			return nil, dominio.DatosInvalidos("Las cuentas de cobro no están configuradas.")
		}
		if cuentas == nil {
			cuentas = make(map[int64]dominio.CuentaCobro)
		}
		id := *tr.CuentaCobroID
		if _, ok := cuentas[id]; ok {
			continue
		}
		c, ok, err := s.pagos.ObtenerCuenta(ctx, q, id)
		if err != nil {
			return nil, err
		}
		if ok {
			cuentas[id] = c
		}
	}
	return cuentas, nil
}

func buscarTramoTarjeta(tramos []dominio.TramoCobro) (dominio.TramoCobro, bool) {
	for _, tr := range tramos {
		if tr.Medio == dominio.MedioTarjeta {
			return tr, true
		}
	}
	return dominio.TramoCobro{}, false
}

// CobrarTicket confirma la venta EnCurso del dispositivo en efectivo, medios
// digitales manuales (2/3/4), fiado o mixto dentro de una única transacción
// SQLite (recargo tarjeta AJUSTE + venta + pagos + cargo CC + auditoría + outbox
// VentaConfirmada), verificando PIN y cobrando con TerminalTarjeta fuera de la
// transacción para evitar deadlock o I/O sobre la conexión de escritura.
func (s *Servicio) CobrarTicket(ctx context.Context, p CobrarPedido) (ResultadoCobro, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return ResultadoCobro{}, err
	}

	var (
		preID         int64
		preBruto      dinero.Centavos
		preAjustes    dinero.Centavos
		preTotal      dinero.Centavos
		preClienteID  *int64
		preCantItems  int
		operadorID    int64
		superaLimite  bool
		clienteActivo bool
		resPre        dominio.ResumenCobro
		preParcial    bool
	)

	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, q); err != nil {
			return err
		}
		v, intentos, err := s.ventaParaCobrar(ctx, q, disp.ID)
		if err != nil {
			return err
		}
		if v == nil || !v.TieneItemsActivos() {
			return dominio.ErrTicketVacioCobro
		}
		// N-31: un pedido demorado de otra venta no cobra el ticket que hay ahora, aunque el total coincida.
		// M6: tampoco uno armado con un total que ya no es el del ticket.
		if (p.VentaID != nil && *p.VentaID != v.ID) || cambioElTotal(p.TotalVisto, v) {
			return dominio.ErrTicketModificado
		}
		if p.SoloTotal {
			if err := exigirSoloTotal(v, p.Tramos); err != nil {
				return err
			}
		}
		if v.ClienteID != nil && s.clientes != nil {
			cli, activo, err := s.clientes.ObtenerCliente(ctx, q, *v.ClienteID)
			if err != nil {
				return err
			}
			v.Cliente = &cli
			clienteActivo = activo
		}
		cuentas, err := s.cargarCuentasCobro(ctx, q, p.Tramos)
		if err != nil {
			return err
		}
		resPre, err = validarCierre(v, intentos, p.Tramos, s.fiadoEnabled(), cuentas)
		if err != nil {
			return err
		}
		if s.controlarLotes == nil || s.controlarLotes() {
			if err := dominio.ExigirLoteYCupon(resPre.Tramos); err != nil {
				return err
			}
		}
		preParcial = v.Estado == dominio.VentaEsperandoPago
		cuitC, err := s.cuitFacturaDelCobro(ctx, q, v, resPre.EfectivoCentavos+resPre.FiadoCentavos, p.CUITFactura)
		if err != nil {
			return err
		}
		// Validación fiscal antes de cobrar con la terminal (T-PC3-05): acá solo se evalúa, se guarda dentro de la tx.
		apPre, err := s.aperturaDeCierre(resPre, cuentas, cuitC, p)
		if err != nil {
			return err
		}
		if _, err := s.evaluarApertura(ctx, q, v, apPre); err != nil {
			return err
		}
		if resPre.IncluyeFiado && !clienteActivo {
			return dominio.ErrClienteInactivo
		}
		// Antes del PIN y de la terminal; se repite dentro de la transacción.
		iguales, err := s.parecidasAMano(ctx, q, resPre.Tramos)
		if err != nil {
			return err
		}
		if err := faltaDecidir(iguales, p.TransferenciasVistas); err != nil {
			return err
		}

		preID = v.ID
		preBruto = v.TotalBrutoCentavos
		preAjustes = v.AjustesCentavos
		preTotal = v.TotalFinalCentavos
		preClienteID = copiarInt64Ptr(v.ClienteID)
		preCantItems = len(v.Items)
		operadorID = operador.ID(ctx, v.UsuarioID)
		superaLimite = resPre.SuperaLimiteFiado
		return nil
	})
	if err != nil {
		return ResultadoCobro{}, err
	}

	// Con un Cajero, confirmar a mano un cobro digital pide el PIN del Dueño
	// (RF-77, RN-21); si además hace falta autorizar el fiado, es un solo PIN.
	var autorizadoPor, autorizaManual *int64
	pideManual := resPre.IncluyeDigital && esCajero(ctx)
	if superaLimite || pideManual {
		accion, faltante := AccionFiadoSobreLimite, error(dominio.ErrPINRequerido)
		if !superaLimite {
			accion = AccionCobroDigitalManual
			faltante = dominio.PINRequerido("Ingresá el PIN del Dueño para confirmar el cobro a mano.")
		}
		duenoID, err := s.autorizarDueno(ctx, accion, operadorID, disp.ID, p.PIN, faltante)
		if err != nil {
			return ResultadoCobro{}, err
		}
		autorizadoPor = &duenoID
		if pideManual {
			autorizaManual = &duenoID
		}
	}

	// TerminalTarjeta siempre fuera de EnTransaccion (RNF-08, plan T-PC1-23).
	if tarj, ok := buscarTramoTarjeta(resPre.Tramos); ok {
		if s.pagos == nil {
			return ResultadoCobro{}, dominio.DatosInvalidos("La terminal de tarjeta no está configurada.")
		}
		respTerm, err := s.pagos.CobrarTarjeta(ctx, PedidoTerminalTarjeta{
			ClaveIdempotencia: fmt.Sprintf("venta-%d-manual", preID),
			CuentaCobroID:     *tarj.CuentaCobroID,
			MontoCentavos:     resPre.TarjetaTotalCentavos,
			MarcaTarjeta:      *tarj.MarcaTarjeta,
			Ultimos4:          tarj.Ultimos4,
			Cuotas:            *tarj.Cuotas,
			Lote:              valorTexto(tarj.Lote),
			Cupon:             valorTexto(tarj.Cupon),
		})
		if err != nil {
			return ResultadoCobro{}, err
		}
		if !respTerm.Aprobado {
			msg := strings.TrimSpace(respTerm.Mensaje)
			if msg == "" {
				msg = "La terminal rechazó el cobro con tarjeta."
			}
			return ResultadoCobro{}, dominio.DatosInvalidos(msg)
		}
	}

	var salida ResultadoCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if s.cobros == nil {
			return errors.New("pos: registrador de cobros sin configurar")
		}
		if s.outbox == nil {
			return errors.New("pos: publicador de outbox sin configurar")
		}

		turnoID, err := s.turno.ExigirTurnoAbierto(ctx, tx)
		if err != nil {
			return err
		}
		v, intentos, err := s.ventaParaCobrar(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if v == nil || v.ID != preID || (v.Estado == dominio.VentaEsperandoPago) != preParcial || v.TotalBrutoCentavos != preBruto ||
			v.AjustesCentavos != preAjustes || v.TotalFinalCentavos != preTotal ||
			len(v.Items) != preCantItems || !mismoInt64Ptr(v.ClienteID, preClienteID) {
			return dominio.ErrTicketModificado
		}

		var activoTx bool
		var saldoAnterior, limiteCliente dinero.Centavos
		if v.ClienteID != nil && s.clientes != nil {
			cli, activo, err := s.clientes.ObtenerCliente(ctx, tx, *v.ClienteID)
			if err != nil {
				return err
			}
			v.Cliente = &cli
			activoTx = activo
			saldoAnterior = cli.SaldoCentavos
			limiteCliente = cli.LimiteCentavos
		}
		cuentas, err := s.cargarCuentasCobro(ctx, tx, p.Tramos)
		if err != nil {
			return err
		}

		res, err := validarCierre(v, intentos, p.Tramos, s.fiadoEnabled(), cuentas)
		if err != nil {
			return err
		}
		if res.IncluyeFiado && !activoTx {
			return dominio.ErrClienteInactivo
		}
		cuitFactura, err := s.cuitFacturaDelCobro(ctx, tx, v, res.EfectivoCentavos+res.FiadoCentavos, p.CUITFactura)
		if err != nil {
			return err
		}
		if res.SuperaLimiteFiado && autorizadoPor == nil {
			return dominio.ErrPINRequerido
		}
		apertura, err := s.aperturaDeCierre(res, cuentas, cuitFactura, p)
		if err != nil {
			return err
		}
		if err := s.validarYGuardarApertura(ctx, tx, v, apertura); err != nil {
			return err
		}

		iguales, err := s.parecidasAMano(ctx, tx, res.Tramos)
		if err != nil {
			return err
		}
		if err := s.decidirParecidas(ctx, tx, v, iguales, p.TransferenciasVistas); err != nil {
			return err
		}

		ahora := s.ahora()
		tramosPago := make([]dominio.TramoCobro, len(res.Tramos))
		copy(tramosPago, res.Tramos)

		// Si hay recargo por cuotas de tarjeta, insertar AJUSTE mientras la
		// venta sigue EnCurso (triggers 0006) y sumar al PAGO TARJETA (RN-04). Con tramos
		// ya cobrados la venta está EsperandoPago y el recargo entra como el de Point.
		esperando := v.Estado == dominio.VentaEsperandoPago
		if res.RecargoTarjetaCentavos > 0 {
			cuotas := 1
			primera := true
			for i := range tramosPago {
				if tramosPago[i].Medio != dominio.MedioTarjeta {
					continue
				}
				if primera && tramosPago[i].Cuotas != nil {
					cuotas = *tramosPago[i].Cuotas
				}
				primera = false
				// Recargo por tramo: cada PAGO lleva su base más su propio recargo (RN-04, RN-08).
				rec, err := dominio.CalcularRecargoCuotas(tramosPago[i].MontoCentavos, tramosPago[i].RecargoPB)
				if err != nil {
					return err
				}
				tramosPago[i].MontoCentavos += rec
			}
			if esperando {
				itemAjuste, err := v.AgregarRecargoCobro(res.RecargoTarjetaCentavos, cuotas, ahora)
				if err != nil {
					return err
				}
				if _, err := s.repo.InsertarItem(ctx, tx, itemAjuste); err != nil {
					return err
				}
				if err := s.repo.ActualizarTotalesEnCobro(ctx, tx, *v); err != nil {
					return err
				}
			} else {
				desc := fmt.Sprintf("Recargo tarjeta %d cuotas", cuotas)
				if cuotas == 1 {
					desc = "Recargo tarjeta 1 cuota"
				}
				itemAjuste, err := v.AgregarAjuste(dominio.PedidoAjuste{
					Tipo:        dominio.AjusteRecargo,
					Modo:        dominio.ModoImporte,
					Valor:       int64(res.RecargoTarjetaCentavos),
					Descripcion: desc,
				}, ahora)
				if err != nil {
					return err
				}
				if err := s.guardarItemYActualizarVenta(ctx, tx, v, itemAjuste, false); err != nil {
					return err
				}
			}
		}

		if esperando {
			if v.Estado, err = v.Estado.Aplicar(dominio.EvConfirmarIntegrado); err != nil {
				return err
			}
			v.FechaHora = ahora
			if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEsperandoPago); err != nil {
				return err
			}
		} else {
			if err := v.ConfirmarDirecto(ahora); err != nil {
				return err
			}
			if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEnCurso); err != nil {
				return err
			}
		}

		// Los tramos ya cobrados por Mercado Pago van primero, con su intento y su pago externo.
		tramosTodos := tramosPago
		var integrados []CobroIntegrado
		if esperando {
			var previos []dominio.TramoCobro
			for _, in := range intentos {
				if r := respuestaDe(in); in.Estado == intentoAprobado && r.IDExterno != "" {
					integrados = append(integrados, CobroIntegrado{Tramo: len(previos), IntentoID: in.ID, IDExterno: r.IDExterno, ComisionReal: r.ComisionCentavos})
					previos = append(previos, tramoDeIntento(in, r))
				}
			}
			tramosTodos = append(previos, tramosPago...)
		}

		pagos, err := s.cobros.RegistrarCobroVenta(ctx, tx, RegistroCobroVenta{
			VentaID:            v.ID,
			TurnoID:            turnoID,
			UsuarioID:          operador.ID(ctx, v.UsuarioID),
			ClienteID:          v.ClienteID,
			TotalFinalCentavos: v.TotalFinalCentavos,
			Tramos:             tramosTodos,
			AutorizadoPor:      autorizadoPor,
			Integrados:         integrados,
			FacturarManual:     v.FacturarManual,
		})
		if err != nil {
			return err
		}
		if err := s.vincularCobrosRecibidos(ctx, tx, v, tramosTodos, integrados, pagos); err != nil {
			return err
		}
		if s.qr != nil {
			if err := s.vincularPasadosAMano(ctx, tx, v, intentos); err != nil {
				return err
			}
		}

		if res.SuperaLimiteFiado {
			entID := v.ID
			if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID:     operador.ID(ctx, v.UsuarioID),
				AutorizadoPor: autorizadoPor,
				DispositivoID: disp.ID,
				Accion:        AccionFiadoSobreLimite,
				Entidad:       entidadVenta,
				EntidadID:     &entID,
				Detalle: detalleFiadoSobreLimite{
					VentaID:               v.ID,
					NumeroTicket:          v.NumeroTicket,
					ClienteID:             v.ClienteID,
					MontoFiadoCentavos:    res.FiadoCentavos,
					SaldoAnteriorCentavos: saldoAnterior,
					LimiteCentavos:        limiteCliente,
				},
			}); err != nil {
				return err
			}
		}

		if res.IncluyeDigital {
			entID := v.ID
			var detTramos []detalleTramoDigital
			for _, tr := range tramosPago {
				if tr.Medio == dominio.MedioTransferencia || tr.Medio == dominio.MedioQR || tr.Medio == dominio.MedioTarjeta {
					detTramos = append(detTramos, detalleTramoDigital{
						Medio:         string(tr.Medio),
						CuentaCobroID: tr.CuentaCobroID,
						MontoCentavos: tr.MontoCentavos,
						MarcaTarjeta:  tr.MarcaTarjeta,
						Cuotas:        tr.Cuotas,
						Lote:          tr.Lote,
						Cupon:         tr.Cupon,
					})
				}
			}
			// RN-21: el cobro digital manual lleva el autorizante solo si lo confirma un Cajero.
			if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID:     operador.ID(ctx, v.UsuarioID),
				AutorizadoPor: autorizaManual,
				DispositivoID: disp.ID,
				Accion:        AccionCobroDigitalManual,
				Entidad:       entidadVenta,
				EntidadID:     &entID,
				Detalle: detalleCobroDigital{
					VentaID:      v.ID,
					NumeroTicket: v.NumeroTicket,
					Tramos:       detTramos,
				},
			}); err != nil {
				return err
			}
		}

		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}

		modo, porDefecto := s.impresion()
		// Desde un celular no se imprime solo ni se abre el cajón (T-AND1-02).
		celular := disp.Tipo == sesion.TipoPWA
		imprimir := !celular && dominio.ResolverImpresion(modo, porDefecto, p.Imprimir)
		confirmadaEn := v.FechaHora.UTC()
		tope, err := s.topeCongelado(ctx, tx, v.ID)
		if err != nil {
			return err
		}
		if err := s.descontarStock(ctx, tx, v); err != nil {
			return err
		}
		cupon, err := s.entregarNumeros(ctx, tx, v, res.FiadoCentavos)
		if err != nil {
			return err
		}
		if _, err := s.outbox.Publicar(ctx, tx, EventoVentaConfirmada, payloadVentaConfirmada{
			VentaID:        v.ID,
			NumeroTicket:   v.NumeroTicket,
			TurnoID:        turnoID,
			DispositivoID:  disp.ID,
			Imprimir:       imprimir,
			AbrirCajon:     res.IncluyeEfectivo && !celular,
			FacturarManual: v.FacturarManual,
			ConfirmadaEn:   &confirmadaEn,
			Politica:       s.clavePolitica,
			CuitFactura:    cuitFactura,
			TopeCentavos:   tope,

			ImpresionSorteoID: cupon,
		}); err != nil {
			return err
		}

		salida = ResultadoCobro{
			Venta:                    *v,
			Pagos:                    pagos,
			EfectivoRecibidoCentavos: res.EfectivoRecibidoCentavos,
			VueltoCentavos:           res.VueltoCentavos,
			RecargoTarjetaCentavos:   res.RecargoTarjetaCentavos,
			Imprimir:                 imprimir,
		}
		return nil
	})
	if err != nil {
		return ResultadoCobro{}, err
	}

	s.outbox.Despertar()
	if !desdeCelular(ctx) {
		s.avisarVentaVisor(salida)
	}
	return salida, nil
}

// CancelarTicket cancela el ticket EnCurso del dispositivo (F11, HU-17, 7.4).
// Si tiene ítems activos exige motivo (1..500 caracteres) y audita
// TICKET_CANCELADO sin PIN; si quedó vacío (0 ítems activos) cancela directo
// sin motivo ni auditoría.
func (s *Servicio) CancelarTicket(ctx context.Context, motivo string) (dominio.Venta, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return dominio.Venta{}, err
	}
	var salida dominio.Venta
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		v, err := s.ticketEditable(ctx, tx, disp.ID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrTicketVacioCobro
		}
		ahora := s.ahora()
		if v.TieneItemsActivos() {
			if err := v.CancelarConMotivo(motivo, ahora); err != nil {
				return err
			}
			if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEnCurso); err != nil {
				return err
			}
			entID := v.ID
			if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
				UsuarioID:     operador.ID(ctx, v.UsuarioID),
				AutorizadoPor: nil, // RN-21: cancelar ticket con ítems se audita sin PIN
				DispositivoID: disp.ID,
				Accion:        AccionTicketCancelado,
				Entidad:       entidadVenta,
				EntidadID:     &entID,
				Detalle: detalleTicketCancelado{
					VentaID:            v.ID,
					NumeroTicket:       v.NumeroTicket,
					Motivo:             *v.MotivoCancelacion,
					TotalFinalCentavos: v.TotalFinalCentavos,
				},
			}); err != nil {
				return err
			}
		} else {
			if err := v.CancelarVacia(ahora); err != nil {
				return err
			}
			if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEnCurso); err != nil {
				return err
			}
		}
		if err := s.hidratarCliente(ctx, tx, v); err != nil {
			return err
		}
		salida = *v
		return nil
	})
	if err != nil {
		return dominio.Venta{}, err
	}
	return salida, nil
}

// validarCierre valida los tramos con los que se cierra la venta: el total de un ticket en curso, o
// el restante de una venta que ya tiene tramos cobrados (T-PC2-07).
func validarCierre(v *dominio.Venta, intentos []IntentoQR, tramos []dominio.TramoCobro, fiado bool,
	cuentas map[int64]dominio.CuentaCobro) (dominio.ResumenCobro, error) {
	// Un Point de esta venta pasado a manual se termina a mano con su cuenta, aunque sea «solo Point» (RF-77, RN-14).
	for _, id := range cuentasPointAMano(intentos) {
		if c, ok := cuentas[id]; ok {
			c.SinTarjetaManual = false
			cuentas[id] = c
		}
	}
	if v != nil && v.Estado == dominio.VentaEsperandoPago {
		return dominio.ValidarCobroRestante(v, previosDe(intentos), tramos, fiado, cuentas)
	}
	return dominio.ValidarCobroConCuentas(v, tramos, fiado, cuentas)
}
