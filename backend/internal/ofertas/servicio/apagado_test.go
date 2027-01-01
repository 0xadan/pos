// T-NUE-157 (tanda 2), RN-25 CP-150: el apagado en el servicio: red de seguridad al leer, revisión al arrancar, prender
// al guardar, grupo, costo estimado, forzada y avisos de cartel. SQLite temporal, reloj falso, impresora falsa.
package servicio_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/ofertas/dominio"
	"pos/backend/internal/ofertas/servicio"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/sesion"
)

// costo cambia el costo por debajo de catálogo, como una base anterior a la actualización: nadie avisa a ofertas.
func (e *entorno) costo(producto, centavos int64) {
	e.t.Helper()
	if _, err := e.base.Escritor().ExecContext(e.t.Context(),
		"UPDATE producto SET costo_centavos = ?, costo_real = 1 WHERE id = ?", centavos, producto); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entorno) revisar() {
	e.t.Helper()
	if err := e.svc.RevisarTodas(e.ctx); err != nil {
		e.t.Fatalf("RevisarTodas: %v", err)
	}
}

func (e *entorno) leer(id int64) servicio.Oferta {
	e.t.Helper()
	o, err := e.svc.Oferta(e.ctx, id)
	if err != nil {
		e.t.Fatal(err)
	}
	return o
}

func (e *entorno) enCaja() map[int64]bool {
	e.t.Helper()
	os, err := e.svc.VigentesParaCaja(e.ctx, nil)
	if err != nil {
		e.t.Fatal(err)
	}
	ids := map[int64]bool{}
	for _, o := range os {
		ids[o.ID] = true
	}
	return ids
}

func (e *entorno) enCopia() map[int64]bool {
	e.t.Helper()
	gs, err := e.svc.ParaCopia(e.ctx)
	if err != nil {
		e.t.Fatal(err)
	}
	ids := map[int64]bool{}
	for _, g := range gs {
		ids[g.ID] = true
	}
	return ids
}

// yogurA1500: oferta de precio del yogur (costo $1.100).
func (e *entorno) yogurA1500() servicio.PedidoOferta {
	return e.precioUno("Yogur a $1.500", e.yogur, 150_000, inicio.Add(-time.Hour), inicio.Add(48*time.Hour))
}

// sinPIN es la Caja PC con el Dueño operando pero sin haber verificado su PIN.
func (e *entorno) sinPIN() context.Context {
	caja := sesion.Dispositivo{ID: 1, Nombre: "Caja PC", Tipo: "CAJA"}
	return sesion.ConDispositivo(operador.Con(e.t.Context(), operador.Operador{UsuarioID: e.dueno, Rol: "DUENO", DispositivoID: 1}), caja)
}

// RN-25 RF-16 RF-84: sin la fila guardada igual no se cobra, no sale en la copia del celular ni se imprime el cartel.
func TestBajoCosto_RedDeSeguridad(t *testing.T) {
	e := nuevoEntorno(t)
	e.conCarteles()
	o := e.crear(e.yogurA1500())
	version := e.version(o.ID)
	if !e.enCaja()[o.ID] || !e.enCopia()[o.ID] {
		t.Fatal("antes del aumento tiene que estar en caja y en la copia")
	}
	e.costo(e.yogur, 160_000)
	if e.enCaja()[o.ID] {
		t.Error("la caja la sigue aplicando bajo el costo")
	}
	if e.enCopia()[o.ID] {
		t.Error("sale en la copia del celular")
	}
	if g, ok, err := e.svc.ParaCaja(e.ctx, nil, o.ID); err != nil || !ok || g.Vigente {
		t.Errorf("ParaCaja = vigente %v, %v, %v; quiero encontrada y sin regir", g.Vigente, ok, err)
	}
	_, err := e.encolar(pngCartel(t, 30, 0), 1, o.ID, version)
	quiere(t, err, "oferta_no_imprimible", "")
}

func TestBajoCosto_NoMarcaElAvisoDeCaja(t *testing.T) {
	e := nuevoEntorno(t)
	o := e.crear(e.cruzada(40_000))
	e.venderConOferta(o.ID)
	var venta int64
	if err := e.base.Lector().QueryRowContext(t.Context(), "SELECT max(id) FROM venta").Scan(&venta); err != nil {
		t.Fatal(err)
	}
	e.costo(e.pan, 150_000) // conjunto $2.700 contra $2.320
	if _, err := e.svc.MarcarAviso(e.ctx, venta, o.ID, false); err == nil {
		t.Error("marcó el aviso de una venta cruzada apagada")
	}
}

// RN-25: la revisión apaga las ACTIVA que ya estaban bajo el costo (también la que todavía no empezó), no toca las
// sanas ni las terminadas, y correrla de nuevo no cambia nada. El apagado queda aunque el costo vuelva a bajar.
func TestRevisarTodas(t *testing.T) {
	e := nuevoEntorno(t)
	mala := e.crear(e.yogurA1500())
	futura := e.crear(e.precioUno("La semana que viene", e.yogur, 140_000, inicio.Add(24*time.Hour), inicio.Add(96*time.Hour)))
	terminada := e.crear(e.precioUno("Terminada", e.yogur, 145_000, inicio.Add(-time.Hour), inicio.Add(48*time.Hour)))
	if _, err := e.svc.Finalizar(e.ctx, terminada.ID); err != nil {
		t.Fatal(err)
	}
	sana := e.crear(e.precioUno("Pan a $950", e.pan, 95_000, inicio.Add(-time.Hour), inicio.Add(48*time.Hour)))
	e.costo(e.yogur, 160_000)
	e.revisar()
	e.revisar()

	for _, id := range []int64{mala.ID, futura.ID} {
		a := e.leer(id).Apagada
		if a == nil || a.Motivo != "BAJO_COSTO" || a.CostoCentavos != 160_000 || !a.Desde.Equal(inicio) {
			t.Errorf("oferta %d: apagada = %+v", id, a)
		}
		if n := e.contar("SELECT count(*) FROM oferta_apagada WHERE oferta_id = ?", id); n != 1 {
			t.Errorf("oferta %d: %d filas; quiero 1", id, n)
		}
	}
	for _, id := range []int64{terminada.ID, sana.ID} {
		if a := e.leer(id).Apagada; a != nil {
			t.Errorf("oferta %d apagada: %+v", id, a)
		}
	}
	if !e.enCaja()[sana.ID] {
		t.Error("la oferta sana dejó de regir")
	}
	e.costo(e.yogur, 110_000)
	e.revisar()
	if e.leer(mala.ID).Apagada == nil || e.enCaja()[mala.ID] || e.enCopia()[mala.ID] {
		t.Error("con el costo de vuelta se prendió sola")
	}
	for _, q := range []string{"DELETE FROM oferta_apagada",
		"INSERT INTO oferta_apagada (oferta_id, motivo, costo_centavos, precio_centavos, apagada_en) SELECT oferta_id, motivo, costo_centavos, precio_centavos, apagada_en FROM oferta_apagada LIMIT 1"} {
		if exec(e, q) == nil {
			t.Errorf("%s: la base lo aceptó", q)
		}
	}
}

// RN-25 RN-21: el PIN aprobó el costo de ese día ($1.100). Igual o más bajo sigue prendida; un centavo más, ya no rige
// (ni antes de guardar el apagado) y se apaga como las demás, con su aviso.
func TestBajoCosto_ForzadaSeApagaSiElCostoSube(t *testing.T) {
	e := nuevoEntorno(t)
	e.conCarteles()
	p := e.yogurA1500()
	p.PrecioCentavos, p.ForzarBajoPiso, p.PIN = 100_000, true, pinDueno
	o := e.crear(p)
	for _, costo := range []int64{110_000, 105_000, 110_000} {
		e.costo(e.yogur, costo)
		e.revisar()
		if a := e.leer(o.ID).Apagada; a != nil || !e.enCaja()[o.ID] || !e.enCopia()[o.ID] {
			t.Fatalf("costo %d: apagada = %+v; quiero que siga rigiendo", costo, a)
		}
	}
	e.costo(e.yogur, 110_001)
	if e.enCaja()[o.ID] || e.enCopia()[o.ID] {
		t.Error("con un costo nuevo la caja o la copia la siguen aplicando")
	}
	e.revisar()
	a := e.leer(o.ID).Apagada
	if a == nil || a.CostoCentavos != 110_001 || a.PrecioCentavos != 100_000 || a.ProductoID != e.yogur {
		t.Fatalf("apagada = %+v", a)
	}
	as, err := e.svc.CartelesColgados(e.ctx)
	if err != nil || len(as) != 1 || as[0].OfertaID != o.ID || as[0].Apagada == nil {
		t.Errorf("avisos = %+v, %v; quiero «Sacá el cartel»", as, err)
	}
	// Si el costo vuelve al aprobado, sigue apagada hasta que el Dueño la prenda.
	e.costo(e.yogur, 110_000)
	e.revisar()
	if e.leer(o.ID).Apagada == nil || e.enCaja()[o.ID] {
		t.Error("con el costo de vuelta se prendió sola")
	}
}

// RN-25 RN-21, AD-5: la forzada con ventas que se apagó vuelve solo con PIN, aunque el costo haya vuelto al aprobado; el
// PIN nuevo aprueba el costo de ese momento. Prenderla sin PIN, sobre el costo, no conserva la autorización vieja.
func TestPrender_ForzadaQueSeApago(t *testing.T) {
	e := nuevoEntorno(t)
	p := e.yogurA1500()
	p.PrecioCentavos, p.ForzarBajoPiso, p.PIN = 100_000, true, pinDueno
	o := e.crear(p)
	e.venderConOferta(o.ID)
	sin := p
	sin.ForzarBajoPiso, sin.PIN = false, ""
	e.costo(e.yogur, 160_000)
	e.revisar()
	for _, costo := range []int64{160_000, 110_000} {
		e.costo(e.yogur, costo)
		_, err := e.svc.Modificar(e.sinPIN(), o.ID, sin)
		quiere(t, err, dominio.CodigoBajoPiso, "")
	}
	e.costo(e.yogur, 160_000)
	if g, err := e.svc.Modificar(e.sinPIN(), o.ID, p); err != nil || g.Apagada != nil || !e.enCaja()[o.ID] {
		t.Fatalf("con PIN = %+v, %v; quiero prendida", g.Apagada, err)
	}
	e.revisar()
	if e.leer(o.ID).Apagada != nil {
		t.Fatal("se apagó con el costo recién aprobado")
	}
	e.costo(e.yogur, 160_001)
	// Sin la fila guardada todavía, guardar también pide el PIN.
	_, err := e.svc.Modificar(e.sinPIN(), o.ID, sin)
	quiere(t, err, dominio.CodigoBajoPiso, "")
	e.revisar()
	if e.leer(o.ID).Apagada == nil {
		t.Fatal("no se apagó con un costo más alto que el aprobado")
	}
	e.costo(e.yogur, 90_000)
	if g, err := e.svc.Modificar(e.sinPIN(), o.ID, sin); err != nil || g.Apagada != nil {
		t.Fatalf("sobre el costo, sin PIN = %+v, %v; quiero prendida", g.Apagada, err)
	}
	e.costo(e.yogur, 110_000)
	e.revisar()
	if e.leer(o.ID).Apagada == nil {
		t.Error("prendida sin PIN, conservó la autorización vieja")
	}
}

// RN-17 RN-25: el PIN con costo estimado aprobó ese estimado: cargar un costo real que no lo pasa no la apaga.
func TestBajoCosto_ForzadaConCostoEstimado(t *testing.T) {
	e := nuevoEntorno(t)
	p := e.precioUno("Queso a $1.000", e.queso, 100_000, inicio.Add(-time.Hour), inicio.Add(48*time.Hour))
	p.ForzarBajoPiso, p.PIN = true, pinDueno
	o := e.crear(p)
	aprobado := int64(e.contar("SELECT costo_centavos FROM oferta_costo_autorizado WHERE oferta_id = ?", o.ID))
	if aprobado <= 100_000 {
		t.Fatalf("costo aprobado = %d; quiero el estimado, sobre $1.000", aprobado)
	}
	e.costo(e.queso, aprobado)
	e.revisar()
	if a := e.leer(o.ID).Apagada; a != nil {
		t.Errorf("costo real igual al estimado aprobado: %+v", a)
	}
	e.costo(e.queso, aprobado+1)
	e.revisar()
	if e.leer(o.ID).Apagada == nil {
		t.Error("costo real más alto que el estimado aprobado: sigue prendida")
	}
}

// RN-17 RN-25: un costo estimado no apaga.
func TestBajoCosto_CostoEstimadoNoApaga(t *testing.T) {
	e := nuevoEntorno(t)
	o := e.crear(e.precioUno("Queso a $1.800", e.queso, 180_000, inicio.Add(-time.Hour), inicio.Add(48*time.Hour)))
	if _, err := e.base.Escritor().ExecContext(t.Context(), "UPDATE producto SET precio_venta_centavos = 400000 WHERE id = ?", e.queso); err != nil {
		t.Fatal(err)
	}
	e.revisar() // estimado $3.076,92 contra $1.800
	if a := e.leer(o.ID).Apagada; a != nil || !e.enCaja()[o.ID] {
		t.Errorf("apagada = %+v; un costo estimado no apaga", a)
	}
}

func (e *entorno) grupoYogur() int64 {
	e.t.Helper()
	g, err := e.cat.CrearGrupo(e.ctx, "Yogures", &e.yogur)
	if err != nil {
		e.t.Fatal(err)
	}
	if _, _, err := e.cat.SumarAGrupo(e.ctx, g.ID, e.yogur2, true); err != nil {
		e.t.Fatal(err)
	}
	return g.ID
}

// RN-25 RF-93: en un grupo alcanza con un producto bajo el costo para apagar toda la oferta, y lo nombra. Guardarla
// igual pide la autorización aunque el piso, mirado con otro producto, cumpla.
func TestBajoCosto_GrupoConUnSoloProducto(t *testing.T) {
	e := nuevoEntorno(t)
	p := servicio.PedidoOferta{Titulo: "Yogures a $1.500", Tipo: dominio.TipoPrecio, PrecioCentavos: 150_000, GrupoPrecioID: e.grupoYogur(),
		VigenciaDesde: inicio.Add(-time.Hour), VigenciaHasta: inicio.Add(48 * time.Hour)}
	o := e.crear(p)
	e.costo(e.yogur2, 160_000)
	e.revisar()
	a := e.leer(o.ID).Apagada
	if a == nil || a.ProductoID != e.yogur2 || a.ProductoNombre != "Yogur frutilla" || a.CostoCentavos != 160_000 || a.PrecioCentavos != 150_000 {
		t.Fatalf("apagada = %+v", a)
	}
	if e.enCaja()[o.ID] {
		t.Error("la oferta del grupo sigue rigiendo")
	}
	_, err := e.svc.Modificar(e.sinPIN(), o.ID, p)
	quiere(t, err, dominio.CodigoBajoPiso, "")
	if e.leer(o.ID).Apagada == nil {
		t.Error("un guardado rechazado la prendió")
	}
}

// RN-25: sin ventas vuelve cuando el Dueño la guarda corregida; guardar lo mismo sigue pidiendo autorización.
func TestPrender_SinVentas(t *testing.T) {
	e := nuevoEntorno(t)
	p := e.yogurA1500()
	o := e.crear(p)
	e.costo(e.yogur, 160_000)
	e.revisar()
	_, err := e.svc.Modificar(e.sinPIN(), o.ID, p)
	quiere(t, err, dominio.CodigoBajoPiso, "")
	p.PrecioCentavos = 190_000 // cumple el piso: 1.600 + 15 % = 1.840
	g, err := e.svc.Modificar(e.sinPIN(), o.ID, p)
	if err != nil || g.Apagada != nil || !g.Vigente || !e.enCaja()[o.ID] {
		t.Fatalf("corregida = %+v, %v; quiero vigente y sin apagado", g.Apagada, err)
	}
	if n := e.contar("SELECT count(*) FROM oferta_apagada WHERE oferta_id = ? AND resuelta_en IS NOT NULL", o.ID); n != 1 {
		t.Errorf("apagados resueltos = %d; quiero 1", n)
	}
	// Otro aumento la vuelve a apagar: la corregida no quedó forzada.
	e.costo(e.yogur, 200_000)
	e.revisar()
	if e.leer(o.ID).Apagada == nil {
		t.Error("no volvió a apagarse")
	}
}

// RN-25 RN-21, AD-5: con ventas, «Guardar» sin cambios prende si ya no está bajo el costo (entre el costo y el piso,
// sin PIN); bajo el costo pide forzar con PIN y queda auditado como reactivación.
func TestPrender_ConVentas(t *testing.T) {
	for _, costo := range []int64{110_000, 140_000} {
		e := nuevoEntorno(t)
		p := e.yogurA1500()
		o := e.crear(p)
		e.venderConOferta(o.ID)
		e.costo(e.yogur, 160_000)
		e.revisar()
		e.costo(e.yogur, costo)
		g, err := e.svc.Modificar(e.sinPIN(), o.ID, p)
		if err != nil || g.Apagada != nil || !e.enCaja()[o.ID] {
			t.Errorf("costo %d: Guardar = %+v, %v; quiero prendida sin PIN", costo, g.Apagada, err)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'OFERTA_BAJO_PISO'"); n != 0 {
			t.Errorf("costo %d: auditó %d", costo, n)
		}
	}

	e := nuevoEntorno(t)
	p := e.yogurA1500()
	o := e.crear(p)
	e.venderConOferta(o.ID)
	e.costo(e.yogur, 160_000)
	e.revisar()
	_, err := e.svc.Modificar(e.sinPIN(), o.ID, p)
	quiere(t, err, dominio.CodigoBajoPiso, "")
	p.ForzarBajoPiso = true
	_, err = e.svc.Modificar(e.sinPIN(), o.ID, p)
	quiere(t, err, dominio.CodigoPINRequerido, "")
	p.PIN = "000000"
	if _, err = e.svc.Modificar(e.sinPIN(), o.ID, p); err == nil {
		t.Fatal("prendió con un PIN incorrecto")
	}
	if e.leer(o.ID).Apagada == nil {
		t.Fatal("un guardado rechazado la prendió")
	}
	p.PIN = pinDueno
	g, err := e.svc.Modificar(e.sinPIN(), o.ID, p)
	if err != nil || g.Apagada != nil || g.PrecioCentavos != dinero.Centavos(150_000) {
		t.Fatalf("con PIN = %+v, %v", g.Apagada, err)
	}
	autorizados, detalles := e.bajoPiso()
	if len(detalles) != 1 || autorizados[0] != e.dueno || detalles[0]["accion"] != "reactivacion" {
		t.Errorf("auditoría = %v %v", autorizados, detalles)
	}
	e.revisar()
	if e.leer(o.ID).Apagada != nil {
		t.Error("la forzada se volvió a apagar")
	}
}

// RN-25 RN-21, AD-5: a la forzada con ventas, cambiarle el título sin PIN no le saca la autorización.
func TestPrender_ConVentas_LaForzadaSigueAutorizada(t *testing.T) {
	e := nuevoEntorno(t)
	p := e.yogurA1500()
	p.PrecioCentavos, p.ForzarBajoPiso, p.PIN = 100_000, true, pinDueno // costo $1.100
	o := e.crear(p)
	e.venderConOferta(o.ID)
	p.Titulo, p.ForzarBajoPiso, p.PIN = "Yogur liquidación", false, ""
	g, err := e.svc.Modificar(e.sinPIN(), o.ID, p)
	if err != nil {
		t.Fatalf("cambiar el título = %v; quiero sin PIN", err)
	}
	for _, vez := range []string{"al guardar", "después de revisar"} {
		if g.Titulo != "Yogur liquidación" || g.Apagada != nil || !g.Vigente || !e.enCaja()[o.ID] {
			t.Errorf("%s: título %q, apagada %+v, vigente %v", vez, g.Titulo, g.Apagada, g.Vigente)
		}
		if n := e.contar("SELECT count(*) FROM oferta_apagada WHERE oferta_id = ?", o.ID); n != 0 {
			t.Errorf("%s: %d filas de apagado; quiero 0", vez, n)
		}
		e.revisar()
		g = e.leer(o.ID)
	}
}

// RN-25 RN-21: un borrador que quedó bajo el costo se activa solo con el PIN, y la autorización queda guardada.
func TestPrender_ActivarBorradorBajoCosto(t *testing.T) {
	e := nuevoEntorno(t)
	p := e.yogurA1500()
	p.Estado = servicio.EstadoBorrador
	o := e.crear(p)
	e.costo(e.yogur, 160_000)
	_, err := e.svc.Activar(e.sinPIN(), o.ID, servicio.Forzado{})
	quiere(t, err, dominio.CodigoBajoPiso, "")
	if _, err = e.svc.Activar(e.sinPIN(), o.ID, servicio.Forzado{Forzar: true, PIN: pinDueno}); err != nil {
		t.Fatalf("activar con PIN: %v", err)
	}
	for _, vez := range []string{"al activar", "después de revisar"} {
		g := e.leer(o.ID)
		if g.Estado != servicio.EstadoActiva || g.Apagada != nil || !g.Vigente || !e.enCaja()[o.ID] {
			t.Errorf("%s: estado %s, apagada %+v, vigente %v", vez, g.Estado, g.Apagada, g.Vigente)
		}
		if n := e.contar("SELECT bajo_piso_autorizada FROM oferta WHERE id = ?", o.ID); n != 1 {
			t.Errorf("%s: bajo_piso_autorizada = %d; quiero 1", vez, n)
		}
		if n := e.contar("SELECT count(*) FROM oferta_apagada WHERE oferta_id = ? AND resuelta_en IS NULL", o.ID); n != 0 {
			t.Errorf("%s: %d apagados abiertos", vez, n)
		}
		e.costo(e.yogur, 155_000) // más bajo que el aprobado
		e.revisar()
	}
	autorizados, detalles := e.bajoPiso()
	if len(detalles) != 1 || autorizados[0] != e.dueno || detalles[0]["accion"] != "activacion" {
		t.Errorf("auditoría = %v %v", autorizados, detalles)
	}
}

// RN-25: en una por cantidad el aviso muestra el costo de UNA unidad, no el del juego; con un solo producto no es de grupo.
func TestAvisoApagada_PorCantidadCostoDeUnaUnidad(t *testing.T) {
	e := nuevoEntorno(t)
	e.conCarteles()
	o := e.crear(e.yogures("2 yogures a $3.500"))
	e.costo(e.yogur, 200_000) // 2 × $2.000 contra $3.500
	e.revisar()
	as, err := e.svc.CartelesColgados(e.ctx)
	if err != nil || len(as) != 1 || as[0].Apagada == nil {
		t.Fatalf("avisos = %+v, %v", as, err)
	}
	g := e.leer(o.ID)
	if g.Apagada == nil || g.Apagada.CostoCentavos != 200_000 || as[0].Apagada.CostoCentavos != 200_000 {
		t.Errorf("costo: oferta %+v, aviso %+v; quiero 200000 (una unidad)", g.Apagada, as[0].Apagada)
	}
	if g.DeGrupo() || as[0].Grupo {
		t.Errorf("grupo: oferta %v, aviso %v; quiero false", g.DeGrupo(), as[0].Grupo)
	}
}

// RN-25 RF-93: el aviso de una oferta de grupo dice que es del grupo y nombra el producto que la apagó.
func TestAvisoApagada_DeGrupo(t *testing.T) {
	e := nuevoEntorno(t)
	e.conCarteles()
	o := e.crear(servicio.PedidoOferta{Titulo: "Yogures a $1.500", Tipo: dominio.TipoPrecio, PrecioCentavos: 150_000,
		GrupoPrecioID: e.grupoYogur(), VigenciaDesde: inicio.Add(-time.Hour), VigenciaHasta: inicio.Add(48 * time.Hour)})
	e.costo(e.yogur2, 160_000)
	e.revisar()
	as, err := e.svc.CartelesColgados(e.ctx)
	if err != nil || len(as) != 1 || as[0].Apagada == nil {
		t.Fatalf("avisos = %+v, %v", as, err)
	}
	if !as[0].Grupo || as[0].Apagada.ProductoNombre != "Yogur frutilla" {
		t.Errorf("aviso: grupo %v, producto %q", as[0].Grupo, as[0].Apagada.ProductoNombre)
	}
	if g := e.leer(o.ID); !g.DeGrupo() || g.Apagada == nil || g.Apagada.ProductoNombre != "Yogur frutilla" {
		t.Errorf("oferta: grupo %v, apagada %+v", g.DeGrupo(), g.Apagada)
	}
}

// RF-16 RN-25: con cartel impreso y terminada después, hay un solo aviso (el de la apagada); «Ya lo saqué» cierra los
// dos y no se repite.
func TestAvisoApagada_UnoPorOferta(t *testing.T) {
	e := nuevoEntorno(t)
	e.conCarteles()
	o := e.crear(e.yogurA1500())
	if _, err := e.encolar(pngCartel(t, 30, 0), 1, o.ID, e.version(o.ID)); err != nil {
		t.Fatal(err)
	}
	e.costo(e.yogur, 160_000)
	e.revisar()
	if _, err := e.svc.Finalizar(e.ctx, o.ID); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(72 * time.Hour)
	as, err := e.svc.CartelesColgados(e.ctx)
	if err != nil || len(as) != 1 || as[0].OfertaID != o.ID || string(as[0].Tipo) != "APAGADA" || as[0].Apagada == nil {
		t.Fatalf("avisos = %+v, %v; quiero uno, de la apagada", as, err)
	}
	quedan, err := e.svc.SacarCarteles(e.ctx, []int64{o.ID})
	if err != nil || len(quedan) != 0 {
		t.Fatalf("sacar = %+v, %v; quiero vacío", quedan, err)
	}
	if n := e.contar("SELECT count(*) FROM oferta_cartel WHERE oferta_id = ? AND sacado_en IS NOT NULL", o.ID); n != 1 {
		t.Errorf("cartel marcado = %d; quiero 1", n)
	}
	if n := e.contar("SELECT count(*) FROM oferta_apagada WHERE oferta_id = ? AND sacado_en IS NOT NULL AND sacado_por = ?", o.ID, e.dueno); n != 1 {
		t.Errorf("apagado marcado = %d; quiero 1", n)
	}
	_, err = e.svc.SacarCarteles(e.ctx, nil)
	if de, ok := errors.AsType[*dominio.Error](err); !ok || de.Codigo != dominio.CodigoDatosInvalidos {
		t.Errorf("sin ofertas = %v; quiero datos_invalidos", err)
	}
}
