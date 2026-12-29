package servicio

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/reloj"
)

// RepoComprobantes persiste el comprobante fiscal (tabla comprobante_fiscal). Las escrituras van en
// transacciones propias y cortas del Emisor: nunca mientras se llama a ARCA.
type RepoComprobantes interface {
	ObtenerComprobante(ctx context.Context, q db.Ejecutor, id int64) (dominio.Comprobante, bool, error)
	HayNumeroEnVuelo(ctx context.Context, q db.Ejecutor, s dominio.Serie, excluirID int64) (bool, error)
	// ReservarNumero devuelve dominio.ErrSerieOcupada si la base ya tiene ese número o un número en vuelo.
	ReservarNumero(ctx context.Context, tx db.Ejecutor, id, numero int64, fecha string, ahora time.Time) error
	// CorregirFecha cambia la fecha adelantada de un comprobante con número y sin CAE (ver enviarConFechaDeHoy).
	CorregirFecha(ctx context.Context, tx db.Ejecutor, id, numero int64, fecha string, ahora time.Time) error
	// FechaAnterior es la mayor fecha (AAAA-MM-DD) con CAE en la serie antes de ese número; "" si no hay.
	FechaAnterior(ctx context.Context, q db.Ejecutor, s dominio.Serie, numero int64) (string, error)
	MarcarFacturada(ctx context.Context, tx db.Ejecutor, id int64, cae, caeVto, reqXML, respXML string, ahora time.Time) error
	// AplicarNC lleva la factura asociada a ConNCParcial o AnuladaConNC según sus NC con CAE; idempotente.
	AplicarNC(ctx context.Context, tx db.Ejecutor, asociadoID int64, ahora time.Time) error
	MarcarRechazada(ctx context.Context, tx db.Ejecutor, id int64, reqXML, respXML string, ahora time.Time) error
	RegistrarIncierto(ctx context.Context, tx db.Ejecutor, id int64, reqXML, respXML string, ahora time.Time) error
	// MarcarEnvio guarda la hora del envío (updated_at) justo antes de SolicitarCAE: el destrabe cuenta sus 10 min desde ahí.
	MarcarEnvio(ctx context.Context, tx db.Ejecutor, id int64, ahora time.Time) error
}

// Emisor emite comprobantes: de a uno por CUIT + punto de venta + tipo, con el número guardado antes de
// llamar a ARCA y consultando antes de reintentar (RN-10, CP-24). El candado en memoria evita trabajo
// repetido; la garantía es el UNIQUE y el índice de número en vuelo de la base.
type Emisor struct {
	base  *db.Base
	repo  RepoComprobantes
	cli   *ClienteWSFE
	reloj reloj.Reloj
	cond  *Condiciones  // T-PC3-05: refresco diario de condiciones IVA tras emitir (nil = sin refresco)
	plazo time.Duration // plazo total de las llamadas a ARCA de un Emitir (PlazoEmision por defecto)

	mu       sync.Mutex
	candados map[dominio.Serie]*sync.Mutex
}

// ConCondiciones activa el refresco de condiciones IVA, que se dispara sin bloquear tras emitir (dec. 8).
func (e *Emisor) ConCondiciones(c *Condiciones) *Emisor {
	e.cond = c
	return e
}

// PlazoEmision es el plazo TOTAL de las llamadas a ARCA de un Emitir (FECompUltimoAutorizado, FECAESolicitar y
// FECompConsultar, y el TA de WSAA si hay que pedirlo). Va por debajo de la espera del CAE del ticket (10 s,
// pos/servicio.EsperaCAE) para que la factura llegue a salir con el ticket (T-PC3-06, RN-13, ADR 0043). Al vencer,
// un comprobante con número guardado queda incierto y se resuelve con FECompConsultar antes de reenviar (RN-10,
// ADR 0038/0039). Las escrituras en la base no usan este plazo.
const PlazoEmision = 9 * time.Second

// ConPlazo cambia el plazo total de un Emitir (pruebas).
func (e *Emisor) ConPlazo(d time.Duration) *Emisor {
	e.plazo = d
	return e
}

// NuevoEmisor arma el emisor.
func NuevoEmisor(b *db.Base, repo RepoComprobantes, cli *ClienteWSFE, rel reloj.Reloj) *Emisor {
	return &Emisor{base: b, repo: repo, cli: cli, reloj: rel, candados: map[dominio.Serie]*sync.Mutex{}, plazo: PlazoEmision}
}

func (e *Emisor) candado(s dominio.Serie) *sync.Mutex {
	e.mu.Lock()
	defer e.mu.Unlock()
	m, ok := e.candados[s]
	if !ok {
		m = &sync.Mutex{}
		e.candados[s] = m
	}
	return m
}

func (e *Emisor) leer(ctx context.Context, id int64) (c dominio.Comprobante, err error) {
	err = e.base.EnLectura(ctx, func(q db.Ejecutor) error {
		var ok bool
		if c, ok, err = e.repo.ObtenerComprobante(ctx, q, id); err != nil {
			return err
		}
		if !ok {
			return dominio.ErrComprobanteNoExiste
		}
		return nil
	})
	return c, err
}

func (e *Emisor) escribir(ctx context.Context, fn func(tx db.Ejecutor, ahora time.Time) error) error {
	return e.base.EnTransaccion(ctx, func(tx db.Ejecutor) error { return fn(tx, e.reloj.Ahora()) })
}

// Emitir lleva el comprobante a FacturadaCAE o RechazadaARCA. Es idempotente: sobre un comprobante ya
// resuelto no hace nada ni llama a ARCA. Un rechazo firme se informa (*dominio.RechazoARCA) solo la vez
// que ocurre.
func (e *Emisor) Emitir(ctx context.Context, id int64) error {
	c, err := e.leer(ctx, id)
	if err != nil || c.Estado != dominio.PendienteCAE {
		return err
	}
	m := e.candado(c.Serie())
	m.Lock()
	defer m.Unlock()
	if c, err = e.leer(ctx, id); err != nil || c.Estado != dominio.PendienteCAE {
		return err
	}
	red, cancel := context.WithTimeout(ctx, e.plazo) // solo para ARCA: la base sigue con ctx
	defer cancel()
	pv, err := e.cli.puntoVenta(red, c.CUIT)
	if err != nil {
		return err
	}
	if pv != c.PuntoVenta {
		slog.Warn("fiscal: incidente de emisión", "codigo", dominio.ErrPVCambiado.Codigo, "comprobante", id)
		return dominio.ErrPVCambiado
	}
	if c.Numero == 0 {
		if err := e.reservar(ctx, red, &c); err != nil {
			return err
		}
		return e.enviar(ctx, red, c, false)
	}
	// Con número guardado: consultar antes de volver a enviar.
	a, existe, ultimo, err := e.consultar(red, c)
	if err != nil {
		return e.incierto(ctx, c, dominio.RespuestaCAE{}, err)
	}
	switch dominio.DecidirTrasConsulta(c, a, existe, ultimo) {
	case dominio.Adoptar:
		return e.adoptar(ctx, c, a)
	case dominio.Conflicto:
		return e.conflicto(c)
	case dominio.Reenviar:
		// ADR 0045: pasados los 5 días desde la fecha del comprobante ARCA ya no lo acepta; no se reenvía, la serie
		// queda trabada hasta que el Dueño la destrabe.
		if dominio.CbteVencido(c.FechaCbte, e.reloj.Ahora()) {
			slog.Warn("fiscal: incidente de emisión", "codigo", dominio.ErrVencido.Codigo, "comprobante", id)
			return dominio.ErrVencido
		}
		if dominio.CbteAdelantado(c.FechaCbte, e.reloj.Ahora()) {
			return e.enviarConFechaDeHoy(ctx, red, c)
		}
		return e.enviar(ctx, red, c, true)
	}
	return e.incierto(ctx, c, dominio.RespuestaCAE{}, dominio.ErrResultadoIncierto)
}

// enviarConFechaDeHoy resuelve un comprobante numerado con la hora de la PC adelantada (RNF-15, ADR 0039). Se llama cuando
// ARCA acaba de decir que no tiene ese número. Como con otra fecha el pedido es otro, primero se esperan los 10 minutos de
// EsperaLiberar desde el último intento, por si aquel envío todavía estaba en camino; recién ahí se reenvía el mismo
// número con la fecha de hoy, o con la del número de atrás si es posterior.
func (e *Emisor) enviarConFechaDeHoy(ctx, red context.Context, c dominio.Comprobante) error {
	ahora := e.reloj.Ahora()
	if c.UltimoIntento.After(ahora) { // también es una hora falsa: los 10 minutos corren desde ahora
		return e.incierto(ctx, c, dominio.RespuestaCAE{}, dominio.ErrResultadoIncierto)
	}
	if ahora.Sub(c.UltimoIntento) < dominio.EsperaLiberar {
		return dominio.ErrResultadoIncierto
	}
	fecha, dia := fechaDeHoy(ahora)
	var anterior string
	if err := e.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		anterior, err = e.repo.FechaAnterior(ctx, q, c.Serie(), c.Numero)
		return err
	}); err != nil {
		return err
	}
	if anterior > fecha { // ARCA rechaza una fecha anterior a la del número de atrás
		d, err := time.Parse(time.DateOnly, anterior)
		if err != nil {
			return err
		}
		fecha, dia = anterior, d.Add(12*time.Hour)
	}
	if !dia.Before(c.FechaCbte) { // la guardada era buena: el que está mal es el reloj de ahora
		return e.enviar(ctx, red, c, true)
	}
	if err := e.escribir(ctx, func(tx db.Ejecutor, ahora time.Time) error {
		return e.repo.CorregirFecha(ctx, tx, c.ID, c.Numero, fecha, ahora)
	}); err != nil {
		return err
	}
	slog.Info("fiscal: fecha adelantada corregida antes de reenviar", "comprobante", c.ID)
	c.FechaCbte = dia
	return e.enviar(ctx, red, c, true)
}

// anotarIntento pone la hora del último intento en ahora.
func (e *Emisor) anotarIntento(ctx context.Context, id int64) error {
	return e.escribir(ctx, func(tx db.Ejecutor, ahora time.Time) error { return e.repo.MarcarEnvio(ctx, tx, id, ahora) })
}

// fechaDeHoy es la fecha del comprobante (AAAA-MM-DD, Buenos Aires) y la misma como la relee el repositorio: mediodía UTC.
func fechaDeHoy(ahora time.Time) (string, time.Time) {
	d, _ := dominio.FechaDeARCA(dominio.FechaCbte(ahora))
	return d.Format("2006-01-02"), d
}

// BajoCandado corre fn con el candado de la serie, el mismo que usa Emitir (ADR 0039): el destrabe no se cruza con
// una emisión en curso.
func (e *Emisor) BajoCandado(s dominio.Serie, fn func() error) error {
	m := e.candado(s)
	m.Lock()
	defer m.Unlock()
	return fn()
}

// reservar toma el siguiente número de ARCA y lo guarda con la fecha (Buenos Aires) antes de enviar.
func (e *Emisor) reservar(ctx, red context.Context, c *dominio.Comprobante) error {
	var ocupada bool
	err := e.base.EnLectura(ctx, func(q db.Ejecutor) (err error) {
		ocupada, err = e.repo.HayNumeroEnVuelo(ctx, q, c.Serie(), c.ID)
		return err
	})
	if err != nil {
		return err
	}
	if ocupada {
		return dominio.ErrSerieOcupada
	}
	ultimo, err := e.cli.UltimoEnPV(red, c.CUIT, c.PuntoVenta, c.TipoCbte)
	if err != nil {
		return err
	}
	fecha, dia := fechaDeHoy(e.reloj.Ahora())
	err = e.escribir(ctx, func(tx db.Ejecutor, ahora time.Time) error {
		return e.repo.ReservarNumero(ctx, tx, c.ID, ultimo+1, fecha, ahora)
	})
	if err != nil {
		return err
	}
	c.Numero, c.FechaCbte = ultimo+1, dia
	return nil
}

func (e *Emisor) consultar(ctx context.Context, c dominio.Comprobante) (dominio.ComprobanteARCA, bool, int64, error) {
	a, existe, err := e.cli.ConsultarEnPV(ctx, c.CUIT, c.PuntoVenta, c.TipoCbte, c.Numero)
	if err != nil {
		return a, false, 0, err
	}
	if existe && a.CAE == "" {
		return a, false, 0, dominio.ErrResultadoIncierto
	}
	var ultimo int64
	if !existe {
		if ultimo, err = e.cli.UltimoEnPV(ctx, c.CUIT, c.PuntoVenta, c.TipoCbte); err != nil {
			return a, false, 0, err
		}
	}
	return a, existe, ultimo, nil
}

// enviar pide el CAE. numeroPrevio: el número ya estaba guardado al entrar a Emitir, así que un envío
// anterior pudo haber llegado a ARCA aunque Intentos sea 0.
func (e *Emisor) enviar(ctx, red context.Context, c dominio.Comprobante, numeroPrevio bool) error {
	if numeroPrevio { // con número recién reservado, updated_at ya es la hora del envío
		if err := e.escribir(ctx, func(tx db.Ejecutor, ahora time.Time) error {
			return e.repo.MarcarEnvio(ctx, tx, c.ID, ahora)
		}); err != nil {
			return err
		}
	}
	r, err := e.cli.SolicitarCAE(red, c.CUIT, c.Solicitud())
	if err == nil {
		return e.facturar(ctx, c, r.CAE, r.VenceCAE, r.RequestXML, r.ResponseXML)
	}
	var rech *dominio.RechazoARCA
	if !errors.As(err, &rech) {
		return e.incierto(ctx, c, r, err)
	}
	var (
		a      dominio.ComprobanteARCA
		existe bool
		ultimo int64
	)
	if c.Intentos > 0 || numeroPrevio { // v2.1.3: con envío previo se consulta antes de liberar
		var errC error
		if a, existe, ultimo, errC = e.consultar(red, c); errC != nil {
			return e.incierto(ctx, c, r, errC)
		}
	}
	switch dominio.DecidirTrasRechazo(c, numeroPrevio, a, existe, ultimo) {
	case dominio.Adoptar:
		return e.adoptar(ctx, c, a)
	case dominio.Conflicto:
		return e.conflicto(c)
	case dominio.RechazoReal:
		if err := e.escribir(ctx, func(tx db.Ejecutor, ahora time.Time) error {
			return e.repo.MarcarRechazada(ctx, tx, c.ID, r.RequestXML, r.ResponseXML, ahora)
		}); err != nil {
			return err
		}
		slog.Info("fiscal: ARCA rechazó el comprobante", "comprobante", c.ID, "error", rech.Error())
		return rech
	}
	return e.incierto(ctx, c, r, dominio.ErrResultadoIncierto)
}

func (e *Emisor) adoptar(ctx context.Context, c dominio.Comprobante, a dominio.ComprobanteARCA) error {
	return e.facturar(ctx, c, a.CAE, a.VenceCAE, "", "")
}

// facturar guarda el CAE; el vencimiento llega como AAAAMMDD.
func (e *Emisor) facturar(ctx context.Context, c dominio.Comprobante, cae, vto, req, resp string) error {
	err := e.escribir(ctx, func(tx db.Ejecutor, ahora time.Time) error {
		return e.marcarFacturadaEnTx(ctx, tx, c, cae, vto, req, resp, ahora)
	})
	if err == nil {
		e.AvisarFacturada(c.CUIT)
	}
	return err
}

// marcarFacturadaEnTx guarda el CAE dentro de la transacción de quien llama; una NC con CAE descuenta de su
// factura en la misma transacción (7.4, T-PC3-07).
func (e *Emisor) marcarFacturadaEnTx(ctx context.Context, tx db.Ejecutor, c dominio.Comprobante, cae, vto, req, resp string, ahora time.Time) error {
	if len(vto) != 8 {
		return fmt.Errorf("fiscal: vencimiento del CAE inválido: %w", dominio.ErrResultadoIncierto)
	}
	vto = vto[:4] + "-" + vto[4:6] + "-" + vto[6:]
	if err := e.repo.MarcarFacturada(ctx, tx, c.ID, cae, vto, req, resp, ahora); err != nil {
		return err
	}
	if c.TipoCbte == 13 && c.CbteAsociadoID != 0 {
		return e.repo.AplicarNC(ctx, tx, c.CbteAsociadoID, ahora)
	}
	return nil
}

// AdoptarEnTx adopta el CAE que ARCA ya tiene para el comprobante, dentro de la transacción de quien llama (el
// destrabe lo audita en la misma). Después de confirmar, quien llama avisa con AvisarFacturada.
func (e *Emisor) AdoptarEnTx(ctx context.Context, tx db.Ejecutor, c dominio.Comprobante, a dominio.ComprobanteARCA, ahora time.Time) error {
	return e.marcarFacturadaEnTx(ctx, tx, c, a.CAE, a.VenceCAE, "", "", ahora)
}

// AvisarFacturada refresca las condiciones IVA del CUIT, sin bloquear y fuera de la cola de la serie.
func (e *Emisor) AvisarFacturada(cuit string) { e.cond.Disparar(cuit) }

// ConsultarEnPV consulta a ARCA, en el punto de venta del comprobante, si tiene ese número y cuál es el último.
func (e *Emisor) ConsultarEnPV(ctx context.Context, c dominio.Comprobante) *dominio.ConsultaARCA {
	red, cancel := context.WithTimeout(ctx, e.plazo)
	defer cancel()
	a, existe, err := e.cli.ConsultarEnPV(red, c.CUIT, c.PuntoVenta, c.TipoCbte, c.Numero)
	if err != nil {
		slog.Warn("fiscal: no se pudo consultar el comprobante para destrabar", "comprobante", c.ID)
		return &dominio.ConsultaARCA{Fallo: true}
	}
	q := &dominio.ConsultaARCA{Existe: existe, ARCA: a}
	if !existe {
		if q.Ultimo, err = e.cli.UltimoEnPV(red, c.CUIT, c.PuntoVenta, c.TipoCbte); err != nil {
			slog.Warn("fiscal: no se pudo consultar el último número para destrabar", "comprobante", c.ID)
			return &dominio.ConsultaARCA{Fallo: true}
		}
	}
	return q
}

// conflicto: ARCA tiene ese número con otro contenido. Queda PendienteCAE con su número y la serie
// espera a una persona (plan v2.3).
func (e *Emisor) conflicto(c dominio.Comprobante) error {
	slog.Error("fiscal: incidente de emisión", "codigo", dominio.ErrConflictoCAE.Codigo, "comprobante", c.ID)
	return dominio.ErrConflictoCAE
}

// incierto conserva el número, suma un intento y devuelve el error (sin texto de ARCA en el log).
func (e *Emisor) incierto(ctx context.Context, c dominio.Comprobante, r dominio.RespuestaCAE, causa error) error {
	if err := e.escribir(ctx, func(tx db.Ejecutor, ahora time.Time) error {
		return e.repo.RegistrarIncierto(ctx, tx, c.ID, r.RequestXML, r.ResponseXML, ahora)
	}); err != nil {
		return err
	}
	var de *dominio.Error
	if errors.As(causa, &de) {
		slog.Warn("fiscal: emisión sin resolver", "codigo", de.Codigo, "comprobante", c.ID)
	} else {
		slog.Warn("fiscal: emisión sin resolver", "comprobante", c.ID)
	}
	return causa
}
