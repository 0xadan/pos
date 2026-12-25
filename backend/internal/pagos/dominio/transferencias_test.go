// RN-03, RN-12, CP-06, CP-21, ADR 0002: filtros puros de transferencias (T-PC2-05, tanda 1).
package dominio_test

import (
	"testing"
	"time"

	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/shared/dinero"
)

var base = time.Date(2026, 12, 9, 15, 0, 0, 0, time.UTC)

func pagoOK() dominio.PagoMP {
	return dominio.PagoMP{
		ID: 1001, Estado: "approved", Detalle: "accredited",
		TipoPago: "bank_transfer", MedioPago: "cvu", Operacion: "account_fund",
		Monto: 1300000, Creado: base, E2EID: "E0000000020261209150000ABCDEF123456",
	}
}

// ADR 0002, RN-03 "Filtros defensivos de transferencia al CVU".
func TestEsTransferenciaCVU_Filtros_ADR0002(t *testing.T) {
	casos := []struct {
		nombre   string
		mutar    func(p *dominio.PagoMP)
		mpUserID int64
		quiere   bool
	}{
		{"completo", func(p *dominio.PagoMP) {}, 0, true},
		{"cvu en mayúsculas", func(p *dominio.PagoMP) { p.MedioPago = "CVU" }, 0, true},
		{"cvu mixto", func(p *dominio.PagoMP) { p.MedioPago = "Cvu" }, 0, true},
		{"pending", func(p *dominio.PagoMP) { p.Estado = "pending" }, 0, false},
		{"rejected", func(p *dominio.PagoMP) { p.Estado = "rejected" }, 0, false},
		{"detalle distinto", func(p *dominio.PagoMP) { p.Detalle = "pending_waiting_transfer" }, 0, false},
		{"MP a MP (money_transfer)", func(p *dominio.PagoMP) { p.TipoPago, p.Operacion = "account_money", "money_transfer" }, 0, false},
		{"otro medio", func(p *dominio.PagoMP) { p.MedioPago = "visa" }, 0, false},
		{"otra operación", func(p *dominio.PagoMP) { p.Operacion = "regular_payment" }, 0, false},
		{"collector igual al usuario", func(p *dominio.PagoMP) { p.CollectorID = 555 }, 555, true},
		{"collector distinto (salida)", func(p *dominio.PagoMP) { p.CollectorID = 999 }, 555, false},
		{"collector vacío no descarta", func(p *dominio.PagoMP) { p.CollectorID = 0 }, 555, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := pagoOK()
			c.mutar(&p)
			if got := dominio.EsTransferenciaCVU(p, c.mpUserID); got != c.quiere {
				t.Fatalf("EsTransferenciaCVU = %v, quiero %v", got, c.quiere)
			}
		})
	}
}

// RN-03, RN-23.1, ADR 0115: el envío entre cuentas de Mercado Pago, con la forma de los movimientos reales
// (operation_type = money_transfer, payment_type_id = account_money).
func TestEsEnvioMP_RN23(t *testing.T) {
	envio := func() dominio.PagoMP {
		return dominio.PagoMP{ID: 1002, Estado: "approved", Detalle: "accredited", TipoPago: "account_money",
			MedioPago: "account_money", Operacion: "money_transfer", Monto: 1300000, Creado: base, CollectorID: 555}
	}
	casos := []struct {
		nombre   string
		mutar    func(p *dominio.PagoMP)
		mpUserID int64
		quiere   bool
	}{
		{"completo", func(*dominio.PagoMP) {}, 555, true},
		{"pending", func(p *dominio.PagoMP) { p.Estado = "pending" }, 555, false},
		{"sin acreditar", func(p *dominio.PagoMP) { p.Detalle = "pending_contingency" }, 555, false},
		{"pago común con dinero en cuenta (QR)", func(p *dominio.PagoMP) { p.Operacion = "regular_payment" }, 555, false},
		{"transferencia al CVU", func(p *dominio.PagoMP) { *p = pagoOK() }, 555, false},
		{"salida (collector distinto)", func(p *dominio.PagoMP) { p.CollectorID = 999 }, 555, false},
		{"sin collector no se sabe si entra o sale", func(p *dominio.PagoMP) { p.CollectorID = 0 }, 555, false},
		{"sin collector ni usuario", func(p *dominio.PagoMP) { p.CollectorID = 0 }, 0, false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			p := envio()
			c.mutar(&p)
			if got := dominio.EsEnvioMP(p, c.mpUserID); got != c.quiere {
				t.Fatalf("EsEnvioMP = %v, quiero %v", got, c.quiere)
			}
		})
	}
}

// RN-03 ventana de 3 min antes y 5 min después; monto exacto; orden desc.
func TestCandidatas_VentanaYMonto_RN03(t *testing.T) {
	apertura := base
	desde := apertura.Add(-3 * time.Minute)
	hasta := apertura.Add(5 * time.Minute)
	mk := func(id int64, monto dinero.Centavos, t time.Time) dominio.PagoMP {
		p := pagoOK()
		p.ID, p.Monto, p.Creado = id, monto, t
		return p
	}
	pagos := []dominio.PagoMP{
		mk(1, 1300000, desde),                   // borde: entra
		mk(2, 1300000, desde.Add(-time.Second)), // 1 s antes: no
		mk(3, 1300000, hasta),                   // borde: entra
		mk(4, 1300000, hasta.Add(time.Second)),  // 1 s después: no
		mk(5, 1300001, apertura),                // +1 centavo: no
		mk(6, 1299999, apertura),                // -1 centavo: no
		mk(7, 1300000, apertura),                // entra
	}
	got := dominio.Candidatas(pagos, 1300000, desde, hasta)
	ids := []int64{}
	for _, p := range got {
		ids = append(ids, p.ID)
	}
	quiere := []int64{3, 7, 1} // más reciente primero
	if len(ids) != len(quiere) {
		t.Fatalf("ids = %v, quiero %v", ids, quiere)
	}
	for i := range quiere {
		if ids[i] != quiere[i] {
			t.Fatalf("ids = %v, quiero %v", ids, quiere)
		}
	}
}

// F4 ronda 1 #14, CP-06: un id repetido no es ambigüedad; se conserva el orden desc.
func TestCandidatas_IDsRepetidos_CP06(t *testing.T) {
	mk := func(id int64, t time.Time) dominio.PagoMP {
		p := pagoOK()
		p.ID, p.Creado = id, t
		return p
	}
	pagos := []dominio.PagoMP{mk(1, base), mk(2, base.Add(time.Minute)), mk(1, base)}
	got := dominio.Candidatas(pagos, 1300000, base.Add(-time.Minute), base.Add(2*time.Minute))
	if len(got) != 2 || got[0].ID != 2 || got[1].ID != 1 {
		t.Fatalf("Candidatas = %+v, quiero 2 y 1 sin repetir", got)
	}
}

// CP-21, RN-12: un pago ya usado no se vuelve a ofrecer.
func TestCandidatas_UsadasExcluidas_CP21(t *testing.T) {
	a, b, c := pagoOK(), pagoOK(), pagoOK()
	a.ID, b.ID, c.ID = 77, 78, 79
	got := dominio.SinUsadas([]dominio.PagoMP{a, b, c}, map[int64]bool{77: true})
	if len(got) != 2 || got[0].ID != 78 || got[1].ID != 79 {
		t.Fatalf("SinUsadas = %+v, quiero 78 y 79 en ese orden", got)
	}
	if got := dominio.SinUsadas([]dominio.PagoMP{a}, nil); len(got) != 1 {
		t.Fatalf("sin usadas debe conservar todo, llegó %d", len(got))
	}
}

// RN-12: id externo "mp:<id>".
func TestIDExternoMP_RN12(t *testing.T) {
	casos := map[int64]string{
		77:            "mp:77",
		3000000000:    "mp:3000000000", // > 2^31
		1234567890123: "mp:1234567890123",
	}
	for id, quiere := range casos {
		if got := dominio.IDExternoMP(id); got != quiere {
			t.Errorf("IDExternoMP(%d) = %q, quiero %q", id, got, quiere)
		}
	}
}

// ADR 0002: últimos caracteres del código COELSA para desempatar.
func TestFinE2E_UltimosSeis(t *testing.T) {
	casos := []struct {
		e2e, quiere string
		n           int
	}{
		{"E0000000020261209150000ABCDEF123456", "123456", 6},
		{"ABC", "ABC", 6},
		{"123456", "123456", 6},
		{"", "", 6},
	}
	for _, c := range casos {
		if got := dominio.FinE2E(c.e2e, c.n); got != c.quiere {
			t.Errorf("FinE2E(%q, %d) = %q, quiero %q", c.e2e, c.n, got, c.quiere)
		}
	}
}

// Dinero: el monto de MP (json.Number) se lee exacto en centavos.
func TestPagoMP_MontoDecimal_RN(t *testing.T) {
	casos := []struct {
		texto  string
		quiere dinero.Centavos
		falla  bool
	}{
		{"13000", 1300000, false},
		{"13000.5", 1300050, false},
		{"13000.50", 1300050, false},
		{"0.01", 1, false},
		{"abc", 0, true},
		{"", 0, true},
	}
	for _, c := range casos {
		got, err := dinero.ParsearCentavos(c.texto)
		if (err != nil) != c.falla || (!c.falla && got != c.quiere) {
			t.Errorf("ParsearCentavos(%q) = %d, %v; quiero %d falla=%v", c.texto, got, err, c.quiere, c.falla)
		}
	}
}
