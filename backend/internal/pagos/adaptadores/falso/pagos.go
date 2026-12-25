package falso

import (
	"context"
	"fmt"
	"hash/fnv"
	"strconv"
	"strings"
	"sync"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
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
	if strings.Contains(string(token), "-corte") {
		return nil, dominio.ErrMPSinConexion
	}
	if filtro.MontoSimulado == 0 {
		var out []dominio.PagoMP
		if strings.Contains(string(token), "-recibidos") {
			out = simularCobrosRecibidos(token, filtro)
		}
		return append(out, f.inyectado...), nil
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
			fmt.Fprintf(h, "%s|%d|%d", string(token), filtro.Desde.UnixNano(), i)
			s := h.Sum64()
			// ID < 2^50: entra exacto en un número de JSON/JS.
			out = append(out, dominio.PagoMP{
				ID: int64(s>>14) + 1, Estado: "approved", Detalle: "accredited", TipoPago: "bank_transfer",
				MedioPago: "cvu", Operacion: "account_fund", Monto: filtro.MontoSimulado,
				Creado:           inicio.Add(demoraPagoQR - time.Duration(i)*time.Second).UTC(),
				E2EID:            fmt.Sprintf("E%021d", s%1_000_000_000_000_000_000),
				ComisionCentavos: comisionFalsa(token, filtro.MontoSimulado),
			})
		}
	}
	return append(out, f.inyectado...), nil
}

// prefijoTokenConComision: los tokens que empiezan así informan comisión real
// (fee_details), 0,99 % del monto, para probar RN-26 sin Mercado Pago.
const prefijoTokenConComision = "TEST-transf-fee-"

func comisionFalsa(token registro.Secreto, monto dinero.Centavos) *dinero.Centavos {
	if !strings.HasPrefix(string(token), prefijoTokenConComision) {
		return nil
	}
	c, err := dinero.AplicarPorcentaje(monto, 99)
	if err != nil {
		return nil
	}
	return &c
}

func collectorDeToken(token registro.Secreto) int64 {
	if resto, ok := strings.CutPrefix(string(token), "TEST-usuario-"); ok {
		if idTxt, _, _ := strings.Cut(resto, "-"); idTxt != "" {
			if id, err := strconv.ParseInt(idTxt, 10, 64); err == nil && id > 0 {
				return id
			}
		}
	}
	return 100001
}

func simularCobrosRecibidos(token registro.Secreto, filtro dominio.FiltroPagos) []dominio.PagoMP {
	if filtro.Hasta.Before(filtro.Desde) {
		return nil
	}
	collector := collectorDeToken(token)
	dur := filtro.Hasta.Sub(filtro.Desde)
	plantillas := []struct {
		tipo, medio, op string
		monto           dinero.Centavos
		collector       int64
		conE2E          bool
		nombre, qr      string
	}{
		{"bank_transfer", "cvu", "account_fund", 350_000, collector, true, "", ""},
		{"account_money", "account_money", "money_transfer", 120_000, collector, false, "Juan P.", ""},
		{"account_money", "", "regular_payment", 80_000, collector, false, "Laura M.", dominio.MedioCobroQR},
		{"bank_transfer", "cvu", "account_fund", 50_000, collector + 899998, false, "", ""},
	}
	out := make([]dominio.PagoMP, 0, len(plantillas))
	for i, pl := range plantillas {
		h := fnv.New64a()
		fmt.Fprintf(h, "%s|recibidos|%d", string(token), i)
		s := h.Sum64()
		var creado time.Time
		if dur >= 10*time.Minute {
			creado = filtro.Hasta.Add(-time.Duration(i+1) * time.Minute).UTC()
		} else {
			// Pegados al final de la ventana: «recién llegados» (la facturación automática compara con facturar_desde, RN-23.2).
			creado = filtro.Hasta.Add(-dur * time.Duration(i) / time.Duration(100*len(plantillas))).UTC()
		}
		p := dominio.PagoMP{
			ID:          int64(s>>14) + 1,
			Estado:      "approved",
			Detalle:     "accredited",
			TipoPago:    pl.tipo,
			MedioPago:   pl.medio,
			Operacion:   pl.op,
			Monto:       pl.monto,
			Creado:      creado,
			CollectorID: pl.collector,

			NombrePagador: pl.nombre, Medio: pl.qr,
		}
		p.ComisionCentavos = comisionFalsa(token, pl.monto)
		if pl.conE2E {
			p.E2EID = fmt.Sprintf("E%021d", s%1_000_000_000_000_000_000)
		}
		out = append(out, p)
	}
	return out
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
