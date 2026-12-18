// RF-92 CP-75 @PC-6 (T-PC6-20, tanda 2): cálculo del costo con impuestos en
// el servicio. No toca la base; compra por pack con impuesto sobre el pack.
package servicio_test

import (
	"testing"

	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
)

// RF-92: de 1 a 200 líneas (mismo tope que revisar-costos); dos líneas con IVA
// propio salen en orden (CP-75: $1.200 + 21 % + 3 % y $1.200 + 10,5 % + 3 %).
func TestCostosConImpuestos_Servicio(t *testing.T) {
	e := nuevoEntorno(t, true)
	linea := servicio.LineaCostoImpuestos{NetoCentavos: 120000, IVAPB: 2100, OtrosPB: 300}

	for nombre, n := range map[string]int{"0 líneas": 0, "201 líneas": 201} {
		ls := make([]servicio.LineaCostoImpuestos, n)
		for i := range ls {
			ls[i] = linea
		}
		_, err := e.svc.CostosConImpuestos(conCaja(t), ls)
		if err == nil {
			t.Fatalf("%s: quiero datos_invalidos", nombre)
		}
		quiereCodigo(t, err, "datos_invalidos")
	}

	en200 := make([]servicio.LineaCostoImpuestos, 200)
	for i := range en200 {
		en200[i] = linea
	}
	if r, err := e.svc.CostosConImpuestos(conCaja(t), en200); err != nil || len(r) != 200 {
		t.Errorf("200 líneas = %d resultados, %v; quiero 200", len(r), err)
	}

	r, err := e.svc.CostosConImpuestos(conCaja(t), []servicio.LineaCostoImpuestos{
		linea,
		{NetoCentavos: 120000, IVAPB: 1050, OtrosPB: 300},
	})
	if err != nil {
		t.Fatal(err)
	}
	quiero := []dinero.DesgloseCosto{
		{Neto: 120000, IVA: 25200, Otros: 3600, Final: 148800},
		{Neto: 120000, IVA: 12600, Otros: 3600, Final: 136200},
	}
	if len(r) != 2 || r[0] != quiero[0] || r[1] != quiero[1] {
		t.Errorf("resultado = %+v; quiero %+v", r, quiero)
	}
}

// RF-92: el error nombra la línea («Línea N: …») y el cálculo no escribe.
func TestCostosConImpuestos_ErrorPorLinea(t *testing.T) {
	e := nuevoEntorno(t, true)
	historial := e.contar("SELECT count(*) FROM historial_precio")
	casos := map[string]struct {
		l       servicio.LineaCostoImpuestos
		mensaje string
	}{
		"negativo":        {servicio.LineaCostoImpuestos{NetoCentavos: -1, IVAPB: 2100}, "Línea 2: el costo no puede ser negativo."},
		"IVA inválido":    {servicio.LineaCostoImpuestos{NetoCentavos: 100, IVAPB: 2700}, "Línea 2: el IVA tiene que ser 21 %, 10,5 % o sin IVA."},
		"otros inválidos": {servicio.LineaCostoImpuestos{NetoCentavos: 100, IVAPB: 2100, OtrosPB: 10001}, "Línea 2: los otros impuestos van de 0 a 100 %."},
		"demasiado alto":  {servicio.LineaCostoImpuestos{NetoCentavos: 8_064_516_130, IVAPB: 2100, OtrosPB: 300}, "Línea 2: el costo con impuestos es demasiado alto."},
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, err := e.svc.CostosConImpuestos(conCaja(t), []servicio.LineaCostoImpuestos{
				{NetoCentavos: 100, IVAPB: 2100}, c.l,
			})
			quiereCodigo(t, err, "datos_invalidos")
			if err.Error() != "datos_invalidos: "+c.mensaje {
				t.Errorf("mensaje = %q; quiero %q", err.Error(), c.mensaje)
			}
		})
	}
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != historial {
		t.Errorf("el cálculo escribió historial (%d → %d)", historial, n)
	}
}

// RF-92 CP-75, decisión 9 y cambio 4: el impuesto va sobre el importe del pack
// y el unitario sale de la división de hoy. Pack de 2 unidades a $0,50 con
// 21 %: final del pack 61 ¢ (60,5 redondeado), unitario 61 / 2 = 30,5 → 31 ¢
// (mitad lejos de cero, como las compras de hoy). Pack y unitario guardados
// salen del mismo final.
func TestCompra_PackConImpuestos_RF92(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	y := e.yerbaConCosto()

	r, err := e.svc.CostosConImpuestos(conCaja(t), []servicio.LineaCostoImpuestos{{NetoCentavos: 50, IVAPB: 2100}})
	if err != nil || len(r) != 1 || r[0].Final != 61 {
		t.Fatalf("final del pack = %+v, %v; quiero 61", r, err)
	}
	c := e.comprar(pedido("clave-pack-iva", prov, porPack(y.ID, 1, 2, int64(r[0].Final))))
	if len(c.Items) != 1 || c.Items[0].UnidadesPorPack != 2 || c.Items[0].Cantidad != 2000 || c.Items[0].CostoUnitario != 31 {
		t.Errorf("ítem = %+v; quiero 2 unidades por pack y unitario 31", c.Items)
	}
	if got := e.producto(y.ID).CostoCentavos; got != 31 {
		t.Errorf("costo del producto = %d; quiero 31 (el unitario del mismo final)", got)
	}
}
