package gemini

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"pos/backend/internal/compras_ia/dominio"
	"pos/backend/internal/shared/registro"
)

// maxRespuestaImagen es el tope de lectura de la respuesta del modelo de imagen.
const maxRespuestaImagen = 16 << 20

const instruccionFondo = "Quitá el fondo de esta foto de producto. Dejá solo el producto, sin cambiarlo, con el fondo transparente."

type contenidoEntrada struct {
	Type     string `json:"type"`
	Text     string `json:"text,omitempty"`
	MimeType string `json:"mime_type,omitempty"`
	Data     string `json:"data,omitempty"`
}

type formatoImagen struct {
	Type       string `json:"type"`
	MimeType   string `json:"mime_type"`
	Background string `json:"background"`
}

type pedidoImagen struct {
	Model          string             `json:"model"`
	Store          bool               `json:"store"`
	Input          []contenidoEntrada `json:"input"`
	ResponseFormat formatoImagen      `json:"response_format"`
}

type respuestaImagen struct {
	Status *string `json:"status"`
	Steps  []struct {
		Type    string `json:"type"`
		Content []struct {
			Type string `json:"type"`
			Data string `json:"data"`
		} `json:"content"`
	} `json:"steps"`
}

// QuitarFondo manda la foto al modelo de imagen (sin reintentos) y devuelve
// los bytes de la primera imagen de model_output, sin validarlos (RF-56).
func (c *Cliente) QuitarFondo(ctx context.Context, clave registro.Secreto, img dominio.ImagenEntrada) ([]byte, error) {
	cuerpo, err := json.Marshal(pedidoImagen{
		Model: c.cfg.ModeloImagen,
		Store: false,
		Input: []contenidoEntrada{
			{Type: "text", Text: instruccionFondo},
			{Type: "image", MimeType: img.MimeType, Data: base64.StdEncoding.EncodeToString(img.Datos)},
		},
		ResponseFormat: formatoImagen{Type: "image", MimeType: "image/png", Background: "transparent"},
	})
	if err != nil {
		c.logger.Error("ia: no se pudo armar el pedido de imagen")
		return nil, dominio.ErrLLMNoDisponible
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.Endpoint, io.NopCloser(bytes.NewReader(cuerpo)))
	if err != nil {
		c.logger.Error("ia: endpoint inválido")
		return nil, dominio.ErrLLMNoDisponible
	}
	req.ContentLength = int64(len(cuerpo))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Api-Revision", c.cfg.APIRevision)
	req.Header.Set("x-goog-api-key", string(clave))

	resp, err := c.http.Do(req)
	if err != nil {
		c.logger.Warn("ia: no se pudo conectar", "plazo_vencido", errors.Is(err, context.DeadlineExceeded))
		return nil, dominio.ErrLLMNoDisponible
	}
	defer resp.Body.Close()
	crudo, errLeer := io.ReadAll(io.LimitReader(resp.Body, maxRespuestaImagen+1))

	switch {
	case resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusForbidden:
		return nil, dominio.ErrLLMClaveRechazada
	case resp.StatusCode == http.StatusBadRequest && errLeer == nil && claveInvalida(crudo):
		return nil, dominio.ErrLLMClaveRechazada
	case resp.StatusCode < 200 || resp.StatusCode > 299:
		c.logger.Warn("ia: respuesta HTTP inesperada", "estado_http", resp.StatusCode)
		return nil, dominio.ErrLLMNoDisponible
	}
	if errLeer != nil {
		c.logger.Warn("ia: no se pudo leer la respuesta", "plazo_vencido", errors.Is(errLeer, context.DeadlineExceeded))
		return nil, dominio.ErrLLMNoDisponible
	}
	if len(crudo) > maxRespuestaImagen {
		return nil, dominio.ErrLLMRespuestaInvalida
	}
	var r respuestaImagen
	if json.Unmarshal(crudo, &r) != nil || r.Status == nil || *r.Status != "completed" {
		return nil, dominio.ErrLLMRespuestaInvalida
	}
	for _, s := range r.Steps {
		if s.Type != "model_output" {
			continue
		}
		for _, ct := range s.Content {
			if ct.Type != "image" {
				continue
			}
			b, err := base64.StdEncoding.DecodeString(ct.Data)
			if err != nil || len(b) == 0 {
				return nil, dominio.ErrLLMRespuestaInvalida
			}
			return b, nil
		}
	}
	return nil, dominio.ErrLLMRespuestaInvalida
}
