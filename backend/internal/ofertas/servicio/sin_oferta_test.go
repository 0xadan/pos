package servicio_test

import (
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
)

// RF-85 b (T-NUE-82 y T-NUE-83): «habrías ganado sin ella» es el ritmo anterior por los días, al margen sin
// oferta; sin ventas previas no se informa. Sin compras no hay fecha de compra.
func TestResultado_SinOferta(t *testing.T) {
	e := nuevoEntorno(t)
	v := &ventasDetalle{vendido: 60_000} // 2 por día: un juego de 2 yogures
	e.svc.ConVentas(v, dominio.ConfigCombosPorDefecto())
	p := e.yogures("2 yogures")
	p.Estado = servicio.EstadoActiva
	o := e.crear(p)
	e.reloj.Avanzar(48 * time.Hour)

	res, err := e.svc.Resultado(e.ctx, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	// Margen sin oferta de 2 yogures: 2×(1.900−1.100) = $1.600 (160.000 centavos).
	if res.Dias < 2 || res.SinOferta == nil || int64(*res.SinOferta) != 160_000*int64(res.Dias) {
		t.Fatalf("sin oferta = %v (%d días)", res.SinOferta, res.Dias)
	}
	v.vendido = 0
	if res, err = e.svc.Resultado(e.ctx, o.ID); err != nil || res.SinOferta != nil {
		t.Fatalf("sin ventas previas = %v (%v)", res.SinOferta, err)
	}
	fecha, err := e.svc.CostoCompraFecha(e.ctx, o.Oferta, o.Evaluacion)
	if err != nil || fecha != nil {
		t.Fatalf("sin compras = %v (%v)", fecha, err)
	}
}
