package falso

import (
	"context"
	"fmt"
	"hash/fnv"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
)

// PagosMP simula la búsqueda de pagos sin red (T-PC2-05), según el prefijo del
// token: "TEST-" simula una transferencia del monto pedido a los 10 s de la
// primera búsqueda con esa ventana; "TEST-transf-doble-" dos (CP-06);
// "TEST-transf-nada-" ninguna; "TEST-qr-caido-", "TEST-qr-limite-" y
// "TEST-qr-limite5-" fallan como en órdenes; sin "TEST-" se rechaza.
type PagosMP struct {
	mu        sync.Mutex
	reloj     reloj.Reloj
	primeras  map[string]time.Time
	llamadas  map[string]int
	inyectado []dominio.PagoMP
}

// NuevosPagosMP crea el adaptador falso.
func NuevosPagosMP(r reloj.Reloj) *PagosMP {
	return &PagosMP{reloj: r, primeras: map[string]time.Time{}, llamadas: map[string]int{}}
}

// BuscarPagos devuelve los pagos simulados y los inyectados.
func (f *PagosMP) BuscarPagos(_ context.Context, token registro.Secreto, filtro dominio.FiltroPagos) ([]dominio.PagoMP, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.llamadas[string(token)]++
	if err := validarTokenOrdenes(token); err != nil {
		return nil, err
	}
	ahora := f.reloj.Ahora()
	clave := fmt.Sprintf("%s|%d", token, filtro.Desde.UnixNano())
	inicio, vista := f.primeras[clave]
	if !vista {
		inicio = ahora
		f.primeras[clave] = ahora
	}
	var out []dominio.PagoMP
	if ahora.Sub(inicio) >= demoraPagoQR && !strings.HasPrefix(string(token), "TEST-transf-nada-") {
		n := 1
		if strings.HasPrefix(string(token), "TEST-transf-doble-") {
			n = 2
		}
		for i := range n {
			h := fnv.New64a()
			fmt.Fprintf(h, "%s|%d|%d", token, filtro.Desde.UnixNano(), i)
			s := h.Sum64()
			// ID < 2^50: entra exacto en un número de JSON/JS.
			out = append(out, dominio.PagoMP{
				ID: int64(s>>14) + 1, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer",
				MedioPago: "cvu", Operacion: "account_fund", Monto: filtro.MontoSimulado,
				Creado: inicio.Add(demoraPagoQR - time.Duration(i)*time.Second).UTC(),
				E2EID:  fmt.Sprintf("E%021d", s%1_000_000_000_000_000_000),
			})
		}
	}
	return append(out, f.inyectado...), nil
}

// Inyectar agrega un pago a toda búsqueda.
func (f *PagosMP) Inyectar(p dominio.PagoMP) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.inyectado = append(f.inyectado, p)
}

// Llamadas cuenta las búsquedas de ese token.
func (f *PagosMP) Llamadas(token registro.Secreto) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.llamadas[string(token)]
}
