// RF-21, RF-33 (T-AND1-02, tanda 1; riesgo R2): el Cierre Z nombra al cliente del cobro con QR que dejó esperando un
// celular, y la PC lo cancela desde el cliente. Resguardo: hoy ya se cumple y no se puede perder.
package http_test

import (
	"fmt"
	"strings"
	"testing"

	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/sesion"
)

func TestCobroCelular_DeudaQRDelCelularLaCancelaLaPC(t *testing.T) {
	a := conQR(t)
	f := db.Fecha(a.rel.Ahora())
	r, err := a.base.Escritor().ExecContext(t.Context(),
		`INSERT INTO dispositivo (nombre, tipo, created_at, updated_at) VALUES ('Celu', 'PWA', ?, ?)`, f, f)
	if err != nil {
		t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	cel := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: id, Nombre: "Celu", Tipo: sesion.TipoPWA})
	clave := "c3333333-3333-4333-8333-333333333333"
	cobro, _, err := a.svc.IniciarCobroIntegrado(cel, a.cliente, contabilidaddominio.PedidoCobroCC{Medio: contabilidaddominio.CobroCCQR,
		ClaveSolicitud: &clave, MontoCentavos: 100_000, CuentaCobroID: &a.cuenta})
	if err != nil {
		t.Fatalf("cobro de la deuda desde el celular: %v", err)
	}
	var nombre string
	if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT nombre FROM cliente WHERE id = ?", a.cliente).Scan(&nombre); err != nil {
		t.Fatal(err)
	}
	z := a.post("/api/caja/turno/cierre-z", `{"contado_efectivo_centavos":0,"esperado_visto_centavos":0}`)
	if z.codigo != 409 || !strings.Contains(string(z.cuerpo), nombre) {
		t.Fatalf("Cierre Z = %d %s; quiero 409 que nombre a %s", z.codigo, z.cuerpo, nombre)
	}
	c := a.post(a.qr(fmt.Sprintf("/%d/cancelar", cobro.ID)), `{}`)
	if c.codigo != 200 {
		t.Fatalf("cancelar desde la PC = %d %s", c.codigo, c.cuerpo)
	}
	if z := a.post("/api/caja/turno/cierre-z", `{"contado_efectivo_centavos":0,"esperado_visto_centavos":0}`); strings.Contains(string(z.cuerpo), nombre) {
		t.Errorf("el Cierre Z sigue trabado: %d %s", z.codigo, z.cuerpo)
	}
}
