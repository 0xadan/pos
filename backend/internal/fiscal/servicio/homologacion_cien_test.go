// Criterio PC-3, RN-10, CP-24, RN-16, RN-19, RF-38, CP-23 @PC-3 (T-PC3-10, tanda B1): 100 comprobantes por el outbox real
// con el WSFE falso detrás del decorador de cortes (semilla fija) y reloj falso. Sin red, sin sleeps largos.
//
// Camino real: ManejadorEmision sobre outbox.Outbox (ProcesarUno), cola por CUIT + PV de Emisor (candado y número en vuelo
// de la base) y ClienteWSFE; la verificación lee de un cliente sobre el falso SIN cortes (la verdad de ARCA).
// Lo único hecho "a mano" es lo que en producción hace el Dueño con PIN: reabrir un RechazadaARCA (Reenviar) con
// Repositorio.VolverAPendiente + publicación del evento en la misma transacción (Servicio.Reenviar pide PIN y tope de receptor,
// ajenos al criterio de esta prueba). El «reinicio» deja un evento EN_PROCESO (el proceso murió con la llamada en vuelo),
// arma Emisor y Outbox nuevos sobre la misma base y llama a RecuperarHuerfanos.
package servicio_test

import (
	"fmt"
	"io"
	"log/slog"
	"sort"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/cortes"
	"pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/adaptadores/sqlite"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/outbox"
)

type cienRes struct {
	esp         []servicio.Esperado
	reg         []cortes.Llamada
	inf         servicio.Informe
	secuencia   []string
	reinicios   int
	procesados  int
	reabiertos  int
	huerfanos   []int
	numeros     map[dominio.Serie][]int64
	sumaPorCUIT map[string]dinero.Centavos
	incidentes  int
	noResueltos int
}

type cienFx struct {
	*fiscaltest.Entorno
	dec    *cortes.WSFE
	cli    *servicio.ClienteWSFE
	emisor *servicio.Emisor
	o      *outbox.Outbox
}

func (c *cienFx) armar() {
	c.emisor = servicio.NuevoEmisor(c.Base, c.Repo, c.cli, c.Reloj).ConPlazo(100 * time.Millisecond)
	c.o = outbox.Nuevo(c.Base, c.Reloj, slog.New(slog.NewTextHandler(io.Discard, nil)))
	servicio.NuevoManejadorEmision(c.emisor).Registrar(c.o)
}

func (c *cienFx) publicar(ids ...int64) {
	c.T.Helper()
	err := c.Base.EnTransaccion(c.Ctx, func(tx db.Ejecutor) error {
		for _, id := range ids {
			if _, err := c.o.Publicar(c.Ctx, tx, servicio.EventoComprobanteEmisionPedida, map[string]int64{"comprobante_id": id}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		c.T.Fatal(err)
	}
}

// reabrirRechazados hace lo del Dueño tras un rechazo: RechazadaARCA -> PendienteCAE y un evento nuevo (RN-19).
func (c *cienFx) reabrirRechazados() int {
	c.T.Helper()
	var ids []int64
	err := c.Base.EnLectura(c.Ctx, func(q db.Ejecutor) error {
		f, err := q.QueryContext(c.Ctx, `SELECT id FROM comprobante_fiscal WHERE estado = 'RechazadaARCA' ORDER BY id`)
		if err != nil {
			return err
		}
		defer f.Close()
		for f.Next() {
			var id int64
			if err := f.Scan(&id); err != nil {
				return err
			}
			ids = append(ids, id)
		}
		return f.Err()
	})
	if err != nil {
		c.T.Fatal(err)
	}
	for _, id := range ids {
		err := c.Base.EnTransaccion(c.Ctx, func(tx db.Ejecutor) error {
			if err := c.Repo.VolverAPendiente(c.Ctx, tx, id, nil, c.Reloj.Ahora()); err != nil {
				return err
			}
			_, err := c.o.Publicar(c.Ctx, tx, servicio.EventoComprobanteEmisionPedida, map[string]int64{"comprobante_id": id})
			return err
		})
		if err != nil {
			c.T.Fatalf("reabrir %d: %v", id, err)
		}
	}
	return len(ids)
}

// reiniciar simula la muerte del proceso con una emisión tomada (de preferencia con número guardado) y el arranque nuevo.
func (c *cienFx) reiniciar() int {
	c.T.Helper()
	c.SQL(`UPDATE outbox SET estado = 'EN_PROCESO' WHERE id = COALESCE(
		(SELECT o.id FROM outbox o JOIN comprobante_fiscal f ON f.id = json_extract(o.payload_json, '$.comprobante_id')
		  WHERE o.estado = 'PENDIENTE' AND f.numero IS NOT NULL AND f.cae IS NULL ORDER BY o.id LIMIT 1),
		(SELECT id FROM outbox WHERE estado = 'PENDIENTE' ORDER BY id LIMIT 1))`)
	c.armar()
	n, err := c.o.RecuperarHuerfanos(c.Ctx)
	if err != nil {
		c.T.Fatalf("RecuperarHuerfanos: %v", err)
	}
	return n
}

func (c *cienFx) abiertos() int {
	return c.Contar(`SELECT count(*) FROM outbox WHERE evento = ? AND estado IN ('PENDIENTE', 'EN_PROCESO')`, servicio.EventoComprobanteEmisionPedida)
}

// drenar procesa hasta que no quede nada abierto; con el reloj falso salta las esperas (serie ocupada, incierto).
func (c *cienFx) drenar(res *cienRes, reiniciarEn map[int]bool) {
	c.T.Helper()
	for iter := 0; iter < 20000; iter++ {
		hubo, err := c.o.ProcesarUno(c.Ctx)
		if err != nil {
			c.T.Fatalf("ProcesarUno: %v", err)
		}
		if hubo {
			res.procesados++
			if reiniciarEn[res.procesados] {
				res.reinicios++
				res.huerfanos = append(res.huerfanos, c.reiniciar())
			}
			continue
		}
		if n := c.reabrirRechazados(); n > 0 {
			res.reabiertos += n
			continue
		}
		if c.abiertos() == 0 {
			return
		}
		c.Reloj.Avanzar(31 * time.Second)
	}
	c.T.Fatal("el outbox no terminó de emitir")
}

// correrCien siembra 2 CUIT (A pv 2, B pv 3) con 40 facturas y 10 NC cada uno y los emite por el outbox.
func correrCien(t *testing.T, plan cortes.Plan, reinicios []int) cienRes {
	t.Helper()
	e := fiscaltest.Nuevo(t)
	for cuit, pv := range map[string]int{fiscaltest.CuitA: 2, fiscaltest.CuitB: 3} {
		e.ConCertificado(cuit)
		e.PuntoVenta(cuit, pv)
	}
	fal := falso.NuevoWSFE()
	c := &cienFx{Entorno: e, dec: cortes.Nuevo(fal, plan)}
	c.cli = servicio.NuevoClienteWSFE(e.Base, e.Repo, e.TA, c.dec)
	verdad := servicio.NuevoClienteWSFE(e.Base, e.Repo, e.TA, fal) // sin cortes: lo que ARCA tiene de verdad
	c.armar()

	esp, err := sqlite.SembrarHomologacion(e.Ctx, e.Base, []sqlite.SerieHomologacion{
		{CUIT: fiscaltest.CuitA, PV: 2, Facturas: 40, NC: 10}, {CUIT: fiscaltest.CuitB, PV: 3, Facturas: 40, NC: 10}}, e.Reloj.Ahora())
	if err != nil {
		t.Fatal(err)
	}
	if len(esp) != 100 {
		t.Fatalf("siembra de %d comprobantes; quiero 100", len(esp))
	}
	inicio := map[dominio.Serie]int64{}
	series := []dominio.Serie{}
	for _, x := range esp {
		s := dominio.Serie{CUIT: x.CUIT, PuntoVenta: x.PV, Tipo: x.Tipo}
		if _, ok := inicio[s]; !ok {
			n, err := verdad.UltimoEnPV(e.Ctx, s.CUIT, s.PuntoVenta, s.Tipo)
			if err != nil {
				t.Fatal(err)
			}
			inicio[s] = n
			series = append(series, s)
		}
	}

	res := cienRes{esp: esp}
	mapa := map[int]bool{}
	for _, r := range reinicios {
		mapa[r] = true
	}
	// Fase 1: las facturas; fase 2: las NC (una NC lleva el número de su factura, que tiene que tener CAE).
	var facturas, ncs []int64
	for _, x := range esp {
		if x.Tipo == 11 {
			facturas = append(facturas, x.ComprobanteID)
		} else {
			ncs = append(ncs, x.ComprobanteID)
		}
	}
	c.publicar(facturas...)
	c.drenar(&res, mapa)
	c.publicar(ncs...)
	c.drenar(&res, mapa)

	res.reg = c.dec.Registro()
	res.inf, err = servicio.VerificarSeries(e.Ctx, e.Base, verdad, esp, res.reg, inicio)
	if err != nil {
		t.Fatalf("VerificarSeries: %v", err)
	}
	res.secuencia = servicio.VerificarSecuencia(res.reg)
	res.numeros = map[dominio.Serie][]int64{}
	res.sumaPorCUIT = map[string]dinero.Centavos{}
	for _, x := range esp {
		var n int64
		var estado string
		err := e.Base.Lector().QueryRowContext(e.Ctx, `SELECT estado, COALESCE(numero, 0) FROM comprobante_fiscal WHERE id = ?`, x.ComprobanteID).Scan(&estado, &n)
		if err != nil {
			t.Fatal(err)
		}
		if estado != "FacturadaCAE" && estado != "AnuladaConNC" && estado != "ConNCParcial" {
			res.noResueltos++
		}
		s := dominio.Serie{CUIT: x.CUIT, PuntoVenta: x.PV, Tipo: x.Tipo}
		res.numeros[s] = append(res.numeros[s], n)
		res.sumaPorCUIT[x.CUIT] += x.Monto
	}
	for _, s := range series {
		sort.Slice(res.numeros[s], func(i, j int) bool { return res.numeros[s][i] < res.numeros[s][j] })
	}
	res.incidentes = strings.Count(e.Logs.String(), "incidente de emisión") +
		e.Contar(`SELECT count(*) FROM outbox WHERE evento = ? AND ultimo_error IS NOT NULL AND ultimo_error <> 'rechazo_arca' AND estado <> 'PROCESADO'`, servicio.EventoComprobanteEmisionPedida)
	return res
}

func contarCortes(reg []cortes.Llamada) map[cortes.Corte]int {
	m := map[cortes.Corte]int{}
	for _, l := range reg {
		if l.Corte != cortes.SinCorte {
			m[l.Corte]++
		}
	}
	return m
}

// Criterio PC-3, RN-10, CP-24, RN-16 (dos CUIT), RN-19, RF-38 (NC), CP-23 "Cien comprobantes con cortes de red".
func TestCien_CortesOutboxCeroDuplicados(t *testing.T) {
	plan := cortes.Plan{Semilla: 20261212, PorCien: map[cortes.Corte]int{
		cortes.PerderRespuesta: 10, cortes.CortarAntes: 10, cortes.Colgar: 6, cortes.RechazarSinEnviar: 6, cortes.TARechazado: 4}}
	res := correrCien(t, plan, []int{25, 75})

	if !res.inf.OK() {
		t.Fatalf("VerificarSeries con cortes: %v", res.inf.Fallas)
	}
	if len(res.secuencia) > 0 {
		t.Fatalf("VerificarSecuencia (reintento a ciegas): %v", res.secuencia)
	}
	if res.noResueltos != 0 || res.incidentes != 0 {
		t.Fatalf("sin resolver %d, incidentes %d; quiero 0 y 0", res.noResueltos, res.incidentes)
	}
	cuentas := contarCortes(res.reg)
	for _, c := range []cortes.Corte{cortes.PerderRespuesta, cortes.CortarAntes, cortes.Colgar, cortes.RechazarSinEnviar, cortes.TARechazado} {
		if cuentas[c] < 3 {
			t.Errorf("el corte %d se aplicó %d veces; quiero al menos 3 (cuentas %v)", c, cuentas[c], cuentas)
		}
	}
	if res.reinicios != 2 || len(res.huerfanos) != 2 || res.huerfanos[0] < 1 || res.huerfanos[1] < 1 {
		t.Errorf("reinicios %d, huérfanos recuperados %v; quiero 2 reinicios que recuperen al menos 1 cada uno", res.reinicios, res.huerfanos)
	}
	if res.reabiertos < 3 {
		t.Errorf("rechazos reabiertos = %d; quiero al menos 3 (RN-19: el número se libera y se vuelve a pedir)", res.reabiertos)
	}
	// Cada serie salió con 1..n sin huecos ni repetidos (RN-10): 40 facturas y 10 NC por CUIT.
	for s, nums := range res.numeros {
		quiero := 40
		if s.Tipo == 13 {
			quiero = 10
		}
		if len(nums) != quiero {
			t.Fatalf("serie %+v con %d comprobantes; quiero %d", s, len(nums), quiero)
		}
		for i, n := range nums {
			if n != int64(i+1) {
				t.Fatalf("serie %+v: números %v; quiero 1..%d sin huecos", s, nums, quiero)
			}
		}
	}
	// Sin tope de reloj real (H2 de la auditoría PC-4): depende de la máquina y de la carga. La corrida acotada
	// la garantiza el timeout de go test; la cantidad de pasos del outbox se verifica arriba con los cortes y la numeración.
}

// Criterio PC-3, RN-10, RN-16: control sin cortes; mismos montos y misma numeración que la corrida con cortes.
func TestCien_SinCortesMismoResultado(t *testing.T) {
	sin := correrCien(t, cortes.Plan{Semilla: 20261212}, nil)
	con := correrCien(t, cortes.Plan{Semilla: 20261212, PorCien: map[cortes.Corte]int{
		cortes.PerderRespuesta: 10, cortes.CortarAntes: 10, cortes.Colgar: 6, cortes.RechazarSinEnviar: 6, cortes.TARechazado: 4}}, []int{25, 75})

	if !sin.inf.OK() || len(sin.secuencia) != 0 || sin.noResueltos != 0 {
		t.Fatalf("control sin cortes: fallas %v, secuencia %v, sin resolver %d", sin.inf.Fallas, sin.secuencia, sin.noResueltos)
	}
	if n := len(contarCortes(sin.reg)); n != 0 {
		t.Fatalf("el control aplicó cortes: %v", contarCortes(sin.reg))
	}
	if sin.reabiertos != 0 {
		t.Errorf("sin cortes no hay rechazos que reabrir: %d", sin.reabiertos)
	}
	if fmt.Sprint(sin.numeros) != fmt.Sprint(con.numeros) {
		t.Errorf("numeración distinta:\nsin cortes %v\ncon cortes %v", sin.numeros, con.numeros)
	}
	if fmt.Sprint(sin.sumaPorCUIT) != fmt.Sprint(con.sumaPorCUIT) {
		t.Errorf("Σ por CUIT distinta: sin cortes %v, con cortes %v", sin.sumaPorCUIT, con.sumaPorCUIT)
	}
}
