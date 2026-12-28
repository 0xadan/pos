// RF-19, RN-05, RF-65, RF-41, RF-90, CP-71 @PC-6 (T-PC6-04, tanda 3): stock opcional en el servicio del
// catálogo (SQLite en t.TempDir(), reloj falso, sin red).
//
// Contrato que asumen estas pruebas (02-plan.md; firmas esperadas):
//
//	catalogo/servicio:
//	  func (s *Servicio) ConStockGlobal(func() bool)                 // se lee en cada movimiento (sin reinicio)
//	  type PedidoAjusteStock struct {
//	      ClaveSolicitud string
//	      StockAnteriorMilesimas, StockNuevoMilesimas dinero.Milesimas
//	      Motivo string
//	  }
//	  func (s *Servicio) AjustarStock(ctx, productoID int64, p PedidoAjusteStock) (dominio.MovimientoStock, bool /*nuevo*/, error)
//	catalogo/dominio:
//	  type MovimientoStock struct { ID, ProductoID int64; StockAnteriorMilesimas, StockNuevoMilesimas, DeltaMilesimas dinero.Milesimas; Motivo string }
//	  var ErrStockNoControlado, ErrStockCambio, ErrDuenoSinVerificar *Error  // stock_no_controlado, stock_cambio, dueno_sin_verificar
//	  DatosProducto.ControlaStock *bool y DatosCategoria.ControlaStock *bool  // opcionales: nil = conserva (alta: false)
//	  Con operador en el contexto (shared/operador): un valor de controla_stock distinto del actual lo cambia solo el
//	  Dueño verificado; el Cajero recibe *dominio.Error código sin_permiso y el Dueño sin verificar dueno_sin_verificar.
//	  El ajuste exige Dueño verificado (si no, ErrDuenoSinVerificar, también para el Cajero).
package servicio_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
)

// ctxOp es un pedido de «Caja PC» con ese operador.
func (e *entorno) ctxOp(rol string, usuario int64, verificado bool) context.Context {
	return operador.Con(conCaja(e.t), operador.Operador{UsuarioID: usuario, Rol: rol, DispositivoID: e.caja, DuenoVerificado: verificado})
}

func (e *entorno) ctxDuenoVerificado() context.Context {
	return e.ctxOp(operador.RolDueno, e.dueno, true)
}

func codErr(err error) string {
	var de *dominio.Error
	if errors.As(err, &de) {
		return de.Codigo
	}
	return ""
}

func (e *entorno) saldo(prod int64) dinero.Milesimas {
	e.t.Helper()
	var s int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), "SELECT stock_milesimas FROM producto WHERE id = ?", prod).Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return dinero.Milesimas(s)
}

func (e *entorno) marcarControl(prod int64) {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), "UPDATE producto SET controla_stock = 1 WHERE id = ?", prod); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entorno) marcaDe(prod int64) bool {
	e.t.Helper()
	return e.contar("SELECT controla_stock FROM producto WHERE id = ?", prod) == 1
}

type filaMov struct {
	tipo                   string
	delta, anterior, nuevo int64
	compraID               *int64
	motivo, clave          *string
	usuario                int64
	dispositivo            *int64
}

func (e *entorno) movimientos(prod int64) []filaMov {
	e.t.Helper()
	rows, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT tipo, delta_milesimas, stock_anterior_milesimas,
		stock_nuevo_milesimas, compra_id, motivo, clave_solicitud, usuario_id, dispositivo_id
		FROM movimiento_stock WHERE producto_id = ? ORDER BY id`, prod)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []filaMov
	for rows.Next() {
		var f filaMov
		if err := rows.Scan(&f.tipo, &f.delta, &f.anterior, &f.nuevo, &f.compraID, &f.motivo, &f.clave, &f.usuario, &f.dispositivo); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

// global fija el interruptor del servicio y devuelve el puntero para cambiarlo en vivo.
func (e *entorno) global(v bool) *bool {
	b := v
	e.svc.ConStockGlobal(func() bool { return b })
	return &b
}

// RF-19 RF-65 RF-41 @PC-6: la compra suma Cantidad tal cual (en ModoPack ya viene packs × unidades × 1000):
// 3 packs de 12 = exactamente 36000 milésimas, sin multiplicar de nuevo; por unidad, pesable y boleta también.
func TestStock_CompraSuma_RF19(t *testing.T) {
	e := nuevoEntorno(t, true)
	g := e.global(true)
	prov := e.proveedor("Distribuidora Sur")
	y := e.yerbaConCosto()
	j := e.crear(e.jamon())
	e.marcarControl(y.ID)
	e.marcarControl(j.ID)

	c := e.comprar(pedido("c-1", prov, porPack(y.ID, 3, 12, 3_840_000), porUnidad(j.ID, 2350, 800000)))
	if got := e.saldo(y.ID); got != 36000 {
		t.Errorf("yerba (3 packs × 12) = %d; quiero 36000", got)
	}
	if got := e.saldo(j.ID); got != 2350 {
		t.Errorf("jamón = %d; quiero 2350", got)
	}
	ms := e.movimientos(y.ID)
	if len(ms) != 1 || ms[0].tipo != "COMPRA" || ms[0].delta != 36000 || ms[0].anterior != 0 || ms[0].nuevo != 36000 ||
		ms[0].compraID == nil || *ms[0].compraID != c.ID || ms[0].usuario != e.dueno {
		t.Errorf("movimientos = %+v", ms)
	}

	// Segunda compra: encadena el saldo (anterior = nuevo de la primera).
	e.comprar(pedido("c-2", prov, porUnidad(y.ID, 4000, 320000)))
	if ms := e.movimientos(y.ID); len(ms) != 2 || ms[1].anterior != 36000 || ms[1].nuevo != 40000 {
		t.Errorf("movimientos tras la 2.ª = %+v", ms)
	}

	// Clave repetida: devuelve la primera y suma una sola vez.
	_, nueva, err := e.svc.RegistrarCompra(conCaja(t), pedido("c-2", prov, porUnidad(y.ID, 4000, 320000)))
	if err != nil || nueva {
		t.Fatalf("repetida: nueva %v, err %v", nueva, err)
	}
	if got := e.saldo(y.ID); got != 40000 || len(e.movimientos(y.ID)) != 2 {
		t.Errorf("la clave repetida movió el stock: saldo %d", got)
	}

	// Compra de una boleta (RF-41): suma igual.
	archivo := "boleta-1.jpg"
	p := pedido("c-3", prov, porUnidad(y.ID, 1000, 320000))
	p.Origen, p.ArchivoPath = dominio.OrigenCompraBoletaIA, &archivo
	e.comprar(p)
	if got := e.saldo(y.ID); got != 41000 {
		t.Errorf("tras la boleta = %d; quiero 41000", got)
	}

	// Global apagado: no suma ni bloquea (RN-05); la marca queda.
	*g = false
	e.comprar(pedido("c-4", prov, porUnidad(y.ID, 5000, 320000)))
	if got := e.saldo(y.ID); got != 41000 || len(e.movimientos(y.ID)) != 3 || !e.marcaDe(y.ID) {
		t.Errorf("con el global apagado el saldo es %d (%d mov.); quiero 41000 y 3", got, len(e.movimientos(y.ID)))
	}
}

// RF-19 RN-05 @PC-6: sin marca (ni de producto ni de categoría) no se mueve, aunque el global esté prendido;
// la marca de la categoría alcanza.
func TestStock_CompraSinControlYPorCategoria_RN05(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.global(true)
	prov := e.proveedor("Distribuidora Sur")
	y := e.yerbaConCosto()
	e.comprar(pedido("c-1", prov, porUnidad(y.ID, 2000, 320000)))
	if e.saldo(y.ID) != 0 || len(e.movimientos(y.ID)) != 0 {
		t.Fatal("sin marca no tiene que mover stock")
	}
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE categoria SET controla_stock = 1 WHERE id = ?", y.CategoriaID); err != nil {
		t.Fatal(err)
	}
	e.comprar(pedido("c-2", prov, porUnidad(y.ID, 2000, 320000)))
	if got := e.saldo(y.ID); got != 2000 {
		t.Errorf("por categoría = %d; quiero 2000", got)
	}
}

// CP-71 RF-90 @PC-6: dos compras vinculadas al pedido (20 y 10 yerba) suman stock por ser compras (RF-65);
// la comparación en sí no mueve nada.
func TestStock_ComparacionPedidoNoMueve_CP71(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.global(true)
	prov := e.proveedor("Distribuidora Sur")
	y := e.yerbaConCosto()
	e.marcarControl(y.ID)
	ped, err := e.svc.CrearPedido(conCaja(t), dominio.DatosPedido{ProveedorID: prov,
		Items: []dominio.DatosItemPedido{{ProductoID: y.ID, Cantidad: 36000, UnidadesPorPack: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.EnviarPedido(conCaja(t), ped.ID, nil); err != nil {
		t.Fatal(err)
	}
	for i, n := range []int64{20000, 10000} {
		p := pedido([]string{"cp71-a", "cp71-b"}[i], prov, porUnidad(y.ID, n, 320000))
		p.PedidoID = &ped.ID
		e.comprar(p)
	}
	antes, movs := e.saldo(y.ID), len(e.movimientos(y.ID))
	if antes != 30000 || movs != 2 {
		t.Fatalf("tras las dos compras: saldo %d, %d movimientos; quiero 30000 y 2", antes, movs)
	}
	for range 2 {
		if _, err := e.svc.Comparacion(t.Context(), ped.ID); err != nil {
			t.Fatal(err)
		}
	}
	if e.saldo(y.ID) != antes || len(e.movimientos(y.ID)) != movs || e.contar("SELECT count(*) FROM movimiento_stock WHERE tipo <> 'COMPRA'") != 0 {
		t.Error("la comparación del pedido movió stock (CP-71)")
	}
}

// RF-19 @PC-6: ajuste manual con rastro (usuario, dispositivo, motivo, anterior, nuevo), sin PIN y con su fila en
// LOG_AUDITORIA (RN-21, propuesta 0133), idempotente por clave y con los 409 del contrato.
func TestStock_AjusteManual_RF19(t *testing.T) {
	e := nuevoEntorno(t, true)
	g := e.global(true)
	prov := e.proveedor("Distribuidora Sur")
	y := e.yerbaConCosto()
	e.marcarControl(y.ID)
	e.comprar(pedido("c-1", prov, porUnidad(y.ID, 3000, 320000))) // saldo 3000
	ped := func(clave string, ant, nuevo int64, motivo string) servicio.PedidoAjusteStock {
		return servicio.PedidoAjusteStock{ClaveSolicitud: clave, StockAnteriorMilesimas: dinero.Milesimas(ant),
			StockNuevoMilesimas: dinero.Milesimas(nuevo), Motivo: motivo}
	}
	dv := e.ctxDuenoVerificado()

	// Solo el Dueño verificado.
	for nombre, ctx := range map[string]context.Context{
		"Dueño sin verificar": e.ctxOp(operador.RolDueno, e.dueno, false),
		"Cajero":              e.ctxOp(operador.RolCajero, e.dueno+1, false),
	} {
		if _, _, err := e.svc.AjustarStock(ctx, y.ID, ped("k-x", 3000, 5000, "Conteo")); !errors.Is(err, dominio.ErrDuenoSinVerificar) {
			t.Errorf("%s: err = %v; quiero ErrDuenoSinVerificar", nombre, err)
		}
	}
	if e.saldo(y.ID) != 3000 {
		t.Fatal("un rechazo movió el saldo")
	}

	auditoriaAntes := e.contar("SELECT count(*) FROM log_auditoria")
	mov, nuevo, err := e.svc.AjustarStock(dv, y.ID, ped("k-1", 3000, 12000, "Conteo de góndola"))
	if err != nil || !nuevo || mov.ID == 0 || mov.ProductoID != y.ID || mov.StockAnteriorMilesimas != 3000 ||
		mov.StockNuevoMilesimas != 12000 || mov.DeltaMilesimas != 9000 || mov.Motivo != "Conteo de góndola" {
		t.Fatalf("ajuste = %+v, nuevo %v, err %v", mov, nuevo, err)
	}
	if e.saldo(y.ID) != 12000 {
		t.Errorf("saldo = %d; quiero 12000", e.saldo(y.ID))
	}
	ms := e.movimientos(y.ID)
	a := ms[len(ms)-1]
	if a.tipo != "AJUSTE" || a.delta != 9000 || a.anterior != 3000 || a.nuevo != 12000 || a.usuario != e.dueno ||
		a.dispositivo == nil || *a.dispositivo != e.caja || a.motivo == nil || *a.motivo != "Conteo de góndola" ||
		a.clave == nil || *a.clave != "k-1" {
		t.Errorf("rastro del ajuste = %+v", a)
	}
	if e.contar("SELECT count(*) FROM log_auditoria") != auditoriaAntes+1 ||
		e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'AJUSTE_STOCK' AND entidad = 'producto' AND entidad_id = ? AND usuario_id = ?
			AND autorizado_por IS NULL AND json_extract(detalle_json, '$.antes') = '3 u.' AND json_extract(detalle_json, '$.despues') = '12 u.'
			AND json_extract(detalle_json, '$.motivo') = 'Conteo de góndola' AND json_extract(detalle_json, '$.movimiento_id') = ?`, y.ID, e.dueno, mov.ID) != 1 {
		t.Error("el ajuste tiene que dejar una fila AJUSTE_STOCK en LOG_AUDITORIA (RN-21, propuesta 0133)")
	}

	// Misma clave y mismos datos: el primero, sin movimiento nuevo. Otros datos: clave_repetida.
	rep, nuevo, err := e.svc.AjustarStock(dv, y.ID, ped("k-1", 3000, 12000, "Conteo de góndola"))
	if err != nil || nuevo || rep.ID != mov.ID || len(e.movimientos(y.ID)) != len(ms) {
		t.Errorf("repetido = %+v, nuevo %v, err %v", rep, nuevo, err)
	}
	if _, _, err := e.svc.AjustarStock(dv, y.ID, ped("k-1", 3000, 9000, "Otro")); !errors.Is(err, dominio.ErrSolicitudRepetida) {
		t.Errorf("otros datos con la misma clave: err = %v; quiero ErrSolicitudRepetida", err)
	}

	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'AJUSTE_STOCK'"); n != 1 {
		t.Errorf("%d filas AJUSTE_STOCK tras repetir y rechazar; quiero 1", n)
	}

	// Anterior esperado distinto del actual: stock_cambio (alguien lo movió mientras se editaba).
	if _, _, err := e.svc.AjustarStock(dv, y.ID, ped("k-2", 3000, 7000, "Conteo")); !errors.Is(err, dominio.ErrStockCambio) {
		t.Errorf("anterior viejo: err = %v; quiero ErrStockCambio", err)
	}

	// Validaciones de datos (400): motivo, rango, igual al actual, clave.
	for nombre, p := range map[string]servicio.PedidoAjusteStock{
		"sin motivo":         ped("k-3", 12000, 5000, "  "),
		"motivo largo":       ped("k-4", 12000, 5000, string(make([]rune, 201))),
		"fuera de rango":     ped("k-5", 12000, 1_000_000_001, "Conteo"),
		"fuera de rango neg": ped("k-6", 12000, -1_000_000_001, "Conteo"),
		"igual al actual":    ped("k-7", 12000, 12000, "Conteo"),
		"sin clave":          ped("", 12000, 5000, "Conteo"),
		// Claves del sistema: la lista de movimientos lee el tipo del AJUSTE en ellas (ADR 0071, punto 17).
		"clave de merma":          ped("merma:12", 12000, 5000, "Conteo"),
		"clave de stock inicial":  ped("stock-inicial:999", 12000, 5000, "Conteo"),
		"clave de compra anulada": ped("compra-anulada:3:1", 12000, 5000, "Conteo"),
	} {
		if _, _, err := e.svc.AjustarStock(dv, y.ID, p); codErr(err) != dominio.CodigoDatosInvalidos {
			t.Errorf("%s: err = %v; quiero datos_invalidos", nombre, err)
		}
	}

	// El saldo puede ajustarse a un negativo (RN-05: nada bloquea).
	if _, _, err := e.svc.AjustarStock(dv, y.ID, ped("k-8", 12000, -2000, "Faltante")); err != nil || e.saldo(y.ID) != -2000 {
		t.Errorf("a negativo: err %v, saldo %d", err, e.saldo(y.ID))
	}

	// Producto inexistente, de baja y sin control.
	if _, _, err := e.svc.AjustarStock(dv, 99999, ped("k-9", 0, 1000, "x")); !errors.Is(err, dominio.ErrNoExiste) {
		t.Errorf("inexistente: err = %v; quiero ErrNoExiste", err)
	}
	sinControl := e.crear(e.jamon())
	if _, _, err := e.svc.AjustarStock(dv, sinControl.ID, ped("k-10", 0, 1000, "x")); !errors.Is(err, dominio.ErrStockNoControlado) {
		t.Errorf("sin marca: err = %v; quiero ErrStockNoControlado", err)
	}
	*g = false
	if _, _, err := e.svc.AjustarStock(dv, y.ID, ped("k-11", -2000, 1000, "x")); !errors.Is(err, dominio.ErrStockNoControlado) {
		t.Errorf("global apagado: err = %v; quiero ErrStockNoControlado", err)
	}
	*g = true
	if err := e.svc.BajaProducto(conCaja(t), y.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.svc.AjustarStock(dv, y.ID, ped("k-12", -2000, 1000, "x")); !errors.Is(err, dominio.ErrProductoDeBaja) {
		t.Errorf("de baja: err = %v; quiero ErrProductoDeBaja", err)
	}
}

// RF-19 RN-05 @PC-6 (hueco 8): controla_stock lo cambia solo el Dueño verificado, sin PIN; apagar conserva el
// saldo y deja de mover; prender no recalcula.
func TestStock_ApagarConservaYNoMueve_RF19(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.global(true)
	prov := e.proveedor("Distribuidora Sur")
	cajero := e.ctxOp(operador.RolCajero, e.dueno+1, false)
	sinVerificar := e.ctxOp(operador.RolDueno, e.dueno, false)
	dv := e.ctxDuenoVerificado()
	si, no := true, false

	// Alta: sin el campo = false; el Cajero y el Dueño sin verificar no pueden pedir true.
	d := e.yerba("7790387000013")
	d.ControlaStock = &si
	if _, err := e.svc.CrearProducto(cajero, d); codErr(err) != "sin_permiso" {
		t.Errorf("Cajero crea con control: err = %v; quiero sin_permiso", err)
	}
	if _, err := e.svc.CrearProducto(sinVerificar, d); !errors.Is(err, dominio.ErrDuenoSinVerificar) {
		t.Errorf("Dueño sin verificar crea con control: err = %v; quiero dueno_sin_verificar", err)
	}
	d.ControlaStock = &no
	p, err := e.svc.CrearProducto(cajero, d) // el mismo valor que el actual (false) pasa
	if err != nil || e.marcaDe(p.ID) {
		t.Fatalf("alta con control false: %v, marca %v", err, e.marcaDe(p.ID))
	}

	// Modificar: prender.
	d.ControlaStock = &si
	if _, err := e.svc.ModificarProducto(cajero, p.ID, d); codErr(err) != "sin_permiso" {
		t.Errorf("Cajero prende: err = %v; quiero sin_permiso", err)
	}
	if _, err := e.svc.ModificarProducto(sinVerificar, p.ID, d); !errors.Is(err, dominio.ErrDuenoSinVerificar) {
		t.Errorf("Dueño sin verificar prende: err = %v; quiero dueno_sin_verificar", err)
	}
	if e.marcaDe(p.ID) {
		t.Fatal("un rechazo cambió la marca")
	}
	if _, err := e.svc.ModificarProducto(dv, p.ID, d); err != nil || !e.marcaDe(p.ID) {
		t.Fatalf("Dueño verificado prende: %v, marca %v", err, e.marcaDe(p.ID))
	}
	// Mismo valor o sin el campo: el Cajero pasa (cambia otros datos).
	d.Nombre = "Yerba Playadito 500 g"
	if _, err := e.svc.ModificarProducto(cajero, p.ID, d); err != nil || !e.marcaDe(p.ID) {
		t.Errorf("Cajero con el mismo valor: %v", err)
	}
	d.ControlaStock = nil
	d.Nombre = "Yerba Playadito 250 g"
	if _, err := e.svc.ModificarProducto(cajero, p.ID, d); err != nil || !e.marcaDe(p.ID) {
		t.Errorf("Cajero sin el campo (conserva): %v", err)
	}

	// Con control: la compra suma; se apaga: conserva el saldo y la próxima compra no mueve.
	e.comprar(pedido("c-1", prov, porUnidad(p.ID, 6000, 320000)))
	d.ControlaStock = &no
	if _, err := e.svc.ModificarProducto(cajero, p.ID, d); codErr(err) != "sin_permiso" {
		t.Errorf("Cajero apaga: err = %v; quiero sin_permiso", err)
	}
	if _, err := e.svc.ModificarProducto(dv, p.ID, d); err != nil || e.marcaDe(p.ID) {
		t.Fatalf("Dueño verificado apaga: %v", err)
	}
	if e.saldo(p.ID) != 6000 {
		t.Errorf("apagar movió el saldo: %d; quiero 6000", e.saldo(p.ID))
	}
	e.comprar(pedido("c-2", prov, porUnidad(p.ID, 2000, 320000)))
	if e.saldo(p.ID) != 6000 || len(e.movimientos(p.ID)) != 1 {
		t.Errorf("apagado sigue moviendo: saldo %d, %d mov.", e.saldo(p.ID), len(e.movimientos(p.ID)))
	}
	// Prender de nuevo arranca como está (sin recálculo).
	d.ControlaStock = &si
	if _, err := e.svc.ModificarProducto(dv, p.ID, d); err != nil || e.saldo(p.ID) != 6000 {
		t.Errorf("volver a prender: %v, saldo %d", err, e.saldo(p.ID))
	}

	// Categoría: mismas reglas.
	cat := dominio.DatosCategoria{RubroID: e.rubro("Almacén"), Nombre: "Granos", ControlaStock: &si}
	if _, err := e.svc.CrearCategoria(cajero, cat); codErr(err) != "sin_permiso" {
		t.Errorf("Cajero crea categoría con control: err = %v; quiero sin_permiso", err)
	}
	if _, err := e.svc.CrearCategoria(sinVerificar, cat); !errors.Is(err, dominio.ErrDuenoSinVerificar) {
		t.Errorf("Dueño sin verificar crea categoría con control: err = %v", err)
	}
	c, err := e.svc.CrearCategoria(dv, cat)
	if err != nil || e.contar("SELECT controla_stock FROM categoria WHERE id = ?", c.ID) != 1 {
		t.Fatalf("Dueño verificado crea categoría con control: %v", err)
	}
	cat.ControlaStock = &no
	if _, err := e.svc.ModificarCategoria(cajero, c.ID, cat); codErr(err) != "sin_permiso" {
		t.Errorf("Cajero apaga la categoría: err = %v; quiero sin_permiso", err)
	}
	cat.ControlaStock = nil
	if _, err := e.svc.ModificarCategoria(cajero, c.ID, cat); err != nil || e.contar("SELECT controla_stock FROM categoria WHERE id = ?", c.ID) != 1 {
		t.Errorf("Cajero sin el campo conserva la marca de la categoría: %v", err)
	}
}

// RF-19 @PC-6: una compra cuyo saldo se saldría del CHECK de la base se registra igual: la línea se saltea con Warn.
func TestStock_CompraSalteaConAviso_RF19(t *testing.T) {
	var buf bytes.Buffer
	previo := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previo) })

	e := nuevoEntorno(t, true)
	e.global(true)
	prov := e.proveedor("Distribuidora Sur")
	y := e.yerbaConCosto()
	e.marcarControl(y.ID)
	cerca := int64(dominio.LimiteStockMilesimas) - 500
	if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO movimiento_stock
		(producto_id, tipo, delta_milesimas, stock_anterior_milesimas, stock_nuevo_milesimas, usuario_id, dispositivo_id, motivo, clave_solicitud, created_at)
		VALUES (?, 'AJUSTE', ?, 0, ?, ?, ?, 'semilla', 'semilla-1', '2026-11-30T12:00:00.000Z')`, y.ID, cerca, cerca, e.dueno, e.caja); err != nil {
		t.Fatal(err)
	}
	c := e.comprar(pedido("c-1", prov, porUnidad(y.ID, 5000, 320000)))
	if c.ID == 0 || e.saldo(y.ID) != dinero.Milesimas(cerca) || len(e.movimientos(y.ID)) != 1 {
		t.Errorf("la compra no quedó limpia: saldo %d, %d mov.", e.saldo(y.ID), len(e.movimientos(y.ID)))
	}
	if !bytes.Contains(buf.Bytes(), []byte("level=WARN")) {
		t.Errorf("falta el Warn de la línea salteada. Log: %s", buf.String())
	}
}

// RF-19 @PC-6 (F4, revisores de datos y pagos): una venta que confirma el poller (sin operador) cuando no hay un
// Dueño activo no falla por el stock: la línea se saltea con un aviso y la transacción sigue.
func TestStock_SinUsuarioNoFrenaLaVenta_RF19(t *testing.T) {
	var buf bytes.Buffer
	previo := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previo) })

	e := nuevoEntorno(t, true)
	e.global(true)
	y := e.yerbaConCosto()
	e.marcarControl(y.ID)
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"UPDATE usuario SET deleted_at = '2026-12-01T12:00:00.000Z' WHERE rol = 'DUENO'"); err != nil {
		t.Fatal(err)
	}
	err := e.base.EnTransaccion(context.Background(), func(tx db.Ejecutor) error {
		return e.svc.MoverStockTx(context.Background(), tx, []servicio.LineaMovimientoStock{
			{ProductoID: y.ID, ItemVentaID: 999, Delta: -1000},
		})
	})
	if err != nil {
		t.Fatalf("sin Dueño la confirmación falló: %v", err)
	}
	if got := e.saldo(y.ID); got != 0 || len(e.movimientos(y.ID)) != 0 {
		t.Errorf("sin usuario movió el stock: saldo %d, %d mov.", got, len(e.movimientos(y.ID)))
	}
	if !bytes.Contains(buf.Bytes(), []byte("level=WARN")) {
		t.Errorf("falta el Warn de la línea salteada. Log: %s", buf.String())
	}
}

// RF-36, propuesta 0149: lo que controla stock y se quedó sin nada sale de «vencidos o por vencer»; sin contarlo nunca,
// o con el control apagado, sigue.
func TestStock_AgotadoNoAvisaVencimiento_RF36(t *testing.T) {
	e := nuevoEntorno(t, true)
	g := e.global(true)
	y := e.yerbaConCosto()
	e.marcarControl(y.ID)
	dv := e.ctxDuenoVerificado()
	hoy := e.reloj.Ahora().Format("2006-01-02")
	if _, err := e.svc.CambiarVencimiento(dv, y.ID, &hoy); err != nil {
		t.Fatal(err)
	}
	porVencer := func() int {
		t.Helper()
		filas, err := e.svc.ParaRevisar(dv)
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range filas {
			if f.Filtro == servicio.RevisarPorVencer {
				return f.Cantidad
			}
		}
		return 0
	}
	ajustar := func(clave string, antes, nuevo dinero.Milesimas) {
		t.Helper()
		if _, _, err := e.svc.AjustarStock(dv, y.ID, servicio.PedidoAjusteStock{ClaveSolicitud: clave,
			StockAnteriorMilesimas: antes, StockNuevoMilesimas: nuevo, Motivo: "Conteo"}); err != nil {
			t.Fatal(err)
		}
	}
	if n := porVencer(); n != 1 {
		t.Errorf("sin contar: %d; quiero 1", n)
	}
	ajustar("k-1", 0, 3000)
	if n := porVencer(); n != 1 {
		t.Errorf("con stock: %d; quiero 1", n)
	}
	ajustar("k-2", 3000, 0)
	if n := porVencer(); n != 0 {
		t.Errorf("agotado: %d; quiero 0", n)
	}
	*g = false
	if n := porVencer(); n != 1 {
		t.Errorf("control apagado: %d; quiero 1", n)
	}
}

// B-043, RF-36, propuesta 0149: controlando stock y sin nada, la fecha no se puede poner (borrarla, sí). Nunca
// contado o con el control apagado, se puede.
func TestStock_SinStockNoSePoneVencimiento_RF36(t *testing.T) {
	e := nuevoEntorno(t, true)
	g := e.global(true)
	y := e.yerbaConCosto()
	e.marcarControl(y.ID)
	dv := e.ctxDuenoVerificado()
	hoy := e.reloj.Ahora().Format("2006-01-02")
	ajustar := func(clave string, antes, nuevo dinero.Milesimas) {
		t.Helper()
		if _, _, err := e.svc.AjustarStock(dv, y.ID, servicio.PedidoAjusteStock{ClaveSolicitud: clave,
			StockAnteriorMilesimas: antes, StockNuevoMilesimas: nuevo, Motivo: "Conteo"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := e.svc.CambiarVencimiento(dv, y.ID, &hoy); err != nil {
		t.Fatalf("sin contar: %v", err)
	}
	ajustar("a1", 0, 2000)
	ajustar("a2", 2000, 0)
	_, err := e.svc.CambiarVencimiento(dv, y.ID, &hoy)
	var de *dominio.Error
	if !errors.As(err, &de) || de.Codigo != dominio.CodigoDatosInvalidos || de.Mensaje != "Sin stock no hay nada que venza." {
		t.Fatalf("agotado: %v; quiero datos_invalidos", err)
	}
	if p, err := e.svc.CambiarVencimiento(dv, y.ID, nil); err != nil || p.VenceEl != nil {
		t.Fatalf("borrar: %+v, %v", p.VenceEl, err)
	}
	*g = false
	if _, err := e.svc.CambiarVencimiento(dv, y.ID, &hoy); err != nil {
		t.Fatalf("control apagado: %v", err)
	}
}
