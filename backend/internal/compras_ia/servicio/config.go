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

	// Boletas (T-PC5-09, RF-41, RN-24).
	boletaConfianzaMin, boletaConfianzaMax = 1, 100
	boletaLecturasMin, boletaLecturasMax   = 1, 500

	// Quitar fondo (T-PC6-13, RF-56).
	fondoPorDiaMin, fondoPorDiaMax = 1, 500
	// Listas de corredores (T-PC6-01, RF-17, RN-24).
	listaConfianzaMin, listaConfianzaMax = 1, 100
	listaLecturasMin, listaLecturasMax   = 1, 500
)

// Borradores del asistente (T-PC6-09, RF-83): topes por pedido y por día.
const (
	etiquetasPedidoMin, etiquetasPedidoMax = 1, 50
	otrosPedidoMin, otrosPedidoMax         = 1, 3
	etiquetasDiaMin, etiquetasDiaMax       = 1, 500
	ofertasDiaMin, ofertasDiaMax           = 1, 50
)

// BorradoresConfig es el bloque asistente.borradores de config/ia.json. Es comparable.
type BorradoresConfig struct {
	EtiquetasPorPedido, OfertasPorPedido, BoletasPorPedido, ReposicionesPorPedido int
	EtiquetasPorDia, OfertasPorDia, ReposicionesPorDia                            int
}

// BorradoresPorDefecto son los valores del config/ia.json del repositorio.
func BorradoresPorDefecto() BorradoresConfig {
	return BorradoresConfig{
		EtiquetasPorPedido: 20, OfertasPorPedido: 1, BoletasPorPedido: 1, ReposicionesPorPedido: 1,
		EtiquetasPorDia: 100, OfertasPorDia: 5, ReposicionesPorDia: 5,
	}
}

type borradoresJSON struct {
	EtiquetasPorPedido    json.RawMessage `json:"etiquetas_por_pedido"`
	OfertasPorPedido      json.RawMessage `json:"ofertas_por_pedido"`
	BoletasPorPedido      json.RawMessage `json:"boletas_por_pedido"`
	ReposicionesPorPedido json.RawMessage `json:"reposiciones_por_pedido"`
	EtiquetasPorDia       json.RawMessage `json:"etiquetas_por_dia"`
	OfertasPorDia         json.RawMessage `json:"ofertas_por_dia"`
	ReposicionesPorDia    json.RawMessage `json:"reposiciones_por_dia"`
}

func (c *Config) leerBorradores(b json.RawMessage) error {
	if bytes.Equal(bytes.TrimSpace(b), []byte("null")) {
		return errors.New("asistente.borradores: tiene que ser un objeto")
	}
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var j borradoresJSON
	if err := dec.Decode(&j); err != nil {
		return fmt.Errorf("asistente.borradores: %w", err)
	}
	d := &c.Borradores
	for _, x := range []struct {
		raw      json.RawMessage
		destino  *int
		clave    string
		min, max int
	}{
		{j.EtiquetasPorPedido, &d.EtiquetasPorPedido, "etiquetas_por_pedido", etiquetasPedidoMin, etiquetasPedidoMax},
		{j.OfertasPorPedido, &d.OfertasPorPedido, "ofertas_por_pedido", otrosPedidoMin, otrosPedidoMax},
		{j.BoletasPorPedido, &d.BoletasPorPedido, "boletas_por_pedido", otrosPedidoMin, otrosPedidoMax},
		{j.ReposicionesPorPedido, &d.ReposicionesPorPedido, "reposiciones_por_pedido", otrosPedidoMin, otrosPedidoMax},
		{j.EtiquetasPorDia, &d.EtiquetasPorDia, "etiquetas_por_dia", etiquetasDiaMin, etiquetasDiaMax},
		{j.OfertasPorDia, &d.OfertasPorDia, "ofertas_por_dia", ofertasDiaMin, ofertasDiaMax},
		{j.ReposicionesPorDia, &d.ReposicionesPorDia, "reposiciones_por_dia", ofertasDiaMin, ofertasDiaMax},
	} {
		n, err := opcionalEntero(x.raw, *x.destino, "asistente.borradores."+x.clave)
		if err != nil {
			return err
		}
		if n < x.min || n > x.max {
			return fmt.Errorf("asistente.borradores.%s fuera de %d a %d", x.clave, x.min, x.max)
		}
		*x.destino = n
	}
	return nil
}

var modeloImagenRe = regexp.MustCompile(`^[a-z0-9.-]{1,64}$`)

// Config es la configuración de la IA (config/ia.json). Es comparable.
type Config struct {
	Modelo          string
	Endpoint        string
	APIRevision     string
	Lote            int
	TimeoutSegundos int
	MaxOutputTokens int
	// ListaMaxOutputTokens: tope de salida de la lectura de listas (RF-17), que son mucho más largas.
	ListaMaxOutputTokens int
	ModeloImagen         string           // RF-56; opcional en ia.json
	Borradores           BorradoresConfig // asistente.borradores (RF-83)
	CupoDiario           int              // consultas del asistente por día local (RN-24); bloque opcional "asistente"

	// BoletaConfianzaMinima: bajo este valor (1 a 100) una línea leída es dudosa.
	BoletaConfianzaMinima int
	// BoletaLecturasPorDia: tope de lecturas de boleta por día local (1 a 500).
	BoletaLecturasPorDia int
	// FotoQuitarFondoPorDia: tope de «Quitar fondo» por día local (1 a 500).
	FotoQuitarFondoPorDia int

	// ListaConfianzaMinima: bajo este valor (1 a 100) una línea de lista leída es dudosa.
	ListaConfianzaMinima int
	// ListaLecturasPorDia: tope de lecturas de listas por día local (1 a 500).
	ListaLecturasPorDia int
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
		Borradores:      BorradoresPorDefecto(),

		BoletaConfianzaMinima: 80,
		BoletaLecturasPorDia:  30,

		FotoQuitarFondoPorDia: 30,
		ListaConfianzaMinima:  80,
		ListaLecturasPorDia:   30,
		ListaMaxOutputTokens:  tokensMax,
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

	// RawMessage distingue ausente (nil) de null.
	BoletaConfianzaMinima json.RawMessage `json:"boleta_confianza_minima"`
	BoletaLecturasPorDia  json.RawMessage `json:"boleta_lecturas_por_dia"`

	FotoQuitarFondoPorDia json.RawMessage `json:"foto_quitar_fondo_por_dia"`
	ListaConfianzaMinima  json.RawMessage `json:"lista_confianza_minima"`
	ListaLecturasPorDia   json.RawMessage `json:"lista_lecturas_por_dia"`
	ListaMaxOutputTokens  json.RawMessage `json:"lista_max_output_tokens"`
}

type asistenteJSON struct {
	CupoDiario json.RawMessage `json:"cupo_diario"`
	Borradores json.RawMessage `json:"borradores"`
}

// opcionalEntero lee un entero opcional: ausente = def; null o no entero = error.
func opcionalEntero(raw json.RawMessage, def int, campo string) (int, error) {
	if raw == nil {
		return def, nil
	}
	var v int
	if err := json.Unmarshal(raw, &v); err != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return 0, fmt.Errorf("%s tiene que ser un entero", campo)
	}
	return v, nil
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
		Borradores:      BorradoresPorDefecto(),

		BoletaConfianzaMinima: ConfigPorDefecto().BoletaConfianzaMinima,
		BoletaLecturasPorDia:  ConfigPorDefecto().BoletaLecturasPorDia,

		FotoQuitarFondoPorDia: ConfigPorDefecto().FotoQuitarFondoPorDia,
		ListaConfianzaMinima:  ConfigPorDefecto().ListaConfianzaMinima,
		ListaLecturasPorDia:   ConfigPorDefecto().ListaLecturasPorDia,
		ListaMaxOutputTokens:  ConfigPorDefecto().ListaMaxOutputTokens,
	}
	if cj.Asistente != nil {
		if err := c.leerAsistente(cj.Asistente); err != nil {
			return Config{}, fmt.Errorf("config ia %s: %w", ruta, err)
		}
	}
	if cj.ModeloImagen != nil {
		c.ModeloImagen = *cj.ModeloImagen
	}
	var errB error
	if c.BoletaConfianzaMinima, errB = opcionalEntero(cj.BoletaConfianzaMinima, c.BoletaConfianzaMinima, "boleta_confianza_minima"); errB != nil {
		return Config{}, fmt.Errorf("config ia %s: %w", ruta, errB)
	}
	if c.BoletaLecturasPorDia, errB = opcionalEntero(cj.BoletaLecturasPorDia, c.BoletaLecturasPorDia, "boleta_lecturas_por_dia"); errB != nil {
		return Config{}, fmt.Errorf("config ia %s: %w", ruta, errB)
	}
	if c.FotoQuitarFondoPorDia, errB = opcionalEntero(cj.FotoQuitarFondoPorDia, c.FotoQuitarFondoPorDia, "foto_quitar_fondo_por_dia"); errB != nil {
		return Config{}, fmt.Errorf("config ia %s: %w", ruta, errB)
	}
	if c.ListaConfianzaMinima, errB = opcionalEntero(cj.ListaConfianzaMinima, c.ListaConfianzaMinima, "lista_confianza_minima"); errB != nil {
		return Config{}, fmt.Errorf("config ia %s: %w", ruta, errB)
	}
	if c.ListaLecturasPorDia, errB = opcionalEntero(cj.ListaLecturasPorDia, c.ListaLecturasPorDia, "lista_lecturas_por_dia"); errB != nil {
		return Config{}, fmt.Errorf("config ia %s: %w", ruta, errB)
	}
	if c.ListaMaxOutputTokens, errB = opcionalEntero(cj.ListaMaxOutputTokens, c.ListaMaxOutputTokens, "lista_max_output_tokens"); errB != nil {
		return Config{}, fmt.Errorf("config ia %s: %w", ruta, errB)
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
	if a.Borradores != nil {
		return c.leerBorradores(a.Borradores)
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
	case c.BoletaConfianzaMinima < boletaConfianzaMin || c.BoletaConfianzaMinima > boletaConfianzaMax:
		return fmt.Errorf("boleta_confianza_minima fuera de %d a %d", boletaConfianzaMin, boletaConfianzaMax)
	case c.BoletaLecturasPorDia < boletaLecturasMin || c.BoletaLecturasPorDia > boletaLecturasMax:
		return fmt.Errorf("boleta_lecturas_por_dia fuera de %d a %d", boletaLecturasMin, boletaLecturasMax)
	case c.FotoQuitarFondoPorDia < fondoPorDiaMin || c.FotoQuitarFondoPorDia > fondoPorDiaMax:
		return fmt.Errorf("foto_quitar_fondo_por_dia fuera de %d a %d", fondoPorDiaMin, fondoPorDiaMax)
	case c.ListaConfianzaMinima < listaConfianzaMin || c.ListaConfianzaMinima > listaConfianzaMax:
		return fmt.Errorf("lista_confianza_minima fuera de %d a %d", listaConfianzaMin, listaConfianzaMax)
	case c.ListaLecturasPorDia < listaLecturasMin || c.ListaLecturasPorDia > listaLecturasMax:
		return fmt.Errorf("lista_lecturas_por_dia fuera de %d a %d", listaLecturasMin, listaLecturasMax)
	case c.ListaMaxOutputTokens < tokensMin || c.ListaMaxOutputTokens > tokensMax:
		return fmt.Errorf("lista_max_output_tokens fuera de %d a %d", tokensMin, tokensMax)
	case c.MaxOutputTokens < tokensMin || c.MaxOutputTokens > tokensMax:
		return fmt.Errorf("max_output_tokens fuera de %d a %d", tokensMin, tokensMax)
	}
	return nil
}
