// RF-13 RF-40 RF-37 RN-21 @PC-1 HU-06 "Aumento, sangría y Cierre Z" (parte
// historial y cola de etiquetas) y "Precio redondeado al múltiplo más
// cercano" (T-PC1-20, 02-plan.md "Diseño > Aumento masivo", huecos 7, 8 y
// 15). SQLite en t.TempDir(), reloj falso, múltiplo $50.
//
// Contrato que asumen estas pruebas (catalogo/servicio y catalogo/dominio):
//
//	func (*Servicio) FijarRedondeoPrecio(multiplo dinero.Centavos) // redondeo_precio_multiplo_centavos (features.json)
//	type FilaAumento struct {
//		ProductoID int64; Nombre string; Campo dominio.CampoPrecio // PRECIO o PRECIO_KG
//		AntesCentavos, DespuesCentavos dinero.Centavos
//	}
//	type VistaAumento struct { Filas []FilaAumento; PacksConPrecio int; MultiploCentavos dinero.Centavos; Huella string }
//	type ResultadoAumento struct { Cambiados int }
//	func (*Servicio) PrevisualizarAumento(ctx, dominio.PedidoAumento) (VistaAumento, error)          // pool de lectura
//	func (*Servicio) AplicarAumento(ctx, dominio.PedidoAumento, huella string) (ResultadoAumento, error) // una transacción
//	dominio: ErrVistaPreviaVencida ("vista_previa_vencida"), ErrNadaParaAumentar ("nada_para_aumentar"),
//	         CodigoAumentoFueraDeRango = "aumento_fuera_de_rango" (mensaje con el nombre del producto)
//
// Selección: activos NORMAL (precio_venta) y PESABLE (precio_kg) que cumplen
// todos los filtros; nunca PRECIO_LIBRE, costo ni precio de pack. Aplicar
// recalcula todo el lote: si algún producto queda fuera de rango (más de
// $100.000.000 o desborde) responde aumento_fuera_de_rango sin tocar nada,
// antes de mirar la huella; si la huella no coincide, vista_previa_vencida.
package servicio_test

import (
	"database/sql"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
)

// multiploPrueba es el redondeo de HU-06: múltiplos de $50.
const multiploPrueba = dinero.Centavos(5000)

// tiendaAumento es el catálogo de HU-06 con Bebidas.
type tiendaAumento struct {
	*entorno
	bebidas                    int64
	coca, sprite, fanta, hielo dominio.Producto
	cocaZero                   dominio.Producto // misma marca, otra categoría
}

func nuevaTiendaAumento(t *testing.T) *tiendaAumento {
	t.Helper()
	e := nuevoEntorno(t, true)
	e.svc.FijarRedondeoPrecio(multiploPrueba)
	ctx := conCaja(t)
	cat, err := e.svc.CrearCategoria(ctx, dominio.DatosCategoria{
		RubroID: e.rubro("Almacén"), Nombre: "Bebidas", MargenObjetivoPB: 3000,
	})
	if err != nil {
		t.Fatal(err)
	}
	normal := func(nombre, marca string, cat int64, precio, costo int64) dominio.DatosProducto {
		return dominio.DatosProducto{
			Nombre: nombre, Marca: ptr(marca), CategoriaID: cat, Tipo: dominio.TipoNormal,
			CostoCentavos: dinero.Centavos(costo), PrecioVentaCentavos: centavos(precio),
		}
	}
	ta := &tiendaAumento{entorno: e, bebidas: cat.ID}
	ta.coca = e.crearSinEtiqueta(normal("Coca-Cola 2,25 L", "Coca-Cola", cat.ID, 330_000, 200_000))
	ta.sprite = e.crearSinEtiqueta(normal("Sprite 2,25 L", "Sprite", cat.ID, 305_000, 180_000))
	ta.fanta = e.crearSinEtiqueta(normal("Fanta 2,25 L", "Fanta", cat.ID, 300_000, 0))
	if err := e.svc.BajaProducto(ctx, ta.fanta.ID); err != nil {
		t.Fatal(err)
	}
	ta.hielo = e.crearSinEtiqueta(dominio.DatosProducto{
		Nombre: "Hielo suelto", CategoriaID: cat.ID, Tipo: dominio.TipoPrecioLibre,
		CodigoGenerico: ptr("07"), MargenEstimadoPB: pb(3000),
	})
	ta.cocaZero = e.crearSinEtiqueta(normal("Coca-Cola Zero lata", "COCA-COLA", e.categoria("Almacén", "General"), 120_000, 0))
	// Pack de 6 Coca con precio propio: el aumento no lo toca, pero avisa.
	if _, err := e.svc.AgregarCodigo(ctx, ta.coca.ID, "7790000000010",
		dominio.DatosCodigoBarra{UnidadesPorPack: 6, PrecioPackCentavos: centavos(1_800_000)}); err != nil {
		t.Fatal(err)
	}
	return ta
}

func bebidasMas10(cat int64) dominio.PedidoAumento {
	return dominio.PedidoAumento{
		Filtro: dominio.FiltroAumento{CategoriaID: cat},
		Tipo:   dominio.AumentoPorcentaje, ValorPB: 1000,
	}
}

func (e *entorno) precioVenta(id int64) int64 {
	e.t.Helper()
	p, err := e.svc.Producto(e.t.Context(), id)
	if err != nil {
		e.t.Fatal(err)
	}
	if p.PrecioVentaCentavos == nil {
		return -1
	}
	return int64(*p.PrecioVentaCentavos)
}

// pendientes cuenta las etiquetas PENDIENTE de un producto con ese motivo ("" = cualquiera).
func (e *entorno) pendientes(producto int64, motivo string) int {
	e.t.Helper()
	return e.contar(`SELECT count(*) FROM cola_etiqueta WHERE producto_id = ? AND estado = 'PENDIENTE'
		AND (? = '' OR motivo = ?)`, producto, motivo, motivo)
}

// lotes devuelve (origen, lote) de cada PRECIO_CAMBIADO del producto.
func (e *entorno) lotes(producto int64) [][2]sql.NullString {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT json_extract(detalle_json, '$.origen'),
		json_extract(detalle_json, '$.lote') FROM log_auditoria
		WHERE accion = 'PRECIO_CAMBIADO' AND entidad_id = ? ORDER BY id`, producto)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var out [][2]sql.NullString
	for filas.Next() {
		var f [2]sql.NullString
		if err := filas.Scan(&f[0], &f[1]); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

func filasPorID(v servicio.VistaAumento) map[int64]servicio.FilaAumento {
	m := map[int64]servicio.FilaAumento{}
	for _, f := range v.Filas {
		m[f.ProductoID] = f
	}
	return m
}

// RF-13 RF-37 RF-40 HU-06 "Aumento, sangría y Cierre Z": Bebidas +10% con
// vista previa; precios redondeados a $50, precios previos en el historial,
// auditoría con el lote y las etiquetas de Bebidas en cola.
func TestAumento_Bebidas10_HU06(t *testing.T) {
	ta := nuevaTiendaAumento(t)
	ctx := conCaja(t)
	p := bebidasMas10(ta.bebidas)

	v, err := ta.svc.PrevisualizarAumento(ctx, p)
	if err != nil {
		t.Fatalf("PrevisualizarAumento: %v", err)
	}
	if v.Huella == "" || v.MultiploCentavos != multiploPrueba {
		t.Errorf("huella %q, múltiplo %d; quiero huella y %d", v.Huella, v.MultiploCentavos, multiploPrueba)
	}
	filas := filasPorID(v)
	want := map[int64][2]dinero.Centavos{
		ta.coca.ID:   {330_000, 365_000}, // 363.000 → 365.000
		ta.sprite.ID: {305_000, 335_000}, // 335.500 → 335.000 (al más cercano)
	}
	if len(filas) != len(want) {
		t.Fatalf("filas = %+v; quiero solo Coca y Sprite (sin Fanta de baja, Hielo libre ni Coca Zero de otra categoría)", v.Filas)
	}
	for id, w := range want {
		f := filas[id]
		if f.AntesCentavos != w[0] || f.DespuesCentavos != w[1] || f.Campo != dominio.CampoPrecioVenta {
			t.Errorf("fila %d = %+v; quiero PRECIO %d → %d", id, f, w[0], w[1])
		}
	}
	if v.PacksConPrecio != 1 {
		t.Errorf("PacksConPrecio = %d; quiero 1 (pack de 6 Coca)", v.PacksConPrecio)
	}
	if ta.contar("SELECT count(*) FROM historial_precio WHERE origen = 'AUMENTO_MASIVO'") != 0 {
		t.Fatal("la vista previa no escribe")
	}

	r, err := ta.svc.AplicarAumento(ctx, p, v.Huella)
	if err != nil {
		t.Fatalf("AplicarAumento: %v", err)
	}
	if r.Cambiados != 2 {
		t.Errorf("Cambiados = %d; quiero 2", r.Cambiados)
	}
	for id, w := range want {
		if got := ta.precioVenta(id); got != int64(w[1]) {
			t.Errorf("precio %d = %d; quiero %d", id, got, w[1])
		}
		hs := ta.historial(id)
		if len(hs) == 0 {
			t.Fatalf("producto %d sin historial", id)
		}
		h := hs[len(hs)-1]
		if h.campo != "PRECIO" || h.origen != "AUMENTO_MASIVO" || val(h.anterior) != val(ptr(int64(w[0]))) ||
			val(h.nuevo) != val(ptr(int64(w[1]))) || h.usuario != ta.dueno {
			t.Errorf("historial %d = %+v; quiero PRECIO AUMENTO_MASIVO %d → %d del Dueño", id, h, w[0], w[1])
		}
		ls := ta.lotes(id)
		if len(ls) == 0 || ls[len(ls)-1][0].String != "AUMENTO_MASIVO" || ls[len(ls)-1][1].String != v.Huella {
			t.Errorf("auditoría %d = %+v; quiero origen AUMENTO_MASIVO y lote = huella %q", id, ls, v.Huella)
		}
		if n := ta.pendientes(id, "AUMENTO_MASIVO"); n != 1 {
			t.Errorf("producto %d: %d etiquetas PENDIENTE AUMENTO_MASIVO; quiero 1", id, n)
		}
	}
	// Costo y pack intactos; sin COSTO_CAMBIADO.
	c, _ := ta.svc.Producto(ctx, ta.coca.ID)
	if c.CostoCentavos != 200_000 {
		t.Errorf("costo de Coca = %d; quiero 200.000 (el aumento no toca el costo)", c.CostoCentavos)
	}
	if n := ta.contar("SELECT count(*) FROM codigo_barra WHERE codigo = '7790000000010' AND precio_pack_centavos = 1800000"); n != 1 {
		t.Error("el precio del pack cambió")
	}
	if n := ta.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'COSTO_CAMBIADO'"); n != 0 {
		t.Errorf("%d COSTO_CAMBIADO; quiero 0", n)
	}
	// Fanta (de baja), Hielo (libre) y Coca Zero (otra categoría) no se tocan.
	for _, id := range []int64{ta.fanta.ID, ta.hielo.ID, ta.cocaZero.ID} {
		if ta.contar("SELECT count(*) FROM historial_precio WHERE producto_id = ? AND origen = 'AUMENTO_MASIVO'", id) != 0 ||
			ta.pendientes(id, "") != 0 {
			t.Errorf("producto %d tocado por el aumento", id)
		}
	}
	if got := ta.precioVenta(ta.cocaZero.ID); got != 120_000 {
		t.Errorf("Coca Zero = %d; quiero 120.000", got)
	}
}

// RF-13 hueco 8 (opción b): filtros combinables en Y; la marca sin
// distinguir mayúsculas.
func TestAumento_FiltrosEnY(t *testing.T) {
	ta := nuevaTiendaAumento(t)
	ctx := conCaja(t)

	soloMarca := dominio.PedidoAumento{Filtro: dominio.FiltroAumento{Marca: "coca-cola"}, Tipo: dominio.AumentoImporte, ValorCentavos: 5050}
	v, err := ta.svc.PrevisualizarAumento(ctx, soloMarca)
	if err != nil {
		t.Fatal(err)
	}
	f := filasPorID(v)
	if len(f) != 2 || f[ta.coca.ID].DespuesCentavos != 335_050 || f[ta.cocaZero.ID].DespuesCentavos != 125_050 {
		t.Errorf("marca coca-cola +$50,50: %+v; quiero Coca 335.050 y Coca Zero 125.050 ($ no redondea)", v.Filas)
	}

	ambos := soloMarca
	ambos.Filtro.CategoriaID = ta.bebidas
	v, err = ta.svc.PrevisualizarAumento(ctx, ambos)
	if err != nil {
		t.Fatal(err)
	}
	if f := filasPorID(v); len(f) != 1 || f[ta.coca.ID].ProductoID != ta.coca.ID {
		t.Errorf("Bebidas Y coca-cola: %+v; quiero solo Coca-Cola 2,25 L", v.Filas)
	}
	if _, err := ta.svc.AplicarAumento(ctx, ambos, v.Huella); err != nil {
		t.Fatal(err)
	}
	if ta.precioVenta(ta.coca.ID) != 335_050 || ta.precioVenta(ta.cocaZero.ID) != 120_000 || ta.precioVenta(ta.sprite.ID) != 305_000 {
		t.Error("solo Coca-Cola 2,25 L tenía que cambiar")
	}
}

// RF-13 RF-40: rubro sobre un PESABLE toca precio_kg (PRECIO_KG); proveedor
// como filtro; los PRECIO_LIBRE del rubro no se tocan.
func TestAumento_PesableRubroYProveedor(t *testing.T) {
	ta := nuevaTiendaAumento(t)
	ctx := conCaja(t)
	jamon := ta.crearSinEtiqueta(ta.jamon()) // $12.000/kg, Fiambrería; el genérico 01 es libre

	v, err := ta.svc.PrevisualizarAumento(ctx, dominio.PedidoAumento{
		Filtro: dominio.FiltroAumento{RubroID: ta.rubro("Fiambrería")}, Tipo: dominio.AumentoPorcentaje, ValorPB: 1000,
	})
	if err != nil {
		t.Fatal(err)
	}
	f := filasPorID(v)
	if len(f) != 1 || f[jamon.ID].Campo != dominio.CampoPrecioKg || f[jamon.ID].AntesCentavos != 1_200_000 || f[jamon.ID].DespuesCentavos != 1_320_000 {
		t.Fatalf("rubro Fiambrería: %+v; quiero solo el jamón PRECIO_KG 1.200.000 → 1.320.000", v.Filas)
	}
	if _, err := ta.svc.AplicarAumento(ctx, dominio.PedidoAumento{
		Filtro: dominio.FiltroAumento{RubroID: ta.rubro("Fiambrería")}, Tipo: dominio.AumentoPorcentaje, ValorPB: 1000,
	}, v.Huella); err != nil {
		t.Fatal(err)
	}
	hs := ta.historial(jamon.ID)
	if len(hs) == 0 {
		t.Fatal("el jamón no tiene historial")
	}
	if h := hs[len(hs)-1]; h.campo != "PRECIO_KG" || h.origen != "AUMENTO_MASIVO" {
		t.Errorf("historial = %+v; quiero PRECIO_KG AUMENTO_MASIVO", h)
	}
	if ta.pendientes(jamon.ID, "AUMENTO_MASIVO") != 1 {
		t.Error("el jamón tiene que quedar en la cola")
	}

	prov, err := ta.svc.CrearProveedor(ctx, dominio.DatosProveedor{Nombre: "Distribuidora Sur"})
	if err != nil {
		t.Fatal(err)
	}
	d := datosDe(ta.sprite)
	d.ProveedorID = &prov.ID
	if _, err := ta.svc.ModificarProducto(ctx, ta.sprite.ID, d); err != nil {
		t.Fatal(err)
	}
	v, err = ta.svc.PrevisualizarAumento(ctx, dominio.PedidoAumento{
		Filtro: dominio.FiltroAumento{ProveedorID: prov.ID}, Tipo: dominio.AumentoPorcentaje, ValorPB: 1000,
	})
	if err != nil {
		t.Fatal(err)
	}
	if f := filasPorID(v); len(f) != 1 || f[ta.sprite.ID].DespuesCentavos != 335_000 {
		t.Errorf("proveedor: %+v; quiero solo Sprite → 335.000", v.Filas)
	}
}

// RF-13 hueco 8: si un precio cambió entre la vista previa y aplicar, o se
// manda dos veces, o con otro pedido, vista_previa_vencida y nada cambia.
func TestAumento_HuellaVencida(t *testing.T) {
	t.Run("cambió un precio", func(t *testing.T) {
		ta := nuevaTiendaAumento(t)
		ctx := conCaja(t)
		p := bebidasMas10(ta.bebidas)
		v, err := ta.svc.PrevisualizarAumento(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		d := datosDe(ta.coca)
		d.PrecioVentaCentavos = centavos(340_000)
		if _, err := ta.svc.ModificarProducto(ctx, ta.coca.ID, d); err != nil {
			t.Fatal(err)
		}
		_, err = ta.svc.AplicarAumento(ctx, p, v.Huella)
		quiereCodigo(t, err, "vista_previa_vencida")
		if ta.precioVenta(ta.coca.ID) != 340_000 || ta.precioVenta(ta.sprite.ID) != 305_000 {
			t.Error("con la vista previa vencida no cambia nada")
		}
		if n := ta.contar("SELECT count(*) FROM historial_precio WHERE origen = 'AUMENTO_MASIVO'"); n != 0 {
			t.Errorf("%d filas AUMENTO_MASIVO; quiero 0", n)
		}
	})
	t.Run("doble envío", func(t *testing.T) {
		ta := nuevaTiendaAumento(t)
		ctx := conCaja(t)
		p := bebidasMas10(ta.bebidas)
		v, err := ta.svc.PrevisualizarAumento(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := ta.svc.AplicarAumento(ctx, p, v.Huella); err != nil {
			t.Fatal(err)
		}
		_, err = ta.svc.AplicarAumento(ctx, p, v.Huella)
		quiereCodigo(t, err, "vista_previa_vencida")
		if ta.precioVenta(ta.coca.ID) != 365_000 {
			t.Errorf("Coca = %d; quiero 365.000 (un solo aumento)", ta.precioVenta(ta.coca.ID))
		}
		if n := ta.contar("SELECT count(*) FROM historial_precio WHERE origen = 'AUMENTO_MASIVO'"); n != 2 {
			t.Errorf("%d filas AUMENTO_MASIVO; quiero 2", n)
		}
	})
	t.Run("otro pedido con la huella de la vista previa", func(t *testing.T) {
		ta := nuevaTiendaAumento(t)
		ctx := conCaja(t)
		p := bebidasMas10(ta.bebidas)
		v, err := ta.svc.PrevisualizarAumento(ctx, p)
		if err != nil {
			t.Fatal(err)
		}
		otro := p
		otro.ValorPB = 2000
		_, err = ta.svc.AplicarAumento(ctx, otro, v.Huella)
		quiereCodigo(t, err, "vista_previa_vencida")
		_, err = ta.svc.AplicarAumento(ctx, p, "")
		quiereCodigo(t, err, "vista_previa_vencida")
	})
}

// RF-13 RNF-12: si un producto del lote queda fuera de rango, se rechaza el
// lote entero con su nombre y nada cambia (ni precios, ni historial, ni
// auditoría, ni cola).
func TestAumento_FueraDeRangoRechazaElLote(t *testing.T) {
	ta := nuevaTiendaAumento(t)
	ctx := conCaja(t)
	// $99.999.999 + 10% pasa de $100.000.000 (dinero.MaxImporteCentavos).
	whisky := ta.crearSinEtiqueta(dominio.DatosProducto{
		Nombre: "Whisky de colección", CategoriaID: ta.bebidas, Tipo: dominio.TipoNormal,
		PrecioVentaCentavos: centavos(9_999_999_900),
	})
	p := bebidasMas10(ta.bebidas)
	antesHist := ta.contar("SELECT count(*) FROM historial_precio")
	antesAud := ta.contar("SELECT count(*) FROM log_auditoria")

	_, err := ta.svc.PrevisualizarAumento(ctx, p)
	quiereCodigo(t, err, "aumento_fuera_de_rango")
	if !strings.Contains(err.Error(), "Whisky de colección") {
		t.Errorf("err = %v; quiero el nombre del producto", err)
	}
	_, err = ta.svc.AplicarAumento(ctx, p, "huella-cualquiera")
	quiereCodigo(t, err, "aumento_fuera_de_rango")
	if !strings.Contains(err.Error(), "Whisky de colección") {
		t.Errorf("err = %v; quiero el nombre del producto", err)
	}
	if ta.precioVenta(ta.coca.ID) != 330_000 || ta.precioVenta(ta.sprite.ID) != 305_000 || ta.precioVenta(whisky.ID) != 9_999_999_900 {
		t.Error("el lote tenía que quedar sin cambios")
	}
	if ta.contar("SELECT count(*) FROM historial_precio") != antesHist || ta.contar("SELECT count(*) FROM log_auditoria") != antesAud {
		t.Error("historial o auditoría escritos con el lote rechazado")
	}
	if n := ta.contar("SELECT count(*) FROM cola_etiqueta WHERE estado = 'PENDIENTE'"); n != 0 {
		t.Errorf("%d etiquetas en cola; quiero 0", n)
	}
}

// RF-13: sin coincidencias → nada_para_aumentar; sin filtros o valor
// inválido → datos_invalidos.
func TestAumento_SinCoincidenciasYValidacion(t *testing.T) {
	ta := nuevaTiendaAumento(t)
	ctx := conCaja(t)
	nada := dominio.PedidoAumento{Filtro: dominio.FiltroAumento{Marca: "No existe"}, Tipo: dominio.AumentoPorcentaje, ValorPB: 1000}
	_, err := ta.svc.PrevisualizarAumento(ctx, nada)
	quiereCodigo(t, err, "nada_para_aumentar")
	_, err = ta.svc.AplicarAumento(ctx, nada, "x")
	quiereCodigo(t, err, "nada_para_aumentar")

	for _, p := range []dominio.PedidoAumento{
		{Tipo: dominio.AumentoPorcentaje, ValorPB: 1000},
		{Filtro: dominio.FiltroAumento{CategoriaID: ta.bebidas}, Tipo: dominio.AumentoPorcentaje, ValorPB: 0},
		{Filtro: dominio.FiltroAumento{CategoriaID: ta.bebidas}, Tipo: dominio.AumentoImporte, ValorCentavos: 0},
	} {
		_, err := ta.svc.PrevisualizarAumento(ctx, p)
		quiereCodigo(t, err, "datos_invalidos")
		_, err = ta.svc.AplicarAumento(ctx, p, "x")
		quiereCodigo(t, err, "datos_invalidos")
	}
}

// RF-13, revisión T-PC1-20 ronda 1 (5): un producto cuyo precio no cambia
// (el aumento redondea a 0 centavos) no se cuenta ni se escribe; si no
// cambia ninguno → nada_para_aumentar. La huella sigue cubriendo todo el
// lote seleccionado.
func TestAumento_SaltaFilasSinCambio(t *testing.T) {
	armar := func(t *testing.T, precios ...int64) (*tiendaAumento, int64, []dominio.Producto) {
		ta := nuevaTiendaAumento(t)
		ta.svc.FijarRedondeoPrecio(0)
		cat, err := ta.svc.CrearCategoria(conCaja(t), dominio.DatosCategoria{
			RubroID: ta.rubro("Almacén"), Nombre: "Golosinas", MargenObjetivoPB: 3000,
		})
		if err != nil {
			t.Fatal(err)
		}
		var ps []dominio.Producto
		for i, p := range precios {
			ps = append(ps, ta.crearSinEtiqueta(dominio.DatosProducto{
				Nombre: "Golosina " + string(rune('A'+i)), CategoriaID: cat.ID, Tipo: dominio.TipoNormal,
				PrecioVentaCentavos: centavos(p),
			}))
		}
		return ta, cat.ID, ps
	}
	unPB := func(cat int64) dominio.PedidoAumento {
		return dominio.PedidoAumento{Filtro: dominio.FiltroAumento{CategoriaID: cat}, Tipo: dominio.AumentoPorcentaje, ValorPB: 1}
	}
	t.Run("solo cuentan los que cambian", func(t *testing.T) {
		ta, cat, ps := armar(t, 4000, 330_000) // 0,01% de $40 = 0,4 centavos → 0
		ctx := conCaja(t)
		v, err := ta.svc.PrevisualizarAumento(ctx, unPB(cat))
		if err != nil {
			t.Fatal(err)
		}
		if len(v.Filas) != 1 || v.Filas[0].ProductoID != ps[1].ID || v.Filas[0].DespuesCentavos != 330_033 {
			t.Fatalf("Filas = %+v; quiero solo la de $3.300 → $3.300,33", v.Filas)
		}
		res, err := ta.svc.AplicarAumento(ctx, unPB(cat), v.Huella)
		if err != nil {
			t.Fatal(err)
		}
		if res.Cambiados != 1 {
			t.Errorf("Cambiados = %d; quiero 1", res.Cambiados)
		}
		if n := ta.contar("SELECT count(*) FROM historial_precio WHERE origen = 'AUMENTO_MASIVO'"); n != 1 {
			t.Errorf("%d filas AUMENTO_MASIVO; quiero 1", n)
		}
		if l := ta.lotes(ps[0].ID); len(l) != 0 {
			t.Errorf("el producto sin cambio tiene %d PRECIO_CAMBIADO; quiero 0", len(l))
		}
	})
	t.Run("la huella cubre también los que no cambian", func(t *testing.T) {
		ta, cat, ps := armar(t, 4000, 330_000)
		ctx := conCaja(t)
		v, err := ta.svc.PrevisualizarAumento(ctx, unPB(cat))
		if err != nil {
			t.Fatal(err)
		}
		d := datosDe(ps[0])
		d.PrecioVentaCentavos = centavos(4100) // sigue sin cambiar con el aumento
		if _, err := ta.svc.ModificarProducto(ctx, ps[0].ID, d); err != nil {
			t.Fatal(err)
		}
		_, err = ta.svc.AplicarAumento(ctx, unPB(cat), v.Huella)
		quiereCodigo(t, err, "vista_previa_vencida")
	})
	t.Run("ninguno cambia", func(t *testing.T) {
		ta, cat, _ := armar(t, 4000, 3000)
		ctx := conCaja(t)
		_, err := ta.svc.PrevisualizarAumento(ctx, unPB(cat))
		quiereCodigo(t, err, "nada_para_aumentar")
		_, err = ta.svc.AplicarAumento(ctx, unPB(cat), "x")
		quiereCodigo(t, err, "nada_para_aumentar")
	})
}

// aumentoGrupo arma «Coca-Cola 1,5 L» con tres productos a $2.500: dos de marca Coca-Cola y un hermano de otra marca.
func aumentoGrupo(t *testing.T) (e *entorno, g dominio.GrupoPrecio, coca1, coca2, pepsi dominio.Producto) {
	t.Helper()
	e = nuevoEntorno(t, true)
	e.svc.FijarRedondeoPrecio(multiploPrueba)
	cat := e.categoria("Almacén", "General")
	nuevo := func(nombre, marca string) dominio.Producto {
		return e.crearSinEtiqueta(dominio.DatosProducto{
			Nombre: nombre, Marca: ptr(marca), CategoriaID: cat, Tipo: dominio.TipoNormal,
			CostoCentavos: 180_000, PrecioVentaCentavos: centavos(250_000),
		})
	}
	coca1, coca2, pepsi = nuevo("Coca-Cola 1,5 L Original", "Coca-Cola"), nuevo("Coca-Cola 1,5 L Zero", "Coca-Cola"), nuevo("Cola 1,5 L Pepsi", "Pepsi")
	g = e.grupoCon("Coca-Cola 1,5 L", coca1, coca2, pepsi)
	return
}

// RF-13 RF-93 «Aumento y grupos»: el filtro de marca alcanza a un hermano de otra marca; la vista previa lista a
// todos con el grupo; la huella cambia con el grupo; AplicarAumento calcula UNA vez por grupo ($2.500 + 10% =
// $2.750, no $2.500 × 1,1 × 1,1) y deja una etiqueta AUMENTO_MASIVO e historial por producto.
func TestAumento_Grupo(t *testing.T) {
	e, g, coca1, coca2, pepsi := aumentoGrupo(t)
	ctx := conCaja(t)
	pedidoMarca := dominio.PedidoAumento{Filtro: dominio.FiltroAumento{Marca: "Coca-Cola"}, Tipo: dominio.AumentoPorcentaje, ValorPB: 1000}

	v, err := e.svc.PrevisualizarAumento(ctx, pedidoMarca)
	if err != nil {
		t.Fatalf("PrevisualizarAumento: %v", err)
	}
	filas := filasPorID(v)
	if len(filas) != 3 {
		t.Fatalf("filas = %+v; quiero las 3 del grupo (el hermano Pepsi entra aunque no sea Coca-Cola)", v.Filas)
	}
	for _, p := range []dominio.Producto{coca1, coca2, pepsi} {
		f, ok := filas[p.ID]
		if !ok || f.AntesCentavos != 250_000 || f.DespuesCentavos != 275_000 || f.Campo != dominio.CampoPrecioVenta {
			t.Errorf("fila de %s = %+v; quiero PRECIO 250.000 → 275.000", p.Nombre, f)
		}
		if f.GrupoPrecioID != g.ID || f.GrupoNombre != "Coca-Cola 1,5 L" {
			t.Errorf("fila de %s: grupo %v %q; quiero %d «Coca-Cola 1,5 L»", p.Nombre, f.GrupoPrecioID, f.GrupoNombre, g.ID)
		}
	}
	if e.contar("SELECT count(*) FROM historial_precio") != 0 {
		t.Fatal("la vista previa no escribe")
	}

	r, err := e.svc.AplicarAumento(ctx, pedidoMarca, v.Huella)
	if err != nil {
		t.Fatalf("AplicarAumento: %v", err)
	}
	if r.Cambiados != 3 {
		t.Errorf("Cambiados = %d; quiero 3", r.Cambiados)
	}
	for _, p := range []dominio.Producto{coca1, coca2, pepsi} {
		if got := e.precioVenta(p.ID); got != 275_000 {
			t.Errorf("precio de %s = %d; quiero 275.000 (un solo aumento por grupo)", p.Nombre, got)
		}
		hs := e.historialDe(p.ID, "AUMENTO_MASIVO")
		if len(hs) != 1 || hs[0].campo != "PRECIO" || val(hs[0].anterior) != "250000" || val(hs[0].nuevo) != "275000" {
			t.Errorf("historial de %s = %+v; quiero una fila PRECIO 250.000 → 275.000", p.Nombre, hs)
		}
		if n := e.pendientes(p.ID, "AUMENTO_MASIVO"); n != 1 {
			t.Errorf("%s: %d etiquetas AUMENTO_MASIVO; quiero 1", p.Nombre, n)
		}
		if ls := e.lotes(p.ID); len(ls) != 1 || ls[0][1].String != v.Huella {
			t.Errorf("auditoría de %s = %+v; quiero un PRECIO_CAMBIADO con la huella %q", p.Nombre, ls, v.Huella)
		}
	}
	e.quiereGrupo(g.ID, "Coca-Cola 1,5 L", 275_000, 180_000, 5278) // 95000 × 10000 / 180000 = 5277,78
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 3 {
		t.Errorf("historial = %d; quiero 3 (una fila por producto, sin doble aumento)", n)
	}
}

// RF-13 RF-93: la huella incluye el grupo: los mismos productos, con y sin grupo, no comparten huella (una vista
// previa vieja no sirve si después se agrupó).
func TestAumento_Grupo_HuellaCambia(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.svc.FijarRedondeoPrecio(multiploPrueba)
	cat := e.categoria("Almacén", "General")
	nuevo := func(nombre string) dominio.Producto {
		return e.crearSinEtiqueta(dominio.DatosProducto{
			Nombre: nombre, Marca: ptr("Coca-Cola"), CategoriaID: cat, Tipo: dominio.TipoNormal,
			CostoCentavos: 180_000, PrecioVentaCentavos: centavos(250_000),
		})
	}
	a, b := nuevo("Coca-Cola 1,5 L Original"), nuevo("Coca-Cola 1,5 L Zero")
	pedidoMarca := dominio.PedidoAumento{Filtro: dominio.FiltroAumento{Marca: "Coca-Cola"}, Tipo: dominio.AumentoPorcentaje, ValorPB: 1000}

	sin, err := e.svc.PrevisualizarAumento(conCaja(t), pedidoMarca)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range sin.Filas {
		if f.GrupoPrecioID != 0 || f.GrupoNombre != "" {
			t.Errorf("fila sin grupo = %+v", f)
		}
	}
	e.grupoCon("Coca-Cola 1,5 L", a, b)
	con, err := e.svc.PrevisualizarAumento(conCaja(t), pedidoMarca)
	if err != nil {
		t.Fatal(err)
	}
	if sin.Huella == con.Huella {
		t.Error("la huella no cambió al agrupar")
	}
	if _, err := e.svc.AplicarAumento(conCaja(t), pedidoMarca, sin.Huella); codigo(err) != "vista_previa_vencida" {
		t.Errorf("aplicar con la huella de antes de agrupar: err = %v; quiero vista_previa_vencida", err)
	}
	if e.contar("SELECT count(*) FROM historial_precio") != 0 {
		t.Error("la vista previa vencida escribió")
	}
}

// RF-13 RF-40 (T-NUE-29): redondeo elegido, bajas y costo.
func TestCalcularAumento_Opciones_RF13(t *testing.T) {
	m := func(v int64) *dinero.Centavos { c := dinero.Centavos(v); return &c }
	casos := []struct {
		nombre string
		base   dinero.Centavos
		p      dominio.PedidoAumento
		quiero dinero.Centavos
	}{
		{"redondeo elegido", 100_000, dominio.PedidoAumento{Tipo: dominio.AumentoPorcentaje, ValorPB: 700, Multiplo: m(10_000)}, 110_000},
		{"sin redondear", 100_100, dominio.PedidoAumento{Tipo: dominio.AumentoPorcentaje, ValorPB: 700, Multiplo: m(0)}, 107_107},
		{"baja redondeada al más cercano", 100_000, dominio.PedidoAumento{Tipo: dominio.AumentoPorcentaje, ValorPB: -600}, 95_000},
		{"una baja nunca sube", 98_000, dominio.PedidoAumento{Tipo: dominio.AumentoPorcentaje, ValorPB: -50}, 98_000},
		{"importe sin redondeo elegido", 100_100, dominio.PedidoAumento{Tipo: dominio.AumentoImporte, ValorCentavos: 1_000}, 101_100},
		{"importe con redondeo elegido", 100_100, dominio.PedidoAumento{Tipo: dominio.AumentoImporte, ValorCentavos: 1_000, Multiplo: m(5_000)}, 105_000},
		{"importe negativo", 100_000, dominio.PedidoAumento{Tipo: dominio.AumentoImporte, ValorCentavos: -10_000}, 90_000},
	}
	for _, c := range casos {
		got, err := dominio.CalcularAumento(c.base, 0, c.p, 5_000)
		if err != nil || got != c.quiero {
			t.Errorf("%s: %d (%v); quiero %d", c.nombre, got, err, c.quiero)
		}
	}
	costo, err := dominio.CalcularCosto(80_005, dominio.PedidoAumento{Tipo: dominio.AumentoPorcentaje, ValorPB: 1000})
	if err != nil || costo != 88_006 {
		t.Errorf("costo = %d (%v)", costo, err)
	}
}
