// RF-08, RF-21, CP-06 (T-NUE-45): «Esperar transferencia» en el cobro de cuenta.
package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagos "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
)

type transfFalsas struct {
	a        *apiDigital
	pagos    []contabilidaddominio.TransferenciaCC
	err      error
	llamadas int
	// enMP, si está, pasa por el filtro de fechas real de pagos.
	enMP         []pagosdominio.PagoMP
	desde, hasta time.Time // última ventana pedida
	usadas       map[string]bool
	// T-NUE-155: tope de la búsqueda de cobros iguales (0 = el de siempre) y candidatas que esperan al Dueño.
	ticketMax     time.Duration
	esperanElegir []string
	// Corren una sola vez, después de la primera mirada.
	alMirarParecidas, alMirarEleccion func()
}

func (f *transfFalsas) Cuenta(context.Context, db.Ejecutor, int64) error { return nil }

func (f *transfFalsas) Buscar(_ context.Context, _ int64, monto dinero.Centavos, desde, hasta time.Time) ([]contabilidaddominio.TransferenciaCC, error) {
	f.llamadas++
	f.desde, f.hasta = desde, hasta
	if f.enMP != nil {
		var out []contabilidaddominio.TransferenciaCC
		for _, p := range pagosdominio.Candidatas(f.enMP, monto, desde, hasta) {
			out = append(out, contabilidaddominio.TransferenciaCC{ID: p.ID, MontoCentavos: p.Monto, Creado: p.Creado})
		}
		return out, f.err
	}
	return f.pagos, f.err
}

func (f *transfFalsas) Usada(ctx context.Context, q db.Ejecutor, id string) (bool, error) {
	if f.usadas[id] {
		return true, nil
	}
	var n int
	err := q.QueryRowContext(ctx, `SELECT count(*) FROM pago WHERE id_externo = ?`, id).Scan(&n)
	return n > 0, err
}

// Parecidas usa la consulta real de pagos.
func (f *transfFalsas) Parecidas(ctx context.Context, q db.Ejecutor, cuentaID int64, monto dinero.Centavos, desde time.Time, sinUnir bool) ([]contabilidaddominio.TransferenciaParecida, error) {
	ps, err := (&pagossqlite.Repositorio{}).TransferenciasParecidas(ctx, q,
		pagosdominio.BusquedaParecidas{CuentaCobroID: cuentaID, Monto: monto, Desde: desde, SinIDExterno: sinUnir})
	var out []contabilidaddominio.TransferenciaParecida
	for _, p := range ps {
		out = append(out, contabilidaddominio.TransferenciaParecida(p))
	}
	if g := f.alMirarParecidas; g != nil {
		f.alMirarParecidas = nil
		g()
	}
	return out, err
}

func (f *transfFalsas) EsperaEleccion(_ context.Context, _ db.Ejecutor, id string) (bool, error) {
	espera := slices.Contains(f.esperanElegir, id)
	if g := f.alMirarEleccion; g != nil {
		f.alMirarEleccion = nil
		g()
	}
	return espera, nil
}

func (f *transfFalsas) Anotar(context.Context, db.Ejecutor, int64) error { return nil }

func conTransferencias(t *testing.T, integrado bool) (*apiDigital, *transfFalsas) {
	a := nuevaAPIDigital(t)
	f := &transfFalsas{a: a}
	a.svc.ConTransferencias(f, pagos.NuevoControlLimiteMP(), func() servicio.ConfigTransferencia {
		return servicio.ConfigTransferencia{Integrado: integrado, Antes: 3 * time.Minute, Despues: 5 * time.Minute, TicketMax: f.ticketMax}
	})
	return a, f
}

func (a *apiDigital) transferencia(resto string) string {
	return fmt.Sprintf("/api/clientes/%d/transferencia%s", a.cliente, resto)
}

func (a *apiDigital) esperar(clave string, monto int64) respuesta {
	return a.post(a.transferencia(""), fmt.Sprintf(`{"clave_solicitud":%q,"monto_centavos":%d,"cuenta_cobro_id":%d}`, clave, monto, a.cuenta))
}

type esperaJSON struct {
	Espera struct {
		ID         int64  `json:"id"`
		Estado     string `json:"estado"`
		Buscando   bool   `json:"buscando"`
		Aviso      string `json:"aviso"`
		Candidatas []struct {
			ID int64 `json:"id"`
		} `json:"candidatas"`
	} `json:"espera"`
}

func leerEsperaJSON(t *testing.T, r respuesta) esperaJSON {
	t.Helper()
	var e esperaJSON
	if err := json.Unmarshal(r.cuerpo, &e); err != nil {
		t.Fatalf("JSON %s: %v", r.cuerpo, err)
	}
	return e
}

func (a *apiDigital) vuelta() {
	a.t.Helper()
	if err := a.svc.VueltaTransferencias(a.t.Context()); err != nil {
		a.t.Fatal(err)
	}
}

func TestEsperaTransferencia_DetectarYConfirmar(t *testing.T) {
	a, f := conTransferencias(t, true)
	a.vuelta()
	if f.llamadas != 0 {
		t.Fatal("sin esperas no tiene que salir a buscar")
	}
	e := leerEsperaJSON(t, a.esperar("e-1", 500_000).quiere(t, http.StatusCreated))
	if e.Espera.Estado != "EsperandoPago" || !e.Espera.Buscando || len(e.Espera.Candidatas) != 0 {
		t.Fatalf("espera = %+v", e.Espera)
	}
	a.esperar("e-1", 500_000).quiere(t, http.StatusOK)
	if c := a.esperar("e-1", 400_000).quiere(t, http.StatusConflict).codigoError(t); c != "clave_repetida" {
		t.Errorf("código = %s", c)
	}
	if c := a.esperar("e-2", 500_000).quiere(t, http.StatusConflict).codigoError(t); c != "espera_abierta" {
		t.Errorf("código = %s", c)
	}
	if n := a.contar(`SELECT count(*) FROM pago`); n != 0 {
		t.Fatalf("esperar no cobra: %d pagos", n)
	}

	comision := dinero.Centavos(4_950)
	f.pagos = []contabilidaddominio.TransferenciaCC{{ID: 777, MontoCentavos: 500_000, Creado: apertura, E2EFin: "ABC123", ComisionCentavos: &comision}}
	a.vuelta()
	r := a.get(a.transferencia("")).quiere(t, http.StatusOK)
	if strings.Contains(string(r.cuerpo), "comision") {
		t.Errorf("la comisión no sale: %s", r.cuerpo)
	}
	v := leerEsperaJSON(t, r)
	if len(v.Espera.Candidatas) != 1 || v.Espera.Candidatas[0].ID != 777 {
		t.Fatalf("candidatas = %+v", v.Espera.Candidatas)
	}

	confirmar := a.transferencia(fmt.Sprintf("/%d/confirmar", e.Espera.ID))
	if c := a.post(confirmar, `{"pago_mp_id":999}`).quiere(t, http.StatusConflict).codigoError(t); c != "transferencia_no_ofrecida" {
		t.Errorf("código = %s", c)
	}
	a.post(confirmar, `{"pago_mp_id":777}`).quiere(t, http.StatusCreated)
	a.post(confirmar, `{"pago_mp_id":777}`).quiere(t, http.StatusOK)

	for q, quiero := range map[string]int{
		`SELECT count(*) FROM pago WHERE id_externo = 'mp:777' AND aprobado_manual = 0 AND monto_centavos = 500000 AND comision_real_centavos = 4950`: 1,
		`SELECT count(*) FROM pago`:                                                  1,
		`SELECT count(*) FROM movimiento_cc WHERE tipo = 'PAGO'`:                     1,
		`SELECT count(*) FROM outbox WHERE evento = 'CobroCCFacturacionPedida'`:      1,
		`SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_CC_TRANSFERENCIA'`: 1,
		`SELECT count(*) FROM espera_transferencia_cc WHERE estado = 'Aprobado'`:     1,
	} {
		if n := a.contar(q); n != quiero {
			t.Errorf("%s = %d; quiero %d", q, n, quiero)
		}
	}
	// Registro de solo agregado: la espera cerrada no se toca ni se borra.
	for _, q := range []string{`UPDATE espera_transferencia_cc SET monto_centavos = 1`, `DELETE FROM espera_transferencia_cc`} {
		if _, err := a.base.Escritor().ExecContext(t.Context(), q); err == nil {
			t.Errorf("%s: tenía que fallar", q)
		}
	}
	// La misma transferencia ya usada no vuelve a ofrecerse.
	e2 := leerEsperaJSON(t, a.esperar("e-3", 300_000).quiere(t, http.StatusCreated))
	a.vuelta()
	v = leerEsperaJSON(t, a.get(a.transferencia("")))
	if v.Espera.ID != e2.Espera.ID || len(v.Espera.Candidatas) != 0 {
		t.Errorf("candidatas = %+v", v.Espera.Candidatas)
	}
}

// Sin internet o apagado sigue el modo Manual, que cierra la espera abierta.
func TestEsperaTransferencia_CancelarManualYVencer(t *testing.T) {
	a, f := conTransferencias(t, true)
	e := leerEsperaJSON(t, a.esperar("e-1", 500_000).quiere(t, http.StatusCreated))
	cancelar := a.transferencia(fmt.Sprintf("/%d/cancelar", e.Espera.ID))
	a.post(cancelar, `{}`).quiere(t, http.StatusOK)
	a.post(cancelar, `{}`).quiere(t, http.StatusOK)

	a.esperar("e-2", 500_000).quiere(t, http.StatusCreated)
	a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":"m-1","monto_centavos":100000,"medio":"TRANSFERENCIA","cuenta_cobro_id":%d}`, a.cuenta)).
		quiere(t, http.StatusCreated)
	if v := leerEsperaJSON(t, a.get(a.transferencia(""))); v.Espera.Estado != "Cancelado" {
		t.Errorf("el cobro a mano cierra la espera: %+v", v.Espera)
	}

	e = leerEsperaJSON(t, a.esperar("e-3", 500_000).quiere(t, http.StatusCreated))
	a.rel.Avanzar(6 * time.Minute)
	f.llamadas = 0
	a.vuelta()
	v := leerEsperaJSON(t, a.get(a.transferencia("")))
	if f.llamadas != 0 || v.Espera.Buscando || v.Espera.Estado != "EsperandoPago" {
		t.Errorf("vencida: llamadas %d, %+v", f.llamadas, v.Espera)
	}
	a.post(a.transferencia(fmt.Sprintf("/%d/revisar", e.Espera.ID)), `{}`).quiere(t, http.StatusOK)
	if f.llamadas != 1 {
		t.Errorf("revisar busca una vez: %d", f.llamadas)
	}
	a.esperar("e-4", 500_000).quiere(t, http.StatusCreated)
}

func TestEsperaTransferencia_LimiteYApagada(t *testing.T) {
	a, f := conTransferencias(t, true)
	a.esperar("e-1", 500_000).quiere(t, http.StatusCreated)
	f.err = &contabilidaddominio.EsperaMP{Espera: time.Minute}
	a.vuelta()
	a.vuelta()
	if v := leerEsperaJSON(t, a.get(a.transferencia(""))); v.Espera.Aviso != "limite" || f.llamadas != 1 {
		t.Errorf("429: llamadas %d, %+v", f.llamadas, v.Espera)
	}

	b, _ := conTransferencias(t, false)
	if c := b.esperar("e-1", 500_000).quiere(t, http.StatusConflict).codigoError(t); c != "no_disponible" {
		t.Errorf("código = %s", c)
	}
}

// RF-21, ADR 0104: la espera guarda el receptor aunque al abrirla no haya nada para facturar.
func TestEsperaTransferencia_GuardaElReceptorSinNadaFacturable(t *testing.T) {
	a, _ := conTransferencias(t, true)
	f := db.Fecha(apertura)
	for _, q := range []string{
		`INSERT INTO cliente (nombre, doc_nro, limite_centavos, created_at, updated_at) VALUES ('Ana', '30123456', 1000000, '` + f + `', '` + f + `')`,
		`INSERT INTO movimiento_cc (cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
			SELECT (SELECT max(id) FROM cliente), turno_id, usuario_id, 'CARGO', 500000, 1, fecha_hora, created_at FROM movimiento_cc LIMIT 1`,
	} {
		if _, err := a.base.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
	}
	a.cliente = int64(a.contar(`SELECT max(id) FROM cliente`))
	a.esperar("e-rec", 500_000).quiere(t, http.StatusCreated)
	if n := a.contar(`SELECT count(*) FROM espera_transferencia_cc WHERE receptor_doc_nro = '30123456'`); n != 1 {
		t.Fatalf("esperas con receptor = %d; quiero 1", n)
	}
}

// RF-08, RF-21, RN-03, ADR 0102 (I12): «Buscar de nuevo» llega hasta el momento en que se toca, con un tope de 12 h.
func TestEsperaTransferencia_BuscarDeNuevoLlegaHastaAhora(t *testing.T) {
	a, f := conTransferencias(t, true)
	inicio := a.rel.Ahora()
	f.enMP = []pagosdominio.PagoMP{{ID: 707, Monto: 500_000, Creado: inicio.Add(7 * time.Minute)}}
	e := leerEsperaJSON(t, a.esperar("e-1", 500_000).quiere(t, http.StatusCreated))
	revisar := a.transferencia(fmt.Sprintf("/%d/revisar", e.Espera.ID))

	// Antes de vencer, la ventana es la de RN-03.
	a.post(revisar, `{}`).quiere(t, http.StatusOK)
	if !f.desde.Equal(inicio.Add(-3*time.Minute)) || !f.hasta.Equal(inicio.Add(5*time.Minute)) {
		t.Errorf("ventana abierta = %s a %s", f.desde, f.hasta)
	}

	a.rel.Avanzar(12 * time.Minute)
	v := leerEsperaJSON(t, a.post(revisar, `{}`).quiere(t, http.StatusOK))
	if len(v.Espera.Candidatas) != 1 || v.Espera.Candidatas[0].ID != 707 || v.Espera.Estado != "EsperandoPago" {
		t.Fatalf("minuto 12: %+v; quiero la transferencia del minuto 7 para confirmar", v.Espera)
	}
	if !f.desde.Equal(inicio.Add(-3 * time.Minute)) {
		t.Errorf("desde = %s; arranca con la espera", f.desde)
	}

	a.rel.Avanzar(24 * time.Hour)
	a.post(revisar, `{}`).quiere(t, http.StatusOK)
	if !f.hasta.Equal(inicio.Add(12 * time.Hour)) {
		t.Errorf("hasta = %s; quiero el tope de 12 h", f.hasta)
	}
	a.post(a.transferencia(fmt.Sprintf("/%d/confirmar", e.Espera.ID)), `{"pago_mp_id":707}`).quiere(t, http.StatusCreated)
}

// I12: en los 30 s que el poller sigue después de la ventana no borra lo que encontró «Buscar de nuevo».
func TestEsperaTransferencia_ElPollerNoBorraLoEncontradoFueraDeLaVentana(t *testing.T) {
	a, f := conTransferencias(t, true)
	f.enMP = []pagosdominio.PagoMP{{ID: 510, Monto: 500_000, Creado: a.rel.Ahora().Add(5*time.Minute + 10*time.Second)}}
	e := leerEsperaJSON(t, a.esperar("e-1", 500_000).quiere(t, http.StatusCreated))
	a.rel.Avanzar(5*time.Minute + 20*time.Second)
	a.post(a.transferencia(fmt.Sprintf("/%d/revisar", e.Espera.ID)), `{}`).quiere(t, http.StatusOK)
	f.llamadas = 0
	a.vuelta()
	v := leerEsperaJSON(t, a.get(a.transferencia("")))
	if f.llamadas != 1 || len(v.Espera.Candidatas) != 1 || v.Espera.Candidatas[0].ID != 510 {
		t.Errorf("llamadas %d, candidatas %+v", f.llamadas, v.Espera.Candidatas)
	}
}

type avisadorFalso struct{ tipos, datos []string }

func (f *avisadorFalso) Publicar(tipo string, datos any) error {
	b, err := json.Marshal(datos)
	f.tipos, f.datos = append(f.tipos, tipo), append(f.datos, string(b))
	return err
}

// RF-08, RF-20, RF-21, CP-06 (I10): la transferencia que llega con la ventana cerrada se avisa por WebSocket (sin decir de
// quién es), queda en la lista de esperas y figura en la vista previa del Cierre Z hasta que se confirma.
func TestEsperaTransferencia_LoQueLlegaSeAvisaYFiguraEnElCierre(t *testing.T) {
	a, f := conTransferencias(t, true)
	av := &avisadorFalso{}
	a.svc.ConAvisadorEsperas(av)
	lista := func() string { return string(a.get("/api/clientes/transferencias").quiere(t, http.StatusOK).cuerpo) }
	previa := func() string {
		r := a.post("/api/caja/turno/cierre-z/previa", `{"contado_efectivo_centavos":2000000}`).quiere(t, http.StatusOK)
		var p struct {
			Esperas json.RawMessage `json:"esperas_cuenta"`
		}
		if err := json.Unmarshal(r.cuerpo, &p); err != nil {
			t.Fatal(err)
		}
		return `{"esperas":` + string(p.Esperas) + `}`
	}
	quiere := func(momento, quiero string) {
		t.Helper()
		for nombre, tengo := range map[string]string{"lista": lista(), "previa": previa()} {
			if strings.TrimSpace(tengo) != quiero {
				t.Errorf("%s, %s = %s; quiero %s", momento, nombre, tengo, quiero)
			}
		}
	}
	nada := `{"esperas":[]}`
	quiere("sin esperas", nada)

	e := leerEsperaJSON(t, a.esperar("e-1", 500_000).quiere(t, http.StatusCreated))
	var nombre string
	if err := a.base.Escritor().QueryRowContext(t.Context(), `SELECT nombre FROM cliente WHERE id = ?`, a.cliente).Scan(&nombre); err != nil {
		t.Fatal(err)
	}
	fila := func(llego bool) string {
		return fmt.Sprintf(`{"esperas":[{"espera_id":%d,"cliente_id":%d,"cliente_nombre":%q,"monto_centavos":500000,"llego":%t}]}`,
			e.Espera.ID, a.cliente, nombre, llego)
	}
	a.vuelta()
	if len(av.tipos) != 0 {
		t.Errorf("todavía no llegó nada: %v", av.tipos)
	}
	quiere("esperando", fila(false))

	f.pagos = []contabilidaddominio.TransferenciaCC{{ID: 777, MontoCentavos: 500_000, Creado: apertura}}
	a.vuelta()
	a.vuelta() // la misma no se avisa dos veces
	if len(av.tipos) != 1 || av.tipos[0] != "esperas_cuenta_cambio" || av.datos[0] != "{}" {
		t.Fatalf("avisos = %v %v", av.tipos, av.datos)
	}
	// Con la ventana de búsqueda vencida sigue a la vista.
	a.rel.Avanzar(time.Hour)
	quiere("llegó", fila(true))

	a.post(a.transferencia(fmt.Sprintf("/%d/confirmar", e.Espera.ID)), `{"pago_mp_id":777}`).quiere(t, http.StatusCreated)
	quiere("confirmada", nada)
}

// I10, RN-12: si esa transferencia se usó en otro cobro, la espera deja de decir que llegó.
func TestEsperaTransferencia_LaUsadaEnOtroCobroNoFiguraComoLlegada(t *testing.T) {
	a, f := conTransferencias(t, true)
	a.esperar("e-1", 500_000).quiere(t, http.StatusCreated)
	f.pagos = []contabilidaddominio.TransferenciaCC{{ID: 777, MontoCentavos: 500_000, Creado: apertura}}
	a.vuelta()
	f.usadas = map[string]bool{"mp:777": true}
	if r := a.get("/api/clientes/transferencias").quiere(t, http.StatusOK); !strings.Contains(string(r.cuerpo), `"llego":false`) {
		t.Errorf("lista = %s", r.cuerpo)
	}
}
