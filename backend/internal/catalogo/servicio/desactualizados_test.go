// RF-45 RF-36 RF-40 RN-21 @PC-6 HU-15 "Panel del Dueño" (parte de precio) y RF-36 (nota de
// vencimiento), T-PC6-05 Tanda 2: SQLite en t.TempDir() y reloj falso, sin internet.
//
// Contrato que asumen estas pruebas (catalogo/servicio; lo implementa la tanda 2 de producción):
//
//	func (*Servicio) FijarDiasPrecioDesactualizado(f func() int) // X de features.json, leído en cada consulta
//	func (*Servicio) PreciosDesactualizados(ctx, desde, limite int) (ListaDesactualizados, error)
//	func (*Servicio) CambiarNotaVencimiento(ctx, id int64, nota *string) (dominio.Producto, error)
//	type ListaDesactualizados struct {
//		Dias int; ActualizadoAntesDe time.Time; Total int; Productos []ProductoDesactualizado
//	}
//	type ProductoDesactualizado struct {
//		ProductoID int64; Nombre string; Tipo dominio.Tipo
//		PrecioActualizadoEn time.Time; DiasSinCambio int
//	}
//
// Total cuenta todos los desactualizados (sin desde/limite). Desactualizado: activo, NORMAL o
// PESABLE y ahora − precio_actualizado_en > X × 24 h (estricto). Orden: el más viejo, después id.
// Nota inválida (más de 120 letras) = dominio.Error datos_invalidos; producto inexistente = no_existe.
package servicio_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
)

const unDia = 24 * time.Hour

// conX fija X (días) fijo en el servicio.
func (e *entorno) conX(x int) {
	e.svc.FijarDiasPrecioDesactualizado(func() int { return x })
}

func (e *entorno) lista(desde, limite int) servicio.ListaDesactualizados {
	e.t.Helper()
	l, err := e.svc.PreciosDesactualizados(conCaja(e.t), desde, limite)
	if err != nil {
		e.t.Fatalf("PreciosDesactualizados(%d, %d): %v", desde, limite, err)
	}
	return l
}

// estaDesactualizado dice si el producto figura en la lista completa.
func (e *entorno) estaDesactualizado(id int64) bool {
	e.t.Helper()
	for _, p := range e.lista(0, 500).Productos {
		if p.ProductoID == id {
			return true
		}
	}
	return false
}

func (e *entorno) nombresDesact(l servicio.ListaDesactualizados) []string {
	var n []string
	for _, p := range l.Productos {
		n = append(n, p.Nombre)
	}
	return n
}

func quiereDesact(t *testing.T, got []string, quiero ...string) {
	t.Helper()
	if strings.Join(got, "|") != strings.Join(quiero, "|") {
		t.Errorf("productos = %q; quiero %q", got, quiero)
	}
}

// arroz es un NORMAL de Almacén/General a $2.500.
func (e *entorno) arroz() dominio.Producto {
	d := e.yerba("4001")
	d.Nombre, d.Marca, d.PrecioVentaCentavos = "Arroz 1kg", nil, centavos(250000)
	return e.crear(d)
}

// HU-15 "Panel del Dueño" (precio): Arroz 1kg sin tocar hace 45 días, X = 30.
func TestDesactualizados_HU15_Arroz45Dias(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.conX(30)
	arroz := e.arroz()
	e.reloj.Avanzar(35 * unDia)
	d := e.yerba("4002")
	d.Nombre = "Yerba reciente"
	reciente := e.crear(d) // cambiado hace 10 días al llegar a +45
	e.reloj.Avanzar(10 * unDia)

	l := e.lista(0, 100)
	if l.Dias != 30 || l.Total != 1 || len(l.Productos) != 1 {
		t.Fatalf("lista = %+v; quiero dias 30, total 1, 1 producto", l)
	}
	if want := inicio.Add(45*unDia - 30*unDia); !l.ActualizadoAntesDe.Equal(want) {
		t.Errorf("ActualizadoAntesDe = %v; quiero %v", l.ActualizadoAntesDe, want)
	}
	p := l.Productos[0]
	if p.ProductoID != arroz.ID || p.Nombre != "Arroz 1kg" || p.DiasSinCambio != 45 ||
		!p.PrecioActualizadoEn.Equal(inicio) || p.Tipo != dominio.TipoNormal {
		t.Errorf("producto = %+v; quiero Arroz 1kg con 45 días sin cambio", p)
	}
	if e.estaDesactualizado(reciente.ID) {
		t.Errorf("el producto de hace 10 días no debe figurar")
	}
}

// RF-45: X días exactos = no; un milisegundo más = sí.
func TestDesactualizados_LimiteXyXmas1(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.conX(30)
	arroz := e.arroz()
	e.reloj.Avanzar(30 * unDia)
	if e.estaDesactualizado(arroz.ID) || e.lista(0, 100).Total != 0 {
		t.Errorf("a X días exactos no debe figurar")
	}
	e.reloj.Avanzar(time.Millisecond)
	l := e.lista(0, 100)
	if l.Total != 1 || len(l.Productos) != 1 || l.Productos[0].ProductoID != arroz.ID || l.Productos[0].DiasSinCambio != 30 {
		t.Errorf("a X días + 1 ms: %+v; quiero el arroz con 30 días sin cambio", l)
	}
}

// RF-45 RF-40 RF-37: qué caminos mueven precio_actualizado_en (los que pasan por guardar) y cuáles no.
func TestDesactualizados_Caminos(t *testing.T) {
	const csvAlta = "referencia;nombre;barra;precio;costo;iva;categoria_nombre;marca_nombre\n" +
		"4005;Arcor Fideo 500g;;120.0;50.0;21.0;General;\n"
	const csvPrecioNuevo = "referencia;nombre;barra;precio;costo;iva;categoria_nombre;marca_nombre\n" +
		"4005;Arcor Fideo 500g;;135.0;50.0;21.0;General;\n"
	type caso struct {
		nombre  string
		sale    bool // true: el precio se movió y deja de figurar
		pesable bool
		actuar  func(e *entorno, p dominio.Producto)
	}
	cambiar := func(pr dominio.PreciosACambiar, o dominio.OrigenPrecio) func(*entorno, dominio.Producto) {
		return func(e *entorno, p dominio.Producto) {
			if _, err := e.svc.CambiarPrecios(conCaja(e.t), p.ID, pr, o); err != nil {
				e.t.Fatalf("CambiarPrecios: %v", err)
			}
		}
	}
	casos := []caso{
		{"precio manual", true, false, cambiar(dominio.PreciosACambiar{PrecioVentaCentavos: centavos(260000)}, dominio.OrigenManual)},
		{"precio por kg manual", true, true, cambiar(dominio.PreciosACambiar{PrecioKgCentavos: centavos(1_300_000)}, dominio.OrigenManual)},
		{"PUT completo con precio nuevo", true, false, func(e *entorno, p dominio.Producto) {
			d := datosDe(p)
			d.PrecioVentaCentavos = centavos(270000)
			if _, err := e.svc.ModificarProducto(conCaja(e.t), p.ID, d); err != nil {
				e.t.Fatal(err)
			}
		}},
		{"aumento por porcentaje", true, false, func(e *entorno, p dominio.Producto) {
			e.svc.FijarRedondeoPrecio(5000)
			ped := dominio.PedidoAumento{Filtro: dominio.FiltroAumento{CategoriaID: p.CategoriaID},
				Tipo: dominio.AumentoPorcentaje, ValorPB: 1000}
			v, err := e.svc.PrevisualizarAumento(conCaja(e.t), ped)
			if err != nil {
				e.t.Fatal(err)
			}
			if _, err := e.svc.AplicarAumento(conCaja(e.t), ped, v.Huella); err != nil {
				e.t.Fatal(err)
			}
		}},
		{"costo manual", false, false, cambiar(dominio.PreciosACambiar{CostoCentavos: centavos(100000)}, dominio.OrigenManual)},
		{"compra con costo nuevo", false, false, cambiar(dominio.PreciosACambiar{CostoCentavos: centavos(120000)}, dominio.OrigenCompra)},
		{"PUT completo sin cambiar el precio", false, false, func(e *entorno, p dominio.Producto) {
			d := datosDe(p)
			d.Nombre = "Arroz 1 kg largo"
			if _, err := e.svc.ModificarProducto(conCaja(e.t), p.ID, d); err != nil {
				e.t.Fatal(err)
			}
		}},
		{"categorización", false, false, func(e *entorno, p dominio.Producto) {
			c := conMarca(cambio(p), "Gallo")
			e.aplicar(c)
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntorno(t, true)
			e.conX(30)
			p := e.arroz()
			if c.pesable {
				p = e.crear(e.jamon())
			}
			e.reloj.Avanzar(40 * unDia)
			if !e.estaDesactualizado(p.ID) {
				t.Fatalf("antes de actuar a +40 días debería figurar")
			}
			c.actuar(e, p)
			if got := e.estaDesactualizado(p.ID); got == c.sale {
				t.Errorf("figura = %v; quiero %v", got, !c.sale)
			}
		})
	}
	t.Run("actualización del importador", func(t *testing.T) {
		e := nuevoEntorno(t, true)
		e.conX(30)
		if _, err := e.svc.ImportarStarPOS(conCaja(t), []byte(csvAlta), dominio.OpcionesImportacion{}); err != nil {
			t.Fatal(err)
		}
		fideo := e.productoPorRef("4005")
		e.reloj.Avanzar(40 * unDia)
		if !e.estaDesactualizado(fideo.ID) {
			t.Fatalf("importado figura desde el alta (hueco 4)")
		}
		act := true
		if _, err := e.svc.ImportarStarPOS(conCaja(t), []byte(csvPrecioNuevo), dominio.OpcionesImportacion{ActualizarExistentes: &act}); err != nil {
			t.Fatal(err)
		}
		if e.estaDesactualizado(fideo.ID) {
			t.Errorf("tras actualizar el precio por importación no debe figurar")
		}
	})
}

// RF-45: inactivos y PRECIO_LIBRE fuera; PESABLE dentro; orden; desde/limite/total.
func TestDesactualizados_Filtros(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.conX(30)
	jamon := e.crear(e.jamon()) // t0
	e.reloj.Avanzar(5 * unDia)
	arroz := e.arroz() // t0+5
	d := e.yerba("4002")
	d.Nombre = "Azúcar"
	azucar := e.crear(d) // t0+5, mismo instante que el arroz: desempata por id
	d2 := e.yerba("4003")
	d2.Nombre = "Baja"
	baja := e.crear(d2)
	if err := e.svc.BajaProducto(conCaja(t), baja.ID); err != nil {
		t.Fatal(err)
	}
	e.crear(dominio.DatosProducto{Nombre: "Hielo suelto", CategoriaID: e.categoria("Almacén", "General"),
		Tipo: dominio.TipoPrecioLibre, CodigoGenerico: ptr("07"), MargenEstimadoPB: pb(3000)})
	e.reloj.Avanzar(40 * unDia)

	l := e.lista(0, 100)
	quiereDesact(t, e.nombresDesact(l), "Jamón cocido", "Arroz 1kg", "Azúcar")
	if l.Total != 3 || l.Productos[0].ProductoID != jamon.ID || l.Productos[1].ProductoID != arroz.ID ||
		l.Productos[2].ProductoID != azucar.ID {
		t.Errorf("lista = %+v; quiero jamón (45), arroz y azúcar (40), total 3", l)
	}
	if l.Productos[0].DiasSinCambio != 45 || l.Productos[1].DiasSinCambio != 40 {
		t.Errorf("días sin cambio = %d, %d; quiero 45 y 40", l.Productos[0].DiasSinCambio, l.Productos[1].DiasSinCambio)
	}
	if p := e.lista(1, 1); p.Total != 3 || len(p.Productos) != 1 || p.Productos[0].ProductoID != arroz.ID {
		t.Errorf("desde=1 limite=1: %+v; quiero solo el arroz con total 3", p)
	}
	if p := e.lista(3, 10); p.Total != 3 || len(p.Productos) != 0 {
		t.Errorf("desde=3: %+v; quiero vacía con total 3", p)
	}
	if p := e.lista(0, 1); p.Total != 3 || len(p.Productos) != 1 {
		t.Errorf("limite=1: %+v; quiero 1 producto y total 3 (aviso «hay N»)", p)
	}
}

// RF-45: X se lee en cada consulta; cambiarlo no exige reconstruir el servicio.
func TestDesactualizados_XAlInstante(t *testing.T) {
	e := nuevoEntorno(t, true)
	x := 30
	e.svc.FijarDiasPrecioDesactualizado(func() int { return x })
	e.arroz()
	e.reloj.Avanzar(20 * unDia)
	if l := e.lista(0, 100); l.Total != 0 || l.Dias != 30 {
		t.Fatalf("X=30 a los 20 días: %+v; quiero vacía", l)
	}
	x = 15
	if l := e.lista(0, 100); l.Total != 1 || l.Dias != 15 || l.Productos[0].DiasSinCambio != 20 {
		t.Errorf("X=15 a los 20 días: %+v; quiero 1 producto, dias 15", l)
	}
	x = 20
	if l := e.lista(0, 100); l.Total != 0 {
		t.Errorf("X=20 a los 20 días exactos: %+v; quiero vacía", l)
	}
}

func (e *entorno) notaDe(id int64) *string {
	e.t.Helper()
	return e.leer(id).NotaVencimiento
}

func (e *entorno) cambiarNota(id int64, n *string) dominio.Producto {
	e.t.Helper()
	p, err := e.svc.CambiarNotaVencimiento(conCaja(e.t), id, n)
	if err != nil {
		e.t.Fatalf("CambiarNotaVencimiento(%v): %v", n, err)
	}
	return p
}

func quiereNotaVenc(t *testing.T, got *string, quiero string) {
	t.Helper()
	if got == nil || *got != quiero {
		t.Errorf("nota = %v; quiero %q", got, quiero)
	}
}

// RF-36: guardar, leer y borrar; sobrevive al PUT completo, cambio de precio, categorización,
// importador y aumento por %; no mueve precio_actualizado_en ni toca historial.
func TestNotaVencimiento_GuardarYBorrar(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.conX(30)
	p := e.arroz()
	if p.NotaVencimiento != nil {
		t.Fatalf("el alta no trae nota: %v", *p.NotaVencimiento)
	}
	e.reloj.Avanzar(2 * unDia)
	g := e.cambiarNota(p.ID, ptr("  vence 20/1, 6 unidades  "))
	quiereNotaVenc(t, g.NotaVencimiento, "vence 20/1, 6 unidades")
	quiereNotaVenc(t, e.notaDe(p.ID), "vence 20/1, 6 unidades")
	if got := e.leer(p.ID); !got.PrecioActualizadoEn.Equal(inicio) {
		t.Errorf("precio_actualizado_en = %v; quiero %v (la nota no lo mueve)", got.PrecioActualizadoEn, inicio)
	}
	if n := len(e.historial(p.ID)); n != 0 {
		t.Errorf("historial = %d filas; la nota no es un precio", n)
	}
	// RF-24: la nota marca updated_at para la sincronización por diferencias.
	if got := e.leer(p.ID); !got.UpdatedAt.Equal(inicio.Add(2 * unDia)) {
		t.Errorf("updated_at = %v; quiero %v (la nota marca el cambio)", got.UpdatedAt, inicio.Add(2*unDia))
	}

	// PUT completo (datosDe no trae la nota), con y sin cambio de precio.
	e.reloj.Avanzar(unDia)
	d := datosDe(e.leer(p.ID))
	d.Nombre = "Arroz largo fino 1kg"
	if _, err := e.svc.ModificarProducto(conCaja(t), p.ID, d); err != nil {
		t.Fatal(err)
	}
	quiereNotaVenc(t, e.notaDe(p.ID), "vence 20/1, 6 unidades")
	d.PrecioVentaCentavos = centavos(260000)
	if _, err := e.svc.ModificarProducto(conCaja(t), p.ID, d); err != nil {
		t.Fatal(err)
	}
	quiereNotaVenc(t, e.notaDe(p.ID), "vence 20/1, 6 unidades")
	if _, err := e.svc.CambiarPrecios(conCaja(t), p.ID, dominio.PreciosACambiar{PrecioVentaCentavos: centavos(270000)}, dominio.OrigenManual); err != nil {
		t.Fatal(err)
	}
	quiereNotaVenc(t, e.notaDe(p.ID), "vence 20/1, 6 unidades")

	// Categorización.
	e.aplicar(conMarca(cambio(e.leer(p.ID)), "Gallo"))
	quiereNotaVenc(t, e.notaDe(p.ID), "vence 20/1, 6 unidades")

	// Aumento por %.
	e.svc.FijarRedondeoPrecio(5000)
	ped := dominio.PedidoAumento{Filtro: dominio.FiltroAumento{CategoriaID: p.CategoriaID}, Tipo: dominio.AumentoPorcentaje, ValorPB: 1000}
	v, err := e.svc.PrevisualizarAumento(conCaja(t), ped)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.AplicarAumento(conCaja(t), ped, v.Huella); err != nil {
		t.Fatal(err)
	}
	quiereNotaVenc(t, e.notaDe(p.ID), "vence 20/1, 6 unidades")

	// Importador (actualiza el precio de un producto con referencia).
	if _, err := e.svc.ImportarStarPOS(conCaja(t), []byte("referencia;nombre;barra;precio;costo;iva;categoria_nombre;marca_nombre\n"+
		"4001;Arroz 1kg;;99.0;50.0;21.0;General;\n"), dominio.OpcionesImportacion{ActualizarExistentes: ptr(true)}); err != nil {
		t.Fatal(err)
	}
	quiereNotaVenc(t, e.notaDe(p.ID), "vence 20/1, 6 unidades")

	// Borrar con "" y con nil.
	if g := e.cambiarNota(p.ID, ptr("   ")); g.NotaVencimiento != nil || e.notaDe(p.ID) != nil {
		t.Errorf("con espacios debe borrar la nota")
	}
	e.cambiarNota(p.ID, ptr("Vence 5/2"))
	if g := e.cambiarNota(p.ID, nil); g.NotaVencimiento != nil || e.notaDe(p.ID) != nil {
		t.Errorf("con nil debe borrar la nota")
	}

	// Errores: 121 letras y producto inexistente.
	_, err = e.svc.CambiarNotaVencimiento(conCaja(t), p.ID, ptr(strings.Repeat("ñ", 121)))
	quiereCodigo(t, err, "datos_invalidos")
	e.cambiarNota(p.ID, ptr(strings.Repeat("ñ", 120)))
	_, err = e.svc.CambiarNotaVencimiento(conCaja(t), 9999, ptr("Vence 1/1"))
	quiereCodigo(t, err, "no_existe")
}

// RF-45: el servicio valida desde y limite por su cuenta (no solo el handler HTTP).
func TestDesactualizados_ValidaPaginado(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.conX(30)
	for _, c := range []struct{ desde, limite int }{{0, 0}, {-1, 10}, {0, -1}} {
		_, err := e.svc.PreciosDesactualizados(conCaja(t), c.desde, c.limite)
		var de *dominio.Error
		if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos || de.Mensaje != "Ese número no es válido." {
			t.Errorf("desde=%d limite=%d: err = %v; quiero datos_invalidos «Ese número no es válido.»", c.desde, c.limite, err)
		}
	}
}

// RF-45: sin función o con X no positivo, el servicio usa 30 días (el valor de config/features.json).
func TestDesactualizados_XPorDefecto(t *testing.T) {
	for _, f := range []func() int{nil, func() int { return 0 }, func() int { return -5 }} {
		e := nuevoEntorno(t, true)
		if f != nil {
			e.svc.FijarDiasPrecioDesactualizado(f)
		}
		e.arroz()
		e.reloj.Avanzar(30 * unDia)
		if l := e.lista(0, 100); l.Dias != 30 || l.Total != 0 {
			t.Errorf("a los 30 días exactos: %+v; quiero Dias 30 y vacía", l)
		}
		e.reloj.Avanzar(time.Millisecond)
		if l := e.lista(0, 100); l.Dias != 30 || l.Total != 1 {
			t.Errorf("a los 30 días + 1 ms: %+v; quiero Dias 30 y 1 producto", l)
		}
	}
}
