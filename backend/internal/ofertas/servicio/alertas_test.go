// CP-60 RN-25 RF-41 RF-65 @PC-5 HU-11 T-PC5-01 (tanda 2a): el costo sube con una oferta vigente → aviso al
// Dueño; la oferta no se desactiva sola. La alerta se deriva al leer (GET /api/ofertas/alertas): sin outbox,
// sin tabla nueva y sin tocar el catálogo. API: Servicio.Alertas(ctx) ([]Alerta, error) (ver ofertas_test.go).
package servicio_test

import (
	"testing"
	"time"

	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/ofertas/servicio"
)

// CP-60: llega una boleta (compra RF-65) que sube el costo de la hamburguesa; la oferta queda bajo el piso.
func TestCP60_CostoSubeAlertaSinDesactivar(t *testing.T) {
	e := nuevoEntorno(t)
	o := e.crear(e.cruzada(42000)) // en el piso exacto: $420 de descuento máximo seguro

	if al, err := e.svc.Alertas(e.ctx); err != nil || len(al) != 0 {
		t.Fatalf("antes de subir el costo: alertas %v, err %v; quiero ninguna", al, err)
	}

	prov, err := e.cat.CrearProveedor(e.ctx, catdominio.DatosProveedor{Nombre: "Frigorífico"})
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = e.cat.RegistrarCompra(e.ctx, catservicio.PedidoCompra{ClaveSolicitud: "boleta-1", ProveedorID: prov.ID, Fecha: "2026-12-15",
		Lineas: []catdominio.LineaCompra{{ProductoID: e.hamburguesa, Modo: catdominio.ModoUnidad, Cantidad: 10_000, CostoUnitario: 130000}}})
	if err != nil {
		t.Fatalf("RegistrarCompra: %v", err)
	}
	if p, _ := e.cat.Producto(e.ctx, e.hamburguesa); p.CostoCentavos != 130000 {
		t.Fatalf("la compra no subió el costo: %d", p.CostoCentavos)
	}

	al, err := e.svc.Alertas(e.ctx)
	if err != nil || len(al) != 1 {
		t.Fatalf("Alertas = %v, %v; quiero 1", al, err)
	}
	a := al[0]
	// costo 1.300 + 800 = 2.100; piso 15 % = 315; margen = 2.720 − 420 − 2.100 = 200 < 315; máximo seguro = $305.
	if a.OfertaID != o.ID || a.Titulo != "Hamburguesa + pan" || a.Evaluacion.CumplePiso ||
		a.Evaluacion.CostoTotalCentavos != 210000 || a.Evaluacion.MargenCentavos != 20000 ||
		a.Evaluacion.MargenRequeridoCentavos != 31500 || a.Evaluacion.DescuentoMaximoSeguroCentavos != 30500 {
		t.Errorf("alerta = %+v", a)
	}

	// La oferta no se desactiva sola: sigue ACTIVA, vigente y la caja la sigue leyendo.
	g, err := e.svc.Oferta(e.ctx, o.ID)
	if err != nil || g.Estado != servicio.EstadoActiva || !g.Vigente {
		t.Errorf("la oferta cambió: %+v, %v", g, err)
	}
	if v, err := e.svc.VigentesParaCaja(e.ctx, nil); err != nil || len(v) != 1 || v[0].ID != o.ID {
		t.Errorf("VigentesParaCaja = %v, %v; quiero la oferta", v, err)
	}
	// Derivado: ni auditoría de piso (nadie la forzó) ni outbox.
	if a, _ := e.bajoPiso(); len(a) != 0 {
		t.Errorf("la alerta auditó OFERTA_BAJO_PISO: %d", len(a))
	}
	if n := e.contar("SELECT count(*) FROM outbox"); n != 0 {
		t.Errorf("la alerta generó %d eventos de outbox", n)
	}

	// Volver el costo al de antes apaga la alerta; una oferta vencida o finalizada no alerta.
	if err := exec(e, "UPDATE producto SET costo_centavos = 120000 WHERE id = ?", e.hamburguesa); err != nil {
		t.Fatal(err)
	}
	if al, _ := e.svc.Alertas(e.ctx); len(al) != 0 {
		t.Errorf("con el costo de antes quedan alertas: %v", al)
	}
	if err := exec(e, "UPDATE producto SET costo_centavos = 130000 WHERE id = ?", e.hamburguesa); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(16 * 24 * time.Hour) // pasó la vigencia (inicio + 15 días)
	if al, _ := e.svc.Alertas(e.ctx); len(al) != 0 {
		t.Errorf("una oferta vencida no alerta: %v", al)
	}
}

// CP-60: una FINALIZADA o en BORRADOR tampoco alertan.
func TestCP60_SoloAlertanLasActivasVigentes(t *testing.T) {
	e := nuevoEntorno(t)
	o := e.crear(e.cruzada(42000))
	b := e.cruzada(42000)
	b.Titulo, b.Estado = "Borrador", servicio.EstadoBorrador
	b.Items[0].ProductoID, b.Items[1].ProductoID = e.yogur2, e.pan2
	e.crear(b)
	if err := exec(e, "UPDATE producto SET costo_centavos = 200000 WHERE id IN (?, ?)", e.hamburguesa, e.yogur2); err != nil {
		t.Fatal(err)
	}
	al, err := e.svc.Alertas(e.ctx)
	if err != nil || len(al) != 1 || al[0].OfertaID != o.ID {
		t.Fatalf("Alertas = %v, %v; quiero solo la ACTIVA", al, err)
	}
	if _, err := e.svc.Finalizar(e.ctx, o.ID); err != nil {
		t.Fatal(err)
	}
	if al, _ := e.svc.Alertas(e.ctx); len(al) != 0 {
		t.Errorf("finalizada alerta: %v", al)
	}
}
