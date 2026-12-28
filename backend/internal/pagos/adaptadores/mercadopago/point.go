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

var _ dominio.TerminalTarjeta = (*Cliente)(nil)

type pointPedido struct {
	Type              string `json:"type"`
	ExternalReference string `json:"external_reference"`
	ExpirationTime    string `json:"expiration_time,omitempty"`
	Description       string `json:"description,omitempty"`
	Config            struct {
		Point struct {
			TerminalID string `json:"terminal_id"`
		} `json:"point"`
		PaymentMethod *pointCuotas `json:"payment_method,omitempty"`
	} `json:"config"`
	Transactions struct {
		Payments []pagoOrden `json:"payments"`
	} `json:"transactions"`
}

// pointCuotas fija las cuotas en la terminal. Mercado Pago lo admite solo aceptando crédito nada más.
type pointCuotas struct {
	DefaultType         string `json:"default_type"`
	DefaultInstallments int    `json:"default_installments"`
	InstallmentsCost    string `json:"installments_cost"`
}

type pointRespuesta struct {
	ID                string `json:"id"`
	ExternalReference string `json:"external_reference"`
	Status            string `json:"status"`
	StatusDetail      string `json:"status_detail"`
	Transactions      struct {
		Payments []struct {
			ID            string `json:"id"`
			Amount        string `json:"amount"`
			Status        string `json:"status"`
			PaymentMethod struct {
				ID           string `json:"id"`
				Type         string `json:"type"`
				Installments int    `json:"installments"`
			} `json:"payment_method"`
		} `json:"payments"`
	} `json:"transactions"`
}

type pointDevolucion struct {
	Transactions []struct {
		ID     string `json:"id"`
		Amount string `json:"amount"`
	} `json:"transactions"`
}

func (c *Cliente) enviarPoint(ctx context.Context, metodo, ruta string, token registro.Secreto, clave string, cabeceras map[string]string, cuerpo []byte) (pointRespuesta, int, error) {
	var bodyReader io.Reader
	if len(cuerpo) > 0 {
		bodyReader = bytes.NewReader(cuerpo)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, c.urlBase+ruta, bodyReader)
	if err != nil {
		return pointRespuesta{}, 0, dominio.ErrMPSinConexion
	}
	req.Header.Set("Authorization", "Bearer "+string(token))
	if clave != "" {
		req.Header.Set("X-Idempotency-Key", clave)
	}
	if len(cuerpo) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range cabeceras {
		req.Header.Set(k, v)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		slog.WarnContext(ctx, "mercado pago point: sin respuesta")
		return pointRespuesta{}, 0, dominio.ErrMPSinConexion
	}
	defer resp.Body.Close()
	lector := io.LimitReader(resp.Body, maxRespuesta)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusAccepted {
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
		slog.WarnContext(ctx, "mercado pago point: pedido fallido", "estado", resp.StatusCode, "codigo", codigo)
		return pointRespuesta{}, resp.StatusCode, errorOrden(resp.StatusCode, codigo, resp.Header.Get("Retry-After"))
	}
	var out pointRespuesta
	if err := json.NewDecoder(lector).Decode(&out); err != nil || out.ID == "" {
		slog.WarnContext(ctx, "mercado pago point: respuesta ilegible")
		return pointRespuesta{}, resp.StatusCode, dominio.ErrMPSinConexion
	}
	return out, resp.StatusCode, nil
}

func mapearRespuestaPoint(ctx context.Context, r pointRespuesta, statusCode int) (dominio.RespuestaTerminal, error) {
	resp := dominio.RespuestaTerminal{
		OrdenID:  r.ID,
		StatusMP: r.Status,
	}
	switch r.Status {
	case "processed":
		resp.Estado = dominio.TerminalAprobado
		if len(r.Transactions.Payments) > 0 {
			pago := r.Transactions.Payments[0]
			for _, p := range r.Transactions.Payments {
				if p.Status == "processed" {
					pago = p
					break
				}
			}
			resp.PagoID = pago.ID
			if pago.ID != "" {
				ext := "mp:" + pago.ID
				resp.IDExterno = &ext
			}
			if strings.TrimSpace(pago.Amount) != "" {
				monto, err := dinero.ParsearPuntoExacto(pago.Amount)
				if err != nil {
					slog.WarnContext(ctx, "mercado pago point: importe ilegible")
					return dominio.RespuestaTerminal{}, dominio.ErrMPSinConexion
				}
				resp.MontoCentavos = monto
			}
			resp.MarcaTarjeta = pago.PaymentMethod.ID
			resp.Cuotas = pago.PaymentMethod.Installments
			if pago.PaymentMethod.Type == "debit_card" {
				resp.Cuotas = 1 // el débito es siempre un pago, lo informe o no (RF-53)
			}
		}
	case "failed":
		resp.Estado = dominio.TerminalRechazado
	case "canceled", "expired":
		resp.Estado = dominio.TerminalCancelado
	case "refunded":
		resp.Estado = dominio.TerminalDevuelto
	case "action_required":
		resp.Estado = dominio.TerminalPendiente
		resp.RequiereAccion = true
	default:
		resp.Estado = dominio.TerminalPendiente
	}
	if statusCode == http.StatusAccepted || (r.Status != "canceled" && r.StatusDetail == "cancellation_requested") {
		resp.Estado = dominio.TerminalPendiente
		resp.CancelacionPendiente = true
	}
	return resp, nil
}

// Cobrar crea una orden Point en Mercado Pago (POST /v1/orders, type "point").
func (c *Cliente) Cobrar(ctx context.Context, p dominio.PedidoTerminalCobro) (dominio.RespuestaTerminal, error) {
	if p.TerminalID == nil || strings.TrimSpace(*p.TerminalID) == "" {
		return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Elegí una terminal Point para cobrar.")
	}
	if p.MontoCentavos <= 0 {
		return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("El monto del cobro tiene que ser mayor a cero.")
	}
	o := pointPedido{
		Type:              "point",
		ExternalReference: p.ReferenciaExterna,
		Description:       p.Descripcion,
	}
	if p.Vencimiento > 0 {
		segs := max(int64(p.Vencimiento/time.Second), 1)
		o.ExpirationTime = "PT" + strconv.FormatInt(segs, 10) + "S"
	}
	o.Config.Point.TerminalID = strings.TrimSpace(*p.TerminalID)
	if p.Cuotas >= 2 {
		// El costo de financiación lo paga el local, que lo recupera con su recargo (RF-53). Con 1 cuota no se fija
		// nada: dejaría afuera al débito.
		o.Config.PaymentMethod = &pointCuotas{DefaultType: "credit_card", DefaultInstallments: p.Cuotas, InstallmentsCost: "seller"}
	}
	o.Transactions.Payments = []pagoOrden{{Amount: dinero.FormatearPunto(p.MontoCentavos)}}

	cuerpo, err := json.Marshal(o)
	if err != nil {
		return dominio.RespuestaTerminal{}, dominio.ErrOrdenMPRechazada
	}
	r, code, err := c.enviarPoint(ctx, http.MethodPost, "/v1/orders", p.Token, p.ClaveIdempotencia, nil, cuerpo)
	if err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	return mapearRespuestaPoint(ctx, r, code)
}

// Consultar consulta el estado de la orden Point (GET /v1/orders/{id}). Si falta
// OrdenID y viene PedidoOriginal, reintenta el POST con igual clave e idempotencia (CP-22).
func (c *Cliente) Consultar(ctx context.Context, p dominio.PedidoTerminalEstado) (dominio.RespuestaTerminal, error) {
	if strings.TrimSpace(p.OrdenID) == "" {
		if p.PedidoOriginal == nil {
			return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Falta la orden de Point a consultar.")
		}
		orig := *p.PedidoOriginal
		if orig.Token == "" {
			orig.Token = p.Token
		}
		if orig.ClaveIdempotencia == "" {
			orig.ClaveIdempotencia = p.ClaveIdempotencia
		}
		return c.Cobrar(ctx, orig)
	}
	r, code, err := c.enviarPoint(ctx, http.MethodGet, "/v1/orders/"+url.PathEscape(p.OrdenID), p.Token, "", nil, nil)
	if err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	return mapearRespuestaPoint(ctx, r, code)
}

// Cancelar solicita cancelar la orden Point (POST /v1/orders/{id}/cancel),
// admitiendo 200 OK y 202 Accepted (cancellation_requested).
func (c *Cliente) Cancelar(ctx context.Context, p dominio.PedidoTerminalEstado) (dominio.RespuestaTerminal, error) {
	if strings.TrimSpace(p.OrdenID) == "" {
		return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Falta la orden de Point a cancelar.")
	}
	cab := map[string]string{"x-allow-cancelable-status": "at_terminal"}
	r, code, err := c.enviarPoint(ctx, http.MethodPost, "/v1/orders/"+url.PathEscape(p.OrdenID)+"/cancel", p.Token, p.ClaveIdempotencia, cab, nil)
	if err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	return mapearRespuestaPoint(ctx, r, code)
}

// Devolver solicita devolución total (sin body) o parcial (con transactions)
// sobre una orden Point (POST /v1/orders/{id}/refund).
func (c *Cliente) Devolver(ctx context.Context, p dominio.PedidoTerminalDevolucion) (dominio.RespuestaTerminal, error) {
	if strings.TrimSpace(p.OrdenID) == "" {
		return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Falta la orden de Point a devolver.")
	}
	var cuerpo []byte
	if p.MontoCentavos > 0 {
		if p.IDExternoOriginal == nil || strings.TrimSpace(*p.IDExternoOriginal) == "" {
			return dominio.RespuestaTerminal{}, dominio.DatosInvalidos("Falta el pago original a devolver.")
		}
		idPago := strings.TrimPrefix(strings.TrimSpace(*p.IDExternoOriginal), "mp:")
		req := pointDevolucion{
			Transactions: []struct {
				ID     string `json:"id"`
				Amount string `json:"amount"`
			}{
				{ID: idPago, Amount: dinero.FormatearPunto(p.MontoCentavos)},
			},
		}
		var err error
		cuerpo, err = json.Marshal(req)
		if err != nil {
			return dominio.RespuestaTerminal{}, dominio.ErrOrdenMPRechazada
		}
	}
	r, code, err := c.enviarPoint(ctx, http.MethodPost, "/v1/orders/"+url.PathEscape(p.OrdenID)+"/refund", p.Token, p.ClaveIdempotencia, nil, cuerpo)
	if err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	resp, err := mapearRespuestaPoint(ctx, r, code)
	if err != nil {
		return dominio.RespuestaTerminal{}, err
	}
	// Un 202 es un pedido aceptado, no una devolución hecha: queda como vino hasta que la orden diga «refunded».
	if code != http.StatusAccepted || r.Status == "refunded" {
		resp.Estado = dominio.TerminalDevuelto
	}
	return resp, nil
}
