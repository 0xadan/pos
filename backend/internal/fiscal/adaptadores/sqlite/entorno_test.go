// RF-09 RF-10 RF-11 (T-PC6-16, tanda 2): VerificarEntornoARCA sobre SQLite real (migración 0046).
//
// Contrato: VerificarEntornoARCA(ctx, b, actual, ahora) (ResultadoEntorno{Guardado, Registrado, Virgen}, error), en una
// transacción. Virgen = sin comprobante_fiscal y sin outbox no PROCESADO de los 5 eventos de facturación.
package sqlite_test

import (
	"errors"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/sqlite"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/shared/db"
)

var ahoraEntorno = time.Date(2026, 12, 15, 15, 30, 0, 0, time.UTC)

func guardadoEn(e *fiscaltest.Entorno) (modo, fecha string, filas int) {
	e.T.Helper()
	filas = e.Contar(`SELECT count(*) FROM entorno_arca`)
	if filas == 1 {
		if err := e.Base.Lector().QueryRowContext(e.T.Context(), `SELECT entorno, actualizado_en FROM entorno_arca WHERE id = 1`).Scan(&modo, &fecha); err != nil {
			e.T.Fatal(err)
		}
	}
	return
}

func fijar(e *fiscaltest.Entorno, modo string) {
	e.T.Helper()
	e.SQL(`INSERT OR REPLACE INTO entorno_arca (id, entorno, actualizado_en) VALUES (1, ?, ?)`, modo, db.Fecha(ahoraEntorno.Add(-time.Hour)))
}

func evento(e *fiscaltest.Entorno, nombre, estado string) {
	e.T.Helper()
	f := db.Fecha(ahoraEntorno)
	if estado == "PROCESADO" {
		e.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, procesado_en, created_at) VALUES (?, '{}', ?, 1, ?, ?, ?)`, nombre, estado, f, f, f)
		return
	}
	e.SQL(`INSERT INTO outbox (evento, payload_json, estado, intentos, proximo_intento, created_at) VALUES (?, '{}', ?, 0, ?, ?)`, nombre, estado, f, f)
}

func verificar(e *fiscaltest.Entorno, actual string) (sqlite.ResultadoEntorno, error) {
	e.T.Helper()
	return sqlite.VerificarEntornoARCA(e.T.Context(), e.Base, actual, ahoraEntorno)
}

func TestEntornoARCA_BaseVaciaRegistra(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	r, err := verificar(e, "produccion")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Registrado || !r.Virgen {
		t.Errorf("resultado = %+v; quiero Registrado y Virgen", r)
	}
	modo, fecha, filas := guardadoEn(e)
	if filas != 1 || modo != "produccion" || fecha != db.Fecha(ahoraEntorno) {
		t.Errorf("fila = (%d, %q, %q); quiero produccion con %s", filas, modo, fecha, db.Fecha(ahoraEntorno))
	}
}

func TestEntornoARCA_ComprobanteHaceNoVirgen(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	e.Sembrar(fiscaltest.CuitA, true)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 100_000})
	fijar(e, "homologacion")
	r, err := verificar(e, "homologacion")
	if err != nil {
		t.Fatal(err)
	}
	if r.Virgen || r.Registrado {
		t.Errorf("resultado = %+v; quiero no virgen y sin escribir", r)
	}
	// Con un comprobante y producción, no arranca.
	if _, err := verificar(e, "produccion"); !errors.Is(err, dominio.ErrEntornoARCA) {
		t.Errorf("err = %v; quiero ErrEntornoARCA", err)
	}
}

func TestEntornoARCA_EventosDeFacturacionNoVirgen(t *testing.T) {
	eventos := []string{"VentaConfirmada", "VentaFacturacionPedida", "CobroCCFacturacionPedida", "CobroRecibidoFacturacionPedida", "ComprobanteEmisionPedida"}
	for _, ev := range eventos {
		for _, est := range []string{"PENDIENTE", "EN_PROCESO", "ERROR"} {
			t.Run(ev+"/"+est, func(t *testing.T) {
				e := fiscaltest.Nuevo(t)
				fijar(e, "homologacion")
				evento(e, ev, est)
				r, err := verificar(e, "homologacion")
				if err != nil {
					t.Fatal(err)
				}
				if r.Virgen {
					t.Errorf("%s %s: quiero no virgen", ev, est)
				}
			})
		}
		t.Run(ev+"/PROCESADO", func(t *testing.T) {
			e := fiscaltest.Nuevo(t)
			fijar(e, "homologacion")
			evento(e, ev, "PROCESADO")
			r, err := verificar(e, "homologacion")
			if err != nil {
				t.Fatal(err)
			}
			if !r.Virgen {
				t.Errorf("%s PROCESADO: quiero virgen", ev)
			}
		})
	}
}

func TestEntornoARCA_OtroEventoNoCuenta(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	fijar(e, "homologacion")
	evento(e, "TicketImpresionPedida", "PENDIENTE")
	r, err := verificar(e, "produccion")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Virgen || !r.Registrado {
		t.Errorf("resultado = %+v; quiero virgen y reescrito", r)
	}
	if modo, _, _ := guardadoEn(e); modo != "produccion" {
		t.Errorf("guardado = %q; quiero produccion", modo)
	}
}

func TestEntornoARCA_VirgenReescribeElGuardado(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	fijar(e, "homologacion")
	r, err := verificar(e, "falso")
	if err != nil {
		t.Fatal(err)
	}
	if !r.Registrado || r.Guardado != "homologacion" {
		t.Errorf("resultado = %+v; quiero Registrado con Guardado homologacion (el anterior)", r)
	}
	modo, fecha, filas := guardadoEn(e)
	if filas != 1 || modo != "falso" || fecha != db.Fecha(ahoraEntorno) {
		t.Errorf("fila = (%d, %q, %q); quiero falso con la hora de ahora", filas, modo, fecha)
	}
}

func TestEntornoARCA_BaseVieja(t *testing.T) {
	armar := func(t *testing.T) *fiscaltest.Entorno {
		e := fiscaltest.Nuevo(t)
		evento(e, "VentaFacturacionPedida", "PENDIENTE")
		return e
	}
	t.Run("produccion no arranca y no escribe", func(t *testing.T) {
		e := armar(t)
		_, err := verificar(e, "produccion")
		if !errors.Is(err, dominio.ErrEntornoDesconocidoProduccion) || !errors.Is(err, dominio.ErrEntornoARCA) {
			t.Fatalf("err = %v; quiero ErrEntornoDesconocidoProduccion", err)
		}
		if _, _, filas := guardadoEn(e); filas != 0 {
			t.Errorf("la tabla quedó con %d filas; quiero 0", filas)
		}
	})
	t.Run("homologacion registra", func(t *testing.T) {
		e := armar(t)
		r, err := verificar(e, "homologacion")
		if err != nil {
			t.Fatal(err)
		}
		if !r.Registrado || r.Virgen {
			t.Errorf("resultado = %+v; quiero Registrado y no virgen", r)
		}
		if modo, _, _ := guardadoEn(e); modo != "homologacion" {
			t.Errorf("guardado = %q; quiero homologacion", modo)
		}
	})
}

func TestEntornoARCA_DistintoNoArrancaNiEscribe(t *testing.T) {
	for _, c := range []struct{ guardado, actual string }{
		{"homologacion", "produccion"}, {"produccion", "homologacion"}, {"produccion", "falso"}, {"homologacion", "falso"}, {"falso", "homologacion"},
	} {
		t.Run(c.guardado+"->"+c.actual, func(t *testing.T) {
			e := fiscaltest.Nuevo(t)
			fijar(e, c.guardado)
			evento(e, "VentaFacturacionPedida", "PENDIENTE")
			_, err := verificar(e, c.actual)
			var d *dominio.ErrEntornoDistinto
			if !errors.As(err, &d) || !errors.Is(err, dominio.ErrEntornoARCA) {
				t.Fatalf("err = %v; quiero *ErrEntornoDistinto", err)
			}
			modo, fecha, _ := guardadoEn(e)
			if modo != c.guardado || fecha != db.Fecha(ahoraEntorno.Add(-time.Hour)) {
				t.Errorf("la fila cambió: (%q, %q)", modo, fecha)
			}
		})
	}
}

func TestEntornoARCA_MismoEntornoNoEscribe(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	fijar(e, "produccion")
	evento(e, "ComprobanteEmisionPedida", "PENDIENTE")
	r, err := verificar(e, "produccion")
	if err != nil {
		t.Fatal(err)
	}
	if r.Registrado || r.Virgen {
		t.Errorf("resultado = %+v; quiero sin escribir y no virgen", r)
	}
	if _, fecha, _ := guardadoEn(e); fecha != db.Fecha(ahoraEntorno.Add(-time.Hour)) {
		t.Errorf("actualizado_en cambió a %q", fecha)
	}
}
