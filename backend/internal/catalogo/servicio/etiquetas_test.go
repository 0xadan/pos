// RF-13 RF-15 RF-40 @PC-1 HU-06 (T-PC1-20, 02-plan.md "Diseño > Encolado
// por cambio manual", "Impresión de la cola", decisiones 4 y 5, huecos 10,
// 13 y 14): cola de etiquetas. Una sola PENDIENTE por producto (se actualiza
// el motivo); MANUAL y AUMENTO_MASIVO encolan al cambiar PRECIO o PRECIO_KG;
// IMPORTACION, COMPRA, BOLETA_IA, los cambios sin precio no; el alta sí (PRODUCTO_NUEVO, T-PC6-19). La
// impresión llama al puerto fuera de toda transacción y marca IMPRESA solo si
// salió; si falla, esa y las que siguen quedan PENDIENTE y se corta.
//
// Contrato que asumen estas pruebas:
//
//	catalogo/dominio:
//		type MotivoEtiqueta string  // MotivoAumentoMasivo "AUMENTO_MASIVO", MotivoPrecioManual "PRECIO_MANUAL", MotivoManual "MANUAL"
//		type EstadoEtiqueta string  // EtiquetaPendiente "PENDIENTE", EtiquetaImpresa "IMPRESA", EtiquetaDescartada "DESCARTADA"
//		type Etiqueta struct {
//			ID, ProductoID int64; Nombre string; Motivo MotivoEtiqueta; Estado EstadoEtiqueta
//			ImpresaEn *time.Time; CreatedAt, UpdatedAt time.Time
//		}
//		type DatosEtiqueta struct {
//			Nombre string; Pesable bool
//			PrecioCentavos dinero.Centavos // NORMAL: precio_venta; PESABLE: precio_kg
//			CodigoBarras string            // primer EAN-13/EAN-8 válido (EsEANConsultable), por código; "" si no hay
//			PrecioActualizadoEn time.Time
//		}
//		errores: "etiqueta_sin_precio" (PRECIO_LIBRE), "etiqueta_no_pendiente"
//	catalogo/servicio:
//		type ImpresoraEtiquetas interface { ImprimirEtiqueta(ctx context.Context, d dominio.DatosEtiqueta) error }
//		func (*Servicio) FijarImpresoraEtiquetas(i ImpresoraEtiquetas)
//		func (*Servicio) EncolarEtiqueta(ctx, productoID int64) (dominio.Etiqueta, error)        // MANUAL; si ya hay PENDIENTE la devuelve
//		func (*Servicio) EncolarEtiquetaPorCodigo(ctx, codigo string) (dominio.Etiqueta, error) // código de barras o referencia
//		func (*Servicio) Etiquetas(ctx, estado dominio.EstadoEtiqueta) ([]dominio.Etiqueta, error) // orden created_at, id
//		func (*Servicio) DescartarEtiqueta(ctx, id int64) error
//		type ResultadoImpresion struct { Impresas []int64; FallidaID int64; Mensaje string }
//		func (*Servicio) ImprimirEtiquetas(ctx, ids []int64) (ResultadoImpresion, error) // ids vacíos → datos_invalidos; ids no PENDIENTE se saltean
package servicio_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/raster"
)

// impresoraFalsa es el puerto ImpresoraEtiquetas de las pruebas: guarda lo
// que imprime; falla en la llamada fallarEn (1 = la primera; 0 = nunca) y
// corre durante antes de "imprimir".
type impresoraFalsa struct {
	mu       sync.Mutex
	llamadas int
	fallarEn int
	impresas []dominio.DatosEtiqueta
	durante  func(n int, d dominio.DatosEtiqueta) error
}

var _ servicio.ImpresoraEtiquetas = (*impresoraFalsa)(nil)

var errSinPapel = errors.New("impresora sin papel")

func (f *impresoraFalsa) ImprimirEtiqueta(_ context.Context, d dominio.DatosEtiqueta) error {
	f.mu.Lock()
	f.llamadas++
	n := f.llamadas
	durante := f.durante
	f.mu.Unlock()
	if durante != nil {
		if err := durante(n, d); err != nil {
			return err
		}
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if n == f.fallarEn {
		return errSinPapel
	}
	f.impresas = append(f.impresas, d)
	return nil
}

// ImprimirImagen cumple el puerto de T-PC6-21 (etiquetas con modelo); estas pruebas no lo usan.
func (f *impresoraFalsa) ImprimirImagen(context.Context, *raster.Mapa) error { return nil }

func (f *impresoraFalsa) copia() []dominio.DatosEtiqueta {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]dominio.DatosEtiqueta(nil), f.impresas...)
}

// filaCola es una fila de cola_etiqueta leída por SQL.
type filaCola struct {
	id             int64
	motivo, estado string
	impresaEn      *string
}

func (e *entorno) cola(producto int64) []filaCola {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(),
		"SELECT id, motivo, estado, impresa_en FROM cola_etiqueta WHERE producto_id = ? ORDER BY id", producto)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var out []filaCola
	for filas.Next() {
		var f filaCola
		if err := filas.Scan(&f.id, &f.motivo, &f.estado, &f.impresaEn); err != nil {
			e.t.Fatal(err)
		}
		out = append(out, f)
	}
	return out
}

// unaPendiente exige exactamente una fila en la cola del producto, PENDIENTE y con ese motivo.
func (e *entorno) unaPendiente(producto int64, motivo string) {
	e.t.Helper()
	var c []filaCola
	for _, f := range e.cola(producto) {
		if f.estado != "DESCARTADA" { // la del alta descartada por crearSinEtiqueta
			c = append(c, f)
		}
	}
	if len(c) != 1 || c[0].estado != "PENDIENTE" || c[0].motivo != motivo {
		e.t.Fatalf("cola del producto %d = %+v; quiero una PENDIENTE %s", producto, c, motivo)
	}
}

func fechaBase(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

// RF-13 RF-40 decisión 5 hueco 14: el cambio manual de precio encola
// PRECIO_MANUAL (sin redondear el precio); una sola PENDIENTE por producto con
// el motivo del último cambio; los demás orígenes, el alta y los cambios sin
// precio no encolan.
func TestGuardar_EncolaEtiqueta(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.svc.FijarRedondeoPrecio(multiploPrueba)
	ctx := conCaja(t)

	yerba := e.crear(e.yerba("1001"))
	e.unaPendiente(yerba.ID, "PRODUCTO_NUEVO") // T-PC6-19: el alta con precio encola

	d := datosDe(yerba)
	d.Nombre = "Yerba Playadito suave 1 kg"
	d.CostoCentavos = 300_000
	if _, err := e.svc.ModificarProducto(ctx, yerba.ID, d); err != nil {
		t.Fatal(err)
	}
	e.unaPendiente(yerba.ID, "PRODUCTO_NUEVO") // cambiar nombre y costo no suma otra ni cambia el motivo

	d.PrecioVentaCentavos = centavos(123_456)
	p, err := e.svc.ModificarProducto(ctx, yerba.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if *p.PrecioVentaCentavos != 123_456 {
		t.Errorf("precio manual = %d; quiero 123.456 (RF-40: el precio a mano no se redondea)", *p.PrecioVentaCentavos)
	}
	e.unaPendiente(yerba.ID, "PRECIO_MANUAL")
	if n := e.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_CAMBIADO' AND entidad_id = ?
		AND json_type(detalle_json, '$.lote') IS NOT NULL`, yerba.ID); n != 0 {
		t.Errorf("un cambio manual no lleva lote en detalle_json (%d filas)", n)
	}

	d.PrecioVentaCentavos = centavos(130_000)
	if _, err := e.svc.ModificarProducto(ctx, yerba.ID, d); err != nil {
		t.Fatal(err)
	}
	e.unaPendiente(yerba.ID, "PRECIO_MANUAL")

	if _, err := e.svc.CambiarPrecios(ctx, yerba.ID, dominio.PreciosACambiar{PrecioVentaCentavos: centavos(140_000)}, dominio.OrigenAumentoMasivo); err != nil {
		t.Fatal(err)
	}
	e.unaPendiente(yerba.ID, "AUMENTO_MASIVO")

	// PESABLE: el cambio de precio_kg también encola.
	jamon := e.crear(e.jamon())
	dj := datosDe(jamon)
	dj.PrecioKgCentavos = centavos(1_250_000)
	if _, err := e.svc.ModificarProducto(ctx, jamon.ID, dj); err != nil {
		t.Fatal(err)
	}
	e.unaPendiente(jamon.ID, "PRECIO_MANUAL")

	// Una MANUAL pendiente pasa a PRECIO_MANUAL con el cambio de precio, sin duplicar.
	galletitas := e.crearSinEtiqueta(e.yerba("1002"))
	if _, err := e.svc.EncolarEtiqueta(ctx, galletitas.ID); err != nil {
		t.Fatal(err)
	}
	e.unaPendiente(galletitas.ID, "MANUAL")
	dg := datosDe(galletitas)
	dg.PrecioVentaCentavos = centavos(460_000)
	if _, err := e.svc.ModificarProducto(ctx, galletitas.ID, dg); err != nil {
		t.Fatal(err)
	}
	e.unaPendiente(galletitas.ID, "PRECIO_MANUAL")

	// IMPORTACION, COMPRA y BOLETA_IA no encolan.
	otro := e.crearSinEtiqueta(e.yerba("1003"))
	for i, o := range []dominio.OrigenPrecio{dominio.OrigenImportacion, dominio.OrigenCompra, dominio.OrigenBoletaIA} {
		if _, err := e.svc.CambiarPrecios(ctx, otro.ID, dominio.PreciosACambiar{PrecioVentaCentavos: centavos(int64(500_000 + i))}, o); err != nil {
			t.Fatal(err)
		}
	}
	if n := len(e.cola(otro.ID)); n != 1 { // solo la DESCARTADA del alta
		t.Errorf("IMPORTACION/COMPRA/BOLETA_IA dejaron %d filas; quiero 1 (la del alta, descartada)", n)
	}
}

// RF-15 decisión 4: agregar a mano por id o por código; una por producto;
// PRECIO_LIBRE no (no tiene precio).
func TestColaEtiquetas_EncolarManual(t *testing.T) {
	e := nuevoEntorno(t, true)
	ctx := conCaja(t)
	yerba := e.crearSinEtiqueta(e.yerba("1001"))
	jamon := e.crearSinEtiqueta(e.jamon())
	if _, err := e.svc.AgregarCodigo(ctx, yerba.ID, "7790000000010", dominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		t.Fatal(err)
	}

	et, err := e.svc.EncolarEtiqueta(ctx, jamon.ID)
	if err != nil {
		t.Fatalf("EncolarEtiqueta: %v", err)
	}
	if et.ProductoID != jamon.ID || et.Motivo != dominio.MotivoManual || et.Estado != dominio.EtiquetaPendiente ||
		et.ImpresaEn != nil || !et.CreatedAt.Equal(inicio) || et.Nombre != "Jamón cocido" {
		t.Errorf("etiqueta = %+v; quiero PENDIENTE MANUAL del jamón creada %s", et, inicio)
	}
	e.reloj.Avanzar(time.Minute)
	et2, err := e.svc.EncolarEtiquetaPorCodigo(ctx, "7790000000010")
	if err != nil {
		t.Fatalf("EncolarEtiquetaPorCodigo: %v", err)
	}
	if et2.ProductoID != yerba.ID || et2.Motivo != dominio.MotivoManual {
		t.Errorf("por código = %+v; quiero la yerba MANUAL", et2)
	}
	// Repetir no duplica.
	if _, err := e.svc.EncolarEtiqueta(ctx, jamon.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.EncolarEtiquetaPorCodigo(ctx, "1001"); err != nil { // referencia de la yerba
		t.Fatal(err)
	}
	e.unaPendiente(jamon.ID, "MANUAL")
	e.unaPendiente(yerba.ID, "MANUAL")

	ls, err := e.svc.Etiquetas(ctx, dominio.EtiquetaPendiente)
	if err != nil {
		t.Fatal(err)
	}
	if len(ls) != 2 || ls[0].ProductoID != jamon.ID || ls[1].ProductoID != yerba.ID {
		t.Errorf("Etiquetas(PENDIENTE) = %+v; quiero jamón y yerba, en orden de alta", ls)
	}

	_, err = e.svc.EncolarEtiqueta(ctx, e.generico("01"))
	quiereCodigo(t, err, "etiqueta_sin_precio")
	_, err = e.svc.EncolarEtiqueta(ctx, 99_999)
	quiereCodigo(t, err, "no_existe")
	_, err = e.svc.EncolarEtiquetaPorCodigo(ctx, "7790000000997")
	quiereCodigo(t, err, "no_existe")
	baja := e.crearSinEtiqueta(e.yerba("1004"))
	if err := e.svc.BajaProducto(ctx, baja.ID); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.EncolarEtiqueta(ctx, baja.ID)
	quiereCodigo(t, err, "padre_inactivo")
	if n := e.contar("SELECT count(*) FROM cola_etiqueta WHERE estado = 'PENDIENTE'"); n != 2 {
		t.Errorf("%d pendientes en la cola; quiero 2", n)
	}
}

// RF-15: descartar deja DESCARTADA (final) y se puede volver a encolar.
func TestColaEtiquetas_Descartar(t *testing.T) {
	e := nuevoEntorno(t, true)
	ctx := conCaja(t)
	yerba := e.crear(e.yerba("1001"))
	et, err := e.svc.EncolarEtiqueta(ctx, yerba.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err := e.svc.DescartarEtiqueta(ctx, et.ID); err != nil {
		t.Fatalf("DescartarEtiqueta: %v", err)
	}
	if c := e.cola(yerba.ID); len(c) != 1 || c[0].estado != "DESCARTADA" || c[0].impresaEn != nil {
		t.Errorf("cola = %+v; quiero una DESCARTADA", c)
	}
	if ls, _ := e.svc.Etiquetas(ctx, dominio.EtiquetaPendiente); len(ls) != 0 {
		t.Errorf("pendientes = %+v; quiero ninguna", ls)
	}
	if ls, _ := e.svc.Etiquetas(ctx, dominio.EtiquetaDescartada); len(ls) != 1 {
		t.Errorf("descartadas = %+v; quiero una", ls)
	}
	quiereCodigo(t, e.svc.DescartarEtiqueta(ctx, et.ID), "etiqueta_no_pendiente")
	quiereCodigo(t, e.svc.DescartarEtiqueta(ctx, 99_999), "no_existe")

	if _, err := e.svc.EncolarEtiqueta(ctx, yerba.ID); err != nil {
		t.Fatalf("volver a encolar: %v", err)
	}
	if c := e.cola(yerba.ID); len(c) != 2 || c[1].estado != "PENDIENTE" {
		t.Errorf("cola = %+v; quiero la DESCARTADA y una PENDIENTE nueva", c)
	}
}

// RF-15 huecos 10 y 13: imprime con precio y fecha actuales y el primer EAN
// válido; IMPRESA con impresa_en del reloj; lo ya impreso no se repite.
func TestColaEtiquetas_Imprimir(t *testing.T) {
	e := nuevoEntorno(t, true)
	ctx := conCaja(t)
	imp := &impresoraFalsa{}
	e.svc.FijarImpresoraEtiquetas(imp)

	yerba := e.crear(e.yerba("1001"))
	for _, cod := range []string{"4001", "7790000000011", "7790000000010"} { // interno, EAN mal, EAN bien
		if _, err := e.svc.AgregarCodigo(ctx, yerba.ID, cod, dominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
			t.Fatal(err)
		}
	}
	jamon := e.crear(e.jamon())
	ety, err := e.svc.EncolarEtiqueta(ctx, yerba.ID)
	if err != nil {
		t.Fatal(err)
	}
	etj, err := e.svc.EncolarEtiqueta(ctx, jamon.ID)
	if err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Hour)
	cambio := e.reloj.Ahora()
	d := datosDe(yerba)
	d.PrecioVentaCentavos = centavos(470_000)
	if _, err := e.svc.ModificarProducto(ctx, yerba.ID, d); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Hour)
	impresion := e.reloj.Ahora()

	r, err := e.svc.ImprimirEtiquetas(ctx, []int64{ety.ID, etj.ID})
	if err != nil {
		t.Fatalf("ImprimirEtiquetas: %v", err)
	}
	if len(r.Impresas) != 2 || r.FallidaID != 0 {
		t.Errorf("resultado = %+v; quiero las dos impresas, sin falla", r)
	}
	got := imp.copia()
	if len(got) != 2 {
		t.Fatalf("impresas = %+v; quiero 2", got)
	}
	wantY := dominio.DatosEtiqueta{
		Nombre: "Yerba Playadito 1 kg", PrecioCentavos: 470_000,
		CodigoBarras: "7790000000010", PrecioActualizadoEn: cambio,
	}
	if g := got[0]; g.Nombre != wantY.Nombre || g.Pesable || g.PrecioCentavos != wantY.PrecioCentavos ||
		g.CodigoBarras != wantY.CodigoBarras || !g.PrecioActualizadoEn.Equal(cambio) {
		t.Errorf("yerba = %+v; quiero %+v (precio y fecha actuales, primer EAN válido)", g, wantY)
	}
	if g := got[1]; g.Nombre != "Jamón cocido" || !g.Pesable || g.PrecioCentavos != dinero.Centavos(1_200_000) ||
		g.CodigoBarras != "" || !g.PrecioActualizadoEn.Equal(inicio) {
		t.Errorf("jamón = %+v; quiero PESABLE $12.000/kg sin barra", g)
	}
	for _, p := range []int64{yerba.ID, jamon.ID} {
		c := e.cola(p)
		if len(c) != 1 || c[0].estado != "IMPRESA" || c[0].impresaEn == nil || *c[0].impresaEn != fechaBase(impresion) {
			t.Errorf("cola %d = %+v; quiero IMPRESA en %s", p, c, fechaBase(impresion))
		}
	}
	if ls, _ := e.svc.Etiquetas(ctx, dominio.EtiquetaImpresa); len(ls) != 2 || ls[0].ImpresaEn == nil || !ls[0].ImpresaEn.Equal(impresion) {
		t.Errorf("Etiquetas(IMPRESA) = %+v; quiero 2 con impresa_en", ls)
	}

	r, err = e.svc.ImprimirEtiquetas(ctx, []int64{ety.ID, etj.ID})
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Impresas) != 0 || len(imp.copia()) != 2 {
		t.Errorf("reimprimir IMPRESA: %+v, %d impresas; quiero nada nuevo", r, len(imp.copia()))
	}
	_, err = e.svc.ImprimirEtiquetas(ctx, nil)
	quiereCodigo(t, err, "datos_invalidos")
}

// RF-15 hueco 13: falla en la 2.ª → la 1.ª IMPRESA, la 2.ª y la 3.ª
// PENDIENTE y se corta la tanda; la próxima tanda imprime las que quedaron.
func TestColaEtiquetas_FallaCortaLaTanda(t *testing.T) {
	e := nuevoEntorno(t, true)
	ctx := conCaja(t)
	imp := &impresoraFalsa{fallarEn: 2}
	e.svc.FijarImpresoraEtiquetas(imp)

	var ids, prods []int64
	for _, ref := range []string{"1001", "1002", "1003"} {
		p := e.crear(e.yerba(ref))
		et, err := e.svc.EncolarEtiqueta(ctx, p.ID)
		if err != nil {
			t.Fatal(err)
		}
		ids, prods = append(ids, et.ID), append(prods, p.ID)
	}
	r, err := e.svc.ImprimirEtiquetas(ctx, ids)
	if err != nil {
		t.Fatalf("una falla de la impresora no es error del pedido: %v", err)
	}
	if len(r.Impresas) != 1 || r.Impresas[0] != ids[0] || r.FallidaID != ids[1] || r.Mensaje == "" {
		t.Errorf("resultado = %+v; quiero impresa %d, fallida %d y un mensaje", r, ids[0], ids[1])
	}
	if imp.llamadas != 2 {
		t.Errorf("llamadas = %d; quiero 2 (se corta tras la falla)", imp.llamadas)
	}
	for i, p := range prods {
		want := "PENDIENTE"
		if i == 0 {
			want = "IMPRESA"
		}
		if c := e.cola(p); len(c) != 1 || c[0].estado != want {
			t.Errorf("cola %d = %+v; quiero %s", p, c, want)
		}
	}

	r, err = e.svc.ImprimirEtiquetas(ctx, ids)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.Impresas) != 2 || r.FallidaID != 0 {
		t.Errorf("segunda tanda = %+v; quiero las 2 que quedaron", r)
	}
}

// RF-15 (02-plan.md "Impresión de la cola"): el puerto se llama fuera de toda
// transacción. Con una sola conexión de escritura, si hubiera una abierta,
// la escritura de la falsa esperaría hasta su plazo.
func TestColaEtiquetas_SinTransaccionAbiertaAlImprimir(t *testing.T) {
	e := nuevoEntorno(t, true)
	ctx := conCaja(t)
	yerba := e.crear(e.yerba("1001"))
	et, err := e.svc.EncolarEtiqueta(ctx, yerba.ID)
	if err != nil {
		t.Fatal(err)
	}
	var errEscritura error
	imp := &impresoraFalsa{durante: func(int, dominio.DatosEtiqueta) error {
		c, cancelar := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancelar()
		_, errEscritura = e.base.Escritor().ExecContext(c,
			"UPDATE producto SET updated_at = updated_at WHERE id = ?", yerba.ID)
		return nil
	}}
	e.svc.FijarImpresoraEtiquetas(imp)
	if _, err := e.svc.ImprimirEtiquetas(ctx, []int64{et.ID}); err != nil {
		t.Fatal(err)
	}
	if errEscritura != nil {
		t.Errorf("escribir mientras imprime: %v; quiero que no haya transacción abierta", errEscritura)
	}
}

// RF-15: dos tandas a la vez no imprimen dos veces la misma etiqueta (mutex
// del servicio y UPDATE … WHERE estado = 'PENDIENTE').
func TestColaEtiquetas_DosTandasALaVez(t *testing.T) {
	e := nuevoEntorno(t, true)
	ctx := conCaja(t)
	var ids []int64
	for _, ref := range []string{"1001", "1002"} {
		d := e.yerba(ref)
		d.Nombre = "Yerba " + ref
		p := e.crear(d)
		et, err := e.svc.EncolarEtiqueta(ctx, p.ID)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, et.ID)
	}
	entro := make(chan struct{}, 16)
	soltar := make(chan struct{})
	imp := &impresoraFalsa{durante: func(n int, _ dominio.DatosEtiqueta) error {
		entro <- struct{}{}
		if n == 1 {
			<-soltar // la primera tanda queda adentro de la impresora
		}
		return nil
	}}
	e.svc.FijarImpresoraEtiquetas(imp)

	type res struct {
		r   servicio.ResultadoImpresion
		err error
	}
	salida := make(chan res, 2)
	tanda := func() {
		r, err := e.svc.ImprimirEtiquetas(ctx, ids)
		salida <- res{r, err}
	}
	go tanda()
	select {
	case <-entro:
	case x := <-salida:
		close(soltar)
		t.Fatalf("la primera tanda terminó sin llegar a la impresora: %+v", x)
	}
	go tanda()
	// Si la segunda tanda no espera a la primera, entra a la impresora con la
	// etiqueta que la primera todavía no marcó; se le da un margen y se suelta.
	select {
	case <-entro:
	case <-time.After(200 * time.Millisecond):
	}
	close(soltar)
	total := 0
	for range 2 {
		x := <-salida
		if x.err != nil {
			t.Fatal(x.err)
		}
		total += len(x.r.Impresas)
	}
	impresas := imp.copia()
	if total != 2 || len(impresas) != 2 || impresas[0].Nombre == impresas[1].Nombre {
		t.Errorf("impresas = %d (resultado %d); quiero 2: cada etiqueta una sola vez", len(impresas), total)
	}
	if n := e.contar("SELECT count(*) FROM cola_etiqueta WHERE estado = 'IMPRESA'"); n != 2 {
		t.Errorf("%d IMPRESA; quiero 2", n)
	}
}
