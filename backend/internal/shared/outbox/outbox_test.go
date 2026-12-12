// Pruebas del outbox transaccional: RNF-08 (al menos una vez, manejadores
// idempotentes), CU-02 pasos 1 y 6 (el manejador escribe en la misma
// transacción del cierre y puede dejar el evento sin terminar), RNF-15 (fechas
// UTC con reloj inyectado) y redacción de secretos (RNF-04). T-PC1-03 (b).
// Plan T-PC1-03, secciones "Outbox" y "Precisiones surgidas del plan de pruebas".
package outbox_test

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/migrations"
)

// inicio es la hora fija del reloj falso (UTC).
var inicio = time.Date(2026, 11, 29, 12, 0, 0, 0, time.UTC)

// bufferSeguro es un io.Writer concurrente para capturar el registro.
type bufferSeguro struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *bufferSeguro) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *bufferSeguro) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// entorno: pos.db temporal con las migraciones reales, reloj falso y registro capturado.
type entorno struct {
	t     *testing.T
	ruta  string
	base  *db.Base
	reloj *reloj.Falso
	log   *bufferSeguro
	ob    *outbox.Outbox
}

// tablasPrueba son tablas de la prueba (no son migraciones del POS).
const tablasPrueba = `
CREATE TABLE IF NOT EXISTS dato_prueba (id INTEGER PRIMARY KEY, nombre TEXT NOT NULL) STRICT;
CREATE TABLE IF NOT EXISTS efecto_prueba (id INTEGER PRIMARY KEY, evento_id INTEGER NOT NULL, marca TEXT NOT NULL) STRICT;
`

func nuevoEntorno(t *testing.T) *entorno {
	t.Helper()
	e := &entorno{
		t:     t,
		ruta:  filepath.Join(t.TempDir(), "pos.db"),
		reloj: reloj.NuevoFalso(inicio),
		log:   &bufferSeguro{},
	}
	e.abrir()
	return e
}

// abrir abre (o reabre) la base y arma un Outbox nuevo, como al arrancar.
func (e *entorno) abrir() {
	e.t.Helper()
	b, err := db.Abrir(e.t.Context(), e.ruta, migrations.Archivos)
	if err != nil {
		e.t.Fatalf("Abrir: %v", err)
	}
	e.t.Cleanup(func() { _ = b.Cerrar() })
	if _, err := b.Escritor().ExecContext(e.t.Context(), tablasPrueba); err != nil {
		e.t.Fatal(err)
	}
	lg, err := registro.Nuevo(e.log, "json", slog.LevelDebug)
	if err != nil {
		e.t.Fatal(err)
	}
	e.base = b
	e.ob = outbox.Nuevo(b, e.reloj, lg)
}

// publicar guarda un evento en su propia transacción y devuelve el id.
func (e *entorno) publicar(tipo string, payload any) int64 {
	e.t.Helper()
	var id int64
	err := e.base.EnTransaccion(e.t.Context(), func(tx db.Ejecutor) error {
		var err error
		id, err = e.ob.Publicar(e.t.Context(), tx, tipo, payload)
		return err
	})
	if err != nil {
		e.t.Fatalf("Publicar(%q): %v", tipo, err)
	}
	if id <= 0 {
		e.t.Fatalf("Publicar(%q) devolvió id %d", tipo, id)
	}
	return id
}

// procesar llama a ProcesarUno y exige que no haya error de base.
func (e *entorno) procesar() bool {
	e.t.Helper()
	hubo, err := e.ob.ProcesarUno(e.t.Context())
	if err != nil {
		e.t.Fatalf("ProcesarUno: %v", err)
	}
	return hubo
}

type fila struct {
	evento      string
	payload     string
	estado      string
	intentos    int
	proximo     string
	ultimoError sql.NullString
	procesadoEn sql.NullString
	creado      string
}

func (e *entorno) fila(id int64) fila {
	e.t.Helper()
	var f fila
	err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT evento, payload_json, estado, intentos,
		proximo_intento, ultimo_error, procesado_en, created_at FROM outbox WHERE id = ?`, id).
		Scan(&f.evento, &f.payload, &f.estado, &f.intentos, &f.proximo, &f.ultimoError, &f.procesadoEn, &f.creado)
	if err != nil {
		e.t.Fatalf("leer outbox %d: %v", id, err)
	}
	return f
}

func (e *entorno) contar(consulta string, args ...any) int {
	e.t.Helper()
	var n int
	if err := e.base.Lector().QueryRowContext(e.t.Context(), consulta, args...).Scan(&n); err != nil {
		e.t.Fatalf("%s: %v", consulta, err)
	}
	return n
}

// insertarFila mete una fila de outbox a mano (para estados que la API no deja armar).
func (e *entorno) insertarFila(tipo, estado string, intentos int) int64 {
	e.t.Helper()
	ahora := db.Fecha(e.reloj.Ahora())
	var procesado any
	if estado == "PROCESADO" {
		procesado = ahora
	}
	r, err := e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO outbox
		(evento, payload_json, estado, intentos, proximo_intento, procesado_en, created_at)
		VALUES (?, '{}', ?, ?, ?, ?, ?)`, tipo, estado, intentos, ahora, procesado, ahora)
	if err != nil {
		e.t.Fatalf("insertar fila %s: %v", estado, err)
	}
	id, _ := r.LastInsertId()
	return id
}

// manejadorFunc adapta una función a outbox.Manejador.
type manejadorFunc func(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error)

func (f manejadorFunc) Manejar(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) {
	return f(ctx, ev)
}

// conPreparar es un manejador que además implementa outbox.Preparador.
type conPreparar struct {
	manejadorFunc
	preparar func(ctx context.Context, tx db.Ejecutor, ev outbox.Evento) error
}

func (c conPreparar) Preparar(ctx context.Context, tx db.Ejecutor, ev outbox.Evento) error {
	return c.preparar(ctx, tx, ev)
}

// aplicarEfecto devuelve un Aplicar que escribe una fila en efecto_prueba.
func aplicarEfecto(ev outbox.Evento, marca string) func(ctx context.Context, tx db.Ejecutor) error {
	return func(ctx context.Context, tx db.Ejecutor) error {
		_, err := tx.ExecContext(ctx, "INSERT INTO efecto_prueba (evento_id, marca) VALUES (?, ?)", ev.ID, marca)
		return err
	}
}

// exito: manejador que aplica un efecto y termina.
func exito() manejadorFunc {
	return func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		return outbox.Resultado{Aplicar: aplicarEfecto(ev, "ok")}, nil
	}
}

// falla: manejador que siempre devuelve el error dado.
func falla(msg string) manejadorFunc {
	return func(context.Context, outbox.Evento) (outbox.Resultado, error) {
		return outbox.Resultado{}, errors.New(msg)
	}
}

func mismoJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatalf("JSON inválido %q: %v", a, err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatalf("JSON inválido %q: %v", b, err)
	}
	return reflect.DeepEqual(x, y)
}

// RNF-08: el evento se guarda en la misma transacción que el dato.
func TestPublicar_AtomicoConElDato(t *testing.T) {
	t.Run("commit guarda los dos", func(t *testing.T) {
		e := nuevoEntorno(t)
		err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			if _, err := tx.ExecContext(t.Context(), "INSERT INTO dato_prueba (nombre) VALUES ('Yerba 1 kg')"); err != nil {
				return err
			}
			_, err := e.ob.Publicar(t.Context(), tx, "Prueba", map[string]any{"venta_id": 1})
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		if n := e.contar("SELECT count(*) FROM dato_prueba"); n != 1 {
			t.Errorf("dato_prueba: %d filas; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM outbox WHERE evento = 'Prueba'"); n != 1 {
			t.Errorf("outbox: %d filas; quiero 1", n)
		}
	})

	t.Run("rollback no deja ninguno", func(t *testing.T) {
		e := nuevoEntorno(t)
		falla := errors.New("se cancela la venta")
		err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			if _, err := tx.ExecContext(t.Context(), "INSERT INTO dato_prueba (nombre) VALUES ('Yerba 1 kg')"); err != nil {
				return err
			}
			if _, err := e.ob.Publicar(t.Context(), tx, "Prueba", map[string]any{"venta_id": 1}); err != nil {
				return err
			}
			return falla
		})
		if !errors.Is(err, falla) {
			t.Fatalf("EnTransaccion = %v; quiero %v", err, falla)
		}
		if n := e.contar("SELECT count(*) FROM dato_prueba"); n != 0 {
			t.Errorf("dato_prueba: %d filas tras rollback; quiero 0", n)
		}
		if n := e.contar("SELECT count(*) FROM outbox"); n != 0 {
			t.Errorf("outbox: %d filas tras rollback; quiero 0", n)
		}
	})
}

// RNF-08 RNF-15, 7.2: la fila nueva queda PENDIENTE, vencida ya, con fechas del reloj.
func TestPublicar_FilaInicial(t *testing.T) {
	e := nuevoEntorno(t)
	payload := map[string]any{"venta_id": 42, "total_centavos": 250000, "producto": "Yerba 1 kg"}
	id := e.publicar("Prueba", payload)
	otro := e.publicar("Prueba", payload)
	if otro == id {
		t.Errorf("dos Publicar dieron el mismo id %d", id)
	}

	f := e.fila(id)
	ahora := db.Fecha(inicio)
	if f.evento != "Prueba" || f.estado != "PENDIENTE" || f.intentos != 0 {
		t.Errorf("fila = %+v; quiero Prueba, PENDIENTE, 0 intentos", f)
	}
	if f.proximo != ahora || f.creado != ahora {
		t.Errorf("proximo_intento %q, created_at %q; quiero %q (reloj inyectado)", f.proximo, f.creado, ahora)
	}
	if f.ultimoError.Valid || f.procesadoEn.Valid {
		t.Errorf("ultimo_error %v, procesado_en %v; quiero NULL", f.ultimoError, f.procesadoEn)
	}
	quiero, _ := json.Marshal(payload)
	if !mismoJSON(t, []byte(f.payload), quiero) {
		t.Errorf("payload_json = %s; quiero %s", f.payload, quiero)
	}
}

// Secretos (RNF-04) y precisión del plan: Publicar rechaza (no redacta) claves
// sensibles, también anidadas en objetos y listas.
func TestPublicar_RechazaClavesSensibles(t *testing.T) {
	rechazados := []struct {
		nombre  string
		payload any
	}{
		{"arriba", map[string]any{"venta_id": 1, "token": "x"}},
		{"camelCase", map[string]any{"accessToken": "x"}},
		{"anidada", map[string]any{"venta_id": 1, "cuenta": map[string]any{"alias": "almacen", "clave": "x"}}},
		{"en lista", map[string]any{"items": []any{map[string]any{"producto": "yerba"}, map[string]any{"pin": "1234"}}}},
		{"objeto bajo clave sensible", map[string]any{"credenciales": map[string]any{"usuario": "ana"}}},
		{"json crudo", json.RawMessage(`{"pagos":[{"mp":{"api_key":"x"}}]}`)},
	}
	for _, c := range rechazados {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
				_, err := e.ob.Publicar(t.Context(), tx, "Prueba", c.payload)
				return err
			})
			if !errors.Is(err, outbox.ErrPayloadSensible) {
				t.Errorf("Publicar = %v; quiero ErrPayloadSensible", err)
			}
			if n := e.contar("SELECT count(*) FROM outbox"); n != 0 {
				t.Errorf("outbox: %d filas; quiero 0", n)
			}
		})
	}

	t.Run("sin claves sensibles se acepta", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.publicar("Prueba", map[string]any{"venta_id": 1, "opinion": "buena", "signo": "+", "items": []any{1, 2}})
	})

	t.Run("payload que no es JSON", func(t *testing.T) {
		e := nuevoEntorno(t)
		err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			_, err := e.ob.Publicar(t.Context(), tx, "Prueba", make(chan int))
			return err
		})
		if err == nil {
			t.Error("Publicar con un canal no devolvió error")
		}
	})
}

// RNF-08: éxito → PROCESADO con procesado_en del reloj y el efecto aplicado.
func TestProcesarUno_Exito(t *testing.T) {
	e := nuevoEntorno(t)
	payload := map[string]any{"venta_id": 7, "total_centavos": 125050}
	var recibidos []outbox.Evento
	e.ob.Registrar("Prueba", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		recibidos = append(recibidos, ev)
		return outbox.Resultado{Aplicar: aplicarEfecto(ev, "ok")}, nil
	}), outbox.Politica{})
	id := e.publicar("Prueba", payload)
	e.reloj.Avanzar(1500 * time.Millisecond)

	if !e.procesar() {
		t.Fatal("ProcesarUno = false; había un evento vencido")
	}
	if len(recibidos) != 1 {
		t.Fatalf("Manejar se llamó %d veces; quiero 1", len(recibidos))
	}
	ev := recibidos[0]
	quiero, _ := json.Marshal(payload)
	if ev.ID != id || ev.Tipo != "Prueba" || ev.Intento != 1 || !mismoJSON(t, ev.Payload, quiero) {
		t.Errorf("evento = %+v (payload %s); quiero id %d, Prueba, intento 1, payload %s", ev, ev.Payload, id, quiero)
	}
	f := e.fila(id)
	if f.estado != "PROCESADO" || f.intentos != 1 || f.procesadoEn.String != db.Fecha(e.reloj.Ahora()) {
		t.Errorf("fila = %+v; quiero PROCESADO, 1 intento, procesado_en %s", f, db.Fecha(e.reloj.Ahora()))
	}
	if n := e.contar("SELECT count(*) FROM efecto_prueba WHERE evento_id = ?", id); n != 1 {
		t.Errorf("efecto aplicado %d veces; quiero 1", n)
	}
	if e.procesar() {
		t.Error("un evento PROCESADO se volvió a entregar")
	}
}

// RNF-08: sin nada pendiente, ProcesarUno no hace nada.
func TestProcesarUno_SinPendientes(t *testing.T) {
	e := nuevoEntorno(t)
	e.ob.Registrar("Prueba", exito(), outbox.Politica{})
	if e.procesar() {
		t.Error("ProcesarUno = true con la cola vacía")
	}
}

// RNF-08: en orden de llegada y solo los vencidos (proximo_intento <= ahora).
func TestProcesarUno_FIFOYSoloVencidos(t *testing.T) {
	t.Run("orden de llegada", func(t *testing.T) {
		e := nuevoEntorno(t)
		var orden []int64
		e.ob.Registrar("Prueba", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
			orden = append(orden, ev.ID)
			return outbox.Resultado{}, nil
		}), outbox.Politica{})
		a := e.publicar("Prueba", map[string]any{"n": 1})
		b := e.publicar("Prueba", map[string]any{"n": 2})
		c := e.publicar("Prueba", map[string]any{"n": 3})
		for e.procesar() {
		}
		if !reflect.DeepEqual(orden, []int64{a, b, c}) {
			t.Errorf("orden = %v; quiero %v", orden, []int64{a, b, c})
		}
	})

	t.Run("solo vencidos, con el borde exacto", func(t *testing.T) {
		e := nuevoEntorno(t)
		var vistos []int64
		primero := true
		e.ob.Registrar("Prueba", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
			vistos = append(vistos, ev.ID)
			if primero {
				primero = false
				return outbox.Resultado{}, errors.New("sin conexión")
			}
			return outbox.Resultado{}, nil
		}), outbox.Politica{})
		x := e.publicar("Prueba", map[string]any{"n": "x"})
		if !e.procesar() { // x falla: vuelve en 2 s
			t.Fatal("no tomó x")
		}
		e.reloj.Avanzar(time.Second)
		y := e.publicar("Prueba", map[string]any{"n": "y"})
		if !e.procesar() || vistos[len(vistos)-1] != y {
			t.Fatalf("vistos = %v; quiero que tome y (x todavía no venció)", vistos)
		}
		e.reloj.Avanzar(999 * time.Millisecond)
		if e.procesar() {
			t.Fatalf("tomó x 1 ms antes de vencer (vistos %v)", vistos)
		}
		e.reloj.Avanzar(time.Millisecond)
		if !e.procesar() || vistos[len(vistos)-1] != x {
			t.Fatalf("vistos = %v; quiero x justo al vencer", vistos)
		}
	})
}

// RNF-08: solo toma eventos de tipos con manejador registrado.
func TestProcesarUno_SoloTiposRegistrados(t *testing.T) {
	e := nuevoEntorno(t)
	e.ob.Registrar("Conocido", exito(), outbox.Politica{})
	huerfano := e.publicar("SinManejador", map[string]any{"n": 1})
	conocido := e.publicar("Conocido", map[string]any{"n": 2})

	if !e.procesar() {
		t.Fatal("no tomó el evento Conocido")
	}
	if f := e.fila(conocido); f.estado != "PROCESADO" {
		t.Errorf("Conocido: %s; quiero PROCESADO", f.estado)
	}
	if e.procesar() {
		t.Error("tomó un evento sin manejador")
	}
	if f := e.fila(huerfano); f.estado != "PENDIENTE" || f.intentos != 0 {
		t.Errorf("SinManejador = %+v; quiero PENDIENTE sin intentos", f)
	}
}

// RNF-08 y CLAUDE.md (nunca sistemas externos dentro de la transacción):
// Manejar corre con la toma ya confirmada y sin la conexión de escritura tomada.
func TestProcesarUno_ManejarFueraDeTransaccion(t *testing.T) {
	e := nuevoEntorno(t)
	var estadoVisto string
	var intentosVistos int
	var errEscritura error
	e.ob.Registrar("Prueba", manejadorFunc(func(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		// La toma ya está confirmada: un lector la ve.
		_ = e.base.Lector().QueryRowContext(ctx, "SELECT estado, intentos FROM outbox WHERE id = ?", ev.ID).
			Scan(&estadoVisto, &intentosVistos)
		// Y la única conexión de escritura está libre.
		c, cancelar := context.WithTimeout(ctx, 3*time.Second)
		defer cancelar()
		_, errEscritura = e.base.Escritor().ExecContext(c, "INSERT INTO dato_prueba (nombre) VALUES ('desde Manejar')")
		return outbox.Resultado{}, nil
	}), outbox.Politica{})
	id := e.publicar("Prueba", map[string]any{"n": 1})

	if !e.procesar() {
		t.Fatal("no tomó el evento")
	}
	if estadoVisto != "EN_PROCESO" || intentosVistos != 1 {
		t.Errorf("durante Manejar un lector ve %q con %d intentos; quiero EN_PROCESO con 1 (toma confirmada)", estadoVisto, intentosVistos)
	}
	if errEscritura != nil {
		t.Errorf("Manejar no pudo escribir con la conexión de escritura: %v (¿corre dentro de una transacción?)", errEscritura)
	}
	if f := e.fila(id); f.estado != "PROCESADO" {
		t.Errorf("estado final %s; quiero PROCESADO", f.estado)
	}
}

// RNF-08, decisión del Dueño (ADR 0005): espera min(2 s × 2^(n-1), 10 min), sin azar.
func TestEspera_Secuencia(t *testing.T) {
	casos := []struct {
		intento int
		quiero  time.Duration
	}{
		{1, 2 * time.Second}, {2, 4 * time.Second}, {3, 8 * time.Second}, {4, 16 * time.Second},
		{5, 32 * time.Second}, {6, 64 * time.Second}, {7, 128 * time.Second}, {8, 256 * time.Second},
		{9, 512 * time.Second}, {10, 600 * time.Second}, {11, 600 * time.Second},
		{64, 600 * time.Second}, {1000, 600 * time.Second}, {1 << 30, 600 * time.Second},
	}
	for _, c := range casos {
		if got := outbox.Espera(c.intento); got != c.quiero {
			t.Errorf("Espera(%d) = %v; quiero %v", c.intento, got, c.quiero)
		}
	}
	if outbox.EsperaBase != 2*time.Second || outbox.EsperaMaxima != 10*time.Minute {
		t.Errorf("EsperaBase %v, EsperaMaxima %v; quiero 2s y 10m", outbox.EsperaBase, outbox.EsperaMaxima)
	}
	// Sin azar: los valores exactos de la tabla ya lo exigen.
}

// RNF-08: cada falla reprograma con la espera que toca, medida con el reloj inyectado.
func TestProcesarUno_EsperaCreciente(t *testing.T) {
	e := nuevoEntorno(t)
	e.ob.Registrar("Prueba", falla("sin conexión con el servicio"), outbox.Politica{MaxIntentos: outbox.SinTope})
	id := e.publicar("Prueba", map[string]any{"n": 1})

	for n := 1; n <= 12; n++ {
		if !e.procesar() {
			t.Fatalf("intento %d: no tomó el evento vencido", n)
		}
		f := e.fila(id)
		quiero := db.Fecha(e.reloj.Ahora().Add(outbox.Espera(n)))
		if f.estado != "PENDIENTE" || f.intentos != n || f.proximo != quiero {
			t.Fatalf("intento %d: fila = %+v; quiero PENDIENTE, %d intentos, próximo %s", n, f, n, quiero)
		}
		if f.ultimoError.String != "sin conexión con el servicio" {
			t.Errorf("intento %d: ultimo_error = %q", n, f.ultimoError.String)
		}
		e.reloj.Avanzar(outbox.Espera(n))
	}
}

// Decisión del Dueño (ADR 0005): tope 10 por defecto, por tipo, y sin tope
// para facturación; al tope, ERROR definitivo.
func TestProcesarUno_Tope(t *testing.T) {
	if outbox.MaxIntentosPorDefecto != 10 {
		t.Errorf("MaxIntentosPorDefecto = %d; quiero 10", outbox.MaxIntentosPorDefecto)
	}
	if outbox.SinTope >= 0 {
		t.Errorf("SinTope = %d; quiero un valor negativo", outbox.SinTope)
	}

	casos := []struct {
		nombre   string
		politica outbox.Politica
		tope     int
	}{
		{"por defecto (cero)", outbox.Politica{}, 10},
		{"por tipo", outbox.Politica{MaxIntentos: 3}, 3},
		{"uno", outbox.Politica{MaxIntentos: 1}, 1},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			e.ob.Registrar("Prueba", falla("rechazado"), c.politica)
			id := e.publicar("Prueba", map[string]any{"n": 1})
			for n := 1; n <= c.tope; n++ {
				if !e.procesar() {
					t.Fatalf("intento %d: no tomó el evento", n)
				}
				f := e.fila(id)
				quiero := "PENDIENTE"
				if n == c.tope {
					quiero = "ERROR"
				}
				if f.estado != quiero || f.intentos != n {
					t.Fatalf("intento %d: %s con %d intentos; quiero %s", n, f.estado, f.intentos, quiero)
				}
				e.reloj.Avanzar(outbox.EsperaMaxima)
			}
			if f := e.fila(id); f.ultimoError.String != "rechazado" {
				t.Errorf("ERROR sin ultimo_error: %+v", f)
			}
			e.reloj.Avanzar(time.Hour)
			if e.procesar() {
				t.Error("un evento en ERROR se volvió a entregar solo")
			}
		})
	}

	t.Run("sin tope", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.ob.Registrar("Facturar", falla("ARCA no responde"), outbox.Politica{MaxIntentos: outbox.SinTope})
		id := e.publicar("Facturar", map[string]any{"pago_id": 1})
		for n := 1; n <= 30; n++ {
			if !e.procesar() {
				t.Fatalf("intento %d: no tomó el evento", n)
			}
			e.reloj.Avanzar(outbox.EsperaMaxima)
		}
		if f := e.fila(id); f.estado != "PENDIENTE" || f.intentos != 30 {
			t.Errorf("sin tope, tras 30 fallas: %+v; quiero PENDIENTE con 30 intentos", f)
		}
	})

	t.Run("el tope es por tipo", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.ob.Registrar("Corto", falla("x"), outbox.Politica{MaxIntentos: 1})
		e.ob.Registrar("Largo", falla("x"), outbox.Politica{MaxIntentos: 5})
		corto := e.publicar("Corto", map[string]any{})
		largo := e.publicar("Largo", map[string]any{})
		e.procesar()
		e.procesar()
		if f := e.fila(corto); f.estado != "ERROR" {
			t.Errorf("Corto: %s; quiero ERROR", f.estado)
		}
		if f := e.fila(largo); f.estado != "PENDIENTE" {
			t.Errorf("Largo: %s; quiero PENDIENTE", f.estado)
		}
	})
}

// CU-02 pasos 1 y 6 y precisión del plan: SeguirEn deja el evento PENDIENTE sin
// ser error, aplica el efecto en la misma transacción y no cuenta para el tope.
func TestProcesarUno_SeguirEn(t *testing.T) {
	t.Run("aplica y reprograma sin error", func(t *testing.T) {
		e := nuevoEntorno(t)
		llamadas := 0
		var intentos []int
		e.ob.Registrar("Prueba", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
			llamadas++
			intentos = append(intentos, ev.Intento)
			if llamadas <= 5 {
				return outbox.Resultado{Aplicar: aplicarEfecto(ev, "parcial"), SeguirEn: 30 * time.Second}, nil
			}
			return outbox.Resultado{Aplicar: aplicarEfecto(ev, "final")}, nil
		}), outbox.Politica{MaxIntentos: 2})
		id := e.publicar("Prueba", map[string]any{"n": 1})

		for n := 1; n <= 5; n++ {
			if !e.procesar() {
				t.Fatalf("vuelta %d: no tomó el evento", n)
			}
			f := e.fila(id)
			quiero := db.Fecha(e.reloj.Ahora().Add(30 * time.Second))
			if f.estado != "PENDIENTE" || f.intentos != 0 || f.proximo != quiero || f.ultimoError.Valid {
				t.Fatalf("vuelta %d: fila = %+v; quiero PENDIENTE, 0 intentos, próximo %s, sin error", n, f, quiero)
			}
			if c := e.contar("SELECT count(*) FROM efecto_prueba WHERE evento_id = ?", id); c != n {
				t.Fatalf("vuelta %d: %d efectos parciales; quiero %d (Aplicar se confirma con SeguirEn)", n, c, n)
			}
			e.reloj.Avanzar(29 * time.Second)
			if e.procesar() {
				t.Fatalf("vuelta %d: lo tomó antes de SeguirEn", n)
			}
			e.reloj.Avanzar(time.Second)
		}
		if !e.procesar() {
			t.Fatal("no tomó el evento al final")
		}
		if f := e.fila(id); f.estado != "PROCESADO" {
			t.Errorf("estado final %s; quiero PROCESADO", f.estado)
		}
		for i, n := range intentos {
			if n != 1 {
				t.Errorf("entrega %d con Intento %d; quiero 1 (SeguirEn descuenta el intento)", i+1, n)
			}
		}
	})

	t.Run("no cuenta para el tope", func(t *testing.T) {
		e := nuevoEntorno(t)
		pasos := []string{"falla", "seguir", "seguir", "seguir", "falla"}
		i := 0
		e.ob.Registrar("Prueba", manejadorFunc(func(context.Context, outbox.Evento) (outbox.Resultado, error) {
			p := pasos[i]
			i++
			if p == "falla" {
				return outbox.Resultado{}, errors.New("rechazado")
			}
			return outbox.Resultado{SeguirEn: 5 * time.Second}, nil
		}), outbox.Politica{MaxIntentos: 2})
		id := e.publicar("Prueba", map[string]any{})
		quiero := []struct {
			estado   string
			intentos int
		}{{"PENDIENTE", 1}, {"PENDIENTE", 1}, {"PENDIENTE", 1}, {"PENDIENTE", 1}, {"ERROR", 2}}
		for n, q := range quiero {
			if !e.procesar() {
				t.Fatalf("paso %d: no tomó el evento", n+1)
			}
			if f := e.fila(id); f.estado != q.estado || f.intentos != q.intentos {
				t.Fatalf("paso %d (%s): %s con %d intentos; quiero %s con %d", n+1, pasos[n], f.estado, f.intentos, q.estado, q.intentos)
			}
			e.reloj.Avanzar(outbox.EsperaMaxima)
		}
	})
}

// RNF-08: si Manejar devuelve error, su Aplicar no se ejecuta.
func TestProcesarUno_ErrorNoAplica(t *testing.T) {
	e := nuevoEntorno(t)
	e.ob.Registrar("Prueba", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		return outbox.Resultado{Aplicar: aplicarEfecto(ev, "no va")}, errors.New("rechazado")
	}), outbox.Politica{})
	id := e.publicar("Prueba", map[string]any{})
	e.procesar()
	if n := e.contar("SELECT count(*) FROM efecto_prueba"); n != 0 {
		t.Errorf("se aplicó el efecto de un Manejar con error (%d filas)", n)
	}
	if f := e.fila(id); f.estado != "PENDIENTE" || f.intentos != 1 {
		t.Errorf("fila = %+v; quiero PENDIENTE con 1 intento", f)
	}
}

// RNF-08 CU-02: si Aplicar falla, rollback del efecto y la falla se registra
// aparte, con espera. ProcesarUno no lo trata como error de base.
func TestProcesarUno_FallaAplicar(t *testing.T) {
	e := nuevoEntorno(t)
	e.ob.Registrar("Prueba", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		return outbox.Resultado{Aplicar: func(ctx context.Context, tx db.Ejecutor) error {
			if err := aplicarEfecto(ev, "a medias")(ctx, tx); err != nil {
				return err
			}
			return errors.New("no se pudo guardar el comprobante")
		}}, nil
	}), outbox.Politica{})
	id := e.publicar("Prueba", map[string]any{})

	hubo, err := e.ob.ProcesarUno(t.Context())
	if err != nil || !hubo {
		t.Fatalf("ProcesarUno = %v, %v; quiero true, nil (la falla queda en la fila)", hubo, err)
	}
	if n := e.contar("SELECT count(*) FROM efecto_prueba"); n != 0 {
		t.Errorf("quedó el efecto de un Aplicar fallido (%d filas)", n)
	}
	f := e.fila(id)
	quiero := db.Fecha(e.reloj.Ahora().Add(2 * time.Second))
	if f.estado != "PENDIENTE" || f.intentos != 1 || f.proximo != quiero ||
		!strings.Contains(f.ultimoError.String, "no se pudo guardar el comprobante") {
		t.Errorf("fila = %+v; quiero PENDIENTE, 1 intento, próximo %s y el error", f, quiero)
	}
}

// Precisión del plan: Preparar corre en la transacción de toma; si falla,
// rollback de lo que escribió, no se llama a Manejar y cuenta como falla con espera.
func TestProcesarUno_Preparar(t *testing.T) {
	t.Run("éxito: lo escrito se ve desde Manejar", func(t *testing.T) {
		e := nuevoEntorno(t)
		var preparado outbox.Evento
		visto := -1
		e.ob.Registrar("Prueba", conPreparar{
			manejadorFunc: func(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) {
				_ = e.base.Lector().QueryRowContext(ctx, "SELECT count(*) FROM efecto_prueba WHERE marca = 'preparado'").Scan(&visto)
				return outbox.Resultado{}, nil
			},
			preparar: func(ctx context.Context, tx db.Ejecutor, ev outbox.Evento) error {
				preparado = ev
				return aplicarEfecto(ev, "preparado")(ctx, tx)
			},
		}, outbox.Politica{})
		id := e.publicar("Prueba", map[string]any{"n": 1})
		if !e.procesar() {
			t.Fatal("no tomó el evento")
		}
		if preparado.ID != id || preparado.Intento != 1 || preparado.Tipo != "Prueba" {
			t.Errorf("Preparar recibió %+v; quiero id %d, intento 1", preparado, id)
		}
		if visto != 1 {
			t.Errorf("desde Manejar se ven %d filas de Preparar; quiero 1 (toma confirmada)", visto)
		}
		if f := e.fila(id); f.estado != "PROCESADO" {
			t.Errorf("estado %s; quiero PROCESADO", f.estado)
		}
	})

	t.Run("falla: rollback, sin Manejar, con espera", func(t *testing.T) {
		e := nuevoEntorno(t)
		manejo := 0
		e.ob.Registrar("Prueba", conPreparar{
			manejadorFunc: func(context.Context, outbox.Evento) (outbox.Resultado, error) {
				manejo++
				return outbox.Resultado{}, nil
			},
			preparar: func(ctx context.Context, tx db.Ejecutor, ev outbox.Evento) error {
				if err := aplicarEfecto(ev, "preparado")(ctx, tx); err != nil {
					return err
				}
				return errors.New("falta el punto de venta")
			},
		}, outbox.Politica{MaxIntentos: 2})
		id := e.publicar("Prueba", map[string]any{})

		hubo, err := e.ob.ProcesarUno(t.Context())
		if err != nil || !hubo {
			t.Fatalf("ProcesarUno = %v, %v; quiero true, nil", hubo, err)
		}
		if manejo != 0 {
			t.Errorf("se llamó a Manejar %d veces con Preparar fallido", manejo)
		}
		if n := e.contar("SELECT count(*) FROM efecto_prueba"); n != 0 {
			t.Errorf("quedó lo escrito por un Preparar fallido (%d filas)", n)
		}
		f := e.fila(id)
		quiero := db.Fecha(e.reloj.Ahora().Add(2 * time.Second))
		if f.estado != "PENDIENTE" || f.intentos != 1 || f.proximo != quiero ||
			!strings.Contains(f.ultimoError.String, "falta el punto de venta") {
			t.Errorf("fila = %+v; quiero PENDIENTE, 1 intento, próximo %s y el error", f, quiero)
		}
		e.reloj.Avanzar(2 * time.Second)
		e.procesar()
		if f := e.fila(id); f.estado != "ERROR" || f.intentos != 2 {
			t.Errorf("al tope: %+v; quiero ERROR con 2 intentos", f)
		}
	})
}

// RNF-04 y precisión del plan: ultimo_error se redacta antes de recortar a 1000
// bytes y el recorte no parte caracteres.
func TestProcesarUno_ErrorRedactadoYRecortado(t *testing.T) {
	if outbox.LargoMaximoError != 1000 {
		t.Errorf("LargoMaximoError = %d; quiero 1000", outbox.LargoMaximoError)
	}
	largo := strings.Repeat("ñandú ", 400) // más de 1000 bytes, con caracteres de 2 bytes
	casos := []struct {
		nombre, msg string
		secretos    []string
		visibles    []string
	}{
		{"clave=valor al principio", "respuesta 401: token=SECRETO-111 rechazado " + largo,
			[]string{"SECRETO-111"}, []string{"respuesta 401", registro.Redactado}},
		{"fragmento JSON", `respuesta {"access_token":"SECRETO-222","estado":"rechazado"} ` + largo,
			[]string{"SECRETO-222"}, []string{"rechazado", registro.Redactado}},
		{"cerca del corte", strings.Repeat("x", 980) + " clave=SECRETO-333-MUY-LARGO-QUE-CRUZA-EL-CORTE",
			[]string{"SECRETO", "SEC"}, nil},
		{"corto sin secretos", "sin conexión con el servicio", nil, []string{"sin conexión con el servicio"}},
		{"corte a mitad de una ñ", strings.Repeat("x", outbox.LargoMaximoError-1) + "ñññ", nil, []string{"xxxx"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t)
			e.ob.Registrar("Prueba", falla(c.msg), outbox.Politica{})
			id := e.publicar("Prueba", map[string]any{})
			e.procesar()
			got := e.fila(id).ultimoError.String
			if len(got) > outbox.LargoMaximoError {
				t.Errorf("ultimo_error de %d bytes; quiero ≤ %d", len(got), outbox.LargoMaximoError)
			}
			if !utf8.ValidString(got) {
				t.Errorf("ultimo_error con UTF-8 inválido (recorte a mitad de carácter): %q", got[max(0, len(got)-8):])
			}
			for _, s := range c.secretos {
				if strings.Contains(got, s) {
					t.Errorf("ultimo_error filtra %q:\n%s", s, got)
				}
			}
			for _, v := range c.visibles {
				if !strings.Contains(got, v) {
					t.Errorf("ultimo_error sin %q:\n%s", v, got)
				}
			}
		})
	}
}

// Plan "Outbox": los cambios de estado son WHERE id=? AND estado=?. Si el
// estado cambió mientras corría Manejar, no se aplica ni se marca.
func TestProcesarUno_EstadoCambiadoEnElMedio(t *testing.T) {
	e := nuevoEntorno(t)
	e.ob.Registrar("Prueba", manejadorFunc(func(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) {
		// Otro proceso lo devolvió a PENDIENTE (por ejemplo, una recuperación).
		if _, err := e.base.Escritor().ExecContext(ctx, "UPDATE outbox SET estado = 'PENDIENTE' WHERE id = ?", ev.ID); err != nil {
			return outbox.Resultado{}, err
		}
		return outbox.Resultado{Aplicar: aplicarEfecto(ev, "no va")}, nil
	}), outbox.Politica{})
	id := e.publicar("Prueba", map[string]any{})

	_, err := e.ob.ProcesarUno(t.Context())
	if !errors.Is(err, outbox.ErrEstadoCambiado) {
		t.Errorf("ProcesarUno = %v; quiero ErrEstadoCambiado", err)
	}
	if n := e.contar("SELECT count(*) FROM efecto_prueba"); n != 0 {
		t.Errorf("se aplicó el efecto con el estado cambiado (%d filas)", n)
	}
	if f := e.fila(id); f.estado != "PENDIENTE" || f.procesadoEn.Valid {
		t.Errorf("fila = %+v; quiero PENDIENTE tal como la dejó el otro", f)
	}
}

// Decisión del Dueño: ERROR se reintenta a mano (Reintentar), con intentos en 0;
// fuera de ERROR, Reintentar devuelve error.
func TestReintentar(t *testing.T) {
	t.Run("ERROR vuelve a PENDIENTE y se procesa", func(t *testing.T) {
		e := nuevoEntorno(t)
		fallar := true
		e.ob.Registrar("Prueba", manejadorFunc(func(_ context.Context, ev outbox.Evento) (outbox.Resultado, error) {
			if fallar {
				return outbox.Resultado{}, errors.New("rechazado")
			}
			return outbox.Resultado{Aplicar: aplicarEfecto(ev, "ok")}, nil
		}), outbox.Politica{MaxIntentos: 1})
		id := e.publicar("Prueba", map[string]any{})
		e.procesar()
		if f := e.fila(id); f.estado != "ERROR" {
			t.Fatalf("estado %s; quiero ERROR", f.estado)
		}

		if err := e.ob.Reintentar(t.Context(), id); err != nil {
			t.Fatalf("Reintentar: %v", err)
		}
		f := e.fila(id)
		if f.estado != "PENDIENTE" || f.intentos != 0 || f.proximo > db.Fecha(e.reloj.Ahora()) {
			t.Errorf("tras Reintentar: %+v; quiero PENDIENTE, 0 intentos, vencido ya", f)
		}
		fallar = false
		if !e.procesar() {
			t.Fatal("no tomó el evento reintentado")
		}
		if f := e.fila(id); f.estado != "PROCESADO" || f.intentos != 1 {
			t.Errorf("fila = %+v; quiero PROCESADO con 1 intento", f)
		}
	})

	t.Run("fuera de ERROR da error", func(t *testing.T) {
		e := nuevoEntorno(t)
		for _, estado := range []string{"PENDIENTE", "EN_PROCESO", "PROCESADO"} {
			id := e.insertarFila("Prueba", estado, 1)
			antes := e.fila(id)
			if err := e.ob.Reintentar(t.Context(), id); !errors.Is(err, outbox.ErrNoEstaEnError) {
				t.Errorf("Reintentar sobre %s = %v; quiero ErrNoEstaEnError", estado, err)
			}
			if despues := e.fila(id); despues != antes {
				t.Errorf("Reintentar sobre %s cambió la fila: %+v → %+v", estado, antes, despues)
			}
		}
		if err := e.ob.Reintentar(t.Context(), 9999); err == nil {
			t.Error("Reintentar sobre un id inexistente no dio error")
		}
	})
}

// RNF-08: al arrancar, lo que quedó EN_PROCESO vuelve a PENDIENTE (único proceso).
func TestRecuperarHuerfanos(t *testing.T) {
	e := nuevoEntorno(t)
	e.ob.Registrar("Prueba", exito(), outbox.Politica{})
	h1 := e.insertarFila("Prueba", "EN_PROCESO", 1)
	h2 := e.insertarFila("Prueba", "EN_PROCESO", 3)
	pendiente := e.insertarFila("Prueba", "PENDIENTE", 0)
	conError := e.insertarFila("Prueba", "ERROR", 10)
	procesado := e.insertarFila("Prueba", "PROCESADO", 1)

	n, err := e.ob.RecuperarHuerfanos(t.Context())
	if err != nil || n != 2 {
		t.Fatalf("RecuperarHuerfanos = %d, %v; quiero 2, nil", n, err)
	}
	quiero := map[int64]string{h1: "PENDIENTE", h2: "PENDIENTE", pendiente: "PENDIENTE", conError: "ERROR", procesado: "PROCESADO"}
	for id, est := range quiero {
		if f := e.fila(id); f.estado != est {
			t.Errorf("fila %d: %s; quiero %s", id, f.estado, est)
		}
	}
	for e.procesar() {
	}
	for _, id := range []int64{h1, h2, pendiente} {
		if f := e.fila(id); f.estado != "PROCESADO" {
			t.Errorf("fila %d recuperada: %s; quiero PROCESADO", id, f.estado)
		}
	}
	if n, err := e.ob.RecuperarHuerfanos(t.Context()); err != nil || n != 0 {
		t.Errorf("segunda recuperación = %d, %v; quiero 0, nil", n, err)
	}
}

// Precisión del plan: aviso en nivel Warn de pendientes sin manejador.
func TestRecuperarHuerfanos_AvisaPendientesSinManejador(t *testing.T) {
	e := nuevoEntorno(t)
	e.ob.Registrar("Conocido", exito(), outbox.Politica{})
	e.publicar("Conocido", map[string]any{})
	e.publicar("Desconocido", map[string]any{})
	e.insertarFila("Desconocido", "EN_PROCESO", 1)

	if _, err := e.ob.RecuperarHuerfanos(t.Context()); err != nil {
		t.Fatal(err)
	}
	var avisos []string
	for _, l := range strings.Split(strings.TrimSpace(e.log.String()), "\n") {
		var m map[string]any
		if json.Unmarshal([]byte(l), &m) == nil && m[slog.LevelKey] == "WARN" {
			avisos = append(avisos, l)
		}
	}
	hay := false
	for _, a := range avisos {
		if strings.Contains(a, "Desconocido") {
			hay = true
		}
		if strings.Contains(a, `"Conocido"`) {
			t.Errorf("avisa por un tipo con manejador: %s", a)
		}
	}
	if !hay {
		t.Errorf("no hay un aviso Warn con el tipo Desconocido; registro:\n%s", e.log.String())
	}
}

// ADR 0005 y revisión de (a): INSERT OR IGNORE/REPLACE por id existente da
// error en outbox, y la tabla es de solo agregado. El código no los usa.
func TestCodigo_SoloAgregado(t *testing.T) {
	prohibido := regexp.MustCompile(`(?is)INSERT\s+OR\s+(REPLACE|IGNORE)|REPLACE\s+INTO|DELETE\s+FROM\s+outbox|UPDATE\s+log_auditoria`)
	archivos, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	revisados := 0
	for _, a := range archivos {
		if strings.HasSuffix(a, "_test.go") {
			continue
		}
		b, err := os.ReadFile(a)
		if err != nil {
			t.Fatal(err)
		}
		revisados++
		if m := prohibido.Find(b); m != nil {
			t.Errorf("%s usa %q: outbox es de solo agregado (INSERT simple y UPDATE de estado)", a, m)
		}
	}
	if revisados == 0 {
		t.Error("no encontré el código del paquete")
	}
}

// Outbox agrupado (T-PC4-01): PublicarSiNoHayPendiente no duplica eventos PENDIENTE del mismo tipo.
func TestPublicarSiNoHayPendiente_Agrupa(t *testing.T) {
	const tipo = "PLUBalanzaExportacionPedida"
	llamar := func(e *entorno, tx db.Ejecutor, tp string) (int64, bool) {
		id, nuevo, err := e.ob.PublicarSiNoHayPendiente(e.t.Context(), tx, tp, map[string]any{})
		if err != nil {
			e.t.Fatalf("PublicarSiNoHayPendiente(%s): %v", tp, err)
		}
		return id, nuevo
	}
	t.Run("agrupa en la misma transacción", func(t *testing.T) {
		e := nuevoEntorno(t)
		var id1, id2 int64
		var n1, n2 bool
		err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			id1, n1 = llamar(e, tx, tipo)
			id2, n2 = llamar(e, tx, tipo)
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if !n1 || id1 <= 0 {
			t.Errorf("1.ª llamada = (%d, %v); quiero (id>0, true)", id1, n1)
		}
		if n2 || id2 != id1 {
			t.Errorf("2.ª llamada = (%d, %v); quiero (%d, false)", id2, n2, id1)
		}
		if n := e.contar(`SELECT COUNT(*) FROM outbox WHERE evento = ?`, tipo); n != 1 {
			t.Errorf("filas = %d; quiero 1", n)
		}
	})
	t.Run("EN_PROCESO no agrupa", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.insertarFila(tipo, "EN_PROCESO", 1)
		var nuevo bool
		_ = e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error { _, nuevo = llamar(e, tx, tipo); return nil })
		if !nuevo || e.contar(`SELECT COUNT(*) FROM outbox WHERE evento = ?`, tipo) != 2 {
			t.Error("con una fila EN_PROCESO tiene que insertar otra")
		}
	})
	t.Run("PROCESADO no agrupa", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.insertarFila(tipo, "PROCESADO", 1)
		var nuevo bool
		_ = e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error { _, nuevo = llamar(e, tx, tipo); return nil })
		if !nuevo || e.contar(`SELECT COUNT(*) FROM outbox WHERE evento = ?`, tipo) != 2 {
			t.Error("con una fila PROCESADO tiene que insertar otra")
		}
	})
	t.Run("otro tipo no agrupa", func(t *testing.T) {
		e := nuevoEntorno(t)
		e.insertarFila("OtroEvento", "PENDIENTE", 0)
		var nuevo bool
		_ = e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error { _, nuevo = llamar(e, tx, tipo); return nil })
		if !nuevo || e.contar(`SELECT COUNT(*) FROM outbox`) != 2 {
			t.Error("con un PENDIENTE de otro tipo tiene que insertar")
		}
	})
	t.Run("rollback deja 0 filas", func(t *testing.T) {
		e := nuevoEntorno(t)
		errPrueba := errors.New("rollback pedido")
		err := e.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
			llamar(e, tx, tipo)
			return errPrueba
		})
		if !errors.Is(err, errPrueba) {
			t.Fatalf("EnTransaccion = %v; quiero errPrueba", err)
		}
		if n := e.contar(`SELECT COUNT(*) FROM outbox WHERE evento = ?`, tipo); n != 0 {
			t.Errorf("filas = %d; quiero 0", n)
		}
	})
}
