// Package outbox es la cola transaccional del POS (RNF-08): los efectos
// posteriores se guardan como eventos en la misma transacción que el dato y
// los procesa un worker, al menos una vez, con manejadores idempotentes.
//
// Ciclo de un evento (ADR 0005):
//   - Tx1 (toma): PENDIENTE → EN_PROCESO, intentos+1, y Preparar si existe.
//   - Manejar, fuera de toda transacción (red, impresora, ARCA).
//   - Tx2 (cierre): Aplicar + PROCESADO, o reprogramar (SeguirEn), o falla.
//   - Si Aplicar o Preparar fallan: rollback y la falla se registra aparte.
//
// Cada cambio de estado es WHERE id = ? AND estado = ? y exige una fila.
//
// Hay un worker por carril (ADR 0074): la emisión en ARCA no frena el cajón ni
// el ticket. Dentro de cada carril los eventos van de a uno.
//
// Si con el contexto vivo falla el cierre y tampoco se puede anotar la falla
// (la base no deja escribir), la falla queda en memoria y se anota al
// principio de la próxima pasada: el evento no espera a un reinicio.
package outbox

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// Topes y esperas (ADR 0005).
const (
	MaxIntentosPorDefecto = 10
	SinTope               = -1
	EsperaBase            = 2 * time.Second
	EsperaMaxima          = 10 * time.Minute
	LargoMaximoError      = 1000
)

// Detenido es el próximo intento de un evento que no sale solo nunca (ADR 0083).
var Detenido = time.Date(9999, 12, 31, 0, 0, 0, 0, time.UTC)

// DeHoraCorregida dice si un próximo intento quedó de cuando la hora de la PC estaba adelantada: ninguna espera pasa de
// EsperaMaxima, así que uno más lejano no se programó con la hora de ahora (RNF-15). Lo Detenido no cuenta.
func DeHoraCorregida(proximo, ahora time.Time) bool {
	return proximo.After(ahora.Add(EsperaMaxima)) && proximo.Before(Detenido)
}

var (
	// ErrPayloadSensible: el payload tiene una clave sensible (también anidada).
	ErrPayloadSensible = errors.New("el evento tiene datos sensibles")
	// ErrNoEstaEnError: Reintentar sobre un evento que no está en ERROR.
	ErrNoEstaEnError = errors.New("el evento no está en error")
	// ErrEstadoCambiado: el estado del evento cambió mientras se procesaba.
	ErrEstadoCambiado = errors.New("el evento cambió de estado mientras se procesaba")
)

// Estados de la fila (CHECK de 0001_inicial.sql).
const (
	pendiente = "PENDIENTE"
	enProceso = "EN_PROCESO"
	procesado = "PROCESADO"
	conError  = "ERROR"
)

// Evento es lo que recibe un manejador. Intento empieza en 1.
type Evento struct {
	ID      int64
	Tipo    string
	Payload json.RawMessage
	Intento int
}

// Resultado de Manejar.
type Resultado struct {
	Aplicar  func(ctx context.Context, tx db.Ejecutor) error // misma tx que el cierre
	SeguirEn time.Duration                                   // >0: sigue PENDIENTE sin ser error
	// EsperaFiscal, con SeguirEn: lo que falta lo hace el carril fiscal; si termina un evento antes, se adelanta.
	EsperaFiscal bool
	// Cierre es un código fijo (sin datos de terceros): el evento termina PROCESADO sin reintento y lo deja
	// en ultimo_error, en el mismo UPDATE (un PROCESADO ya no cambia). Vacío: cierre normal.
	Cierre string
}

// Manejador procesa un tipo de evento, fuera de transacción. Tiene que ser idempotente.
type Manejador interface {
	Manejar(ctx context.Context, ev Evento) (Resultado, error)
}

// Preparador es opcional: corre en la transacción de toma.
type Preparador interface {
	Preparar(ctx context.Context, tx db.Ejecutor, ev Evento) error
}

// Carril separa los eventos que se procesan a la vez (ADR 0074). Dentro de un carril van de a uno y por id (en el de la caja,
// primero los que no fallaron); entre carriles no hay orden: un manejador que depende de otro carril mira su resultado y sigue después (SeguirEn).
type Carril int

const (
	// CarrilCaja es el de siempre (por defecto): cajón, impresos y lo que solo toca la base o archivos locales.
	CarrilCaja Carril = iota
	// CarrilFiscal es el de las llamadas a ARCA, que pueden tardar segundos.
	CarrilFiscal
)

// Politica por tipo de evento. MaxIntentos 0 = MaxIntentosPorDefecto; SinTope = sin tope. Carril vacío = CarrilCaja.
type Politica struct {
	MaxIntentos int
	Carril      Carril
}

// tope devuelve el máximo de intentos; negativo es sin tope.
func (p Politica) tope() int {
	if p.MaxIntentos == 0 {
		return MaxIntentosPorDefecto
	}
	return p.MaxIntentos
}

type registrado struct {
	manejador Manejador
	politica  Politica
}

// Outbox publica y procesa eventos.
type Outbox struct {
	base      *db.Base
	reloj     reloj.Reloj
	log       *slog.Logger
	despertar chan struct{}

	mu    sync.RWMutex
	tipos map[string]registrado

	muLib   sync.Mutex
	liberar map[int64]liberacion // fallas sin anotar (eventos EN_PROCESO)

	// esperan son los eventos que siguieron con EsperaFiscal. Solo en memoria: si se pierde, rige SeguirEn.
	muEsperan sync.Mutex
	esperan   map[int64]struct{}
	fiscales  int // eventos fiscales terminados: si cambió mientras uno decidía esperar, sigue enseguida
}

// liberacion es una falla ya decidida que falta anotar en la fila EN_PROCESO.
type liberacion struct {
	tipo    string
	intento int
	estado  string // PENDIENTE o ERROR
	proximo string
	error   string
}

// Nuevo arma el outbox sobre la base, con el reloj y el registro dados.
func Nuevo(base *db.Base, r reloj.Reloj, log *slog.Logger) *Outbox {
	return &Outbox{
		base:      base,
		reloj:     r,
		log:       log,
		despertar: make(chan struct{}, 1),
		tipos:     map[string]registrado{},
		liberar:   map[int64]liberacion{},
		esperan:   map[int64]struct{}{},
	}
}

// Registrar asocia un manejador y su política a un tipo de evento. Se llama
// al arrancar, antes de RecuperarHuerfanos y Correr.
func (o *Outbox) Registrar(tipo string, m Manejador, p Politica) {
	if tipo == "" || m == nil {
		panic("outbox: Registrar necesita tipo y manejador")
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	o.tipos[tipo] = registrado{manejador: m, politica: p}
}

func (o *Outbox) buscar(tipo string) (registrado, bool) {
	o.mu.RLock()
	defer o.mu.RUnlock()
	r, ok := o.tipos[tipo]
	return r, ok
}

// nombresRegistrados devuelve, en orden, los tipos registrados en esos carriles (sin carriles: todos).
func (o *Outbox) nombresRegistrados(carriles ...Carril) []string {
	o.mu.RLock()
	defer o.mu.RUnlock()
	nombres := make([]string, 0, len(o.tipos))
	for t, r := range o.tipos {
		if len(carriles) == 0 || slices.Contains(carriles, r.politica.Carril) {
			nombres = append(nombres, t)
		}
	}
	sort.Strings(nombres)
	return nombres
}

// Publicar guarda el evento en la transacción de quien llama y devuelve su id.
// Rechaza (no redacta) un payload con claves sensibles, también anidadas.
// Después del commit, quien llama puede usar Despertar.
func (o *Outbox) Publicar(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, error) {
	if tipo == "" {
		return 0, errors.New("outbox: evento sin tipo")
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return 0, fmt.Errorf("outbox: payload de %s: %w", tipo, err)
	}
	sensible, err := registro.TieneClaveSensible(b)
	if err != nil {
		return 0, fmt.Errorf("outbox: payload de %s: %w", tipo, err)
	}
	if sensible {
		return 0, fmt.Errorf("%w (%s)", ErrPayloadSensible, tipo)
	}
	ahora := db.Fecha(o.reloj.Ahora())
	r, err := tx.ExecContext(ctx, `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at)
		VALUES (?, ?, 'PENDIENTE', 0, ?, ?)`, tipo, string(b), ahora, ahora)
	if err != nil {
		return 0, fmt.Errorf("outbox: publicar %s: %w", tipo, err)
	}
	return r.LastInsertId()
}

// PublicarSiNoHayPendiente agrupa: si ya hay un evento PENDIENTE de ese tipo
// devuelve su id y nuevo=false; si no, lo publica. Un EN_PROCESO no agrupa
// (podría haber leído datos viejos). Corre en la transacción de quien llama.
// «estado <> 'PROCESADO'» repite la condición del índice outbox_abiertos: sin ella recorría todo el outbox (B-018).
func (o *Outbox) PublicarSiNoHayPendiente(ctx context.Context, tx db.Ejecutor, tipo string, payload any) (int64, bool, error) {
	var id int64
	err := tx.QueryRowContext(ctx, `SELECT id FROM outbox WHERE evento = ? AND estado <> 'PROCESADO' AND estado = 'PENDIENTE' ORDER BY id LIMIT 1`, tipo).Scan(&id)
	if err == nil {
		return id, false, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, false, fmt.Errorf("outbox: buscar pendiente %s: %w", tipo, err)
	}
	id, err = o.Publicar(ctx, tx, tipo, payload)
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

// errAplicar marca que la falla vino de Aplicar (se registra como falla del evento).
type errAplicar struct{ err error }

func (e errAplicar) Error() string { return e.err.Error() }
func (e errAplicar) Unwrap() error { return e.err }

// ProcesarUno toma y procesa el próximo evento vencido de un tipo registrado, de cualquier carril.
// Devuelve false si no había ninguno. Las fallas de Preparar, Manejar o
// Aplicar quedan en la fila y no son error; el error es solo de base o de
// estado (ErrEstadoCambiado).
func (o *Outbox) ProcesarUno(ctx context.Context) (bool, error) { return o.procesarUno(ctx) }

const (
	// El «+» impide que SQLite siga el orden de la tabla: con el OR de consultaToma recorrería todo lo ya procesado.
	ordenPorID = "+id"
	ordenCaja  = "(intentos > 0), id"
)

// consultaToma busca el próximo evento de esos tipos. El segundo tramo de proximo_intento es DeHoraCorregida: le toca ya,
// con la hora buena.
func consultaToma(tipos []string, orden string, ahora time.Time) (string, []any) {
	marcas := strings.TrimSuffix(strings.Repeat("?,", len(tipos)), ",")
	args := make([]any, 0, len(tipos)+3)
	args = append(args, db.Fecha(ahora), db.Fecha(ahora.Add(EsperaMaxima)), db.Fecha(Detenido))
	for _, t := range tipos {
		args = append(args, t)
	}
	return `SELECT id, evento, payload_json, intentos FROM outbox
		WHERE estado = 'PENDIENTE' AND (proximo_intento <= ? OR (proximo_intento > ? AND proximo_intento < ?)) AND evento IN (` + marcas + `)
		ORDER BY ` + orden + ` LIMIT 1`, args
}

// procesarUno es ProcesarUno acotado a esos carriles (sin carriles: todos).
func (o *Outbox) procesarUno(ctx context.Context, carriles ...Carril) (bool, error) {
	tipos := o.nombresRegistrados(carriles...)
	if len(tipos) == 0 && len(carriles) > 0 {
		return false, nil // un carril sin tipos no toca nada
	}
	// La primera lectura del reloj es la de la toma (worker_test depende de eso).
	ahora := o.reloj.Ahora()
	if err := o.anotarPendientes(ctx); err != nil {
		return false, err
	}
	if len(tipos) == 0 {
		return false, nil
	}

	// En la caja, un reintento (impresora sin papel: 5 s por envío) no pasa adelante de lo que todavía no falló: el cajón y
	// el pedido de factura de la venta nueva van primero. El carril fiscal sigue por id (ADR 0074).
	orden := ordenPorID
	if slices.Equal(carriles, []Carril{CarrilCaja}) {
		orden = ordenCaja
	}

	var ev Evento
	var reg registrado
	var errPreparar error
	hubo := false
	err := o.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var payload string
		var intentos int
		consulta, args := consultaToma(tipos, orden, ahora)
		err := tx.QueryRowContext(ctx, consulta, args...).Scan(&ev.ID, &ev.Tipo, &payload, &intentos)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return fmt.Errorf("outbox: buscar pendiente: %w", err)
		}
		hubo = true
		ev.Payload = json.RawMessage(payload)
		ev.Intento = intentos + 1
		reg, _ = o.buscar(ev.Tipo)

		if err := cambiar(ctx, tx, ev.ID, pendiente,
			"estado = 'EN_PROCESO', intentos = intentos + 1"); err != nil {
			return err
		}
		if p, ok := reg.manejador.(Preparador); ok {
			if err := protegido("Preparar de "+ev.Tipo, func() error { return p.Preparar(ctx, tx, ev) }); err != nil {
				errPreparar = err
				return err // rollback de la toma y de lo que escribió Preparar
			}
		}
		return nil
	})
	if errPreparar != nil {
		// La toma se deshizo: la falla cuenta el intento desde PENDIENTE.
		return true, o.registrarFalla(ctx, ev, reg.politica, pendiente, errPreparar)
	}
	if err != nil || !hubo {
		return hubo, err
	}

	// Ya lo tomó: si vuelve a esperar al carril fiscal, se anota de nuevo.
	o.muEsperan.Lock()
	delete(o.esperan, ev.ID)
	fiscales := o.fiscales
	o.muEsperan.Unlock()

	res, errManejar := manejar(ctx, reg.manejador, ev)
	if errManejar != nil {
		return true, o.registrarFalla(ctx, ev, reg.politica, enProceso, errManejar)
	}

	err = o.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := o.reloj.Ahora()
		if res.SeguirEn > 0 {
			// Sigue pendiente sin ser error: el intento no cuenta para el tope.
			// Con piso EsperaBase, para no girar en bucle, y tope EsperaMaxima (ver DeHoraCorregida).
			proximo := db.Fecha(ahora.Add(min(max(res.SeguirEn, EsperaBase), EsperaMaxima)))
			if err := cambiar(ctx, tx, ev.ID, enProceso,
				"estado = 'PENDIENTE', intentos = intentos - 1, proximo_intento = ?, ultimo_error = NULL",
				proximo); err != nil {
				return err
			}
		} else if err := cambiar(ctx, tx, ev.ID, enProceso,
			"estado = 'PROCESADO', procesado_en = ?, ultimo_error = COALESCE(NULLIF(?, ''), ultimo_error)", db.Fecha(ahora), res.Cierre); err != nil {
			return err
		}
		if res.Aplicar != nil {
			if err := protegido("Aplicar de "+ev.Tipo, func() error { return res.Aplicar(ctx, tx) }); err != nil {
				return errAplicar{err}
			}
		}
		return nil
	})
	var fa errAplicar
	switch {
	case err == nil:
		if res.SeguirEn > 0 && res.EsperaFiscal {
			o.muEsperan.Lock()
			o.esperan[ev.ID] = struct{}{}
			yaTermino := o.fiscales != fiscales
			o.muEsperan.Unlock()
			if yaTermino {
				o.seguirEsperas(ctx)
			}
		}
		return true, nil
	case errors.As(err, &fa):
		return true, o.registrarFalla(ctx, ev, reg.politica, enProceso, fa.err)
	case errors.Is(err, ErrEstadoCambiado) || ctx.Err() != nil:
		// Otro cambió la fila, o es un corte (apagado): RecuperarHuerfanos al arrancar.
		return true, err
	default:
		// Falló el cierre con la base: cuenta como falla del evento, con espera.
		return true, o.registrarFalla(ctx, ev, reg.politica, enProceso, err)
	}
}

// protegido corre f y convierte un pánico en error. Dentro de una
// transacción, el error hace rollback.
func protegido(que string, f func() error) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("pánico en %s: %v", que, p)
		}
	}()
	return f()
}

// manejar llama al manejador y convierte un pánico en error, para que un
// manejador roto no tire abajo el worker.
func manejar(ctx context.Context, m Manejador, ev Evento) (res Resultado, err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("pánico en el manejador de %s: %v", ev.Tipo, p)
		}
	}()
	return m.Manejar(ctx, ev)
}

// registrarFalla anota la falla en su propia transacción: espera según el
// intento o ERROR al llegar al tope. desde es el estado en que tiene que estar
// la fila; si viene de PENDIENTE (falló Preparar) además cuenta el intento.
// Si la fila está EN_PROCESO y la base no deja anotar (con el contexto vivo),
// la falla queda en memoria para la próxima pasada y se devuelve el error.
func (o *Outbox) registrarFalla(ctx context.Context, ev Evento, p Politica, desde string, causa error) error {
	lib := liberacion{
		tipo:    ev.Tipo,
		intento: ev.Intento,
		estado:  pendiente,
		proximo: db.Fecha(o.reloj.Ahora().Add(Espera(ev.Intento))),
		error:   textoError(causa),
	}
	if t := p.tope(); t >= 0 && ev.Intento >= t {
		lib.estado = conError
	}
	err := o.anotar(ctx, ev.ID, desde, lib)
	if err != nil && desde == enProceso && !errors.Is(err, ErrEstadoCambiado) && ctx.Err() == nil {
		o.muLib.Lock()
		o.liberar[ev.ID] = lib
		o.muLib.Unlock()
		o.log.Error("outbox: no se pudo anotar la falla de un evento; se reintenta en la próxima pasada",
			"evento_id", ev.ID, "tipo", ev.Tipo, "error", err)
	}
	return err
}

// anotar escribe la falla en la fila y la registra en el log.
func (o *Outbox) anotar(ctx context.Context, id int64, desde string, lib liberacion) error {
	set := "estado = ?, proximo_intento = ?, ultimo_error = ?"
	if desde == pendiente {
		set += ", intentos = intentos + 1"
	}
	err := o.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		return cambiar(ctx, tx, id, desde, set, lib.estado, lib.proximo, lib.error)
	})
	if err != nil {
		return err
	}
	if lib.estado == conError {
		o.log.Error("evento del outbox en ERROR: se reintenta a mano",
			"evento_id", id, "tipo", lib.tipo, "intentos", lib.intento, "error", lib.error)
	} else {
		o.log.Warn("falló un evento del outbox; se reintenta",
			"evento_id", id, "tipo", lib.tipo, "intento", lib.intento, "error", lib.error)
	}
	return nil
}

// anotarPendientes anota las fallas que quedaron en memoria. Si la base sigue
// sin dejar escribir, devuelve el error y las conserva.
func (o *Outbox) anotarPendientes(ctx context.Context) error {
	o.muLib.Lock()
	defer o.muLib.Unlock()
	for id, lib := range o.liberar {
		err := o.anotar(ctx, id, enProceso, lib)
		if errors.Is(err, ErrEstadoCambiado) {
			o.log.Warn("outbox: el evento ya no estaba en proceso al anotar su falla", "evento_id", id, "tipo", lib.tipo)
		} else if err != nil {
			return err
		}
		delete(o.liberar, id)
	}
	return nil
}

// cambiar hace UPDATE ... SET <set> WHERE id = ? AND estado = ? y exige una fila.
func cambiar(ctx context.Context, tx db.Ejecutor, id int64, desde, set string, args ...any) error {
	args = append(args, id, desde)
	r, err := tx.ExecContext(ctx, "UPDATE outbox SET "+set+" WHERE id = ? AND estado = ?", args...)
	if err != nil {
		return fmt.Errorf("outbox: actualizar evento %d: %w", id, err)
	}
	n, err := r.RowsAffected()
	if err != nil {
		return fmt.Errorf("outbox: actualizar evento %d: %w", id, err)
	}
	if n != 1 {
		return fmt.Errorf("%w: evento %d ya no está %s", ErrEstadoCambiado, id, desde)
	}
	return nil
}

// textoError redacta el mensaje y después lo recorta a LargoMaximoError
// bytes sin partir caracteres.
func textoError(err error) string {
	s := strings.ToValidUTF8(registro.RedactarTexto(err.Error()), "?")
	if len(s) <= LargoMaximoError {
		return s
	}
	corte := LargoMaximoError
	for corte > 0 && !utf8.RuneStart(s[corte]) {
		corte--
	}
	return s[:corte]
}

// RecuperarHuerfanos devuelve a PENDIENTE lo que quedó EN_PROCESO (el POS es
// un único proceso: al arrancar no hay nadie procesando) y avisa en Warn de
// pendientes sin manejador. Se llama al arrancar, después de Registrar.
func (o *Outbox) RecuperarHuerfanos(ctx context.Context) (int, error) {
	var n int64
	err := o.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		r, err := tx.ExecContext(ctx, "UPDATE outbox SET estado = 'PENDIENTE' WHERE estado = 'EN_PROCESO'")
		if err != nil {
			return fmt.Errorf("outbox: recuperar huérfanos: %w", err)
		}
		n, err = r.RowsAffected()
		return err
	})
	if err != nil {
		return 0, err
	}
	if n > 0 {
		o.log.Info("outbox: eventos en proceso vueltos a pendiente", "cantidad", n)
	}

	filas, err := o.base.Lector().QueryContext(ctx,
		"SELECT evento, count(*) FROM outbox WHERE estado = 'PENDIENTE' GROUP BY evento ORDER BY evento")
	if err != nil {
		return int(n), fmt.Errorf("outbox: contar pendientes: %w", err)
	}
	defer filas.Close()
	for filas.Next() {
		var tipo string
		var cant int
		if err := filas.Scan(&tipo, &cant); err != nil {
			return int(n), fmt.Errorf("outbox: contar pendientes: %w", err)
		}
		if _, ok := o.buscar(tipo); !ok {
			o.log.Warn("outbox: hay eventos pendientes sin manejador", "tipo", tipo, "cantidad", cant)
		}
	}
	return int(n), filas.Err()
}

// Reintentar pasa un evento de ERROR a PENDIENTE con intentos en 0, vencido ya.
func (o *Outbox) Reintentar(ctx context.Context, id int64) error {
	err := o.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		var estado string
		err := tx.QueryRowContext(ctx, "SELECT estado FROM outbox WHERE id = ?", id).Scan(&estado)
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("outbox: el evento %d no existe", id)
		}
		if err != nil {
			return fmt.Errorf("outbox: reintentar %d: %w", id, err)
		}
		if estado != conError {
			return fmt.Errorf("%w: evento %d está %s", ErrNoEstaEnError, id, estado)
		}
		return cambiar(ctx, tx, id, conError, "estado = 'PENDIENTE', intentos = 0, proximo_intento = ?",
			db.Fecha(o.reloj.Ahora()))
	})
	if err != nil {
		return err
	}
	o.Despertar()
	return nil
}

// Adelantar pone ya el próximo intento de un evento PENDIENTE que espera su reintento (proximo_intento en el futuro) y
// despierta al worker. No toca estado, intentos ni ultimo_error: el manejador hace lo mismo que haría al vencer la espera,
// solo antes. false si el evento no está PENDIENTE (en proceso, en error, procesado o inexistente) o ya le toca. Un
// evento en ERROR no se adelanta: eso es Reintentar.
func (o *Outbox) Adelantar(ctx context.Context, id int64) (bool, error) {
	var n int64
	err := o.base.EnTransaccion(ctx, func(tx db.Ejecutor) error {
		ahora := db.Fecha(o.reloj.Ahora())
		r, err := tx.ExecContext(ctx, `UPDATE outbox SET proximo_intento = ?
			WHERE id = ? AND estado = 'PENDIENTE' AND proximo_intento > ?`, ahora, id, ahora)
		if err != nil {
			return fmt.Errorf("outbox: adelantar %d: %w", id, err)
		}
		n, err = r.RowsAffected()
		return err
	})
	if err != nil {
		return false, err
	}
	if n == 1 {
		o.Despertar()
	}
	return n == 1, nil
}

// Espera es la espera tras la falla número intento: min(2 s × 2^(intento-1), 10 min).
// Sin azar: hay un único worker por carril, no hace falta repartir reintentos.
func Espera(intento int) time.Duration {
	if intento < 1 {
		intento = 1
	}
	// 2 s × 2^9 = 1024 s ya supera el máximo: no hace falta desplazar más.
	if intento > 9 {
		return EsperaMaxima
	}
	return min(EsperaBase<<(intento-1), EsperaMaxima)
}

// EstaProcesado dice si el evento ya terminó (PROCESADO). Lectura por clave primaria: false si no existe o está
// PENDIENTE, EN_PROCESO o en ERROR. No cambia el contrato del outbox (RN-13, T-PC3-06).
func EstaProcesado(ctx context.Context, q db.Ejecutor, id int64) (bool, error) {
	var estado string
	err := q.QueryRowContext(ctx, `SELECT estado FROM outbox WHERE id = ?`, id).Scan(&estado)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("outbox: leer estado del evento: %w", err)
	}
	return estado == procesado, nil
}
