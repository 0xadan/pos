// RF-97, CP-116, RF-19, RN-21 @AND-3 (T-AND3-05): contar no mueve el stock; aplicar, con el PIN del Dueño, deja un ajuste
// por cada diferencia.
package servicio_test

import (
	"context"
	"testing"

	"pos/backend/internal/catalogo/adaptadores/sqlite"
	catusuarios "pos/backend/internal/catalogo/adaptadores/usuarios"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const pinConteo = "739154"

type entornoConteo struct {
	*entorno
	c           *servicio.Conteos
	usu         *usuarios.Servicio
	ana         int64
	yerba, sal  int64
	jamon       int64
	comoCajera  context.Context
	comoElDueno context.Context
}

// La yerba tiene 14, la sal 6 y el jamón 2,350 kg.
func entornoDeConteo(t *testing.T) *entornoConteo {
	t.Helper()
	e := armar(t, sinDueno, servicio.Acciones())
	aud := auditoria.NuevoServicio(e.reloj, e.base, append(servicio.Acciones(), usuarios.Acciones()...)...)
	h := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	usu := usuarios.NuevoServicio(e.base, e.reloj, h, aud)
	d, _, err := usu.AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	e.dueno = d.ID
	if err := usu.FijarPINDueno(t.Context(), pinConteo, e.caja); err != nil {
		t.Fatal(err)
	}
	e.svc = servicio.Nuevo(e.base, sqlite.NuevoRepositorio(e.base), e.reloj, aud)
	e.global(true)
	x := &entornoConteo{entorno: e, c: servicio.NuevosConteos(e.svc, catusuarios.Nuevo(usu)), usu: usu, ana: e.usuario("Ana", "CAJERO")}
	x.yerba, x.sal = e.normal("Yerba Playadito 1 kg", nil, nil, 485_000).ID, e.normal("Sal fina 500 g", nil, nil, 90_000).ID
	x.jamon = e.crear(e.jamon()).ID
	x.comoCajera, x.comoElDueno = e.ctxOp(operador.RolCajero, x.ana, false), e.ctxDuenoVerificado()
	for id, hay := range map[int64]dinero.Milesimas{x.yerba: 14_000, x.sal: 6_000, x.jamon: 2_350} {
		e.marcarControl(id)
		x.aMano(id, 0, hay)
	}
	return x
}

func (e *entornoConteo) aMano(producto int64, antes, despues dinero.Milesimas) {
	e.t.Helper()
	if _, _, err := e.svc.AjustarStock(e.comoElDueno, producto, servicio.PedidoAjusteStock{ClaveSolicitud: "mano-" + e.clave(),
		StockAnteriorMilesimas: antes, StockNuevoMilesimas: despues, Motivo: "Prueba"}); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entornoConteo) clave() string {
	return cifradoCorto(e.contar("SELECT count(*) FROM movimiento_stock"))
}

func cifradoCorto(n int) string { return string(rune('a'+n%26)) + string(rune('a'+n/26)) }

// vender descuenta como una venta, sin pasar por la caja.
func (e *entornoConteo) vender(producto int64, cantidad dinero.Milesimas) {
	e.t.Helper()
	if err := e.svc.DescontarMermaTx(e.comoCajera, e.base.Escritor(), int64(1000+e.contar("SELECT count(*) FROM movimiento_stock")), producto, "Rotura", cantidad); err != nil {
		e.t.Fatal(err)
	}
}

func (e *entornoConteo) anotar(clave string, producto int64, modo dominio.ModoConteo, cantidad dinero.Milesimas) error {
	return e.c.Anotar(e.comoCajera, servicio.PedidoConteo{Clave: clave, ProductoID: producto, Modo: modo, Cantidad: cantidad})
}

func (e *entornoConteo) bien(clave string, producto int64, modo dominio.ModoConteo, cantidad dinero.Milesimas) {
	e.t.Helper()
	if err := e.anotar(clave, producto, modo, cantidad); err != nil {
		e.t.Fatalf("%s: %v", clave, err)
	}
}

func (e *entornoConteo) vista() servicio.VistaConteo {
	e.t.Helper()
	v, err := e.c.Ver(e.comoCajera)
	if err != nil {
		e.t.Fatal(err)
	}
	return v
}

func (e *entornoConteo) aplicar(ctx context.Context, pin registro.Secreto) (int, error) {
	e.t.Helper()
	v := e.vista()
	if v.Conteo == nil {
		e.t.Fatal("no hay conteo abierto")
	}
	return e.c.Aplicar(ctx, v.Conteo.ID, v.Hasta, pin)
}

func quiereCod(t *testing.T, que string, err error, codigo string) {
	t.Helper()
	if codErr(err) != codigo {
		t.Errorf("%s = %v; quiero %s", que, err, codigo)
	}
}

// CP-116: sin aplicar no cambia; sin PIN o con otro PIN, tampoco; con el PIN queda un ajuste por la diferencia.
func TestConteo_AplicarConPIN_CP116(t *testing.T) {
	e := entornoDeConteo(t)
	antes := e.contar("SELECT count(*) FROM movimiento_stock")
	e.bien("c-1", e.yerba, dominio.ConteoContar, 14_000)
	e.bien("c-2", e.sal, dominio.ConteoContar, 4_000)
	v := e.vista()
	if v.Conteo.Empezo != "Ana" || len(v.Renglones) != 2 || v.Renglones[0].ProductoID != e.sal || v.Renglones[0].Diferencia() != -2_000 ||
		v.Renglones[1].Diferencia() != 0 || !v.UltimoAplicado.IsZero() {
		t.Fatalf("vista = %+v %+v", v.Conteo, v)
	}
	sinTocar := func(que string) {
		t.Helper()
		if s, n := e.saldo(e.sal), e.contar("SELECT count(*) FROM movimiento_stock"); s != 6_000 || n != antes {
			t.Errorf("%s: sal = %d, movimientos = %d; quiero 6000 y %d", que, s, n, antes)
		}
	}
	sinTocar("sin aplicar")
	_, err := e.aplicar(e.comoCajera, "")
	quiereCod(t, "sin PIN", err, "pin_requerido")
	_, err = e.aplicar(e.comoCajera, "000000")
	quiereCod(t, "otro PIN", err, "pin_incorrecto")
	sinTocar("PIN rechazado")

	id := v.Conteo.ID
	n, err := e.aplicar(e.comoCajera, pinConteo)
	if err != nil || n != 1 {
		t.Fatalf("aplicar = %d, %v; quiero 1 ajuste", n, err)
	}
	ms := e.movimientos(e.sal)
	m := ms[len(ms)-1]
	if e.saldo(e.sal) != 4_000 || m.tipo != "AJUSTE" || m.delta != -2_000 || m.anterior != 6_000 || m.nuevo != 4_000 || *m.motivo != "Conteo" || m.usuario != e.ana {
		t.Errorf("ajuste de la sal = %+v, saldo %d", m, e.saldo(e.sal))
	}
	if e.saldo(e.yerba) != 14_000 || e.contar("SELECT count(*) FROM movimiento_stock") != antes+1 {
		t.Error("ajustó un producto sin diferencia")
	}
	// RN-21: quién, quién autorizó y qué cambió.
	for q, args := range map[string][]any{
		`SELECT count(*) FROM log_auditoria WHERE accion = 'AJUSTE_STOCK' AND entidad_id = ? AND usuario_id = ? AND autorizado_por = ?
			AND json_extract(detalle_json, '$.antes') = '6 u.' AND json_extract(detalle_json, '$.despues') = '4 u.'`: {e.sal, e.ana, e.dueno},
		`SELECT count(*) FROM log_auditoria WHERE accion = 'CONTEO_STOCK_APLICADO' AND entidad_id = ? AND usuario_id = ? AND autorizado_por = ?
			AND json_extract(detalle_json, '$.contados') = 2 AND json_extract(detalle_json, '$.ajustes') = 1`: {id, e.ana, e.dueno},
		"SELECT count(*) FROM conteo_stock WHERE id = ? AND cierre = 'APLICADO' AND cerrado_por = ? AND autorizado_por = ?": {id, e.ana, e.dueno},
	} {
		if n := e.contar(q, args...); n != 1 {
			t.Errorf("%s = %d; quiero 1", q, n)
		}
	}
	// Se perdió la respuesta y se manda de nuevo: contesta lo mismo, sin PIN y sin ajustar otra vez.
	if n, err := e.c.Aplicar(e.comoCajera, id, v.Hasta, ""); err != nil || n != 1 || e.saldo(e.sal) != 4_000 {
		t.Errorf("repetido = %d, %v, saldo %d", n, err, e.saldo(e.sal))
	}
	if v := e.vista(); v.Conteo != nil || v.UltimoAplicado.IsZero() {
		t.Errorf("después de aplicar = %+v", v)
	}
	quiereCod(t, "descartar uno aplicado", e.c.Descartar(e.comoCajera, id, 0), "conteo_cerrado")
}

// RN-21: operando el Dueño, su PIN ya está puesto.
func TestConteo_ElDuenoNoRepiteElPIN_RN21(t *testing.T) {
	e := entornoDeConteo(t)
	e.usu.RecordarVerificacion(e.caja, e.dueno)
	e.bien("c-1", e.yerba, dominio.ConteoContar, 15_000)
	// Con el Dueño ya verificado en ese aparato, un cajero lo necesita igual.
	_, err := e.aplicar(e.comoCajera, "")
	quiereCod(t, "la cajera sin PIN", err, "pin_requerido")
	if n, err := e.aplicar(e.comoElDueno, ""); err != nil || n != 1 || e.saldo(e.yerba) != 15_000 {
		t.Errorf("aplicar = %d, %v, saldo %d", n, err, e.saldo(e.yerba))
	}
}

// RF-97: lo que se vende entre contar y aplicar no se pierde.
func TestConteo_SeVendeEnElMedio_RF97(t *testing.T) {
	e := entornoDeConteo(t)
	e.bien("c-1", e.yerba, dominio.ConteoContar, 12_000) // faltan 2
	e.bien("c-2", e.jamon, dominio.ConteoContar, 2_500)  // sobran 150 g
	e.vender(e.yerba, 3_000)
	// Una más en el depósito: corrige la misma cuenta, contra los 14 de entonces.
	e.bien("c-3", e.yerba, dominio.ConteoSumar, 1_000)
	r := e.vista().Renglones[0]
	if r.ProductoID != e.yerba || r.Contado != 13_000 || r.Sistema != 14_000 || r.Estado != dominio.RenglonConteoBien {
		t.Fatalf("yerba = %+v", r)
	}
	if n, err := e.aplicar(e.comoCajera, pinConteo); err != nil || n != 2 {
		t.Fatalf("aplicar = %d, %v", n, err)
	}
	if y, j := e.saldo(e.yerba), e.saldo(e.jamon); y != 10_000 || j != 2_500 {
		t.Errorf("yerba = %d (quiero 11 − 1 = 10000), jamón = %d (quiero 2500)", y, j)
	}
}

// RF-97: contarlo de nuevo compara con el stock de ahora.
func TestConteo_ContarDeNuevo_RF97(t *testing.T) {
	e := entornoDeConteo(t)
	e.bien("c-1", e.yerba, dominio.ConteoContar, 12_000)
	e.vender(e.yerba, 3_000)
	e.bien("c-2", e.yerba, dominio.ConteoContar, 11_000)
	if rs := e.vista().Renglones; len(rs) != 1 || rs[0].Diferencia() != 0 || rs[0].Sistema != 11_000 {
		t.Errorf("renglones = %+v", rs)
	}
}

// RF-97 RF-19: con el stock corregido a mano después de contarlo, la diferencia vieja lo rompería.
func TestConteo_CorregidoAMano_RF97(t *testing.T) {
	e := entornoDeConteo(t)
	e.bien("c-1", e.sal, dominio.ConteoContar, 4_000)
	e.aMano(e.sal, 6_000, 4_000)
	if r := e.vista().Renglones[0]; r.Estado != dominio.RenglonConteoDeNuevo {
		t.Fatalf("estado = %s", r.Estado)
	}
	if p, err := e.c.Producto(e.comoCajera, e.sal); err != nil || !p.DeNuevo || p.Sistema != 4_000 || p.Contado == nil {
		t.Errorf("producto = %+v, %v", p, err)
	}
	// Sumarle uno no lo arregla.
	e.bien("c-2", e.sal, dominio.ConteoSumar, 1_000)
	_, err := e.aplicar(e.comoCajera, pinConteo)
	quiereCod(t, "aplicar", err, "conteo_contar_de_nuevo")
	if e.saldo(e.sal) != 4_000 {
		t.Errorf("saldo = %d", e.saldo(e.sal))
	}
	e.bien("c-3", e.sal, dominio.ConteoContar, 5_000)
	if n, err := e.aplicar(e.comoCajera, pinConteo); err != nil || n != 1 || e.saldo(e.sal) != 5_000 {
		t.Errorf("contado de nuevo = %d, %v, saldo %d", n, err, e.saldo(e.sal))
	}
}

// RNF-08: repetir un envío no anota dos veces, tampoco si en el medio anotó otro celular.
func TestConteo_ClaveRepetida_RF97(t *testing.T) {
	e := entornoDeConteo(t)
	e.bien("c-1", e.yerba, dominio.ConteoContar, 10_000)
	e.bien("c-2", e.yerba, dominio.ConteoSumar, 1_000)
	e.bien("c-3", e.yerba, dominio.ConteoSumar, 2_000)
	e.bien("c-2", e.yerba, dominio.ConteoSumar, 1_000)
	if r := e.vista().Renglones[0]; r.Contado != 13_000 {
		t.Errorf("contado = %d; quiero 13000", r.Contado)
	}
	quiereCod(t, "misma clave, otra cantidad", e.anotar("c-2", e.yerba, dominio.ConteoSumar, 5_000), "clave_repetida")
	quiereCod(t, "misma clave, otro producto", e.anotar("c-2", e.sal, dominio.ConteoSumar, 1_000), "clave_repetida")
	quiereCod(t, "misma clave, otro modo", e.anotar("c-2", e.yerba, dominio.ConteoContar, 1_000), "clave_repetida")
}

// RF-97: se aplica lo que se vio; lo que contó otro después se mira antes.
func TestConteo_CambioDesdeOtroCelular_RF97(t *testing.T) {
	e := entornoDeConteo(t)
	e.bien("c-1", e.yerba, dominio.ConteoContar, 10_000)
	v := e.vista()
	e.bien("c-2", e.sal, dominio.ConteoContar, 0)
	_, err := e.c.Aplicar(e.comoCajera, v.Conteo.ID, v.Hasta, pinConteo)
	quiereCod(t, "aplicar lo viejo", err, "conteo_cambio")
	if e.saldo(e.yerba) != 14_000 {
		t.Errorf("yerba = %d", e.saldo(e.yerba))
	}
	// Sacar también cambia lo que se vio.
	v = e.vista()
	e.bien("c-3", e.sal, dominio.ConteoSacar, 0)
	_, err = e.c.Aplicar(e.comoCajera, v.Conteo.ID, v.Hasta, pinConteo)
	quiereCod(t, "aplicar tras sacar", err, "conteo_cambio")
	if n, err := e.aplicar(e.comoCajera, pinConteo); err != nil || n != 1 || e.saldo(e.sal) != 6_000 {
		t.Errorf("aplicar = %d, %v, sal %d", n, err, e.saldo(e.sal))
	}
}

// CP-116: varios que aplican a la vez dejan un solo ajuste y reciben lo mismo.
func TestConteo_AplicarALaVez_CP116(t *testing.T) {
	e := entornoDeConteo(t)
	e.bien("c-1", e.yerba, dominio.ConteoContar, 10_000)
	v := e.vista()
	type salida struct {
		n   int
		err error
	}
	salidas := make(chan salida, 6)
	for range cap(salidas) {
		go func() {
			n, err := e.c.Aplicar(e.comoCajera, v.Conteo.ID, v.Hasta, pinConteo)
			salidas <- salida{n, err}
		}()
	}
	for range cap(salidas) {
		if s := <-salidas; s.err != nil || s.n != 1 {
			t.Errorf("aplicar a la vez = %d, %v; quiero 1", s.n, s.err)
		}
	}
	if e.saldo(e.yerba) != 10_000 {
		t.Errorf("yerba = %d; quiero 10000", e.saldo(e.yerba))
	}
}

// RF-97: se descarta sin tocar nada, y el siguiente empieza de cero.
func TestConteo_Descartar_RF97(t *testing.T) {
	e := entornoDeConteo(t)
	e.bien("c-1", e.yerba, dominio.ConteoContar, 1_000)
	viejo, visto := e.vista().Conteo.ID, e.vista().Hasta
	e.bien("c-1b", e.sal, dominio.ConteoContar, 2_000)
	quiereCod(t, "descartar lo que no se vio", e.c.Descartar(e.comoCajera, viejo, visto), "conteo_cambio")
	visto = e.vista().Hasta
	for range 2 {
		if err := e.c.Descartar(e.comoCajera, viejo, visto); err != nil {
			t.Fatal(err)
		}
	}
	if v := e.vista(); v.Conteo != nil || !v.UltimoAplicado.IsZero() || e.saldo(e.yerba) != 14_000 {
		t.Errorf("tras descartar = %+v, saldo %d", v, e.saldo(e.yerba))
	}
	_, err := e.c.Aplicar(e.comoCajera, viejo, 1, pinConteo)
	quiereCod(t, "aplicar uno descartado", err, "conteo_cerrado")
	// Un celular que todavía lo ve no empieza otro sin saberlo.
	quiereCod(t, "anotar en uno cerrado", e.c.Anotar(e.comoCajera, servicio.PedidoConteo{Clave: "c-2", ConteoID: viejo, ProductoID: e.sal,
		Modo: dominio.ConteoContar, Cantidad: 1_000}), "conteo_cerrado")
	e.bien("c-3", e.sal, dominio.ConteoContar, 6_000)
	if v := e.vista(); v.Conteo == nil || v.Conteo.ID == viejo || len(v.Renglones) != 1 {
		t.Errorf("el siguiente = %+v", v)
	}
	quiereCod(t, "uno que no hay", e.c.Descartar(e.comoCajera, 999, 0), "no_existe")
}

func TestConteo_LoQueNoSirve_RF97(t *testing.T) {
	e := entornoDeConteo(t)
	suelto := e.normal("Caramelo", nil, nil, 5_000).ID
	quiereCod(t, "sumar sin conteo", e.anotar("n-1", e.yerba, dominio.ConteoSumar, 1_000), "conteo_sin_contar")
	quiereCod(t, "no controla stock", e.anotar("n-2", suelto, dominio.ConteoContar, 1_000), "stock_no_controlado")
	quiereCod(t, "no hay ese producto", e.anotar("n-3", 999_999, dominio.ConteoContar, 1_000), "no_existe")
	quiereCod(t, "negativo", e.anotar("n-4", e.yerba, dominio.ConteoContar, -1_000), "datos_invalidos")
	quiereCod(t, "media unidad", e.anotar("n-5", e.yerba, dominio.ConteoContar, 1_500), "datos_invalidos")
	quiereCod(t, "pasa el tope", e.anotar("n-6", e.yerba, dominio.ConteoContar, 1_000_001_000), "datos_invalidos")
	quiereCod(t, "otro modo", e.anotar("n-7", e.yerba, "PISAR", 1_000), "datos_invalidos")
	quiereCod(t, "sin clave", e.anotar("", e.yerba, dominio.ConteoContar, 1_000), "datos_invalidos")
	if n := e.contar("SELECT count(*) FROM conteo_stock"); n != 0 {
		t.Errorf("conteos = %d; un rechazo no empieza ninguno", n)
	}
	e.bien("s-1", e.yerba, dominio.ConteoContar, 1_000)
	quiereCod(t, "queda en menos de cero", e.anotar("n-8", e.yerba, dominio.ConteoSumar, -2_000), "datos_invalidos")
	quiereCod(t, "sumar el que no está", e.anotar("n-9", e.sal, dominio.ConteoSumar, 1_000), "conteo_sin_contar")
	e.bien("s-2", e.yerba, dominio.ConteoSacar, 0)
	quiereCod(t, "sumar el que se sacó", e.anotar("n-10", e.yerba, dominio.ConteoSumar, 1_000), "conteo_sin_contar")
	_, err := e.aplicar(e.comoCajera, pinConteo)
	quiereCod(t, "aplicar vacío", err, "conteo_vacio")
}

// RF-19: lo que dejó de controlar stock se saltea y no traba lo demás.
func TestConteo_DejoDeControlar_RF97(t *testing.T) {
	e := entornoDeConteo(t)
	e.bien("c-1", e.yerba, dominio.ConteoContar, 10_000)
	e.bien("c-2", e.sal, dominio.ConteoContar, 7_000)
	if _, err := e.base.Escritor().Exec("UPDATE producto SET controla_stock = 0 WHERE id = ?", e.yerba); err != nil {
		t.Fatal(err)
	}
	if r := e.vista().Renglones[1]; r.ProductoID != e.yerba || r.Estado != dominio.RenglonConteoNoControla {
		t.Errorf("yerba = %+v", r)
	}
	if n, err := e.aplicar(e.comoCajera, pinConteo); err != nil || n != 1 || e.saldo(e.yerba) != 14_000 || e.saldo(e.sal) != 7_000 {
		t.Errorf("aplicar = %d, %v, yerba %d, sal %d", n, err, e.saldo(e.yerba), e.saldo(e.sal))
	}
	e.global(false)
	if v := e.vista(); v.StockPrendido {
		t.Error("con el control apagado dice que está prendido")
	}
	quiereCod(t, "control apagado", e.anotar("c-3", e.sal, dominio.ConteoContar, 1_000), "stock_no_controlado")
}
