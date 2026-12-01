// Códigos de barras del producto (7.2 CODIGO_BARRA, RF-34): agregar, mover,
// quitar (DELETE real, ADR 0007), repetidos siempre rechazados (01-analisis
// "CP": código de barras repetido siempre rechazado; criterio 12: también el
// de un producto dado de baja), solo en NORMAL (criterio 13), cambio de tipo
// con códigos (resolución 3), precio de pack auditado como
// PRECIO_PACK_CAMBIADO sin HISTORIAL_PRECIO (criterio 14, resolución 11,
// decisión del Dueño parte b), falta_dueno (resolución 1). RN-21. T-PC1-05 (b).
package servicio_test

import (
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
)

// Códigos de las pruebas: EAN-13 de la yerba y de su pack de 6 (DUN-14).
const (
	eanYerba  = "7790387000013"
	eanYerba2 = "7790387000020"
	packYerba = "17790387000010"
)

// filaCodigo es una fila de codigo_barra leída por SQL.
type filaCodigo struct {
	producto, unidades  int64
	precio              *int64
	creado, actualizado string
}

// codigoBarra lee la fila de un código; false si no está.
func (e *entorno) codigoBarra(cod string) (filaCodigo, bool) {
	e.t.Helper()
	var f filaCodigo
	err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT producto_id, unidades_por_pack,
		precio_pack_centavos, created_at, updated_at FROM codigo_barra WHERE codigo = ?`, cod).
		Scan(&f.producto, &f.unidades, &f.precio, &f.creado, &f.actualizado)
	if errors.Is(err, sql.ErrNoRows) {
		return f, false
	}
	if err != nil {
		e.t.Fatal(err)
	}
	return f, true
}

// filaPack es una auditoría PRECIO_PACK_CAMBIADO con su detalle.
type filaPack struct {
	usuario, dispositivo int64
	autorizado           *int64
	entidad              string
	entidadID            *int64
	codigo               string
	anterior, nuevo      *int64
	fecha                string
}

func (e *entorno) auditoriaPack() []filaPack {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT usuario_id, dispositivo_id,
		autorizado_por, entidad, entidad_id, json_extract(detalle_json, '$.codigo'),
		json_extract(detalle_json, '$.valor_anterior_centavos'),
		json_extract(detalle_json, '$.valor_nuevo_centavos'), fecha_hora
		FROM log_auditoria WHERE accion = 'PRECIO_PACK_CAMBIADO' ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var as []filaPack
	for filas.Next() {
		var a filaPack
		var cod sql.NullString
		if err := filas.Scan(&a.usuario, &a.dispositivo, &a.autorizado, &a.entidad, &a.entidadID,
			&cod, &a.anterior, &a.nuevo, &a.fecha); err != nil {
			e.t.Fatal(err)
		}
		a.codigo = cod.String
		as = append(as, a)
	}
	return as
}

func uno() dominio.DatosCodigoBarra { return dominio.DatosCodigoBarra{UnidadesPorPack: 1} }

func pack(unidades int64, precio *int64) dominio.DatosCodigoBarra {
	d := dominio.DatosCodigoBarra{UnidadesPorPack: unidades}
	if precio != nil {
		d.PrecioPackCentavos = centavos(*precio)
	}
	return d
}

func (e *entorno) agregar(producto int64, cod string, d dominio.DatosCodigoBarra) dominio.CodigoBarra {
	e.t.Helper()
	c, err := e.svc.AgregarCodigo(e.t.Context(), producto, cod, d)
	if err != nil {
		e.t.Fatalf("AgregarCodigo(%d, %s): %v", producto, cod, err)
	}
	return c
}

// tostadas es otro NORMAL de Almacén/General.
func (e *entorno) tostadas() dominio.DatosProducto {
	d := e.yerba("7790040000015")
	d.Nombre = "Tostadas Riera"
	d.Marca = ptr("Riera")
	d.PrecioVentaCentavos = centavos(180000)
	return d
}

// RN-21: el catálogo de acciones incluye el cambio de precio de pack.
func TestAcciones_PrecioPack_RN21(t *testing.T) {
	if servicio.AccionPrecioPackCambiado != "PRECIO_PACK_CAMBIADO" {
		t.Errorf("AccionPrecioPackCambiado = %q", servicio.AccionPrecioPackCambiado)
	}
	if !slices.Contains(servicio.Acciones(), "PRECIO_PACK_CAMBIADO") {
		t.Errorf("Acciones() = %v; falta PRECIO_PACK_CAMBIADO", servicio.Acciones())
	}
}

// RF-34: varios códigos por producto. Sin precio de pack no se audita, así
// que anda aunque no haya Dueño (resolución 1 solo frena lo auditado).
func TestAgregarCodigo_VariosPorProducto_RF34(t *testing.T) {
	e := nuevoEntorno(t, false)
	p := e.crear(e.yerba(eanYerba))
	e.reloj.Avanzar(time.Minute)
	ahora := e.reloj.Ahora()

	c := e.agregar(p.ID, eanYerba, uno())
	if c.Codigo != eanYerba || c.ProductoID != p.ID || c.UnidadesPorPack != 1 || c.PrecioPackCentavos != nil ||
		!c.CreatedAt.Equal(ahora) || !c.UpdatedAt.Equal(ahora) {
		t.Errorf("AgregarCodigo = %+v; quiero %s del producto %d, 1 unidad, sin precio, a las %v", c, eanYerba, p.ID, ahora)
	}
	e.agregar(p.ID, eanYerba2, uno())
	e.agregar(p.ID, packYerba, pack(6, nil)) // pack sin precio: se calcula al escanear (T-PC1-10)

	for cod, unidades := range map[string]int64{eanYerba: 1, eanYerba2: 1, packYerba: 6} {
		f, ok := e.codigoBarra(cod)
		if !ok || f.producto != p.ID || f.unidades != unidades || f.precio != nil || f.creado != db.Fecha(ahora) {
			t.Errorf("código %s = %+v (está=%v); quiero del producto %d con %d unidades", cod, f, ok, p.ID, unidades)
		}
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_PACK_CAMBIADO'"); n != 0 {
		t.Errorf("auditorías de pack sin precio = %d; quiero 0", n)
	}
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial = %d filas; quiero 0", n)
	}
}

// 7.2 (CODIGO_BARRA.codigo es PK) y criterio 12: un código repetido se
// rechaza siempre, en el mismo producto, en otro y si es de uno dado de baja.
func TestAgregarCodigo_Repetido_Criterio12(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba(eanYerba))
	o := e.crear(e.tostadas())
	e.agregar(y.ID, eanYerba, uno())

	_, err := e.svc.AgregarCodigo(t.Context(), y.ID, eanYerba, pack(6, nil))
	quiereCodigo(t, err, "codigo_barra_repetido")
	_, err = e.svc.AgregarCodigo(t.Context(), o.ID, eanYerba, uno())
	quiereCodigo(t, err, "codigo_barra_repetido")

	if err := e.svc.BajaProducto(t.Context(), y.ID); err != nil {
		t.Fatal(err)
	}
	_, err = e.svc.AgregarCodigo(t.Context(), o.ID, eanYerba, uno())
	quiereCodigo(t, err, "codigo_barra_repetido")

	if f, ok := e.codigoBarra(eanYerba); !ok || f.producto != y.ID || f.unidades != 1 {
		t.Errorf("el código repetido cambió: %+v", f)
	}
}

// Criterio 13: solo los NORMAL llevan códigos de barras.
func TestAgregarCodigo_SoloNormal_Criterio13(t *testing.T) {
	e := nuevoEntorno(t, true)
	j := e.crear(e.jamon())
	_, err := e.svc.AgregarCodigo(t.Context(), j.ID, "2010100000005", uno())
	quiereCodigo(t, err, "datos_invalidos")
	_, err = e.svc.AgregarCodigo(t.Context(), e.generico("02"), "7791234000012", uno())
	quiereCodigo(t, err, "datos_invalidos")
	if n := e.contar("SELECT count(*) FROM codigo_barra"); n != 0 {
		t.Errorf("codigo_barra = %d filas; quiero 0", n)
	}
}

// Criterios 4 y 13, resolución 5: formato, rangos reservados, pack y producto.
func TestAgregarCodigo_Invalidos_RF34(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crear(e.yerba(eanYerba))
	casos := []struct {
		nombre, cod string
		d           dominio.DatosCodigoBarra
	}{
		{"genérico 05", "05", uno()},
		{"PLU 101", "101", uno()},
		{"con letras", "77903870000AB", uno()},
		{"vacío", "", uno()},
		{"21 dígitos", "123456789012345678901", uno()},
		{"cero unidades", eanYerba, pack(0, nil)},
		{"precio con una unidad", eanYerba, pack(1, ptr(int64(45000)))},
		{"precio negativo", packYerba, pack(6, ptr(int64(-1)))},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			_, err := e.svc.AgregarCodigo(t.Context(), p.ID, c.cod, c.d)
			quiereCodigo(t, err, "datos_invalidos")
		})
	}
	_, err := e.svc.AgregarCodigo(t.Context(), 99999, eanYerba, uno())
	quiereCodigo(t, err, "no_existe")
	if n := e.contar("SELECT count(*) FROM codigo_barra"); n != 0 {
		t.Errorf("codigo_barra = %d filas; quiero 0", n)
	}
}

// RN-21 resolución 11, criterio 14 y decisión del Dueño (parte b): cada
// cambio del precio de pack, también al agregar el código con precio, deja
// una auditoría PRECIO_PACK_CAMBIADO del Dueño en «Caja PC», sin PIN, y
// ninguna fila en HISTORIAL_PRECIO. Cambiar solo las unidades no se audita.
// Pack de 6 yerbas a $25.000 → $26.000 → sin precio.
func TestPrecioPack_Auditado_SinHistorial_RN21(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crear(e.yerba(eanYerba))

	e.reloj.Avanzar(time.Minute)
	alta := e.reloj.Ahora()
	c := e.agregar(p.ID, packYerba, pack(6, ptr(int64(2_500_000))))
	if c.PrecioPackCentavos == nil || *c.PrecioPackCentavos != 2_500_000 || c.UnidadesPorPack != 6 {
		t.Errorf("AgregarCodigo = %+v; quiero 6 unidades a 2500000", c)
	}

	e.reloj.Avanzar(time.Minute)
	cambio := e.reloj.Ahora()
	m, err := e.svc.ModificarCodigo(t.Context(), packYerba, p.ID, pack(6, ptr(int64(2_600_000))))
	if err != nil {
		t.Fatalf("ModificarCodigo: %v", err)
	}
	if m.PrecioPackCentavos == nil || *m.PrecioPackCentavos != 2_600_000 || !m.UpdatedAt.Equal(cambio) || !m.CreatedAt.Equal(alta) {
		t.Errorf("ModificarCodigo = %+v; quiero 2600000, updated_at %v y created_at %v", m, cambio, alta)
	}

	// Mismo precio (y mismas unidades): nada que auditar.
	if _, err := e.svc.ModificarCodigo(t.Context(), packYerba, p.ID, pack(6, ptr(int64(2_600_000)))); err != nil {
		t.Fatal(err)
	}
	// Solo cambian las unidades de un pack con precio: se audita, porque
	// cambia lo que sale cada unidad.
	e.reloj.Avanzar(time.Minute)
	unidades := e.reloj.Ahora()
	if _, err := e.svc.ModificarCodigo(t.Context(), packYerba, p.ID, pack(12, ptr(int64(2_600_000)))); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	sinPrecio := e.reloj.Ahora()
	if _, err := e.svc.ModificarCodigo(t.Context(), packYerba, p.ID, pack(12, nil)); err != nil {
		t.Fatal(err)
	}
	if f, _ := e.codigoBarra(packYerba); f.unidades != 12 || f.precio != nil {
		t.Errorf("código = %+v; quiero 12 unidades sin precio", f)
	}

	a := e.auditoriaPack()
	quiero := []struct {
		anterior, nuevo string
		fecha           time.Time
	}{{"NULL", "2500000", alta}, {"2500000", "2600000", cambio}, {"2600000", "2600000", unidades}, {"2600000", "NULL", sinPrecio}}
	if len(a) != len(quiero) {
		t.Fatalf("auditoría de pack = %+v; quiero %d filas", a, len(quiero))
	}
	for i, q := range quiero {
		f := a[i]
		if val(f.anterior) != q.anterior || val(f.nuevo) != q.nuevo || f.fecha != db.Fecha(q.fecha) {
			t.Errorf("auditoría %d = %s→%s a las %s; quiero %s→%s a las %s",
				i, val(f.anterior), val(f.nuevo), f.fecha, q.anterior, q.nuevo, db.Fecha(q.fecha))
		}
		if f.entidad != "producto" || f.entidadID == nil || *f.entidadID != p.ID || f.codigo != packYerba ||
			f.usuario != e.dueno || f.dispositivo != e.caja || f.autorizado != nil {
			t.Errorf("auditoría %d = %+v; quiero producto %d, código %s, Dueño %d, Caja PC %d, sin autorizante",
				i, f, p.ID, packYerba, e.dueno, e.caja)
		}
	}
	if h := e.historial(p.ID); len(h) != 0 {
		t.Errorf("historial = %+v; el precio de pack no va a HISTORIAL_PRECIO (decisión del Dueño)", h)
	}
	if as := e.auditoria(p.ID); len(as) != 0 {
		t.Errorf("auditorías de precio/costo = %+v; quiero 0", as)
	}
	// El precio del producto no se tocó.
	if l, _ := e.svc.Producto(t.Context(), p.ID); *l.PrecioVentaCentavos != 450000 || !l.PrecioActualizadoEn.Equal(inicio) {
		t.Errorf("producto = %+v; quiero el precio y su fecha sin tocar", l)
	}
}

// Resolución 1: sin PIN del Dueño, poner o cambiar un precio de pack da
// falta_dueno y no toca nada; lo que no se audita sigue andando.
func TestPrecioPack_FaltaDueno_Resolucion1(t *testing.T) {
	for nombre, modo := range map[string]modoDueno{"sin Dueño": sinDueno, "Dueño sin PIN": duenoSinPIN} {
		t.Run(nombre, func(t *testing.T) { precioPackSinDueno(t, modo) })
	}
}

func precioPackSinDueno(t *testing.T, modo modoDueno) {
	e := armar(t, modo, servicio.Acciones())
	p := e.crear(e.yerba(eanYerba))

	_, err := e.svc.AgregarCodigo(t.Context(), p.ID, packYerba, pack(6, ptr(int64(2_500_000))))
	quiereCodigo(t, err, "falta_dueno")
	if _, ok := e.codigoBarra(packYerba); ok {
		t.Error("quedó el código con precio sin Dueño")
	}

	e.agregar(p.ID, packYerba, pack(6, nil))
	_, err = e.svc.ModificarCodigo(t.Context(), packYerba, p.ID, pack(6, ptr(int64(2_500_000))))
	quiereCodigo(t, err, "falta_dueno")
	if f, _ := e.codigoBarra(packYerba); f.precio != nil {
		t.Errorf("el precio de pack cambió sin Dueño: %+v", f)
	}
	if _, err := e.svc.ModificarCodigo(t.Context(), packYerba, p.ID, pack(12, nil)); err != nil {
		t.Errorf("cambiar solo las unidades sin Dueño: %v; quiero nil", err)
	}

	// Decisión del Dueño (parte b): quitar o mover un código con precio de
	// pack se audita; sin PIN, falta_dueno y nada cambia. El precio se pone
	// por SQL porque sin Dueño el servicio no lo deja poner.
	o := e.crear(e.tostadas())
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"UPDATE codigo_barra SET precio_pack_centavos = 2500000 WHERE codigo = ?", packYerba); err != nil {
		t.Fatal(err)
	}
	quiereCodigo(t, e.svc.QuitarCodigo(t.Context(), packYerba), "falta_dueno")
	_, err = e.svc.ModificarCodigo(t.Context(), packYerba, o.ID, pack(12, ptr(int64(2_500_000))))
	quiereCodigo(t, err, "falta_dueno")
	if f, ok := e.codigoBarra(packYerba); !ok || f.producto != p.ID || f.precio == nil || *f.precio != 2_500_000 {
		t.Errorf("sin Dueño se quitó o movió el código con precio: %+v (está=%v)", f, ok)
	}
	// Sin precio de pack, quitar no se audita y anda.
	e.agregar(p.ID, eanYerba, uno())
	if err := e.svc.QuitarCodigo(t.Context(), eanYerba); err != nil {
		t.Errorf("quitar un código sin precio sin Dueño: %v; quiero nil", err)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'PRECIO_PACK_CAMBIADO'"); n != 0 {
		t.Errorf("auditorías de pack = %d; quiero 0", n)
	}
}

// RN-21 "misma transacción": si la auditoría falla, no queda el código ni el
// precio de pack nuevo (auditoría armada sin PRECIO_PACK_CAMBIADO).
func TestPrecioPack_Atomico_RN21(t *testing.T) {
	var acciones []string
	for _, a := range servicio.Acciones() {
		if a != "PRECIO_PACK_CAMBIADO" {
			acciones = append(acciones, a)
		}
	}
	e := armar(t, duenoConPIN, acciones)
	p := e.crear(e.yerba(eanYerba))
	if _, err := e.svc.AgregarCodigo(t.Context(), p.ID, packYerba, pack(6, ptr(int64(2_500_000)))); err == nil {
		t.Fatal("AgregarCodigo sin poder auditar devolvió nil; quiero error")
	}
	if _, ok := e.codigoBarra(packYerba); ok {
		t.Error("quedó el código sin auditoría")
	}
	e.agregar(p.ID, packYerba, pack(6, nil))
	if _, err := e.svc.ModificarCodigo(t.Context(), packYerba, p.ID, pack(6, ptr(int64(2_500_000)))); err == nil {
		t.Fatal("ModificarCodigo sin poder auditar devolvió nil; quiero error")
	}
	if f, _ := e.codigoBarra(packYerba); f.precio != nil || f.actualizado != db.Fecha(inicio) {
		t.Errorf("quedó el precio de pack sin auditoría: %+v", f)
	}
	// Quitar uno con precio tampoco se hace si no se puede auditar.
	if _, err := e.base.Escritor().ExecContext(t.Context(),
		"UPDATE codigo_barra SET precio_pack_centavos = 2500000 WHERE codigo = ?", packYerba); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.QuitarCodigo(t.Context(), packYerba); err == nil {
		t.Fatal("QuitarCodigo con precio sin poder auditar devolvió nil; quiero error")
	}
	if _, ok := e.codigoBarra(packYerba); !ok {
		t.Error("se quitó el código con precio sin auditoría")
	}
}

// packAud es lo que se espera de una auditoría PRECIO_PACK_CAMBIADO.
type packAud struct {
	producto        int64
	anterior, nuevo string
}

// quierePack compara las auditorías de pack desde la posición desde.
func (e *entorno) quierePack(desde int, cod string, quiero []packAud) {
	e.t.Helper()
	a := e.auditoriaPack()
	if len(a) != desde+len(quiero) {
		e.t.Fatalf("auditorías de pack = %d (%+v); quiero %d", len(a), a, desde+len(quiero))
	}
	for i, q := range quiero {
		f := a[desde+i]
		if f.entidad != "producto" || f.entidadID == nil || *f.entidadID != q.producto || f.codigo != cod ||
			val(f.anterior) != q.anterior || val(f.nuevo) != q.nuevo ||
			f.usuario != e.dueno || f.dispositivo != e.caja || f.autorizado != nil {
			e.t.Errorf("auditoría %d = %+v (%s→%s); quiero producto %d, código %s, %s→%s, Dueño en Caja PC",
				desde+i, f, val(f.anterior), val(f.nuevo), q.producto, cod, q.anterior, q.nuevo)
		}
	}
}

// Decisión del Dueño (parte b), RN-21: quitar un código con precio de pack
// deja PRECIO_PACK_CAMBIADO con entidad_id = producto que lo tenía y detalle
// {codigo, valor_anterior_centavos: precio, valor_nuevo_centavos: null}.
// Quitar uno sin precio no se audita. Nada va al historial.
func TestQuitarCodigo_ConPrecio_Auditado(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba(eanYerba))
	e.agregar(y.ID, eanYerba, uno())
	e.agregar(y.ID, packYerba, pack(6, ptr(int64(2_500_000))))
	e.reloj.Avanzar(time.Minute)

	if err := e.svc.QuitarCodigo(t.Context(), packYerba); err != nil {
		t.Fatalf("QuitarCodigo: %v", err)
	}
	e.quierePack(1, packYerba, []packAud{{y.ID, "2500000", "NULL"}})
	if a := e.auditoriaPack(); a[1].fecha != db.Fecha(e.reloj.Ahora()) {
		t.Errorf("fecha = %s; quiero %s", a[1].fecha, db.Fecha(e.reloj.Ahora()))
	}
	if err := e.svc.QuitarCodigo(t.Context(), eanYerba); err != nil {
		t.Fatal(err)
	}
	if n := len(e.auditoriaPack()); n != 2 {
		t.Errorf("quitar un código sin precio auditó: %d filas; quiero 2", n)
	}
	if h := e.historial(y.ID); len(h) != 0 {
		t.Errorf("historial = %+v; quiero 0", h)
	}
}

// Decisión del Dueño (parte b), RN-21: mover un código con precio de pack
// deja dos PRECIO_PACK_CAMBIADO, en este orden: una del producto de origen
// (precio → null) y otra del de destino (null → precio nuevo). Mover uno sin
// precio no se audita.
func TestMoverCodigo_ConPrecio_Auditado(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba(eanYerba))
	o := e.crear(e.tostadas())
	e.agregar(y.ID, packYerba, pack(6, ptr(int64(2_500_000))))
	e.agregar(y.ID, eanYerba, uno())

	if _, err := e.svc.ModificarCodigo(t.Context(), packYerba, o.ID, pack(6, ptr(int64(2_500_000)))); err != nil {
		t.Fatalf("mover con el mismo precio: %v", err)
	}
	e.quierePack(1, packYerba, []packAud{{y.ID, "2500000", "NULL"}, {o.ID, "NULL", "2500000"}})

	if _, err := e.svc.ModificarCodigo(t.Context(), packYerba, y.ID, pack(6, ptr(int64(2_600_000)))); err != nil {
		t.Fatalf("mover y cambiar el precio: %v", err)
	}
	e.quierePack(3, packYerba, []packAud{{o.ID, "2500000", "NULL"}, {y.ID, "NULL", "2600000"}})

	if _, err := e.svc.ModificarCodigo(t.Context(), eanYerba, o.ID, uno()); err != nil {
		t.Fatal(err)
	}
	if n := len(e.auditoriaPack()); n != 5 {
		t.Errorf("mover un código sin precio auditó: %d filas; quiero 5", n)
	}
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial = %d filas; quiero 0", n)
	}
}

// Decisión del Dueño (parte b): no se agrega ni se mueve un código hacia un
// producto dado de baja (409 padre_inactivo); desde uno dado de baja sí se
// puede quitar (con auditoría si tiene precio) o mover.
func TestCodigo_ProductoDeBaja_Decision(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba(eanYerba))
	b := e.crear(e.tostadas())
	e.agregar(b.ID, "7790040000015", uno())
	e.agregar(b.ID, "17790040000012", pack(10, ptr(int64(1_500_000))))
	e.agregar(y.ID, eanYerba, uno())
	if err := e.svc.BajaProducto(t.Context(), b.ID); err != nil {
		t.Fatal(err)
	}

	_, err := e.svc.AgregarCodigo(t.Context(), b.ID, eanYerba2, uno())
	quiereCodigo(t, err, "padre_inactivo")
	if _, ok := e.codigoBarra(eanYerba2); ok {
		t.Error("se agregó un código a un producto dado de baja")
	}
	_, err = e.svc.ModificarCodigo(t.Context(), eanYerba, b.ID, uno())
	quiereCodigo(t, err, "padre_inactivo")
	if f, _ := e.codigoBarra(eanYerba); f.producto != y.ID {
		t.Errorf("se movió un código hacia un producto dado de baja: %+v", f)
	}

	// Desde el dado de baja: quitar (con precio, auditado) y mover.
	if err := e.svc.QuitarCodigo(t.Context(), "17790040000012"); err != nil {
		t.Errorf("quitar desde un producto dado de baja: %v; quiero nil", err)
	}
	e.quierePack(1, "17790040000012", []packAud{{b.ID, "1500000", "NULL"}})
	if _, err := e.svc.ModificarCodigo(t.Context(), "7790040000015", y.ID, uno()); err != nil {
		t.Errorf("mover desde un producto dado de baja: %v; quiero nil", err)
	}
}

// RF-34 criterio 12: un código se mueve a otro producto (también desde uno
// dado de baja); el destino tiene que existir y ser NORMAL.
func TestMoverCodigo_Criterio12(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba(eanYerba))
	o := e.crear(e.tostadas())
	j := e.crear(e.jamon())
	e.agregar(y.ID, eanYerba, uno())
	if err := e.svc.BajaProducto(t.Context(), y.ID); err != nil {
		t.Fatal(err)
	}

	_, err := e.svc.ModificarCodigo(t.Context(), eanYerba, j.ID, uno())
	quiereCodigo(t, err, "datos_invalidos") // criterio 13
	_, err = e.svc.ModificarCodigo(t.Context(), eanYerba, 99999, uno())
	quiereCodigo(t, err, "datos_invalidos") // como una categoría que no existe
	if f, _ := e.codigoBarra(eanYerba); f.producto != y.ID {
		t.Fatalf("un movimiento rechazado cambió el código: %+v", f)
	}

	e.reloj.Avanzar(time.Minute)
	m, err := e.svc.ModificarCodigo(t.Context(), eanYerba, o.ID, uno())
	if err != nil {
		t.Fatalf("mover: %v", err)
	}
	if m.ProductoID != o.ID || !m.UpdatedAt.Equal(e.reloj.Ahora()) || !m.CreatedAt.Equal(inicio) {
		t.Errorf("mover = %+v; quiero producto %d", m, o.ID)
	}
	if f, _ := e.codigoBarra(eanYerba); f.producto != o.ID {
		t.Errorf("código = %+v; quiero del producto %d", f, o.ID)
	}

	_, err = e.svc.ModificarCodigo(t.Context(), "7799999999994", o.ID, uno())
	quiereCodigo(t, err, "no_existe")
}

// ADR 0007: quitar un código es DELETE real y lo deja libre para otro
// producto; quitar uno que no está da no_existe.
func TestQuitarCodigo_RF34(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba(eanYerba))
	o := e.crear(e.tostadas())
	e.agregar(y.ID, eanYerba, uno())
	e.agregar(y.ID, eanYerba2, uno())

	if err := e.svc.QuitarCodigo(t.Context(), eanYerba); err != nil {
		t.Fatalf("QuitarCodigo: %v", err)
	}
	if _, ok := e.codigoBarra(eanYerba); ok {
		t.Error("el código sigue en la base; quiero DELETE real")
	}
	if _, ok := e.codigoBarra(eanYerba2); !ok {
		t.Error("se borró también el otro código del producto")
	}
	quiereCodigo(t, e.svc.QuitarCodigo(t.Context(), eanYerba), "no_existe")
	e.agregar(o.ID, eanYerba, uno())
}

// Criterio 12: dar de baja un producto no le quita los códigos; reactivarlo
// los conserva.
func TestBajaProducto_ConservaCodigos_Criterio12(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba(eanYerba))
	e.agregar(y.ID, eanYerba, uno())
	if err := e.svc.BajaProducto(t.Context(), y.ID); err != nil {
		t.Fatal(err)
	}
	if f, ok := e.codigoBarra(eanYerba); !ok || f.producto != y.ID {
		t.Errorf("después de la baja el código = %+v (está=%v)", f, ok)
	}
	if err := e.svc.ReactivarProducto(t.Context(), y.ID); err != nil {
		t.Fatal(err)
	}
	if f, ok := e.codigoBarra(eanYerba); !ok || f.producto != y.ID {
		t.Errorf("después de reactivar el código = %+v (está=%v)", f, ok)
	}
}

// Resolución 3: un NORMAL con códigos no pasa a otro tipo hasta quitarlos;
// el rechazo no toca nada. Con códigos sí se puede modificar sin cambiar el tipo.
func TestCambioDeTipo_ConCodigos_Resolucion3(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crear(e.yerba(eanYerba))
	e.agregar(p.ID, eanYerba, uno())

	d := datosDe(p)
	d.Nombre = "Yerba Playadito suave 1 kg"
	p, err := e.svc.ModificarProducto(t.Context(), p.ID, d)
	if err != nil {
		t.Fatalf("modificar sin cambiar el tipo: %v", err)
	}

	aPesable := datosDe(p)
	aPesable.Tipo = dominio.TipoPesable
	aPesable.PLU = ptr(int64(102))
	aPesable.PrecioVentaCentavos = nil
	aPesable.PrecioKgCentavos = centavos(900000)
	aLibre := datosDe(p)
	aLibre.Tipo = dominio.TipoPrecioLibre
	aLibre.Referencia = nil
	aLibre.CodigoGenerico = ptr("07")
	aLibre.MargenEstimadoPB = pb(3000)
	aLibre.PrecioVentaCentavos = nil
	for _, d := range []dominio.DatosProducto{aPesable, aLibre} {
		_, err := e.svc.ModificarProducto(t.Context(), p.ID, d)
		quiereCodigo(t, err, "datos_invalidos")
		if m := err.Error(); !strings.Contains(strings.ToLower(m), "código") {
			t.Errorf("mensaje %q; quiero que diga que primero se quiten los códigos", m)
		}
	}
	if l, _ := e.svc.Producto(t.Context(), p.ID); l.Tipo != dominio.TipoNormal || *l.PrecioVentaCentavos != 450000 {
		t.Errorf("un cambio de tipo rechazado tocó el producto: %+v", l)
	}
	if h := e.historial(p.ID); len(h) != 0 {
		t.Errorf("historial = %+v; quiero 0", h)
	}

	if err := e.svc.QuitarCodigo(t.Context(), eanYerba); err != nil {
		t.Fatal(err)
	}
	if m, err := e.svc.ModificarProducto(t.Context(), p.ID, aPesable); err != nil || m.Tipo != dominio.TipoPesable {
		t.Errorf("sin códigos, cambio a PESABLE = %+v, %v; quiero que ande", m.Tipo, err)
	}
}

// unidadesPack lee unidades_anterior y unidades_nueva del detalle de las
// auditorías PRECIO_PACK_CAMBIADO, en orden ("NULL" si no hay).
func (e *entorno) unidadesPack() [][2]string {
	e.t.Helper()
	filas, err := e.base.Lector().QueryContext(e.t.Context(), `SELECT
		json_extract(detalle_json, '$.unidades_anterior'), json_extract(detalle_json, '$.unidades_nueva'),
		json_type(detalle_json, '$.unidades_anterior'), json_type(detalle_json, '$.unidades_nueva')
		FROM log_auditoria WHERE accion = 'PRECIO_PACK_CAMBIADO' ORDER BY id`)
	if err != nil {
		e.t.Fatal(err)
	}
	defer filas.Close()
	var us [][2]string
	for filas.Next() {
		var a, n *int64
		var ta, tn *string
		if err := filas.Scan(&a, &n, &ta, &tn); err != nil {
			e.t.Fatal(err)
		}
		// La clave tiene que estar siempre, con null cuando no aplica.
		if ta == nil || tn == nil {
			e.t.Errorf("detalle sin unidades_anterior o unidades_nueva (tipos %v, %v)", ta, tn)
		}
		us = append(us, [2]string{val(a), val(n)})
	}
	return us
}

// RN-21 (revisión b): el detalle de PRECIO_PACK_CAMBIADO lleva
// unidades_anterior y unidades_nueva, null cuando no había o no queda código
// en ese producto. Cuándo se audita no cambia.
func TestPrecioPack_DetalleConUnidades_RN21(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba(eanYerba))
	o := e.crear(e.tostadas())
	e.agregar(y.ID, packYerba, pack(6, ptr(int64(2_500_000)))) // alta: null → 6
	if _, err := e.svc.ModificarCodigo(t.Context(), packYerba, y.ID, pack(12, ptr(int64(2_600_000)))); err != nil {
		t.Fatal(err) // cambio: 6 → 12
	}
	if _, err := e.svc.ModificarCodigo(t.Context(), packYerba, o.ID, pack(10, ptr(int64(2_600_000)))); err != nil {
		t.Fatal(err) // mover: origen 12 → null, destino null → 10
	}
	if err := e.svc.QuitarCodigo(t.Context(), packYerba); err != nil {
		t.Fatal(err) // quitar: 10 → null
	}
	quiero := [][2]string{{"NULL", "6"}, {"6", "12"}, {"12", "NULL"}, {"NULL", "10"}, {"10", "NULL"}}
	if got := e.unidadesPack(); !slices.Equal(got, quiero) {
		t.Errorf("unidades en el detalle = %v; quiero %v", got, quiero)
	}
}

// Decisión del orquestador (parte b), RN-21: cambiar el pack de un código que
// sigue en un producto dado de baja se permite, y el precio se audita.
func TestCodigo_CambiarPackEnProductoDeBaja(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba(eanYerba))
	e.agregar(y.ID, packYerba, pack(6, ptr(int64(2_500_000))))
	if err := e.svc.BajaProducto(t.Context(), y.ID); err != nil {
		t.Fatal(err)
	}
	m, err := e.svc.ModificarCodigo(t.Context(), packYerba, y.ID, pack(6, ptr(int64(2_600_000))))
	if err != nil {
		t.Fatalf("cambiar el pack en un producto dado de baja: %v; quiero nil", err)
	}
	if m.ProductoID != y.ID || m.PrecioPackCentavos == nil || *m.PrecioPackCentavos != 2_600_000 {
		t.Errorf("ModificarCodigo = %+v", m)
	}
	e.quierePack(1, packYerba, []packAud{{y.ID, "2500000", "2600000"}})
}

// Decisión delegada por el Dueño en el cierre, RN-21: sin precio de pack,
// cambiar las unidades no se audita.
func TestPrecioPack_UnidadesSinPrecio_NoAudita_RN21(t *testing.T) {
	e := nuevoEntorno(t, true)
	y := e.crear(e.yerba(eanYerba))
	e.agregar(y.ID, packYerba, pack(6, nil))
	if _, err := e.svc.ModificarCodigo(t.Context(), packYerba, y.ID, pack(12, nil)); err != nil {
		t.Fatal(err)
	}
	e.quierePack(0, packYerba, nil)
}
