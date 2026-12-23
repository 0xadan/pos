// T-DIS-06 («Reintentar ahora» de Facturación pendiente), RN-10, RN-19, ADR 0039, ADR 0043, ADR 0045: ReintentarAhora solo
// adelanta el ComprobanteEmisionPedida abierto de un comprobante PendienteCAE no vencido. El reintento pasa por Emitir,
// que consulta FECompConsultar antes de reenviar un número guardado: nunca reenvía a ciegas. Una serie trabada, un
// vencido o un rechazado siguen pidiendo su acción con PIN (Destrabar, Reenviar). Sin cambio de estado: sin PIN ni
// auditoría.
package servicio_test

import (
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
)

// eventoEmision mete el ComprobanteEmisionPedida del comprobante con el estado y la próxima vez dados, como lo deja el
// outbox tras su décima falla (espera de 10 min): con proximo a 5 min, el último intento fue hace 5 min.
func (c *ct) eventoEmision(id int64, estado string, proximo time.Time) int64 {
	c.T.Helper()
	return c.eventoEmisionCon(id, estado, proximo, 10, "arca_incierto")
}

// eventoEmisionCon deja intentos y ultimo_error a elección ("" = NULL, como tras SeguirEn por serie ocupada).
func (c *ct) eventoEmisionCon(id int64, estado string, proximo time.Time, intentos int, ultimoError string) int64 {
	c.T.Helper()
	ahora := db.Fecha(c.Reloj.Ahora())
	var ue any
	if ultimoError != "" {
		ue = ultimoError
	}
	r, err := c.Base.Escritor().ExecContext(c.Ctx, `INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento,
		ultimo_error, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`, servicio.EventoComprobanteEmisionPedida,
		fmt.Sprintf(`{"comprobante_id":%d}`, id), estado, intentos, db.Fecha(proximo), ue, ahora)
	if err != nil {
		c.T.Fatal(err)
	}
	ev, _ := r.LastInsertId()
	return ev
}

func (c *ct) proximoDe(ev int64) string {
	c.T.Helper()
	var p string
	if err := c.Base.Lector().QueryRowContext(c.Ctx, `SELECT proximo_intento FROM outbox WHERE id = ?`, ev).Scan(&p); err != nil {
		c.T.Fatal(err)
	}
	return p
}

func (c *ct) auditadas() int {
	c.T.Helper()
	return c.Contar(`SELECT count(*) FROM log_auditoria`)
}

// ARCA lo emitió y se perdió la respuesta: «Reintentar ahora» adelanta el evento y Emitir consulta y adopta el CAE sin
// volver a pedirlo.
func TestReintentarAhora_ConsultaAntesDeReenviar(t *testing.T) {
	c := nuevoCt(t)
	id := c.perdido()
	ev := c.eventoEmision(id, "PENDIENTE", c.Reloj.Ahora().Add(5*time.Minute))
	if pc := buscar(c.pendientes(), id); pc == nil || !pc.Reintentable {
		t.Fatalf("en trámite con evento esperando = %+v; quiero reintentable", pc)
	}
	c.nadaPendiente() // la espera todavía no venció
	solicitudes, auditadas := c.esp.nSolicitudes(), c.auditadas()

	res, err := c.svc.ReintentarAhora(c.Ctx, id)
	if err != nil || res != servicio.ReintentoAdelantado {
		t.Fatalf("ReintentarAhora = (%v, %v); quiero (%s, nil)", res, err, servicio.ReintentoAdelantado)
	}
	if got := c.proximoDe(ev); got != db.Fecha(c.Reloj.Ahora()) {
		t.Errorf("proximo_intento = %s; quiero ahora", got)
	}
	c.procesar()
	c.exigirEstado(id, "FacturadaCAE")
	if n := c.esp.nSolicitudes(); n != solicitudes {
		t.Errorf("FECAESolicitar = %d; quiero %d (consultó y adoptó, no reenvió)", n, solicitudes)
	}
	if n := c.emisionesDe(id); n != 1 {
		t.Errorf("eventos de emisión = %d; quiero 1 (no publica otro)", n)
	}
	if n := c.auditadas(); n != auditadas {
		t.Errorf("log_auditoria = %d filas; quiero %d (sin cambio de estado no se audita)", n, auditadas)
	}
}

// ARCA no lo tiene y el último es N−1: el reintento adelantado reenvía el mismo número (ADR 0039 §4).
func TestReintentarAhora_InciertoReenviaMismoNumero(t *testing.T) {
	c := nuevoCt(t)
	id := c.incierto()
	numero := *c.fila(id).Numero
	c.eventoEmision(id, "PENDIENTE", c.Reloj.Ahora().Add(5*time.Minute))
	if res, err := c.svc.ReintentarAhora(c.Ctx, id); err != nil || res != servicio.ReintentoAdelantado {
		t.Fatalf("ReintentarAhora = (%v, %v)", res, err)
	}
	c.procesar()
	f := c.fila(id)
	if f.Estado != "FacturadaCAE" || f.Numero == nil || *f.Numero != numero {
		t.Errorf("después = %+v; quiero FacturadaCAE con el número %d", f, numero)
	}
}

// Evento tomado por el worker o ya vencido: no hay nada que adelantar, se informa EN_CURSO sin tocar nada.
func TestReintentarAhora_EnCurso(t *testing.T) {
	for _, caso := range []struct {
		nombre string
		estado string
		espera time.Duration
	}{
		{"en proceso", "EN_PROCESO", 0},
		{"pendiente que ya le toca", "PENDIENTE", 0},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			c := nuevoCt(t)
			id := c.incierto()
			ev := c.eventoEmision(id, caso.estado, c.Reloj.Ahora().Add(caso.espera))
			antes := c.proximoDe(ev)
			res, err := c.svc.ReintentarAhora(c.Ctx, id)
			if err != nil || res != servicio.ReintentoEnCurso {
				t.Fatalf("ReintentarAhora = (%v, %v); quiero (%s, nil)", res, err, servicio.ReintentoEnCurso)
			}
			if got := c.proximoDe(ev); got != antes {
				t.Errorf("proximo_intento = %s; quiero %s sin cambios", got, antes)
			}
		})
	}
}

// Revisión F4 (fiscal): no se adelanta si el último intento fue hace menos de 30 s (muchos clics no gastan los
// intentos del outbox ni golpean a ARCA). El último intento sale de proximo_intento menos la espera que puso el outbox:
// Espera(intentos) tras una falla, EsperaSerieOcupada tras «serie ocupada» (SeguirEn, sin ultimo_error).
func TestReintentarAhora_UltimoIntentoReciente(t *testing.T) {
	for _, caso := range []struct {
		nombre   string
		intentos int
		error    string
		hace     time.Duration // hace cuánto fue el último intento
		quiero   servicio.ResultadoReintento
	}{
		{"falló hace 10 s", 10, "arca_incierto", 10 * time.Second, servicio.ReintentoEnCurso},
		{"falló hace 29 s", 10, "arca_incierto", 29 * time.Second, servicio.ReintentoEnCurso},
		{"falló hace 30 s", 10, "arca_incierto", 30 * time.Second, servicio.ReintentoAdelantado},
		{"quinta falla hace 31 s (espera 32 s)", 5, "arca_incierto", 31 * time.Second, servicio.ReintentoAdelantado},
		{"tercera falla hace 3 s (espera 8 s)", 3, "arca_incierto", 3 * time.Second, servicio.ReintentoEnCurso},
		{"serie ocupada hace 10 s", 0, "", 10 * time.Second, servicio.ReintentoEnCurso},
	} {
		t.Run(caso.nombre, func(t *testing.T) {
			c := nuevoCt(t)
			id := c.incierto()
			espera := servicio.EsperaSerieOcupada
			if caso.error != "" {
				espera = outbox.Espera(caso.intentos)
			}
			ev := c.eventoEmisionCon(id, "PENDIENTE", c.Reloj.Ahora().Add(espera-caso.hace), caso.intentos, caso.error)
			antes := c.proximoDe(ev)
			res, err := c.svc.ReintentarAhora(c.Ctx, id)
			if err != nil || res != caso.quiero {
				t.Fatalf("ReintentarAhora = (%v, %v); quiero (%s, nil)", res, err, caso.quiero)
			}
			if caso.quiero == servicio.ReintentoEnCurso {
				if got := c.proximoDe(ev); got != antes {
					t.Errorf("proximo_intento = %s; quiero %s sin cambios", got, antes)
				}
			} else if got := c.proximoDe(ev); got != db.Fecha(c.Reloj.Ahora()) {
				t.Errorf("proximo_intento = %s; quiero ahora", got)
			}
		})
	}
}

// Lo que no es seguro reintentar: 409 con su código; nada se publica, nada se adelanta, nada se audita.
func TestReintentarAhora_NoPermitido(t *testing.T) {
	c := nuevoCt(t)
	rechazado := c.rechazado(dniBueno)
	// Facturado en otra serie (CUIT B): ARCA lo emitió, se perdió la respuesta y el evento lo resolvió.
	facturado := c.NuevoComprobante(cuitB, fiscaltest.DatosComprobante{Monto: 150000, DocTipo: 96, DocNro: dniBueno})
	c.w.PerderRespuestaVeces = 1
	esperarError(t, c.emi.Emitir(c.Ctx, facturado), dominio.ErrResultadoIncierto)
	c.eventoEmision(facturado, "PENDIENTE", c.Reloj.Ahora())
	c.procesar()
	c.exigirEstado(facturado, "FacturadaCAE")
	trabado := c.nuevo(0, 0) // PendienteCAE sin evento abierto: serie trabada (ADR 0045 §3)
	vencido := c.incierto()
	evVencido := c.eventoEmision(vencido, "PENDIENTE", c.Reloj.Ahora().Add(10*time.Minute))
	c.Reloj.Avanzar(6 * 24 * time.Hour)
	proxVencido := c.proximoDe(evVencido)
	antes, auditadas := len(c.emisiones()), c.auditadas()

	casos := []struct {
		nombre string
		id     int64
		codigo string
	}{
		{"serie trabada", trabado, "SERIE_TRABADA"},
		{"rechazado por ARCA", rechazado, "RECHAZADO"},
		{"vencido", vencido, "VENCIDO"},
		{"ya facturado", facturado, "NO_PENDIENTE"},
		{"no existe", 99_999, "no_existe"},
	}
	p := c.pendientes()
	for _, k := range casos {
		t.Run(k.nombre, func(t *testing.T) {
			res, err := c.svc.ReintentarAhora(c.Ctx, k.id)
			if err == nil {
				t.Fatalf("ReintentarAhora = %v; quiero el error %s", res, k.codigo)
			}
			if got := codigoDe(t, err); got != k.codigo {
				t.Errorf("código = %s; quiero %s", got, k.codigo)
			}
			if pc := buscar(p, k.id); pc != nil && pc.Reintentable {
				t.Errorf("listado = %+v; quiero no reintentable", pc)
			}
		})
	}
	if got := c.proximoDe(evVencido); got != proxVencido {
		t.Errorf("el evento del vencido se movió: %s; quiero %s", got, proxVencido)
	}
	if n := len(c.emisiones()); n != antes {
		t.Errorf("eventos de emisión = %d; quiero %d (no publica)", n, antes)
	}
	if n := c.auditadas(); n != auditadas {
		t.Errorf("log_auditoria = %d filas; quiero %d", n, auditadas)
	}
}

// ADR 0083: una emisión detenida al restaurar un backup no la suelta «Reintentar ahora» (no pide PIN) sino «Destrabar»,
// que queda auditado.
func TestDetenidaTrasRestaurar_SoloLaSueltaDestrabar(t *testing.T) {
	c := nuevoCt(t)
	id := c.nuevo(0, dniBueno)
	c.eventoEmisionCon(id, "PENDIENTE", servicio.EmisionDetenida, 0, "")
	c.nadaPendiente()
	for _, espera := range []time.Duration{0, 48 * time.Hour} {
		c.Reloj.Avanzar(espera)
		if p := buscar(c.pendientes(), id); p == nil || p.Motivo != "DETENIDA" || !p.Alerta || p.Reintentable || !slices.Equal(p.Acciones, []string{"destrabar"}) {
			t.Fatalf("detenida en el listado = %+v", p)
		}
	}
	if _, err := c.svc.ReintentarAhora(c.Ctx, id); !errors.Is(err, servicio.ErrReintentoDetenida) {
		t.Fatalf("ReintentarAhora = %v; quiero ErrReintentoDetenida", err)
	}
	c.nadaPendiente()
	eventos, auditadas := len(c.emisiones()), c.auditadas()
	if r, err := c.destrabar(id, false); err != nil || r.Resultado != "REENCOLADO" {
		t.Fatalf("Destrabar = (%+v, %v); quiero REENCOLADO", r, err)
	}
	if n := c.auditadas(); n != auditadas+1 {
		t.Errorf("log_auditoria = %d filas; quiero %d", n, auditadas+1)
	}
	if n := len(c.emisiones()); n != eventos {
		t.Errorf("eventos de emisión = %d; quiero %d (suelta el que había)", n, eventos)
	}
	c.procesar()
	c.exigirEstado(id, "FacturadaCAE")
}
