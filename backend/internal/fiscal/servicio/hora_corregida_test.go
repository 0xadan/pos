// RN-10 RN-19 RNF-15 CP-10 CP-24 @PC-3 (FIX-20261229-simulacion-3, M1): la factura que quedó de cuando la hora de la PC
// estuvo adelantada sale al corregirla. Con número guardado se consulta siempre antes, y solo si ARCA confirma que no lo
// tiene y pasaron 10 minutos del último intento se reenvía el mismo número con la fecha de hoy.
package servicio_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
)

const adelanto = 30 * 24 * time.Hour

func TestHoraCorregida_MismoNumeroConFechaDeHoy(t *testing.T) {
	m := nuevoEm(t)
	m.Reloj.Avanzar(adelanto)
	id := m.nuevo()
	m.esp.guion = []paso{incierto}
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	if f := m.debePendiente(id, 1); f.Fecha.String != "2027-01-10" {
		t.Fatalf("fecha = %s; quiero la falsa 2027-01-10", f.Fecha.String)
	}
	m.Reloj.Avanzar(-adelanto)

	enviadas := m.esp.nSolicitudes()
	// La hora del último intento también es falsa: los 10 minutos se cuentan desde ahora.
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.Reloj.Avanzar(dominio.EsperaLiberar - time.Second)
	consultas := m.w.Llamadas()
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	if m.w.Llamadas() == consultas {
		t.Error("tiene que consultar a ARCA en cada pasada")
	}
	if n := m.esp.nSolicitudes(); n != enviadas {
		t.Fatalf("SolicitarCAE = %d; no se reenvía antes de los 10 minutos", n)
	}
	if f := m.debePendiente(id, 1); f.Fecha.String != "2027-01-10" {
		t.Fatalf("la fecha cambió antes de tiempo: %s", f.Fecha.String)
	}

	m.Reloj.Avanzar(time.Second)
	m.debeEmitir(id)
	if f := m.debeFacturada(id, 1); f.Fecha.String != "2026-12-11" {
		t.Errorf("fecha = %s; quiero la de hoy, 2026-12-11", f.Fecha.String)
	}
	a, ok := m.arca(1)
	if !ok || a.CbteFch != "20261211" {
		t.Errorf("ARCA tiene %+v (%v); quiero fecha 20261211", a, ok)
	}
	// La serie quedó libre.
	otro := m.nuevo()
	m.debeEmitir(otro)
	m.debeFacturada(otro, 2)
}

// Si ARCA ya la había autorizado con la fecha falsa, se adopta su CAE: ni otro envío ni otra fecha.
func TestHoraCorregida_ARCALaTieneSeAdopta(t *testing.T) {
	m := nuevoEm(t)
	m.Reloj.Avanzar(adelanto)
	id := m.nuevo()
	m.w.PerderRespuestaVeces = 1
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.Reloj.Avanzar(-adelanto)
	enviadas := m.esp.nSolicitudes()
	m.debeEmitir(id)
	if f := m.debeFacturada(id, 1); f.Fecha.String != "2027-01-10" || m.esp.nSolicitudes() != enviadas {
		t.Errorf("fila = %+v, envíos %d; quiero la misma fecha y %d envíos", f, m.esp.nSolicitudes(), enviadas)
	}
}

// Por el outbox, sin que nadie toque nada: también la que ya quedó trabada y la que espera detrás en la serie.
func TestHoraCorregida_SaleSolaPorElOutbox(t *testing.T) {
	m := nuevoMj(t)
	m.Reloj.Avanzar(adelanto)
	id := m.nuevo()
	m.esp.guion = []paso{incierto}
	m.publicar(id)
	m.procesar()
	m.debePendiente(id, 1)
	m.Reloj.Avanzar(-adelanto)
	otro := m.nuevo()
	m.publicar(otro)
	for range 60 {
		for {
			hubo, err := m.o.ProcesarUno(m.Ctx)
			if err != nil {
				t.Fatal(err)
			}
			if !hubo {
				break
			}
		}
		m.Reloj.Avanzar(30 * time.Second)
	}
	m.debeFacturada(id, 1)
	m.debeFacturada(otro, 2)
}

// ARCA no acepta una fecha anterior a la del número de atrás: la de hoy nunca baja de ahí. Cuida también de un reloj que
// ahora está atrasado: la fecha guardada era la buena y no se toca.
func TestHoraCorregida_NoBajaDeLaFechaDelNumeroAnterior(t *testing.T) {
	m := nuevoEm(t)
	antes := m.nuevo()
	m.debeEmitir(antes) // n.º 1, con fecha 2026-12-11
	id := m.nuevo()
	m.esp.guion = []paso{incierto}
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.Reloj.Avanzar(-48 * time.Hour) // la PC arrancó dos días atrás
	esperarError(t, m.emitir(id), dominio.ErrResultadoIncierto)
	m.Reloj.Avanzar(dominio.EsperaLiberar)
	m.debeEmitir(id)
	if f := m.debeFacturada(id, 2); f.Fecha.String != "2026-12-11" {
		t.Errorf("fecha = %s; quiero la suya, 2026-12-11", f.Fecha.String)
	}
}

// «Destrabar» un conflicto de cuando la hora estuvo adelantada: los 10 minutos corren desde el primer pedido con la hora
// buena, no desde la fecha falsa.
func TestHoraCorregida_DestrabarConflicto(t *testing.T) {
	c := nuevoCt(t)
	c.Reloj.Avanzar(adelanto)
	id := c.perdido()
	c.w.AlterarEmitido(cuitA, pvFz, 11, 1, 99999)
	c.Reloj.Avanzar(-adelanto)
	if _, err := c.destrabar(id, false); !errors.Is(err, dominio.ErrConflictoARCA) {
		t.Fatalf("1.er pedido = %v; quiero ErrConflictoARCA", err)
	}
	c.Reloj.Avanzar(dominio.EsperaLiberar - time.Second)
	if _, err := c.destrabar(id, true); !errors.Is(err, dominio.ErrConsultaAmbigua) {
		t.Fatalf("a los 9:59 = %v; quiero ErrConsultaAmbigua", err)
	}
	c.Reloj.Avanzar(time.Second)
	c.resultado(id, true, "LIBERADO")
	c.liberado(id)
}

// RN-09: una venta que quedó sin factura con la hora adelantada sigue avisando.
func TestHoraCorregida_OmitidaSigueAvisando(t *testing.T) {
	c := nuevoCt(t)
	c.Reloj.Avanzar(adelanto)
	v := c.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "TRANSFERENCIA", Monto: 1_300_000, Cuit: cuitB})
	c.pedirVenta(v.ID, map[string]any{"tope_centavos": topeOmitir})
	c.procesar()
	c.Reloj.Avanzar(-adelanto)
	if o := c.pendientes().Omitidos; len(o) != 1 || !o[0].Alerta {
		t.Errorf("omitidos = %+v; quiero 1 con alerta", o)
	}
}

// «Reintentar ahora» también la adelanta.
func TestHoraCorregida_ReintentarAhora(t *testing.T) {
	c := nuevoCt(t)
	id := c.incierto()
	ev := c.eventoEmision(id, "PENDIENTE", c.Reloj.Ahora().Add(adelanto))
	res, err := c.svc.ReintentarAhora(c.Ctx, id)
	if err != nil || res != servicio.ReintentoAdelantado {
		t.Fatalf("ReintentarAhora = (%v, %v); quiero %s", res, err, servicio.ReintentoAdelantado)
	}
	if got := c.proximoDe(ev); got != db.Fecha(c.Reloj.Ahora()) {
		t.Errorf("proximo_intento = %s; quiero ahora", got)
	}
}
