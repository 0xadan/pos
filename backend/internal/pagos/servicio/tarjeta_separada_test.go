package servicio_test

import "testing"

// T-NUE-73, RF-07, RF-53: tarjeta a mano y Point se eligen por separado; editar sin elegirlas no las pisa.
func TestCuenta_TarjetaManualYPoint_RF07(t *testing.T) {
	e := nuevo(t)
	d := datos("Posnet")
	d.AdmiteTarjeta, d.SinPoint, d.TarjetaElegida = true, true, true
	c, err := e.svc.CrearCuenta(e.ctx, d, pin)
	if err != nil || !c.AdmiteTarjeta || c.SinTarjetaManual || !c.SinPoint {
		t.Fatalf("crear = %+v, %v", c.DatosCuentaCobro, err)
	}
	viejo := c.DatosCuentaCobro
	viejo.SinPoint, viejo.Nombre = false, "Posnet 2" // lo que manda una pantalla que no separa
	if c, err = e.svc.ModificarCuenta(e.ctx, c.ID, viejo, pin); err != nil || !c.SinPoint || c.Nombre != "Posnet 2" {
		t.Fatalf("editar sin elegir = %+v, %v", c.DatosCuentaCobro, err)
	}
	d = c.DatosCuentaCobro
	d.SinPoint, d.SinTarjetaManual, d.TarjetaElegida = false, true, true
	if c, err = e.svc.ModificarCuenta(e.ctx, c.ID, d, pin); err != nil || c.SinPoint || !c.SinTarjetaManual {
		t.Fatalf("solo Point = %+v, %v", c.DatosCuentaCobro, err)
	}
	d = datos("Sin medios")
	d.AdmiteTransferencia, d.AdmiteQR, d.AdmiteTarjeta, d.SinPoint, d.SinTarjetaManual = false, false, true, true, true
	if _, err := e.svc.CrearCuenta(e.ctx, d, pin); err == nil {
		t.Error("sin ningún medio tiene que fallar")
	}
}
