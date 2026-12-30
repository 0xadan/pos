// RN-29, CP-114, CP-115 (T-AND2-05): lo que un celular anotó sin conexión se aplica una sola vez, y lo que no se puede
// vuelve con su motivo sin frenar al resto.
package servicio_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/operador"
)

const totalAnotado = "SELECT (SELECT count(*) FROM faltante_anotado) + (SELECT count(*) FROM cola_etiqueta) + (SELECT count(*) FROM lista_proveedor_carga)"

func (e *entorno) comoDueno() context.Context {
	return operador.Con(conCaja(e.t), operador.Operador{UsuarioID: e.dueno, Rol: operador.RolDueno, DispositivoID: 1, DuenoVerificado: true})
}

func (e *entorno) usuario(nombre, rol string) int64 {
	e.t.Helper()
	ahora := db.Fecha(e.reloj.Ahora())
	r, err := e.base.Escritor().Exec(`INSERT INTO usuario (nombre, rol, pin_hash, created_at, updated_at) VALUES (?, ?, '$argon2id$x', ?, ?)`, nombre, rol, ahora, ahora)
	if err != nil {
		e.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	return id
}

func (e *entorno) subir(ctx context.Context, as ...dominio.Anotacion) []dominio.ResultadoAnotacion {
	e.t.Helper()
	rs, internos, err := e.svc.SubirAnotaciones(ctx, as)
	if err != nil || internos != nil || len(rs) != len(as) {
		e.t.Fatalf("subir = %+v, %v, %v", rs, internos, err)
	}
	return rs
}

func (e *entorno) anotacion(clave string, tipo dominio.TipoAnotacion, producto int64) dominio.Anotacion {
	return dominio.Anotacion{Clave: clave, Tipo: tipo, Hora: e.reloj.Ahora().Add(-time.Hour), UsuarioID: e.dueno, ProductoID: producto}
}

// CP-114: el mismo envío dos veces, y la misma anotación dos veces en un envío, tienen un solo efecto en cada tipo.
func TestAnotaciones_RepetidaSeAplicaUnaVez_CP114(t *testing.T) {
	e := nuevoEntorno(t, true)
	var notas []string
	e.svc.ConNotasTurno(func(_ context.Context, _ db.Ejecutor, texto string, _ time.Time) error {
		notas = append(notas, texto)
		return nil
	})
	prov, yerba := e.proveedor("Maxiconsumo"), e.yerbaConCosto()
	if _, err := e.base.Escritor().Exec("UPDATE cola_etiqueta SET estado = 'DESCARTADA' WHERE estado = 'PENDIENTE'"); err != nil {
		t.Fatal(err)
	}
	costo := e.anotacion("a-3", dominio.AnotacionCostoVisto, yerba.ID)
	costo.ProveedorID, costo.UnidadesPorPack, costo.PrecioPack = prov, 12, 2_640_000
	nota := e.anotacion("a-4", dominio.AnotacionNota, 0)
	nota.Texto = "Llamar al de los fiambres"
	falta := e.anotacion("a-1", dominio.AnotacionFaltante, yerba.ID)
	lote := []dominio.Anotacion{falta, e.anotacion("a-2", dominio.AnotacionEtiqueta, yerba.ID), costo, nota, falta}

	antes := e.contar(totalAnotado)
	for i, r := range e.subir(e.comoDueno(), lote...) {
		quiero := dominio.AnotacionAplicada
		if i == 4 {
			quiero = dominio.AnotacionRepetida
		}
		if r.Clave != lote[i].Clave || r.Estado != quiero || r.Motivo != "" {
			t.Errorf("%d = %+v; quiero %s", i, r, quiero)
		}
	}
	// Se vendió la etiqueta y alguien repuso: repetir el envío no vuelve a pedir nada.
	if _, err := e.base.Escritor().Exec("UPDATE cola_etiqueta SET estado = 'DESCARTADA' WHERE estado = 'PENDIENTE'"); err != nil {
		t.Fatal(err)
	}
	if err := e.svc.QuitarFaltante(e.comoDueno(), yerba.ID); err != nil {
		t.Fatal(err)
	}
	for _, r := range e.subir(e.comoDueno(), lote...) {
		if r.Estado != dominio.AnotacionRepetida {
			t.Errorf("repetida = %+v", r)
		}
	}
	if n := e.contar(totalAnotado) - antes; n != 3 || len(notas) != 1 || notas[0] != nota.Texto {
		t.Errorf("efectos = %d, notas %q; quiero 3 y una nota", n, notas)
	}
	if n := e.contar("SELECT count(*) FROM anotacion_celular"); n != 4 {
		t.Errorf("claves = %d; quiero 4", n)
	}
	if c := e.contar("SELECT count(*) FROM lista_proveedor_item WHERE unidades_por_pack = 12 AND precio_costo_centavos = 2640000"); c != 1 {
		t.Errorf("costo visto x 12 a $26.400,00 = %d; quiero 1", c)
	}
}

// CP-115: la de un producto dado de baja vuelve con su motivo, las demás entran y después se puede reintentar.
func TestAnotaciones_RechazadaNoFrenaLasDemas_CP115(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba, baja := e.yerbaConCosto(), e.crear(e.jamon())
	if _, err := e.base.Escritor().Exec("UPDATE producto SET activo = 0, deleted_at = ? WHERE id = ?", db.Fecha(e.reloj.Ahora()), baja.ID); err != nil {
		t.Fatal(err)
	}
	mala := e.anotacion("b-1", dominio.AnotacionEtiqueta, baja.ID)
	rs := e.subir(e.comoDueno(), mala, e.anotacion("b-2", dominio.AnotacionFaltante, baja.ID), e.anotacion("b-3", dominio.AnotacionFaltante, yerba.ID))
	for i := range 2 {
		if rs[i].Estado != dominio.AnotacionRechazada || rs[i].Motivo != "El producto está dado de baja." {
			t.Errorf("%d = %+v", i, rs[i])
		}
	}
	if rs[2].Estado != dominio.AnotacionAplicada {
		t.Errorf("la buena = %+v", rs[2])
	}
	if n := e.contar("SELECT count(*) FROM anotacion_celular WHERE clave LIKE 'b-%'"); n != 1 {
		t.Errorf("claves = %d; quiero solo la aplicada", n)
	}
	if _, err := e.base.Escritor().Exec("UPDATE producto SET activo = 1, deleted_at = NULL WHERE id = ?", baja.ID); err != nil {
		t.Fatal(err)
	}
	if r := e.subir(e.comoDueno(), mala)[0]; r.Estado != dominio.AnotacionAplicada {
		t.Errorf("reintentada = %+v", r)
	}
}

func TestAnotaciones_Rechazos_RN29(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.yerbaConCosto()
	buena := e.anotacion("c-1", dominio.AnotacionFaltante, yerba.ID)
	e.subir(e.comoDueno(), buena)
	con := func(f func(*dominio.Anotacion)) dominio.Anotacion {
		a := e.anotacion("c-2", dominio.AnotacionFaltante, yerba.ID)
		f(&a)
		return a
	}
	for nombre, a := range map[string]dominio.Anotacion{
		"misma clave, otro tipo":     con(func(a *dominio.Anotacion) { a.Clave, a.Tipo = "c-1", dominio.AnotacionEtiqueta }),
		"misma clave, otra hora":     con(func(a *dominio.Anotacion) { a.Clave, a.Hora = "c-1", a.Hora.Add(time.Second) }),
		"sin clave":                  con(func(a *dominio.Anotacion) { a.Clave = "" }),
		"sin hora":                   con(func(a *dominio.Anotacion) { a.Hora = time.Time{} }),
		"un cambio de precio":        con(func(a *dominio.Anotacion) { a.Tipo = "PRECIO" }),
		"un producto que no es":      con(func(a *dominio.Anotacion) { a.ProductoID = 99_999 }),
		"un genérico no tiene falta": con(func(a *dominio.Anotacion) { a.ProductoID = e.generico("04") }),
		"costo visto sin proveedor": con(func(a *dominio.Anotacion) {
			a.Tipo, a.UnidadesPorPack, a.PrecioPack = dominio.AnotacionCostoVisto, 1, 100
		}),
	} {
		if r := e.subir(e.comoDueno(), a)[0]; r.Estado != dominio.AnotacionRechazada || r.Motivo == "" {
			t.Errorf("%s = %+v; quiero rechazada con motivo", nombre, r)
		}
	}
	if n := e.contar("SELECT count(*) FROM anotacion_celular"); n != 1 {
		t.Errorf("claves = %d; quiero 1", n)
	}
	for _, n := range []int{0, servicio.MaxAnotaciones + 1} {
		if _, _, err := e.svc.SubirAnotaciones(e.comoDueno(), make([]dominio.Anotacion, n)); err == nil {
			t.Errorf("se aceptó un envío de %d", n)
		}
	}
}

// Si el efecto falla por un error de la PC, la clave no queda: se vuelve a mandar y entra. Las demás siguen.
func TestAnotaciones_FalloInternoNoGastaLaClave(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.yerbaConCosto()
	roto := errors.New("disco lleno")
	e.svc.ConNotasTurno(func(ctx context.Context, tx db.Ejecutor, _ string, _ time.Time) error {
		if _, err := tx.ExecContext(ctx, "UPDATE producto SET nombre = 'a medias' WHERE id = ?", yerba.ID); err != nil {
			return err
		}
		return roto
	})
	nota := e.anotacion("d-1", dominio.AnotacionNota, 0)
	nota.Texto = "x"
	rs, internos, err := e.svc.SubirAnotaciones(e.comoDueno(), []dominio.Anotacion{nota, e.anotacion("d-2", dominio.AnotacionFaltante, yerba.ID)})
	if err != nil || !errors.Is(internos, roto) || rs[0].Estado != dominio.AnotacionFallo || rs[1].Estado != dominio.AnotacionAplicada {
		t.Fatalf("= %+v, %v, %v", rs, internos, err)
	}
	if n := e.contar("SELECT count(*) FROM producto WHERE nombre = 'a medias'"); n != 0 {
		t.Error("quedó algo a medias")
	}
	e.svc.ConNotasTurno(func(context.Context, db.Ejecutor, string, time.Time) error { return nil })
	if r := e.subir(e.comoDueno(), nota)[0]; r.Estado != dominio.AnotacionAplicada {
		t.Errorf("de nuevo = %+v", r)
	}
}

// RN-24, RN-30: un costo visto lo sube el Dueño con su PIN; una nota, él o un Cajero.
func TestAnotaciones_QuienSubeCadaCosa(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.svc.ConNotasTurno(func(context.Context, db.Ejecutor, string, time.Time) error { return nil })
	prov, yerba := e.proveedor("Maxiconsumo"), e.yerbaConCosto()
	ana, marta := e.usuario("Ana", "CAJERO"), e.usuario("Marta", "CAJERO")
	como := func(id int64, rol string) context.Context {
		return operador.Con(conCaja(t), operador.Operador{UsuarioID: id, Rol: rol, DispositivoID: 1})
	}
	si, no := dominio.AnotacionAplicada, dominio.AnotacionRechazada
	for _, c := range []struct {
		clave              string
		ctx                context.Context
		costo, nota, falta dominio.EstadoAnotacion
	}{
		{"dueno", e.comoDueno(), si, si, si},
		{"dueno-sin-pin", como(e.dueno, operador.RolDueno), no, si, si},
		{"cajero", como(ana, operador.RolCajero), no, si, si},
		{"encargado", como(marta, operador.RolEncargado), no, no, si},
	} {
		costo := e.anotacion(c.clave+"-c", dominio.AnotacionCostoVisto, yerba.ID)
		costo.ProveedorID, costo.UnidadesPorPack, costo.PrecioPack = prov, 12, 2_640_000
		nota := e.anotacion(c.clave+"-n", dominio.AnotacionNota, 0)
		rs := e.subir(c.ctx, costo, nota, e.anotacion(c.clave+"-f", dominio.AnotacionFaltante, yerba.ID))
		if rs[0].Estado != c.costo || rs[1].Estado != c.nota || rs[2].Estado != c.falta {
			t.Errorf("%s = %+v", c.clave, rs)
		}
	}
}

// Queda a nombre de quien la anotó y con esa hora; sin nadie, o con uno que no existe, a nombre de quien la sube.
func TestAnotaciones_AutorYHora(t *testing.T) {
	e := nuevoEntorno(t, true)
	ana := e.usuario("Ana", "CAJERO")
	hace := e.reloj.Ahora().Add(-time.Hour)
	for i, c := range []struct {
		usuario, quiero int64
		hora, quieroEn  time.Time
	}{
		{ana, ana, hace, hace},
		{0, e.dueno, hace, hace},
		{99_999, e.dueno, hace, hace},
		{ana, ana, e.reloj.Ahora().Add(48 * time.Hour), e.reloj.Ahora()},
		{ana, ana, time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC), e.reloj.Ahora()},
	} {
		p := e.normal("Producto "+string(rune('A'+i)), nil, nil, 100_000)
		a := e.anotacion("e-"+string(rune('a'+i)), dominio.AnotacionFaltante, p.ID)
		a.UsuarioID, a.Hora = c.usuario, c.hora
		e.subir(e.comoDueno(), a)
		if n := e.contar("SELECT count(*) FROM faltante_anotado WHERE producto_id = ? AND usuario_id = ? AND created_at = ?", p.ID, c.quiero, db.Fecha(c.quieroEn)); n != 1 {
			t.Errorf("caso %d: el faltante no quedó con ese autor y hora", i)
		}
		if n := e.contar("SELECT count(*) FROM anotacion_celular WHERE clave = ? AND usuario_id = ? AND subida_por = ? AND anotada_en = ?",
			a.Clave, c.quiero, e.dueno, db.Fecha(c.quieroEn)); n != 1 {
			t.Errorf("caso %d: el registro no quedó con ese autor y hora", i)
		}
	}
}

// La PC no puede comprobar quién la escribió: una nota no queda como del Dueño si la sube otro, ni a nombre de un Encargado.
func TestAnotaciones_NadieFirmaPorElDueno_RN30(t *testing.T) {
	e := nuevoEntorno(t, true)
	var firmada int64
	e.svc.ConNotasTurno(func(ctx context.Context, _ db.Ejecutor, _ string, _ time.Time) error {
		firmada = operador.ID(ctx, 0)
		return nil
	})
	ana, marta := e.usuario("Ana", "CAJERO"), e.usuario("Marta", "ENCARGADO")
	cajera := operador.Con(conCaja(t), operador.Operador{UsuarioID: ana, Rol: operador.RolCajero, DispositivoID: 1})
	for i, c := range []struct {
		sube         context.Context
		dice, quiero int64
	}{
		{cajera, e.dueno, ana},
		{cajera, marta, ana},
		{e.comoDueno(), ana, ana},
		{e.comoDueno(), marta, e.dueno},
		{e.comoDueno(), e.dueno, e.dueno},
	} {
		a := e.anotacion("g-"+string(rune('a'+i)), dominio.AnotacionNota, 0)
		a.UsuarioID, a.Texto = c.dice, "Pedir bolsas"
		e.subir(c.sube, a)
		if n := e.contar("SELECT count(*) FROM anotacion_celular WHERE clave = ? AND usuario_id = ?", a.Clave, c.quiero); firmada != c.quiero || n != 1 {
			t.Errorf("caso %d: firmada por %d, quiero %d (registro %d)", i, firmada, c.quiero, n)
		}
	}
}

// Dos celulares anotan el mismo producto: una sola marca.
func TestAnotaciones_FaltanteDeDosCelulares(t *testing.T) {
	e := nuevoEntorno(t, true)
	yerba := e.yerbaConCosto()
	for _, r := range e.subir(e.comoDueno(), e.anotacion("h-1", dominio.AnotacionFaltante, yerba.ID), e.anotacion("h-2", dominio.AnotacionFaltante, yerba.ID)) {
		if r.Estado != dominio.AnotacionAplicada {
			t.Errorf("= %+v", r)
		}
	}
	if n := e.contar("SELECT count(*) FROM faltante_anotado WHERE producto_id = ?", yerba.ID); n != 1 {
		t.Errorf("marcas = %d; quiero 1", n)
	}
}

// La misma clave con cualquier dato distinto se rechaza: nunca se da por hecha otra cosa.
func TestAnotaciones_LaHuellaCubreTodo_CP114(t *testing.T) {
	e := nuevoEntorno(t, true)
	e.svc.ConNotasTurno(func(context.Context, db.Ejecutor, string, time.Time) error { return nil })
	ana := e.usuario("Ana", "CAJERO")
	yerba, otro := e.yerbaConCosto(), e.normal("Arroz", nil, nil, 100_000)
	costo := e.anotacion("i-1", dominio.AnotacionCostoVisto, yerba.ID)
	costo.ProveedorID, costo.UnidadesPorPack, costo.PrecioPack = e.proveedor("Maxiconsumo"), 12, 2_640_000
	nota := e.anotacion("i-2", dominio.AnotacionNota, 0)
	nota.Texto = "Pedir bolsas"
	e.subir(e.comoDueno(), costo, nota)
	otroProveedor := e.proveedor("Vital")
	for nombre, c := range map[string]struct {
		de      dominio.Anotacion
		cambiar func(*dominio.Anotacion)
	}{
		"usuario":   {costo, func(a *dominio.Anotacion) { a.UsuarioID = ana }},
		"producto":  {costo, func(a *dominio.Anotacion) { a.ProductoID = otro.ID }},
		"proveedor": {costo, func(a *dominio.Anotacion) { a.ProveedorID = otroProveedor }},
		"unidades":  {costo, func(a *dominio.Anotacion) { a.UnidadesPorPack = 6 }},
		"precio":    {costo, func(a *dominio.Anotacion) { a.PrecioPack++ }},
		"texto":     {nota, func(a *dominio.Anotacion) { a.Texto = "Pedir bolsas grandes" }},
	} {
		c.cambiar(&c.de)
		if r := e.subir(e.comoDueno(), c.de)[0]; r.Estado != dominio.AnotacionRechazada {
			t.Errorf("otro %s = %+v; quiero rechazada", nombre, r)
		}
	}
}

// Un faltante visto antes de que entrara la compra, o de que alguien marcara «Ya hay», no vuelve a aparecer.
func TestAnotaciones_FaltanteYaResuelto(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov, yerba := e.proveedor("Maxiconsumo"), e.yerbaConCosto()
	antesDeTodo := e.anotacion("f-1", dominio.AnotacionFaltante, yerba.ID)
	e.reloj.Avanzar(time.Minute)
	e.compraDe("k-1", prov, yerba.ID, 200_000)
	e.reloj.Avanzar(time.Minute)
	vigentes := func() int {
		l, err := e.svc.Faltantes(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return len(l)
	}
	if r := e.subir(e.comoDueno(), antesDeTodo)[0]; r.Estado != dominio.AnotacionAplicada || vigentes() != 0 {
		t.Errorf("antes de la compra = %+v, vigentes %d", r, vigentes())
	}

	otro := e.normal("Arroz", nil, nil, 100_000)
	antes := e.anotacion("f-2", dominio.AnotacionFaltante, otro.ID)
	if _, _, err := e.svc.AnotarFaltante(e.comoDueno(), otro.ID, dominio.NivelAcabado); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(time.Minute)
	if err := e.svc.QuitarFaltante(e.comoDueno(), otro.ID); err != nil {
		t.Fatal(err)
	}
	if r := e.subir(e.comoDueno(), antes)[0]; r.Estado != dominio.AnotacionAplicada || vigentes() != 0 {
		t.Errorf("antes de «Ya hay» = %+v, vigentes %d", r, vigentes())
	}
	e.reloj.Avanzar(2 * time.Hour)
	if e.subir(e.comoDueno(), e.anotacion("f-3", dominio.AnotacionFaltante, otro.ID)); vigentes() != 1 {
		t.Errorf("después de «Ya hay»: vigentes %d; quiero 1", vigentes())
	}
}

// El envío directo se cortó sin respuesta pero había entrado: la misma clave desde la cola no lo repite. La fecha es la
// del día en que se vio.
func TestAnotaciones_CostoVistoConLaClaveDelEnvioDirecto_RF42(t *testing.T) {
	e := nuevoEntorno(t, true)
	prov, yerba := e.proveedor("Maxiconsumo"), e.yerbaConCosto()
	if _, _, err := e.svc.GuardarCostoVisto(e.comoDueno(), visto("v-1", prov, yerba.ID, 12, 2_640_000)); err != nil {
		t.Fatal(err)
	}
	a := e.anotacion("v-1", dominio.AnotacionCostoVisto, yerba.ID)
	a.ProveedorID, a.UnidadesPorPack, a.PrecioPack = prov, 12, 2_640_000
	e.subir(e.comoDueno(), a)
	if n := e.contar("SELECT count(*) FROM lista_proveedor_carga"); n != 1 {
		t.Errorf("cotizaciones = %d; quiero 1", n)
	}
	a.Clave = "v-2"
	a.Hora = e.reloj.Ahora()
	e.reloj.Avanzar(72 * time.Hour)
	e.subir(e.comoDueno(), a)
	if n := e.contar("SELECT count(*) FROM lista_proveedor_carga WHERE vigencia_desde = '2026-11-30'"); n != 2 {
		t.Errorf("con la fecha en que se vio = %d; quiero 2", n)
	}
}
