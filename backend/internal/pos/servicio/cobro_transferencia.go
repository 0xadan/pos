package servicio

import (
	"context"
	"slices"
	"strconv"
	"time"

	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/sesion"
)

// Cobro por transferencia automática (RF-08, RN-03, CP-06): la caja busca la
// transferencia en Mercado Pago cada 2 s y el cajero la confirma con un toque.
// El intento no tiene orden: la espera vive en el poller por cuenta (ADR 0031).

// Medios del cobro integrado, como los ve la pantalla.
const (
	MedioQRCobro            = "QR"
	MedioTransferenciaCobro = "TRANSFERENCIA"
)

// margenIndexado es lo que se sigue buscando después de la ventana: Mercado
// Pago tarda en indexar un pago.
const margenIndexado = 30 * time.Second

var (
	errTransferenciaApagada = &dominio.Error{Codigo: "no_disponible", Mensaje: "El cobro automático por transferencia está apagado."}
	errNoEsTransferencia    = dominio.DatosInvalidos("Este cobro no es una transferencia.")
	errNoOfrecida           = &dominio.Error{Codigo: "transferencia_no_ofrecida", Mensaje: "Esa transferencia no está en la lista. Elegí otra."}
	errTransfYaUsada        = &dominio.Error{Codigo: "transferencia_usada", Mensaje: "Esa transferencia ya se usó en otra venta. Elegí otra."}
)

// VentanaTransferencia es la ventana de búsqueda de una transferencia (RN-03).
type VentanaTransferencia struct {
	Antes, Despues time.Duration
	// TicketMax: hasta cuánto antes de abrir el cobro llega la búsqueda de un ticket viejo (cero: 12 h).
	TicketMax time.Duration
}

// VentanaDe arma la ventana desde transferencia_ventana: fuera de 0–60 min vale 3/5.
func VentanaDe(antesMin, despuesMin int) VentanaTransferencia {
	if antesMin < 0 || antesMin > 60 || despuesMin < 0 || despuesMin > 60 {
		antesMin, despuesMin = 3, 5
	}
	return VentanaTransferencia{Antes: time.Duration(antesMin) * time.Minute, Despues: time.Duration(despuesMin) * time.Minute}
}

// CandidataTransferencia es una transferencia que Mercado Pago informó y que espera "Confirmar".
type CandidataTransferencia struct {
	ID            int64           `json:"id"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	Creado        time.Time       `json:"creado"`
	E2EFin        string          `json:"e2e_fin"`
	// ComisionCentavos es la comisión real que informó MP (RN-26, ADR 0055); nil si no llegó.
	// Es interno: nunca sale por la API de la caja (cobro_qr.go lo quita).
	ComisionCentavos *dinero.Centavos `json:"comision_centavos,omitempty"`
	// NombrePagador (corto, ADR 0100) y Facturada solo se completan al mostrar: no se guardan en el intento, y el nombre
	// va únicamente en la respuesta HTTP, nunca en el aviso de /ws ni en logs.
	NombrePagador string `json:"nombre_pagador,omitempty"`
	Facturada     *bool  `json:"facturada,omitempty"`
}

// TransferenciaUsada es una transferencia del mismo monto que ya está en otra venta (CP-06).
type TransferenciaUsada struct {
	ID            int64           `json:"id"`
	MontoCentavos dinero.Centavos `json:"monto_centavos"`
	Creado        time.Time       `json:"creado"`
	E2EFin        string          `json:"e2e_fin"`
	// VentaNumeroTicket es la venta que la usó; nil si la usó un cobro de cuenta.
	VentaNumeroTicket *int64 `json:"venta_numero_ticket"`
}

// PedidoCobroTransferencia inicia el cobro por transferencia automática, por el total.
type PedidoCobroTransferencia struct {
	// VentaID es la venta que la pantalla estaba cobrando (N-39). nil = el ticket abierto, sin comprobar.
	VentaID *int64
	// TotalVisto es el total del ticket que se veía al confirmar (M6). nil = sin comprobar.
	TotalVisto    *dinero.Centavos
	CuentaCobroID int64
	MontoCentavos dinero.Centavos
	Imprimir      *bool
	// Receptor y ConfirmoRubro: validación al abrir el cobro (T-PC3-05, RN-09, RF-54).
	Receptor      *ReceptorPedido
	ConfirmoRubro bool
	// SoloTotal lo pone la entrada de celulares: por el total del ticket (T-AND1-02).
	SoloTotal bool
}

func esTransferencia(i IntentoQR) bool { return i.Medio == MedioTransferenciaCobro }

// idExternoMP es el ID externo del pago en el registro (RN-12): mp:<id>.
func idExternoMP(id int64) string { return "mp:" + strconv.FormatInt(id, 10) }

// ticketMaxPorDefecto: hasta cuánto antes de abrir el cobro se busca la transferencia de un ticket viejo.
const ticketMaxPorDefecto = 12 * time.Hour

// desdeTicket es desde cuándo pudo transferir el cliente de un ticket: su creación, con max antes de ref como tope.
func desdeTicket(creado, ref time.Time, max time.Duration) time.Time {
	if max <= 0 {
		max = ticketMaxPorDefecto
	}
	if tope := ref.Add(-max); creado.Before(tope) {
		return tope
	}
	return creado
}

// IniciarCobroTransferencia (RF-08) guarda el intento ya EsperandoPago y deja la
// venta EsperandoPago en una sola transacción. No llama a Mercado Pago: la
// primera búsqueda es del poller. Repetirlo con el cobro abierto no crea otro.
func (s *Servicio) IniciarCobroTransferencia(ctx context.Context, p PedidoCobroTransferencia) (CobroQR, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return CobroQR{}, err
	}
	if s.qr == nil {
		return CobroQR{}, errTransferenciaApagada
	}
	var intento IntentoQR
	var repetido bool
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		repetido = false
		v, intentos, rep, err := s.ventaDelTramo(ctx, tx, disp.ID, func(i IntentoQR) bool {
			return esTransferencia(i) && i.CuentaCobroID == p.CuentaCobroID && i.MontoCentavos == p.MontoCentavos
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
		cfg := s.configQR()
		if !cfg.Integrado {
			return errTransferenciaApagada
		}
		if _, err := s.turno.ExigirTurnoAbierto(ctx, tx); err != nil {
			return err
		}
		if v == nil || !v.TieneItemsActivos() {
			return dominio.ErrTicketVacioCobro
		}
		tramo := dominio.TramoCobro{Medio: dominio.MedioTransferencia, MontoCentavos: p.MontoCentavos, CuentaCobroID: &p.CuentaCobroID}
		if p.SoloTotal {
			if err := exigirSoloTotal(v, []dominio.TramoCobro{tramo}); err != nil {
				return err
			}
		}
		if err := s.validarTramo(ctx, tx, v, intentos, tramo); err != nil {
			return err
		}
		if err := s.aperturaIntegrada(ctx, tx, v, p.CuentaCobroID, p.MontoCentavos, p.Receptor, p.ConfirmoRubro); err != nil {
			return err
		}
		if err := s.qr.CuentaTransferencia(ctx, tx, p.CuentaCobroID); err != nil {
			return err
		}
		if err := s.iniciarPagoIntegrado(ctx, tx, v); err != nil {
			return err
		}
		modo, porDefecto := s.impresion()
		intento, err = s.qr.CrearIntentoTransferencia(ctx, tx, v.ID, p.CuentaCobroID, p.MontoCentavos, cfg.Ventana.Despues,
			disp.Tipo != sesion.TipoPWA && dominio.ResolverImpresion(modo, porDefecto, p.Imprimir))
		if err != nil {
			return err
		}
		// La ventana queda fija: vence_en = hasta y desde se guarda con el intento. Arranca cuando se creó el ticket (pudo
		// estar en espera), sin achicar nunca la de RN-03 (ADR 0113).
		abierto := intento.VenceEn.Add(-cfg.Ventana.Despues)
		desde := abierto.Add(-cfg.Ventana.Antes)
		if t := desdeTicket(v.CreatedAt, abierto, cfg.Ventana.TicketMax); t.Before(desde) {
			desde = t
		}
		desde = desde.UTC()
		// Lo que ya llegó y está guardado se ofrece de entrada, también sin internet.
		locales, err := s.qr.CobrosRecibidosPara(ctx, tx, p.CuentaCobroID, p.MontoCentavos, desde, intento.VenceEn)
		if err != nil {
			return err
		}
		var candidatas []CandidataTransferencia
		for _, c := range locales {
			usado, err := s.qr.PagoExternoUsado(ctx, tx, idExternoMP(c.ID))
			if err != nil {
				return err
			}
			if !usado {
				candidatas = append(candidatas, c)
			}
		}
		respuesta, err := respuestaIntento{VentanaDesde: &desde, Candidatas: candidatas}.texto()
		if err != nil {
			return err
		}
		if err := s.qr.CambiarIntento(ctx, tx, intento.ID, intentoCreado, intentoEsperando, "", respuesta); err != nil {
			return err
		}
		intento.Estado, intento.Respuesta = intentoEsperando, respuesta
		return nil
	})
	if err != nil {
		return CobroQR{}, err
	}
	if !repetido {
		s.publicarQR(intento)
	}
	return s.vistaQR(intento), nil
}

// ventanaDe devuelve [desde, hasta] fijos del intento.
func (s *Servicio) ventanaDe(i IntentoQR) (desde, hasta time.Time) {
	if r := respuestaDe(i); r.VentanaDesde != nil {
		return *r.VentanaDesde, i.VenceEn
	}
	v := s.configQR().Ventana
	return i.VenceEn.Add(-v.Despues - v.Antes), i.VenceEn
}

// avanzarTransferencia busca las transferencias de la ventana, saca las ya
// usadas y guarda las candidatas si cambiaron. Nunca confirma: eso es del
// cajero (CP-06). Un corte o un 429 no cambian nada.
func (s *Servicio) avanzarTransferencia(ctx context.Context, i *IntentoQR) error {
	desde, hasta := s.ventanaDe(*i)
	// Lo anterior a la ventana de RN-03 (un ticket que estuvo en espera) se le pide a Mercado Pago una sola vez: no cambia.
	v := s.configQR().Ventana
	corto := hasta.Add(-v.Despues - v.Antes)
	r := respuestaDe(*i)
	buscarDesde := desde
	if r.AnteriorLeida {
		buscarDesde = corto
	}
	encontradas, err := s.qr.BuscarTransferencias(ctx, i.ID, buscarDesde, hasta)
	s.anotarMP(*i, err)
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
	recuperada := s.marca(i.ID).fallos >= fallosSinConexion
	s.marcar(i.ID, func(m *marcaQR) { m.fallos = 0 })

	var nuevas []CandidataTransferencia
	var usadas []TransferenciaUsada
	ctx = context.WithoutCancel(ctx)
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		if r.AnteriorLeida {
			for _, c := range r.Candidatas {
				if c.Creado.Before(corto) {
					encontradas = append(encontradas, c)
				}
			}
			for _, u := range r.Usadas {
				if u.Creado.Before(corto) {
					encontradas = append(encontradas, CandidataTransferencia{ID: u.ID, MontoCentavos: u.MontoCentavos, Creado: u.Creado, E2EFin: u.E2EFin})
				}
			}
		}
		// Y lo que ya está en «Cobros recibidos», aunque la búsqueda no lo traiga (muchos pagos desde que se creó el ticket).
		locales, err := s.qr.CobrosRecibidosPara(ctx, q, i.CuentaCobroID, i.MontoCentavos, desde, hasta)
		if err != nil {
			return err
		}
		for _, c := range locales {
			if !slices.ContainsFunc(encontradas, func(e CandidataTransferencia) bool { return e.ID == c.ID }) {
				encontradas = append(encontradas, c)
			}
		}
		slices.SortStableFunc(encontradas, func(a, b CandidataTransferencia) int { return b.Creado.Compare(a.Creado) })
		for _, c := range encontradas {
			usado, err := s.qr.PagoExternoUsado(ctx, q, idExternoMP(c.ID))
			if err != nil {
				return err
			}
			if !usado {
				nuevas = append(nuevas, c)
				continue
			}
			u, err := s.transferenciaUsada(ctx, q, c)
			if err != nil {
				return err
			}
			usadas = append(usadas, u)
		}
		return nil
	})
	if err != nil {
		return err
	}
	for k := range nuevas {
		nuevas[k].NombrePagador, nuevas[k].Facturada = "", nil
	}
	primera := !r.AnteriorLeida && buscarDesde.Before(corto)
	r.AnteriorLeida = r.AnteriorLeida || buscarDesde.Before(corto)
	if !primera && slices.EqualFunc(r.Candidatas, nuevas, func(a, b CandidataTransferencia) bool {
		return a.ID == b.ID && a.MontoCentavos == b.MontoCentavos && a.Creado.Equal(b.Creado) && a.E2EFin == b.E2EFin &&
			(a.ComisionCentavos == nil) == (b.ComisionCentavos == nil)
	}) && slices.EqualFunc(r.Usadas, usadas, func(a, b TransferenciaUsada) bool { return a.ID == b.ID }) {
		if recuperada {
			s.publicarQR(*i)
		}
		return nil
	}
	r.Candidatas, r.Usadas = nuevas, usadas
	return s.guardarCandidatas(ctx, i, r)
}

// transferenciaUsada arma la candidata ya usada con la venta que la tiene.
func (s *Servicio) transferenciaUsada(ctx context.Context, q db.Ejecutor, c CandidataTransferencia) (TransferenciaUsada, error) {
	u := TransferenciaUsada{ID: c.ID, MontoCentavos: c.MontoCentavos, Creado: c.Creado, E2EFin: c.E2EFin}
	numero, ok, err := s.qr.VentaDePagoExterno(ctx, q, idExternoMP(c.ID))
	if ok {
		u.VentaNumeroTicket = &numero
	}
	return u, err
}

// guardarCandidatas escribe respuesta_json sin cambiar el estado y avisa a la pantalla.
func (s *Servicio) guardarCandidatas(ctx context.Context, i *IntentoQR, r respuestaIntento) error {
	respuesta, err := r.texto()
	if err != nil {
		return err
	}
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return s.qr.CambiarIntento(ctx, tx, i.ID, i.Estado, i.Estado, "", respuesta)
	})
	if err != nil {
		return err
	}
	i.Respuesta = respuesta
	s.publicarQR(*i)
	return nil
}

// cerrarTransferencia cancela el cobro (Cancelar o Pasar a Manual): no hay orden
// ni llamada a la API; el ticket vuelve a EnCurso (7.4).
func (s *Servicio) cerrarTransferencia(ctx context.Context, i *IntentoQR) error {
	r := respuestaDe(*i)
	r.Candidatas, r.Usadas = nil, nil // no quedan candidatas viejas en respuesta_json
	if texto, err := r.texto(); err == nil {
		i.Respuesta = texto
	}
	return s.fallar(ctx, i, intentoCancelado, "El cobro se canceló.")
}

// ConfirmarTransferencia (CP-06) cierra la venta con la transferencia elegida:
// venta, PAGO con id_externo mp:<id>, intento Aprobado y VentaConfirmada en una
// sola transacción. Sin red y sin abrir el cajón. Repetirlo sobre un cobro ya
// aprobado devuelve la vista sin efectos.
//
// Si hay un cobro igual, primero se pregunta (RN-03); si la transferencia es de las que el Dueño tiene que elegir para
// otro pago, además pide su PIN (RN-23, ADR 0084).
func (s *Servicio) ConfirmarTransferencia(ctx context.Context, p PedidoConfirmarTransferencia) (CobroQR, error) {
	pagoID := p.PagoID
	c, err := s.operar(ctx, func(i *IntentoQR) error { return s.confirmarTransferencia(ctx, i, p) })
	if err != errSinCobroQR {
		return c, err
	}
	return s.confirmadaAntes(ctx, pagoID)
}

// confirmadaAntes responde a un Confirmar repetido: si el pago ya cerró la venta
// de esta caja, es la misma vista.
func (s *Servicio) confirmadaAntes(ctx context.Context, pagoID int64) (CobroQR, error) {
	disp, err := dispositivoDe(ctx)
	if err != nil {
		return CobroQR{}, err
	}
	var out CobroQR
	hallado := false
	err = s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		i, ok, err := s.qr.IntentoPorPagoExterno(ctx, q, idExternoMP(pagoID))
		if err != nil || !ok || !esTransferencia(i) || i.Estado != intentoAprobado {
			return err
		}
		v, err := s.repo.LeerVentaPorID(ctx, q, i.VentaID)
		if err != nil || v == nil || v.DispositivoID != disp.ID {
			return err
		}
		out, hallado = s.vistaQR(i), true
		return nil
	})
	if err != nil {
		return CobroQR{}, err
	}
	if !hallado {
		return CobroQR{}, errSinCobroQR
	}
	return out, nil
}

// confirmarTransferencia corre con el lock del intento tomado.
func (s *Servicio) confirmarTransferencia(ctx context.Context, i *IntentoQR, p PedidoConfirmarTransferencia) error {
	pagoID := p.PagoID
	if !esTransferencia(*i) {
		return errNoEsTransferencia
	}
	if i.Estado != intentoEsperando {
		return errSinCobroQR
	}
	r := respuestaDe(*i)
	elegida := slices.IndexFunc(r.Candidatas, func(c CandidataTransferencia) bool { return c.ID == pagoID })
	if elegida < 0 {
		return errNoOfrecida
	}
	ctx = context.WithoutCancel(ctx)
	idExterno := idExternoMP(pagoID)
	duenoID, err := s.autorizarSiEsDeOtro(ctx, i, r.Candidatas[elegida], p)
	if err != nil {
		return err
	}
	var (
		yaUsado    bool
		guardado   string
		confirmada bool
		parcial    bool
		aRevisar   bool
		restante   dinero.Centavos
	)
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		yaUsado, guardado, confirmada, parcial, restante, aRevisar = false, "", false, false, 0, false
		v, err := s.repo.LeerVentaPorID(ctx, tx, i.VentaID)
		if err != nil {
			return err
		}
		if v == nil {
			return dominio.ErrNoExiste
		}
		if v.Estado != dominio.VentaEsperandoPago {
			return errSinCobroQR
		}
		usado, err := s.qr.PagoExternoUsado(ctx, tx, idExterno)
		if err != nil {
			return err
		}
		nueva := r
		if usado {
			// Otra caja se la llevó: se quita de las candidatas, el cobro sigue abierto.
			yaUsado = true
			nueva.Candidatas = slices.DeleteFunc(slices.Clone(r.Candidatas), func(c CandidataTransferencia) bool { return c.ID == pagoID })
			u, err := s.transferenciaUsada(ctx, tx, r.Candidatas[elegida])
			if err != nil {
				return err
			}
			nueva.Usadas = append(slices.Clone(r.Usadas), u)
			if guardado, err = nueva.texto(); err != nil {
				return err
			}
			return s.qr.CambiarIntento(ctx, tx, i.ID, i.Estado, i.Estado, "", guardado)
		}
		// Se vuelve a mirar al escribir: otro pago puede haberse anotado mientras tanto.
		parecidas, deOtro, err := s.dudasAlConfirmar(ctx, tx, i, r.Candidatas[elegida], p.TransferenciasVistas)
		if err != nil {
			return err
		}
		if deOtro && duenoID == nil {
			return errPINTransferenciaDeOtro
		}
		nueva.Usadas = nil
		nueva.Candidatas, nueva.Status, nueva.PagoID = nil, "processed", strconv.FormatInt(pagoID, 10)
		nueva.MontoCentavos = r.Candidatas[elegida].MontoCentavos
		nueva.IDExterno = idExterno
		nueva.ComisionCentavos = r.Candidatas[elegida].ComisionCentavos
		intentos, err := s.qr.IntentosDeVenta(ctx, tx, v.ID)
		if err != nil {
			return err
		}
		cubierto := cubiertoPor(intentos, i.ID) + i.MontoCentavos
		switch {
		case cubierto == v.TotalFinalCentavos:
			if err := s.confirmarIntegrado(ctx, tx, v, *i, nueva); err != nil {
				return err
			}
			confirmada = true
		case cubierto < v.TotalFinalCentavos:
			parcial, restante = true, v.TotalFinalCentavos-cubierto
		default:
			// La venta ya no admite este monto: no se cobra ni se repite el error. Queda a revisar,
			// auditado una sola vez, igual que un pago que no coincide (RN-23, ADR 0035).
			aRevisar = true
			nueva.Status, nueva.PagoID, nueva.IDExterno = "", "", ""
			nueva.Revisar = true
			nueva.Motivo = "La venta ya no esperaba este cobro. Revisalo en Mercado Pago."
			if err := s.auditarQRMotivo(ctx, tx, AccionPagoQRNoCoincide, v, *i, r.Candidatas[elegida].MontoCentavos, idExterno, "cubierto_supera_total"); err != nil {
				return err
			}
			if guardado, err = nueva.texto(); err != nil {
				return err
			}
			return s.qr.CambiarIntento(ctx, tx, i.ID, i.Estado, intentoTimeout, "", guardado)
		}
		if err := s.auditarOtra(ctx, tx, v, parecidas, duenoID); err != nil {
			return err
		}
		if guardado, err = nueva.texto(); err != nil {
			return err
		}
		return s.qr.CambiarIntento(ctx, tx, i.ID, i.Estado, intentoAprobado, "", guardado)
	})
	if err != nil {
		return err
	}
	i.Respuesta = guardado
	if yaUsado {
		s.publicarQR(*i)
		return errTransfYaUsada
	}
	if aRevisar {
		i.Estado = intentoTimeout
		s.publicarQR(*i)
		return nil
	}
	i.Estado = intentoAprobado
	if parcial {
		s.marcar(i.ID, func(m *marcaQR) { m.parcial, m.restante = true, restante })
	}
	if confirmada {
		s.outbox.Despertar()
	}
	s.publicarQR(*i)
	return nil
}
