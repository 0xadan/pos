// RF-19, RN-05, RF-33 @PC-6 (T-PC6-04, tanda 4): el stock opcional se descuenta al confirmar la venta (las dos
// rutas: cobro.go y confirmarIntegrado), se repone al devolver y NUNCA bloquea ni aborta una confirmación.
// Integración con SQLite en t.TempDir(), adaptadores falsos y el catálogo real.
//
// Contrato que asumen estas pruebas (02-plan.md; firmas esperadas):
//
//	catalogo/servicio: (s *Servicio) ConStockGlobal(func() bool); AjustarStock; movimiento_stock (migración 0054)
//	pos/servicio:
//	  type Stock interface {
//	      DescontarVentaTx(ctx context.Context, tx db.Ejecutor, lineas []dominio.LineaStock) error
//	      ReponerDevolucionTx(ctx context.Context, tx db.Ejecutor, devolucionID int64, lineas []dominio.LineaStock) error
//	      ControlGlobal() bool
//	  }
//	  func (s *Servicio) ConStock(Stock) *Servicio     // sin puerto el servicio no mueve stock
//	pos/adaptadores/catalogo: *Adaptador implementa servicio.Stock (poscat.Nuevo(cat) como en las demás pruebas)
//	Idempotencia: DescontarVentaTx repetido con las mismas líneas no vuelve a mover (clave = item_venta_id);
//	  ReponerDevolucionTx repone solo ítems con movimiento VENTA, uno por (devolucion_id, item_venta_id).
//	Una línea cuyo saldo saldría del CHECK de la base se saltea con slog.Warn y la operación sigue.
package servicio_test

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"testing"

	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	posfalso "pos/backend/internal/pos/adaptadores/falso"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
)

// stockConGlobal conecta el catálogo y el puerto de stock; devuelve el interruptor en vivo.
func (e *entornoCobro) stockConGlobal(v bool) *bool {
	e.t.Helper()
	g := v
	e.cat.ConStockGlobal(func() bool { return g })
	e.pos = e.pos.ConStock(poscat.Nuevo(e.cat))
	return &g
}

func (e *entornoCobro) stockMarcar(prod int64) {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), "UPDATE producto SET controla_stock = 1 WHERE id = ?", prod); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entornoCobro) stockSaldo(prod int64) int64 {
	e.t.Helper()
	var s int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), "SELECT stock_milesimas FROM producto WHERE id = ?", prod).Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

// stockFijar deja el saldo en nuevo con un AJUSTE insertado a mano (puede pasar el tope del ajuste manual).
func (e *entornoCobro) stockFijar(prod, nuevo int64) {
	e.t.Helper()
	ant := e.stockSaldo(prod)
	clave := fmt.Sprintf("semilla-%d-%d", prod, e.contar("SELECT count(*) FROM movimiento_stock"))
	if _, err := e.base.Escritor().ExecContext(e.t.Context(), `INSERT INTO movimiento_stock
		(producto_id, tipo, delta_milesimas, stock_anterior_milesimas, stock_nuevo_milesimas, usuario_id, dispositivo_id, motivo, clave_solicitud, created_at)
		VALUES (?, 'AJUSTE', ?, ?, ?, ?, ?, 'semilla', ?, ?)`,
		prod, nuevo-ant, ant, nuevo, e.dueno, cajaPC.ID, clave, db.Fecha(e.reloj.Ahora())); err != nil {
		e.t.Fatal(err)
	}
}

type movStock struct {
	tipo                   string
	delta, anterior, nuevo int64
	itemVenta, devolucion  *int64
	usuario                int64
}

func (e *entornoCobro) stockMovs(prod int64, tipo string) []movStock {
	e.t.Helper()
	rows, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT tipo, delta_milesimas, stock_anterior_milesimas,
		stock_nuevo_milesimas, item_venta_id, devolucion_id, usuario_id FROM movimiento_stock
		WHERE producto_id = ? AND tipo = ? ORDER BY id`, prod, tipo)
	if err != nil {
		e.t.Fatal(err)
	}
	defer rows.Close()
	var out []movStock
	for rows.Next() {
		var m movStock
		if err := rows.Scan(&m.tipo, &m.delta, &m.anterior, &m.nuevo, &m.itemVenta, &m.devolucion, &m.usuario); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, m)
	}
	return out
}

func (e *entornoCobro) stockEstadoVenta(id int64) string {
	e.t.Helper()
	var s string
	if err := e.base.Lector().QueryRowContext(e.t.Context(), "SELECT estado FROM venta WHERE id = ?", id).Scan(&s); err != nil {
		e.t.Fatal(err)
	}
	return s
}

func (e *entornoCobro) stockPesable(nombre string, plu, precioKg int64) catdominio.Producto {
	e.t.Helper()
	p, err := e.cat.CrearProducto(conCaja(e.t), catdominio.DatosProducto{Nombre: nombre, CategoriaID: e.categoriaGeneral(),
		Tipo: catdominio.TipoPesable, PLU: ptr(plu), PrecioKgCentavos: cent(precioKg)})
	if err != nil {
		e.t.Fatal(err)
	}
	return p
}

func (e *entornoCobro) stockEfectivo(total dinero.Centavos) servicio.ResultadoCobro {
	e.t.Helper()
	return e.cobrar(dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: total, EfectivoRecibidoCentavos: &total})
}

func (e *entornoCobro) stockPesableImporte(prod int64, importe int64) dominio.Venta {
	e.t.Helper()
	v, err := e.pos.AgregarPesable(conCaja(e.t), servicio.AgregarPesablePedido{ProductoID: prod, ImporteCentavos: cent(importe)})
	if err != nil {
		e.t.Fatal(err)
	}
	return v
}

// cantidadItem lee la cantidad guardada de un ítem (milésimas).
func (e *entornoCobro) stockCantidadItem(id int64) int64 {
	e.t.Helper()
	var c int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(), "SELECT cantidad_milesimas FROM item_venta WHERE id = ?", id).Scan(&c); err != nil {
		e.t.Fatal(err)
	}
	return c
}

func capturarLogStock(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	previo := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(previo) })
	return &buf
}

// RN-05 RF-19 @PC-6: con el global apagado, o prendido pero sin marca, la venta confirma con stock 0 y no hay movimientos.
func TestStock_ApagadoNoDescuentaNiBloquea_RN05(t *testing.T) {
	e := nuevoEntornoCobro(t)
	g := e.stockConGlobal(false)
	marcado := e.prepararProducto("Yerba marcada", 450_000, "7790001000011")
	libre := e.prepararProducto("Fideos sin marca", 200_000, "7790001000028")
	e.stockMarcar(marcado.ID)

	e.escanear("7790001000011", 2)
	e.escanear("7790001000028", 1)
	res := e.stockEfectivo(1_100_000)
	if e.stockEstadoVenta(res.Venta.ID) != "Confirmada" {
		t.Fatalf("venta = %s; quiero Confirmada con stock 0 (RN-05)", e.stockEstadoVenta(res.Venta.ID))
	}
	*g = true // prendido: la marcada mueve, la libre no
	e.escanear("7790001000028", 1)
	e.stockEfectivo(200_000)
	if n := e.contar("SELECT count(*) FROM movimiento_stock WHERE producto_id = ?", libre.ID); n != 0 {
		t.Errorf("producto sin marca con el global prendido tiene %d movimientos", n)
	}
	if e.stockSaldo(marcado.ID) != 0 || e.contar("SELECT count(*) FROM movimiento_stock") != 0 {
		t.Errorf("el global apagado movió stock: saldo %d", e.stockSaldo(marcado.ID))
	}
}

// RF-19 @PC-6: ruta cobro.go; producto suelto con saldo bajo y negativo, pack × unidades y pesable.
func TestStock_DescuentaAlConfirmarEfectivo_RF19(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.stockConGlobal(true)
	yerba := e.prepararProducto("Yerba Playadito", 450_000, "7790001000011")
	gaseosa := e.prepararProducto("Gaseosa", 100_000, "7790001000028")
	e.stockMarcar(yerba.ID)
	e.stockMarcar(gaseosa.ID)
	if _, err := e.cat.AgregarCodigo(conCaja(t), gaseosa.ID, "7790001000099", catdominio.DatosCodigoBarra{UnidadesPorPack: 12}); err != nil {
		t.Fatal(err)
	}
	jamon := e.stockPesable("Jamón cocido", 101, 1_200_000)
	e.stockMarcar(jamon.ID)
	e.stockFijar(yerba.ID, 10_000) // 10 unidades

	// 3 yerbas con 10 en stock: queda en 7.
	v := e.escanear("7790001000011", 3)
	res := e.stockEfectivo(v.TotalFinalCentavos)
	ms := e.stockMovs(yerba.ID, "VENTA")
	if len(ms) != 1 || ms[0].delta != -3000 || ms[0].anterior != 10_000 || ms[0].nuevo != 7000 || ms[0].itemVenta == nil ||
		*ms[0].itemVenta != res.Venta.Items[0].ID || ms[0].usuario != e.dueno {
		t.Fatalf("movimientos de la yerba = %+v", ms)
	}
	// 9 más: queda en -2 (negativo) y la venta confirma igual.
	v = e.escanear("7790001000011", 9)
	res = e.stockEfectivo(v.TotalFinalCentavos)
	if e.stockEstadoVenta(res.Venta.ID) != "Confirmada" || e.stockSaldo(yerba.ID) != -2000 {
		t.Errorf("negativo: estado %s, saldo %d; quiero Confirmada y -2000", e.stockEstadoVenta(res.Venta.ID), e.stockSaldo(yerba.ID))
	}
	// 3 packs de 12 gaseosas = 36 unidades.
	v = e.escanear("7790001000099", 3)
	e.stockEfectivo(v.TotalFinalCentavos)
	if ms := e.stockMovs(gaseosa.ID, "VENTA"); len(ms) != 1 || ms[0].delta != -36000 {
		t.Errorf("pack = %+v; quiero -36000", ms)
	}
	// Pack con precio propio: la línea guarda 2 packs con unidades_por_pack = 6 y descuenta 2 × 6 = 12 unidades.
	precioPack := dinero.Centavos(500_000)
	if _, err := e.cat.AgregarCodigo(conCaja(t), gaseosa.ID, "7790001000105",
		catdominio.DatosCodigoBarra{UnidadesPorPack: 6, PrecioPackCentavos: &precioPack}); err != nil {
		t.Fatal(err)
	}
	v = e.escanear("7790001000105", 2)
	res = e.stockEfectivo(v.TotalFinalCentavos)
	if it := res.Venta.Items[0]; it.CantidadMilesimas != 2000 || it.UnidadesPorPack != 6 {
		t.Fatalf("línea de pack con precio = cantidad %d, pack %d; quiero 2000 y 6", it.CantidadMilesimas, it.UnidadesPorPack)
	}
	if ms := e.stockMovs(gaseosa.ID, "VENTA"); len(ms) != 2 || ms[1].delta != -12000 || ms[1].anterior != -36000 || ms[1].nuevo != -48000 {
		t.Errorf("pack con precio = %+v; quiero -12000 (2 packs × 6)", ms)
	}
	// Pesable: 250 g de jamón a $12.000/kg = $3.000.
	v = e.stockPesableImporte(jamon.ID, 300_000)
	e.stockEfectivo(v.TotalFinalCentavos)
	if ms := e.stockMovs(jamon.ID, "VENTA"); len(ms) != 1 || ms[0].delta != -250 || e.stockSaldo(jamon.ID) != -250 {
		t.Errorf("pesable = %+v; quiero -250 milésimas de kg", ms)
	}
}

// RF-19 @PC-6: la marca de la categoría alcanza.
func TestStock_DescuentaPorCategoria_RF19(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.stockConGlobal(true)
	p := e.prepararProducto("Yerba", 450_000, "7790001000011")
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE categoria SET controla_stock = 1 WHERE id = ?", e.categoriaGeneral()); err != nil {
		t.Fatal(err)
	}
	v := e.escanear("7790001000011", 2)
	e.stockEfectivo(v.TotalFinalCentavos)
	if ms := e.stockMovs(p.ID, "VENTA"); len(ms) != 1 || ms[0].delta != -2000 || e.stockSaldo(p.ID) != -2000 {
		t.Errorf("por categoría = %+v", ms)
	}
}

// RF-19 @PC-6: la otra ruta de confirmación (confirmarIntegrado, QR Mercado Pago falso), con saldo negativo.
func TestStock_DescuentaAlConfirmarIntegradoQR_RF19(t *testing.T) {
	e := nuevoEntornoQR(t)
	e.pos = e.pos.ConStock(poscat.Nuevo(e.cat))
	e.cat.ConStockGlobal(func() bool { return true })
	var id int64
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT id FROM producto WHERE nombre = 'Aceite'").Scan(&id); err != nil {
		t.Fatal(err)
	}
	e.stockMarcar(id)

	// El ticket lo arma Marta: aunque el pago lo confirme el sistema, en «Movimientos» la venta es de ella (propuesta 0133).
	ahora := db.Fecha(e.reloj.Ahora())
	r, err := e.base.Escritor().ExecContext(t.Context(), "INSERT INTO usuario (nombre, rol, created_at, updated_at) VALUES ('Marta', 'CAJERO', ?, ?)", ahora, ahora)
	if err != nil {
		t.Fatal(err)
	}
	marta, _ := r.LastInsertId()
	v, err := e.pos.EscanearCodigo(operador.Con(conCaja(t), operador.Operador{UsuarioID: marta, Rol: operador.RolCajero, DispositivoID: cajaPC.ID}),
		servicio.EscanearPedido{Codigo: "7791111111111", Origen: dominio.OrigenLector, Multiplicador: 1})
	if err != nil {
		t.Fatal(err)
	}
	e.iniciar() // saldo 0 → -1000: no bloquea
	e.mp.fijar(func() { e.mp.status = "processed" })
	e.seguir()
	e.seguir()
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	ms := e.stockMovs(id, "VENTA")
	if len(ms) != 1 || ms[0].delta != -1000 || ms[0].anterior != 0 || ms[0].nuevo != -1000 || e.stockSaldo(id) != -1000 {
		t.Errorf("movimientos por QR = %+v", ms)
	}
	if l, err := e.cat.MovimientosStock(t.Context(), id, catservicio.FiltroMovimientosStock{}); err != nil || len(l.Movimientos) != 1 || l.Movimientos[0].Usuario != "Marta" {
		t.Errorf("quién vendió = %+v, %v; quiero Marta", l.Movimientos, err)
	}
	// Seguir consultando una venta ya confirmada no vuelve a descontar.
	e.seguir()
	if len(e.stockMovs(id, "VENTA")) != 1 || e.stockSaldo(id) != -1000 {
		t.Error("una segunda pasada del poller volvió a descontar")
	}
}

// RF-19 @PC-6: dos pesables del mismo producto en una venta encadenan los saldos (el anterior de la 2.ª línea es el
// nuevo de la 1.ª), por cobro.go y por confirmarIntegrado.
func TestStock_DosPesablesMismoProducto_RF19(t *testing.T) {
	verificar := func(t *testing.T, e *entornoCobro, prod int64, v dominio.Venta, inicial int64) {
		t.Helper()
		if len(v.Items) != 2 {
			t.Fatalf("la venta tiene %d ítems; quiero 2 pesables en líneas separadas", len(v.Items))
		}
		q1, q2 := e.stockCantidadItem(v.Items[0].ID), e.stockCantidadItem(v.Items[1].ID)
		ms := e.stockMovs(prod, "VENTA")
		if len(ms) != 2 {
			t.Fatalf("movimientos = %+v; quiero 2", ms)
		}
		if ms[0].delta != -q1 || ms[0].anterior != inicial || ms[0].nuevo != inicial-q1 ||
			ms[1].delta != -q2 || ms[1].anterior != inicial-q1 || ms[1].nuevo != inicial-q1-q2 {
			t.Errorf("saldos no encadenados: %+v (q1 %d, q2 %d)", ms, q1, q2)
		}
		if got := e.stockSaldo(prod); got != inicial-q1-q2 {
			t.Errorf("saldo = %d; quiero %d", got, inicial-q1-q2)
		}
	}
	t.Run("cobro.go (efectivo)", func(t *testing.T) {
		e := nuevoEntornoCobro(t)
		e.stockConGlobal(true)
		j := e.stockPesable("Jamón cocido", 101, 1_200_000)
		e.stockMarcar(j.ID)
		e.stockFijar(j.ID, 5000)
		e.stockPesableImporte(j.ID, 300_000)
		v := e.stockPesableImporte(j.ID, 600_000)
		e.stockEfectivo(v.TotalFinalCentavos)
		verificar(t, e, j.ID, v, 5000)
	})
	t.Run("confirmarIntegrado (QR)", func(t *testing.T) {
		e := nuevoEntornoQR(t)
		e.pos = e.pos.ConStock(poscat.Nuevo(e.cat))
		e.cat.ConStockGlobal(func() bool { return true })
		j := e.stockPesable("Jamón cocido", 101, 1_200_000)
		e.stockMarcar(j.ID)
		e.stockFijar(j.ID, 5000)
		e.stockPesableImporte(j.ID, 300_000)
		v := e.stockPesableImporte(j.ID, 600_000)
		if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: e.cuenta,
			MontoCentavos: v.TotalFinalCentavos, Imprimir: ptr(true)}); err != nil {
			t.Fatal(err)
		}
		e.mp.fijar(func() { e.mp.status = "processed" })
		e.seguir()
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		verificar(t, e.entornoCobro, j.ID, v, 5000)
	})
}

// RF-19 @PC-6: el puerto es idempotente (una venta, una línea, un movimiento); si la confirmación se cae después
// del descuento, el rollback no deja movimiento ni saldo.
func TestStock_IdempotenteAlReintentar_RF19(t *testing.T) {
	e := nuevoEntornoCobro(t)
	e.stockConGlobal(true)
	p := e.prepararProducto("Yerba", 450_000, "7790001000011")
	e.stockMarcar(p.ID)
	v := e.escanear("7790001000011", 2)
	res := e.stockEfectivo(v.TotalFinalCentavos)
	lineas := dominio.LineasStockVenta(&res.Venta)
	if len(lineas) != 1 {
		t.Fatalf("líneas = %+v", lineas)
	}
	puerto := poscat.Nuevo(e.cat)
	for range 2 {
		err := e.base.EnTransaccion(conCaja(t), func(tx db.Ejecutor) error { return puerto.DescontarVentaTx(conCaja(t), tx, lineas) })
		if err != nil {
			t.Fatalf("DescontarVentaTx repetido: %v", err)
		}
	}
	if ms := e.stockMovs(p.ID, "VENTA"); len(ms) != 1 || e.stockSaldo(p.ID) != -2000 {
		t.Errorf("tras reintentar: %+v, saldo %d; quiero 1 movimiento y -2000", ms, e.stockSaldo(p.ID))
	}
}

// RF-19 @PC-6: la confirmación que falla (outbox caído) no deja movimiento de stock.
func TestStock_ConfirmacionFallidaNoMueve_RF19(t *testing.T) {
	out := posfalso.NuevoPublicadorOutbox()
	out.FallarCon(errors.New("error simulado outbox"))
	e := nuevoEntornoCobro(t, conOutboxFalso(out))
	e.stockConGlobal(true)
	p := e.prepararProducto("Yerba", 450_000, "7790001000011")
	e.stockMarcar(p.ID)
	v := e.escanear("7790001000011", 2)
	tot := v.TotalFinalCentavos
	if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: tot, EfectivoRecibidoCentavos: &tot}}}); err == nil {
		t.Fatal("esperaba el error del outbox")
	}
	if e.stockSaldo(p.ID) != 0 || e.contar("SELECT count(*) FROM movimiento_stock") != 0 || e.stockEstadoVenta(v.ID) != "EnCurso" {
		t.Errorf("el rollback dejó saldo %d o movimientos", e.stockSaldo(p.ID))
	}
}

// RF-19 RF-33 @PC-6: la devolución repone si hubo movimiento VENTA de ese ítem (dos parciales del mismo ítem, uno
// por devolución), aunque hoy el control esté apagado; sin movimiento de venta no repone.
func TestStock_DevolucionRepone_RF19(t *testing.T) {
	e := nuevoEntornoCobro(t)
	g := e.stockConGlobal(true)
	p := e.prepararProducto("Yerba", 450_000, "7790001000011")
	e.stockMarcar(p.ID)
	e.stockFijar(p.ID, 10_000)
	v := e.escanear("7790001000011", 3)
	cob := e.stockEfectivo(v.TotalFinalCentavos)
	item := cob.Venta.Items[0].ID
	if e.stockSaldo(p.ID) != 7000 {
		t.Fatalf("saldo tras vender 3 = %d; quiero 7000", e.stockSaldo(p.ID))
	}
	devolver := func(venta, item, cant int64) {
		t.Helper()
		if _, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{VentaID: venta, Motivo: "No le gustó",
			Items: []dominio.ItemDevolucionSolicitado{{ItemID: item, CantidadMilesimas: dinero.Milesimas(cant)}},
			PIN:   registro.Secreto(pinDuenoPrueba)}); err != nil {
			t.Fatalf("RegistrarDevolucion: %v", err)
		}
	}

	// Primera parcial: +1.
	devolver(cob.Venta.ID, item, 1000)
	if e.stockSaldo(p.ID) != 8000 {
		t.Errorf("tras la 1.ª parcial = %d; quiero 8000", e.stockSaldo(p.ID))
	}
	// Segunda parcial del mismo ítem, con el control ya apagado: repone igual (hubo descuento).
	*g = false
	devolver(cob.Venta.ID, item, 1000)
	ms := e.stockMovs(p.ID, "DEVOLUCION")
	if len(ms) != 2 || ms[0].delta != 1000 || ms[1].delta != 1000 || ms[1].anterior != 8000 || ms[1].nuevo != 9000 ||
		ms[0].devolucion == nil || ms[1].devolucion == nil || *ms[0].devolucion == *ms[1].devolucion ||
		ms[0].itemVenta == nil || *ms[0].itemVenta != item || e.stockSaldo(p.ID) != 9000 {
		t.Fatalf("dos parciales con el control apagado = %+v, saldo %d", ms, e.stockSaldo(p.ID))
	}
	// Tercera (total del resto), otra vez con el control prendido.
	*g = true
	devolver(cob.Venta.ID, item, 1000)
	if e.stockSaldo(p.ID) != 10_000 {
		t.Errorf("tras devolver las 3 = %d; quiero 10000", e.stockSaldo(p.ID))
	}

	// Venta hecha con el control apagado: la devolución no repone (nunca se descontó), aunque hoy esté prendido.
	*g = false
	v2 := e.escanear("7790001000011", 2)
	cob2 := e.stockEfectivo(v2.TotalFinalCentavos)
	*g = true
	devolver(cob2.Venta.ID, cob2.Venta.Items[0].ID, 2000)
	if e.stockSaldo(p.ID) != 10_000 || len(e.stockMovs(p.ID, "DEVOLUCION")) != 3 {
		t.Errorf("devolver lo que no se descontó movió el stock: saldo %d", e.stockSaldo(p.ID))
	}
}

// RF-19 @PC-6: una línea que no puede calcular su saldo (fuera del CHECK) se saltea con Warn y no aborta ni la
// venta, ni la devolución, ni la compra.
func TestStock_SalteaConAvisoSinAbortar_RF19(t *testing.T) {
	const limite = int64(catdominio.LimiteStockMilesimas)
	t.Run("venta", func(t *testing.T) {
		log := capturarLogStock(t)
		e := nuevoEntornoCobro(t)
		e.stockConGlobal(true)
		p := e.prepararProducto("Yerba", 450_000, "7790001000011")
		e.stockMarcar(p.ID)
		e.stockFijar(p.ID, -limite+500)
		v := e.escanear("7790001000011", 1) // -1000 → sale del CHECK
		res := e.stockEfectivo(v.TotalFinalCentavos)
		if e.stockEstadoVenta(res.Venta.ID) != "Confirmada" || len(e.stockMovs(p.ID, "VENTA")) != 0 || e.stockSaldo(p.ID) != -limite+500 {
			t.Errorf("la venta no confirmó limpia: estado %s, saldo %d", e.stockEstadoVenta(res.Venta.ID), e.stockSaldo(p.ID))
		}
		if !bytes.Contains(log.Bytes(), []byte("level=WARN")) {
			t.Errorf("falta el Warn de la línea salteada. Log: %s", log)
		}
	})
	t.Run("devolución", func(t *testing.T) {
		log := capturarLogStock(t)
		e := nuevoEntornoCobro(t)
		e.stockConGlobal(true)
		p := e.prepararProducto("Yerba", 450_000, "7790001000011")
		e.stockMarcar(p.ID)
		v := e.escanear("7790001000011", 3)
		cob := e.stockEfectivo(v.TotalFinalCentavos)
		e.stockFijar(p.ID, limite-500) // +3000 se pasaría del tope
		if _, err := e.pos.RegistrarDevolucion(conCaja(t), servicio.DevolverVentaPedido{VentaID: cob.Venta.ID, Motivo: "Vencida",
			Items: []dominio.ItemDevolucionSolicitado{{ItemID: cob.Venta.Items[0].ID, CantidadMilesimas: 3000}},
			PIN:   registro.Secreto(pinDuenoPrueba)}); err != nil {
			t.Fatalf("la devolución abortó por el stock: %v", err)
		}
		if len(e.stockMovs(p.ID, "DEVOLUCION")) != 0 || e.stockSaldo(p.ID) != limite-500 || !bytes.Contains(log.Bytes(), []byte("level=WARN")) {
			t.Errorf("devolución: saldo %d; quiero sin movimiento y con Warn", e.stockSaldo(p.ID))
		}
	})
}
