package servicio

// Cupón del sorteo (T-NUE-161, RF-100, RN-32, CP-140). A diferencia del ticket, no vence: un cupón que no salió se
// reintenta hasta que sale (fila 50), sin avisar a la caja (D10: figura «Sin imprimir» en Sorteos).

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

// EventoCuponSorteoImpresionPedida lo publican pos (la venta) y ofertas (gratis y reimpresión); solo lleva ids.
const EventoCuponSorteoImpresionPedida = "CuponSorteoImpresionPedida"

// FuenteCuponSorteo da el cupón de un pedido de impresión y anota que salió.
type FuenteCuponSorteo interface {
	// DatosCupon devuelve imprimir=false si ese pedido ya no sale (ya salió, reemplazado, sin números o sorteado). Los
	// datos van sin Comercio: lo completa el manejador.
	DatosCupon(ctx context.Context, impresionID int64) (d dominio.DatosCuponSorteo, imprimir bool, err error)
	// MarcarImpresoTx anota que el papel salió, en la transacción que cierra el evento.
	MarcarImpresoTx(ctx context.Context, tx db.Ejecutor, impresionID int64) error
}

// manejadorCupon imprime los cupones. Recuerda en memoria lo ya enviado: si falla el cierre y el evento vuelve, marca
// sin repetir el papel. Riesgo aceptado: tras un corte entre el papel y la marca puede salir repetido.
type manejadorCupon struct {
	m        *Manejadores
	mu       sync.Mutex
	enviados map[int64]bool // por id de impresión
}

// CuponSorteo es el manejador de CuponSorteoImpresionPedida; nil si no hay fuente.
func (m *Manejadores) CuponSorteo() outbox.Manejador {
	if m.d.Sorteos == nil {
		return nil
	}
	return m.cupon
}

// Manejar arma el cupón al momento de imprimir y lo manda. Cualquier falla de la impresora se reintenta.
func (h *manejadorCupon) Manejar(ctx context.Context, ev outbox.Evento) (outbox.Resultado, error) {
	log := h.m.d.Log.With("evento_id", ev.ID, "tipo", ev.Tipo, "intento", ev.Intento)
	var p struct {
		ImpresionID int64 `json:"impresion_sorteo_id"`
	}
	if err := json.Unmarshal(ev.Payload, &p); err != nil || p.ImpresionID <= 0 {
		log.Warn("pedido de cupón ilegible: se descarta", "error", err)
		return outbox.Resultado{}, nil
	}
	log = log.With("impresion_sorteo_id", p.ImpresionID)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.enviados[p.ImpresionID] {
		return h.marcar(p.ImpresionID), nil
	}
	return h.imprimir(ctx, log, p.ImpresionID)
}

func (h *manejadorCupon) imprimir(ctx context.Context, log *slog.Logger, id int64) (outbox.Resultado, error) {
	d, imprimir, err := h.m.d.Sorteos.DatosCupon(ctx, id)
	if err != nil || !imprimir {
		return outbox.Resultado{}, err
	}
	comercio, columnas, _ := h.m.vigente()
	d.Comercio = comercio
	datos, err := dominio.ImpresoCuponSorteo(d, columnas)
	if err != nil { // no se arregla reintentando: queda «Sin imprimir» y se puede reimprimir
		log.Warn("no se pudo armar el cupón: se descarta", "error", err)
		return outbox.Resultado{}, nil
	}
	if err := h.m.d.Impresora.Enviar(ctx, datos); err != nil {
		return outbox.Resultado{}, err
	}
	h.enviados[id] = true
	return h.marcar(id), nil
}

// marcar deja la impresión como impresa en la transacción que cierra el evento.
func (h *manejadorCupon) marcar(id int64) outbox.Resultado {
	return outbox.Resultado{Aplicar: func(ctx context.Context, tx db.Ejecutor) error {
		return h.m.d.Sorteos.MarcarImpresoTx(ctx, tx, id)
	}}
}
