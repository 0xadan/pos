// RF-09 RF-10 RF-11 (T-PC6-16, tanda 2): VerificarEntornoARCA sobre SQLite real (migración 0048).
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

func cobroRecibido(e *fiscaltest.Entorno, estado string) {
	e.T.Helper()
	f := db.Fecha(ahoraEntorno)
	e.Sembrar(fiscaltest.CuitA, true)
	cuenta := e.CuentaCobro(fiscaltest.CuitA)
	e.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES (?, 'mp:entorno', 150000, ?, 'TRANSFERENCIA_CVU', ?, ?)`, cuenta, f, estado, f)
}

func intentoCobro(e *fiscaltest.Entorno, estado string) {
	e.T.Helper()
	f := db.Fecha(ahoraEntorno)
	e.Sembrar(fiscaltest.CuitA, true)
	cuenta := e.CuentaCobro(fiscaltest.CuitA)
	venta := e.NuevaVentaConPagos(fiscaltest.PagoFx{Medio: "EFECTIVO", Monto: 100_000}).ID
	e.SQL(`INSERT INTO intento_cobro (venta_id, numero, medio, cuenta_cobro_id, monto_centavos, idempotency_key, external_reference,
		estado, vence_en, imprimir, created_at) VALUES (?, 1, 'QR', ?, 100000, 'clave-1-1', 'venta-1-1', ?, ?, 0, ?)`, venta, cuenta, estado, f, f)
}

func intentoCobroCC(e *fiscaltest.Entorno, estado string) {
	e.T.Helper()
	f := db.Fecha(ahoraEntorno)
	e.Sembrar(fiscaltest.CuitA, true)
	cuenta := e.CuentaCobro(fiscaltest.CuitA)
	e.SQL(`INSERT INTO cliente (id, nombre, created_at, updated_at) VALUES (77, 'Marta', ?, ?)`, f, f)
	e.SQL(`INSERT INTO intento_cobro_cc (id, cliente_id, cuenta_cobro_id, medio, monto_centavos, clave_solicitud, idempotency_key, external_reference,
		estado, vence_en, tope_centavos, a_favor, imprimir, usuario_id, dispositivo_id, tardio, created_at)
		VALUES (1, 77, ?1, 'QR', 1000, 'k', 'u', 'cuenta-1', ?2, ?3, 0, 0, 0, (SELECT MIN(id) FROM usuario), 1, IIF(?2 = 'Aprobado', 'PENDIENTE', NULL), ?3)`,
		cuenta, estado, f)
}

// RN-23, ADR 0047: un cobro sin facturar o un intento abierto de prueba tampoco dejan la base virgen.
func TestEntornoARCA_CobrosEIntentosPendientes(t *testing.T) {
	casos := []struct {
		tabla, estado string
		virgen        bool
	}{
		{"cobro", "Recibido", false}, {"cobro", "ARevisar", false}, {"cobro", "NoEsVenta", true},
		{"intento", "Creado", false}, {"intento", "EsperandoPago", false}, {"intento", "Timeout", false},
		{"cuenta", "Timeout", false}, {"cuenta", "Rechazado", true}, {"cuenta", "Aprobado", false}, // tardío sin anotar (T-NUE-124)
		{"intento", "Aprobado", true}, {"intento", "Rechazado", true}, {"intento", "Vencido", true}, {"intento", "Cancelado", true},
	}
	for _, c := range casos {
		t.Run(c.tabla+"/"+c.estado, func(t *testing.T) {
			e := fiscaltest.Nuevo(t)
			fijar(e, "homologacion")
			switch c.tabla {
			case "cobro":
				cobroRecibido(e, c.estado)
			case "cuenta":
				intentoCobroCC(e, c.estado)
			default:
				intentoCobro(e, c.estado)
			}
			r, err := verificar(e, "homologacion")
			if err != nil {
				t.Fatal(err)
			}
			if r.Virgen != c.virgen {
				t.Errorf("%s %s: Virgen = %v; quiero %v", c.tabla, c.estado, r.Virgen, c.virgen)
			}
		})
	}
}

func TestEntornoARCA_BaseViejaConCobroNoArrancaEnProduccion(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	cobroRecibido(e, "Recibido")
	_, err := verificar(e, "produccion")
	if !errors.Is(err, dominio.ErrEntornoDesconocidoProduccion) {
		t.Fatalf("err = %v; quiero ErrEntornoDesconocidoProduccion", err)
	}
	if _, _, filas := guardadoEn(e); filas != 0 {
		t.Errorf("la tabla quedó con %d filas; quiero 0", filas)
	}
}

// Auditoría 2026-12-25, M173: revisar aplica la misma regla sin escribir (la base puede estar en uso con otro modo).
func TestRevisarEntornoARCA_NoEscribe(t *testing.T) {
	e := fiscaltest.Nuevo(t)
	fijar(e, "homologacion")
	if err := sqlite.RevisarEntornoARCA(t.Context(), e.Base, "produccion"); err != nil {
		t.Errorf("base virgen: err = %v; quiero nil", err)
	}
	if modo, _, _ := guardadoEn(e); modo != "homologacion" {
		t.Errorf("guardado = %q; quiero homologacion, sin tocar", modo)
	}
	evento(e, "VentaFacturacionPedida", "PENDIENTE")
	if err := sqlite.RevisarEntornoARCA(t.Context(), e.Base, "produccion"); !errors.Is(err, dominio.ErrEntornoARCA) {
		t.Errorf("con un evento pendiente: err = %v; quiero ErrEntornoARCA", err)
	}
	if err := sqlite.RevisarEntornoARCA(t.Context(), e.Base, "homologacion"); err != nil {
		t.Errorf("mismo modo: err = %v; quiero nil", err)
	}
}
