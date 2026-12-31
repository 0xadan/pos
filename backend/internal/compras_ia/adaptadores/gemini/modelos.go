package gemini

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

// Lista y prueba de modelos (T-NUE-156). La lista es GET …/v1beta/models del mismo host que Interactions
// (ai.google.dev/api/models): {"models":[{"name":"models/…","displayName":…,
// "supportedGenerationMethods":[…]}],"nextPageToken":…}. El recurso no dice qué modelo acepta
// Interactions, funciones ni salida de imagen, así que se filtra por familia y nombre, y la última
// palabra la tiene la prueba.

var _ dominio.ProveedorModelos = (*Cliente)(nil)

// maxPaginasModelos acota la paginación (la API devuelve hasta 1000 por página).
const maxPaginasModelos = 3

// familiasSinUso son variantes que no sirven para texto ni para «Quitar fondo».
var familiasSinUso = []string{"tts", "transcribe", "live", "audio", "embedding", "robotics", "omni", "computer-use", "research"}

// ListarModelos pide la lista (sin reintentos, 1 MiB por página) y deja solo los que el adaptador puede usar.
func (c *Cliente) ListarModelos(ctx context.Context, clave registro.Secreto) ([]dominio.ModeloDisponible, error) {
	u, err := url.Parse(c.cfg.Endpoint)
	if err != nil {
		c.logger.Error("ia: endpoint inválido")
		return nil, dominio.ErrLLMNoDisponible
	}
	u.Path = path.Join(path.Dir(u.Path), "models")
	out := []dominio.ModeloDisponible{}
	visto := map[string]bool{}
	pagina := ""
	for range maxPaginasModelos {
		q := url.Values{"pageSize": {"1000"}}
		if pagina != "" {
			q.Set("pageToken", pagina)
		}
		u.RawQuery = q.Encode()
		crudo, err := c.pedirLista(ctx, clave, u.String())
		if err != nil {
			return nil, err
		}
		var r struct {
			Models []struct {
				Name        string   `json:"name"`
				DisplayName string   `json:"displayName"`
				Methods     []string `json:"supportedGenerationMethods"`
			} `json:"models"`
			NextPageToken string `json:"nextPageToken"`
		}
		if json.Unmarshal(crudo, &r) != nil {
			return nil, dominio.ErrLLMRespuestaInvalida
		}
		for _, m := range r.Models {
			id := strings.TrimPrefix(m.Name, "models/")
			texto, imagen := usosDe(id, m.Methods)
			if visto[id] || dominio.ValidarModelo(id) != nil || (!texto && !imagen) {
				continue
			}
			visto[id] = true
			nombre := []rune(m.DisplayName)
			if len(nombre) == 0 {
				nombre = []rune(id)
			}
			out = append(out, dominio.ModeloDisponible{ID: id, Nombre: string(nombre[:min(len(nombre), 80)]), Texto: texto, Imagen: imagen})
		}
		if pagina = r.NextPageToken; pagina == "" {
			break
		}
	}
	return out, nil
}

// usosDe decide para qué sirve un modelo por lo que informa la lista y por su nombre.
func usosDe(id string, metodos []string) (texto, imagen bool) {
	genera := false
	for _, m := range metodos {
		genera = genera || m == "generateContent" || m == "createInteraction"
	}
	if !genera {
		return false, false
	}
	for _, f := range familiasSinUso {
		if strings.Contains(id, f) {
			return false, false
		}
	}
	if strings.Contains(id, "image") || strings.Contains(id, "banana") {
		return false, true
	}
	return strings.HasPrefix(id, "gemini-"), false
}

// pedirLista es el único GET a Gemini: mismas reglas que enviar.
func (c *Cliente) pedirLista(ctx context.Context, clave registro.Secreto, direccion string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, direccion, nil)
	if err != nil {
		c.logger.Error("ia: endpoint inválido")
		return nil, dominio.ErrLLMNoDisponible
	}
	req.Header.Set("x-goog-api-key", string(clave))
	resp, err := c.http.Do(req)
	if err != nil {
		c.logger.Warn("ia: no se pudo conectar", "plazo_vencido", errors.Is(err, context.DeadlineExceeded))
		return nil, dominio.ErrLLMNoDisponible
	}
	defer resp.Body.Close()
	crudo, errLeer := io.ReadAll(io.LimitReader(resp.Body, maxRespuesta+1))
	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return nil, dominio.ErrLLMClaveRechazada
	case resp.StatusCode == http.StatusBadRequest && errLeer == nil && claveInvalida(crudo):
		return nil, dominio.ErrLLMClaveRechazada
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		c.logger.Warn("ia: respuesta HTTP inesperada", "estado_http", resp.StatusCode)
		return nil, dominio.ErrLLMNoDisponible
	case errLeer != nil:
		return nil, dominio.ErrLLMNoDisponible
	case len(crudo) > maxRespuesta:
		return nil, dominio.ErrLLMRespuestaInvalida
	}
	return crudo, nil
}

// ProbarModelo manda dos pedidos mínimos, sin ningún dato del local, con la misma forma que usa el sistema:
// uno con una función (el asistente) y otro con salida estructurada (las lecturas y las categorías).
func (c *Cliente) ProbarModelo(ctx context.Context, clave registro.Secreto, modelo string) error {
	turno, err := c.armarCuerpoTurno(dominio.PedidoTurno{
		Modelo:      modelo,
		Instruccion: "Es una prueba. Llamá a la función prueba.",
		Historial:   []dominio.Entrada{{Tipo: dominio.EntradaDueno, Texto: "Probá."}},
		Herramientas: []dominio.Declaracion{{Nombre: "prueba", Descripcion: "Función de prueba.",
			Parametros: []dominio.Parametro{{Nombre: "numero", Tipo: dominio.TipoEntero, Min: 1, Max: 9}}}},
	})
	if err != nil {
		return dominio.ErrLLMNoDisponible
	}
	crudo, err := c.probar(ctx, clave, turno)
	if err != nil {
		return err
	}
	if r, err := leerTurno(crudo); err != nil {
		return dominio.ErrModeloNoSirve
	} else if len(r.Llamadas) == 0 {
		return dominio.ErrModeloNoSirve
	}

	esquema := map[string]any{"type": "object", "properties": map[string]any{"ok": map[string]any{"type": "boolean"}},
		"required": []string{"ok"}, "additionalProperties": false}
	cuerpo, err := json.Marshal(pedido{
		Model: modelo, Store: false, SystemInstruction: "Es una prueba.", Input: `Respondé {"ok": true}.`,
		// El tope más alto que pide el sistema (las listas): un modelo que no lo acepte no sirve.
		GenerationConfig: generationConfig{ThinkingLevel: "minimal", MaxOutputTokens: max(c.cfg.MaxOutputTokens, c.cfg.ListaMaxOutputTokens)},
		ResponseFormat:   responseFormat{Type: "text", MimeType: "application/json", Schema: esquema},
	})
	if err != nil {
		return dominio.ErrLLMNoDisponible
	}
	if crudo, err = c.probar(ctx, clave, cuerpo); err != nil {
		return err
	}
	r, err := leerTurno(crudo)
	var salida struct {
		OK *bool `json:"ok"`
	}
	if err != nil || json.Unmarshal([]byte(r.Texto), &salida) != nil || salida.OK == nil {
		return dominio.ErrModeloNoSirve
	}
	return nil
}

// probar manda un pedido de prueba y distingue un modelo que no está o no sirve de no poder probarlo.
func (c *Cliente) probar(ctx context.Context, clave registro.Secreto, cuerpo []byte) ([]byte, error) {
	crudo, estado, err := c.enviarConEstado(ctx, clave, cuerpo, maxRespuesta)
	switch {
	case errors.Is(err, dominio.ErrLLMClaveRechazada):
		return nil, err
	case estado == http.StatusNotFound:
		return nil, dominio.ErrModeloNoExiste
	case estado == http.StatusBadRequest:
		return nil, dominio.ErrModeloNoSirve
	case estado == http.StatusTooManyRequests:
		return nil, dominio.ErrModeloSinCupo
	}
	return crudo, err
}
