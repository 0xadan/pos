// Package config carga la configuración del servidor desde variables POS_*.
package config

import (
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
)

// DirDatosProduccion es la carpeta de datos por defecto en producción.
const DirDatosProduccion = "/var/lib/pos"

// DireccionPorDefecto es la dirección de escucha por defecto (RNF-04: solo 127.0.0.1).
const DireccionPorDefecto = "127.0.0.1:7070"

// hostPermitido es el único host en el que escucha el backend en la fase PC.
const hostPermitido = "127.0.0.1"

// Config es la configuración tipada del servidor.
type Config struct {
	DirDatos    string
	DirConfig   string
	DirSecretos string
	DirBackups  string
	Direccion   string
	LogFormato  string // "json" | "texto"
	LogNivel    slog.Level
	LLM         string // adaptador del LLM: "gemini" (por defecto) | "falso"
	Impresora   string // ruta absoluta del dispositivo (por defecto ImpresoraPorDefecto) | "falso"
	EAN         string // consultor de códigos de barras (POS_EAN): "openfoodfacts" (por defecto) | "falso" | "apagado"
	Terminal    string // terminal de tarjeta (POS_TERMINAL): "manual" (por defecto) | "falso"
	MP          string // Mercado Pago (POS_MP): "mercadopago" (por defecto) | "falso"
	Drive       string // Google Drive (POS_DRIVE): "google" (por defecto) | "falso"

	// Entrada de celulares (T-AND1-01). Los dos primeros vacíos = apagada.
	OrigenRemoto    string // POS_ORIGEN_REMOTO: "https://<pc>.<red>.ts.net" (http://127.0.0.1:<puerto> en desarrollo)
	DireccionRemota string // POS_DIRECCION_REMOTA: 127.0.0.1:<puerto>
	MotivoRemoto    string // por qué quedó apagada, si algún valor es malo
}

// Cargar lee la configuración con getenv (os.Getenv en producción).
// Una variable vacía cuenta como no definida. No crea carpetas.
func Cargar(getenv func(string) string) (Config, error) {
	leer := func(clave, porDefecto string) string {
		if v := getenv(clave); v != "" {
			return v
		}
		return porDefecto
	}

	c := Config{
		DirDatos:   leer("POS_DIR_DATOS", DirDatosProduccion),
		Direccion:  leer("POS_DIRECCION", DireccionPorDefecto),
		LogFormato: leer("POS_LOG_FORMATO", "json"),
	}
	c.DirConfig = leer("POS_DIR_CONFIG", filepath.Join(c.DirDatos, "config"))
	c.DirSecretos = leer("POS_DIR_SECRETOS", filepath.Join(c.DirDatos, "secretos"))
	c.DirBackups = leer("POS_DIR_BACKUPS", filepath.Join(c.DirDatos, "backups"))

	for _, r := range []struct{ variable, ruta string }{
		{"POS_DIR_DATOS", c.DirDatos},
		{"POS_DIR_CONFIG", c.DirConfig},
		{"POS_DIR_SECRETOS", c.DirSecretos},
		{"POS_DIR_BACKUPS", c.DirBackups},
	} {
		if !filepath.IsAbs(r.ruta) {
			return Config{}, fmt.Errorf("%s tiene que ser una ruta absoluta: %q", r.variable, r.ruta)
		}
	}

	if err := ValidarDireccion(c.Direccion); err != nil {
		return Config{}, fmt.Errorf("POS_DIRECCION: %w", err)
	}

	switch c.LogFormato {
	case "json", "texto":
	default:
		return Config{}, fmt.Errorf("POS_LOG_FORMATO desconocido: %q (json o texto)", c.LogFormato)
	}

	switch nivel := leer("POS_LOG_NIVEL", "info"); nivel {
	case "debug":
		c.LogNivel = slog.LevelDebug
	case "info":
		c.LogNivel = slog.LevelInfo
	case "warn":
		c.LogNivel = slog.LevelWarn
	case "error":
		c.LogNivel = slog.LevelError
	default:
		return Config{}, fmt.Errorf("POS_LOG_NIVEL desconocido: %q (debug, info, warn o error)", nivel)
	}

	switch c.LLM = leer("POS_LLM", LLMGemini); c.LLM {
	case LLMGemini, LLMFalso:
	default:
		return Config{}, fmt.Errorf("POS_LLM desconocido: %q (gemini o falso)", c.LLM)
	}

	c.Impresora = leer("POS_IMPRESORA", ImpresoraPorDefecto)
	if c.Impresora != ImpresoraFalsa && !filepath.IsAbs(c.Impresora) {
		return Config{}, fmt.Errorf("POS_IMPRESORA tiene que ser una ruta absoluta o %q: %q", ImpresoraFalsa, c.Impresora)
	}

	switch c.EAN = leer("POS_EAN", EANOpenFoodFacts); c.EAN {
	case EANOpenFoodFacts, EANFalso, EANApagado:
	default:
		return Config{}, fmt.Errorf("POS_EAN desconocido: %q (openfoodfacts, falso o apagado)", c.EAN)
	}

	switch c.Terminal = leer("POS_TERMINAL", TerminalManual); c.Terminal {
	case TerminalManual, TerminalFalsa:
	default:
		return Config{}, fmt.Errorf("POS_TERMINAL desconocido: %q (manual o falso)", c.Terminal)
	}

	switch c.MP = leer("POS_MP", MPReal); c.MP {
	case MPReal, MPFalso:
	default:
		return Config{}, fmt.Errorf("POS_MP desconocido: %q (mercadopago o falso)", c.MP)
	}

	switch c.Drive = leer("POS_DRIVE", DriveGoogle); c.Drive {
	case DriveGoogle, DriveFalso:
	default:
		return Config{}, fmt.Errorf("POS_DRIVE desconocido: %q (google o falso)", c.Drive)
	}

	c.cargarRemoto(getenv("POS_ORIGEN_REMOTO"), leer("POS_DIRECCION_REMOTA", DireccionRemotaPorDefecto))

	return c, nil
}

// DireccionRemotaPorDefecto es donde escucha la entrada de celulares, detrás de `tailscale serve`.
const DireccionRemotaPorDefecto = "127.0.0.1:7071"

// cargarRemoto enciende la entrada de celulares si los dos valores sirven. Un valor malo la deja apagada con su motivo
// y nunca corta el arranque: la caja no depende de esto (RNF-04).
func (c *Config) cargarRemoto(origen, direccion string) {
	if origen == "" {
		return
	}
	if err := validarOrigenRemoto(origen); err != nil {
		c.MotivoRemoto = "POS_ORIGEN_REMOTO: " + err.Error()
		return
	}
	if err := ValidarDireccion(direccion); err != nil {
		c.MotivoRemoto = "POS_DIRECCION_REMOTA: " + err.Error()
		return
	}
	if mismoPuerto(direccion, c.Direccion) {
		c.MotivoRemoto = fmt.Sprintf("POS_DIRECCION_REMOTA %q es la de la caja", direccion)
		return
	}
	c.OrigenRemoto, c.DireccionRemota = origen, direccion
}

// validarOrigenRemoto exige el origen tal como lo manda el navegador (se compara texto contra texto): esquema y host en
// minúsculas, sin ruta ni el puerto por defecto. "http" vale solo para 127.0.0.1 con puerto (desarrollo y e2e).
func validarOrigenRemoto(origen string) error {
	u, err := url.Parse(origen)
	if err != nil || u.Hostname() == "" || u.User != nil || origen != u.Scheme+"://"+u.Host ||
		origen != strings.ToLower(origen) || strings.HasSuffix(u.Host, ":") {
		return fmt.Errorf("origen inválido %q: va como https://equipo.red.ts.net, sin ruta", origen)
	}
	switch {
	case u.Scheme == "https" && u.Port() != "443":
		return nil
	case u.Scheme == "http" && u.Hostname() == hostPermitido && u.Port() != "" && u.Port() != "80":
		return nil
	}
	return fmt.Errorf("origen %q: tiene que ser https (http solo en %s con puerto), sin el puerto por defecto",
		origen, hostPermitido)
}

// mismoPuerto compara dos direcciones ya válidas. El puerto 0 (cualquiera libre) nunca choca.
func mismoPuerto(a, b string) bool {
	_, pa, _ := net.SplitHostPort(a)
	_, pb, _ := net.SplitHostPort(b)
	na, _ := strconv.Atoi(pa)
	nb, _ := strconv.Atoi(pb)
	return na != 0 && na == nb
}

// Consultor de códigos de barras (POS_EAN, T-PC1-20, RF-12).
const (
	EANOpenFoodFacts = "openfoodfacts"
	EANFalso         = "falso"
	EANApagado       = "apagado"
)

// Impresora (POS_IMPRESORA, T-PC1-17): la regla udev de la Epson o la falsa
// (FakeImpresora, archivo en la carpeta de datos).
const (
	ImpresoraPorDefecto = "/dev/epson-pos"
	ImpresoraFalsa      = "falso"
)

// Adaptadores del LLM (POS_LLM).
const (
	LLMGemini = "gemini"
	LLMFalso  = "falso"
)

// Terminal de tarjeta (POS_TERMINAL, T-PC1-23, RF-53).
const (
	TerminalManual = "manual"
	TerminalFalsa  = "falso"
)

// Google Drive (POS_DRIVE, T-PC4-03, RF-25).
const (
	DriveGoogle = "google"
	DriveFalso  = "falso"
)

// Mercado Pago (POS_MP, T-PC2-02, RF-07).
const (
	MPReal  = "mercadopago"
	MPFalso = "falso"
)

// ValidarDireccion exige host exactamente 127.0.0.1 y un puerto entre 0 y 65535 (RNF-04).
func ValidarDireccion(direccion string) error {
	host, puerto, err := net.SplitHostPort(direccion)
	if err != nil {
		return fmt.Errorf("dirección inválida %q: %w", direccion, err)
	}
	if host != hostPermitido {
		return fmt.Errorf("dirección %q: el backend escucha solo en %s", direccion, hostPermitido)
	}
	n, err := strconv.Atoi(puerto)
	if err != nil || n < 0 || n > 65535 {
		return fmt.Errorf("dirección %q: puerto inválido", direccion)
	}
	return nil
}
