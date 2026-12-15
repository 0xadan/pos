package gemini

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

// Conversador sobre Interactions con function calling sin estado (RF-82, RN-24,
// ADR 0059): store:false, tools de tipo function, pasos function_call del modelo
// y function_result con call_id. Los pasos del modelo se reenvían tal cual
// (firmas de pensamiento). Mismas reglas que SugerirCategorias: la clave solo
// va en x-goog-api-key, sin redirecciones ni reintentos, 1 MiB, y los errores son
// las sentinelas del dominio, sin cuerpo ni cabeceras.

var _ dominio.Conversador = (*Cliente)(nil)

// maxLlamadasPorTurno acota las funciones que se aceptan de una respuesta.
const maxLlamadasPorTurno = 16

type paso struct {
	Type    string         `json:"type"`
	Content []contenidoTxt `json:"content,omitempty"`
	Name    string         `json:"name,omitempty"`
	CallID  string         `json:"call_id,omitempty"`
	Result  []contenidoTxt `json:"result,omitempty"`
}

type contenidoTxt struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type herramientaJSON struct {
	Type        string         `json:"type"`
	Name        string         `json:"name"`
	Description string         `json:"description"`
	Parameters  map[string]any `json:"parameters"`
}

type pedidoTurno struct {
	Model             string            `json:"model"`
	Store             bool              `json:"store"`
	SystemInstruction string            `json:"system_instruction"`
	Input             []json.RawMessage `json:"input"`
	Tools             []herramientaJSON `json:"tools"`
	GenerationConfig  generationConfig  `json:"generation_config"`
}

func parametrosJSON(ps []dominio.Parametro) map[string]any {
	props := make(map[string]any, len(ps))
	req := []string{}
	for _, p := range ps {
		var d map[string]any
		switch p.Tipo {
		case dominio.TipoEntero:
			d = map[string]any{"type": "integer", "minimum": p.Min, "maximum": p.Max}
		case dominio.TipoFecha:
			d = map[string]any{"type": "string", "description": "fecha AAAA-MM-DD"}
		default:
			d = map[string]any{"type": "string", "maxLength": dominio.MaxTextoArgumento}
		}
		if p.Descripcion != "" {
			if prev, ok := d["description"].(string); ok {
				d["description"] = p.Descripcion + " (" + prev + ")"
			} else {
				d["description"] = p.Descripcion
			}
		}
		props[p.Nombre] = d
		if p.Obligatorio {
			req = append(req, p.Nombre)
		}
	}
	return map[string]any{"type": "object", "properties": props, "required": req, "additionalProperties": false}
}

func texto(t string) []contenidoTxt { return []contenidoTxt{{Type: "text", Text: t}} }

// armarCuerpoTurno serializa el pedido de un turno.
func (c *Cliente) armarCuerpoTurno(p dominio.PedidoTurno) ([]byte, error) {
	in := make([]json.RawMessage, 0, len(p.Historial))
	agregar := func(v any) error {
		b, err := json.Marshal(v)
		if err != nil {
			return err
		}
		in = append(in, b)
		return nil
	}
	for _, e := range p.Historial {
		var err error
		switch e.Tipo {
		case dominio.EntradaDueno:
			err = agregar(paso{Type: "user_input", Content: texto(e.Texto)})
		case dominio.EntradaAsistente:
			err = agregar(paso{Type: "model_output", Content: texto(e.Texto)})
		case dominio.EntradaPasosModelo:
			var pasos []json.RawMessage
			if err = json.Unmarshal(e.Crudo, &pasos); err == nil {
				in = append(in, pasos...)
			}
		case dominio.EntradaResultado:
			err = agregar(paso{Type: "function_result", Name: e.Nombre, CallID: e.CallID, Result: texto(string(e.JSON))})
		default:
			err = errors.New("entrada desconocida")
		}
		if err != nil {
			return nil, err
		}
	}
	tools := make([]herramientaJSON, 0, len(p.Herramientas))
	for _, d := range p.Herramientas {
		tools = append(tools, herramientaJSON{Type: "function", Name: d.Nombre, Description: d.Descripcion, Parameters: parametrosJSON(d.Parametros)})
	}
	return json.Marshal(pedidoTurno{
		Model:             c.cfg.Modelo,
		Store:             false,
		SystemInstruction: p.Instruccion,
		Input:             in,
		Tools:             tools,
		GenerationConfig:  generationConfig{ThinkingLevel: "minimal", MaxOutputTokens: c.cfg.MaxOutputTokens},
	})
}

// Turno manda un turno (sin reintentos). Errores: dominio.ErrLLMClaveRechazada,
// ErrLLMNoDisponible o ErrLLMRespuestaInvalida, sin envolver nada de la respuesta.
func (c *Cliente) Turno(ctx context.Context, clave registro.Secreto, p dominio.PedidoTurno) (dominio.RespuestaTurno, error) {
	cuerpo, err := c.armarCuerpoTurno(p)
	if err != nil {
		c.logger.Error("ia: no se pudo armar el turno")
		return dominio.RespuestaTurno{}, dominio.ErrLLMNoDisponible
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.Endpoint, io.NopCloser(bytes.NewReader(cuerpo)))
	if err != nil {
		c.logger.Error("ia: endpoint inválido")
		return dominio.RespuestaTurno{}, dominio.ErrLLMNoDisponible
	}
	req.ContentLength = int64(len(cuerpo))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Api-Revision", c.cfg.APIRevision)
	req.Header.Set("x-goog-api-key", string(clave))

	resp, err := c.http.Do(req)
	if err != nil {
		c.logger.Warn("ia: no se pudo conectar", "plazo_vencido", errors.Is(err, context.DeadlineExceeded))
		return dominio.RespuestaTurno{}, dominio.ErrLLMNoDisponible
	}
	defer resp.Body.Close()
	crudo, errLeer := io.ReadAll(io.LimitReader(resp.Body, maxRespuesta+1))

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return dominio.RespuestaTurno{}, dominio.ErrLLMClaveRechazada
	case resp.StatusCode == http.StatusBadRequest && errLeer == nil && claveInvalida(crudo):
		return dominio.RespuestaTurno{}, dominio.ErrLLMClaveRechazada
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		c.logger.Warn("ia: respuesta HTTP inesperada", "estado_http", resp.StatusCode)
		return dominio.RespuestaTurno{}, dominio.ErrLLMNoDisponible
	}
	if errLeer != nil {
		c.logger.Warn("ia: no se pudo leer la respuesta", "plazo_vencido", errors.Is(errLeer, context.DeadlineExceeded))
		return dominio.RespuestaTurno{}, dominio.ErrLLMNoDisponible
	}
	if len(crudo) > maxRespuesta {
		return dominio.RespuestaTurno{}, dominio.ErrLLMRespuestaInvalida
	}
	return leerTurno(crudo)
}

// leerTurno interpreta los pasos de la respuesta: funciones pedidas o texto.
func leerTurno(crudo []byte) (dominio.RespuestaTurno, error) {
	var r struct {
		Status *string           `json:"status"`
		Steps  []json.RawMessage `json:"steps"`
	}
	if json.Unmarshal(crudo, &r) != nil || len(r.Steps) == 0 {
		return dominio.RespuestaTurno{}, dominio.ErrLLMRespuestaInvalida
	}
	var out dominio.RespuestaTurno
	var txt strings.Builder
	for _, raw := range r.Steps {
		var s struct {
			Type      string          `json:"type"`
			ID        string          `json:"id"`
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
			Content   []contenidoTxt  `json:"content"`
		}
		if json.Unmarshal(raw, &s) != nil {
			return dominio.RespuestaTurno{}, dominio.ErrLLMRespuestaInvalida
		}
		switch s.Type {
		case "function_call":
			if s.ID == "" || len(out.Llamadas) >= maxLlamadasPorTurno {
				return dominio.RespuestaTurno{}, dominio.ErrLLMRespuestaInvalida
			}
			args, err := leerArgumentos(s.Arguments)
			if err != nil {
				return dominio.RespuestaTurno{}, dominio.ErrLLMRespuestaInvalida
			}
			out.Llamadas = append(out.Llamadas, dominio.LlamadaHerramienta{ID: s.ID, Nombre: s.Name, Argumentos: args})
		case "model_output":
			for _, c := range s.Content {
				if c.Type == "text" {
					txt.WriteString(c.Text)
				}
			}
		}
	}
	if len(out.Llamadas) > 0 {
		// Con funciones pendientes el estado puede no ser "completed": no se mira.
		b, err := json.Marshal(r.Steps)
		if err != nil {
			return dominio.RespuestaTurno{}, dominio.ErrLLMRespuestaInvalida
		}
		out.Crudo = b
		return out, nil
	}
	if r.Status == nil || *r.Status != "completed" || strings.TrimSpace(txt.String()) == "" {
		return dominio.RespuestaTurno{}, dominio.ErrLLMRespuestaInvalida
	}
	out.Texto = txt.String()
	return out, nil
}

// leerArgumentos decodifica el objeto de argumentos con UseNumber: un número
// entero llega como int64; cualquier otro (decimal, exponente) llega como float64
// y el validador lo rechaza.
func leerArgumentos(raw json.RawMessage) (map[string]any, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return map[string]any{}, nil
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil || m == nil {
		return nil, errors.New("argumentos no son un objeto")
	}
	if _, err := dec.Token(); !errors.Is(err, io.EOF) {
		return nil, errors.New("datos después de los argumentos")
	}
	for k, v := range m {
		m[k] = convertir(v)
	}
	return m, nil
}

func convertir(v any) any {
	n, ok := v.(json.Number)
	if !ok {
		return v
	}
	if i, err := n.Int64(); err == nil {
		return i
	}
	return n // no entero: queda como json.Number y el validador lo rechaza
}
