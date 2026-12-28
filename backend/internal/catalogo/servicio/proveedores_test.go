// ABM de proveedores (7.2 PROVEEDOR, RF-66): nombre único entre activos sin
// distinguir mayúsculas (criterio 19, resolución 9), CUIT opcional con
// dígito verificador guardado sin guiones (resolución 6), sin auditoría
// (criterio 19), baja permitida con productos (plan "Reglas del servicio"),
// activo ⇔ deleted_at (resolución 12). PRODUCTO.proveedor_id: el proveedor
// activo se exige solo cuando cambia (resolución 2). Precondición de HU-20
// (alta de 'Distribuidora Sur'). T-PC1-05 (b).
package servicio_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
)

// distribuidoraSur es el proveedor de HU-20.
func distribuidoraSur() dominio.DatosProveedor {
	return dominio.DatosProveedor{
		Nombre:     "Distribuidora Sur",
		CUIT:       ptr("30-71234567-1"),
		Telefono:   ptr("011 4567-8900"),
		Contacto:   ptr("Marcelo"),
		DiasVisita: ptr("martes y viernes"),
	}
}

func (e *entorno) crearProveedor(d dominio.DatosProveedor) dominio.Proveedor {
	e.t.Helper()
	p, err := e.svc.CrearProveedor(conCaja(e.t), d)
	if err != nil {
		e.t.Fatalf("CrearProveedor(%s): %v", d.Nombre, err)
	}
	return p
}

// datosProveedor arma el PUT completo a partir del proveedor guardado.
func datosProveedor(p dominio.Proveedor) dominio.DatosProveedor {
	return dominio.DatosProveedor{
		Nombre:     p.Nombre,
		CUIT:       p.CUIT,
		Telefono:   p.Telefono,
		Contacto:   p.Contacto,
		DiasVisita: p.DiasVisita,
		Notas:      p.Notas,
	}
}

// HU-20 (precondición) RF-66 resolución 6 criterio 19: alta de 'Distribuidora
// Sur' con CUIT con guiones; se guarda sin ellos; no se audita, así que anda
// sin Dueño.
func TestProveedor_AltaDistribuidoraSur_HU20(t *testing.T) {
	e := nuevoEntorno(t, false)
	antes := e.contar("SELECT count(*) FROM log_auditoria")
	p := e.crearProveedor(distribuidoraSur())
	if p.ID <= 0 || p.Nombre != "Distribuidora Sur" || p.CUIT == nil || *p.CUIT != "30712345671" ||
		p.DiasVisita == nil || *p.DiasVisita != "martes y viernes" || p.Notas != nil {
		t.Errorf("alta = %+v", p)
	}
	if !p.Activo || p.DeletedAt != nil || !p.CreatedAt.Equal(inicio) || !p.UpdatedAt.Equal(inicio) {
		t.Errorf("alta: activo=%v deleted_at=%v created=%v updated=%v", p.Activo, p.DeletedAt, p.CreatedAt, p.UpdatedAt)
	}
	if n := e.contar("SELECT count(*) FROM proveedor WHERE cuit = '30712345671' AND activo = 1 AND deleted_at IS NULL"); n != 1 {
		t.Errorf("proveedor en la base = %d filas; quiero 1 con el CUIT sin guiones", n)
	}
	leido, err := e.svc.Proveedor(conCaja(t), p.ID)
	if err != nil || leido.Nombre != p.Nombre || leido.CUIT == nil || *leido.CUIT != "30712345671" {
		t.Errorf("Proveedor(%d) = %+v, %v", p.ID, leido, err)
	}
	ps, err := e.svc.Proveedores(conCaja(t), false)
	if err != nil || len(ps) != 1 || ps[0].ID != p.ID {
		t.Errorf("Proveedores = %+v, %v; quiero solo Distribuidora Sur", ps, err)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != antes {
		t.Errorf("el alta de proveedor auditó (%d → %d); quiero sin auditoría (criterio 19)", antes, n)
	}

	solo, err := e.svc.CrearProveedor(conCaja(t), dominio.DatosProveedor{Nombre: "Verdulería Mercado Central"})
	if err != nil || solo.CUIT != nil || solo.Telefono != nil {
		t.Errorf("proveedor solo con nombre = %+v, %v", solo, err)
	}
}

// RF-66 criterio 19: datos inválidos dan datos_invalidos y no se guarda nada.
func TestProveedor_DatosInvalidos_RF66(t *testing.T) {
	e := nuevoEntorno(t, true)
	casos := map[string]func(*dominio.DatosProveedor){
		"CUIT con dígito mal": func(d *dominio.DatosProveedor) { d.CUIT = ptr("30-71234567-2") },
		"sin nombre":          func(d *dominio.DatosProveedor) { d.Nombre = " " },
		"teléfono de 41":      func(d *dominio.DatosProveedor) { d.Telefono = ptr(strings.Repeat("1", 41)) },
	}
	for nombre, f := range casos {
		t.Run(nombre, func(t *testing.T) {
			d := distribuidoraSur()
			f(&d)
			_, err := e.svc.CrearProveedor(conCaja(t), d)
			quiereCodigo(t, err, "datos_invalidos")
		})
	}
	if n := e.contar("SELECT count(*) FROM proveedor"); n != 0 {
		t.Errorf("proveedor = %d filas; quiero 0", n)
	}
}

// Criterio 19 y resolución 9: nombre único entre activos, sin distinguir
// mayúsculas (también Ñ y acentuadas), sí acentos.
func TestProveedor_NombreUnico_Resolucion9(t *testing.T) {
	e := nuevoEntorno(t, true)
	sur := e.crearProveedor(distribuidoraSur())
	nandu := e.crearProveedor(dominio.DatosProveedor{Nombre: "Ñandú Lácteos"})

	for _, n := range []string{"DISTRIBUIDORA SUR", " distribuidora sur ", "ÑANDÚ LÁCTEOS", "ñandú lácteos"} {
		_, err := e.svc.CrearProveedor(conCaja(t), dominio.DatosProveedor{Nombre: n})
		quiereCodigo(t, err, "nombre_repetido")
	}
	e.crearProveedor(dominio.DatosProveedor{Nombre: "Ñandu Lacteos"}) // distinto por acentos

	d := datosProveedor(nandu)
	d.Nombre = "distribuidora SUR"
	_, err := e.svc.ModificarProveedor(conCaja(t), nandu.ID, d)
	quiereCodigo(t, err, "nombre_repetido")

	// Cambiar solo las mayúsculas del propio nombre anda.
	d = datosProveedor(sur)
	d.Nombre = "DISTRIBUIDORA SUR"
	if m, err := e.svc.ModificarProveedor(conCaja(t), sur.ID, d); err != nil || m.Nombre != "DISTRIBUIDORA SUR" {
		t.Errorf("renombrar a sí mismo = %+v, %v", m, err)
	}
}

// RF-66 resolución 12: PUT completo; un opcional en nil queda NULL.
func TestProveedor_Modificar_RF66(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crearProveedor(distribuidoraSur())
	e.reloj.Avanzar(time.Hour)
	d := datosProveedor(p)
	d.CUIT = nil
	d.Telefono = ptr("011 4567-0000")
	d.Notas = ptr("Pedidos hasta el lunes.")
	m, err := e.svc.ModificarProveedor(conCaja(t), p.ID, d)
	if err != nil {
		t.Fatal(err)
	}
	if m.CUIT != nil || m.Telefono == nil || *m.Telefono != "011 4567-0000" || m.Notas == nil || m.Contacto == nil {
		t.Errorf("modificar = %+v", m)
	}
	if !m.UpdatedAt.Equal(e.reloj.Ahora()) || !m.CreatedAt.Equal(inicio) {
		t.Errorf("fechas = %v / %v", m.CreatedAt, m.UpdatedAt)
	}
	_, err = e.svc.ModificarProveedor(conCaja(t), 99999, d)
	quiereCodigo(t, err, "no_existe")
	_, err = e.svc.Proveedor(conCaja(t), 99999)
	quiereCodigo(t, err, "no_existe")
}

// Criterio 11 y plan "Reglas del servicio": baja lógica aunque tenga
// productos; reactivar exige que el nombre no choque con otro activo.
func TestProveedor_BajaYReactivar(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crearProveedor(distribuidoraSur())
	y := e.yerba(eanYerba)
	y.ProveedorID = &p.ID
	e.crear(y)

	e.reloj.Avanzar(time.Minute)
	if err := e.svc.BajaProveedor(conCaja(t), p.ID); err != nil {
		t.Fatalf("baja con productos: %v; quiero nil", err)
	}
	b, _ := e.svc.Proveedor(conCaja(t), p.ID)
	if b.Activo || b.DeletedAt == nil || !b.DeletedAt.Equal(e.reloj.Ahora()) {
		t.Errorf("después de la baja: %+v", b)
	}
	if err := e.svc.BajaProveedor(conCaja(t), p.ID); err != nil {
		t.Errorf("segunda baja = %v; quiero nil (no hace nada)", err)
	}
	if ps, _ := e.svc.Proveedores(conCaja(t), false); len(ps) != 0 {
		t.Errorf("activos = %+v; quiero ninguno", ps)
	}
	if ps, _ := e.svc.Proveedores(conCaja(t), true); len(ps) != 1 {
		t.Errorf("con bajas = %+v; quiero 1", ps)
	}

	// Con el de baja, el nombre queda libre; al reactivar, choca.
	otro := e.crearProveedor(dominio.DatosProveedor{Nombre: "distribuidora sur"})
	quiereCodigo(t, e.svc.ReactivarProveedor(conCaja(t), p.ID), "nombre_repetido")
	if err := e.svc.BajaProveedor(conCaja(t), otro.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.ReactivarProveedor(conCaja(t), p.ID); err != nil {
		t.Fatalf("reactivar: %v", err)
	}
	if r, _ := e.svc.Proveedor(conCaja(t), p.ID); !r.Activo || r.DeletedAt != nil {
		t.Errorf("después de reactivar: %+v", r)
	}
	if n := e.contar("SELECT count(*) FROM proveedor WHERE (activo = 1) <> (deleted_at IS NULL)"); n != 0 {
		t.Errorf("%d proveedores con activo y deleted_at desparejos (resolución 12)", n)
	}
	quiereCodigo(t, e.svc.BajaProveedor(conCaja(t), 99999), "no_existe")
	quiereCodigo(t, e.svc.ReactivarProveedor(conCaja(t), 99999), "no_existe")
}

// 7.2 PRODUCTO.proveedor_id y resolución 2: el proveedor tiene que existir;
// tiene que estar activo solo cuando proveedor_id cambia. Cambiarlo no deja
// historial ni auditoría.
func TestProducto_ProveedorID_Resolucion2(t *testing.T) {
	e := nuevoEntorno(t, true)
	sur := e.crearProveedor(distribuidoraSur())
	otro := e.crearProveedor(dominio.DatosProveedor{Nombre: "Ñandú Lácteos"})

	y := e.yerba(eanYerba)
	y.ProveedorID = &sur.ID
	p := e.crear(y)
	if p.ProveedorID == nil || *p.ProveedorID != sur.ID {
		t.Fatalf("alta con proveedor = %+v; quiero %d", p.ProveedorID, sur.ID)
	}

	inexistente := e.tostadas()
	inexistente.ProveedorID = ptr(int64(99999))
	_, err := e.svc.CrearProducto(conCaja(t), inexistente)
	quiereCodigo(t, err, "datos_invalidos")

	if err := e.svc.BajaProveedor(conCaja(t), sur.ID); err != nil {
		t.Fatal(err)
	}
	// Mismo proveedor (ahora de baja): se puede seguir modificando el producto.
	d := datosDe(p)
	d.Nombre = "Yerba Playadito suave 1 kg"
	if m, err := e.svc.ModificarProducto(conCaja(t), p.ID, d); err != nil || m.ProveedorID == nil || *m.ProveedorID != sur.ID {
		t.Errorf("modificar con el mismo proveedor de baja = %+v, %v; quiero que ande", m.ProveedorID, err)
	}
	// Alta o cambio hacia un proveedor de baja: padre_inactivo.
	nuevo := e.tostadas()
	nuevo.ProveedorID = &sur.ID
	_, err = e.svc.CrearProducto(conCaja(t), nuevo)
	quiereCodigo(t, err, "padre_inactivo")
	quiereProveedorDeBaja(t, err)
	tost := e.crear(e.tostadas())
	d = datosDe(tost)
	d.ProveedorID = &sur.ID
	_, err = e.svc.ModificarProducto(conCaja(t), tost.ID, d)
	quiereCodigo(t, err, "padre_inactivo")
	quiereProveedorDeBaja(t, err)
	d.ProveedorID = ptr(int64(99999))
	_, err = e.svc.ModificarProducto(conCaja(t), tost.ID, d)
	quiereCodigo(t, err, "datos_invalidos")

	// Cambio a otro activo y a ninguno.
	d = datosDe(tost)
	d.ProveedorID = &otro.ID
	if m, err := e.svc.ModificarProducto(conCaja(t), tost.ID, d); err != nil || m.ProveedorID == nil || *m.ProveedorID != otro.ID {
		t.Errorf("cambio a %d = %+v, %v", otro.ID, m.ProveedorID, err)
	}
	d.ProveedorID = nil
	if m, err := e.svc.ModificarProducto(conCaja(t), tost.ID, d); err != nil || m.ProveedorID != nil {
		t.Errorf("sin proveedor = %+v, %v", m.ProveedorID, err)
	}

	// Reactivar un producto con su proveedor de baja: no cambia, así que anda.
	if err := e.svc.BajaProducto(conCaja(t), p.ID); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.ReactivarProducto(conCaja(t), p.ID); err != nil {
		t.Errorf("reactivar con el proveedor de baja: %v; quiero nil (resolución 2)", err)
	}

	if n := e.contar("SELECT count(*) FROM historial_precio"); n != 0 {
		t.Errorf("historial = %d filas; cambiar el proveedor no deja historial", n)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE entidad = 'producto' AND accion <> 'PRODUCTO_DADO_DE_BAJA'"); n != 0 {
		t.Errorf("auditorías de producto = %d; cambiar el proveedor no se audita", n)
	}
}

// Decisión del orquestador (parte b): con el proveedor dado de baja, 409
// padre_inactivo con el mensaje «El proveedor está dado de baja.».
func quiereProveedorDeBaja(t *testing.T, err error) {
	t.Helper()
	if e, ok := errors.AsType[*dominio.Error](err); !ok || e.Mensaje != "El proveedor está dado de baja." {
		t.Errorf("err = %v; quiero el mensaje «El proveedor está dado de baja.»", err)
	}
}

// Decisión del orquestador (parte b): el CUIT puede repetirse entre
// proveedores (solo se valida el dígito verificador). RF-66.
func TestProveedor_CUITRepetible(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.crearProveedor(distribuidoraSur())
	d := distribuidoraSur()
	d.Nombre = "Distribuidora Sur (sucursal Oeste)"
	d.CUIT = ptr("30712345671")
	if p := e.crearProveedor(d); p.CUIT == nil || *p.CUIT != "30712345671" {
		t.Errorf("segundo proveedor con el mismo CUIT = %+v", p)
	}
	if n := e.contar("SELECT count(*) FROM proveedor WHERE cuit = '30712345671'"); n != 2 {
		t.Errorf("proveedores con el CUIT = %d; quiero 2", n)
	}
}

// RF-92 CP-75 (T-PC6-20, «recordar para este proveedor»): el alta sin campos
// queda en (false, 2100, 0); GuardarImpuestosProveedor se relee igual y no pisa
// el resto; ModificarProveedor sin campos conserva la preferencia.
func TestProveedorPreferenciaImpuestos(t *testing.T) {
	e := nuevoEntorno(t, true)
	porDefecto := dominio.PreferenciaImpuestos{CostoSinImpuestos: false, IVAPB: 2100, OtrosPB: 0}

	p := e.crearProveedor(distribuidoraSur())
	if p.Impuestos == nil || *p.Impuestos != porDefecto {
		t.Fatalf("alta sin campos = %+v; quiero %+v", p.Impuestos, porDefecto)
	}

	e.reloj.Avanzar(time.Hour)
	quiero := dominio.PreferenciaImpuestos{CostoSinImpuestos: true, IVAPB: 1050, OtrosPB: 300}
	g, err := e.svc.GuardarImpuestosProveedor(conCaja(t), p.ID, quiero)
	if err != nil {
		t.Fatal(err)
	}
	if g.Impuestos == nil || *g.Impuestos != quiero || g.Nombre != p.Nombre || !g.UpdatedAt.Equal(e.reloj.Ahora()) {
		t.Errorf("guardar = %+v; quiero %+v, mismo nombre y updated_at nuevo", g, quiero)
	}
	leido, err := e.svc.Proveedor(conCaja(t), p.ID)
	if err != nil || leido.Impuestos == nil || *leido.Impuestos != quiero {
		t.Errorf("releído = %+v, %v; quiero %+v", leido.Impuestos, err, quiero)
	}

	// El PUT de hoy (sin la preferencia) la conserva.
	d := datosProveedor(leido)
	d.Telefono = ptr("011 4567-0000")
	m, err := e.svc.ModificarProveedor(conCaja(t), p.ID, d)
	if err != nil || m.Impuestos == nil || *m.Impuestos != quiero {
		t.Errorf("modificar sin campos = %+v, %v; quiero conservar %+v", m.Impuestos, err, quiero)
	}
	// Con campos, la cambia.
	nueva := dominio.PreferenciaImpuestos{CostoSinImpuestos: false, IVAPB: 0, OtrosPB: 0}
	d.Impuestos = &nueva
	m, err = e.svc.ModificarProveedor(conCaja(t), p.ID, d)
	if err != nil || m.Impuestos == nil || *m.Impuestos != nueva {
		t.Errorf("modificar con campos = %+v, %v; quiero %+v", m.Impuestos, err, nueva)
	}

	// Alta con la preferencia.
	conPref := distribuidoraSur()
	conPref.Nombre = "Mayorista Norte"
	conPref.Impuestos = &quiero
	a := e.crearProveedor(conPref)
	if a.Impuestos == nil || *a.Impuestos != quiero {
		t.Errorf("alta con campos = %+v; quiero %+v", a.Impuestos, quiero)
	}

	// Inválidos y proveedor inexistente.
	_, err = e.svc.GuardarImpuestosProveedor(conCaja(t), p.ID, dominio.PreferenciaImpuestos{IVAPB: 2700})
	quiereCodigo(t, err, "datos_invalidos")
	_, err = e.svc.GuardarImpuestosProveedor(conCaja(t), p.ID, dominio.PreferenciaImpuestos{IVAPB: 2100, OtrosPB: 10001})
	quiereCodigo(t, err, "datos_invalidos")
	_, err = e.svc.GuardarImpuestosProveedor(conCaja(t), 99999, quiero)
	quiereCodigo(t, err, "no_existe")
	if n := e.contar("SELECT count(*) FROM proveedor WHERE id = ? AND iva_pb = 0", p.ID); n != 1 {
		t.Error("un guardado inválido tocó la preferencia")
	}
}

// RF-92: guardar la preferencia no se audita (igual que el proveedor, criterio 19).
func TestProveedorPreferenciaImpuestos_SinAuditoria(t *testing.T) {
	e := nuevoEntorno(t, true)
	p := e.crearProveedor(distribuidoraSur())
	antes := e.contar("SELECT count(*) FROM log_auditoria")
	if _, err := e.svc.GuardarImpuestosProveedor(conCaja(t), p.ID, dominio.PreferenciaImpuestos{CostoSinImpuestos: true, IVAPB: 2100, OtrosPB: 300}); err != nil {
		t.Fatal(err)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria"); n != antes {
		t.Errorf("auditoría %d → %d; quiero igual que el PUT de proveedor (sin auditar)", antes, n)
	}
}
