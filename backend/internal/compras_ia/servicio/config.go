package servicio

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"regexp"
	"strings"
)

// Topes de config/ia.json (plan T-PC1-07, "Datos").
const (
	loteMin, loteMax       = 1, 100
	timeoutMin, timeoutMax = 5, 300
	tokensMin, tokensMax   = 256, 65536
	cupoMin, cupoMax       = 1, 200 // asistente.cupo_diario (RN-24)
)

var modeloImagenRe = regexp.MustCompile(`^[a-z0-9.-]{1,64}$`)

// Config es la configuración de la IA (config/ia.json). Es comparable.
type Config struct {
	Modelo          string
	Endpoint        string
	APIRevision     string
	Lote            int
	TimeoutSegundos int
	MaxOutputTokens int
	ModeloImagen    string // RF-56; opcional en ia.json
	CupoDiario      int    // consultas del asistente por día local (RN-24); bloque opcional "asistente"
}

// ConfigPorDefecto son los valores del config/ia.json del repositorio.
func ConfigPorDefecto() Config {
	return Config{
		Modelo:          "gemini-3.5-flash-lite",
		Endpoint:        "https://generativelanguage.googleapis.com/v1beta/interactions",
		APIRevision:     "2026-05-20",
		Lote:            50,
		TimeoutSegundos: 60,
		MaxOutputTokens: 8192,
		ModeloImagen:    "gemini-nano-banana-3",
		CupoDiario:      30,
	}
}

// configJSON usa punteros para distinguir un campo que falta o es null.
type configJSON struct {
	Modelo          *string `json:"modelo"`
	Endpoint        *string `json:"endpoint"`
	APIRevision     *string `json:"api_revision"`
	Lote            *int    `json:"lote"`
	TimeoutSegundos *int    `json:"timeout_segundos"`
	MaxOutputTokens *int    `json:"max_output_tokens"`
	ModeloImagen    *string `json:"modelo_imagen"`
	// Asistente es el bloque opcional; "null" se distingue de la ausencia.
	Asistente json.RawMessage `json:"asistente"`
}

type asistenteJSON struct {
	CupoDiario json.RawMessage `json:"cupo_diario"`
}

// CargarConfig lee config/ia.json. Sin archivo, devuelve ConfigPorDefecto.
// La carga es estricta: un campo desconocido, faltante o null, un valor
// fuera de tope o datos después del objeto dan error.
func CargarConfig(ruta string) (Config, error) {
	b, err := os.ReadFile(ruta)
	if errors.Is(err, fs.ErrNotExist) {
		return ConfigPorDefecto(), nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("config ia: %w", err)
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var cj configJSON
	if err := dec.Decode(&cj); err != nil {
		return Config{}, fmt.Errorf("config ia %s: %w", ruta, err)
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return Config{}, fmt.Errorf("config ia %s: datos después del objeto", ruta)
	}
	if cj.Modelo == nil || cj.Endpoint == nil || cj.APIRevision == nil ||
		cj.Lote == nil || cj.TimeoutSegundos == nil || cj.MaxOutputTokens == nil {
		return Config{}, fmt.Errorf("config ia %s: faltan campos o hay campos nulos", ruta)
	}
	c := Config{
		Modelo:          *cj.Modelo,
		Endpoint:        *cj.Endpoint,
		APIRevision:     *cj.APIRevision,
		Lote:            *cj.Lote,
		TimeoutSegundos: *cj.TimeoutSegundos,
		MaxOutputTokens: *cj.MaxOutputTokens,
		ModeloImagen:    ConfigPorDefecto().ModeloImagen,
		CupoDiario:      ConfigPorDefecto().CupoDiario,
	}
	if cj.Asistente != nil {
		if err := c.leerAsistente(cj.Asistente); err != nil {
			return Config{}, fmt.Errorf("config ia %s: %w", ruta, err)
		}
	}
	if cj.ModeloImagen != nil {
		c.ModeloImagen = *cj.ModeloImagen
	}
	if err := c.validar(); err != nil {
		return Config{}, fmt.Errorf("config ia %s: %w", ruta, err)
	}
	return c, nil
}

func (c *Config) leerAsistente(b json.RawMessage) error {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var a asistenteJSON
	if err := dec.Decode(&a); err != nil {
		return fmt.Errorf("asistente: %w", err)
	}
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		return errors.New("asistente: tiene que ser un objeto")
	}
	if a.CupoDiario != nil {
		var n int // un null, un decimal o un texto no entran en un int
		if bytes.Equal(bytes.TrimSpace(a.CupoDiario), []byte("null")) || json.Unmarshal(a.CupoDiario, &n) != nil {
			return errors.New("asistente.cupo_diario tiene que ser un entero")
		}
		c.CupoDiario = n
	}
	return nil
}

func (c Config) validar() error {
	switch {
	case strings.TrimSpace(c.Modelo) == "":
		return errors.New("modelo vacío")
	case !modeloImagenRe.MatchString(c.ModeloImagen):
		return errors.New("modelo_imagen no es válido")
	case c.CupoDiario < cupoMin || c.CupoDiario > cupoMax:
		return fmt.Errorf("asistente.cupo_diario fuera de %d a %d", cupoMin, cupoMax)
	case strings.TrimSpace(c.APIRevision) == "":
		return errors.New("api_revision vacía")
	case !strings.HasPrefix(c.Endpoint, "https://") || len(c.Endpoint) == len("https://"):
		return errors.New("endpoint tiene que empezar con https://")
	case c.Lote < loteMin || c.Lote > loteMax:
		return fmt.Errorf("lote fuera de %d a %d", loteMin, loteMax)
	case c.TimeoutSegundos < timeoutMin || c.TimeoutSegundos > timeoutMax:
		return fmt.Errorf("timeout_segundos fuera de %d a %d", timeoutMin, timeoutMax)
	case c.MaxOutputTokens < tokensMin || c.MaxOutputTokens > tokensMax:
		return fmt.Errorf("max_output_tokens fuera de %d a %d", tokensMin, tokensMax)
	}
	return nil
}
