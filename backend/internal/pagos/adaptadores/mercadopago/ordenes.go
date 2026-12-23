package mercadopago

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

var _ dominio.OrdenesMP = (*Cliente)(nil)

type pagoOrden struct {
	ID     string `json:"id,omitempty"`
	Amount string `json:"amount"`
	Status string `json:"status,omitempty"`
}

type ordenPedido struct {
	Type              string `json:"type"`
	ExternalReference string `json:"external_reference"`
	TotalAmount       string `json:"total_amount"`
	ExpirationTime    string `json:"expiration_time"`
	Config            struct {
		QR struct {
			ExternalPosID string `json:"external_pos_id"`
			Mode          string `json:"mode"`
		} `json:"qr"`
	} `json:"config"`
	Transactions struct {
		Payments []pagoOrden `json:"payments"`
	} `json:"transactions"`
}

type ordenRespuesta struct {
	ID                string `json:"id"`
	ExternalReference string `json:"external_reference"`
	Status            string `json:"status"`
	TotalAmount       string `json:"total_amount"`
	Transactions      struct {
		Payments []pagoOrden `json:"payments"`
	} `json:"transactions"`
}

// enviarOrden hace un pedido de la API de órdenes. clave vacía: sin
// X-Idempotency-Key. Los errores no llevan token ni respuesta.
func (c *Cliente) enviarOrden(ctx context.Context, metodo, ruta string, token registro.Secreto, clave string, cuerpo []byte) (dominio.OrdenMP, error) {
	var nada dominio.OrdenMP
	req, err := http.NewRequestWithContext(ctx, metodo, c.urlBase+ruta, bytes.NewReader(cuerpo))
	if err != nil {
		return nada, dominio.ErrMPSinConexion
	}
	req.Header.Set("Authorization", "Bearer "+string(token))
	if clave != "" {
		req.Header.Set("X-Idempotency-Key", clave)
	}
	if len(cuerpo) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		slog.WarnContext(ctx, "mercado pago: sin respuesta")
		return nada, dominio.ErrMPSinConexion
	}
	defer resp.Body.Close()
	lector := io.LimitReader(resp.Body, maxRespuesta)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		var r struct {
			Errors []struct {
				Code string `json:"code"`
			} `json:"errors"`
		}
		_ = json.NewDecoder(lector).Decode(&r)
		codigo := ""
		if len(r.Errors) > 0 {
			codigo = r.Errors[0].Code
		}
		slog.WarnContext(ctx, "mercado pago: pedido fallido", "estado", resp.StatusCode)
		return nada, errorOrden(resp.StatusCode, codigo, resp.Header.Get("Retry-After"))
	}
	var r ordenRespuesta
	if err := json.NewDecoder(lector).Decode(&r); err != nil || r.ID == "" {
		slog.WarnContext(ctx, "mercado pago: respuesta ilegible")
		return nada, dominio.ErrMPSinConexion
	}
	monto, err := dinero.ParsearPuntoExacto(r.TotalAmount)
	if err != nil {
		slog.WarnContext(ctx, "mercado pago: importe ilegible")
		return nada, dominio.ErrMPSinConexion
	}
	o := dominio.OrdenMP{ID: r.ID, ReferenciaExterna: r.ExternalReference, Status: r.Status, Monto: monto}
	// Una orden sin cobrar ya trae el id del pago pendiente: no cuenta.
	if (r.Status == "processed" || r.Status == "refunded") && len(r.Transactions.Payments) > 0 {
		o.PagoID = r.Transactions.Payments[0].ID
		for _, p := range r.Transactions.Payments {
			if p.Status == "processed" {
				o.PagoID = p.ID
				break
			}
		}
	}
	return o, nil
}

// esperaPedida lee Retry-After (segundos o fecha HTTP). Ilegible, negativo o
// pasado vale 0: lo acota quien consulta.
func esperaPedida(valor string) time.Duration {
	const tope = 24 * time.Hour
	if n, err := strconv.Atoi(strings.TrimSpace(valor)); err == nil {
		if n <= 0 {
			return 0
		}
		return min(time.Duration(n)*time.Second, tope)
	}
	if t, err := http.ParseTime(valor); err == nil {
		return min(max(time.Until(t), 0), tope)
	}
	return 0
}

func errorOrden(estado int, codigo, retryAfter string) error {
	switch {
	case estado == http.StatusTooManyRequests:
		return &dominio.LimiteMP{Espera: esperaPedida(retryAfter)}
	case estado == http.StatusUnauthorized || estado == http.StatusForbidden:
		return dominio.ErrMPTokenRechazado
	case estado == http.StatusLocked || codigo == "instore_order_locked_error":
		return dominio.ErrOrdenMPBloqueada
	case codigo == "order_already_canceled":
		return dominio.ErrOrdenMPYaCancelada
	case codigo == "already_queued_order_for_terminal":
		return dominio.ErrTerminalOcupada
	case codigo == "cannot_cancel_order":
		return dominio.ErrOrdenMPRechazada
	case codigo == "idempotency_key_already_used":
		return dominio.ErrOrdenMPClaveUsada
	// Un 409 que no se reconoce puede ser un envío anterior en curso: incierto.
	case estado < 400 || estado >= 500 || estado == http.StatusRequestTimeout ||
		estado == http.StatusConflict:
		return dominio.ErrMPSinConexion
	}
	return dominio.ErrOrdenMPRechazada
}

// CrearOrdenQR carga el monto en la caja del QR estático (POST /v1/orders).
func (c *Cliente) CrearOrdenQR(ctx context.Context, token registro.Secreto, p dominio.PedidoOrdenQR) (dominio.OrdenMP, error) {
	monto := dinero.FormatearPunto(p.Monto)
	o := ordenPedido{
		Type:              "qr",
		ExternalReference: p.ReferenciaExterna,
		TotalAmount:       monto,
		ExpirationTime:    "PT" + strconv.FormatInt(int64(p.Vencimiento/time.Second), 10) + "S",
	}
	o.Config.QR.ExternalPosID, o.Config.QR.Mode = p.ExternalPosID, "static"
	o.Transactions.Payments = []pagoOrden{{Amount: monto}}
	cuerpo, err := json.Marshal(o)
	if err != nil {
		return dominio.OrdenMP{}, dominio.ErrOrdenMPRechazada
	}
	return c.enviarOrden(ctx, http.MethodPost, "/v1/orders", token, p.ClaveIdempotencia, cuerpo)
}

// ConsultarOrden lee la orden (GET /v1/orders/{id}).
func (c *Cliente) ConsultarOrden(ctx context.Context, token registro.Secreto, ordenID string) (dominio.OrdenMP, error) {
	return c.enviarOrden(ctx, http.MethodGet, "/v1/orders/"+url.PathEscape(ordenID), token, "", nil)
}

// CancelarOrden pide la cancelación (POST /v1/orders/{id}/cancel).
func (c *Cliente) CancelarOrden(ctx context.Context, token registro.Secreto, ordenID, clave string) error {
	_, err := c.enviarOrden(ctx, http.MethodPost, "/v1/orders/"+url.PathEscape(ordenID)+"/cancel", token, clave, nil)
	return err
}

// DevolverOrden pide la devolución total de la orden (POST /v1/orders/{id}/refund).
func (c *Cliente) DevolverOrden(ctx context.Context, token registro.Secreto, ordenID, clave string) error {
	_, err := c.enviarOrden(ctx, http.MethodPost, "/v1/orders/"+url.PathEscape(ordenID)+"/refund", token, clave, nil)
	return err
}
