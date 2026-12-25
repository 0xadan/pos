package dominio

import (
	"sort"
	"strconv"
	"strings"
	"time"

	"pos/backend/internal/shared/dinero"
)

// EsTransferenciaCVU aplica los filtros defensivos de ADR 0002 (RN-03):
// aprobado y acreditado, transferencia bancaria al CVU, entrada de fondos.
// Si el pago informa collector_id (distinto de 0), debe ser el usuario de la
// cuenta: así se descartan las salidas.
func EsTransferenciaCVU(p PagoMP, mpUserID int64) bool {
	if p.Estado != "approved" || p.Detalle != "accredited" {
		return false
	}
	if p.TipoPago != "bank_transfer" || !strings.EqualFold(p.MedioPago, "cvu") {
		return false
	}
	if p.Operacion != "account_fund" {
		return false
	}
	if p.CollectorID != 0 && p.CollectorID != mpUserID {
		return false
	}
	return true
}

// EsEnvioMP reconoce la plata mandada desde otra cuenta de Mercado Pago (RN-23.1, ADR 0115): aprobada, acreditada y
// con operation_type = money_transfer (el payment_type_id de esos envíos es account_money). Exige collector_id igual al
// usuario de la cuenta: sin ese dato no se sabe si entra o sale.
func EsEnvioMP(p PagoMP, mpUserID int64) bool {
	return p.Estado == "approved" && p.Detalle == "accredited" && p.Operacion == "money_transfer" &&
		mpUserID > 0 && p.CollectorID == mpUserID
}

// Candidatas deja los pagos de ese monto cuya hora cae en [desde, hasta]
// (bordes incluidos), del más reciente al más viejo. No filtra tipo.
func Candidatas(pagos []PagoMP, monto dinero.Centavos, desde, hasta time.Time) []PagoMP {
	var res []PagoMP
	vistos := map[int64]bool{}
	for _, p := range pagos {
		if p.Monto != monto || p.Creado.Before(desde) || p.Creado.After(hasta) || vistos[p.ID] {
			continue
		}
		vistos[p.ID] = true
		res = append(res, p)
	}
	sort.SliceStable(res, func(i, j int) bool { return res[i].Creado.After(res[j].Creado) })
	return res
}

// SinUsadas descarta los pagos ya usados (RN-12), conservando el orden.
func SinUsadas(pagos []PagoMP, usadas map[int64]bool) []PagoMP {
	var res []PagoMP
	for _, p := range pagos {
		if !usadas[p.ID] {
			res = append(res, p)
		}
	}
	return res
}

// IDExternoMP es el ID externo del pago en el registro (RN-12).
func IDExternoMP(id int64) string { return "mp:" + strconv.FormatInt(id, 10) }

// FinE2E devuelve los últimos n caracteres del código COELSA.
func FinE2E(e2e string, n int) string {
	if n <= 0 {
		return ""
	}
	if len(e2e) <= n {
		return e2e
	}
	return e2e[len(e2e)-n:]
}
