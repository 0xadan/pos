// RF-90, RNF-12, CP-70, HU-14 (T-PC6-02): validaciones del pedido y texto de WhatsApp.
package dominio_test

import (
	"strings"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/dinero"
)

func milesimas(n int64) *dinero.Milesimas { m := dinero.Milesimas(n); return &m }

func itemOK() dominio.DatosItemPedido {
	return dominio.DatosItemPedido{ProductoID: 1, Cantidad: 36000, UnidadesPorPack: 1}
}

func TestPedidoProveedor_Validaciones(t *testing.T) {
	con := func(f func(*dominio.DatosPedido)) dominio.DatosPedido {
		d := dominio.DatosPedido{ProveedorID: 1, Items: []dominio.DatosItemPedido{itemOK()}}
		f(&d)
		return d
	}
	casos := []struct {
		nombre string
		d      dominio.DatosPedido
		ok     bool
	}{
		{"válido", con(func(*dominio.DatosPedido) {}), true},
		{"sin proveedor", con(func(d *dominio.DatosPedido) { d.ProveedorID = 0 }), false},
		{"sin ítems", con(func(d *dominio.DatosPedido) { d.Items = nil }), false},
		{"producto 0", con(func(d *dominio.DatosPedido) { d.Items[0].ProductoID = 0 }), false},
		{"repetido", con(func(d *dominio.DatosPedido) { d.Items = append(d.Items, itemOK()) }), false},
		{"cantidad 0", con(func(d *dominio.DatosPedido) { d.Items[0].Cantidad = 0 }), false},
		{"cantidad negativa", con(func(d *dominio.DatosPedido) { d.Items[0].Cantidad = -1000 }), false},
		{"cantidad en el tope", con(func(d *dominio.DatosPedido) { d.Items[0].Cantidad = 999_999_999 }), true},
		{"cantidad sobre el tope", con(func(d *dominio.DatosPedido) { d.Items[0].Cantidad = 1_000_000_000 }), false},
		{"pack 0", con(func(d *dominio.DatosPedido) { d.Items[0].UnidadesPorPack = 0 }), false},
		{"pack 9999", con(func(d *dominio.DatosPedido) { d.Items[0].UnidadesPorPack = 9999 }), true},
		{"pack 10000", con(func(d *dominio.DatosPedido) { d.Items[0].UnidadesPorPack = 10000 }), false},
		{"sugerida", con(func(d *dominio.DatosPedido) { d.Items[0].Sugerida = milesimas(24000) }), true},
		{"sugerida 0", con(func(d *dominio.DatosPedido) { d.Items[0].Sugerida = milesimas(0) }), false},
		{"sugerida sobre el tope", con(func(d *dominio.DatosPedido) { d.Items[0].Sugerida = milesimas(1_000_000_000) }), false},
		{"motivo que no existe", con(func(d *dominio.DatosPedido) { d.Items[0].Motivo = "OTRO" }), false},
	}
	for _, c := range casos {
		err := dominio.ValidarPedido(c.d)
		if (err == nil) != c.ok {
			t.Errorf("%s: err = %v; ok = %v", c.nombre, err, c.ok)
		}
	}
	muchos := dominio.DatosPedido{ProveedorID: 1}
	for i := int64(1); i <= dominio.MaxItemsPedido+1; i++ {
		muchos.Items = append(muchos.Items, dominio.DatosItemPedido{ProductoID: i, Cantidad: 1000, UnidadesPorPack: 1})
	}
	if dominio.ValidarPedido(muchos) == nil {
		t.Error("aceptó más de 500 productos")
	}

	tipos := []struct {
		tipo dominio.Tipo
		it   dominio.DatosItemPedido
		ok   bool
	}{
		{dominio.TipoNormal, itemOK(), true},
		{dominio.TipoNormal, dominio.DatosItemPedido{Cantidad: 1500, UnidadesPorPack: 1}, false},
		{dominio.TipoNormal, dominio.DatosItemPedido{Cantidad: 12000, UnidadesPorPack: 12}, true},
		{dominio.TipoPesable, dominio.DatosItemPedido{Cantidad: 1500, UnidadesPorPack: 1}, true},
		{dominio.TipoPesable, dominio.DatosItemPedido{Cantidad: 1500, UnidadesPorPack: 2}, false},
		{dominio.TipoPrecioLibre, itemOK(), false},
	}
	for _, c := range tipos {
		if err := dominio.ValidarItemPedido(c.tipo, c.it); (err == nil) != c.ok {
			t.Errorf("%s %+v: err = %v", c.tipo, c.it, err)
		}
	}
}

func TestPedidoProveedor_TextoWhatsApp(t *testing.T) {
	yerba := dominio.LineaTexto{Nombre: "Yerba 1kg", Tipo: dominio.TipoNormal, Cantidad: 36000, UnidadesPorPack: 1, UltimoCosto: 350000}
	azucar := dominio.LineaTexto{Nombre: "Azúcar 1kg", Tipo: dominio.TipoNormal, Cantidad: 12000, UnidadesPorPack: 1}

	// HU-14 / CP-70: sin costos no hay ningún importe.
	txt, total, err := dominio.TextoPedido("Almacén Don Pepe", "Martín Ruiz", false, []dominio.LineaTexto{yerba, azucar})
	want := "Hola Martín, te paso el pedido de Almacén Don Pepe:\n• 36 u. Yerba 1kg\n• 12 u. Azúcar 1kg\nGracias."
	if err != nil || txt != want || total != nil || strings.Contains(txt, "$") {
		t.Errorf("sin costos: %q total=%v err=%v", txt, total, err)
	}

	// Con costos: último costo por renglón y total = costo × cantidad.
	txt, total, err = dominio.TextoPedido("Almacén Don Pepe", "Martín Ruiz", true, []dominio.LineaTexto{yerba, azucar})
	want = "Hola Martín, te paso el pedido de Almacén Don Pepe:\n• 36 u. Yerba 1kg, último costo $3.500\n• 12 u. Azúcar 1kg\n\nTotal estimado: $126.000\nGracias."
	if err != nil || txt != want || total == nil || *total != 12_600_000 {
		t.Errorf("con costos: %q total=%v err=%v", txt, total, err)
	}

	// Sin comercio ni contacto el saludo queda corto.
	txt, _, _ = dominio.TextoPedido("  ", "", false, []dominio.LineaTexto{azucar})
	if !strings.HasPrefix(txt, "Hola, te paso el pedido:\n") {
		t.Errorf("sin comercio: %q", txt)
	}

	// Packs solo con múltiplo exacto (en singular con uno); pesables en g y kg con coma.
	casos := []struct {
		l    dominio.LineaTexto
		line string
	}{
		{dominio.LineaTexto{Nombre: "Gaseosa", Tipo: dominio.TipoNormal, Cantidad: 36000, UnidadesPorPack: 12}, "• 3 packs Gaseosa"},
		{dominio.LineaTexto{Nombre: "Gaseosa", Tipo: dominio.TipoNormal, Cantidad: 30000, UnidadesPorPack: 12}, "• 30 u. Gaseosa"},
		{dominio.LineaTexto{Nombre: "Jamón", Tipo: dominio.TipoPesable, Cantidad: 500, UnidadesPorPack: 1}, "• 500 g Jamón"},
		{dominio.LineaTexto{Nombre: "Jamón", Tipo: dominio.TipoPesable, Cantidad: 1000, UnidadesPorPack: 1}, "• 1 kg Jamón"},
		{dominio.LineaTexto{Nombre: "Jamón", Tipo: dominio.TipoPesable, Cantidad: 2500, UnidadesPorPack: 1}, "• 2,5 kg Jamón"},
		{dominio.LineaTexto{Nombre: "Jamón", Tipo: dominio.TipoPesable, Cantidad: 1050, UnidadesPorPack: 1}, "• 1,05 kg Jamón"},
	}
	una, par := int64(1), int64(2)
	casos = append(casos, []struct {
		l    dominio.LineaTexto
		line string
	}{
		{dominio.LineaTexto{Nombre: "Gaseosa", Tipo: dominio.TipoNormal, Cantidad: 12000, UnidadesPorPack: 12}, "• 1 pack Gaseosa"},
		{dominio.LineaTexto{Nombre: "Jamón", Tipo: dominio.TipoPesable, Cantidad: 9000, UnidadesPorPack: 1, Piezas: &par}, "• 2 piezas Jamón (9 kg)"},
		{dominio.LineaTexto{Nombre: "Queso", Tipo: dominio.TipoPesable, Cantidad: 3000, UnidadesPorPack: 1, Piezas: &una}, "• 1 pieza Queso (3 kg)"},
	}...)
	for _, c := range casos {
		txt, _, _ := dominio.TextoPedido("", "", false, []dominio.LineaTexto{c.l})
		if !strings.HasSuffix(txt, "\n"+c.line+"\nGracias.") {
			t.Errorf("%q no termina en %q", txt, c.line)
		}
	}

	// El pack solo se muestra: 36 unidades a $3.500 el total no se multiplica por el pack.
	_, total, _ = dominio.TextoPedido("", "", true, []dominio.LineaTexto{{Nombre: "G", Tipo: dominio.TipoNormal, Cantidad: 36000, UnidadesPorPack: 12, UltimoCosto: 100}})
	if total == nil || *total != 3600 {
		t.Errorf("total = %v; quiero 3600", total)
	}
	// Desborde: error en vez de un total falso.
	_, _, err = dominio.TextoPedido("", "", true, []dominio.LineaTexto{{Nombre: "G", Tipo: dominio.TipoNormal, Cantidad: 999_999_000, UnidadesPorPack: 1, UltimoCosto: dinero.MaxImporteCentavos}})
	if err == nil {
		t.Error("el desborde del total no dio error")
	}
	// Tope acumulado: cada renglón entra solo, pero la suma pasa el tope; justo en el tope, entra.
	mitad := dinero.MaxImporteCentavos / 2
	dos := func(c dinero.Centavos) []dominio.LineaTexto {
		return []dominio.LineaTexto{
			{Nombre: "A", Tipo: dominio.TipoNormal, Cantidad: 1000, UnidadesPorPack: 1, UltimoCosto: c},
			{Nombre: "B", Tipo: dominio.TipoNormal, Cantidad: 1000, UnidadesPorPack: 1, UltimoCosto: c},
		}
	}
	if _, _, err = dominio.TextoPedido("", "", true, dos(mitad+1)); err == nil {
		t.Error("la suma por encima del tope no dio error")
	}
	if _, total, err = dominio.TextoPedido("", "", true, dos(mitad)); err != nil || total == nil || *total != dinero.MaxImporteCentavos {
		t.Errorf("justo en el tope: total = %v, err = %v", total, err)
	}
}

// RF-90 (T-NUE-38): la llegada sale del próximo día de visita que nombre el texto del proveedor.
func TestProximaVisita(t *testing.T) {
	domingo := time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC)
	for texto, quiero := range map[string]string{
		"martes y viernes": "2026-12-22", "Miércoles": "2026-12-23", "sábados y domingos": "2026-12-26",
		"domingo": "2026-12-27", "cuando puede": "", "": "",
	} {
		got := dominio.ProximaVisita(texto, domingo)
		if (got == nil && quiero != "") || (got != nil && *got != quiero) {
			t.Errorf("%q = %v; quiero %q", texto, got, quiero)
		}
	}
}
