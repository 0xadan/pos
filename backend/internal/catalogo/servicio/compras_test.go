// Compras manuales (T-PC1-21): RF-65, RF-37, RN-17, RN-21, CP-32. SQLite en
// t.TempDir() y reloj falso.
package servicio_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
)

// RF-66
func (e *entorno) proveedor(nombre string) int64 {
	e.t.Helper()
	p, err := e.svc.CrearProveedor(conCaja(e.t), dominio.DatosProveedor{Nombre: nombre})
	if err != nil {
		e.t.Fatalf("CrearProveedor(%s): %v", nombre, err)
	}
	return p.ID
}

func (e *entorno) producto(id int64) dominio.Producto {
	e.t.Helper()
	p, err := e.svc.Producto(e.t.Context(), id)
	if err != nil {
		e.t.Fatal(err)
	}
	return p
}

// yerbaConCosto es la yerba con costo $3.000 y precio $4.500.
func (e *entorno) yerbaConCosto() dominio.Producto {
	d := e.yerba("7790387000013")
	d.CostoCentavos = 300000
	return e.crear(d)
}

func porUnidad(producto, milesimas, costo int64) dominio.LineaCompra {
	return dominio.LineaCompra{ProductoID: producto, Modo: dominio.ModoUnidad,
		Cantidad: dinero.Milesimas(milesimas), CostoUnitario: dinero.Centavos(costo)}
}

func porPack(producto, packs, unidades, costoPack int64) dominio.LineaCompra {
	return dominio.LineaCompra{ProductoID: producto, Modo: dominio.ModoPack,
		Packs: packs, UnidadesPorPack: unidades, CostoPack: dinero.Centavos(costoPack)}
}

// pedido arma una compra con la fecha del reloj de prueba (2026-11-30).
func pedido(clave string, proveedor int64, lineas ...dominio.LineaCompra) servicio.PedidoCompra {
	return servicio.PedidoCompra{ClaveSolicitud: clave, ProveedorID: proveedor, Fecha: "2026-11-30", Lineas: lineas}
}

func (e *entorno) comprar(p servicio.PedidoCompra) dominio.Compra {
	e.t.Helper()
	c, nueva, err := e.svc.RegistrarCompra(conCaja(e.t), p)
	if err != nil || !nueva {
		e.t.Fatalf("RegistrarCompra = nueva %v, err %v", nueva, err)
	}
	return c
}

// sinCompra exige que el rechazo no haya dejado compra, ítems ni historial de compra.
func (e *entorno) sinCompra() {
	e.t.Helper()
	for _, q := range []string{
		"SELECT count(*) FROM compra",
		"SELECT count(*) FROM compra_item",
		"SELECT count(*) FROM historial_precio WHERE origen = 'COMPRA'",
	} {
		if n := e.contar(q); n != 0 {
			e.t.Errorf("%s = %d; quiero 0", q, n)
		}
	}
}

// CP-32 RF-65 RF-37 RN-17: cambia el costo, marca costo real y deja historial
// COMPRA; el precio de venta no cambia y no se encola etiqueta.
func TestCompra_ActualizaCosto_CP32(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	y := e.yerbaConCosto()
	j := e.crear(e.jamon())
	etiquetas := e.contar("SELECT count(*) FROM cola_etiqueta")

	p := pedido("clave-1", prov, porPack(y.ID, 2, 12, 3_840_000), porUnidad(j.ID, 2350, 800000))
	p.NumeroComprobante = ptr("A-0001")
	c := e.comprar(p)

	if c.ID <= 0 || c.ProveedorID != prov || c.UsuarioID != e.dueno || c.Fecha != "2026-11-30" ||
		c.NumeroComprobante == nil || *c.NumeroComprobante != "A-0001" || c.Origen != "MANUAL" {
		t.Errorf("compra = %+v", c)
	}
	// 24 × $3.200 + 2,350 kg × $8.000
	if c.TotalCentavos != 9_560_000 {
		t.Errorf("total = %d; quiero 9560000", c.TotalCentavos)
	}
	quiero := []dominio.ItemCompra{
		{ProductoID: y.ID, Descripcion: y.Nombre, Cantidad: 24000, UnidadesPorPack: 12, CostoUnitario: 320000},
		{ProductoID: j.ID, Descripcion: j.Nombre, Cantidad: 2350, UnidadesPorPack: 1, CostoUnitario: 800000},
	}
	if !slices.Equal(c.Items, quiero) {
		t.Errorf("ítems = %+v; quiero %+v", c.Items, quiero)
	}
	leida, err := e.svc.Compra(t.Context(), c.ID)
	if err != nil || !slices.Equal(leida.Items, quiero) || leida.TotalCentavos != c.TotalCentavos {
		t.Errorf("Compra(%d) = %+v, %v", c.ID, leida, err)
	}

	got := e.producto(y.ID)
	if got.CostoCentavos != 320000 || !got.CostoReal {
		t.Errorf("costo = %d, real %v; quiero 320000 real", got.CostoCentavos, got.CostoReal)
	}
	if *got.PrecioVentaCentavos != 450000 || !got.PrecioActualizadoEn.Equal(y.PrecioActualizadoEn) {
		t.Errorf("el precio de venta cambió: %+v", got)
	}
	if g := e.producto(j.ID); g.CostoCentavos != 800000 || *g.PrecioKgCentavos != 1_200_000 {
		t.Errorf("jamón = %+v", g)
	}
	var deCompra []filaHistorial
	for _, h := range e.historial(y.ID) {
		if h.origen == "COMPRA" {
			deCompra = append(deCompra, h)
		}
	}
	if len(deCompra) != 1 || deCompra[0].campo != "COSTO" || val(deCompra[0].anterior) != "300000" || val(deCompra[0].nuevo) != "320000" {
		t.Errorf("historial COMPRA = %+v", deCompra)
	}
	if n := e.contar("SELECT count(*) FROM cola_etiqueta"); n != etiquetas {
		t.Errorf("etiquetas %d → %d; el costo no encola etiquetas", etiquetas, n)
	}
}

// RN-21: COSTO_CAMBIADO sin PIN, con el lote de la compra.
func TestCompra_AuditoriaSinPIN_RN21(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.yerbaConCosto()
	c := e.comprar(pedido("clave-1", e.proveedor("Sur"), porUnidad(y.ID, 1000, 320000)))
	n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'COSTO_CAMBIADO' AND entidad_id = ?
		AND autorizado_por IS NULL AND usuario_id = ? AND dispositivo_id = ?
		AND json_extract(detalle_json, '$.origen') = 'COMPRA' AND json_extract(detalle_json, '$.lote') = ?`,
		y.ID, e.dueno, e.caja, fmt.Sprintf("compra-%d", c.ID))
	if n != 1 {
		t.Errorf("auditorías de la compra = %d; quiero 1", n)
	}
}

// RN-21: sin Dueño con PIN, falta_dueno (también si no cambia ningún costo).
func TestCompra_FaltaDueno_RN21(t *testing.T) {
	e := armar(t, duenoSinPIN, servicio.Acciones())
	prov := e.proveedor("Sur")
	// Sin PIN no se puede dar de alta con precio por el servicio: va por SQL.
	const f = "'2026-11-30T12:00:00.000Z'"
	if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO producto
		(nombre, categoria_id, tipo, plu, costo_centavos, precio_kg_centavos, precio_actualizado_en, created_at, updated_at)
		VALUES ('Queso', ?, 'PESABLE', 102, 0, 100, `+f+`, `+f+`, `+f+`)`,
		e.categoria("Fiambrería", "Fiambrería")); err != nil {
		t.Fatal(err)
	}
	gen := int64(e.contar("SELECT id FROM producto WHERE plu = 102"))
	for _, costo := range []int64{0, 100} {
		_, _, err := e.svc.RegistrarCompra(conCaja(t), pedido("clave-1", prov, porUnidad(gen, 1000, costo)))
		quiereCodigo(t, err, "falta_dueno")
	}
	e.sinCompra()
}

// RF-65 RF-37: costo 0 no toca el costo; el mismo costo no escribe historial;
// una fecha vieja igual actualiza (vale la última carga).
func TestCompra_CostoCeroIgualYFechaVieja(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Sur")
	y := e.yerbaConCosto()
	antes := len(e.historial(y.ID))
	for i, costo := range []int64{0, 300000} {
		e.comprar(pedido(fmt.Sprint("clave-", i), prov, porUnidad(y.ID, 1000, costo)))
		if g := e.producto(y.ID); g.CostoCentavos != 300000 || len(e.historial(y.ID)) != antes {
			t.Errorf("costo %d: quedó %d, historial %d (antes %d)", costo, g.CostoCentavos, len(e.historial(y.ID)), antes)
		}
	}
	p := pedido("vieja", prov, porUnidad(y.ID, 1000, 280000))
	p.Fecha = "2026-01-15"
	e.comprar(p)
	if g := e.producto(y.ID); g.CostoCentavos != 280000 {
		t.Errorf("costo = %d; quiero 280000", g.CostoCentavos)
	}
}

// RF-65: la clave repetida devuelve la misma compra sin duplicar nada.
func TestCompra_ClaveRepetida(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.yerbaConCosto()
	p := pedido("clave-1", e.proveedor("Sur"), porUnidad(y.ID, 1000, 320000))
	p.NumeroComprobante = ptr("9201")
	c := e.comprar(p)
	historial := len(e.historial(y.ID))
	otra, nueva, err := e.svc.RegistrarCompra(conCaja(t), p)
	if err != nil || nueva || otra.ID != c.ID || !slices.Equal(otra.Items, c.Items) {
		t.Fatalf("repetida = %+v, nueva %v, err %v; quiero la compra %d", otra, nueva, err, c.ID)
	}
	if e.contar("SELECT count(*) FROM compra") != 1 || e.contar("SELECT count(*) FROM compra_item") != 1 ||
		len(e.historial(y.ID)) != historial {
		t.Error("la clave repetida duplicó filas")
	}
}

// RF-65: número repetido por proveedor, salvo que se acepte.
func TestCompra_NumeroRepetido(t *testing.T) {
	e := nuevoEntorno(t, true)
	sur, oeste := e.proveedor("Sur"), e.proveedor("Oeste")
	y := e.yerbaConCosto()
	linea := porUnidad(y.ID, 1000, 320000)
	con := func(clave string, prov int64) servicio.PedidoCompra {
		p := pedido(clave, prov, linea)
		p.NumeroComprobante = ptr("9201")
		return p
	}
	e.comprar(con("c1", sur))
	_, _, err := e.svc.RegistrarCompra(conCaja(t), con("c2", sur))
	quiereCodigo(t, err, "numero_repetido")
	if n := e.contar("SELECT count(*) FROM compra"); n != 1 {
		t.Fatalf("compras = %d; quiero 1", n)
	}
	acepta := con("c2", sur)
	acepta.AceptarNumeroRepetido = true
	e.comprar(acepta)
	e.comprar(con("c3", oeste))         // otro proveedor
	e.comprar(pedido("c4", sur, linea)) // sin número
	e.comprar(pedido("c5", sur, linea)) // sin número, otra vez
}

// RF-65: fecha no futura según el día de Argentina (UTC-3).
func TestCompra_FechaFutura_MedianocheAR(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Sur")
	y := e.yerbaConCosto()
	p := pedido("c1", prov, porUnidad(y.ID, 1000, 320000))
	p.Fecha = "2026-12-01"

	e.reloj.Avanzar(time.Date(2026, 12, 1, 2, 59, 0, 0, time.UTC).Sub(inicio)) // 30/11 23:59 AR
	_, _, err := e.svc.RegistrarCompra(conCaja(t), p)
	quiereCodigo(t, err, "datos_invalidos")
	for _, mala := range []string{"", "01/12/2026", "2026-11-31"} {
		q := p
		q.Fecha = mala
		_, _, err := e.svc.RegistrarCompra(conCaja(t), q)
		quiereCodigo(t, err, "datos_invalidos")
	}
	e.sinCompra()

	e.reloj.Avanzar(time.Minute) // 01/12 00:00 AR
	e.comprar(p)
}

// RF-65: proveedor y producto tienen que estar activos y ser NORMAL o PESABLE.
func TestCompra_Rechazos(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov, baja := e.proveedor("Sur"), e.proveedor("Cerrado")
	if err := e.svc.BajaProveedor(conCaja(t), baja); err != nil {
		t.Fatal(err)
	}
	y := e.yerbaConCosto()
	j := e.crear(e.jamon())
	if err := e.svc.BajaProducto(conCaja(t), j.ID); err != nil {
		t.Fatal(err)
	}
	libre := int64(e.contar("SELECT min(id) FROM producto WHERE tipo = 'PRECIO_LIBRE'"))
	ok := porUnidad(y.ID, 1000, 320000)

	casos := []struct {
		nombre, codigo string
		p              servicio.PedidoCompra
	}{
		{"sin clave", "datos_invalidos", pedido("", prov, ok)},
		{"sin líneas", "datos_invalidos", pedido("c", prov)},
		{"proveedor de baja", "padre_inactivo", pedido("c", baja, ok)},
		{"proveedor inexistente", "datos_invalidos", pedido("c", 99999, ok)},
		{"producto de baja", "padre_inactivo", pedido("c", prov, porUnidad(j.ID, 1000, 100))},
		{"producto inexistente", "datos_invalidos", pedido("c", prov, porUnidad(99999, 1000, 100))},
		{"precio libre", "datos_invalidos", pedido("c", prov, porUnidad(libre, 1000, 100))},
		{"producto repetido", "datos_invalidos", pedido("c", prov, ok, ok)},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, _, err := e.svc.RegistrarCompra(conCaja(t), c.p)
			quiereCodigo(t, err, c.codigo)
		})
	}
	e.sinCompra()
}

// RF-65: nada por encima de dinero.MaxImporteCentavos (unitario, pack o total).
func TestCompra_ImportesSobreElTope(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Sur")
	y := e.yerbaConCosto()
	j := e.crear(e.jamon())
	tope := int64(dinero.MaxImporteCentavos)

	casos := map[string][]dominio.LineaCompra{
		"costo unitario":                {porUnidad(y.ID, 1, tope+1)},
		"costo de pack (unitario bajo)": {porPack(y.ID, 1, 12, tope+1)},
		"total de una línea":            {porUnidad(y.ID, 2000, tope)},
		"total de dos líneas":           {porUnidad(y.ID, 1000, tope), porUnidad(j.ID, 1000, 1)},
	}
	for nombre, lineas := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, _, err := e.svc.RegistrarCompra(conCaja(t), pedido("c", prov, lineas...))
			quiereCodigo(t, err, "datos_invalidos")
		})
	}
	e.sinCompra()
	// Justo el tope se acepta.
	e.comprar(pedido("c", prov, porUnidad(y.ID, 1000, tope)))
}

// RF-65: una falla en la 2.ª línea, ya dentro de la escritura, deshace todo.
func TestCompra_TodoONada(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.yerbaConCosto()
	j := e.crear(e.jamon())
	if _, err := e.base.Escritor().ExecContext(t.Context(), fmt.Sprintf(
		`CREATE TRIGGER prueba_falla BEFORE INSERT ON historial_precio WHEN NEW.producto_id = %d
		 BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`, j.ID)); err != nil {
		t.Fatal(err)
	}
	_, _, err := e.svc.RegistrarCompra(conCaja(t),
		pedido("c", e.proveedor("Sur"), porUnidad(y.ID, 1000, 320000), porUnidad(j.ID, 1000, 800000)))
	if err == nil {
		t.Fatal("err = nil; quiero la falla")
	}
	e.sinCompra()
	if g := e.producto(y.ID); g.CostoCentavos != 300000 || g.ProveedorID != nil {
		t.Errorf("el producto de la 1.ª línea quedó cambiado: %+v", g)
	}
}

// RF-65: asigna el proveedor solo si el producto no tenía.
func TestCompra_AsignaProveedorSiFalta(t *testing.T) {
	e := nuevoEntorno(t, true)
	sur, oeste := e.proveedor("Sur"), e.proveedor("Oeste")
	y := e.yerbaConCosto()
	d := e.jamon()
	d.ProveedorID = &oeste
	j := e.crear(d)
	// Costo 0: la asignación no depende de que cambie el costo.
	e.comprar(pedido("c", sur, porUnidad(y.ID, 1000, 0), porUnidad(j.ID, 1000, 800000)))
	if g := e.producto(y.ID); g.ProveedorID == nil || *g.ProveedorID != sur {
		t.Errorf("yerba proveedor = %v; quiero %d", g.ProveedorID, sur)
	}
	if g := e.producto(j.ID); g.ProveedorID == nil || *g.ProveedorID != oeste {
		t.Errorf("jamón proveedor = %v; quiero %d", g.ProveedorID, oeste)
	}
}

// RN-17: una venta ya hecha conserva su costo.
func TestCompra_VentaAnteriorConservaCosto_RN17(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.yerbaConCosto()
	const f = "'2026-11-30T12:00:00.000Z'"
	for _, q := range []string{
		fmt.Sprintf(`INSERT INTO caja_turno (id, usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, created_at)
			VALUES (1, %d, %d, 'ABIERTO', 0, %s, %s)`, e.dueno, e.caja, f, f),
		fmt.Sprintf(`INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
			VALUES (1, 1, 1, %d, %d, %s, 'Confirmada', %s)`, e.dueno, e.caja, f, f),
		fmt.Sprintf(`INSERT INTO item_venta (venta_id, producto_id, tipo, descripcion, cantidad_milesimas,
			precio_unitario_centavos, importe_centavos, costo_unitario_centavos, created_at)
			VALUES (1, %d, 'PRODUCTO', 'Yerba', 1000, 450000, 450000, 300000, %s)`, y.ID, f),
	} {
		if _, err := e.base.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	e.comprar(pedido("c", e.proveedor("Sur"), porUnidad(y.ID, 1000, 320000)))
	if n := e.contar("SELECT costo_unitario_centavos FROM item_venta WHERE venta_id = 1"); n != 300000 {
		t.Errorf("costo de la venta = %d; quiero 300000", n)
	}
}

// RF-65: lista por rango de fechas (inclusive) y proveedor.
func TestCompras_Filtros(t *testing.T) {
	e := nuevoEntorno(t, true)
	sur, oeste := e.proveedor("Sur"), e.proveedor("Oeste")
	y := e.yerbaConCosto()
	alta := func(clave, fecha string, prov int64) int64 {
		p := pedido(clave, prov, porUnidad(y.ID, 1000, 320000))
		p.Fecha = fecha
		return e.comprar(p).ID
	}
	a, b, c := alta("a", "2026-11-01", sur), alta("b", "2026-11-15", oeste), alta("c", "2026-11-30", sur)
	casos := map[string]struct {
		f      servicio.FiltroCompras
		quiero []int64
	}{
		"todas":     {servicio.FiltroCompras{}, []int64{a, b, c}},
		"desde":     {servicio.FiltroCompras{Desde: "2026-11-15"}, []int64{b, c}},
		"hasta":     {servicio.FiltroCompras{Hasta: "2026-11-15"}, []int64{a, b}},
		"proveedor": {servicio.FiltroCompras{ProveedorID: sur}, []int64{a, c}},
		"nada":      {servicio.FiltroCompras{Desde: "2026-11-15", Hasta: "2026-11-15", ProveedorID: sur}, nil},
	}
	for nombre, caso := range casos {
		cs, err := e.svc.Compras(t.Context(), caso.f)
		if err != nil {
			t.Fatalf("%s: %v", nombre, err)
		}
		var ids []int64
		for _, x := range cs {
			ids = append(ids, x.ID)
		}
		slices.Sort(ids)
		if !slices.Equal(ids, caso.quiero) {
			t.Errorf("%s = %v; quiero %v", nombre, ids, caso.quiero)
		}
	}
	_, err := e.svc.Compras(t.Context(), servicio.FiltroCompras{Desde: "ayer"})
	quiereCodigo(t, err, "datos_invalidos")
	_, err = e.svc.Compra(t.Context(), 99999)
	quiereCodigo(t, err, "no_existe")
}

// CP-32 RF-65 RF-37: la primera compra de un producto sin costo lo marca como
// costo real y deja el historial 0 → nuevo.
func TestCompra_PrimerCostoReal_CP32(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	y := e.crear(e.yerba("7790387000013"))
	if y.CostoCentavos != 0 || y.CostoReal {
		t.Fatalf("antes: costo %d, real %v; quiero 0 sin costo real", y.CostoCentavos, y.CostoReal)
	}

	e.comprar(pedido("clave-1", prov, porUnidad(y.ID, 1000, 320000)))

	if got := e.producto(y.ID); got.CostoCentavos != 320000 || !got.CostoReal {
		t.Errorf("costo = %d, real %v; quiero 320000 real", got.CostoCentavos, got.CostoReal)
	}
	var deCompra []filaHistorial
	for _, h := range e.historial(y.ID) {
		if h.origen == "COMPRA" {
			deCompra = append(deCompra, h)
		}
	}
	if len(deCompra) != 1 || deCompra[0].campo != "COSTO" || val(deCompra[0].anterior) != "0" || val(deCompra[0].nuevo) != "320000" {
		t.Errorf("historial COMPRA = %+v; quiero COSTO 0 → 320000", deCompra)
	}
}
