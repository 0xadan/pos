package servicio_test

import (
	"strings"
	"testing"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/dinero"
)

func (e *entorno) cheddarA(precio dinero.Centavos) servicio.PedidoOferta {
	return e.vigente(servicio.PedidoOferta{Titulo: "Cheddar", Tipo: dominio.TipoPrecio, PrecioCentavos: precio,
		Items: []servicio.ItemPedido{{ProductoID: e.cheddar, CantidadMilesimas: 250, Rol: dominio.RolItem}}})
}

// RF-14 RN-25 CP-88 (propuesta 0130): la oferta por kilo se guarda por 1 kg aunque llegue otra cantidad; bajo el
// piso (costo $8.000/kg, 15 % = $9.200) pide el PIN; el ritmo va al gramo y el cartel sabe el rubro.
func TestOfertaPorKilo_CrearPisoYRitmo(t *testing.T) {
	e := nuevoEntorno(t)
	_, err := e.svc.Crear(e.ctx, e.cheddarA(919_900))
	quiere(t, err, "bajo_piso", "")
	o := e.crear(e.cheddarA(920_000))
	if o.Items[0].CantidadMilesimas != 1000 || o.Evaluacion.MargenCentavos != 120_000 || o.Items[0].RubroNombre != "Almacén" {
		t.Errorf("oferta = %+v, %+v", o.Items[0], o.Evaluacion)
	}
	e.svc.ConVentas(&ventasDetalle{vendido: 30_100}, dominio.ConfigCombosPorDefecto()) // 1,003 kg por día
	r, err := e.svc.RitmoDeOferta(e.ctx, o)
	if err != nil || r == nil || r.VendiaPorDia != 1003 || r.NecesitaPorDia != 3344 { // 1,003 × 4.000 / 1.200 = 3,3433
		t.Errorf("ritmo = %+v, %v; quiero 1003 y 3344", r, err)
	}
}

// RF-57 RF-73 (propuesta 0130, lámina 0130-2): el mensaje y la imagen de una oferta por kilo de fiambrería dicen los 100 g,
// como el cartel; en los demás rubros, solo el kilo.
func TestPublicacion_PorKilo(t *testing.T) {
	e := nuevoEntorno(t)
	o := e.crear(e.cheddarA(1_000_000))
	p, err := e.svc.Publicacion(e.ctx, o.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p.TextoPropuesto, " a $10.000 el kilo\n") || p.Precio100Centavos != 0 {
		t.Errorf("almacén: %q, %d", p.TextoPropuesto, p.Precio100Centavos)
	}
	if _, err := e.base.Escritor().ExecContext(e.ctx, `UPDATE producto SET categoria_id = (SELECT c.id FROM categoria c JOIN rubro r ON r.id = c.rubro_id
		WHERE r.nombre = 'Fiambrería' ORDER BY c.id LIMIT 1) WHERE id = ?`, e.cheddar); err != nil {
		t.Fatal(err)
	}
	if p, err = e.svc.Publicacion(e.ctx, o.ID); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(p.TextoPropuesto, " a $1.000 los 100 g · $10.000 el kilo\n") || p.Precio100Centavos != 100_000 || p.Normal100Centavos != 120_000 {
		t.Errorf("fiambrería: %q, %d y %d", p.TextoPropuesto, p.Precio100Centavos, p.Normal100Centavos)
	}
}

// RF-14: el borrador rápido de un solo producto también sirve por kilo; en un combo el pesable sigue sin entrar.
func TestBorradorConProductos_PorKilo(t *testing.T) {
	e := nuevoEntorno(t)
	b, err := e.svc.BorradorConProductos(e.ctx, []int64{e.cheddar})
	if err != nil {
		t.Fatal(err)
	}
	if b.Tipo != dominio.TipoPrecio || b.PrecioCentavos >= 1_200_000 || b.PrecioCentavos < 920_000 || !b.Evaluacion.CumplePiso {
		t.Errorf("borrador = %+v", b.Oferta)
	}
	_, err = e.svc.BorradorConProductos(e.ctx, []int64{e.cheddar, e.pan})
	quiere(t, err, "datos_invalidos", "Los productos por peso solo van en una oferta de precio o en una venta cruzada. Armala desde Ofertas.")
}
