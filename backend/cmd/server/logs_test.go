// Criterio Acepta 3 de T-PC1-04 y RNF-04: ningún secreto aparece en los
// logs. Recorre el flujo completo en formato texto y JSON, nivel Debug, y
// busca la clave de datos (cruda, hex y base64), sus subclaves, el PIN, la
// frase, el texto plano y el pin_hash (entero, sal y hash) en todo el slog,
// en stdout/stderr de dueno-pin y en log_auditoria.detalle_json. Los errores
// devueltos se registran con el logger, como hará cada llamador (P7).
// T-PC1-04 (b), prueba b37.
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
)

// Centinelas del plan de pruebas.
const (
	fraseCentinela = "frase-centinela-ñandú"
	planoCentinela = "secreto-centinela-llm"
	propositoLLM   = "llm.clave_api"
)

// variantes devuelve b crudo, en hex (minúscula y mayúscula) y en base64
// (estándar y URL, con y sin relleno).
func variantes(b []byte) []string {
	return []string{
		string(b),
		hex.EncodeToString(b),
		strings.ToUpper(hex.EncodeToString(b)),
		base64.StdEncoding.EncodeToString(b),
		base64.RawStdEncoding.EncodeToString(b),
		base64.URLEncoding.EncodeToString(b),
		base64.RawURLEncoding.EncodeToString(b),
	}
}

// aguja es algo que no puede aparecer en la salida.
type aguja struct {
	nombre string
	buscar func(string) bool
}

func literal(nombre, s string) aguja {
	return aguja{nombre, func(h string) bool { return strings.Contains(h, s) }}
}

// numeroSuelto busca s sin otro dígito pegado (así no confunde el PIN con
// parte de un puerto, una hora o una carpeta temporal).
func numeroSuelto(nombre, s string) aguja {
	re := regexp.MustCompile(`(^|[^0-9])` + regexp.QuoteMeta(s) + `([^0-9]|$)`)
	return aguja{nombre, re.MatchString}
}

// palabraSuelta busca s sin letras ni dígitos pegados.
func palabraSuelta(nombre, s string) aguja {
	re := regexp.MustCompile(`(^|[^0-9A-Za-z])` + regexp.QuoteMeta(s) + `([^0-9A-Za-z]|$)`)
	return aguja{nombre, re.MatchString}
}

// Acepta 3, RNF-04 (b37).
func TestAcepta3_NingunSecretoEnLogs(t *testing.T) {
	for _, formato := range []string{"texto", "json"} {
		t.Run(formato, func(t *testing.T) { recorrerSinSecretos(t, formato) })
	}
}

func recorrerSinSecretos(t *testing.T, formato string) {
	env, dir := envMigrada(t)
	env["POS_LOG_FORMATO"] = formato
	env["POS_LOG_NIVEL"] = "debug"
	ctx := t.Context()
	secretos := filepath.Join(dir, "secretos")

	salidas := map[string]string{} // dónde → texto capturado
	logBuf := &bufferSeguro{}
	logger, err := registro.Nuevo(logBuf, formato, slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	registrarErr := func(msg string, err error) {
		if err != nil {
			logger.Error(msg, "error", err)
			logger.Error(fmt.Sprintf("%s: %v", msg, err))
			logger.Debug(msg, slog.Any("detalle", err))
		}
	}

	// 1. dueno-pin desde cero: genera la clave, crea el Dueño y fija el PIN
	//    (con un intento de formato inválido antes).
	s := correrDuenoPIN(t, env, nuevoLectorFalso(pinSinFormato, pinSinFormato, pinBueno, pinBueno))
	if s.err != nil {
		t.Fatalf("dueno-pin desde cero: %v\n%s", s.err, s.todo())
	}
	salidas["dueno-pin (primera vez)"] = s.todo()

	// 2. El servidor arranca (carga la clave), responde y rechaza un Host ajeno.
	e := arrancar(t, env)
	cliente := &http.Client{Timeout: 5 * time.Second}
	for _, host := range []string{"", "localhost"} {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://"+e.addr+"/salud", nil)
		if err != nil {
			t.Fatal(err)
		}
		if host != "" {
			req.Host = host
		}
		if resp, err := cliente.Do(req); err == nil {
			resp.Body.Close()
		}
	}
	apagar(t, e)
	salidas["servidor"] = e.stderr.String()

	// 3. dueno-pin otra vez: ya está configurado.
	s = correrDuenoPIN(t, env, nuevoLectorFalso(pinMalo, pinMalo))
	registrarErr("dueno-pin", s.err)
	salidas["dueno-pin (ya configurado)"] = s.todo()

	// 4. Clave y cifrado, con errores incluidos.
	clave, err := cifrado.CargarClave(secretos)
	if err != nil {
		t.Fatal(err)
	}
	crudo, err := os.ReadFile(rutaClave(dir))
	if err != nil {
		t.Fatal(err)
	}
	logger.Debug("clave cargada", "clave", clave, "clave_datos", clave, "valor", slog.AnyValue(clave)) // guardarrailes:permitir se registra a propósito para probar la redacción (Acepta 3)
	logger.Debug(fmt.Sprintf("clave %v %+v %#v %s %x", clave, clave, clave, clave, clave))             // guardarrailes:permitir se registra a propósito para probar la redacción (Acepta 3)
	_, err = cifrado.GenerarClave(secretos)
	registrarErr("generar sobre una existente", err)

	x, err := cifrado.NuevoCifrador(clave)
	if err != nil {
		t.Fatal(err)
	}
	texto, err := x.Cifrar([]byte(planoCentinela), propositoLLM)
	if err != nil {
		t.Fatal(err)
	}
	plano, err := x.Descifrar(texto, propositoLLM)
	if err != nil || string(plano) != planoCentinela {
		t.Fatalf("Descifrar = %q, %v", plano, err)
	}
	logger.Debug("descifrado", "largo", len(plano))
	alterado := texto[:len(texto)-1] + map[bool]string{true: "A", false: "B"}[texto[len(texto)-1] != 'A']
	_, err = x.Descifrar(alterado, propositoLLM)
	registrarErr("descifrar alterado", err)
	_, err = x.Descifrar(texto, "mp.token:cuenta=4")
	registrarErr("descifrar con otro propósito", err)
	_, err = x.Descifrar("v2:"+texto[3:], propositoLLM)
	registrarErr("descifrar con otro formato", err)

	// 5. Dueño y PIN: bueno, malo y con formato inválido.
	b := abrirBase(t, dir)
	r := reloj.NuevoFalso(time.Date(2026, 11, 30, 18, 0, 0, 0, time.UTC))
	svc := usuarios.NuevoServicio(b, r, usuarios.NuevoHasheador(clave, cifrado.ParametrosPIN),
		auditoria.NuevoServicio(r, b, usuarios.Acciones()...))
	u, err := svc.Dueno(ctx)
	if err != nil {
		t.Fatal(err)
	}
	logger.Info("dueño", "usuario", u)
	logger.Info(fmt.Sprintf("dueño %+v", u))
	var caja int64
	if err := b.Lector().QueryRowContext(ctx, "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}
	for _, pin := range []string{pinBueno, pinMalo, pinSinFormato} {
		sol := usuarios.Solicitud{Accion: accionDePrueba, OperadorID: u.ID, DispositivoID: caja, PIN: registro.Secreto(pin)}
		aut, err := svc.RequierePIN(ctx, sol)
		logger.Info("requiere PIN", "solicitud", sol, "autorizacion", aut) // guardarrailes:permitir se registra a propósito para probar la redacción (Acepta 3)
		logger.Debug(fmt.Sprintf("solicitud %+v → %+v", sol, aut))
		registrarErr("requiere PIN", err)
	}
	registrarErr("fijar PIN otra vez", svc.FijarPINDueno(ctx, registro.Secreto(pinMalo), caja))

	// 6. Derivación desde la frase, bien y con error.
	liviano := cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}
	sal := []byte("sal-de-prueba-16")
	if _, err := cifrado.DerivarClaveFrase(registro.Secreto(fraseCentinela), sal, liviano); err != nil {
		t.Fatalf("DerivarClaveFrase: %v", err)
	}
	logger.Debug("frase", "frase", registro.Secreto(fraseCentinela)) // guardarrailes:permitir se registra a propósito para probar la redacción (Acepta 3)
	_, err = cifrado.DerivarClaveFrase(registro.Secreto(fraseCentinela), sal[:15], liviano)
	registrarErr("derivar con sal corta", err)

	// Lo que hay en la base (antes de sacar la clave).
	_, h := unDueno(t, b)
	if !h.Valid {
		t.Fatal("el Dueño no tiene pin_hash")
	}
	pinHash := h.String
	var detalles []string
	rows, err := b.Lector().QueryContext(ctx, "SELECT detalle_json FROM log_auditoria ORDER BY id")
	if err != nil {
		t.Fatal(err)
	}
	for rows.Next() {
		var d string
		if err := rows.Scan(&d); err != nil {
			t.Fatal(err)
		}
		detalles = append(detalles, d)
	}
	rows.Close()
	if len(detalles) < 3 { // PIN_DUENO_CONFIGURADO + rechazo por formato + rechazo por PIN malo, como mínimo
		t.Errorf("hay %d filas de auditoría; esperaba al menos 3", len(detalles))
	}
	salidas["log_auditoria.detalle_json"] = strings.Join(detalles, "\n")

	// 7. Arranque sin clave con un Dueño: servidor y dueno-pin.
	if err := os.Remove(rutaClave(dir)); err != nil {
		t.Fatal(err)
	}
	salidas["servidor sin clave"] = esperarError(t, env)
	s = correrDuenoPIN(t, env, nuevoLectorFalso(pinBueno, pinBueno))
	if s.err == nil {
		t.Error("dueno-pin sin clave y con Dueño = nil; quiero error")
	}
	registrarErr("dueno-pin sin clave", s.err)
	salidas["dueno-pin sin clave"] = s.todo()
	salidas["slog de la prueba"] = logBuf.String()

	// Agujas.
	var agujas []aguja
	for _, v := range variantes(crudo) {
		agujas = append(agujas, literal("clave de datos", v))
	}
	for _, uso := range []string{"secretos/aes-256-gcm/v1", "pin/pepper/v1"} {
		sub := clave.Subclave(uso)
		for _, v := range variantes(sub[:]) {
			agujas = append(agujas, literal("subclave "+uso, v))
		}
	}
	partes := strings.Split(pinHash, "$")
	if len(partes) != 6 {
		t.Fatalf("pin_hash con %d partes", len(partes))
	}
	agujas = append(agujas,
		literal("pin_hash", pinHash),
		literal("sal del pin_hash", partes[4]),
		literal("hash del pin_hash", partes[5]),
		literal("frase", fraseCentinela),
		literal("frase (sin la ñ)", "frase-centinela-"),
		literal("texto plano", planoCentinela),
		numeroSuelto("PIN", pinBueno),
		numeroSuelto("PIN malo", pinMalo),
		palabraSuelta("PIN con formato inválido", pinSinFormato),
	)

	// La prueba tiene que haber capturado algo de cada lugar.
	for donde, txt := range salidas {
		if strings.TrimSpace(txt) == "" && donde != "dueno-pin (ya configurado)" {
			t.Errorf("no se capturó nada en %s", donde)
		}
		for _, a := range agujas {
			if a.buscar(txt) {
				t.Errorf("[%s] aparece %s en %s:\n%s", formato, a.nombre, donde, recortar(txt))
			}
		}
	}
	// Y el slog de la prueba trae los errores registrados (no quedó vacío por un filtro).
	if !bytes.Contains([]byte(logBuf.String()), []byte("descifrar alterado")) {
		t.Error("el slog de la prueba no tiene los errores registrados")
	}
}

// recortar limita lo que se muestra al fallar.
func recortar(s string) string {
	const max = 4000
	if len(s) > max {
		return s[:max] + "…"
	}
	return s
}

// RNF-04, T-PC1-08 (a): el token de sesión nunca aparece en el registro del
// servidor ni en log_auditoria (ni crudo ni su hash), en texto y JSON, nivel
// Debug. Recorre emparejar (PIN malo y bueno), GET /api/sesion (renueva la
// cookie), API con sesión, cookie inválida, reemparejar y abrir/cerrar /ws.
func TestRun_TokenNuncaEnLogs(t *testing.T) {
	for _, formato := range []string{"texto", "json"} {
		t.Run(formato, func(t *testing.T) {
			env, dir := envMigrada(t)
			env["POS_LOG_FORMATO"] = formato
			env["POS_LOG_NIVEL"] = "debug"
			fijarPINPrevio(t, env)
			e := arrancar(t, env)
			c := clienteAPI{t: t, addr: e.addr, client: &http.Client{Timeout: 5 * time.Second}}

			const cookieFalsa = "cookie-centinela-que-no-existe-T08"
			var tokens []string
			if s, _, _ := emparejarPorAPI(t, c, pinMalo); s != http.StatusForbidden {
				t.Errorf("emparejar con PIN malo = %d; quiero 403", s)
			}
			s, tok, b := emparejarPorAPI(t, c, pinBueno)
			if s < 200 || s > 299 || tok == "" {
				t.Fatalf("emparejar = %d %s", s, b)
			}
			tokens = append(tokens, string(tok))
			c.cookie = tok
			c.pedir("GET", "/api/sesion", nil, nil)
			c.pedir("GET", "/api/rubros", nil, nil)
			c.pedir("POST", "/api/rubros", map[string]any{"nombre": ""}, nil) // 400: registra algo
			ws, _, err := abrirWS(t.Context(), e.addr, tok)
			if err != nil {
				t.Fatalf("Dial /ws: %v", err)
			}
			ctx, cancelar := context.WithTimeout(t.Context(), 5*time.Second)
			_, _, _ = ws.Read(ctx)
			cancelar()
			_ = ws.Close(websocket.StatusNormalClosure, "")

			c.cookie = cookieFalsa
			c.pedir("GET", "/api/rubros", nil, nil)
			c.pedir("GET", "/api/sesion", nil, nil)
			_, _, _ = abrirWS(t.Context(), e.addr, cookieFalsa)

			// Reemparejar con el WS abierto (corta) y usar el token nuevo.
			c.cookie = tok
			ws2, _, err := abrirWS(t.Context(), e.addr, tok)
			if err == nil {
				defer ws2.CloseNow()
			}
			s, tok2, _ := emparejarPorAPI(t, c, pinBueno)
			if s < 200 || s > 299 || tok2 == "" {
				t.Fatalf("reemparejar = %d", s)
			}
			tokens = append(tokens, string(tok2))
			c.cookie = tok2
			c.pedir("GET", "/api/rubros", nil, nil)
			c.cookie = tok // el viejo: 401
			c.pedir("GET", "/api/rubros", nil, nil)
			apagar(t, e)

			var detalles []string
			b2 := abrirBase(t, dir)
			rows, err := b2.Lector().QueryContext(t.Context(), "SELECT detalle_json || ' ' || entidad FROM log_auditoria ORDER BY id")
			if err != nil {
				t.Fatal(err)
			}
			for rows.Next() {
				var d string
				if err := rows.Scan(&d); err != nil {
					t.Fatal(err)
				}
				detalles = append(detalles, d)
			}
			rows.Close()

			salidas := map[string]string{
				"servidor":                   e.stderr.String(),
				"log_auditoria.detalle_json": strings.Join(detalles, "\n"),
			}
			var agujas []aguja
			for _, tk := range tokens {
				agujas = append(agujas,
					literal("token de sesión", tk),
					literal("hash del token", sesion.HashToken(registro.Secreto(tk))),
					literal("token (primeros 16)", tk[:16]))
			}
			agujas = append(agujas, literal("cookie falsa", cookieFalsa), numeroSuelto("PIN", pinBueno), numeroSuelto("PIN malo", pinMalo))
			for donde, txt := range salidas {
				if strings.TrimSpace(txt) == "" {
					t.Errorf("no se capturó nada en %s", donde)
				}
				for _, a := range agujas {
					if a.buscar(txt) {
						t.Errorf("[%s] aparece %s en %s:\n%s", formato, a.nombre, donde, recortar(txt))
					}
				}
			}
		})
	}
}
