// RN-25 (T-NUE-157, tanda 2): cada transacción que cambia costos avisa una sola vez por el puerto, al final y con todos
// los productos juntos; si el puerto falla, el cambio se deshace. Puerto falso.
package servicio_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

type avisoPrecios struct {
	llamadas [][]servicio.CambioProducto
	falla    error
}

func (a *avisoPrecios) PreciosCambiados(_ context.Context, _ db.Ejecutor, c []servicio.CambioProducto) error {
	orden := slices.Clone(c)
	slices.SortFunc(orden, func(x, y servicio.CambioProducto) int { return int(x.ProductoID - y.ProductoID) })
	a.llamadas = append(a.llamadas, orden)
	return a.falla
}

func (a *avisoPrecios) quiere(t *testing.T, paso string, cambios ...servicio.CambioProducto) {
	t.Helper()
	if len(a.llamadas) != 1 || !slices.Equal(a.llamadas[0], cambios) {
		t.Errorf("%s: avisos = %+v; quiero uno con %+v", paso, a.llamadas, cambios)
	}
	a.llamadas = nil
}

func subio(id int64) servicio.CambioProducto {
	return servicio.CambioProducto{ProductoID: id, SubioCosto: true}
}
func bajo(id int64) servicio.CambioProducto { return servicio.CambioProducto{ProductoID: id} }

func TestAlCambiarPrecios_UnAvisoPorTransaccion(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	a, b := e.normalGrupo("Yogur", 190_000, 110_000), e.normalGrupo("Yogur frutilla", 190_000, 100_000)
	puerto := &avisoPrecios{}
	e.svc.ConAlCambiarPrecios(puerto)

	c := e.comprar(pedido("k1", prov, porUnidad(a.ID, 1000, 120_000), porUnidad(b.ID, 1000, 130_000)))
	puerto.quiere(t, "compra", subio(a.ID), subio(b.ID))
	if _, err := e.svc.AnularCompra(conCaja(t), c.ID); err != nil {
		t.Fatal(err)
	}
	puerto.quiere(t, "anular compra", bajo(a.ID), bajo(b.ID))

	g, err := e.svc.CrearGrupo(conCaja(t), "Yogures", &a.ID)
	if err != nil {
		t.Fatal(err)
	}
	puerto.llamadas = nil
	if _, _, err := e.svc.SumarAGrupo(conCaja(t), g.ID, b.ID, true); err != nil {
		t.Fatal(err)
	}
	puerto.quiere(t, "sumar al grupo", subio(b.ID)) // $1.000 pasa al costo del grupo, $1.100

	if _, err := e.svc.ModificarGrupo(conCaja(t), g.ID, servicio.DatosGrupo{Nombre: "Yogures",
		PrecioVentaCentavos: centavos(190_000), CostoCentavos: centavos(150_000), ConfirmarGrupo: true}); err != nil {
		t.Fatal(err)
	}
	puerto.quiere(t, "costo del grupo", subio(a.ID), subio(b.ID))
}

func TestAlCambiarPrecios_ElErrorDeshaceElCambio(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	y := e.normalGrupo("Yogur", 190_000, 110_000)
	falla := errors.New("base rota")
	e.svc.ConAlCambiarPrecios(&avisoPrecios{falla: falla})

	_, _, err := e.svc.RegistrarCompra(conCaja(t), pedido("k1", prov, porUnidad(y.ID, 1000, 170_000)))
	if !errors.Is(err, falla) {
		t.Fatalf("RegistrarCompra = %v; quiero el error del puerto", err)
	}
	e.sinCompra()
	if got := e.producto(y.ID).CostoCentavos; got != 110_000 {
		t.Errorf("costo = %d; quiero 110000 (sin cambios)", got)
	}
}

// entornoConAviso deja dos yogures sueltos (costo $1.100 y $1.000) y el puerto falso puesto después de las altas.
func entornoConAviso(t *testing.T) (e *entorno, puerto *avisoPrecios, a, b dominio.Producto) {
	t.Helper()
	e = nuevoEntorno(t, true)
	alta := func(ref, nombre string, costo int64) dominio.Producto {
		return e.crearSinEtiqueta(dominio.DatosProducto{Referencia: ptr(ref), Nombre: nombre,
			CategoriaID: e.categoria("Almacén", "General"), Tipo: dominio.TipoNormal,
			CostoCentavos: dinero.Centavos(costo), PrecioVentaCentavos: centavos(190_000)})
	}
	a, b = alta("9001", "Yogur", 110_000), alta("9002", "Yogur frutilla", 100_000)
	puerto = &avisoPrecios{}
	e.svc.ConAlCambiarPrecios(puerto)
	return e, puerto, a, b
}

// RN-25
func TestAlCambiarPrecios_AumentoMasivo(t *testing.T) {
	e, puerto, a, b := entornoConAviso(t)
	p := bebidasMas10(a.CategoriaID)
	v, err := e.svc.PrevisualizarAumento(conCaja(t), p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.AplicarAumento(conCaja(t), p, v.Huella); err != nil {
		t.Fatal(err)
	}
	puerto.quiere(t, "aumento masivo", bajo(a.ID), bajo(b.ID))
}

// RN-25
func TestAlCambiarPrecios_Importador(t *testing.T) {
	e, puerto, a, b := entornoConAviso(t)
	const csv = "referencia;nombre;barra;precio;costo;iva;categoria_nombre;marca_nombre\n" +
		"9001;Yogur;;1900.0;1300.0;0;General;\n9002;Yogur frutilla;;1900.0;1400.0;0;General;\n"
	actualizar := true
	if _, err := e.svc.ImportarStarPOS(conCaja(t), []byte(csv), dominio.OpcionesImportacion{ActualizarExistentes: &actualizar}); err != nil {
		t.Fatal(err)
	}
	puerto.quiere(t, "importador", subio(a.ID), subio(b.ID))
}

// RN-25
func TestAlCambiarPrecios_PrecioDesdeElCelular(t *testing.T) {
	e, puerto, a, _ := entornoConAviso(t)
	if _, err := e.svc.CambiarPrecioDesdeCelular(conCaja(t), servicio.PrecioCelular{ProductoID: a.ID,
		Precio: 200_000, Visto: 190_000, Clave: "clave-precio-rn25-0001"}); err != nil {
		t.Fatal(err)
	}
	puerto.quiere(t, "precio desde el celular", bajo(a.ID))
}

// RN-25: un alta suelta no cambia el costo de nada que ya esté en una oferta; a lo sumo avisa una vez, por el nuevo.
func TestAlCambiarPrecios_AltaDesdeElCelular(t *testing.T) {
	e, puerto, a, _ := entornoConAviso(t)
	res, err := e.svc.AltaDesdeCelular(conCaja(t), servicio.AltaCelular{Nombre: "Flan", CategoriaID: a.CategoriaID,
		Precio: 150_000, Costo: 90_000, Clave: "clave-alta-rn25-000001"})
	if err != nil {
		t.Fatal(err)
	}
	if n := len(puerto.llamadas); n > 1 {
		t.Errorf("alta desde el celular: %d avisos; quiero uno como mucho", n)
	}
	for _, c := range puerto.llamadas {
		if len(c) != 1 || c[0].ProductoID != res.Producto.ID {
			t.Errorf("alta desde el celular: aviso = %+v; quiero solo el producto %d", c, res.Producto.ID)
		}
	}
}

// RN-25
func TestAlCambiarPrecios_PreciosDeUnaCompra(t *testing.T) {
	e, puerto, a, b := entornoConAviso(t)
	prov := e.proveedor("Distribuidora Sur")
	c := e.comprar(pedido("k1", prov, porUnidad(a.ID, 1000, 120_000), porUnidad(b.ID, 1000, 130_000)))
	puerto.llamadas = nil
	if _, err := e.svc.AplicarPreciosCompra(conCaja(t), c.ID, []servicio.PrecioAAplicar{
		{ProductoID: a.ID, Precio: 210_000}, {ProductoID: b.ID, Precio: 220_000}}); err != nil {
		t.Fatal(err)
	}
	puerto.quiere(t, "precios de la compra", bajo(a.ID), bajo(b.ID))
}

// RN-25: el genérico no tiene precio ni costo; tocarle el margen no puede avisar más de una vez ni decir que subió.
func TestAlCambiarPrecios_Genericos(t *testing.T) {
	e, g := entornoGenericos(t)
	previo := e.producto(e.generico("02"))
	puerto := &avisoPrecios{}
	e.svc.ConAlCambiarPrecios(puerto)
	d := servicio.DatosGenerico{Nombre: "Pan francés", CategoriaID: previo.CategoriaID, MargenEstimadoPB: 3500}
	if _, err := g.Modificar(conCaja(t), "02", d, pinGenericos); err != nil {
		t.Fatal(err)
	}
	if len(puerto.llamadas) != 0 {
		t.Errorf("genérico: avisos = %+v; quiero ninguno (no cambió precio ni costo)", puerto.llamadas)
	}
}

// RN-25: juntar los sueltos pendientes en un grupo les cambia el grupo y el costo; un solo aviso con los dos.
func TestAlCambiarPrecios_PendientesDeGrupo(t *testing.T) {
	e, puerto, a, b := entornoConAviso(t)
	if _, err := e.svc.JuntarEnGrupo(conCaja(t), "Yogures", []int64{a.ID, b.ID}, 190_000); err != nil {
		t.Fatal(err)
	}
	puerto.quiere(t, "juntar en un grupo", bajo(a.ID), subio(b.ID)) // $1.000 pasa al costo más alto, $1.100
}

// RN-25
func TestAlCambiarPrecios_Reactivar(t *testing.T) {
	e, puerto, a, _ := entornoConAviso(t)
	if err := e.svc.BajaProducto(conCaja(t), a.ID); err != nil {
		t.Fatal(err)
	}
	puerto.llamadas = nil
	if err := e.svc.ReactivarProducto(conCaja(t), a.ID); err != nil {
		t.Fatal(err)
	}
	puerto.quiere(t, "reactivar", bajo(a.ID))
}
