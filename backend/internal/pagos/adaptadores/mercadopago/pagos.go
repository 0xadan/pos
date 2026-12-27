package mercadopago

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"pos/backend/internal/shared/reloj"
	"strconv"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/registro"
)

var _ dominio.PagosMP = (*Cliente)(nil)

const (
	limitePagos      = 30
	maxPaginasPagos  = 5
	formatoFechaBsAs = "2006-01-02T15:04:05.000-07:00"
)

// zonaBsAs es la hora con la que Mercado Pago interpreta las fechas.
var zonaBsAs = reloj.ZonaAR()

type pagoRespuesta struct {
	ID                json.Number `json:"id"`
	Status            string      `json:"status"`
	StatusDetail      string      `json:"status_detail"`
	PaymentTypeID     string      `json:"payment_type_id"`
	PaymentMethodID   string      `json:"payment_method_id"`
	OperationType     string      `json:"operation_type"`
	TransactionAmount json.Number `json:"transaction_amount"`
	Refunded          json.Number `json:"transaction_amount_refunded"`
	DateCreated       string      `json:"date_created"`
	CollectorID       json.Number `json:"collector_id"`
	ExternalReference string      `json:"external_reference"`
	// FeeDetails se lee aparte: uno ilegible no descarta el pago (RN-26).
	FeeDetails   json.RawMessage `json:"fee_details"`
	Installments json.RawMessage `json:"installments"`
	Order        struct {
		ID json.RawMessage `json:"id"`
	} `json:"order"`
	// Payer se lee aparte y solo por el nombre (ADR 0100): ni documento, ni correo.
	Payer              json.RawMessage `json:"payer"`
	PointOfInteraction struct {
		Type            json.RawMessage `json:"type"`
		TransactionData struct {
			E2EID    string          `json:"e2e_id"`
			BankInfo json.RawMessage `json:"bank_info"`
		} `json:"transaction_data"`
	} `json:"point_of_interaction"`
}

// leerNombrePagador saca el nombre corto de quien pagó. En account_fund payer es la propia cuenta que recibe (ADR 0002):
// ahí solo vale bank_info.payer. Un dato ilegible no descarta el pago.
func leerNombrePagador(r pagoRespuesta) string {
	var p struct {
		ID        json.RawMessage `json:"id"`
		FirstName string          `json:"first_name"`
		LastName  string          `json:"last_name"`
	}
	if r.OperationType != "account_fund" && json.Unmarshal(r.Payer, &p) == nil {
		if id := leerIDFlexible(p.ID); id != "" && id != string(r.CollectorID) {
			if n := dominio.NombreCorto(p.FirstName, p.LastName); n != "" {
				return n
			}
		}
	}
	var b struct {
		Payer struct {
			LongName string `json:"long_name"`
		} `json:"payer"`
	}
	if json.Unmarshal(r.PointOfInteraction.TransactionData.BankInfo, &b) != nil {
		return ""
	}
	return dominio.NombreCorto(b.Payer.LongName, "")
}

// leerMedio distingue un pago con Point de uno con QR; "" si no es ninguno de los dos o no se sabe.
func leerMedio(r pagoRespuesta) string {
	tipo := leerIDFlexible(r.PointOfInteraction.Type)
	switch {
	case r.OperationType == "pos_payment" || tipo == "POINT":
		return dominio.MedioCobroPoint
	case tipo == "INSTORE":
		return dominio.MedioCobroQR
	}
	return ""
}

func leerIDFlexible(raw json.RawMessage) string {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return ""
	}
	if raw[0] == '"' {
		var s string
		if err := json.Unmarshal(raw, &s); err == nil {
			return s
		}
		return ""
	}
	var n json.Number
	if err := json.Unmarshal(raw, &n); err == nil {
		return n.String()
	}
	return ""
}

// BuscarPagos busca pagos aprobados en la ventana (GET /v1/payments/search); con f.CualquierEstado, en cualquier estado.
// Pagina con offset mientras paging.total supere lo leído, hasta maxPaginasPagos;
// si aún faltan deja un aviso en el log o, con f.Completa, devuelve ErrMPLecturaCortada. Un error en cualquier página descarta
// todo (nunca se confirma con una lectura parcial). Un pago con id o monto
// ilegible se descarta, no la respuesta. Los logs no llevan el cuerpo ni el token.
func (c *Cliente) BuscarPagos(ctx context.Context, token registro.Secreto, f dominio.FiltroPagos) ([]dominio.PagoMP, error) {
	out := []dominio.PagoMP{}
	leidos := 0
	vistos := map[int64]bool{} // el offset puede repetir un pago si entra uno nuevo entre páginas
	for pagina := range maxPaginasPagos {
		crudos, total, err := c.paginaPagos(ctx, token, f, pagina*limitePagos)
		if err != nil {
			return nil, err
		}
		for _, crudo := range crudos {
			if p, ok := leerPago(crudo); ok && !vistos[p.ID] {
				vistos[p.ID] = true
				out = append(out, p)
			}
		}
		leidos += len(crudos)
		// Sin paging.total (0) se sigue mientras la página venga llena.
		if len(crudos) == 0 || (total > 0 && leidos >= total) || (total == 0 && len(crudos) < limitePagos) {
			return out, nil
		}
	}
	if f.Completa {
		return nil, dominio.ErrMPLecturaCortada
	}
	slog.WarnContext(ctx, "mercado pago: más pagos de los que se leen", "leidos", leidos)
	return out, nil
}

// paginaPagos pide una página y devuelve sus resultados sin interpretar y el total.
func (c *Cliente) paginaPagos(ctx context.Context, token registro.Secreto, f dominio.FiltroPagos, offset int) ([]json.RawMessage, int, error) {
	q := url.Values{
		"range":      {"date_created"},
		"begin_date": {f.Desde.In(zonaBsAs).Format(formatoFechaBsAs)},
		"end_date":   {f.Hasta.In(zonaBsAs).Format(formatoFechaBsAs)},
		"sort":       {"date_created"},
		"criteria":   {"desc"},
		"limit":      {strconv.Itoa(limitePagos)},
		"offset":     {strconv.Itoa(offset)},
	}
	if !f.CualquierEstado {
		q.Set("status", "approved")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.urlBase+"/v1/payments/search?"+q.Encode(), nil)
	if err != nil {
		return nil, 0, dominio.ErrMPSinConexion
	}
	req.Header.Set("Authorization", "Bearer "+string(token))
	resp, err := c.http.Do(req)
	if err != nil {
		slog.WarnContext(ctx, "mercado pago: sin respuesta")
		return nil, 0, dominio.ErrMPSinConexion
	}
	defer resp.Body.Close()
	lector := io.LimitReader(resp.Body, maxRespuesta)
	if resp.StatusCode != http.StatusOK {
		var r struct {
			Cause []struct {
				Code json.Number `json:"code"`
			} `json:"cause"`
		}
		_ = json.NewDecoder(lector).Decode(&r)
		codigo := ""
		if len(r.Cause) > 0 {
			codigo = r.Cause[0].Code.String()
		}
		slog.WarnContext(ctx, "mercado pago: búsqueda de pagos fallida", "estado", resp.StatusCode, "codigo", codigo)
		switch resp.StatusCode {
		case http.StatusTooManyRequests:
			return nil, 0, &dominio.LimiteMP{Espera: esperaPedida(resp.Header.Get("Retry-After"))}
		case http.StatusUnauthorized, http.StatusForbidden:
			return nil, 0, dominio.ErrMPTokenRechazado
		}
		return nil, 0, dominio.ErrMPSinConexion
	}
	dec := json.NewDecoder(lector)
	dec.UseNumber()
	var r struct {
		Paging struct {
			Total int `json:"total"`
		} `json:"paging"`
		Results []json.RawMessage `json:"results"`
	}
	if err := dec.Decode(&r); err != nil || r.Results == nil {
		slog.WarnContext(ctx, "mercado pago: respuesta ilegible")
		return nil, 0, dominio.ErrMPSinConexion
	}
	return r.Results, r.Paging.Total, nil
}

// leerComision suma en centavos exactos los fee_details que paga el vendedor
// (fee_payer collector). Ausente, vacío, sin cargos del vendedor o ilegible: nil.
func leerComision(crudo json.RawMessage) *dinero.Centavos {
	crudo = bytes.TrimSpace(crudo)
	if len(crudo) == 0 || crudo[0] != '[' {
		return nil
	}
	var filas []struct {
		Amount   json.Number `json:"amount"`
		FeePayer string      `json:"fee_payer"`
	}
	d := json.NewDecoder(bytes.NewReader(crudo))
	d.UseNumber()
	if err := d.Decode(&filas); err != nil {
		return nil
	}
	var total dinero.Centavos
	hay := false
	for _, f := range filas {
		if f.FeePayer != "collector" {
			continue
		}
		c, err := dinero.ParsearPuntoExacto(string(f.Amount))
		if err != nil {
			return nil
		}
		total += c
		hay = true
	}
	if !hay {
		return nil
	}
	return &total
}

// leerCuotas lee installments; ausente, ilegible o menor a 1 es 0 y no descarta el pago.
func leerCuotas(crudo json.RawMessage) int {
	n, err := strconv.Atoi(leerIDFlexible(crudo))
	if err != nil {
		return 0
	}
	return max(n, 0)
}

func leerPago(crudo json.RawMessage) (dominio.PagoMP, bool) {
	var r pagoRespuesta
	d := json.NewDecoder(bytes.NewReader(crudo))
	d.UseNumber()
	if err := d.Decode(&r); err != nil {
		return dominio.PagoMP{}, false
	}
	id, err := strconv.ParseInt(string(r.ID), 10, 64)
	if err != nil || id <= 0 {
		return dominio.PagoMP{}, false
	}
	monto, err := dinero.ParsearPuntoExacto(string(r.TransactionAmount))
	if err != nil {
		return dominio.PagoMP{}, false
	}
	// Un devuelto ilegible cuenta como todo devuelto: no facturar de más (ADR 0114).
	var devuelto dinero.Centavos
	if r.Refunded != "" {
		if d, err := dinero.ParsearPuntoExacto(string(r.Refunded)); err != nil {
			devuelto = monto
		} else {
			devuelto = max(d, 0)
		}
	}
	creado, err := time.Parse(time.RFC3339, r.DateCreated)
	if err != nil {
		return dominio.PagoMP{}, false
	}
	var collector int64
	if r.CollectorID != "" {
		collector, _ = strconv.ParseInt(string(r.CollectorID), 10, 64)
	}
	return dominio.PagoMP{
		ID: id, Estado: r.Status, Detalle: r.StatusDetail, TipoPago: r.PaymentTypeID,
		MedioPago: r.PaymentMethodID, Operacion: r.OperationType, Monto: monto,
		Creado: creado.UTC(), E2EID: r.PointOfInteraction.TransactionData.E2EID, CollectorID: collector,
		ExternalReference: r.ExternalReference, OrderID: leerIDFlexible(r.Order.ID),
		ComisionCentavos: leerComision(r.FeeDetails), Cuotas: leerCuotas(r.Installments),
		NombrePagador: leerNombrePagador(r), Medio: leerMedio(r), Devuelto: devuelto,
	}, true
}
