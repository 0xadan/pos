// RF-93 RN-21 CP-77 CP-78 CP-79 (T-DIS-23, tanda 2, ADR 0081): grupos de precio. SQLite en t.TempDir(), reloj
// falso. Cambiar el precio o el costo de un producto agrupado cambia todo el grupo en la misma transacción,
// con historial por producto y etiqueta según el origen.
//
// Contrato que asumen estas pruebas (catalogo/servicio, grupos_precio.go; el resto de los nombres y los códigos
// de error están en 02-plan.md «Contrato de la API»):
//
//	func (*Servicio) CrearGrupo(ctx, nombre string, productoID *int64) (dominio.GrupoPrecio, error)
//	func (*Servicio) ModificarGrupo(ctx, id int64, d servicio.DatosGrupo{Nombre, PrecioVentaCentavos, CostoCentavos, ConfirmarGrupo}) (dominio.GrupoPrecio, error)
//	func (*Servicio) BorrarGrupo(ctx, id int64) error
//	func (*Servicio) SumarAGrupo(ctx, grupoID, productoID int64, confirmarDiferencia bool) (dominio.GrupoPrecio, dominio.Producto, error)
//	func (*Servicio) SacarDeGrupo(ctx, grupoID, productoID int64) (dominio.GrupoPrecio, error)
//	func (*Servicio) CrearProductoConGrupo(ctx, d dominio.DatosProducto, grupoID int64) (dominio.Producto, error)
//	dominio.DatosProducto.ConfirmarGrupo bool // el «confirmar_grupo» del PUT; ModificarProducto lo lee
//
// La pertenencia, el grupo y los importes se leen por SQL: así las pruebas no dependen de cómo se devuelven.
package servicio_test

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
)

// filaGrupo es una fila de grupo_precio leída por SQL, más la cantidad de productos.
type filaGrupo struct {
	nombre                string
	costo, precio, margen sql.NullInt64
	costoReal, productos  int64
}

func (e *entorno) grupoSQL(id int64) filaGrupo {
	e.t.Helper()
	var g filaGrupo
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT nombre, costo_centavos, precio_venta_centavos, margen_pb,
		costo_real, (SELECT count(*) FROM producto WHERE grupo_precio_id = grupo_precio.id)
		FROM grupo_precio WHERE id = ?`, id).Scan(&g.nombre, &g.costo, &g.precio, &g.margen, &g.costoReal, &g.productos); err != nil {
		e.t.Fatalf("grupo %d: %v", id, err)
	}
	return g
}

// quiereGrupo exige nombre, precio, costo y margen exactos (-1 = NULL).
func (e *entorno) quiereGrupo(id int64, nombre string, precio, costo, margen int64) {
	e.t.Helper()
	g := e.grupoSQL(id)
	val := func(n sql.NullInt64) int64 {
		if !n.Valid {
			return -1
		}
		return n.Int64
	}
	if g.nombre != nombre || val(g.precio) != precio || val(g.costo) != costo || val(g.margen) != margen {
		e.t.Errorf("grupo %d = %q precio %d costo %d margen %d; quiero %q precio %d costo %d margen %d",
			id, g.nombre, val(g.precio), val(g.costo), val(g.margen), nombre, precio, costo, margen)
	}
}

// grupoDe devuelve el grupo del producto (0 = sin grupo).
func (e *entorno) grupoDe(producto int64) int64 {
	e.t.Helper()
	var g sql.NullInt64
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT grupo_precio_id FROM producto WHERE id = ?", producto).Scan(&g); err != nil {
		e.t.Fatal(err)
	}
	return g.Int64
}

// normalGrupo da de alta un NORMAL de Almacén/General sin la etiqueta del alta.
func (e *entorno) normalGrupo(nombre string, precio, costo int64) dominio.Producto {
	e.t.Helper()
	return e.crearSinEtiqueta(dominio.DatosProducto{
		Nombre: nombre, CategoriaID: e.categoria("Almacén", "General"), Tipo: dominio.TipoNormal,
		CostoCentavos: dinero.Centavos(costo), PrecioVentaCentavos: centavos(precio),
	})
}

// grupoCon crea el grupo con el primer producto y suma los demás (mismo precio y costo: sin confirmar).
func (e *entorno) grupoCon(nombre string, ps ...dominio.Producto) dominio.GrupoPrecio {
	e.t.Helper()
	g, err := e.svc.CrearGrupo(conCaja(e.t), nombre, &ps[0].ID)
	if err != nil {
		e.t.Fatalf("CrearGrupo(%s): %v", nombre, err)
	}
	for _, p := range ps[1:] {
		if _, _, err := e.svc.SumarAGrupo(conCaja(e.t), g.ID, p.ID, false); err != nil {
			e.t.Fatalf("SumarAGrupo(%d): %v", p.ID, err)
		}
	}
	return g
}

// conDatos devuelve el PUT del producto con el precio y el costo pedidos.
func (e *entorno) conDatos(p dominio.Producto, precio, costo int64, confirmar bool) dominio.DatosProducto {
	d := datosDe(p)
	d.PrecioVentaCentavos = centavos(precio)
	d.CostoCentavos = dinero.Centavos(costo)
	d.ConfirmarGrupo = confirmar
	return d
}

// quierePrecioCosto exige el precio y el costo de cada producto.
func (e *entorno) quierePrecioCosto(precio, costo int64, ids ...int64) {
	e.t.Helper()
	for _, id := range ids {
		p := e.producto(id)
		if p.PrecioVentaCentavos == nil || int64(*p.PrecioVentaCentavos) != precio || int64(p.CostoCentavos) != costo {
			e.t.Errorf("producto %d = precio %v costo %d; quiero precio %d costo %d", id, p.PrecioVentaCentavos, p.CostoCentavos, precio, costo)
		}
	}
}

// historialDe devuelve las filas de historial del producto con ese origen.
func (e *entorno) historialDe(id int64, origen string) []filaHistorial {
	e.t.Helper()
	var out []filaHistorial
	for _, h := range e.historial(id) {
		if h.origen == origen {
			out = append(out, h)
		}
	}
	return out
}

func (e *entorno) quiereHistorial(id int64, origen, campo string, anterior, nuevo int64) {
	e.t.Helper()
	hs := e.historialDe(id, origen)
	if len(hs) != 1 || hs[0].campo != campo || val(hs[0].anterior) != fmt.Sprint(anterior) || val(hs[0].nuevo) != fmt.Sprint(nuevo) || hs[0].usuario != e.dueno {
		e.t.Errorf("historial %s del producto %d = %+v; quiero una fila %s %d → %d del Dueño", origen, id, hs, campo, anterior, nuevo)
	}
}

func (e *entorno) ctxCajero() context.Context {
	return e.ctxOp(operador.RolCajero, e.dueno+1, false)
}

// RF-93 CP-77 «Cambiar el precio de uno cambia el grupo»: grupo «Coca-Cola 1,5 L» con 3 productos a $2.500;
// al confirmar $2.800 en uno, los 3 quedan en $2.800 con 3 historiales MANUAL, 3 etiquetas PRECIO_MANUAL y
// 3 PRECIO_CAMBIADO con el grupo en el detalle. Sin confirmar no cambia nada.
func TestGrupo_CP77(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	b := e.normalGrupo("Coca-Cola 1,5 L Zero", 250_000, 180_000)
	c := e.normalGrupo("Coca-Cola 1,5 L Light", 250_000, 180_000)
	g := e.grupoCon("Coca-Cola 1,5 L", a, b, c)
	e.quiereGrupo(g.ID, "Coca-Cola 1,5 L", 250_000, 180_000, 3889)
	if e.grupoSQL(g.ID).productos != 3 || e.grupoSQL(g.ID).costoReal != 1 {
		t.Fatalf("grupo armado = %+v; quiero 3 productos y costo real", e.grupoSQL(g.ID))
	}

	// Sin confirmar: confirmar_grupo y nada cambia (ni historial, ni etiquetas, ni auditoría).
	auditorias := e.contar("SELECT count(*) FROM log_auditoria")
	_, err := e.svc.ModificarProducto(e.ctxDuenoVerificado(), a.ID, e.conDatos(a, 280_000, 180_000, false))
	quiereCodigo(t, err, "confirmar_grupo")
	e.quierePrecioCosto(250_000, 180_000, a.ID, b.ID, c.ID)
	e.quiereGrupo(g.ID, "Coca-Cola 1,5 L", 250_000, 180_000, 3889)
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial = %d; quiero 0 sin confirmar", n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != auditorias {
		t.Errorf("auditorías %d → %d; sin confirmar no se audita", auditorias, n)
	}

	// Confirmado: los 3 a $2.800.
	e.reloj.Avanzar(1)
	if _, err := e.svc.ModificarProducto(e.ctxDuenoVerificado(), a.ID, e.conDatos(a, 280_000, 180_000, true)); err != nil {
		t.Fatalf("ModificarProducto confirmado: %v", err)
	}
	e.quierePrecioCosto(280_000, 180_000, a.ID, b.ID, c.ID)
	e.quiereGrupo(g.ID, "Coca-Cola 1,5 L", 280_000, 180_000, 5556) // 100000 × 10000 / 180000 = 5555,56
	for _, id := range []int64{a.ID, b.ID, c.ID} {
		e.quiereHistorial(id, "MANUAL", "PRECIO", 250_000, 280_000)
		if n := e.pendientes(id, "PRECIO_MANUAL"); n != 1 {
			t.Errorf("producto %d: %d etiquetas PRECIO_MANUAL; quiero 1", id, n)
		}
		if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_CAMBIADO' AND entidad_id = ?
			AND json_extract(detalle_json, '$.grupo_precio_id') = ?`, id, g.ID); n != 1 {
			t.Errorf("producto %d: %d PRECIO_CAMBIADO con grupo_precio_id %d; quiero 1", id, n, g.ID)
		}
	}
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 3 {
		t.Errorf("historial = %d; quiero 3 (uno por producto)", n)
	}
	if n := e.contar("SELECT count(*) FROM cola_etiqueta WHERE estado = 'PENDIENTE' AND motivo = 'PRECIO_MANUAL'"); n != 3 {
		t.Errorf("etiquetas PRECIO_MANUAL = %d; quiero 3", n)
	}
}

// RF-93 CP-77: cambiar solo el costo también pide confirmar y se copia a los 3, con COSTO en el historial y
// sin etiquetas (el costo no encola).
func TestGrupo_CP77_SoloCosto(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	b := e.normalGrupo("Coca-Cola 1,5 L Zero", 250_000, 180_000)
	c := e.normalGrupo("Coca-Cola 1,5 L Light", 250_000, 180_000)
	g := e.grupoCon("Coca-Cola 1,5 L", a, b, c)

	_, err := e.svc.ModificarProducto(e.ctxDuenoVerificado(), b.ID, e.conDatos(b, 250_000, 190_000, false))
	quiereCodigo(t, err, "confirmar_grupo")
	e.quierePrecioCosto(250_000, 180_000, a.ID, b.ID, c.ID)

	if _, err := e.svc.ModificarProducto(e.ctxDuenoVerificado(), b.ID, e.conDatos(b, 250_000, 190_000, true)); err != nil {
		t.Fatal(err)
	}
	e.quierePrecioCosto(250_000, 190_000, a.ID, b.ID, c.ID)
	e.quiereGrupo(g.ID, "Coca-Cola 1,5 L", 250_000, 190_000, 3158) // 60000 × 10000 / 190000 = 3157,89
	for _, id := range []int64{a.ID, b.ID, c.ID} {
		e.quiereHistorial(id, "MANUAL", "COSTO", 180_000, 190_000)
		if n := e.pendientes(id, ""); n != 0 {
			t.Errorf("producto %d: %d etiquetas; el costo no encola", id, n)
		}
	}
}

// RF-93 CP-77: cambiar el precio o el costo del grupo desde su ficha también pide confirmar y cambia a todos.
func TestGrupo_ModificarGrupoPrecio(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	b := e.normalGrupo("Coca-Cola 1,5 L Zero", 250_000, 180_000)
	g := e.grupoCon("Coca-Cola 1,5 L", a, b)

	_, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g.ID, servicio.DatosGrupo{Nombre: "Coca-Cola 1,5 L", PrecioVentaCentavos: centavos(280_000), CostoCentavos: nil, ConfirmarGrupo: false})
	quiereCodigo(t, err, "confirmar_grupo")
	e.quierePrecioCosto(250_000, 180_000, a.ID, b.ID)

	got, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g.ID, servicio.DatosGrupo{Nombre: "Coca-Cola 1,5 L", PrecioVentaCentavos: centavos(280_000), CostoCentavos: nil, ConfirmarGrupo: true})
	if err != nil {
		t.Fatalf("ModificarGrupo: %v", err)
	}
	if got.ID != g.ID {
		t.Errorf("ModificarGrupo devolvió el grupo %d; quiero %d", got.ID, g.ID)
	}
	e.quierePrecioCosto(280_000, 180_000, a.ID, b.ID)
	e.quiereGrupo(g.ID, "Coca-Cola 1,5 L", 280_000, 180_000, 5556)
	if n := e.pendientes(a.ID, "PRECIO_MANUAL") + e.pendientes(b.ID, "PRECIO_MANUAL"); n != 2 {
		t.Errorf("etiquetas PRECIO_MANUAL = %d; quiero 2", n)
	}
}

// RF-93 CP-78 «Una compra actualiza el costo del grupo»: grupo «Yogur Ser 190 g» con 4 sabores; la compra
// solo del de frutilla cambia el costo de los 4, quedan en costo real, con 4 historiales COMPRA, sin etiquetas
// y sin tocar el precio.
func TestGrupo_CP78_Compra(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	frutilla := e.normalGrupo("Yogur Ser 190 g Frutilla", 120_000, 0)
	vainilla := e.normalGrupo("Yogur Ser 190 g Vainilla", 120_000, 0)
	durazno := e.normalGrupo("Yogur Ser 190 g Durazno", 120_000, 0)
	natural := e.normalGrupo("Yogur Ser 190 g Natural", 120_000, 0)
	g := e.grupoCon("Yogur Ser 190 g", frutilla, vainilla, durazno, natural)
	if gs := e.grupoSQL(g.ID); gs.costoReal != 0 || gs.margen.Valid {
		t.Fatalf("grupo sin costo = %+v; quiero costo estimado y sin margen", gs)
	}

	e.comprar(pedido("clave-yogur", prov, porUnidad(frutilla.ID, 1000, 90_000)))

	ids := []int64{frutilla.ID, vainilla.ID, durazno.ID, natural.ID}
	e.quierePrecioCosto(120_000, 90_000, ids...)
	e.quiereGrupo(g.ID, "Yogur Ser 190 g", 120_000, 90_000, 3333) // 30000 × 10000 / 90000
	if gs := e.grupoSQL(g.ID); gs.costoReal != 1 {
		t.Errorf("costo_real del grupo = %d; quiero 1", gs.costoReal)
	}
	for _, id := range ids {
		if p := e.producto(id); !p.CostoReal {
			t.Errorf("producto %d sin costo real", id)
		}
		e.quiereHistorial(id, "COMPRA", "COSTO", 0, 90_000)
		if n := e.pendientes(id, ""); n != 0 {
			t.Errorf("producto %d: %d etiquetas; la compra no encola", id, n)
		}
		if n := len(e.historialDe(id, "MANUAL")); n != 0 {
			t.Errorf("producto %d: %d historiales MANUAL; quiero 0", id, n)
		}
	}
	if n := e.contar("SELECT count(*) FROM historial_precio WHERE origen = 'COMPRA'"); n != 4 {
		t.Errorf("historial COMPRA = %d; quiero 4", n)
	}
}

// RF-93 CP-78 RF-41: lo mismo con una boleta leída por la IA (origen BOLETA_IA, sin etiquetas).
func TestGrupo_CP78_BoletaIA(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.conAlertas()
	prov := e.proveedor("Distribuidora Sur")
	frutilla := e.normalGrupo("Yogur Ser 190 g Frutilla", 120_000, 0)
	vainilla := e.normalGrupo("Yogur Ser 190 g Vainilla", 120_000, 0)
	durazno := e.normalGrupo("Yogur Ser 190 g Durazno", 120_000, 0)
	natural := e.normalGrupo("Yogur Ser 190 g Natural", 120_000, 0)
	g := e.grupoCon("Yogur Ser 190 g", frutilla, vainilla, durazno, natural)

	p := pedido("clave-boleta-yogur", prov, porUnidad(frutilla.ID, 1000, 90_000))
	p.Origen = dominio.OrigenCompraBoletaIA
	p.ArchivoPath = ptr("boletas/3f1c9b5e-0000-4000-8000-000000000002.jpg")
	if _, _, _, err := e.svc.RegistrarCompraConAlertas(conCaja(t), p); err != nil {
		t.Fatalf("RegistrarCompraConAlertas: %v", err)
	}
	ids := []int64{frutilla.ID, vainilla.ID, durazno.ID, natural.ID}
	e.quierePrecioCosto(120_000, 90_000, ids...)
	e.quiereGrupo(g.ID, "Yogur Ser 190 g", 120_000, 90_000, 3333)
	for _, id := range ids {
		if p := e.producto(id); !p.CostoReal {
			t.Errorf("producto %d sin costo real", id)
		}
		e.quiereHistorial(id, "BOLETA_IA", "COSTO", 0, 90_000)
		if n := e.pendientes(id, ""); n != 0 {
			t.Errorf("producto %d: %d etiquetas; la boleta no encola", id, n)
		}
	}
	if n := e.contar("SELECT count(*) FROM historial_precio WHERE origen = 'COMPRA'"); n != 0 {
		t.Errorf("historial COMPRA = %d; la boleta usa BOLETA_IA", n)
	}
}

// RF-93 hueco 11: dos hermanos en la misma compra con costos distintos: gana el último ítem y cada ítem
// deja su historial.
func TestGrupo_Compra_DosHermanos_GanaElUltimo(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	a := e.normalGrupo("Yogur Ser 190 g Frutilla", 120_000, 80_000)
	b := e.normalGrupo("Yogur Ser 190 g Vainilla", 120_000, 80_000)
	g := e.grupoCon("Yogur Ser 190 g", a, b)

	e.comprar(pedido("clave-hermanos", prov, porUnidad(a.ID, 1000, 90_000), porUnidad(b.ID, 1000, 95_000)))

	e.quierePrecioCosto(120_000, 95_000, a.ID, b.ID)
	e.quiereGrupo(g.ID, "Yogur Ser 190 g", 120_000, 95_000, 2632) // 25000 × 10000 / 95000 = 2631,58
	for _, id := range []int64{a.ID, b.ID} {
		hs := e.historialDe(id, "COMPRA")
		if len(hs) != 2 || val(hs[0].anterior) != "80000" || val(hs[0].nuevo) != "90000" ||
			val(hs[1].anterior) != "90000" || val(hs[1].nuevo) != "95000" {
			t.Errorf("historial COMPRA del producto %d = %+v; quiero 80.000 → 90.000 → 95.000", id, hs)
		}
	}
}

// CP-32 RF-65 RF-37 RN-17 (sin grupo, sin cambios): costo $0 → se actualiza, queda en historial COMPRA y pasa a costo real.
func TestCompra_CP32_SinGrupo(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov := e.proveedor("Distribuidora Sur")
	y := e.normalGrupo("Yerba Playadito 1 kg", 450_000, 0)
	if e.grupoDe(y.ID) != 0 || y.CostoCentavos != 0 || y.CostoReal {
		t.Fatalf("antes: grupo %d costo %d real %v; quiero sin grupo y costo 0 estimado", e.grupoDe(y.ID), y.CostoCentavos, y.CostoReal)
	}
	e.comprar(pedido("clave-cp32", prov, porUnidad(y.ID, 1000, 320_000)))

	got := e.producto(y.ID)
	if got.CostoCentavos != 320_000 || !got.CostoReal || *got.PrecioVentaCentavos != 450_000 {
		t.Errorf("producto = costo %d real %v precio %d; quiero 320000 real y precio 450000", got.CostoCentavos, got.CostoReal, *got.PrecioVentaCentavos)
	}
	e.quiereHistorial(y.ID, "COMPRA", "COSTO", 0, 320_000)
	if n := e.pendientes(y.ID, ""); n != 0 {
		t.Errorf("%d etiquetas; la compra no encola", n)
	}
	if n := e.contar("SELECT count(*) FROM grupo_precio"); n != 0 {
		t.Errorf("grupo_precio tiene %d filas; quiero 0", n)
	}
}

// RF-93 RF-37 CP-79 «Sumar un producto con precio distinto»: producto a $2.400 contra grupo a $2.500: sin confirmar
// se avisa y no se toca nada; confirmado queda a $2.500 con su historial MANUAL y su etiqueta.
func TestGrupo_CP79_SumarPrecioDistinto(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	g := e.grupoCon("Coca-Cola 1,5 L", a)
	p := e.normalGrupo("Coca-Cola 1,5 L Zero", 240_000, 180_000)

	_, _, err := e.svc.SumarAGrupo(conCaja(t), g.ID, p.ID, false)
	quiereCodigo(t, err, "precio_distinto")
	if e.grupoDe(p.ID) != 0 || e.producto(p.ID).PrecioVentaCentavos == nil || int64(*e.producto(p.ID).PrecioVentaCentavos) != 240_000 {
		t.Errorf("el aviso tocó el producto: grupo %d", e.grupoDe(p.ID))
	}
	if e.grupoSQL(g.ID).productos != 1 || len(e.historial(p.ID)) != 0 || e.pendientes(p.ID, "") != 0 {
		t.Error("el aviso dejó rastros")
	}

	if _, _, err := e.svc.SumarAGrupo(conCaja(t), g.ID, p.ID, true); err != nil {
		t.Fatalf("SumarAGrupo confirmado: %v", err)
	}
	if e.grupoDe(p.ID) != g.ID {
		t.Errorf("grupo del producto = %d; quiero %d", e.grupoDe(p.ID), g.ID)
	}
	e.quierePrecioCosto(250_000, 180_000, p.ID, a.ID)
	e.quiereHistorial(p.ID, "MANUAL", "PRECIO", 240_000, 250_000)
	if n := e.pendientes(p.ID, "PRECIO_MANUAL"); n != 1 {
		t.Errorf("etiquetas PRECIO_MANUAL = %d; quiero 1", n)
	}
	if h := e.historial(a.ID); len(h) != 0 {
		t.Errorf("el que ya estaba tiene %d historiales; quiero 0", len(h))
	}
	e.quiereGrupo(g.ID, "Coca-Cola 1,5 L", 250_000, 180_000, 3889)
}

// RF-93 CP-79: si solo difiere el costo también avisa; confirmado toma el costo del grupo (historial COSTO, sin etiqueta).
func TestGrupo_CP79_SoloDifiereElCosto(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	g := e.grupoCon("Coca-Cola 1,5 L", a)
	p := e.normalGrupo("Coca-Cola 1,5 L Zero", 250_000, 150_000)

	_, _, err := e.svc.SumarAGrupo(conCaja(t), g.ID, p.ID, false)
	quiereCodigo(t, err, "precio_distinto")
	if _, _, err := e.svc.SumarAGrupo(conCaja(t), g.ID, p.ID, true); err != nil {
		t.Fatal(err)
	}
	e.quierePrecioCosto(250_000, 180_000, p.ID)
	e.quiereHistorial(p.ID, "MANUAL", "COSTO", 150_000, 180_000)
	if n := e.pendientes(p.ID, ""); n != 0 {
		t.Errorf("%d etiquetas; el costo solo no encola", n)
	}
}

// RF-93 CP-79: el pesable y el de precio libre no se suman (solo_normales), aun confirmando.
func TestGrupo_CP79_PesableYPrecioLibreNo(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	g := e.grupoCon("Coca-Cola 1,5 L", a)
	jamon := e.crear(e.jamon())
	libre := e.crear(dominio.DatosProducto{
		Nombre: "Varios", CategoriaID: e.categoria("Almacén", "General"), Tipo: dominio.TipoPrecioLibre,
		CodigoGenerico: ptr("07"), MargenEstimadoPB: pb(3000),
	})
	for nombre, id := range map[string]int64{"pesable": jamon.ID, "precio libre": libre.ID} {
		for _, confirmar := range []bool{false, true} {
			_, _, err := e.svc.SumarAGrupo(conCaja(t), g.ID, id, confirmar)
			quiereCodigo(t, err, "solo_normales")
			if e.grupoDe(id) != 0 {
				t.Errorf("%s: quedó en el grupo", nombre)
			}
		}
	}
	// Crear un grupo con un pesable tampoco.
	_, err := e.svc.CrearGrupo(conCaja(t), "Fiambres", &jamon.ID)
	quiereCodigo(t, err, "solo_normales")
	if n := e.contar("SELECT count(*) FROM grupo_precio WHERE nombre = 'Fiambres'"); n != 0 {
		t.Error("el grupo se creó aunque el producto no se podía sumar")
	}
}

// RF-93 hueco 5: el grupo vacío toma precio, costo y costo real del primero que se suma, sin historial ni etiqueta,
// y no acepta un precio propio (grupo_vacio).
func TestGrupo_Vacio(t *testing.T) {
	e := nuevoEntorno(t, true)
	g, err := e.svc.CrearGrupo(conCaja(t), "Yogur Ser 190 g", nil)
	if err != nil {
		t.Fatalf("CrearGrupo vacío: %v", err)
	}
	e.quiereGrupo(g.ID, "Yogur Ser 190 g", -1, -1, -1)

	_, err = e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g.ID, servicio.DatosGrupo{Nombre: "Yogur Ser 190 g", PrecioVentaCentavos: centavos(100_000), CostoCentavos: nil, ConfirmarGrupo: true})
	quiereCodigo(t, err, "grupo_vacio")
	_, err = e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g.ID, servicio.DatosGrupo{Nombre: "Yogur Ser 190 g", PrecioVentaCentavos: nil, CostoCentavos: centavos(50_000), ConfirmarGrupo: true})
	quiereCodigo(t, err, "grupo_vacio")
	// El nombre sí se cambia en un grupo vacío.
	if _, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g.ID, servicio.DatosGrupo{Nombre: "Yogur Ser 200 g", PrecioVentaCentavos: nil, CostoCentavos: nil, ConfirmarGrupo: false}); err != nil {
		t.Fatalf("renombrar el vacío: %v", err)
	}

	p := e.normalGrupo("Yogur Ser Frutilla", 240_000, 100_000)
	if _, _, err := e.svc.SumarAGrupo(conCaja(t), g.ID, p.ID, false); err != nil {
		t.Fatalf("SumarAGrupo al vacío: %v", err)
	}
	e.quiereGrupo(g.ID, "Yogur Ser 200 g", 240_000, 100_000, 14000) // (240000 - 100000) × 10000 / 100000
	if gs := e.grupoSQL(g.ID); gs.costoReal != 1 || gs.productos != 1 {
		t.Errorf("grupo = %+v; quiero costo real y 1 producto", gs)
	}
	e.quierePrecioCosto(240_000, 100_000, p.ID)
	if len(e.historial(p.ID)) != 0 || e.pendientes(p.ID, "") != 0 {
		t.Error("sumar al vacío dejó historial o etiqueta (hueco 5: sin rastro)")
	}
}

// RF-93: sacar deja el precio del producto; al quedar vacío el grupo, precio, costo y margen pasan a NULL.
func TestGrupo_Sacar(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	b := e.normalGrupo("Coca-Cola 1,5 L Zero", 250_000, 180_000)
	g := e.grupoCon("Coca-Cola 1,5 L", a, b)

	if _, err := e.svc.SacarDeGrupo(conCaja(t), g.ID, a.ID); err != nil {
		t.Fatalf("SacarDeGrupo: %v", err)
	}
	if e.grupoDe(a.ID) != 0 {
		t.Error("el producto sigue en el grupo")
	}
	e.quierePrecioCosto(250_000, 180_000, a.ID, b.ID)
	e.quiereGrupo(g.ID, "Coca-Cola 1,5 L", 250_000, 180_000, 3889)
	if len(e.historial(a.ID)) != 0 || e.pendientes(a.ID, "") != 0 {
		t.Error("sacar dejó historial o etiqueta")
	}
	// Ya no es del grupo: un cambio de precio suyo no arrastra a los otros.
	if _, err := e.svc.ModificarProducto(e.ctxDuenoVerificado(), a.ID, e.conDatos(a, 260_000, 180_000, false)); err != nil {
		t.Fatalf("precio de un producto que ya no es del grupo: %v", err)
	}
	e.quierePrecioCosto(260_000, 180_000, a.ID)
	e.quierePrecioCosto(250_000, 180_000, b.ID)

	_, err := e.svc.SacarDeGrupo(conCaja(t), g.ID, a.ID)
	quiereCodigo(t, err, "no_esta_en_grupo")

	if _, err := e.svc.SacarDeGrupo(conCaja(t), g.ID, b.ID); err != nil {
		t.Fatal(err)
	}
	e.quiereGrupo(g.ID, "Coca-Cola 1,5 L", -1, -1, -1)
	e.quierePrecioCosto(250_000, 180_000, b.ID)
}

// RF-93: se borra solo un grupo vacío; con productos, grupo_con_productos.
func TestGrupo_Borrar(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	g := e.grupoCon("Coca-Cola 1,5 L", a)

	quiereCodigo(t, e.svc.BorrarGrupo(conCaja(t), g.ID), "grupo_con_productos")
	if n := e.contar("SELECT count(*) FROM grupo_precio"); n != 1 {
		t.Fatalf("grupos = %d; quiero 1", n)
	}
	if _, err := e.svc.SacarDeGrupo(conCaja(t), g.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.BorrarGrupo(conCaja(t), g.ID); err != nil {
		t.Fatalf("BorrarGrupo vacío: %v", err)
	}
	if n := e.contar("SELECT count(*) FROM grupo_precio"); n != 0 {
		t.Errorf("grupos = %d; quiero 0", n)
	}
	quiereCodigo(t, e.svc.BorrarGrupo(conCaja(t), g.ID), "no_existe")
}

// RF-93 hueco 10 (opción a): dar de baja un producto lo saca del grupo y queda auditado con motivo «baja».
func TestGrupo_BajaSaca(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	b := e.normalGrupo("Coca-Cola 1,5 L Zero", 250_000, 180_000)
	g := e.grupoCon("Coca-Cola 1,5 L", a, b)

	if err := e.svc.BajaProducto(conCaja(t), a.ID); err != nil {
		t.Fatalf("BajaProducto: %v", err)
	}
	if e.grupoDe(a.ID) != 0 || e.grupoDe(b.ID) != g.ID {
		t.Errorf("grupos tras la baja = %d y %d; quiero 0 y %d", e.grupoDe(a.ID), e.grupoDe(b.ID), g.ID)
	}
	if gs := e.grupoSQL(g.ID); gs.productos != 1 {
		t.Errorf("productos del grupo = %d; quiero 1", gs.productos)
	}
	var motivo sql.NullString
	var pid sql.NullInt64
	if err := e.base.Lector().QueryRowContext(t.Context(), `SELECT json_extract(detalle_json, '$.motivo'), json_extract(detalle_json, '$.producto_id')
		FROM log_auditoria WHERE accion = 'GRUPO_PRECIO_PRODUCTO_SACADO' AND entidad_id = ?`, g.ID).Scan(&motivo, &pid); err != nil {
		t.Fatalf("auditoría del sacado: %v", err)
	}
	if motivo.String != "baja" || pid.Int64 != a.ID {
		t.Errorf("auditoría = motivo %q producto %d; quiero «baja» y %d", motivo.String, pid.Int64, a.ID)
	}
	// El último que se da de baja deja el grupo vacío.
	if err := e.svc.BajaProducto(conCaja(t), b.ID); err != nil {
		t.Fatal(err)
	}
	e.quiereGrupo(g.ID, "Coca-Cola 1,5 L", -1, -1, -1)
	// Un producto de baja no se suma.
	_, _, err := e.svc.SumarAGrupo(conCaja(t), g.ID, a.ID, true)
	quiereCodigo(t, err, "padre_inactivo")
}

// RF-93 hueco 7: el nombre es único sin distinguir mayúsculas ni tildes (grupo_repetido), de 1 a 60 letras y se
// recorta; renombrar a uno repetido también falla, pero cambiar solo las mayúsculas del propio nombre no.
func TestGrupo_Nombre(t *testing.T) {
	e := nuevoEntorno(t, true)
	g, err := e.svc.CrearGrupo(conCaja(t), "  Yogur  ", nil)
	if err != nil {
		t.Fatal(err)
	}
	if g.Nombre != "Yogur" {
		t.Errorf("nombre = %q; quiero «Yogur» sin espacios", g.Nombre)
	}
	for _, repetido := range []string{"Yogur", "yogur", "YÓGUR"} {
		_, err := e.svc.CrearGrupo(conCaja(t), repetido, nil)
		quiereCodigo(t, err, "grupo_repetido")
	}
	for _, mal := range []string{"", "   ", strings.Repeat("a", 61)} {
		_, err := e.svc.CrearGrupo(conCaja(t), mal, nil)
		quiereCodigo(t, err, "datos_invalidos")
	}
	otro, err := e.svc.CrearGrupo(conCaja(t), "Leche", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.ModificarGrupo(e.ctxDuenoVerificado(), otro.ID, servicio.DatosGrupo{Nombre: "yogur", PrecioVentaCentavos: nil, CostoCentavos: nil, ConfirmarGrupo: false})
	quiereCodigo(t, err, "grupo_repetido")
	if _, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g.ID, servicio.DatosGrupo{Nombre: "YOGUR", PrecioVentaCentavos: nil, CostoCentavos: nil, ConfirmarGrupo: false}); err != nil {
		t.Errorf("cambiar solo las mayúsculas del propio nombre: %v", err)
	}
	if n := e.grupoSQL(g.ID).nombre; n != "YOGUR" {
		t.Errorf("nombre guardado = %q; quiero YOGUR", n)
	}
	if n := e.grupoSQL(otro.ID).nombre; n != "Leche" {
		t.Errorf("el rechazo cambió el nombre a %q", n)
	}
}

// RF-93: un producto que ya está en un grupo (otro o el mismo) no se suma: ya_en_grupo con el nombre del grupo;
// el grupo tiene que existir.
func TestGrupo_YaEnOtroGrupo(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	g1 := e.grupoCon("Coca-Cola 1,5 L", a)
	g2, err := e.svc.CrearGrupo(conCaja(t), "Gaseosas", nil)
	if err != nil {
		t.Fatal(err)
	}
	_, _, err = e.svc.SumarAGrupo(conCaja(t), g2.ID, a.ID, true)
	quiereCodigo(t, err, "ya_en_grupo")
	if want := "Este producto ya está en el grupo «Coca-Cola 1,5 L». Sacalo primero."; !contieneMensaje(err, want) {
		t.Errorf("mensaje = %v; quiero %q", err, want)
	}
	_, _, err = e.svc.SumarAGrupo(conCaja(t), g1.ID, a.ID, true)
	quiereCodigo(t, err, "ya_en_grupo")
	if e.grupoDe(a.ID) != g1.ID || e.grupoSQL(g2.ID).productos != 0 {
		t.Error("el rechazo movió el producto")
	}
	_, _, err = e.svc.SumarAGrupo(conCaja(t), 9999, a.ID, true)
	quiereCodigo(t, err, "no_existe")
}

func contieneMensaje(err error, texto string) bool {
	de, ok := errors.AsType[*dominio.Error](err)
	return ok && de.Mensaje == texto
}

// RF-93: un agrupado no cambia de tipo (producto_en_grupo); sí puede cambiar de nombre sin confirmar nada.
func TestGrupo_CambioDeTipo(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	e.grupoCon("Coca-Cola 1,5 L", a)

	d := datosDe(a)
	d.Tipo = dominio.TipoPrecioLibre
	d.PrecioVentaCentavos = nil
	d.CodigoGenerico = ptr("07")
	d.MargenEstimadoPB = pb(3000)
	_, err := e.svc.ModificarProducto(e.ctxDuenoVerificado(), a.ID, d)
	quiereCodigo(t, err, "producto_en_grupo")
	if p := e.producto(a.ID); p.Tipo != dominio.TipoNormal {
		t.Errorf("tipo = %s; quiero NORMAL", p.Tipo)
	}

	d = datosDe(a)
	d.Nombre = "Coca-Cola 1,5 L Original retornable"
	if _, err := e.svc.ModificarProducto(e.ctxDuenoVerificado(), a.ID, d); err != nil {
		t.Errorf("cambiar el nombre de un agrupado sin tocar precios: %v", err)
	}
}

// RF-93: el error en un hermano deshace todo (los 3 productos, el grupo, historial, etiquetas y auditoría). El
// fallo del tercero se fuerza con un trigger de prueba.
func TestGrupo_ErrorEnHermanoDeshaceTodo(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	b := e.normalGrupo("Coca-Cola 1,5 L Zero", 250_000, 180_000)
	c := e.normalGrupo("Coca-Cola 1,5 L Light", 250_000, 180_000)
	g := e.grupoCon("Coca-Cola 1,5 L", a, b, c)
	if _, err := e.base.Escritor().ExecContext(t.Context(), fmt.Sprintf(`CREATE TRIGGER falla_tercero BEFORE UPDATE ON producto
		WHEN NEW.id = %d AND NEW.precio_venta_centavos = 280000 BEGIN SELECT RAISE(ABORT, 'falla de prueba'); END`, c.ID)); err != nil {
		t.Fatal(err)
	}
	auditorias := e.contar("SELECT count(*) FROM log_auditoria")
	colas := e.contar("SELECT count(*) FROM cola_etiqueta")

	if _, err := e.svc.ModificarProducto(e.ctxDuenoVerificado(), a.ID, e.conDatos(a, 280_000, 180_000, true)); err == nil {
		t.Fatal("ModificarProducto no falló con el tercero rechazado")
	}
	e.quierePrecioCosto(250_000, 180_000, a.ID, b.ID, c.ID)
	e.quiereGrupo(g.ID, "Coca-Cola 1,5 L", 250_000, 180_000, 3889)
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial = %d; quiero 0", n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != auditorias {
		t.Errorf("auditorías %d → %d", auditorias, n)
	}
	if n := e.contar("SELECT count(*) FROM cola_etiqueta"); n != colas {
		t.Errorf("etiquetas %d → %d", colas, n)
	}
	if e.grupoSQL(g.ID).productos != 3 {
		t.Error("el grupo perdió productos")
	}
}

// RF-93 RN-21: auditoría de grupos sin PIN, entidad grupo_precio, detalle {nombre, producto_id, motivo}.
func TestGrupo_Auditoria(t *testing.T) {
	e := nuevoEntorno(t, true)
	hay := map[string]bool{}
	for _, a := range servicio.Acciones() {
		hay[a] = true
	}
	acciones := []string{"GRUPO_PRECIO_CREADO", "GRUPO_PRECIO_RENOMBRADO", "GRUPO_PRECIO_BORRADO", "GRUPO_PRECIO_PRODUCTO_SUMADO", "GRUPO_PRECIO_PRODUCTO_SACADO"}
	for _, a := range acciones {
		if !hay[a] {
			t.Errorf("Acciones() no incluye %s", a)
		}
	}

	p := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	g, err := e.svc.CrearGrupo(conCaja(t), "Coca-Cola", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.svc.SumarAGrupo(conCaja(t), g.ID, p.ID, false); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.ModificarGrupo(e.ctxDuenoVerificado(), g.ID, servicio.DatosGrupo{Nombre: "Coca-Cola 1,5 L", PrecioVentaCentavos: nil, CostoCentavos: nil, ConfirmarGrupo: false}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.SacarDeGrupo(conCaja(t), g.ID, p.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.BorrarGrupo(conCaja(t), g.ID); err != nil {
		t.Fatal(err)
	}

	type fila struct {
		accion, entidad string
		entidadID       int64
		autorizado      sql.NullInt64
		usuario, disp   int64
		nombre          sql.NullString
		producto        sql.NullInt64
	}
	filas, err := e.base.Lector().QueryContext(t.Context(), `SELECT accion, entidad, entidad_id, autorizado_por, usuario_id, dispositivo_id,
		json_extract(detalle_json, '$.nombre'), json_extract(detalle_json, '$.producto_id')
		FROM log_auditoria WHERE accion LIKE 'GRUPO_PRECIO_%' ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	defer filas.Close()
	var hs []fila
	for filas.Next() {
		var f fila
		if err := filas.Scan(&f.accion, &f.entidad, &f.entidadID, &f.autorizado, &f.usuario, &f.disp, &f.nombre, &f.producto); err != nil {
			t.Fatal(err)
		}
		hs = append(hs, f)
	}
	quiero := []struct {
		accion, nombre string
		producto       int64
	}{
		{"GRUPO_PRECIO_CREADO", "Coca-Cola", 0},
		{"GRUPO_PRECIO_PRODUCTO_SUMADO", "Coca-Cola", p.ID},
		{"GRUPO_PRECIO_RENOMBRADO", "Coca-Cola 1,5 L", 0},
		{"GRUPO_PRECIO_PRODUCTO_SACADO", "Coca-Cola 1,5 L", p.ID},
		{"GRUPO_PRECIO_BORRADO", "Coca-Cola 1,5 L", 0},
	}
	if len(hs) != len(quiero) {
		t.Fatalf("auditorías de grupo = %+v; quiero %d", hs, len(quiero))
	}
	for i, q := range quiero {
		f := hs[i]
		if f.accion != q.accion || f.entidad != "grupo_precio" || f.entidadID != g.ID || f.autorizado.Valid ||
			f.usuario != e.dueno || f.disp != e.caja || f.nombre.String != q.nombre || f.producto.Int64 != q.producto {
			t.Errorf("auditoría %d = %+v; quiero %s de grupo_precio %d sin PIN, nombre %q, producto %d", i, f, q.accion, g.ID, q.nombre, q.producto)
		}
	}
}

// RN-21 RF-93: el Cajero no cambia el precio ni el costo de un agrupado (sin_permiso, aunque confirme); sin grupo
// todo sigue igual. El margen implícito del grupo es dinero.MargenSobreCosto.
func TestGrupo_Cajero403(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	b := e.normalGrupo("Coca-Cola 1,5 L Zero", 250_000, 180_000)
	g := e.grupoCon("Coca-Cola 1,5 L", a, b)
	suelto := e.normalGrupo("Yerba Playadito 1 kg", 450_000, 300_000)

	for nombre, d := range map[string]dominio.DatosProducto{
		"precio con confirmación": e.conDatos(a, 280_000, 180_000, true),
		"precio sin confirmación": e.conDatos(a, 280_000, 180_000, false),
		"costo":                   e.conDatos(a, 250_000, 190_000, true),
	} {
		_, err := e.svc.ModificarProducto(e.ctxCajero(), a.ID, d)
		if codigo(err) != "sin_permiso" {
			t.Errorf("Cajero, %s: err = %v; quiero sin_permiso", nombre, err)
		}
	}
	e.quierePrecioCosto(250_000, 180_000, a.ID, b.ID)
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial = %d; quiero 0", n)
	}
	// Sin cambiar precio ni costo el Cajero no choca con la regla.
	if _, err := e.svc.ModificarProducto(e.ctxCajero(), a.ID, e.conDatos(a, 250_000, 180_000, false)); codigo(err) == "sin_permiso" {
		t.Errorf("Cajero sin cambio de precio: %v", err)
	}
	// Sin grupo, la regla no aplica.
	if _, err := e.svc.ModificarProducto(e.ctxCajero(), suelto.ID, e.conDatos(suelto, 460_000, 300_000, false)); codigo(err) == "sin_permiso" {
		t.Errorf("Cajero sobre un producto sin grupo: %v", err)
	}

	quiero, ok := dinero.MargenSobreCosto(180_000, 250_000)
	if !ok || quiero != 3889 || e.grupoSQL(g.ID).margen.Int64 != int64(quiero) {
		t.Errorf("margen del grupo = %v; quiero MargenSobreCosto = %d", e.grupoSQL(g.ID).margen, quiero)
	}
}

// RF-93: el alta con grupo toma los valores del grupo (precio, costo y costo real) y encola PRODUCTO_NUEVO; con el
// grupo vacío el grupo toma los del alta; el pesable no entra.
func TestGrupo_AltaConGrupo(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.normalGrupo("Coca-Cola 1,5 L Original", 250_000, 180_000)
	g := e.grupoCon("Coca-Cola 1,5 L", a)

	d := dominio.DatosProducto{
		Nombre: "Coca-Cola 1,5 L Light", CategoriaID: e.categoria("Almacén", "General"), Tipo: dominio.TipoNormal,
		CostoCentavos: 100, PrecioVentaCentavos: centavos(100),
	}
	p, err := e.svc.CrearProductoConGrupo(conCaja(t), d, g.ID)
	if err != nil {
		t.Fatalf("CrearProductoConGrupo: %v", err)
	}
	if e.grupoDe(p.ID) != g.ID {
		t.Errorf("grupo del alta = %d; quiero %d", e.grupoDe(p.ID), g.ID)
	}
	e.quierePrecioCosto(250_000, 180_000, p.ID)
	if got := e.producto(p.ID); !got.CostoReal {
		t.Error("el alta con el grupo de costo real quedó con costo estimado")
	}
	if n := e.pendientes(p.ID, "PRODUCTO_NUEVO"); n != 1 {
		t.Errorf("etiquetas PRODUCTO_NUEVO = %d; quiero 1", n)
	}
	if len(e.historial(p.ID)) != 0 {
		t.Error("el alta dejó historial")
	}
	e.quiereGrupo(g.ID, "Coca-Cola 1,5 L", 250_000, 180_000, 3889)

	vacio, err := e.svc.CrearGrupo(conCaja(t), "Yogur", nil)
	if err != nil {
		t.Fatal(err)
	}
	d2 := dominio.DatosProducto{
		Nombre: "Yogur Ser Natural", CategoriaID: e.categoria("Almacén", "General"), Tipo: dominio.TipoNormal,
		CostoCentavos: 100_000, PrecioVentaCentavos: centavos(120_000),
	}
	p2, err := e.svc.CrearProductoConGrupo(conCaja(t), d2, vacio.ID)
	if err != nil {
		t.Fatalf("CrearProductoConGrupo en vacío: %v", err)
	}
	e.quiereGrupo(vacio.ID, "Yogur", 120_000, 100_000, 2000)
	e.quierePrecioCosto(120_000, 100_000, p2.ID)

	pes := e.jamon()
	_, err = e.svc.CrearProductoConGrupo(conCaja(t), pes, g.ID)
	quiereCodigo(t, err, "solo_normales")
	if n := e.contar("SELECT count(*) FROM producto WHERE nombre = 'Jamón cocido'"); n != 0 {
		t.Error("el alta rechazada dejó el producto")
	}
}
