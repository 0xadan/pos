package servicio

import (
	"context"
	"errors"
	"log/slog"
	"pos/backend/internal/shared/operador"
	"slices"
	"strings"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

// Cobros en tramos (T-PC2-07, RF-06, RF-08, RF-53, RN-04): una venta EsperandoPago puede
// tener varios intentos integrados aprobados. Mientras lo cobrado no llegue al total la venta
// sigue EsperandoPago; con el total, una sola transacción guarda todos los PAGO y el evento.

// medioDe es el medio de pago que le corresponde a un intento de cobro.
func medioDe(i IntentoQR) dominio.MedioPago {
	switch {
	case esTransferencia(i):
		return dominio.MedioTransferencia
	case esPoint(i):
		return dominio.MedioTarjeta
	}
	return dominio.MedioQR
}

// esManualPendiente: un Timeout que el cajero pasó a mano y Mercado Pago todavía no cerró.
func esManualPendiente(i IntentoQR) bool {
	return i.Estado == intentoTimeout && respuestaDe(i).PasadoManual
}

// cuentasPointAMano son las cuentas con un Point de la venta pasado a manual y sin cerrar.
func cuentasPointAMano(intentos []IntentoQR) []int64 {
	out := []int64{}
	for _, i := range intentos {
		if esPoint(i) && esManualPendiente(i) && !slices.Contains(out, i.CuentaCobroID) {
			out = append(out, i.CuentaCobroID)
		}
	}
	return out
}

// abiertoActivo: hay una espera en curso (un Timeout pasado a mano ya no es una espera).
func abiertoActivo(i IntentoQR) bool { return intentoAbierto(i) && !esManualPendiente(i) }

// previosDe son los tramos que ya cuentan para el restante: los aprobados, y los pasados a
// mano (que figuran pero no restan).
func previosDe(intentos []IntentoQR) []dominio.TramoPrevio {
	var out []dominio.TramoPrevio
	for _, i := range intentos {
		switch {
		case i.Estado == intentoAprobado:
			out = append(out, dominio.TramoPrevio{Medio: medioDe(i), CuentaCobroID: i.CuentaCobroID, MontoCentavos: i.MontoCentavos})
		case esManualPendiente(i):
			out = append(out, dominio.TramoPrevio{Medio: medioDe(i), CuentaCobroID: i.CuentaCobroID, MontoCentavos: i.MontoCentavos, PasadoManual: true})
		}
	}
	return out
}

// cubiertoPor suma lo cobrado por los tramos aprobados, sin contar el intento excepto.
func cubiertoPor(intentos []IntentoQR, excepto int64) dinero.Centavos {
	var suma dinero.Centavos
	for _, i := range intentos {
		if i.Estado == intentoAprobado && i.ID != excepto {
			suma += i.MontoCentavos
		}
	}
	return suma
}

func hayAprobado(intentos []IntentoQR) bool {
	for _, i := range intentos {
		if i.Estado == intentoAprobado {
			return true
		}
	}
	return false
}

func hayAbierto(intentos []IntentoQR) bool {
	for _, i := range intentos {
		if abiertoActivo(i) {
			return true
		}
	}
	return false
}

// pagoSinCerrar devuelve el Timeout de la venta cuyo pago ya llegó (D6), si lo hay.
func pagoSinCerrar(intentos []IntentoQR) (IntentoQR, respuestaIntento, bool) {
	for _, i := range intentos {
		if i.Estado != intentoTimeout {
			continue
		}
		if r, ok := pagadoSinCobrar(i); ok {
			return i, r, true
		}
	}
	return IntentoQR{}, respuestaIntento{}, false
}

func (s *Servicio) intentosDe(ctx context.Context, q db.Ejecutor, ventaID int64) ([]IntentoQR, error) {
	if s.qr == nil {
		return nil, nil
	}
	return s.qr.IntentosDeVenta(ctx, q, ventaID)
}

// ventaDelTramo elige la venta sobre la que se abre un tramo integrado: la que espera el pago
// (con tramos ya aprobados) o el ticket en curso. Si hay una espera abierta y el pedido la
// repite, devuelve ese intento; si no es lo mismo, el cobro está en curso.
func (s *Servicio) ventaDelTramo(ctx context.Context, tx db.Ejecutor, dispositivoID int64, repite func(IntentoQR) bool) (
	*dominio.Venta, []IntentoQR, *IntentoQR, error) {
	abierta, err := s.repo.LeerEsperandoPago(ctx, tx, dispositivoID)
	if err != nil {
		return nil, nil, nil, err
	}
	if abierta == nil {
		v, err := s.repo.LeerEnCurso(ctx, tx, dispositivoID)
		if err != nil || v == nil {
			return v, nil, nil, err
		}
		intentos, err := s.intentosDe(ctx, tx, v.ID)
		return v, intentos, nil, err
	}
	intentos, err := s.intentosDe(ctx, tx, abierta.ID)
	if err != nil {
		return nil, nil, nil, err
	}
	if n := len(intentos); n > 0 && abiertoActivo(intentos[n-1]) {
		if repite(intentos[n-1]) {
			return nil, nil, &intentos[n-1], nil
		}
		return nil, nil, nil, dominio.ErrCobroEnCurso
	}
	if !hayAprobado(intentos) {
		return nil, nil, nil, dominio.ErrCobroEnCurso
	}
	return abierta, intentos, nil, nil
}

// iniciarPagoIntegrado lleva la venta a EsperandoPago con el primer tramo; con tramos ya
// aprobados sigue como está.
func (s *Servicio) iniciarPagoIntegrado(ctx context.Context, tx db.Ejecutor, v *dominio.Venta) error {
	if v.Estado != dominio.VentaEnCurso {
		return nil
	}
	var err error
	if v.Estado, err = v.Estado.Aplicar(dominio.EvIniciarPagoIntegrado); err != nil {
		return err
	}
	return s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEnCurso)
}

// validarTramo exige que no haya un cobro pasado a mano sin resolver en la venta o la cuenta y
// valida el monto, la cuenta y las repeticiones del tramo nuevo.
func (s *Servicio) validarTramo(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, intentos []IntentoQR, tramo dominio.TramoCobro) error {
	if err := s.exigirSinResolver(ctx, tx, v, *tramo.CuentaCobroID); err != nil {
		return err
	}
	cuentas, err := s.cargarCuentasCobro(ctx, tx, []dominio.TramoCobro{tramo})
	if err != nil {
		return err
	}
	var previos []dominio.TramoPrevio
	if v.Estado == dominio.VentaEsperandoPago {
		previos = previosDe(intentos)
	}
	return dominio.ValidarTramoIntegrado(v, previos, tramo, cuentas)
}

// exigirSinResolver responde ErrIntentoSinResolver si un Timeout pasado a mano ocupa la venta
// o la cuenta: no se abre otro cobro integrado hasta que Mercado Pago lo cierre (RF-77, RN-14).
func (s *Servicio) exigirSinResolver(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, cuentaID int64) error {
	abiertos, err := s.qr.IntentosAbiertos(ctx, tx)
	if err != nil {
		return err
	}
	var hallado *IntentoQR
	for k, i := range abiertos {
		if !esManualPendiente(i) || (i.VentaID != v.ID && i.CuentaCobroID != cuentaID) {
			continue
		}
		_, conPago := pagadoSinCobrar(i)
		if hallado == nil || (conPago && i.VentaID == v.ID) {
			hallado = &abiertos[k]
		}
	}
	if hallado == nil {
		return nil
	}
	dueña, err := s.repo.LeerVentaPorID(ctx, tx, hallado.VentaID)
	if err != nil {
		return err
	}
	if dueña == nil {
		return dominio.ErrNoExiste
	}
	nombre := "MP"
	if s.pagos != nil {
		if c, ok, err := s.pagos.ObtenerCuenta(ctx, tx, hallado.CuentaCobroID); err != nil {
			return err
		} else if ok && strings.TrimSpace(c.Nombre) != "" {
			nombre = c.Nombre
		}
	}
	_, conPago := pagadoSinCobrar(*hallado)
	return dominio.ErrIntentoSinResolver(nombre, dueña.NumeroTicket, conPago && hallado.VentaID == v.ID)
}

// ventaParaCobrar es la venta que cierra CobrarTicket: el ticket en curso o la venta que espera
// el resto de un cobro con tramos aprobados. Con una espera abierta no hay cierre posible.
func (s *Servicio) ventaParaCobrar(ctx context.Context, q db.Ejecutor, dispositivoID int64) (*dominio.Venta, []IntentoQR, error) {
	abierta, err := s.repo.LeerEsperandoPago(ctx, q, dispositivoID)
	if err != nil {
		return nil, nil, err
	}
	if abierta != nil {
		intentos, err := s.intentosDe(ctx, q, abierta.ID)
		if err != nil {
			return nil, nil, err
		}
		if hayAbierto(intentos) || !hayAprobado(intentos) {
			return nil, nil, dominio.ErrCobroEnCurso
		}
		return abierta, intentos, nil
	}
	v, err := s.repo.LeerEnCurso(ctx, q, dispositivoID)
	if err != nil || v == nil {
		return nil, nil, err
	}
	intentos, err := s.intentosDe(ctx, q, v.ID)
	return v, intentos, err
}

// PagoParcial es un pago de la venta que todavía espera el resto (GET /api/caja/ticket).
type PagoParcial struct {
	Medio         string          `json:"medio"`
	CuentaCobroID int64           `json:"cuenta_cobro_id"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	PasadoManual  bool            `json:"pasado_manual,omitempty"`
}

// EstadoCobroTicket resume el cobro en tramos del dispositivo: lo ya cobrado, lo que falta y si
// hay una espera abierta. Es nil mientras la venta no tenga un tramo aprobado.
type EstadoCobroTicket struct {
	PagosParciales   []PagoParcial
	RestanteCentavos dinero.Centavos
	CobroAbierto     bool
}

// EstadoCobroTicket lee el cobro en tramos de la venta que espera el resto, o nil.
func (s *Servicio) EstadoCobroTicket(ctx context.Context) (*EstadoCobroTicket, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil || s.qr == nil {
		return nil, err
	}
	var out *EstadoCobroTicket
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		v, err := s.repo.LeerEsperandoPago(ctx, q, disp.ID)
		if err != nil || v == nil {
			return err
		}
		intentos, err := s.intentosDe(ctx, q, v.ID)
		if err != nil || !hayAprobado(intentos) {
			return err
		}
		e := &EstadoCobroTicket{RestanteCentavos: v.TotalFinalCentavos - cubiertoPor(intentos, 0), CobroAbierto: hayAbierto(intentos)}
		for _, i := range intentos {
			if i.Estado == intentoAprobado || esManualPendiente(i) {
				e.PagosParciales = append(e.PagosParciales, PagoParcial{Medio: string(medioDe(i)), CuentaCobroID: i.CuentaCobroID,
					MontoCentavos: i.MontoCentavos, PasadoManual: i.Estado != intentoAprobado})
			}
		}
		out = e
		return nil
	})
	return out, err
}

// tramoDeIntento arma el tramo del PAGO de un intento aprobado.
func tramoDeIntento(i IntentoQR, r respuestaIntento) dominio.TramoCobro {
	cuenta := i.CuentaCobroID
	tr := dominio.TramoCobro{Medio: medioDe(i), MontoCentavos: i.MontoCentavos, CuentaCobroID: &cuenta}
	if t := r.Tarjeta; t != nil && tr.Medio == dominio.MedioTarjeta {
		if m := strings.TrimSpace(t.Marca); m != "" {
			tr.MarcaTarjeta = &m
		}
		if u := strings.TrimSpace(t.Ultimos4); u != "" {
			tr.Ultimos4 = &u
		}
		if t.Cuotas > 0 {
			c := t.Cuotas
			tr.Cuotas = &c
		}
		if l := strings.TrimSpace(t.Lote); l != "" {
			tr.Lote = &l
		}
		if c := strings.TrimSpace(t.Cupon); c != "" {
			tr.Cupon = &c
		}
	}
	return tr
}

// confirmarIntegrado confirma la venta con todos sus tramos integrados (los ya aprobados y el
// actual): una sola transacción, un solo VentaConfirmada y sin abrir el cajón. ra es lo que se
// guardará del tramo actual (con su id_externo y los datos de tarjeta).
//
// No valida rubros, receptor ni tope: sus tramos son todos integrados y ya se validaron al abrir (dec. 18), y su parte
// efectivo/fiado sin pago es siempre 0, así que no hay `C` que topar. Si algún día entra acá un tramo de efectivo o
// fiado con `C`, hay que validar el tope de esa `C` en esta transacción (nota del Dueño delegado, T-PC3-05).
func (s *Servicio) confirmarIntegrado(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, actual IntentoQR, ra respuestaIntento) error {
	turnoID, err := s.turno.ExigirTurnoAbierto(ctx, tx)
	if err != nil {
		return err
	}
	intentos, err := s.qr.IntentosDeVenta(ctx, tx, v.ID)
	if err != nil {
		return err
	}
	var (
		tramos     []dominio.TramoCobro
		integrados []CobroIntegrado
	)
	imprimir := actual.Imprimir // basta con que lo haya pedido cualquier tramo
	agregar := func(i IntentoQR, r respuestaIntento) {
		integrados = append(integrados, CobroIntegrado{Tramo: len(tramos), IntentoID: i.ID, IDExterno: r.IDExterno, ComisionReal: r.ComisionCentavos})
		tramos = append(tramos, tramoDeIntento(i, r))
	}
	for _, i := range intentos {
		if r := respuestaDe(i); i.ID != actual.ID && i.Estado == intentoAprobado && r.IDExterno != "" {
			agregar(i, r)
			imprimir = imprimir || i.Imprimir
		}
	}
	agregar(actual, ra)
	// La parte efectivo/fiado con C se resuelve igual que en los otros cobros (RN-16, ADR 0040).
	// Hoy inalcanzable: los tramos de confirmarIntegrado son siempre de medios integrados (QR/Point), así que
	// parteSinPago es 0 y cuitFacturaDelCobro devuelve "" sin consultar; no se abre el intento con el CUIT resuelto
	// porque no hace falta. Queda por si un tramo efectivo/fiado entra algún día.
	var parteSinPago dinero.Centavos
	for _, t := range tramos {
		if t.Medio == dominio.MedioEfectivo || t.Medio == dominio.MedioFiado {
			parteSinPago += t.MontoCentavos
		}
	}
	cuitFactura, err := s.cuitFacturaDelCobro(ctx, tx, v, parteSinPago, "")
	if err != nil {
		return err
	}
	if v.Estado, err = v.Estado.Aplicar(dominio.EvConfirmarIntegrado); err != nil {
		return err
	}
	v.FechaHora = s.ahora()
	if err := s.repo.ActualizarEstadoVenta(ctx, tx, *v, dominio.VentaEsperandoPago); err != nil {
		return err
	}
	pagos, err := s.cobros.RegistrarCobroVenta(ctx, tx, RegistroCobroVenta{
		VentaID:            v.ID,
		TurnoID:            turnoID,
		UsuarioID:          operador.ID(ctx, v.UsuarioID),
		ClienteID:          v.ClienteID,
		TotalFinalCentavos: v.TotalFinalCentavos,
		Tramos:             tramos,
		Integrados:         integrados,
	})
	if err != nil {
		return err
	}
	if err := s.vincularCobrosRecibidos(ctx, tx, v, tramos, integrados, pagos); err != nil {
		return err
	}
	confirmadaEn := v.FechaHora.UTC()
	tope, err := s.topeCongelado(ctx, tx, v.ID)
	if err != nil {
		return err
	}
	// Sin revalidar receptor, rubros ni caché (dec. 18): el pago aprobado siempre confirma. Si algún día entra un
	// tramo efectivo/fiado acá, habría que validar también el tope de la C.
	if err := s.descontarStock(ctx, tx, v); err != nil {
		return err
	}
	var fiado dinero.Centavos
	for _, t := range tramos {
		if t.Medio == dominio.MedioFiado {
			fiado += t.MontoCentavos
		}
	}
	cupon, err := s.entregarNumeros(ctx, tx, v, fiado)
	if err != nil {
		return err
	}
	_, err = s.outbox.Publicar(ctx, tx, EventoVentaConfirmada, payloadVentaConfirmada{
		VentaID:        v.ID,
		NumeroTicket:   v.NumeroTicket,
		TurnoID:        turnoID,
		DispositivoID:  v.DispositivoID,
		Imprimir:       imprimir,
		FacturarManual: v.FacturarManual,
		ConfirmadaEn:   &confirmadaEn,
		Politica:       s.clavePolitica,
		CuitFactura:    cuitFactura,
		TopeCentavos:   tope,

		ImpresionSorteoID: cupon,
	})
	return err
}

// vincularCobrosRecibidos, ya guardados los PAGO de transferencia: el manual se empareja con su
// COBRO_RECIBIDO (RN-03, RN-23.3) y el integrado le anota su pago_id sin cambiarle el estado.
func (s *Servicio) vincularCobrosRecibidos(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, tramos []dominio.TramoCobro,
	integrados []CobroIntegrado, pagos []PagoRegistrado) error {
	if s.qr == nil {
		return nil
	}
	for k, tr := range tramos {
		// También el QR y la tarjeta a mano: pueden ser un cobro recibido ya facturado (ADR 0114).
		if (tr.Medio != dominio.MedioTransferencia && tr.Medio != dominio.MedioQR && tr.Medio != dominio.MedioTarjeta) || k >= len(pagos) {
			continue
		}
		integrado := false
		for _, in := range integrados {
			integrado = integrado || in.Tramo == k
		}
		// El vínculo es todo o nada por pareja y nunca revierte una venta ya cobrada.
		err := db.EnSavepoint(ctx, tx, "vinculo_cobro", func() error {
			if integrado && tr.Medio == dominio.MedioTransferencia {
				_, err := s.qr.AnotarCobroRecibidoIntegrado(ctx, tx, pagos[k].ID)
				return err
			}
			return s.qr.VincularTransferenciaManual(ctx, tx, pagos[k].ID)
		})
		if errors.Is(err, db.ErrSavepointRoto) {
			return err
		}
		if err != nil {
			slog.WarnContext(ctx, "no se pudo vincular el cobro recibido con la venta; la venta queda confirmada",
				"pago_id", pagos[k].ID, "error", err)
			s.auditarVinculoFallido(ctx, tx, v, pagos[k].ID, 0)
		}
	}
	return nil
}

// detalleVinculoFallido: solo ids y el ticket; el error técnico va al log, no a la auditoría.
type detalleVinculoFallido struct {
	VentaID      int64 `json:"venta_id"`
	NumeroTicket int64 `json:"numero_ticket"`
	PagoID       int64 `json:"pago_id,omitempty"`
	IntentoID    int64 `json:"intento_id,omitempty"`
}

// auditarVinculoFallido deja constancia de un vínculo que no se pudo hacer (RN-23, RN-21). Va en
// su propio savepoint: si la auditoría falla, solo se loguea y la venta sigue confirmada.
func (s *Servicio) auditarVinculoFallido(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, pagoID, intentoID int64) {
	err := db.EnSavepoint(ctx, tx, "aud_vinculo", func() error {
		entID := v.ID
		_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID:     operador.ID(ctx, v.UsuarioID),
			DispositivoID: v.DispositivoID,
			Accion:        AccionVinculoCobroFallido,
			Entidad:       entidadVenta,
			EntidadID:     &entID,
			Detalle:       detalleVinculoFallido{VentaID: v.ID, NumeroTicket: v.NumeroTicket, PagoID: pagoID, IntentoID: intentoID},
		})
		return err
	})
	if err != nil {
		slog.WarnContext(ctx, "no se pudo auditar el vínculo fallido", "venta_id", v.ID, "error", err)
	}
}

// vincularPasadosAMano, ya guardados los PAGO manuales del cierre: un Timeout pasado a mano cuyo
// pago ya llegó (D6) y coincide con un tramo manual se vincula en el acto y pasa a Aprobado. Lo
// que no coincide queda para el poller (D1). No llama a Mercado Pago.
func (s *Servicio) vincularPasadosAMano(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, intentos []IntentoQR) error {
	for _, t := range intentos {
		if !esManualPendiente(t) {
			continue
		}
		err := db.EnSavepoint(ctx, tx, "vinculo_pasado", func() error { return s.vincularPasadoAMano(ctx, tx, v, t) })
		if errors.Is(err, db.ErrSavepointRoto) {
			return err
		}
		if err != nil {
			slog.WarnContext(ctx, "no se pudo vincular un pago pasado a mano; la venta queda confirmada",
				"intento_id", t.ID, "error", err)
			s.auditarVinculoFallido(ctx, tx, v, 0, t.ID)
		}
	}
	return nil
}

func (s *Servicio) vincularPasadoAMano(ctx context.Context, tx db.Ejecutor, v *dominio.Venta, t IntentoQR) error {
	r := respuestaDe(t)
	if r.Status != "processed" || r.Revisar {
		return nil
	}
	id := r.IDExterno
	if id == "" && r.PagoID != "" {
		id = "mp:" + r.PagoID
	}
	if id == "" {
		return nil
	}
	usado, err := s.qr.PagoExternoUsado(ctx, tx, id)
	if err != nil || usado {
		return err
	}
	vinculado, err := s.qr.VincularPagoManual(ctx, tx, v.ID, t.CuentaCobroID, string(medioDe(t)), t.MontoCentavos, id)
	if err != nil || !vinculado {
		return err
	}
	r.IDExterno, r.Revisar, r.Motivo = id, false, ""
	respuesta, err := r.texto()
	if err != nil {
		return err
	}
	return s.qr.CambiarIntento(ctx, tx, t.ID, intentoTimeout, intentoAprobado, "", respuesta)
}

// errPagoSinCerrarDe arma ErrPagoSinCerrar con el monto del pago ya llegado (D6).
func errPagoSinCerrarDe(r respuestaIntento, i IntentoQR) error {
	monto := r.MontoCentavos
	if monto == 0 {
		monto = i.MontoCentavos
	}
	return dominio.ErrPagoSinCerrar(monto)
}

// resolucionPago es lo que quedó escrito al resolver un pago que Mercado Pago informó.
type resolucionPago struct {
	hacia      string // estado del intento tras la resolución
	guardado   string // respuesta_json nueva ("" si no se escribió nada)
	confirmada bool
	parcial    bool
	restante   dinero.Centavos
	sinVenta   *PagoQRSinVenta
	sinCobrar  *PagoQRSinCobrar
	cuotas     *AvisoCuotas // Point pagado en otra cantidad de cuotas (CP-85)
}

// pagoLlegado es un pago aprobado que informó Mercado Pago para un intento (QR o Point). Todo
// se decide dentro de la transacción de escritura, releyendo la venta y el intento.
type pagoLlegado struct {
	cur       IntentoQR        // el intento, leído en la transacción
	v         *dominio.Venta   // la venta, leída en la transacción
	recibido  respuestaIntento // lo guardado más lo que informó Mercado Pago
	idExterno string
	monto     dinero.Centavos // lo que informó Mercado Pago
	coincide  bool
	usado     bool
	ordenID   string
	recargo   dinero.Centavos // Point: recargo por cuotas que entra como AJUSTE al aprobar
	cuotas    int
	// cuotasPagadas son las que informó la terminal (0: no las informó y no se comparan).
	cuotasPagadas int
}

func (p pagoLlegado) viaPoint() bool { return esPoint(p.cur) }

// cambiarEnTx lleva el intento al estado hacia (desde Creado pasa primero por EsperandoPago).
func (s *Servicio) cambiarEnTx(ctx context.Context, tx db.Ejecutor, cur IntentoQR, hacia, ordenID, respuesta string) error {
	desde := cur.Estado
	if desde == intentoCreado && hacia != intentoTimeout && hacia != intentoCreado {
		if err := s.qr.CambiarIntento(ctx, tx, cur.ID, intentoCreado, intentoEsperando, ordenID, ""); err != nil {
			return err
		}
		desde = intentoEsperando
	}
	return s.qr.CambiarIntento(ctx, tx, cur.ID, desde, hacia, ordenID, respuesta)
}

// resolverPago decide qué pasa con un pago de Mercado Pago según la venta (7.4, CU-01 Alt. D):
//   - la venta espera este cobro: tramo aprobado, y con el total cubierto cierra la venta;
//   - la venta sigue abierta tras pasar a mano: se avisa una sola vez (D6) y el intento queda Timeout;
//   - la venta ya se cerró: se vincula al PAGO manual o, si no coincide, se avisa y se audita (D1).
func (s *Servicio) resolverPago(ctx context.Context, tx db.Ejecutor, p pagoLlegado) (resolucionPago, error) {
	var (
		res = resolucionPago{hacia: intentoAprobado}
		cur = p.cur
		v   = p.v
		rec = p.recibido
		err error
	)
	switch {
	case v.Estado == dominio.VentaEsperandoPago && !rec.PasadoManual:
		intentos, err := s.qr.IntentosDeVenta(ctx, tx, v.ID)
		if err != nil {
			return res, err
		}
		cubierto := cubiertoPor(intentos, cur.ID) + cur.MontoCentavos
		total := v.TotalFinalCentavos + p.recargo
		if p.usado || !p.coincide || cubierto > total {
			res.hacia = intentoTimeout
			if rec.Revisar {
				return resolucionPago{}, nil // ya está anotado y auditado
			}
			rec.Revisar = true
			switch {
			case p.usado:
				rec.Motivo = "Ese pago de Mercado Pago ya está en otra venta. Revisalo en Mercado Pago."
			case !p.coincide:
				rec.Motivo = noCoincide(p.monto, cur.MontoCentavos)
			default:
				rec.Motivo = "La venta ya no esperaba este cobro. Revisalo en Mercado Pago."
			}
			if err := s.auditarQR(ctx, tx, AccionPagoQRNoCoincide, v, cur, p.monto, p.idExterno); err != nil {
				return res, err
			}
			break
		}
		if p.recargo > 0 {
			item, err := v.AgregarRecargoCobro(p.recargo, p.cuotas, s.ahora())
			if err != nil {
				return res, err
			}
			if _, err := s.repo.InsertarItem(ctx, tx, item); err != nil {
				return res, err
			}
			if err := s.repo.ActualizarTotalesEnCobro(ctx, tx, *v); err != nil {
				return res, err
			}
		}
		rec.IDExterno, rec.Revisar, rec.Motivo = p.idExterno, false, ""
		if p.viaPoint() && p.cuotasPagadas > 0 && rec.Cuotas > 0 && p.cuotasPagadas != rec.Cuotas {
			rec.CuotasDistintas = true
			aviso := vistaCuotas(cur, v, rec)
			res.cuotas = &aviso
			if err := s.auditarCuotas(ctx, tx, v, cur, aviso, p.idExterno); err != nil {
				return res, err
			}
		}
		if cubierto == total {
			if err := s.confirmarIntegrado(ctx, tx, v, cur, rec); err != nil {
				return res, err
			}
			res.confirmada = true
		} else {
			res.parcial, res.restante = true, total-cubierto
		}
	case v.Estado == dominio.VentaEnCurso || v.Estado == dominio.VentaPausada || v.Estado == dominio.VentaEsperandoPago:
		// El cajero todavía no cerró el ticket: se resuelve al cobrarlo o cancelarlo. Mientras
		// tanto se avisa una sola vez (D6).
		res.hacia = cur.Estado
		if _, avisado := pagadoSinCobrar(cur); avisado || p.usado {
			return resolucionPago{}, nil
		}
		rec.SinCobrar, rec.IDExterno = true, p.idExterno
		if !p.coincide {
			rec.Revisar, rec.Motivo = true, noCoincide(p.monto, cur.MontoCentavos)
		}
		res.guardado, err = rec.texto()
		if err != nil {
			return res, err
		}
		aviso := vistaSinCobrar(cur, v, p.monto)
		res.sinCobrar = &aviso
		return res, s.qr.CambiarIntento(ctx, tx, cur.ID, cur.Estado, cur.Estado, "", res.guardado)
	default:
		if p.usado {
			res.hacia = intentoCancelado
			// En la caja se cierra callado; si la PC canceló la venta de un celular, se avisa para revisar.
			if rec.CanceladaEnPC {
				rec.Aviso = mensajePagoEnOtraVenta
				aviso := vistaSinVenta(cur, v, p.monto, rec.Aviso)
				res.sinVenta = &aviso
				if err := s.auditarQRMotivo(ctx, tx, AccionPagoQRNoCoincide, v, cur, p.monto, p.idExterno,
					motivoPagoEnOtraVenta); err != nil {
					return res, err
				}
			}
			break
		}
		vinculado := false
		if p.coincide && v.Estado != dominio.VentaCancelada {
			if vinculado, err = s.qr.VincularPagoManual(ctx, tx, v.ID, cur.CuentaCobroID, string(medioDe(cur)), cur.MontoCentavos, p.idExterno); err != nil {
				return res, err
			}
		}
		if vinculado {
			break
		}
		rec.Aviso = "Entró un pago " + p.etiquetaPago() + " de " + dinero.FormatearPantalla(p.monto) + " sin venta: devolvelo desde MP"
		aviso := vistaSinVenta(cur, v, p.monto, rec.Aviso)
		res.sinVenta = &aviso
		if err := s.auditarQR(ctx, tx, AccionPagoQRSinVenta, v, cur, p.monto, p.idExterno); err != nil {
			return res, err
		}
	}
	if res.hacia == intentoAprobado || res.hacia == intentoCancelado {
		rec.Revisar, rec.Motivo = false, ""
	}
	if res.guardado, err = rec.texto(); err != nil {
		return res, err
	}
	return res, s.cambiarEnTx(ctx, tx, cur, res.hacia, p.ordenID, res.guardado)
}

func (p pagoLlegado) etiquetaPago() string {
	if p.viaPoint() {
		return "con tarjeta"
	}
	return "QR"
}
