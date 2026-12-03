// ABM de productos (7.2 PRODUCTO), historial de precios (RF-37, origen
// MANUAL por API e IMPORTACION por CambiarPrecios) y auditoría del cambio de
// precio o costo (RN-21: sin PIN, además del historial, misma transacción).
// Criterios 8, 11, 15 y 18 de 01-analisis.md; plan "Reglas del servicio";
// resoluciones 1 y 12. Precondiciones de HU-02 (PLU 101 Jamón cocido
// $12.000/kg) y HU-06 (historial). T-PC1-05 (a).
package servicio_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/sesion"
)

// RN-21: el catálogo de acciones del módulo incluye las de cambio de precio y costo.
func TestAcciones_RN21(t *testing.T) {
	hay := map[string]bool{}
	for _, a := range servicio.Acciones() {
		hay[a] = true
	}
	for _, a := range []string{"PRECIO_CAMBIADO", "COSTO_CAMBIADO"} {
		if !hay[a] {
			t.Errorf("Acciones() = %v; falta %s", servicio.Acciones(), a)
		}
	}
}

// Criterio 8: el alta no genera historial ni auditoría de precio y
// precio_actualizado_en = alta. Criterio 15: costo 0 = estimado; > 0 = real.
func TestAlta_SinHistorial_Criterio8(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crear(e.yerba("7790387000013"))
	if p.ID <= 0 || !p.Activo || p.DeletedAt != nil {
		t.Errorf("alta = %+v; quiero id, activo y sin baja", p)
	}
	if !p.PrecioActualizadoEn.Equal(inicio) || !p.CreatedAt.Equal(inicio) || !p.UpdatedAt.Equal(inicio) {
		t.Errorf("fechas del alta = %v / %v / %v; quiero %v", p.PrecioActualizadoEn, p.CreatedAt, p.UpdatedAt, inicio)
	}
	if p.CostoReal {
		t.Error("costo 0 quedó como real; quiero estimado (criterio 15)")
	}
	if p.PrecioVentaCentavos == nil || *p.PrecioVentaCentavos != 450000 || p.Nombre != "Yerba Playadito 1 kg" {
		t.Errorf("alta guardó %+v", p)
	}
	if h := e.historial(p.ID); len(h) != 0 {
		t.Errorf("el alta generó %d filas de historial; quiero 0", len(h))
	}
	if a := e.auditoria(p.ID); len(a) != 0 {
		t.Errorf("el alta generó %d auditorías de precio; quiero 0", len(a))
	}

	d := e.yerba("7790387000020")
	d.CostoCentavos = 300000
	if p2 := e.crear(d); !p2.CostoReal {
		t.Error("alta con costo $3.000 quedó estimado; quiero real (criterio 15)")
	}

	leido, err := e.svc.Producto(conCaja(t), p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if leido.ID != p.ID || leido.Nombre != p.Nombre || leido.Referencia == nil || *leido.Referencia != "7790387000013" {
		t.Errorf("Producto(%d) = %+v; quiero lo guardado", p.ID, leido)
	}
}

// RF-37 RN-21 HU-02 (precondición) HU-06: cambiar el precio/kg del Jamón
// cocido de $12.000 a $13.000 deja una fila de historial MANUAL y una
// auditoría PRECIO_CAMBIADO del Dueño en «Caja PC», sin PIN.
func TestCambioPrecioKg_HistorialYAuditoria_RF37(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crear(e.jamon())
	e.reloj.Avanzar(time.Minute)
	cambio := e.reloj.Ahora()

	d := datosDe(p)
	d.PrecioKgCentavos = centavos(1_300_000)
	m, err := e.svc.ModificarProducto(conCaja(t), p.ID, d)
	if err != nil {
		t.Fatalf("ModificarProducto: %v", err)
	}
	if *m.PrecioKgCentavos != 1_300_000 || !m.PrecioActualizadoEn.Equal(cambio) || !m.UpdatedAt.Equal(cambio) {
		t.Errorf("después del cambio: precio/kg %d, precio_actualizado_en %v, updated_at %v; quiero 1300000 y %v",
			*m.PrecioKgCentavos, m.PrecioActualizadoEn, m.UpdatedAt, cambio)
	}
	if !m.CreatedAt.Equal(inicio) {
		t.Errorf("created_at cambió a %v", m.CreatedAt)
	}

	h := e.historial(p.ID)
	if len(h) != 1 {
		t.Fatalf("historial = %+v; quiero 1 fila", h)
	}
	if h[0].campo != "PRECIO_KG" || val(h[0].anterior) != "1200000" || val(h[0].nuevo) != "1300000" ||
		h[0].origen != "MANUAL" || h[0].usuario != e.dueno || h[0].fecha != db.Fecha(cambio) {
		t.Errorf("historial = %+v; quiero PRECIO_KG 1200000→1300000 MANUAL del Dueño %d a las %s",
			h[0], e.dueno, db.Fecha(cambio))
	}

	a := e.auditoria(p.ID)
	if len(a) != 1 {
		t.Fatalf("auditoría = %+v; quiero 1 fila", a)
	}
	if a[0].accion != "PRECIO_CAMBIADO" || a[0].entidad != "producto" || a[0].entidadID == nil || *a[0].entidadID != p.ID ||
		a[0].usuario != e.dueno || a[0].dispositivo != e.caja || a[0].autorizado != nil || a[0].fecha != db.Fecha(cambio) {
		t.Errorf("auditoría = %+v; quiero PRECIO_CAMBIADO de producto %d, Dueño %d, Caja PC %d, sin autorizante",
			a[0], p.ID, e.dueno, e.caja)
	}

	hs, err := e.svc.Historial(conCaja(t), p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(hs) != 1 || hs[0].Campo != dominio.CampoPrecioKg || hs[0].Origen != dominio.OrigenManual ||
		hs[0].ValorAnteriorCentavos == nil || *hs[0].ValorAnteriorCentavos != 1_200_000 ||
		hs[0].ValorNuevoCentavos == nil || *hs[0].ValorNuevoCentavos != 1_300_000 ||
		hs[0].ProductoID != p.ID || hs[0].UsuarioID != e.dueno || !hs[0].FechaHora.Equal(cambio) {
		t.Errorf("Historial = %+v", hs)
	}
}

// RF-37 RN-21 criterio 15: el costo tiene historial y COSTO_CAMBIADO; no
// mueve precio_actualizado_en; un costo > 0 escrito a mano pasa a real.
func TestCambioCosto_RF37(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crear(e.jamon())
	e.reloj.Avanzar(time.Hour)

	d := datosDe(p)
	d.CostoCentavos = 800000
	m, err := e.svc.ModificarProducto(conCaja(t), p.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if !m.CostoReal || m.CostoCentavos != 800000 {
		t.Errorf("costo %d real=%v; quiero 800000 real", m.CostoCentavos, m.CostoReal)
	}
	if !m.PrecioActualizadoEn.Equal(inicio) {
		t.Errorf("precio_actualizado_en = %v; el costo no lo mueve (quiero %v)", m.PrecioActualizadoEn, inicio)
	}
	if !m.UpdatedAt.Equal(e.reloj.Ahora()) {
		t.Errorf("updated_at = %v; quiero %v", m.UpdatedAt, e.reloj.Ahora())
	}
	h := e.historial(p.ID)
	if len(h) != 1 || h[0].campo != "COSTO" || val(h[0].anterior) != "0" || val(h[0].nuevo) != "800000" {
		t.Errorf("historial = %+v; quiero COSTO 0→800000", h)
	}
	a := e.auditoria(p.ID)
	if len(a) != 1 || a[0].accion != "COSTO_CAMBIADO" {
		t.Errorf("auditoría = %+v; quiero una COSTO_CAMBIADO", a)
	}

	// Volver a 0 es volver a estimado (criterio 15).
	d = datosDe(m)
	d.CostoCentavos = 0
	m, err = e.svc.ModificarProducto(conCaja(t), p.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if m.CostoReal {
		t.Error("costo 0 quedó real; quiero estimado")
	}
}

// RF-37 RN-21: precio y costo en un mismo PUT son dos filas de historial y
// dos de auditoría, en la misma transacción.
func TestCambioPrecioYCosto_DosFilas(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crear(e.yerba("7790387000013"))
	d := datosDe(p)
	d.PrecioVentaCentavos = centavos(480000)
	d.CostoCentavos = 300000
	if _, err := e.svc.ModificarProducto(conCaja(t), p.ID, d); err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, h := range e.historial(p.ID) {
		got = append(got, fmt.Sprintf("%s %s→%s %s", h.campo, val(h.anterior), val(h.nuevo), h.origen))
	}
	quiero := []string{"PRECIO 450000→480000 MANUAL", "COSTO 0→300000 MANUAL"}
	if fmt.Sprint(got) != fmt.Sprint(quiero) {
		t.Errorf("historial = %v; quiero %v", got, quiero)
	}
	var acciones []string
	for _, a := range e.auditoria(p.ID) {
		acciones = append(acciones, a.accion)
	}
	if fmt.Sprint(acciones) != fmt.Sprint([]string{"PRECIO_CAMBIADO", "COSTO_CAMBIADO"}) {
		t.Errorf("auditoría = %v; quiero PRECIO_CAMBIADO y COSTO_CAMBIADO", acciones)
	}
}

// RF-37: si no cambia ningún precio no hay historial ni auditoría; el
// nombre se actualiza y precio_actualizado_en queda igual.
func TestSinCambioDePrecio_NoRegistra(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crear(e.yerba("7790387000013"))
	e.reloj.Avanzar(time.Minute)
	d := datosDe(p)
	d.Nombre = "Yerba Playadito suave 1 kg"
	m, err := e.svc.ModificarProducto(conCaja(t), p.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if m.Nombre != "Yerba Playadito suave 1 kg" || !m.PrecioActualizadoEn.Equal(inicio) || !m.UpdatedAt.Equal(e.reloj.Ahora()) {
		t.Errorf("modificado = %+v", m)
	}
	// El mismo PUT otra vez, sin cambios.
	if _, err := e.svc.ModificarProducto(conCaja(t), p.ID, datosDe(m)); err != nil {
		t.Fatal(err)
	}
	if h, a := e.historial(p.ID), e.auditoria(p.ID); len(h) != 0 || len(a) != 0 {
		t.Errorf("sin cambios de precio: historial %+v, auditoría %+v; quiero nada", h, a)
	}
}

// RN-21 "misma transacción": si la auditoría falla, no queda ni el precio
// nuevo ni el historial (auditoría armada sin las acciones del catálogo).
func TestCambioPrecio_Atomico_RN21(t *testing.T) {
	e := armar(t, duenoConPIN, nil)
	p := e.crear(e.yerba("7790387000013"))
	d := datosDe(p)
	d.PrecioVentaCentavos = centavos(480000)
	if _, err := e.svc.ModificarProducto(conCaja(t), p.ID, d); err == nil {
		t.Fatal("ModificarProducto sin poder auditar devolvió nil; quiero error")
	}
	leido, err := e.svc.Producto(conCaja(t), p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if *leido.PrecioVentaCentavos != 450000 || !leido.PrecioActualizadoEn.Equal(inicio) {
		t.Errorf("quedó el precio %d (%v); quiero 450000 sin tocar", *leido.PrecioVentaCentavos, leido.PrecioActualizadoEn)
	}
	if h := e.historial(p.ID); len(h) != 0 {
		t.Errorf("quedó historial sin auditoría: %+v", h)
	}
}

// Resolución 1: sin usuario Dueño los cambios que se auditan dan falta_dueno
// y no tocan nada; lo que no se audita (alta, nombre) anda.
func TestSinDueno_FaltaDueno_Resolucion1(t *testing.T) {
	e := nuevoEntorno(t, false)
	p := e.crear(e.yerba("7790387000013"))

	d := datosDe(p)
	d.PrecioVentaCentavos = centavos(480000)
	_, err := e.svc.ModificarProducto(conCaja(t), p.ID, d)
	quiereCodigo(t, err, "falta_dueno")

	d = datosDe(p)
	d.CostoCentavos = 1
	_, err = e.svc.ModificarProducto(conCaja(t), p.ID, d)
	quiereCodigo(t, err, "falta_dueno")

	_, err = e.svc.CambiarPrecios(conCaja(t), p.ID, dominio.PreciosACambiar{PrecioVentaCentavos: centavos(1)}, dominio.OrigenImportacion)
	quiereCodigo(t, err, "falta_dueno")

	leido, _ := e.svc.Producto(conCaja(t), p.ID)
	if *leido.PrecioVentaCentavos != 450000 || leido.CostoCentavos != 0 {
		t.Errorf("sin Dueño cambió el producto: %+v", leido)
	}
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial con %d filas sin Dueño", n)
	}

	d = datosDe(p)
	d.Nombre = "Yerba suave"
	if _, err := e.svc.ModificarProducto(conCaja(t), p.ID, d); err != nil {
		t.Errorf("cambio de nombre sin Dueño: %v; quiero nil (no se audita)", err)
	}
}

// Resolución 1 y revisión (a) hallazgo 1: el primer arranque real deja al
// Dueño sin PIN (pin_hash NULL). Así tampoco se cambian precios ni costos.
func TestDuenoSinPIN_FaltaDueno_Resolucion1(t *testing.T) {
	e := armar(t, duenoSinPIN, servicio.Acciones())
	p := e.crear(e.yerba("7790387000013"))

	d := datosDe(p)
	d.PrecioVentaCentavos = centavos(480000)
	_, err := e.svc.ModificarProducto(conCaja(t), p.ID, d)
	quiereCodigo(t, err, "falta_dueno")

	d = datosDe(p)
	d.CostoCentavos = 1
	_, err = e.svc.ModificarProducto(conCaja(t), p.ID, d)
	quiereCodigo(t, err, "falta_dueno")

	_, err = e.svc.CambiarPrecios(conCaja(t), p.ID,
		dominio.PreciosACambiar{PrecioVentaCentavos: centavos(1)}, dominio.OrigenImportacion)
	quiereCodigo(t, err, "falta_dueno")

	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial con %d filas con el Dueño sin PIN", n)
	}
	leido, _ := e.svc.Producto(conCaja(t), p.ID)
	if *leido.PrecioVentaCentavos != 450000 || leido.CostoCentavos != 0 {
		t.Errorf("con el Dueño sin PIN cambió el producto: %+v", leido)
	}
	// Lo que no se audita sigue andando.
	d = datosDe(p)
	d.Nombre = "Yerba suave"
	if _, err := e.svc.ModificarProducto(conCaja(t), p.ID, d); err != nil {
		t.Errorf("cambio de nombre con el Dueño sin PIN: %v; quiero nil", err)
	}
}

// Revisión (a) hallazgo 2 (RF-37, contrato en ADR 0007): en CambiarPrecios
// un importe no enviado (nil) no se modifica; el costo no pasa a 0.
func TestCambiarPrecios_NoEnviadoNoCambia(t *testing.T) {
	e := nuevoEntorno(t, true)
	d := e.yerba("7790387000013")
	d.CostoCentavos = 300000
	p := e.crear(d)

	m, err := e.svc.CambiarPrecios(conCaja(t), p.ID,
		dominio.PreciosACambiar{PrecioVentaCentavos: centavos(480000)}, dominio.OrigenImportacion)
	if err != nil {
		t.Fatal(err)
	}
	if m.CostoCentavos != 300000 || !m.CostoReal || *m.PrecioVentaCentavos != 480000 {
		t.Errorf("después de cambiar solo el precio: costo %d real=%v precio %v; quiero costo 300000 real y precio 480000",
			m.CostoCentavos, m.CostoReal, m.PrecioVentaCentavos)
	}
	var got []string
	for _, h := range e.historial(p.ID) {
		got = append(got, fmt.Sprintf("%s %s→%s", h.campo, val(h.anterior), val(h.nuevo)))
	}
	if quiero := []string{"PRECIO 450000→480000"}; fmt.Sprint(got) != fmt.Sprint(quiero) {
		t.Errorf("historial = %v; quiero %v", got, quiero)
	}

	// Solo el costo: el precio queda.
	m, err = e.svc.CambiarPrecios(conCaja(t), p.ID,
		dominio.PreciosACambiar{CostoCentavos: centavos(320000)}, dominio.OrigenCompra)
	if err != nil {
		t.Fatal(err)
	}
	if m.CostoCentavos != 320000 || *m.PrecioVentaCentavos != 480000 {
		t.Errorf("después de cambiar solo el costo: %+v", m)
	}

	// Nada enviado: no cambia nada (ni updated_at) ni deja historial.
	e.reloj.Avanzar(time.Minute)
	igual, err := e.svc.CambiarPrecios(conCaja(t), p.ID, dominio.PreciosACambiar{}, dominio.OrigenImportacion)
	if err != nil {
		t.Errorf("CambiarPrecios vacío: %v; quiero nil", err)
	}
	if !igual.UpdatedAt.Equal(m.UpdatedAt) {
		t.Errorf("updated_at = %v; quiero %v", igual.UpdatedAt, m.UpdatedAt)
	}
	if n := len(e.historial(p.ID)); n != 2 {
		t.Errorf("historial con %d filas; quiero 2", n)
	}
}

// Criterio 18 y plan "Riesgos": NORMAL → PESABLE deja el precio por unidad
// en NULL, con historial de los dos campos.
func TestCambioDeTipo_Criterio18(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crear(e.yerba("7790387000013"))
	e.reloj.Avanzar(time.Minute)
	d := datosDe(p)
	d.Tipo = dominio.TipoPesable
	d.PLU = ptr(int64(102))
	d.PrecioVentaCentavos = nil
	d.PrecioKgCentavos = centavos(900000)
	m, err := e.svc.ModificarProducto(conCaja(t), p.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if m.Tipo != dominio.TipoPesable || m.PrecioVentaCentavos != nil || m.PLU == nil || *m.PLU != 102 ||
		!m.PrecioActualizadoEn.Equal(e.reloj.Ahora()) {
		t.Errorf("después del cambio de tipo: %+v", m)
	}
	var got []string
	for _, h := range e.historial(p.ID) {
		got = append(got, fmt.Sprintf("%s %s→%s", h.campo, val(h.anterior), val(h.nuevo)))
	}
	if quiero := []string{"PRECIO 450000→NULL", "PRECIO_KG NULL→900000"}; fmt.Sprint(got) != fmt.Sprint(quiero) {
		t.Errorf("historial = %v; quiero %v", got, quiero)
	}
	if a := e.auditoria(p.ID); len(a) != 2 || a[0].accion != "PRECIO_CAMBIADO" || a[1].accion != "PRECIO_CAMBIADO" {
		t.Errorf("auditoría = %+v; quiero dos PRECIO_CAMBIADO", a)
	}

	// Un cambio de tipo inválido no toca nada.
	d = datosDe(m)
	d.Tipo = dominio.TipoNormal // sin precio por unidad
	_, err = e.svc.ModificarProducto(conCaja(t), p.ID, d)
	quiereCodigo(t, err, "datos_invalidos")
}

// RF-37: los demás orígenes entran por CambiarPrecios (los usa el importador,
// T-PC1-06). Por HTTP el origen es siempre MANUAL.
func TestCambiarPrecios_OrigenImportacion_RF37(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crear(e.yerba("7790387000013"))
	m, err := e.svc.CambiarPrecios(conCaja(t), p.ID,
		dominio.PreciosACambiar{CostoCentavos: centavos(310000), PrecioVentaCentavos: centavos(470000)}, dominio.OrigenImportacion)
	if err != nil {
		t.Fatal(err)
	}
	if *m.PrecioVentaCentavos != 470000 || m.CostoCentavos != 310000 {
		t.Errorf("CambiarPrecios guardó %+v", m)
	}
	var got []string
	for _, h := range e.historial(p.ID) {
		got = append(got, h.campo+" "+h.origen)
	}
	if quiero := []string{"PRECIO IMPORTACION", "COSTO IMPORTACION"}; fmt.Sprint(got) != fmt.Sprint(quiero) {
		t.Errorf("historial = %v; quiero %v", got, quiero)
	}
	if a := e.auditoria(p.ID); len(a) != 2 {
		t.Errorf("auditoría = %+v; quiero 2 filas", a)
	}

	_, err = e.svc.CambiarPrecios(conCaja(t), p.ID, dominio.PreciosACambiar{PrecioVentaCentavos: centavos(1)}, "OTRO")
	quiereCodigo(t, err, "datos_invalidos")
	// Los precios se validan contra el tipo: un NORMAL no tiene precio/kg.
	_, err = e.svc.CambiarPrecios(conCaja(t), p.ID,
		dominio.PreciosACambiar{PrecioVentaCentavos: centavos(1), PrecioKgCentavos: centavos(1)}, dominio.OrigenImportacion)
	quiereCodigo(t, err, "datos_invalidos")
	_, err = e.svc.CambiarPrecios(conCaja(t), 99999, dominio.PreciosACambiar{PrecioVentaCentavos: centavos(1)}, dominio.OrigenImportacion)
	quiereCodigo(t, err, "no_existe")
}

// 7.2 criterio 11 Acepta: referencia, genérico y PLU no se repiten entre
// activos; contra un dado de baja sí se puede; al reactivar se vuelve a
// revisar (409 y queda de baja).
func TestUnicidad_EntreActivos(t *testing.T) {
	e := nuevoEntorno(t, true)
	a := e.crear(e.yerba("7790387000013"))

	otra := e.yerba("7790387000013")
	otra.Nombre = "Yerba Taragüi 1 kg"
	_, err := e.svc.CrearProducto(conCaja(t), otra)
	quiereCodigo(t, err, "referencia_repetida")

	j := e.crear(e.jamon())
	crudo := e.jamon()
	crudo.Nombre = "Jamón crudo"
	_, err = e.svc.CrearProducto(conCaja(t), crudo)
	quiereCodigo(t, err, "plu_repetido")

	pan := dominio.DatosProducto{Nombre: "Pan casero", CategoriaID: e.categoria("Panadería", "Panadería"),
		Tipo: dominio.TipoPrecioLibre, CodigoGenerico: ptr("02"), MargenEstimadoPB: pb(3000)}
	_, err = e.svc.CrearProducto(conCaja(t), pan)
	quiereCodigo(t, err, "codigo_generico_repetido")

	// Modificar hacia un valor ocupado también choca.
	b := e.crear(e.yerba("7790387000099"))
	d := datosDe(b)
	d.Referencia = ptr("7790387000013")
	_, err = e.svc.ModificarProducto(conCaja(t), b.ID, d)
	quiereCodigo(t, err, "referencia_repetida")
	// Modificarse a sí mismo con su propia referencia no choca.
	if _, err := e.svc.ModificarProducto(conCaja(t), a.ID, datosDe(a)); err != nil {
		t.Errorf("PUT sin cambios sobre sí mismo: %v", err)
	}

	// Baja de A: la referencia queda libre.
	e.reloj.Avanzar(time.Minute)
	if err := e.svc.BajaProducto(conCaja(t), a.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CrearProducto(conCaja(t), otra); err != nil {
		t.Errorf("con A dado de baja: %v; quiero nil", err)
	}
	err = e.svc.ReactivarProducto(conCaja(t), a.ID)
	quiereCodigo(t, err, "referencia_repetida")
	if leido, _ := e.svc.Producto(conCaja(t), a.ID); leido.Activo {
		t.Error("A quedó activo después de un reactivar rechazado")
	}

	// Lo mismo con el PLU.
	if err := e.svc.BajaProducto(conCaja(t), j.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.svc.CrearProducto(conCaja(t), crudo); err != nil {
		t.Errorf("PLU 101 con el Jamón cocido de baja: %v", err)
	}
	quiereCodigo(t, e.svc.ReactivarProducto(conCaja(t), j.ID), "plu_repetido")

	// Ninguna fila de historial por todo esto.
	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial con %d filas; quiero 0", n)
	}
}

// Criterio 11: baja = activo 0 + deleted_at; reactivar las limpia. Los
// productos de baja se leen por id pero no salen en la lista por defecto.
func TestBajaYReactivar_Producto(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crear(e.yerba("7790387000013"))
	e.reloj.Avanzar(time.Minute)
	baja := e.reloj.Ahora()
	if err := e.svc.BajaProducto(conCaja(t), p.ID); err != nil {
		t.Fatal(err)
	}
	b, err := e.svc.Producto(conCaja(t), p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if b.Activo || b.DeletedAt == nil || !b.DeletedAt.Equal(baja) || !b.UpdatedAt.Equal(baja) {
		t.Errorf("después de la baja: activo=%v deleted_at=%v updated_at=%v; quiero false y %v", b.Activo, b.DeletedAt, b.UpdatedAt, baja)
	}
	lista, err := e.svc.Productos(conCaja(t), servicio.FiltroProductos{})
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range lista {
		if x.ID == p.ID {
			t.Error("la lista por defecto incluye un producto de baja")
		}
	}
	lista, _ = e.svc.Productos(conCaja(t), servicio.FiltroProductos{IncluirBajas: true})
	vio := false
	for _, x := range lista {
		vio = vio || x.ID == p.ID
	}
	if !vio {
		t.Error("con IncluirBajas no aparece el producto de baja")
	}

	e.reloj.Avanzar(time.Minute)
	if err := e.svc.ReactivarProducto(conCaja(t), p.ID); err != nil {
		t.Fatal(err)
	}
	r, _ := e.svc.Producto(conCaja(t), p.ID)
	if !r.Activo || r.DeletedAt != nil {
		t.Errorf("después de reactivar: %+v", r)
	}
	if n := e.contar("SELECT count(*) FROM producto WHERE id = ?", p.ID); n != 1 {
		t.Error("la baja borró la fila")
	}
}

// Plan "Reglas del servicio": reactivar exige el padre (categoría) activo.
func TestReactivarProducto_PadreInactivo(t *testing.T) {
	e := nuevoEntorno(t, true)
	cat, err := e.svc.CrearCategoria(conCaja(t), dominio.DatosCategoria{
		RubroID: e.rubro("Almacén"), Nombre: "Bebidas", MargenObjetivoPB: 3000})
	if err != nil {
		t.Fatal(err)
	}
	d := e.yerba("7790895000997")
	d.Nombre = "Agua mineral 2 l"
	d.CategoriaID = cat.ID
	p := e.crear(d)
	if err := e.svc.BajaProducto(conCaja(t), p.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.BajaCategoria(conCaja(t), cat.ID); err != nil {
		t.Fatalf("baja de categoría sin productos activos: %v", err)
	}
	quiereCodigo(t, e.svc.ReactivarProducto(conCaja(t), p.ID), "padre_inactivo")
}

// 404 y validaciones que llegan al servicio.
func TestProducto_NoExisteYDatosInvalidos(t *testing.T) {
	e := nuevoEntorno(t, true)
	_, err := e.svc.Producto(conCaja(t), 99999)
	quiereCodigo(t, err, "no_existe")
	_, err = e.svc.ModificarProducto(conCaja(t), 99999, e.yerba("7790387000013"))
	quiereCodigo(t, err, "no_existe")
	quiereCodigo(t, e.svc.BajaProducto(conCaja(t), 99999), "no_existe")
	quiereCodigo(t, e.svc.ReactivarProducto(conCaja(t), 99999), "no_existe")
	_, err = e.svc.Historial(conCaja(t), 99999)
	quiereCodigo(t, err, "no_existe")

	// RN-20: referencia en un rango reservado.
	_, err = e.svc.CrearProducto(conCaja(t), e.yerba("05"))
	quiereCodigo(t, err, "datos_invalidos")
	_, err = e.svc.CrearProducto(conCaja(t), e.yerba("250"))
	quiereCodigo(t, err, "datos_invalidos")

	// Un PUT inválido no toca nada.
	p := e.crear(e.yerba("7790387000013"))
	d := datosDe(p)
	d.PrecioVentaCentavos = nil
	_, err = e.svc.ModificarProducto(conCaja(t), p.ID, d)
	quiereCodigo(t, err, "datos_invalidos")
	if leido, _ := e.svc.Producto(conCaja(t), p.ID); leido.PrecioVentaCentavos == nil || *leido.PrecioVentaCentavos != 450000 {
		t.Errorf("un PUT inválido cambió el producto: %+v", leido)
	}

	// Categoría inexistente: se rechaza.
	d = e.yerba("7790387000020")
	d.CategoriaID = 99999
	if _, err := e.svc.CrearProducto(conCaja(t), d); err == nil {
		t.Error("alta con categoría inexistente aceptada")
	}
	if n := e.contar("SELECT count(*) FROM producto WHERE activo = 1"); n != 7 {
		t.Errorf("hay %d productos activos; quiero los 6 genéricos + 1", n)
	}
}

// RN-21, criterio 21 de T-PC1-05 reemplazado por T-PC1-08 (a): el
// dispositivo de la auditoría sale de la sesión (sesion.DispositivoDe), no
// de «Caja PC» fijo. Con un segundo dispositivo sembrado, el cambio de
// precio se audita con ese dispositivo. Sin dispositivo en el contexto:
// error interno y nada escrito (no hay vuelta a «Caja PC»).
func TestActor_DispositivoDeLaSesion(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crear(e.jamon())
	ahora := db.Fecha(e.reloj.Ahora())
	r, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO dispositivo (nombre, tipo, activo, created_at, updated_at)
		VALUES ('Caja 2', 'CAJA', 1, ?, ?)`, ahora, ahora)
	if err != nil {
		t.Fatal(err)
	}
	otra, err := r.LastInsertId()
	if err != nil || otra == e.caja {
		t.Fatalf("segundo dispositivo = %d, %v", otra, err)
	}
	ctxOtra := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: otra, Nombre: "Caja 2", Tipo: "CAJA"})

	e.reloj.Avanzar(time.Minute)
	d := datosDe(p)
	d.PrecioKgCentavos = centavos(1_300_000)
	if _, err := e.svc.ModificarProducto(ctxOtra, p.ID, d); err != nil {
		t.Fatalf("ModificarProducto desde «Caja 2»: %v", err)
	}
	a := e.auditoria(p.ID)
	if len(a) != 1 || a[0].dispositivo != otra || a[0].usuario != e.dueno {
		t.Fatalf("auditoría = %+v; quiero 1 fila del Dueño con dispositivo_id %d («Caja 2», de la sesión)", a, otra)
	}

	// Sin dispositivo en el contexto: error (interno, no de dominio) y nada escrito.
	e.reloj.Avanzar(time.Minute)
	d.PrecioKgCentavos = centavos(1_400_000)
	_, err = e.svc.ModificarProducto(t.Context(), p.ID, d)
	if err == nil {
		t.Fatal("ModificarProducto sin dispositivo en el contexto = nil; quiero error interno")
	}
	// Un *dominio.Error se respondería como 4xx con mensaje al cajero; esto
	// es un error de programación (pedido sin sesión que pasó Exigir): 500.
	if de, ok := errors.AsType[*dominio.Error](err); ok {
		t.Errorf("sin dispositivo = %v (código %s); quiero un error interno, no de dominio", err, de.Codigo)
	}
	pp, err := e.svc.Producto(conCaja(t), p.ID)
	if err != nil {
		t.Fatal(err)
	}
	if *pp.PrecioKgCentavos != 1_300_000 {
		t.Errorf("precio/kg = %d; quiero 1300000 (sin cambios)", *pp.PrecioKgCentavos)
	}
	if h := e.historial(p.ID); len(h) != 1 {
		t.Errorf("historial = %d filas; quiero 1 (nada nuevo)", len(h))
	}
	if a := e.auditoria(p.ID); len(a) != 1 {
		t.Errorf("auditoría = %d filas; quiero 1 (nada nuevo)", len(a))
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE dispositivo_id = ?", e.caja); n != 0 {
		t.Errorf("filas de auditoría con «Caja PC» = %d; quiero 0 (no hay vuelta a «Caja PC» fijo)", n)
	}
}

// RF-28, RF-59, RF-63, RN-17, RN-20, HU-02: consultas de caja por PLU e ID,
// listado del panel (solo PRECIO_LIBRE y PESABLE activos con padre activo) y
// lectura por IDs para Más usados conservando dados de baja con Activo=false.
func TestCatalogo_PanelYConsultasPLU_RF63(t *testing.T) {
	e := nuevoEntorno(t, true)
	ctx := conCaja(t)

	catRot, err := e.svc.CrearCategoria(ctx, dominio.DatosCategoria{
		RubroID: e.rubro("Almacén"), Nombre: "Rotisería", MargenObjetivoPB: 3000,
	})
	if err != nil {
		t.Fatal(err)
	}
	catTemp, err := e.svc.CrearCategoria(ctx, dominio.DatosCategoria{
		RubroID: e.rubro("Almacén"), Nombre: "Temporada", MargenObjetivoPB: 3000,
	})
	if err != nil {
		t.Fatal(err)
	}

	dJamon := e.jamon()
	dJamon.CostoCentavos = 750_000
	jamon := e.crear(dJamon)

	queso := e.crear(dominio.DatosProducto{
		Nombre:           "Queso cremoso",
		CategoriaID:      catTemp.ID,
		Tipo:             dominio.TipoPesable,
		PLU:              ptr(int64(102)),
		PrecioKgCentavos: centavos(950_000),
	})
	hielo := e.crear(dominio.DatosProducto{
		Nombre:              "Hielo 2 kg",
		CategoriaID:         e.categoria("Almacén", "General"),
		Tipo:                dominio.TipoNormal,
		PrecioVentaCentavos: centavos(100_000),
	})
	coca := e.crear(dominio.DatosProducto{
		Referencia:          ptr("7790895000997"),
		Nombre:              "Coca-Cola 2.25L",
		CategoriaID:         e.categoria("Almacén", "General"),
		Tipo:                dominio.TipoNormal,
		CostoCentavos:       95_000,
		PrecioVentaCentavos: centavos(150_000),
	})
	g07 := e.crear(dominio.DatosProducto{
		Nombre:           "Rotisería",
		CategoriaID:      catRot.ID,
		Tipo:             dominio.TipoPrecioLibre,
		CodigoGenerico:   ptr("07"),
		MargenEstimadoPB: pb(3000),
	})

	// Bajas lógicas: queso (+ su categoría Temporada) y hielo.
	if err := e.svc.BajaProducto(ctx, queso.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.BajaCategoria(ctx, catTemp.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.BajaProducto(ctx, hielo.ID); err != nil {
		t.Fatal(err)
	}

	t.Run("BuscarActivoPorPLU", func(t *testing.T) {
		pv, ok, err := e.svc.BuscarActivoPorPLU(ctx, nil, 101)
		if err != nil || !ok {
			t.Fatalf("PLU 101 = ok=%v err=%v; quiero true, nil", ok, err)
		}
		if pv.Producto.ID != jamon.ID || pv.RubroID != e.rubro("Fiambrería") ||
			pv.RubroNombre != "Fiambrería" || pv.CategoriaNombre != "Fiambrería" ||
			pv.Producto.PrecioKgCentavos == nil || *pv.Producto.PrecioKgCentavos != 1_200_000 ||
			pv.Producto.CostoCentavos != 750_000 || !pv.Producto.CostoReal {
			t.Errorf("PLU 101 = %+v", pv)
		}
		if _, ok, err := e.svc.BuscarActivoPorPLU(ctx, nil, 102); err != nil || ok {
			t.Errorf("PLU 102 de baja = ok=%v err=%v; quiero false, nil", ok, err)
		}
		if _, ok, err := e.svc.BuscarActivoPorPLU(ctx, nil, 199); err != nil || ok {
			t.Errorf("PLU 199 inexistente = ok=%v err=%v; quiero false, nil", ok, err)
		}
	})

	t.Run("BuscarActivoPorID dentro de EnLectura", func(t *testing.T) {
		err := e.base.EnLectura(ctx, func(q db.Ejecutor) error {
			pv, ok, err := e.svc.BuscarActivoPorID(ctx, q, jamon.ID)
			if err != nil || !ok {
				t.Fatalf("BuscarActivoPorID(jamon) = ok=%v err=%v", ok, err)
			}
			if pv.RubroNombre != "Fiambrería" || pv.CategoriaNombre != "Fiambrería" {
				t.Errorf("jamon = %+v", pv)
			}

			pvCoca, ok, err := e.svc.BuscarActivoPorID(ctx, q, coca.ID)
			if err != nil || !ok {
				t.Fatalf("BuscarActivoPorID(coca) = ok=%v err=%v", ok, err)
			}
			if pvCoca.RubroNombre != "Almacén" || pvCoca.CategoriaNombre != "General" || pvCoca.Producto.Tipo != dominio.TipoNormal {
				t.Errorf("coca = %+v", pvCoca)
			}

			if _, ok, err := e.svc.BuscarActivoPorID(ctx, q, queso.ID); err != nil || ok {
				t.Errorf("queso de baja = ok=%v err=%v; quiero false", ok, err)
			}
			if _, ok, err := e.svc.BuscarActivoPorID(ctx, q, 999999); err != nil || ok {
				t.Errorf("id inexistente = ok=%v err=%v; quiero false", ok, err)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})

	t.Run("ListarProductosPanel solo PRECIO_LIBRE y PESABLE activos", func(t *testing.T) {
		lista, err := e.svc.ListarProductosPanel(ctx, nil)
		if err != nil {
			t.Fatalf("ListarProductosPanel: %v", err)
		}
		porID := map[int64]servicio.ProductoPanel{}
		for _, p := range lista {
			porID[p.ProductoID] = p
			if !p.Activo {
				t.Errorf("ListarProductosPanel devolvió inactivo: %+v", p)
			}
			if p.Tipo != dominio.TipoPrecioLibre && p.Tipo != dominio.TipoPesable {
				t.Errorf("ListarProductosPanel incluyó tipo %s: %+v", p.Tipo, p)
			}
		}
		if _, ok := porID[coca.ID]; ok {
			t.Error("ListarProductosPanel no debe incluir productos NORMAL")
		}
		if _, ok := porID[queso.ID]; ok {
			t.Error("ListarProductosPanel no debe incluir PESABLE de baja")
		}
		if _, ok := porID[hielo.ID]; ok {
			t.Error("ListarProductosPanel no debe incluir NORMAL de baja")
		}
		pJamon, ok := porID[jamon.ID]
		if !ok {
			t.Fatalf("falta Jamón cocido (%d) en ListarProductosPanel", jamon.ID)
		}
		if pJamon.Nombre != "Jamón cocido" || pJamon.Tipo != dominio.TipoPesable ||
			pJamon.PLU == nil || *pJamon.PLU != 101 || pJamon.CodigoGenerico != nil ||
			pJamon.PrecioKgCentavos == nil || *pJamon.PrecioKgCentavos != 1_200_000 ||
			pJamon.PrecioVentaCentavos != nil ||
			pJamon.CategoriaNombre != "Fiambrería" || pJamon.RubroNombre != "Fiambrería" {
			t.Errorf("ProductoPanel jamon = %+v", pJamon)
		}
		p07, ok := porID[g07.ID]
		if !ok || p07.CodigoGenerico == nil || *p07.CodigoGenerico != "07" ||
			p07.CategoriaNombre != "Rotisería" || p07.RubroNombre != "Almacén" {
			t.Errorf("ProductoPanel g07 = %+v (ok=%v)", p07, ok)
		}
	})

	t.Run("LeerProductosPanelPorIDs conserva inactivos para Más usados", func(t *testing.T) {
		vac, err := e.svc.LeerProductosPanelPorIDs(ctx, nil, nil)
		if err != nil || len(vac) != 0 {
			t.Fatalf("slice vacío = %+v, %v; quiero vacío, nil", vac, err)
		}

		panID := e.generico("02")
		leidos, err := e.svc.LeerProductosPanelPorIDs(ctx, nil, []int64{jamon.ID, queso.ID, hielo.ID, coca.ID, panID})
		if err != nil {
			t.Fatalf("LeerProductosPanelPorIDs: %v", err)
		}
		porID := map[int64]servicio.ProductoPanel{}
		for _, p := range leidos {
			porID[p.ProductoID] = p
		}
		if len(porID) != 5 {
			t.Fatalf("len = %d; quiero 5 (%+v)", len(porID), leidos)
		}
		if p, ok := porID[queso.ID]; !ok || p.Activo || p.CategoriaNombre != "Temporada" {
			t.Errorf("queso de baja = %+v (ok=%v); quiero Activo=false", p, ok)
		}
		if p, ok := porID[hielo.ID]; !ok || p.Activo || p.PrecioVentaCentavos == nil || *p.PrecioVentaCentavos != 100_000 {
			t.Errorf("hielo de baja = %+v (ok=%v); quiero Activo=false y precio 100000", p, ok)
		}
		if p, ok := porID[coca.ID]; !ok || !p.Activo || p.Tipo != dominio.TipoNormal || p.PrecioVentaCentavos == nil || *p.PrecioVentaCentavos != 150_000 {
			t.Errorf("coca activo = %+v (ok=%v)", p, ok)
		}
		if p, ok := porID[panID]; !ok || !p.Activo || p.Tipo != dominio.TipoPrecioLibre || p.CodigoGenerico == nil || *p.CodigoGenerico != "02" || p.RubroNombre != "Panadería" {
			t.Errorf("pan 02 = %+v (ok=%v)", p, ok)
		}
	})
}
