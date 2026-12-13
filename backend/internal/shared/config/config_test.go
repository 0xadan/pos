// Pruebas de configuración: documento maestro 10.1 (rutas configurables) y
// RNF-04 (el backend escucha solo en 127.0.0.1 en la fase PC). T-PC1-01.
package config_test

import (
	"log/slog"
	"path/filepath"
	"testing"

	"pos/backend/internal/shared/config"
)

func entorno(m map[string]string) func(string) string {
	return func(k string) string { return m[k] }
}

// 10.1: sin variables, rutas de producción derivadas de DirDatosProduccion.
func TestCargarDefaults(t *testing.T) {
	if want := filepath.Join("/", "var", "lib", "pos"); config.DirDatosProduccion != want {
		t.Fatalf("DirDatosProduccion = %q; quiero %q", config.DirDatosProduccion, want)
	}

	c, err := config.Cargar(entorno(nil))
	if err != nil {
		t.Fatalf("Cargar sin variables: %v", err)
	}
	quiero := config.Config{
		DirDatos:    config.DirDatosProduccion,
		DirConfig:   filepath.Join(config.DirDatosProduccion, "config"),
		DirSecretos: filepath.Join(config.DirDatosProduccion, "secretos"),
		DirBackups:  filepath.Join(config.DirDatosProduccion, "backups"),
		Direccion:   "127.0.0.1:7070",
		LogFormato:  "json",
		LogNivel:    slog.LevelInfo,
		LLM:         "gemini",
		Impresora:   config.ImpresoraPorDefecto,
		EAN:         config.EANOpenFoodFacts, // T-PC1-20, RF-12
		Terminal:    config.TerminalManual,   // T-PC1-23, RF-53
		MP:          config.MPReal,           // T-PC2-02, RF-07
		Drive:       config.DriveGoogle,      // T-PC4-03, RF-25
	}
	if c != quiero {
		t.Errorf("Cargar sin variables =\n %+v\nquiero\n %+v", c, quiero)
	}
}

// 10.1: una variable vacía cuenta como no definida.
func TestCargarVariableVaciaEsNoDefinida(t *testing.T) {
	c, err := config.Cargar(entorno(map[string]string{
		"POS_DIR_DATOS":    "",
		"POS_DIR_CONFIG":   "",
		"POS_DIR_SECRETOS": "",
		"POS_DIR_BACKUPS":  "",
		"POS_DIRECCION":    "",
		"POS_LOG_FORMATO":  "",
		"POS_LOG_NIVEL":    "",
		"POS_LLM":          "",
		"POS_IMPRESORA":    "",
		"POS_EAN":          "",
		"POS_TERMINAL":     "",
	}))
	if err != nil {
		t.Fatalf("Cargar con variables vacías: %v", err)
	}
	d, _ := config.Cargar(entorno(nil))
	if c != d || c.Direccion == "" {
		t.Errorf("variables vacías = %+v; quiero los defaults %+v", c, d)
	}
}

// 10.1: anulación de rutas, dirección, formato y nivel.
func TestCargarAnulaciones(t *testing.T) {
	base := t.TempDir()
	datos := filepath.Join(base, "datos")
	otraConfig := filepath.Join(base, "otra-config")
	otrosSecretos := filepath.Join(base, "otros-secretos")
	otrosBackups := filepath.Join(base, "otros-backups")

	t.Run("solo POS_DIR_DATOS deriva config y secretos", func(t *testing.T) {
		c, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos}))
		if err != nil {
			t.Fatalf("Cargar: %v", err)
		}
		if c.DirDatos != datos {
			t.Errorf("DirDatos = %q; quiero %q", c.DirDatos, datos)
		}
		if want := filepath.Join(datos, "config"); c.DirConfig != want {
			t.Errorf("DirConfig = %q; quiero %q", c.DirConfig, want)
		}
		if want := filepath.Join(datos, "secretos"); c.DirSecretos != want {
			t.Errorf("DirSecretos = %q; quiero %q", c.DirSecretos, want)
		}
		if want := filepath.Join(datos, "backups"); c.DirBackups != want {
			t.Errorf("DirBackups = %q; quiero %q", c.DirBackups, want)
		}
	})

	t.Run("todas las variables", func(t *testing.T) {
		c, err := config.Cargar(entorno(map[string]string{
			"POS_DIR_DATOS":    datos,
			"POS_DIR_CONFIG":   otraConfig,
			"POS_DIR_SECRETOS": otrosSecretos,
			"POS_DIR_BACKUPS":  otrosBackups,
			"POS_DIRECCION":    "127.0.0.1:0",
			"POS_LOG_FORMATO":  "texto",
			"POS_LOG_NIVEL":    "debug",
		}))
		if err != nil {
			t.Fatalf("Cargar: %v", err)
		}
		quiero := config.Config{
			DirDatos:    datos,
			DirConfig:   otraConfig,
			DirSecretos: otrosSecretos,
			DirBackups:  otrosBackups,
			Direccion:   "127.0.0.1:0",
			LogFormato:  "texto",
			LogNivel:    slog.LevelDebug,
			LLM:         "gemini",
			Impresora:   config.ImpresoraPorDefecto,
			EAN:         config.EANOpenFoodFacts, // T-PC1-20, RF-12
			Terminal:    config.TerminalManual,   // T-PC1-23, RF-53
			MP:          config.MPReal,           // T-PC2-02, RF-07
			Drive:       config.DriveGoogle,      // T-PC4-03, RF-25
		}
		if c != quiero {
			t.Errorf("Cargar =\n %+v\nquiero\n %+v", c, quiero)
		}
	})

	niveles := []struct {
		valor string
		nivel slog.Level
	}{
		{"debug", slog.LevelDebug},
		{"info", slog.LevelInfo},
		{"warn", slog.LevelWarn},
		{"error", slog.LevelError},
	}
	for _, n := range niveles {
		t.Run("nivel "+n.valor, func(t *testing.T) {
			c, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_LOG_NIVEL": n.valor}))
			if err != nil {
				t.Fatalf("Cargar: %v", err)
			}
			if c.LogNivel != n.nivel {
				t.Errorf("LogNivel = %v; quiero %v", c.LogNivel, n.nivel)
			}
		})
	}

	t.Run("formato json", func(t *testing.T) {
		c, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_LOG_FORMATO": "json"}))
		if err != nil {
			t.Fatalf("Cargar: %v", err)
		}
		if c.LogFormato != "json" {
			t.Errorf("LogFormato = %q; quiero json", c.LogFormato)
		}
	})
}

// 10.1: rutas relativas y valores desconocidos se rechazan (el servicio no arranca).
func TestValoresInvalidos(t *testing.T) {
	datos := t.TempDir()
	casos := []struct {
		nombre string
		env    map[string]string
	}{
		{"datos relativa", map[string]string{"POS_DIR_DATOS": "datos"}},
		{"datos relativa con punto", map[string]string{"POS_DIR_DATOS": "./.dev-data"}},
		{"config relativa", map[string]string{"POS_DIR_DATOS": datos, "POS_DIR_CONFIG": "config"}},
		{"secretos relativa", map[string]string{"POS_DIR_DATOS": datos, "POS_DIR_SECRETOS": "../secretos"}},
		{"formato desconocido", map[string]string{"POS_DIR_DATOS": datos, "POS_LOG_FORMATO": "xml"}},
		{"nivel desconocido", map[string]string{"POS_DIR_DATOS": datos, "POS_LOG_NIVEL": "ruidoso"}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if _, err := config.Cargar(entorno(c.env)); err == nil {
				t.Errorf("Cargar(%v) no devolvió error", c.env)
			}
		})
	}
}

// RNF-04: POS_DIRECCION solo acepta host exactamente 127.0.0.1 y un puerto válido.
func TestDireccionSoloLoopback(t *testing.T) {
	datos := t.TempDir()
	rechazadas := []string{
		"0.0.0.0:7070", // guardarrailes:permitir caso rechazado a propósito (RNF-04)
		":7070",        // guardarrailes:permitir caso rechazado a propósito (RNF-04)
		"localhost:7070",
		"[::1]:7070",
		"::1",
		"127.0.0.2:7070",
		"192.168.0.10:7070",
		"127.0.0.1",
		"127.0.0.1:",
		"127.0.0.1:70000",
		"127.0.0.1:-1",
		"127.0.0.1:abc",
	}
	for _, d := range rechazadas {
		t.Run("rechaza "+d, func(t *testing.T) {
			_, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_DIRECCION": d}))
			if err == nil {
				t.Errorf("POS_DIRECCION=%q no devolvió error", d)
			}
		})
	}

	aceptadas := []string{"127.0.0.1:0", "127.0.0.1:7070", "127.0.0.1:65535"}
	for _, d := range aceptadas {
		t.Run("acepta "+d, func(t *testing.T) {
			c, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_DIRECCION": d}))
			if err != nil {
				t.Fatalf("POS_DIRECCION=%q: %v", d, err)
			}
			if c.Direccion != d {
				t.Errorf("Direccion = %q; quiero %q", c.Direccion, d)
			}
		})
	}
}

// RNF-07 RNF-08, plan T-PC1-07 (a): POS_LLM elige el adaptador del LLM.
// Vacío o sin definir = gemini (el real); "falso" para desarrollo; cualquier
// otro valor no arranca.
func TestPOSLLM(t *testing.T) {
	datos := t.TempDir()
	validos := []struct {
		valor, quiero string
	}{
		{"", "gemini"},
		{"gemini", "gemini"},
		{"falso", "falso"},
	}
	for _, v := range validos {
		t.Run("acepta "+v.valor, func(t *testing.T) {
			c, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_LLM": v.valor}))
			if err != nil {
				t.Fatalf("POS_LLM=%q: %v", v.valor, err)
			}
			if c.LLM != v.quiero {
				t.Errorf("POS_LLM=%q → LLM = %q; quiero %q", v.valor, c.LLM, v.quiero)
			}
		})
	}
	for _, malo := range []string{"Gemini", "FALSO", "openai", "fake", " gemini", "falso "} {
		t.Run("rechaza "+malo, func(t *testing.T) {
			if _, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_LLM": malo})); err == nil {
				t.Errorf("POS_LLM=%q no devolvió error", malo)
			}
		})
	}
}

// RNF-05 (T-PC1-17, ADR 0018): POS_IMPRESORA es la ruta del dispositivo de la
// impresora (por defecto la regla udev de la Epson) o "falso" (FakeImpresora,
// archivo en la carpeta de datos). Vacía = por defecto; una ruta relativa u
// otra palabra no arranca. Las pruebas nunca usan el valor por defecto.
func TestConfig_POSImpresora(t *testing.T) {
	if want := filepath.Join("/", "dev", "epson-pos"); config.ImpresoraPorDefecto != want {
		t.Fatalf("ImpresoraPorDefecto = %q; quiero %q", config.ImpresoraPorDefecto, want)
	}
	if config.ImpresoraFalsa != "falso" {
		t.Fatalf("ImpresoraFalsa = %q; quiero falso", config.ImpresoraFalsa)
	}
	datos := t.TempDir()
	otra := filepath.Join(t.TempDir(), "lp-de-prueba")
	validos := []struct{ valor, quiero string }{
		{"", config.ImpresoraPorDefecto},
		{"falso", "falso"},
		{otra, otra},
	}
	for _, v := range validos {
		t.Run("acepta "+v.valor, func(t *testing.T) {
			c, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_IMPRESORA": v.valor}))
			if err != nil {
				t.Fatalf("POS_IMPRESORA=%q: %v", v.valor, err)
			}
			if c.Impresora != v.quiero {
				t.Errorf("POS_IMPRESORA=%q → Impresora = %q; quiero %q", v.valor, c.Impresora, v.quiero)
			}
		})
	}
	for _, malo := range []string{"Falso", "fake", "lp0", "./epson-pos", "falso ", " falso"} {
		t.Run("rechaza "+malo, func(t *testing.T) {
			if _, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_IMPRESORA": malo})); err == nil {
				t.Errorf("POS_IMPRESORA=%q no devolvió error", malo)
			}
		})
	}
}

// RF-12 (T-PC1-20): POS_EAN elige el consultor de códigos de barras.
// Vacío o sin definir = openfoodfacts (el real); "falso" para desarrollo y
// pruebas; "apagado" no consulta (sin conexión siempre). Otro valor no arranca.
func TestConfig_POS_EAN(t *testing.T) {
	if config.EANOpenFoodFacts != "openfoodfacts" || config.EANFalso != "falso" || config.EANApagado != "apagado" {
		t.Fatalf("constantes = %q, %q, %q; quiero openfoodfacts, falso, apagado",
			config.EANOpenFoodFacts, config.EANFalso, config.EANApagado)
	}
	datos := t.TempDir()
	validos := []struct{ valor, quiero string }{
		{"", "openfoodfacts"},
		{"openfoodfacts", "openfoodfacts"},
		{"falso", "falso"},
		{"apagado", "apagado"},
	}
	for _, v := range validos {
		t.Run("acepta "+v.valor, func(t *testing.T) {
			c, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_EAN": v.valor}))
			if err != nil {
				t.Fatalf("POS_EAN=%q: %v", v.valor, err)
			}
			if c.EAN != v.quiero {
				t.Errorf("POS_EAN=%q → EAN = %q; quiero %q", v.valor, c.EAN, v.quiero)
			}
		})
	}
	for _, malo := range []string{"OpenFoodFacts", "off", "FALSO", "fake", "no", " falso", "apagado "} {
		t.Run("rechaza "+malo, func(t *testing.T) {
			if _, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_EAN": malo})); err == nil {
				t.Errorf("POS_EAN=%q no devolvió error", malo)
			}
		})
	}
}

// RF-53 (T-PC1-23): POS_TERMINAL elige la terminal de tarjeta (manual o falso).
func TestConfig_POS_TERMINAL(t *testing.T) {
	if config.TerminalManual != "manual" || config.TerminalFalsa != "falso" {
		t.Fatalf("constantes = %q, %q; quiero manual, falso", config.TerminalManual, config.TerminalFalsa)
	}
	datos := t.TempDir()
	validos := []struct{ valor, quiero string }{
		{"", "manual"},
		{"manual", "manual"},
		{"falso", "falso"},
	}
	for _, v := range validos {
		t.Run("acepta "+v.valor, func(t *testing.T) {
			c, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_TERMINAL": v.valor}))
			if err != nil {
				t.Fatalf("POS_TERMINAL=%q: %v", v.valor, err)
			}
			if c.Terminal != v.quiero {
				t.Errorf("POS_TERMINAL=%q → Terminal = %q; quiero %q", v.valor, c.Terminal, v.quiero)
			}
		})
	}
	for _, malo := range []string{"Manual", "FALSO", "mp", "payway", " falso"} {
		t.Run("rechaza "+malo, func(t *testing.T) {
			if _, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_TERMINAL": malo})); err == nil {
				t.Errorf("POS_TERMINAL=%q no devolvió error", malo)
			}
		})
	}
}

// RNF-07 (T-PC2-02): POS_MP elige el adaptador de Mercado Pago.
func TestConfig_POS_MP(t *testing.T) {
	if config.MPReal != "mercadopago" || config.MPFalso != "falso" {
		t.Fatalf("constantes = %q, %q; quiero mercadopago, falso", config.MPReal, config.MPFalso)
	}
	datos := t.TempDir()
	for _, v := range []struct{ valor, quiero string }{
		{"", "mercadopago"},
		{"mercadopago", "mercadopago"},
		{"falso", "falso"},
	} {
		t.Run("acepta "+v.valor, func(t *testing.T) {
			c, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_MP": v.valor}))
			if err != nil {
				t.Fatalf("POS_MP=%q: %v", v.valor, err)
			}
			if c.MP != v.quiero {
				t.Errorf("POS_MP=%q → MP = %q; quiero %q", v.valor, c.MP, v.quiero)
			}
		})
	}
	for _, malo := range []string{"MercadoPago", "FALSO", "mp", "apagado", " falso"} {
		t.Run("rechaza "+malo, func(t *testing.T) {
			if _, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_MP": malo})); err == nil {
				t.Errorf("POS_MP=%q no devolvió error", malo)
			}
		})
	}
}

// RF-25 @PC-4 HU-06 "Backup del Cierre Z en Drive" (T-PC4-03 a): POS_DRIVE elige el adaptador
// de Google Drive; `google` por defecto, `falso` en desarrollo y e2e; otro valor corta el arranque.
func TestConfig_POS_DRIVE(t *testing.T) {
	if config.DriveGoogle != "google" || config.DriveFalso != "falso" {
		t.Fatalf("constantes = %q, %q; quiero google, falso", config.DriveGoogle, config.DriveFalso)
	}
	datos := t.TempDir()
	for _, v := range []struct{ valor, quiero string }{
		{"", "google"},
		{"google", "google"},
		{"falso", "falso"},
	} {
		t.Run("acepta "+v.valor, func(t *testing.T) {
			c, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_DRIVE": v.valor}))
			if err != nil {
				t.Fatalf("POS_DRIVE=%q: %v", v.valor, err)
			}
			if c.Drive != v.quiero {
				t.Errorf("POS_DRIVE=%q → Drive = %q; quiero %q", v.valor, c.Drive, v.quiero)
			}
		})
	}
	for _, malo := range []string{"Google", "FALSO", "gdrive", "apagado", " falso"} {
		t.Run("rechaza "+malo, func(t *testing.T) {
			if _, err := config.Cargar(entorno(map[string]string{"POS_DIR_DATOS": datos, "POS_DRIVE": malo})); err == nil {
				t.Errorf("POS_DRIVE=%q no devolvió error", malo)
			}
		})
	}
}
