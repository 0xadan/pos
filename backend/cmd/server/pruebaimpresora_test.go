// RNF-05 RF-39 [Persona] (T-PC1-17): subcomando `pos-server prueba-impresora
// [cajon]` para la prueba real en la PC del local. Sin argumentos manda la
// página de prueba (encabezado del comercio, áéíóúüñÑ¿¡º$, regla de N
// columnas y corte, sin pulso); con `cajon`, solo el pulso. Lee
// POS_IMPRESORA, impresora.json y comercio.json de POS_DIR_CONFIG. Mensajes
// claros si la impresora no está, no hay permiso o está ocupada. Acá siempre
// con la FakeImpresora (<POS_DIR_DATOS>/impresora-falsa.bin) o rutas en
// t.TempDir(): nunca la impresora real.
//
// RN-21 (decisión del Dueño, 2026-12-06): `cajon` pide el PIN del Dueño sin
// eco (por el LectorPIN, como dueno-pin) y audita CAJON_ABIERTO en «Caja PC»
// con origen "consola". Sin PIN correcto no manda el pulso. La página de
// prueba no pide PIN.
//
// Contrato que asumen estas pruebas (backend/cmd/server):
//
//	const subcomandoPruebaImpresora = "prueba-impresora"
//	func runPruebaImpresora(ctx context.Context, getenv func(string) string, lector LectorPIN, args []string, stdout, stderr io.Writer) error
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"pos/backend/internal/shared/registro"
	"reflect"
	"strings"
	"testing"

	hwdominio "pos/backend/internal/hardware/dominio"
)

type salidaPrueba struct {
	err            error
	stdout, stderr string
}

// correrPruebaImpresora corre sin lector de PIN: si pide el PIN, falla la lectura.
func correrPruebaImpresora(t *testing.T, env map[string]string, args ...string) salidaPrueba {
	t.Helper()
	l := nuevoLectorFalso()
	s := correrPruebaImpresoraCon(t, env, l, args...)
	if len(args) == 0 && len(l.lecturas()) != 0 {
		t.Errorf("la página de prueba pidió el PIN: %q", l.lecturas())
	}
	return s
}

func correrPruebaImpresoraCon(t *testing.T, env map[string]string, l LectorPIN, args ...string) salidaPrueba {
	t.Helper()
	var out, errOut bytes.Buffer
	err := runPruebaImpresora(t.Context(), entorno(env), l, args, &out, &errOut)
	return salidaPrueba{err: err, stdout: out.String(), stderr: errOut.String()}
}

// envCajon es envBase (base, secretos) con comercio.json, impresora.json y la
// impresora falsa; devuelve el entorno, la carpeta y el archivo de la falsa.
func envCajon(t *testing.T, impresoraJSON string) (map[string]string, string, string) {
	t.Helper()
	env, dir := envMigrada(t)
	comercio := `{"nombre_fantasia":"Almacén La Esquina","direccion":"Av. Siempre Viva 742","telefono":"11 4444-5555"}`
	if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "comercio.json"), []byte(comercio), 0o600); err != nil {
		t.Fatal(err)
	}
	if impresoraJSON != "" {
		if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "impresora.json"), []byte(impresoraJSON), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	env["POS_IMPRESORA"] = "falso"
	return env, dir, filepath.Join(dir, "impresora-falsa.bin")
}

// noMandoNada exige que la impresora falsa no haya recibido nada.
func noMandoNada(t *testing.T, archivo string) {
	t.Helper()
	if _, err := os.Stat(archivo); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("mandó algo a la impresora")
	}
}

// envImpresora arma datos y config temporales; comercio.json como en los golden.
func envImpresora(t *testing.T, impresoraJSON string) (map[string]string, string) {
	t.Helper()
	dir := t.TempDir()
	dirConfig := filepath.Join(dir, "config")
	if err := os.Mkdir(dirConfig, 0o700); err != nil {
		t.Fatal(err)
	}
	comercio := `{"nombre_fantasia":"Almacén La Esquina","direccion":"Av. Siempre Viva 742","telefono":"11 4444-5555"}`
	if err := os.WriteFile(filepath.Join(dirConfig, "comercio.json"), []byte(comercio), 0o600); err != nil {
		t.Fatal(err)
	}
	if impresoraJSON != "" {
		if err := os.WriteFile(filepath.Join(dirConfig, "impresora.json"), []byte(impresoraJSON), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return map[string]string{
		"POS_DIR_DATOS":   dir,
		"POS_DIR_CONFIG":  dirConfig,
		"POS_LOG_FORMATO": "texto",
		"POS_IMPRESORA":   "falso",
	}, filepath.Join(dir, "impresora-falsa.bin")
}

func leerArchivo(t *testing.T, ruta string) []byte {
	t.Helper()
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// RNF-05 RF-39 [Persona]
func TestPruebaImpresora(t *testing.T) {
	if subcomandoPruebaImpresora != "prueba-impresora" {
		t.Fatalf("subcomando = %q", subcomandoPruebaImpresora)
	}

	t.Run("página de prueba a 48 columnas: igual al golden, sin pulso", func(t *testing.T) {
		env, archivo := envImpresora(t, "")
		s := correrPruebaImpresora(t, env)
		if s.err != nil {
			t.Fatalf("err = %v\nstderr: %s", s.err, s.stderr)
		}
		got := leerArchivo(t, archivo)
		quiero := leerArchivo(t, filepath.Join("..", "..", "..", "testdata", "escpos", "pagina-prueba.bin"))
		if !bytes.Equal(got, quiero) {
			t.Fatalf("se mandó %q; quiero testdata/escpos/pagina-prueba.bin", got)
		}
		if strings.TrimSpace(s.stdout) == "" {
			t.Fatal("no avisó nada por stdout")
		}
	})

	t.Run("42 columnas según impresora.json", func(t *testing.T) {
		env, archivo := envImpresora(t, `{"columnas":42,"cajon_pin":2}`)
		if s := correrPruebaImpresora(t, env); s.err != nil {
			t.Fatalf("err = %v\nstderr: %s", s.err, s.stderr)
		}
		quiero, err := hwdominio.PaginaPrueba(hwdominio.Comercio{
			NombreFantasia: "Almacén La Esquina", Direccion: "Av. Siempre Viva 742", Telefono: "11 4444-5555",
		}, 42)
		if err != nil {
			t.Fatal(err)
		}
		if got := leerArchivo(t, archivo); !bytes.Equal(got, quiero) {
			t.Fatalf("se mandó %q; quiero la página a 42 columnas", got)
		}
	})

	for _, c := range []struct {
		json string
		pin  int
	}{{"", 2}, {`{"columnas":48,"cajon_pin":5}`, 5}} {
		t.Run("cajon con PIN correcto: solo el pulso del pin configurado", func(t *testing.T) {
			env, _, archivo := envCajon(t, c.json)
			fijarPINPrevio(t, env)
			l := nuevoLectorFalso(pinBueno)
			if s := correrPruebaImpresoraCon(t, env, l, "cajon"); s.err != nil {
				t.Fatalf("err = %v\nstderr: %s", s.err, s.stderr)
			}
			quiero, err := hwdominio.PulsoCajon(c.pin)
			if err != nil {
				t.Fatal(err)
			}
			if got := leerArchivo(t, archivo); !bytes.Equal(got, quiero) {
				t.Fatalf("se mandó %q; quiero el pulso del pin %d", got, c.pin)
			}
		})
	}

	t.Run("argumentos desconocidos: uso y error, sin mandar nada", func(t *testing.T) {
		for _, args := range [][]string{{"cajón"}, {"cajon", "otra"}, {"--todo"}} {
			env, archivo := envImpresora(t, "")
			s := correrPruebaImpresora(t, env, args...)
			if s.err == nil || !strings.Contains(s.stderr, "Uso:") {
				t.Fatalf("args %q: err = %v, stderr = %q; quiero error con el uso", args, s.err, s.stderr)
			}
			if _, err := os.Stat(archivo); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("args %q: mandó algo a la impresora", args)
			}
		}
	})

	t.Run("impresora.json inválido: error sin mandar nada", func(t *testing.T) {
		env, archivo := envImpresora(t, `{"columnas":40,"cajon_pin":2}`)
		if s := correrPruebaImpresora(t, env); s.err == nil || s.stderr == "" {
			t.Fatalf("err = %v, stderr = %q; quiero error explicado", s.err, s.stderr)
		}
		if _, err := os.Stat(archivo); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("mandó algo a la impresora con la configuración inválida")
		}
	})

	t.Run("impresora no encontrada: mensaje claro con la ruta", func(t *testing.T) {
		env, _ := envImpresora(t, "")
		ruta := filepath.Join(t.TempDir(), "no-hay-impresora")
		env["POS_IMPRESORA"] = ruta
		s := correrPruebaImpresora(t, env)
		if s.err == nil || !strings.Contains(strings.ToLower(s.stderr), "no se encontró la impresora") || !strings.Contains(s.stderr, ruta) {
			t.Fatalf("err = %v, stderr = %q; quiero \"No se encontró la impresora\" y la ruta", s.err, s.stderr)
		}
	})

	t.Run("sin permiso: mensaje claro", func(t *testing.T) {
		if os.Geteuid() == 0 {
			t.Skip("como root no hay error de permiso")
		}
		env, _ := envImpresora(t, "")
		ruta := filepath.Join(t.TempDir(), "lp-sin-permiso")
		if err := os.WriteFile(ruta, nil, 0o400); err != nil {
			t.Fatal(err)
		}
		env["POS_IMPRESORA"] = ruta
		s := correrPruebaImpresora(t, env)
		if s.err == nil || !strings.Contains(strings.ToLower(s.stderr), "permiso") {
			t.Fatalf("err = %v, stderr = %q; quiero un mensaje de permiso", s.err, s.stderr)
		}
	})
}

// RN-21 (decisión del Dueño, 2026-12-06): abrir el cajón sin venta desde la
// consola pide el PIN del Dueño sin eco y queda auditado.
func TestPruebaImpresoraCajonPIN(t *testing.T) {
	t.Run("PIN correcto: abre y audita CAJON_ABIERTO en Caja PC", func(t *testing.T) {
		env, dir, archivo := envCajon(t, "")
		fijarPINPrevio(t, env)
		l := nuevoLectorFalso(pinBueno)
		s := correrPruebaImpresoraCon(t, env, l, "cajon")
		if s.err != nil {
			t.Fatalf("err = %v\nstderr: %s", s.err, s.stderr)
		}
		if got := l.lecturas(); len(got) != 1 || !strings.Contains(got[0], "PIN") {
			t.Fatalf("lecturas = %q; quiero un pedido de PIN por el lector (sin eco)", got)
		}
		if len(leerArchivo(t, archivo)) == 0 {
			t.Fatal("no mandó el pulso")
		}
		b := abrirBase(t, dir)
		id, _ := unDueno(t, b)
		var usuario, autorizado int64
		var disp, crudo string
		if err := b.Lector().QueryRowContext(t.Context(), `SELECT a.usuario_id, coalesce(a.autorizado_por, 0), d.nombre, a.detalle_json
			FROM log_auditoria a JOIN dispositivo d ON d.id = a.dispositivo_id
			WHERE a.accion = 'CAJON_ABIERTO'`).Scan(&usuario, &autorizado, &disp, &crudo); err != nil {
			t.Fatalf("fila CAJON_ABIERTO: %v", err)
		}
		if usuario != id || autorizado != id || disp != "Caja PC" {
			t.Errorf("auditoría usuario=%d autorizado_por=%d en %q; quiero el Dueño %d en «Caja PC»", usuario, autorizado, disp, id)
		}
		var det map[string]any
		if err := json.Unmarshal([]byte(crudo), &det); err != nil {
			t.Fatal(err)
		}
		if quiero := map[string]any{"origen": "consola", "envio": "ok"}; !reflect.DeepEqual(det, quiero) {
			t.Errorf("detalle_json = %s; quiero %v", crudo, quiero)
		}
		if n := filasAuditoria(t, b, "CAJON_ABIERTO"); n != 1 {
			t.Errorf("filas CAJON_ABIERTO = %d; quiero 1", n)
		}
	})

	for _, c := range []struct{ nombre, pin, msj string }{
		{"PIN incorrecto", pinMalo, "PIN incorrecto."},
		{"PIN con formato inválido", pinSinFormato, msjFormatoPIN},
	} {
		t.Run(c.nombre+": no abre ni audita el pulso; queda el rechazo", func(t *testing.T) {
			env, dir, archivo := envCajon(t, "")
			fijarPINPrevio(t, env)
			s := correrPruebaImpresoraCon(t, env, nuevoLectorFalso(c.pin), "cajon")
			if s.err == nil || !strings.Contains(s.stderr, c.msj) {
				t.Fatalf("err = %v, stderr = %q; quiero error con %q", s.err, s.stderr, c.msj)
			}
			if registro.PINEnSalida(s.stdout+s.stderr, c.pin) {
				t.Fatal("la salida muestra el PIN")
			}
			noMandoNada(t, archivo)
			b := abrirBase(t, dir)
			if n := filasAuditoria(t, b, "CAJON_ABIERTO"); n != 0 {
				t.Errorf("filas CAJON_ABIERTO = %d; quiero 0", n)
			}
			if n := filasAuditoria(t, b, "PIN_RECHAZADO"); n != 1 {
				t.Errorf("filas PIN_RECHAZADO = %d; quiero 1", n)
			}
		})
	}

	t.Run("sin PIN configurado: no pide PIN ni abre", func(t *testing.T) {
		env, _, archivo := envCajon(t, "")
		l := nuevoLectorFalso(pinBueno)
		s := correrPruebaImpresoraCon(t, env, l, "cajon")
		if s.err == nil || !strings.Contains(s.stderr, "dueno-pin") {
			t.Fatalf("err = %v, stderr = %q; quiero que mande a correr dueno-pin", s.err, s.stderr)
		}
		if got := l.lecturas(); len(got) != 0 {
			t.Errorf("pidió %q sin PIN configurado", got)
		}
		noMandoNada(t, archivo)
	})

	t.Run("lectura cancelada: no abre", func(t *testing.T) {
		env, _, archivo := envCajon(t, "")
		fijarPINPrevio(t, env)
		s := correrPruebaImpresoraCon(t, env, nuevoLectorFalso(), "cajon")
		if s.err == nil || s.stderr == "" {
			t.Fatalf("err = %v, stderr = %q; quiero error explicado", s.err, s.stderr)
		}
		noMandoNada(t, archivo)
	})
}
