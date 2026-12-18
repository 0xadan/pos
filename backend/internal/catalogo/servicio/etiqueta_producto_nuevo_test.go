// RF-13 CP-74 (T-PC6-19, propuesta 0049): el alta de un producto con precio,
// también la rápida desde la caja, deja su etiqueta PENDIENTE con motivo
// PRODUCTO_NUEVO en la misma transacción del alta. La importación inicial y
// los productos de precio libre no encolan; hay una sola pendiente por producto.
package servicio_test

import (
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
)

func TestAlta_EncolaEtiquetaProductoNuevo(t *testing.T) {
	e := nuevoEntorno(t, true)
	ctx := conCaja(t)

	// Los genéricos sembrados no encolan.
	if n := e.contar("SELECT count(*) FROM cola_etiqueta"); n != 0 {
		t.Fatalf("hay %d etiquetas antes de cualquier alta; quiero 0", n)
	}

	// NORMAL con precio.
	yerba := e.crear(e.yerba("1001"))
	e.unaPendiente(yerba.ID, "PRODUCTO_NUEVO")

	// PESABLE con precio por kg.
	jamon := e.crear(e.jamon())
	e.unaPendiente(jamon.ID, "PRODUCTO_NUEVO")

	// PRECIO_LIBRE no lleva precio fijo: no encola.
	libre, err := e.svc.CrearProducto(ctx, dominio.DatosProducto{Nombre: "Promo del día",
		CategoriaID: e.categoria("Almacén", "Almacén"), Tipo: dominio.TipoPrecioLibre,
		CodigoGenerico: ptr("07"), MargenEstimadoPB: pb(2000)})
	if err != nil {
		t.Fatal(err)
	}
	if c := e.cola(libre.ID); len(c) != 0 {
		t.Errorf("un precio libre encoló %+v; quiero nada", c)
	}

	// Un alta rechazada no deja etiqueta (misma transacción).
	repetido := e.yerba("1001")
	if _, err := e.svc.CrearProducto(ctx, repetido); err == nil {
		t.Fatal("alta con referencia repetida: quiero error")
	}
	if n := e.contar("SELECT count(*) FROM cola_etiqueta"); n != 2 {
		t.Errorf("hay %d etiquetas; quiero 2 (yerba y jamón)", n)
	}

	// Cambiar el precio antes de imprimir no agrega otra: queda una sola pendiente.
	d := datosDe(yerba)
	d.PrecioVentaCentavos = centavos(480_000)
	if _, err := e.svc.ModificarProducto(ctx, yerba.ID, d); err != nil {
		t.Fatal(err)
	}
	e.unaPendiente(yerba.ID, "PRECIO_MANUAL")
}

func TestAltaRapida_EncolaEtiquetaProductoNuevo(t *testing.T) {
	e := nuevoEntorno(t, true)

	r, err := e.svc.CrearProductoConCodigo(conCaja(t), servicio.DatosProductoRapido{
		Codigo: "7790000000010", Nombre: "Alfajor triple", PrecioVentaCentavos: 150_000,
		CategoriaID: e.categoria("Almacén", "General"),
	})
	if err != nil {
		t.Fatal(err)
	}
	e.unaPendiente(r.Producto.ID, "PRODUCTO_NUEVO")

	// Un código repetido revierte el alta entera: ni producto ni etiqueta nuevos.
	_, err = e.svc.CrearProductoConCodigo(conCaja(t), servicio.DatosProductoRapido{
		Codigo: "7790000000010", Nombre: "Otro alfajor", PrecioVentaCentavos: 160_000,
		CategoriaID: e.categoria("Almacén", "General"),
	})
	quiereCodigo(t, err, "codigo_barra_repetido")
	if n := e.contar("SELECT count(*) FROM cola_etiqueta"); n != 1 {
		t.Errorf("hay %d etiquetas; quiero 1", n)
	}
}

func TestImportacion_NoEncolaEtiquetas(t *testing.T) {
	e := nuevoEntorno(t, true)
	csv := []byte("referencia;nombre;barra;precio;categoria_nombre\n6000;Queso Cremoso;7790009000011;800.0;Lácteos Importados\n")
	if _, err := e.svc.ImportarStarPOS(conCaja(t), csv, dominio.OpcionesImportacion{}); err != nil {
		t.Fatal(err)
	}
	if n := e.contar("SELECT count(*) FROM producto WHERE nombre = 'Queso Cremoso'"); n != 1 {
		t.Fatalf("la importación no creó el producto (%d)", n)
	}
	if n := e.contar("SELECT count(*) FROM cola_etiqueta"); n != 0 {
		t.Errorf("la importación encoló %d etiquetas; quiero 0", n)
	}
}
