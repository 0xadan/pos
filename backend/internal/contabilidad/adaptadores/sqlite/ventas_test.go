// RF-63 (Más usados de los últimos 7 días), 7.2 (VENTA, ITEM_VENTA), 7.4
// (estados Confirmada y DevueltaParcial), ADR 0011 (adaptador real
// VentasRecientes, ranking por tickets distintos) y RNF-15 (fechas UTC):
// pruebas de integración SQLite de sqlite.NuevoVentas(). Plan T-PC1-10.
//
// Contrato que asumen estas pruebas
// (backend/internal/contabilidad/adaptadores/sqlite):
//
//	type Ventas struct{}
//	func NuevoVentas() *Ventas
//	func (*Ventas) Listar(ctx context.Context, q db.Ejecutor, desde, hasta time.Time) ([]dominio.VentaProducto, error)
package sqlite_test

import (
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

type entornoVentas struct {
	t       *testing.T
	base    *db.Base
	usuario int64
	caja    int64
	turno   int64
	catID   int64
	rubroID int64
	ticket  int64
}

var refApertura = time.Date(2026, 12, 2, 0, 30, 0, 0, time.UTC)

func nuevoEntornoVentas(t *testing.T) *entornoVentas {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	r := reloj.NuevoFalso(refApertura)
	aud := auditoria.NuevoServicio(r, b, servicio.Acciones()...)
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID); err != nil {
		t.Fatal(err)
	}
	var caja int64
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id FROM dispositivo WHERE nombre = 'Caja PC'").Scan(&caja); err != nil {
		t.Fatal(err)
	}
	var catID, rubroID int64
	if err := b.Lector().QueryRowContext(t.Context(), "SELECT id, rubro_id FROM categoria WHERE deleted_at IS NULL ORDER BY id LIMIT 1").Scan(&catID, &rubroID); err != nil {
		t.Fatal(err)
	}
	ap := db.Fecha(refApertura.Add(-10 * 24 * time.Hour))
	res, err := b.Escritor().ExecContext(t.Context(), `INSERT INTO caja_turno
		(usuario_id, dispositivo_id, estado, fondo_fijo_centavos, apertura, cierre, created_at)
		VALUES (?, ?, 'CERRADO', 2000000, ?, ?, ?)`, u.ID, caja, ap, ap, ap)
	if err != nil {
		t.Fatal(err)
	}
	turno, _ := res.LastInsertId()
	return &entornoVentas{t: t, base: b, usuario: u.ID, caja: caja, turno: turno, catID: catID, rubroID: rubroID}
}

func (e *entornoVentas) exec(q string, args ...any) int64 {
	e.t.Helper()
	r, err := e.base.Escritor().ExecContext(e.t.Context(), q, args...)
	if err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	id, _ := r.LastInsertId()
	return id
}

func (e *entornoVentas) productoNormal(nombre string, conCodigo bool) int64 {
	f := db.Fecha(refApertura.Add(-30 * 24 * time.Hour))
	id := e.exec(`INSERT INTO producto (nombre, categoria_id, tipo, costo_centavos, costo_real,
		precio_venta_centavos, precio_actualizado_en, activo, created_at, updated_at)
		VALUES (?, ?, 'NORMAL', 0, 0, 100000, ?, 1, ?, ?)`, nombre, e.catID, f, f, f)
	if conCodigo {
		e.exec("INSERT INTO codigo_barra (codigo, producto_id, unidades_por_pack, created_at, updated_at) VALUES (?, ?, 1, ?, ?)",
			"7790000000001", id, f, f)
	}
	return id
}

func (e *entornoVentas) productoPesable(nombre string, plu int64) int64 {
	f := db.Fecha(refApertura.Add(-30 * 24 * time.Hour))
	return e.exec(`INSERT INTO producto (nombre, categoria_id, tipo, plu, costo_centavos, costo_real,
		precio_kg_centavos, precio_actualizado_en, activo, created_at, updated_at)
		VALUES (?, ?, 'PESABLE', ?, 0, 0, 1200000, ?, 1, ?, ?)`, nombre, e.catID, plu, f, f, f)
}

func (e *entornoVentas) generico(cod string) int64 {
	var id int64
	if err := e.base.Lector().QueryRowContext(e.t.Context(),
		"SELECT id FROM producto WHERE codigo_generico = ? AND activo = 1", cod).Scan(&id); err != nil {
		e.t.Fatalf("genérico %s: %v", cod, err)
	}
	return id
}

func (e *entornoVentas) venta(estado string, fecha time.Time) int64 {
	e.ticket++
	f := db.Fecha(fecha)
	return e.exec(`INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora,
		total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, facturar_manual, created_at)
		VALUES (?, ?, ?, ?, ?, 100000, 0, 100000, ?, 0, ?)`, e.ticket, e.turno, e.usuario, e.caja, f, estado, f)
}

func (e *entornoVentas) item(ventaID int64, productoID *int64, tipo string, cant, devuelto int64, fecha time.Time) int64 {
	var rubro any
	if productoID != nil {
		rubro = e.rubroID
	}
	return e.exec(`INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
		cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos,
		costo_unitario_centavos, costo_estimado, devuelto_milesimas, created_at)
		VALUES (?, ?, ?, ?, 'Item', ?, 1, 100000, 100000, 0, 0, ?, ?)`,
		ventaID, productoID, rubro, tipo, cant, devuelto, db.Fecha(fecha))
}

// RF-63, 7.4, ADR 0011, RNF-15: ventana móvil [desde, hasta) exacta al ms;
// solo entran ventas Confirmada y DevueltaParcial.
func TestVentasRecientes_VentanaYEstados_RF63(t *testing.T) {
	e := nuevoEntornoVentas(t)
	prod := e.productoNormal("Hielo 2 kg", false)
	hasta := refApertura
	desde := hasta.Add(-7 * 24 * time.Hour)

	vEnDesde := e.venta("Confirmada", desde)
	e.item(vEnDesde, &prod, "PRODUCTO", 1000, 0, desde)

	vAntes := e.venta("Confirmada", desde.Add(-time.Millisecond))
	e.item(vAntes, &prod, "PRODUCTO", 1000, 0, desde.Add(-time.Millisecond))

	vEnHasta := e.venta("Confirmada", hasta)
	e.item(vEnHasta, &prod, "PRODUCTO", 1000, 0, hasta)

	vAntesHasta := e.venta("DevueltaParcial", hasta.Add(-time.Millisecond))
	e.item(vAntesHasta, &prod, "PRODUCTO", 2000, 1000, hasta.Add(-time.Millisecond))

	for _, est := range []string{"EnCurso", "Pausada", "Cancelada", "EsperandoPago", "Anulada"} {
		v := e.venta(est, desde.Add(time.Hour))
		e.item(v, &prod, "PRODUCTO", 1000, 0, desde.Add(time.Hour))
	}

	ventas := sqlite.NuevoVentas()
	var got []dominio.VentaProducto
	got, err := ventas.Listar(t.Context(), e.base.Lector(), desde, hasta)
	if err != nil {
		t.Fatalf("Listar: %v", err)
	}

	var ids []int64
	for _, r := range got {
		if r.Fecha.Location() != time.UTC {
			t.Errorf("Fecha sin UTC: %v", r.Fecha)
		}
		ids = append(ids, r.VentaID)
	}
	slices.Sort(ids)
	want := []int64{vEnDesde, vAntesHasta}
	slices.Sort(want)
	if !slices.Equal(ids, want) {
		t.Errorf("ventas devueltas = %v; quiero %v", ids, want)
	}
}

// RF-63, ADR 0011, 7.2: incluye PRODUCTO, GENERICO y PESABLE con producto_id
// no nulo, cantidad_milesimas > 0 y devuelto_milesimas < cantidad_milesimas;
// excluye AJUSTE/SENA/ENVASE, líneas en 0 por Supr y devueltos por completo;
// devuelve filas sin agrupar.
func TestVentasRecientes_FiltrosDeItemsYSupr_RF63(t *testing.T) {
	e := nuevoEntornoVentas(t)
	hielo := e.productoNormal("Hielo", false)
	pan := e.generico("02")
	jamon := e.productoPesable("Jamón", 120)
	f := refApertura.Add(-2 * time.Hour)

	v := e.venta("DevueltaParcial", f)
	// Entran: 2 líneas del mismo producto (sin agrupar), genérico y pesable parcial.
	e.item(v, &hielo, "PRODUCTO", 1000, 0, f)
	e.item(v, &hielo, "PRODUCTO", 2000, 0, f)
	e.item(v, &pan, "GENERICO", 1000, 0, f)
	e.item(v, &jamon, "PESABLE", 500, 250, f)

	// Excluidos:
	e.item(v, nil, "AJUSTE", 1000, 0, f)
	e.item(v, nil, "SENA", 1000, 0, f)
	e.item(v, nil, "ENVASE", 1000, 0, f)
	e.item(v, &hielo, "PRODUCTO", 0, 0, f)     // puesto en 0 por Supr
	e.item(v, &jamon, "PESABLE", 300, 300, f)  // devuelto por completo
	e.item(v, &pan, "GENERICO", 1000, 1000, f) // devuelto por completo

	got, err := sqlite.NuevoVentas().Listar(t.Context(), e.base.Lector(), refApertura.Add(-24*time.Hour), refApertura)
	if err != nil {
		t.Fatalf("Listar: %v", err)
	}
	var productos []int64
	for _, r := range got {
		if r.VentaID != v {
			t.Errorf("VentaID = %d; quiero %d", r.VentaID, v)
		}
		productos = append(productos, r.ProductoID)
	}
	slices.Sort(productos)
	want := []int64{pan, hielo, hielo, jamon}
	slices.Sort(want)
	if !slices.Equal(productos, want) {
		t.Errorf("productos sin agrupar = %v; quiero %v", productos, want)
	}
}

// RF-63, RF-20, ADR 0011: conecta sqlite.NuevoVentas() al servicio real de
// contabilidad; AbrirTurno rankea por COUNT(DISTINCT venta_id) y rellena con
// genéricos y pesables sin repetir.
func TestVentasRecientes_IntegradoConAbrirTurno_RF63(t *testing.T) {
	e := nuevoEntornoVentas(t)
	hielo := e.productoNormal("Hielo 2 kg", false)
	gaseosaConEAN := e.productoNormal("Coca-Cola 2.25L", true) // no elegible (tiene código de barras, opción C)
	jamon := e.productoPesable("Jamón cocido", 120)
	pan := e.generico("02")

	// Hielo en 2 ventas distintas; Jamón en 1 venta (con 2 líneas, igual cuenta 1 ticket);
	// Coca-Cola en 5 ventas (no elegible, no ocupa lugar); Pan en 0 ventas (entra en relleno).
	for i := range 2 {
		v := e.venta("Confirmada", refApertura.Add(-time.Duration(i+1)*time.Hour))
		e.item(v, &hielo, "PRODUCTO", 1000, 0, refApertura.Add(-time.Hour))
	}
	vJamon := e.venta("DevueltaParcial", refApertura.Add(-3*time.Hour))
	e.item(vJamon, &jamon, "PESABLE", 250, 0, refApertura.Add(-3*time.Hour))
	e.item(vJamon, &jamon, "PESABLE", 250, 0, refApertura.Add(-3*time.Hour))
	for i := range 5 {
		v := e.venta("Confirmada", refApertura.Add(-time.Duration(i+1)*time.Minute))
		e.item(v, &gaseosaConEAN, "PRODUCTO", 1000, 0, refApertura.Add(-time.Minute))
	}

	r := reloj.NuevoFalso(refApertura)
	aud := auditoria.NuevoServicio(r, e.base, servicio.Acciones()...)
	svc, err := servicio.Nuevo(e.base, sqlite.NuevoRepositorio(e.base), sqlite.NuevoVentas(), r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	ctx := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: e.caja, Nombre: "Caja PC", Tipo: "CAJA"})
	if _, err := svc.AbrirTurno(ctx, 2_000_000); err != nil {
		t.Fatalf("AbrirTurno: %v", err)
	}
	mu, err := svc.MasUsados(ctx)
	if err != nil {
		t.Fatalf("MasUsados: %v", err)
	}
	var ids []int64
	for _, p := range mu.Productos {
		ids = append(ids, p.ProductoID)
		if p.ProductoID == gaseosaConEAN {
			t.Errorf("el producto NORMAL con código de barras (%d) no debe entrar en Más usados", gaseosaConEAN)
		}
	}
	want := []int64{
		hielo,
		jamon,
		e.generico("01"), pan, e.generico("03"), e.generico("04"), e.generico("05"), e.generico("06"),
	}
	if !slices.Equal(ids, want) {
		t.Errorf("Más usados = %v; quiero %v", ids, want)
	}
}

// RF-33, RF-53, RN-12, RNF-13 @PC-1: unicidad (cuenta_cobro_id, lote, cupon)
// devuelve ErrCuponRepetido y pagos negativos de devolución con lote/cupon NULL
// no chocan con la restricción única ni entre sí. Plan T-PC1-23, Tanda 2.
func TestRepositorio_PagoTarjetaManual_CuponUnicoYDevolucionNull(t *testing.T) {
	e := nuevoEntornoVentas(t)
	f := db.Fecha(refApertura)

	e.exec(`INSERT INTO cuit_monotributo (cuit, razon_social, activo, created_at, updated_at)
		VALUES ('20123456786', 'Almacén Don José', 1, ?, ?)`, f, f)
	cuentaID := e.exec(`INSERT INTO cuenta_cobro
		(cuit, tipo, nombre, terminal_id, admite_transferencia, admite_qr, admite_tarjeta, activo, created_at, updated_at)
		VALUES ('20123456786', 'MANUAL', 'Posnet Caja', 'TERM-01', 0, 0, 1, 1, ?, ?)`, f, f)

	v1 := e.venta("Confirmada", refApertura)
	v2 := e.venta("Confirmada", refApertura)
	dev1 := e.exec(`INSERT INTO devolucion (venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
		VALUES (?, 'VENTA', ?, ?, 'Parcial 1', 0, 55000, ?, ?)`, v1, e.usuario, e.usuario, f, f)
	dev2 := e.exec(`INSERT INTO devolucion (venta_id, tipo, usuario_id, autorizado_por, motivo, total, monto_centavos, fecha_hora, created_at)
		VALUES (?, 'VENTA', ?, ?, 'Parcial 2', 1, 55000, ?, ?)`, v1, e.usuario, e.usuario, f, f)

	repo := sqlite.NuevoRepositorio(e.base)
	marca, u4, lote, cupon := "Visa", "1234", "001", "0042"
	cuotas := 3

	_, err := repo.InsertarPagoVenta(t.Context(), e.base.Escritor(), dominio.Pago{
		VentaID:        &v1,
		TurnoID:        e.turno,
		CuentaCobroID:  &cuentaID,
		Medio:          "TARJETA",
		MontoCentavos:  dinero.Centavos(110_000),
		Estado:         "APROBADO",
		AprobadoManual: true,
		MarcaTarjeta:   &marca,
		Ultimos4:       &u4,
		Cuotas:         &cuotas,
		Lote:           &lote,
		Cupon:          &cupon,
		CreatedAt:      refApertura,
	})
	if err != nil {
		t.Fatalf("InsertarPagoVenta 1: %v", err)
	}

	// Mismo (cuenta_cobro_id, lote, cupon) debe devolver ErrCuponRepetido.
	_, err = repo.InsertarPagoVenta(t.Context(), e.base.Escritor(), dominio.Pago{
		VentaID:        &v2,
		TurnoID:        e.turno,
		CuentaCobroID:  &cuentaID,
		Medio:          "TARJETA",
		MontoCentavos:  dinero.Centavos(110_000),
		Estado:         "APROBADO",
		AprobadoManual: true,
		MarcaTarjeta:   &marca,
		Ultimos4:       &u4,
		Cuotas:         &cuotas,
		Lote:           &lote,
		Cupon:          &cupon,
		CreatedAt:      refApertura,
	})
	if !errors.Is(err, dominio.ErrCuponRepetido) {
		t.Fatalf("cupón duplicado err = %v; quiero ErrCuponRepetido", err)
	}
	// El error dice en qué venta se usó (lienzo, «Tarjeta a mano»).
	var numero int64
	if errQ := e.base.Lector().QueryRowContext(t.Context(), "SELECT numero_ticket FROM venta WHERE id = ?", v1).Scan(&numero); errQ != nil {
		t.Fatal(errQ)
	}
	if rep, ok := errors.AsType[*dominio.CuponRepetido](err); !ok || rep.VentaNumeroTicket != numero {
		t.Errorf("cupón duplicado = %#v; quiero la venta %d", err, numero)
	}

	// Dos devoluciones con la misma cuenta_cobro_id y lote/cupon NULL no chocan.
	for _, devID := range []int64{dev1, dev2} {
		id := devID
		if _, err := repo.InsertarPagoDevolucion(t.Context(), e.base.Escritor(), dominio.Pago{
			DevolucionID:  &id,
			TurnoID:       e.turno,
			CuentaCobroID: &cuentaID,
			Medio:         "TARJETA",
			MontoCentavos: dinero.Centavos(-55_000),
			Estado:        "APROBADO",
			AutorizadoPor: &e.usuario,
			CreatedAt:     refApertura,
		}); err != nil {
			t.Fatalf("InsertarPagoDevolucion(%d) con lote/cupon NULL: %v", devID, err)
		}
	}
}
