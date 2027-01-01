package servicio

import (
	"context"
	"errors"
	"pos/backend/internal/shared/operador"
	"slices"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/sesion"
)

// Acciones de auditoría de la facturación de cobros recibidos (RN-21, ADR 0047).
const (
	AccionFacturacionCobrosCambiada = "FACTURACION_COBROS_CAMBIADA"
	AccionCobroFacturadoManual      = "COBRO_FACTURADO_MANUAL"
	AccionCobroNoEsVenta            = "COBRO_NO_ES_VENTA"

	// EventoCobroRecibidoFacturacionPedida lo consume el worker fiscal (ADR 0047).
	EventoCobroRecibidoFacturacionPedida = "CobroRecibidoFacturacionPedida"

	entidadCobroRecibido = "cobro_recibido"
)

// PublicadorEventos escribe un evento del outbox dentro de la transacción del llamador.
type PublicadorEventos interface {
	Publicar(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, error)
}

type eventoFacturacionCobro struct {
	CobroRecibidoID int64  `json:"cobro_recibido_id"`
	Manual          bool   `json:"manual"`
	TopeCentavos    *int64 `json:"tope_centavos"`
}

// ConFacturacionCobros conecta el outbox, la lectura del tope de RN-09 y la regla que lo aplica
// (fiscal/dominio.ExigeIdentificacion; ADR 0047).
func (s *Servicio) ConFacturacionCobros(pub PublicadorEventos, tope func(ctx context.Context, q db.Ejecutor) (dinero.Centavos, error), exige dominio.ReglaTope) *Servicio {
	s.pubFacturacion = pub
	s.topeFacturacion = tope
	s.exigeTope = exige
	return s
}

// topeCongelado lee el tope vigente; ante cualquier falla devuelve nil y el worker falla cerrado.
func (s *Servicio) topeCongelado(ctx context.Context, q db.Ejecutor) *int64 {
	if s.topeFacturacion == nil {
		return nil
	}
	t, err := s.topeFacturacion(ctx, q)
	if err != nil || t < 0 {
		return nil
	}
	v := int64(t)
	return &v
}

func (s *Servicio) publicarFacturacionCobro(ctx context.Context, tx db.Ejecutor, cobroID int64, manual bool) error {
	_, err := s.pubFacturacion.Publicar(ctx, tx, EventoCobroRecibidoFacturacionPedida, eventoFacturacionCobro{
		CobroRecibidoID: cobroID, Manual: manual, TopeCentavos: s.topeCongelado(ctx, tx),
	})
	return err
}

func configFacturacion(c dominio.CuentaCobro) dominio.ConfigFacturacionCuenta {
	cfg := dominio.ConfigFacturacionCuenta{Activo: c.FacturarAutomatico}
	if c.FacturarDesde != nil {
		cfg.Desde = *c.FacturarDesde
	}
	if c.RubroID != nil {
		cfg.RubroID = *c.RubroID
	}
	return cfg
}

// rubroDeLaCuenta valida que la cuenta tenga rubro y que su CUIT lo habilite (RF-54).
func (s *Servicio) rubroDeLaCuenta(ctx context.Context, q db.Ejecutor, c dominio.CuentaCobro) error {
	if c.RubroID == nil {
		return dominio.ErrCobroSinRubro
	}
	return s.rubroHabilitado(ctx, q, c.CUIT, *c.RubroID)
}

func (s *Servicio) rubroHabilitado(ctx context.Context, q db.Ejecutor, cuit string, rubroID int64) error {
	hay, err := s.repo.RubroExiste(ctx, q, rubroID)
	if err != nil {
		return err
	}
	if !hay {
		return dominio.DatosInvalidos("Ese rubro no existe.")
	}
	ok, err := s.repo.RubroHabilitado(ctx, q, cuit, rubroID)
	if err != nil {
		return err
	}
	if !ok {
		return dominio.ErrRubroNoHabilitado
	}
	return nil
}

// ConfigurarFacturacionCobros activa, pausa o reanuda la facturación automática de una cuenta MP (RF-81).
// Pide PIN del Dueño y audita; sin cambios no pide PIN. Activar o reanudar fija facturar_desde = ahora (RN-23.2).
func (s *Servicio) ConfigurarFacturacionCobros(ctx context.Context, id int64, activo bool, rubroID int64, pin registro.Secreto) (dominio.CuentaCobro, bool, error) {
	if id <= 0 {
		return dominio.CuentaCobro{}, false, dominio.ErrCuentaNoExiste
	}
	var actual dominio.CuentaCobro
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		actual, err = s.validarConfigFacturacion(ctx, q, id, activo, rubroID)
		return err
	}); err != nil {
		return dominio.CuentaCobro{}, false, err
	}
	mismoRubro := rubroID <= 0 || (actual.RubroID != nil && *actual.RubroID == rubroID)
	if actual.FacturarAutomatico == activo && mismoRubro {
		return actual, true, nil
	}

	disp, operadorID, duenoID, err := s.verificarPIN(ctx, pin, "Ingresá el PIN del Dueño para cambiar la facturación automática.")
	if err != nil {
		return dominio.CuentaCobro{}, false, err
	}
	var mod dominio.CuentaCobro
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		// Se relee dentro de la transacción de escritura: dos dispositivos no pueden reiniciar facturar_desde (RN-23.2).
		actual, err := s.validarConfigFacturacion(ctx, tx, id, activo, rubroID)
		if err != nil {
			return err
		}
		var desde *time.Time
		if activo && !actual.FacturarAutomatico {
			t := s.ahora()
			desde = &t
		}
		var rub *int64
		if rubroID > 0 {
			rub = &rubroID
		}
		if mod, err = s.repo.ConfigurarFacturacionCuenta(ctx, tx, id, activo, desde, rub, s.ahora()); err != nil {
			return err
		}
		return s.auditarFacturacionCuenta(ctx, tx, disp, operadorID, duenoID, mod)
	})
	if err != nil {
		return dominio.CuentaCobro{}, false, err
	}
	return mod, false, nil
}

func (s *Servicio) auditarFacturacionCuenta(ctx context.Context, tx db.Ejecutor, disp sesion.Dispositivo, operadorID, duenoID int64, c dominio.CuentaCobro) error {
	_, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
		UsuarioID:     operadorID,
		AutorizadoPor: &duenoID,
		DispositivoID: disp.ID,
		Accion:        AccionFacturacionCobrosCambiada,
		Entidad:       entidadCuenta,
		EntidadID:     &c.ID,
		Detalle: map[string]any{
			"cuenta_cobro_id": c.ID,
			"nombre":          c.Nombre,
			"activo":          c.FacturarAutomatico,
			"rubro_id":        c.RubroID,
			"facturar_desde":  c.FacturarDesde,
		},
	})
	return err
}

// validarConfigFacturacion lee la cuenta y comprueba que se vean sus cobros (sin eso no se leen ni se facturan) y el rubro: el
// pedido, o el que ya tiene la cuenta si no se manda uno nuevo.
func (s *Servicio) validarConfigFacturacion(ctx context.Context, q db.Ejecutor, id int64, activo bool, rubroID int64) (dominio.CuentaCobro, error) {
	actual, err := s.cuentaConectada(ctx, q, id)
	if err != nil {
		return actual, err
	}
	if activo && !actual.VerCobros {
		return actual, dominio.ErrFacturarSinVerCobros
	}
	if rubroID <= 0 && actual.RubroID != nil {
		rubroID = *actual.RubroID
	}
	if activo && rubroID <= 0 {
		return actual, dominio.ErrCobroSinRubro
	}
	if rubroID > 0 && (activo || (actual.RubroID == nil || *actual.RubroID != rubroID)) {
		return actual, s.rubroHabilitado(ctx, q, actual.CUIT, rubroID)
	}
	return actual, nil
}

// contextoAuditoria devuelve el dispositivo de la sesión y el usuario operador (Dueño en PC-3).
func (s *Servicio) contextoAuditoria(ctx context.Context) (sesion.Dispositivo, int64, error) {
	disp, ok := sesion.DispositivoDe(ctx)
	if !ok {
		return sesion.Dispositivo{}, 0, ErrSinDispositivo
	}
	var operadorID int64
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var err error
		operadorID, err = s.repo.DuenoConPIN(ctx, q)
		return err
	})
	return disp, operador.ID(ctx, operadorID), err
}

var errCobroNoExiste = dominio.NoExiste("Ese cobro no existe.")

// FacturarCobroAMano pide la Factura C de un cobro recibido (RF-81): pide PIN del Dueño (RN-21) y audita; ignora pausa y
// facturar_desde, no el vínculo con una venta ni el rubro. La emite el worker fiscal.
// Con cualquiera de las dudas del cierre da PagoAnotadoError (motivos y candidatos) salvo con confirmado; con todo
// devuelto o ya usado por una venta, no se puede.
// Antes, fuera de la transacción, le pregunta a Mercado Pago si la plata se devolvió (ADR 0114, enmienda de 2026-12-26):
// lo que encuentre queda anotado en el cobro y, si no se pudo preguntar, es una duda más (MotivoSinComprobar).
func (s *Servicio) FacturarCobroAMano(ctx context.Context, cobroID int64, confirmado bool, pin registro.Secreto) error {
	if s.pubFacturacion == nil {
		return errors.New("pagos: facturación de cobros sin configurar")
	}
	disp, operadorID, duenoID, err := s.verificarPINPara(ctx, AccionCobroFacturadoManual, pin, "Ingresá el PIN del Dueño para facturar este cobro.")
	if err != nil {
		return err
	}
	sinComprobar, noFigura, err := s.comprobarAntesDeFacturarAMano(ctx, cobroID)
	if err != nil {
		return err
	}
	return s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		c, dudas, err := s.cobroConDudas(ctx, tx, cobroID)
		if err != nil {
			return err
		}
		if sinComprobar {
			dudas = append(dudas, duda{motivo: dominio.MotivoSinComprobar})
		}
		// Un cobro que ya estaba «A revisar» no guarda que Mercado Pago dejó de mostrarlo: se avisa igual.
		if noFigura && !slices.ContainsFunc(dudas, func(d duda) bool { return d.motivo == dominio.MotivoNoFigura }) {
			dudas = append(dudas, duda{motivo: dominio.MotivoNoFigura})
		}
		aviso := avisoDe(c, dudas)
		if len(dudas) > 0 && !confirmado {
			return aviso
		}
		cuenta, ok, err := s.repo.ObtenerCuenta(ctx, tx, c.CuentaCobroID)
		if err != nil {
			return err
		}
		if !ok {
			return dominio.ErrCuentaNoExiste
		}
		if err := s.rubroDeLaCuenta(ctx, tx, cuenta); err != nil {
			return err
		}
		// ADR 0041: desde el tope de RN-09 (>=) hace falta receptor identificado; con el tope ilegible se falla cerrado.
		if tope := s.topeCongelado(ctx, tx); tope == nil || dominio.SuperaTope(s.exigeTope, c.MontoAFacturar(), dinero.Centavos(*tope)) {
			return dominio.ErrCobroSobreTope
		}
		if err := s.publicarFacturacionCobro(ctx, tx, cobroID, true); err != nil {
			return err
		}
		pagos := make([]int64, 0, len(aviso.Candidatos))
		for _, p := range aviso.Candidatos {
			pagos = append(pagos, p.PagoID)
		}
		entID := cobroID
		_, err = s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: operadorID, AutorizadoPor: &duenoID, DispositivoID: disp.ID,
			Accion: AccionCobroFacturadoManual, Entidad: entidadCobroRecibido, EntidadID: &entID,
			Detalle: map[string]any{
				"cobro_recibido_id": cobroID, "cuenta_cobro_id": c.CuentaCobroID, "monto_centavos": int64(c.Monto), "estado": string(c.Estado),
				"facturado_centavos": int64(c.MontoAFacturar()),
				// se encola el pedido; la emite el worker y puede omitirla (tope, rubro, cambio de estado)
				"pago_anotado": len(aviso.Candidatos) > 0, "pagos_posibles": pagos, "motivos": motivosDe(aviso.Dudas), "pedido": true,
			},
		})
		return err
	})
}

// cobroConDudas lee un cobro que se puede facturar a mano y todo lo que hace dudar; los que no se pueden dan su error.
func (s *Servicio) cobroConDudas(ctx context.Context, q db.Ejecutor, cobroID int64) (dominio.CobroRecibido, []duda, error) {
	c, ok, err := s.repo.ObtenerCobroRecibido(ctx, q, cobroID)
	if err != nil {
		return c, nil, err
	}
	if !ok {
		return c, nil, errCobroNoExiste
	}
	if c.PagoID != nil {
		return c, nil, dominio.ErrCobroVinculado
	}
	if c.Estado != dominio.CobroRecibidoRecibido && c.Estado != dominio.CobroRecibidoARevisar {
		return c, nil, dominio.ErrCobroEstado
	}
	datos, err := s.leerDatosDudas(ctx, q)
	if err != nil {
		return c, nil, err
	}
	dudas, err := s.dudasDe(ctx, q, c, datos)
	if err != nil {
		return c, nil, err
	}
	if len(dudas) > 0 && dudas[0].motivo == dominio.MotivoVinculado {
		return c, nil, dominio.ErrCobroVinculado
	}
	if c.MontoDevuelto >= c.Monto {
		return c, nil, dominio.ErrCobroDevuelto
	}
	return c, dudas, nil
}

// DudasDeCobro dice, antes de «Facturar», las dudas que daría su aviso (propuesta 0161, punto 12). Solo lee: no pide PIN,
// no audita y no consulta a Mercado Pago, así que la devolución se vuelve a mirar al facturar.
func (s *Servicio) DudasDeCobro(ctx context.Context, cobroID int64) (*dominio.PagoAnotadoError, error) {
	var aviso *dominio.PagoAnotadoError
	err := s.base.EnLectura(ctx, func(q db.Ejecutor) error {
		c, dudas, err := s.cobroConDudas(ctx, q, cobroID)
		aviso = avisoDe(c, dudas)
		return err
	})
	return aviso, err
}

// comprobarAntesDeFacturarAMano le pregunta a Mercado Pago por la devolución de un cobro que se puede facturar a mano
// (los demás dan su error de siempre sin salir a la red). sinComprobar = no se pudo preguntar ahora; noFigura = Mercado
// Pago ya no lo muestra como acreditado.
func (s *Servicio) comprobarAntesDeFacturarAMano(ctx context.Context, cobroID int64) (sinComprobar, noFigura bool, err error) {
	if s.pagosMP == nil {
		return false, false, nil
	}
	var c dominio.CobroRecibido
	var hay bool
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		c, hay, err = s.repo.ObtenerCobroRecibido(ctx, q, cobroID)
		return err
	}); err != nil {
		return false, false, err
	}
	if !hay || c.PagoID != nil || (c.Estado != dominio.CobroRecibidoRecibido && c.Estado != dominio.CobroRecibidoARevisar) {
		return false, false, nil
	}
	espera, noFigura, err := s.comprobarDevolucion(ctx, cobroID, true)
	return espera > 0, noFigura, err
}

// MarcarNoEsVenta saca el cobro de la facturación (7.4) y audita. Sin PIN, salvo que el cobro sea candidato de un pago
// que espera elección: ahí decide si ese pago se factura y es solo del Dueño, como elegir (RN-21; ADR 0084, enmienda).
func (s *Servicio) MarcarNoEsVenta(ctx context.Context, cobroID int64, pin registro.Secreto) (dominio.CobroRecibido, error) {
	const pedirPIN = "Ingresá el PIN del Dueño para marcar que no es venta."
	var candidato bool
	if err := s.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		candidato, err = s.haceEsperar(ctx, q, cobroID)
		return err
	}); err != nil {
		return dominio.CobroRecibido{}, err
	}
	var duenoID *int64
	if candidato {
		_, _, id, err := s.verificarPINPara(ctx, AccionCobroNoEsVenta, pin, pedirPIN)
		if err != nil {
			return dominio.CobroRecibido{}, err
		}
		duenoID = &id
	}
	return s.cambiarEstadoCobro(ctx, cobroID, dominio.EvCobroNoEsVenta, "no_es_venta", duenoID, func(tx db.Ejecutor) error {
		// Se vuelve a mirar al escribir: el pago puede haberse anotado mientras tanto.
		if duenoID != nil {
			return nil
		}
		hay, err := s.haceEsperar(ctx, tx, cobroID)
		if err == nil && hay {
			err = dominio.PINRequerido(pedirPIN)
		}
		return err
	})
}

// haceEsperar dice si el cobro es candidato de un pago cuya factura espera que se elija.
func (s *Servicio) haceEsperar(ctx context.Context, q db.Ejecutor, cobroID int64) (bool, error) {
	return s.hayCandidato(ctx, q, func(c dominio.CobroRecibido) bool { return c.ID == cobroID })
}

// EsperaEleccion es lo mismo por el ID externo: quien use ese pago en otra venta suelta la factura que esperaba.
func (s *Servicio) EsperaEleccion(ctx context.Context, q db.Ejecutor, idExterno string) (bool, error) {
	return s.hayCandidato(ctx, q, func(c dominio.CobroRecibido) bool { return c.IDExterno == idExterno })
}

func (s *Servicio) hayCandidato(ctx context.Context, q db.Ejecutor, es func(dominio.CobroRecibido) bool) (bool, error) {
	abiertas, err := s.repo.TransferenciasAElegir(ctx, q, s.ventanaVinculo)
	return slices.ContainsFunc(abiertas, func(t dominio.TransferenciaAElegir) bool { return slices.ContainsFunc(t.Candidatos, es) }), err
}

// VolverARevisarCobro devuelve a ARevisar un cobro marcado «No es venta» (7.4). Sin PIN, audita.
func (s *Servicio) VolverARevisarCobro(ctx context.Context, cobroID int64) (dominio.CobroRecibido, error) {
	return s.cambiarEstadoCobro(ctx, cobroID, dominio.EvCobroVolverARevisar, "volver_a_revisar", nil, nil)
}

func (s *Servicio) cambiarEstadoCobro(ctx context.Context, cobroID int64, ev dominio.EventoCobroRecibido, accion string,
	duenoID *int64, controlar func(tx db.Ejecutor) error) (dominio.CobroRecibido, error) {
	disp, operadorID, err := s.contextoAuditoria(ctx)
	if err != nil {
		return dominio.CobroRecibido{}, err
	}
	var out dominio.CobroRecibido
	err = s.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		c, ok, err := s.repo.ObtenerCobroRecibido(ctx, tx, cobroID)
		if err != nil {
			return err
		}
		if !ok {
			return errCobroNoExiste
		}
		hacia, err := c.Estado.Aplicar(ev)
		if err != nil {
			return err
		}
		if controlar != nil {
			if err := controlar(tx); err != nil {
				return err
			}
		}
		if cambio, err := s.repo.CambiarEstadoCobro(ctx, tx, cobroID, c.Estado, hacia); err != nil {
			return err
		} else if !cambio {
			return dominio.ErrTransicionCobroRecibido
		}
		if _, err := s.aud.Registrar(ctx, tx, auditoria.Entrada{
			UsuarioID: operadorID, AutorizadoPor: duenoID, DispositivoID: disp.ID,
			Accion: AccionCobroNoEsVenta, Entidad: entidadCobroRecibido, EntidadID: &cobroID,
			Detalle: map[string]any{"cobro_recibido_id": cobroID, "accion": accion, "desde": string(c.Estado), "hacia": string(hacia)},
		}); err != nil {
			return err
		}
		if out, _, err = s.repo.ObtenerCobroRecibido(ctx, tx, cobroID); err != nil {
			return err
		}
		return s.resolverSinOpciones(ctx, tx)
	})
	return out, err
}

func avisoDe(c dominio.CobroRecibido, dudas []duda) *dominio.PagoAnotadoError {
	e := &dominio.PagoAnotadoError{}
	for _, d := range dudas {
		x := dominio.DudaCobro{Motivo: d.motivo, VentaSugerida: d.venta, Tickets: d.tickets, Fiados: d.fiados}
		if d.motivo == dominio.MotivoDevuelto {
			x.MontoDevuelto, x.MontoAFacturar = c.MontoDevuelto, c.MontoAFacturar()
		}
		e.Dudas = append(e.Dudas, x)
		e.Candidatos = append(e.Candidatos, d.anotados...)
	}
	return e
}

func motivosDe(dudas []dominio.DudaCobro) []dominio.MotivoARevisar {
	out := make([]dominio.MotivoARevisar, 0, len(dudas))
	for _, d := range dudas {
		out = append(out, d.Motivo)
	}
	return out
}
