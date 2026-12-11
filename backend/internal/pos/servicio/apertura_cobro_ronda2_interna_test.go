// RF-54 RN-16 @PC-3 (T-PC3-05, ronda 2): prueba interna de aperturaDeCierre (P3): una cuenta que no está en el mapa
// corta con error y nunca saltea la validación de rubros; la C suma el comprobante del CUIT con efectivo y fiado.
package servicio

import (
	"testing"

	"pos/backend/internal/pos/dominio"
)

func TestAperturaDeCierre_Ronda2_CuentaAusenteDelMapa(t *testing.T) {
	id := int64(7)
	res := dominio.ResumenCobro{Tramos: []dominio.TramoCobro{{Medio: dominio.MedioQR, MontoCentavos: 1000, CuentaCobroID: &id}}}
	s := &Servicio{}
	if _, err := s.aperturaDeCierre(res, map[int64]dominio.CuentaCobro{}, "", CobrarPedido{}); err == nil {
		t.Fatal("aperturaDeCierre con la cuenta ausente del mapa no devolvió error")
	}
	cuentas := map[int64]dominio.CuentaCobro{id: {ID: id, CUIT: "20123456786"}}
	a, err := s.aperturaDeCierre(res, cuentas, "27123456780", CobrarPedido{RubrosConfirmados: []int64{id}, RubrosConfirmadosC: []string{"27123456780"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Comprobantes) != 2 || a.Comprobantes[0].CuentaID != id || a.Comprobantes[0].CUIT != "20123456786" ||
		a.Comprobantes[1].CuentaID != 0 || a.Comprobantes[1].CUIT != "27123456780" {
		t.Fatalf("comprobantes = %+v; quiero la cuenta y la C", a.Comprobantes)
	}
	if len(a.ConfirmadasCuentas) != 1 || len(a.ConfirmadosC) != 1 {
		t.Fatalf("confirmaciones = %+v %+v; quiero pasarlas tal cual", a.ConfirmadasCuentas, a.ConfirmadosC)
	}
}
