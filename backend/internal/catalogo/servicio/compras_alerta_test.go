// RF-72 RF-41 RF-65 RN-21 RN-17 @PC-5 HU-20 «Costo que subió más del umbral» T-PC5-09
// (dec. 1-5, 16, 21): la compra devuelve las alertas de costo y la compra de boleta deja su rastro.
//
// Firmas que fijan estas pruebas:
//
//	servicio.PedidoCompra suma Origen string ("" = MANUAL) y ArchivoPath *string
//	(s *Servicio) FijarAlertaCosto(pb dinero.PuntosBasicos)         // alerta_costo_pb de features.json
//	(s *Servicio) RegistrarCompraConAlertas(ctx, PedidoCompra) (dominio.Compra, bool, []dominio.RevisionCosto, error)
//	  // RegistrarCompra la envuelve y conserva su firma; las alertas son las líneas con AlertaCosto o
//	  // MargenBajo, con costo nuevo > 0 y solo si la clave era nueva
//	dominio.OrigenCompraBoletaIA = "BOLETA_IA"; dominio.Compra.ArchivoPath *string
//	dominio.ErrBoletaYaCargada (*dominio.Error, código "boleta_ya_cargada"): el archivo_path ya figura en una compra
package servicio_test

import (
	"errors"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

// conAlertas deja el umbral en 10 %, el múltiplo en $1 y el margen objetivo de Almacén/General en 30 %.
func (e *entorno) conAlertas() {
	e.t.Helper()
	e.svc.FijarAlertaCosto(1000)
	e.svc.FijarRedondeoPrecio(100)
	if _, err := e.svc.ModificarCategoria(conCaja(e.t), e.categoria("Almacén", "General"),
		dominio.DatosCategoria{RubroID: e.rubro("Almacén"), Nombre: "General", MargenObjetivoPB: 3000}); err != nil {
		e.t.Fatalf("ModificarCategoria: %v", err)
	}
}

// normalCon crea un NORMAL de Almacén/General con costo y precio.
func (e *entorno) normalCon(ref, nombre string, costo, precio int64) dominio.Producto {
	d := e.yerba(ref)
	d.Nombre = nombre
	d.CostoCentavos = dinero.Centavos(costo)
	d.PrecioVentaCentavos = centavos(precio)
	return e.crear(d)
}

// HU-20 RF-72: último costo $1.000, compra a $1.150 = «Subió 15 %» y precio sugerido que mantiene el margen.
func TestRegistrarCompra_AlertaCosto(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.conAlertas()
	prov := e.proveedor("Distribuidora Sur")
	subio := e.normalCon("9201", "Yerba Playadito 1 kg", 100000, 450000) // 1000 -> 1150
	margen := e.normalCon("9202", "Tostadas Riera", 400000, 450000)      // +1,25 %: no alerta, margen bajo
	tranquilo := e.normalCon("9203", "Fideos Matarazzo", 300000, 450000) // +3,3 %, margen bien
	jd := e.jamon()
	jd.CostoCentavos = 800000
	jamon := e.crear(jd)

	p := pedido("clave-1", prov,
		porUnidad(subio.ID, 1000, 115000), porUnidad(margen.ID, 1000, 405000),
		porUnidad(tranquilo.ID, 1000, 310000), porUnidad(jamon.ID, 1000, 0))
	c, nueva, alertas, err := e.svc.RegistrarCompraConAlertas(conCaja(t), p)
	if err != nil || !nueva {
		t.Fatalf("RegistrarCompraConAlertas = nueva %v, err %v", nueva, err)
	}
	if len(alertas) != 2 {
		t.Fatalf("alertas = %+v; quiero 2 (la que subió y la de margen bajo; ni la tranquila ni la de costo 0)", alertas)
	}

	a := alertas[0]
	sug, err := dominio.PrecioDesdeCosto(115000, 3000, 100)
	if err != nil || sug != 149500 {
		t.Fatalf("PrecioDesdeCosto(115000, 30 %%) = %d, %v; el vector es 149500", sug, err)
	}
	if a.ProductoID != subio.ID || a.CostoAnterior != 100000 || a.CostoNuevo != 115000 || a.SubaPB == nil || *a.SubaPB != 1500 ||
		!a.AlertaCosto || a.PrecioSugerido == nil || *a.PrecioSugerido != sug || a.MargenObjetivoPB != 3000 ||
		a.PrecioVigente == nil || *a.PrecioVigente != 450000 {
		t.Errorf("alerta de la yerba = %+v", a)
	}

	m := alertas[1]
	sug2, _ := dominio.PrecioDesdeCosto(405000, 3000, 100)
	if m.ProductoID != margen.ID || m.AlertaCosto || !m.MargenBajo || m.PrecioSugerido == nil || *m.PrecioSugerido != sug2 {
		t.Errorf("alerta de margen bajo = %+v; quiero MargenBajo sin AlertaCosto y sugerido %d", m, sug2)
	}

	// Costo 0: no cambia el costo ni genera alerta; el precio de venta nunca se toca.
	if got := e.producto(jamon.ID); got.CostoCentavos != 800000 {
		t.Errorf("costo del jamón con línea de costo 0 = %d; quiero 800000", got.CostoCentavos)
	}
	if got := e.producto(subio.ID); got.CostoCentavos != 115000 || *got.PrecioVentaCentavos != 450000 {
		t.Errorf("yerba = %+v; el costo sube y el precio no cambia", got)
	}

	// Repetición idempotente: misma compra, sin alertas.
	rep, nueva2, alertas2, err := e.svc.RegistrarCompraConAlertas(conCaja(t), p)
	if err != nil || nueva2 || rep.ID != c.ID || len(alertas2) != 0 {
		t.Errorf("repetición = id %d nueva %v alertas %+v err %v; quiero la misma compra, sin alertas", rep.ID, nueva2, alertas2, err)
	}
}

// RF-72 dec. 1: justo en el umbral no alerta; sin costo anterior no hay base.
func TestRegistrarCompra_AlertaCosto_Limites(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.conAlertas()
	prov := e.proveedor("Distribuidora Sur")
	justo := e.normalCon("9301", "Yerba Playadito 1 kg", 100000, 450000)
	sinBase := e.normalCon("9302", "Tostadas Riera", 0, 450000)

	_, _, alertas, err := e.svc.RegistrarCompraConAlertas(conCaja(t),
		pedido("c-1", prov, porUnidad(justo.ID, 1000, 110000), porUnidad(sinBase.ID, 1000, 115000)))
	if err != nil {
		t.Fatal(err)
	}
	if len(alertas) != 0 {
		t.Errorf("alertas = %+v; quiero ninguna (10,00 %% exacto no alerta y anterior 0 no tiene base)", alertas)
	}
}

// RF-41 RN-21 RN-17 dec. 16 y 21: la compra de boleta cambia solo costos, con rastro BOLETA_IA.
func TestRegistrarCompra_OrigenBoleta(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.conAlertas()
	prov := e.proveedor("Distribuidora Sur")
	otro := e.proveedor("Mayorista Norte")
	y := e.normalCon("9401", "Yerba Playadito 1 kg", 300000, 450000)
	etiquetas := e.contar("SELECT count(*) FROM cola_etiqueta")

	p := pedido("clave-b1", prov, porUnidad(y.ID, 2000, 320000))
	p.Origen = dominio.OrigenCompraBoletaIA
	p.ArchivoPath = ptr("boletas/3f1c9b5e-0000-4000-8000-000000000001.jpg")
	c, _, _, err := e.svc.RegistrarCompraConAlertas(conCaja(t), p)
	if err != nil {
		t.Fatalf("RegistrarCompraConAlertas: %v", err)
	}
	if c.Origen != "BOLETA_IA" || c.ArchivoPath == nil || *c.ArchivoPath != "boletas/3f1c9b5e-0000-4000-8000-000000000001.jpg" {
		t.Errorf("compra = origen %q archivo %v", c.Origen, c.ArchivoPath)
	}
	leida, err := e.svc.Compra(t.Context(), c.ID)
	if err != nil || leida.Origen != "BOLETA_IA" || leida.ArchivoPath == nil {
		t.Errorf("Compra(%d) = %+v, %v", c.ID, leida, err)
	}

	got := e.producto(y.ID)
	if got.CostoCentavos != 320000 || !got.CostoReal || *got.PrecioVentaCentavos != 450000 {
		t.Errorf("producto = costo %d real %v precio %d; quiero 320000 real y precio 450000", got.CostoCentavos, got.CostoReal, *got.PrecioVentaCentavos)
	}
	var deBoleta []filaHistorial
	for _, h := range e.historial(y.ID) {
		if h.origen == "BOLETA_IA" {
			deBoleta = append(deBoleta, h)
		}
	}
	if len(deBoleta) != 1 || deBoleta[0].campo != "COSTO" || val(deBoleta[0].anterior) != "300000" || val(deBoleta[0].nuevo) != "320000" {
		t.Errorf("historial BOLETA_IA = %+v", deBoleta)
	}
	if n := e.contar("SELECT count(*) FROM historial_precio WHERE producto_id = ? AND origen = 'COMPRA'", y.ID); n != 0 {
		t.Errorf("historial COMPRA = %d; la boleta usa BOLETA_IA", n)
	}
	// RN-21: COSTO_CAMBIADO sin PIN.
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'COSTO_CAMBIADO' AND entidad_id = ?
		AND autorizado_por IS NULL`, y.ID); n != 1 {
		t.Errorf("COSTO_CAMBIADO = %d; quiero 1", n)
	}
	// dec. 21: la boleta no encola etiquetas.
	if n := e.contar("SELECT count(*) FROM cola_etiqueta"); n != etiquetas {
		t.Errorf("etiquetas %d → %d; la boleta no encola", etiquetas, n)
	}

	// dec. 16: el mismo archivo con otra clave y hasta con otro proveedor = ErrBoletaYaCargada, sin tocar nada.
	p2 := pedido("clave-b2", otro, porUnidad(y.ID, 1000, 999000))
	p2.Origen = dominio.OrigenCompraBoletaIA
	p2.ArchivoPath = p.ArchivoPath
	_, _, _, err = e.svc.RegistrarCompraConAlertas(conCaja(t), p2)
	if !errors.Is(err, dominio.ErrBoletaYaCargada) {
		t.Fatalf("mismo archivo, otra clave: err = %v; quiero ErrBoletaYaCargada", err)
	}
	quiereCodigo(t, err, "boleta_ya_cargada")
	if n := e.contar("SELECT count(*) FROM compra"); n != 1 {
		t.Errorf("compras = %d; quiero 1", n)
	}
	if got := e.producto(y.ID); got.CostoCentavos != 320000 {
		t.Errorf("costo = %d; el rechazo no cambia nada", got.CostoCentavos)
	}
	// La misma clave es idempotente y devuelve la compra original.
	rep, nueva, _, err := e.svc.RegistrarCompraConAlertas(conCaja(t), p)
	if err != nil || nueva || rep.ID != c.ID {
		t.Errorf("misma clave = id %d nueva %v err %v; quiero la compra original", rep.ID, nueva, err)
	}
}

// RF-65: la compra manual sigue igual (origen MANUAL, sin archivo) y RegistrarCompra conserva su firma (se compila contra ella).
func TestRegistrarCompra_ManualSinArchivo(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.yerbaConCosto()
	c := e.comprar(pedido("m-1", e.proveedor("Sur"), porUnidad(y.ID, 1000, 320000)))
	if c.Origen != "MANUAL" || c.ArchivoPath != nil {
		t.Errorf("compra manual = origen %q archivo %v", c.Origen, c.ArchivoPath)
	}
}
