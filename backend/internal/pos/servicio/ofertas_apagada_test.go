// RN-25 CP-150 (T-NUE-157, tanda 2): con la oferta apagada, lo ya cargado en el ticket no cambia y lo nuevo entra sin
// ella (escaneo, «+», retomar, deshacer y ofertas que se pisan). Catálogo y ofertas reales, con el puerto cableado.
package servicio_test

import (
	"testing"
	"time"

	catofertas "pos/backend/internal/catalogo/adaptadores/ofertas"
	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	ofservicio "pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/shared/dinero"
)

const codYerba = "7790387000040"

// subirCosto registra una compra, que es como sube un costo en el local.
func subirCosto(t *testing.T, e *entornoCobro, producto, costo int64) {
	t.Helper()
	ctx := conCaja(t)
	prov, err := e.cat.CrearProveedor(ctx, catdominio.DatosProveedor{Nombre: "Distribuidora Sur"})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.cat.RegistrarCompra(ctx, catservicio.PedidoCompra{ClaveSolicitud: "sube", ProveedorID: prov.ID,
		Fecha: e.reloj.Ahora().Add(-24 * time.Hour).Format("2006-01-02"), Lineas: []catdominio.LineaCompra{{ProductoID: producto,
			Modo: catdominio.ModoUnidad, Cantidad: 1000, CostoUnitario: dinero.Centavos(costo)}}}); err != nil {
		t.Fatalf("RegistrarCompra: %v", err)
	}
}

func primeraLinea(t *testing.T, v dominio.Venta) int64 {
	t.Helper()
	for _, it := range v.Items {
		if it.Tipo == dominio.ItemProducto && it.CantidadMilesimas > 0 {
			return it.ID
		}
	}
	t.Fatal("ticket sin líneas")
	return 0
}

func TestOfertaApagada_EnLaCaja_CP150(t *testing.T) {
	e := nuevoEntornoCobro(t)
	y := e.prepararProducto("Yerba", 190_000, codYerba) // costo $950
	ofs := cablearOfertas(t, e, e.pos)
	e.cat.ConAlCambiarPrecios(catofertas.Nuevo(ofs))
	o, err := ofs.Crear(ctxDueno(e), vigenteOf(ofservicio.PedidoOferta{Titulo: "Yerba a $1.500", Tipo: "PRECIO",
		PrecioCentavos: 150_000, Items: []ofservicio.ItemPedido{unItem(y.ID, "ITEM")}}))
	if err != nil {
		t.Fatal(err)
	}
	v := e.escanear(codYerba, 2)
	if v.TotalFinalCentavos != 300_000 {
		t.Fatalf("con la oferta = %d; quiero 300000", v.TotalFinalCentavos)
	}
	linea := primeraLinea(t, v)

	subirCosto(t, e, y.ID, 160_000)
	if n := e.contar("SELECT count(*) FROM oferta_apagada WHERE oferta_id = ? AND resuelta_en IS NULL AND motivo = 'SUBIO_COSTO'", o.ID); n != 1 {
		t.Fatalf("apagados abiertos = %d; quiero 1", n)
	}
	quiero := func(paso string, v dominio.Venta, err error, total int64) {
		t.Helper()
		if err != nil || int64(v.TotalFinalCentavos) != total {
			t.Fatalf("%s: total %d, %v; quiero %d", paso, v.TotalFinalCentavos, err, total)
		}
	}
	v, err = e.pos.SumarItem(conCaja(t), linea)
	quiero("«+» en la línea con oferta", v, err, 490_000)
	quiero("escaneo", e.escanear(codYerba, 1), nil, 680_000)

	p, err := e.pos.PausarTicketEnCurso(conCaja(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.pos.RetomarTicketEnEspera(conCaja(t), p.Pausada.ID); err != nil {
		t.Fatal(err)
	}
	if r := ticketEnCurso(t, e); r.total != 680_000 {
		t.Fatalf("retomado = %d; quiero 680000", r.total)
	}
	v, err = e.pos.QuitarItem(conCaja(t), linea)
	quiero("quitar la línea con oferta", v, err, 380_000)
	v, err = e.pos.RestaurarItem(conCaja(t), v.ID, linea)
	quiero("deshacer", v, err, 680_000)
}

// Con dos ofertas que se pisan, la línea va sin oferta y el descuento es un AJUSTE: la unidad nueva no lo agranda.
func TestOfertaApagada_SePisan_EnLaCaja(t *testing.T) {
	e := nuevoEntornoCobro(t)
	y := e.prepararProducto("Yogur", 190_000, codYerba)
	ofs := cablearOfertas(t, e, e.pos)
	e.cat.ConAlCambiarPrecios(catofertas.Nuevo(ofs))
	cantidad, err := ofs.Crear(ctxDueno(e), yogures2x3500(y.ID)) // $1.750 por unidad
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ofs.Crear(ctxDueno(e), vigenteOf(ofservicio.PedidoOferta{Titulo: "Yogur a $1.800", Tipo: "PRECIO",
		PrecioCentavos: 180_000, Items: []ofservicio.ItemPedido{unItem(y.ID, "ITEM")}})); err != nil {
		t.Fatal(err)
	}
	v := e.escanear(codYerba, 3)
	if v.TotalFinalCentavos != 530_000 {
		t.Fatalf("tres = %d; quiero 530000", v.TotalFinalCentavos)
	}
	ajustado := func() (n int64) {
		for _, it := range ticketEnCurso(t, e).activos {
			if it.Tipo == dominio.ItemAjuste && it.OfertaID != nil && *it.OfertaID == cantidad.ID {
				n += int64(it.ImporteCentavos)
			}
		}
		return n
	}
	antes := ajustado()
	linea := primeraLinea(t, v)

	subirCosto(t, e, y.ID, 178_000) // apaga la de cantidad ($1.750), no la de $1.800
	if v := e.escanear(codYerba, 1); v.TotalFinalCentavos != 710_000 {
		t.Fatalf("cuarta por escaneo = %d; quiero 710000 (530000 + 180000)", v.TotalFinalCentavos)
	}
	v, err = e.pos.SumarItem(conCaja(t), linea)
	if err != nil || v.TotalFinalCentavos != 890_000 {
		t.Fatalf("quinta por «+» = %d, %v; quiero 890000", v.TotalFinalCentavos, err)
	}
	if got := ajustado(); got != antes {
		t.Errorf("descuento de la oferta apagada = %d; quiero %d, sin cambios", got, antes)
	}
}

// RN-25 CP-150: con ofertas que se pisan, Supr de una unidad no le saca la apagada a las que quedan.
func TestOfertaApagada_SuprBajaUnaUnidad_EnLaCaja_CP150(t *testing.T) {
	e := nuevoEntornoCobro(t)
	y := e.prepararProducto("Yogur", 200_000, codYerba)
	ofs := cablearOfertas(t, e, e.pos)
	e.cat.ConAlCambiarPrecios(catofertas.Nuevo(ofs))
	nueve := yogures2x3500(y.ID)
	nueve.Titulo, nueve.CantidadMinima, nueve.PrecioCentavos = "9 yogures a $15.000", 9, 1_500_000
	if _, err := ofs.Crear(ctxDueno(e), nueve); err != nil {
		t.Fatal(err)
	}
	if _, err := ofs.Crear(ctxDueno(e), vigenteOf(ofservicio.PedidoOferta{Titulo: "Yogur a $1.800", Tipo: "PRECIO",
		PrecioCentavos: 180_000, Items: []ofservicio.ItemPedido{unItem(y.ID, "ITEM")}})); err != nil {
		t.Fatal(err)
	}
	v := e.escanear(codYerba, 3)
	if v.TotalFinalCentavos != 540_000 {
		t.Fatalf("tres = %d; quiero 540000", v.TotalFinalCentavos)
	}
	linea := primeraLinea(t, v)

	subirCosto(t, e, y.ID, 181_000)
	v, err := e.pos.SuprimirItem(conCaja(t), linea)
	if err != nil || v.TotalFinalCentavos != 360_000 {
		t.Fatalf("Supr de 1 unidad = %d, %v; quiero 360000", v.TotalFinalCentavos, err)
	}
}
