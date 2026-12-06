// T-PC1-18 tanda 2: manejador de CajaImpresionPedida (ticket interno de
// retiro, ingreso y pago a proveedor; Cierre X; Cierre Z y su reimpresión) y
// CajonAperturaPedida con movimiento_id. 11.1 y propuesta 0010 (contenido),
// propuesta 0009 (pulso en R, Y y Alt+I), RF-39, RN-13, ADR 0018 (ventana de
// 120 s para impresos y 60 s para el pulso, dedup en memoria, nunca ERROR),
// RNF-08 (al menos una vez). Reloj falso, outbox.ProcesarUno, FakeImpresora.
//
// Contrato que asumen estas pruebas (además de manejadores_test.go):
//
//	backend/internal/hardware/servicio:
//		const EventoCajaImpresionPedida = "CajaImpresionPedida"
//		const ObjetoCaja = "caja"
//		type FuenteCaja interface {
//			DatosMovimiento(ctx context.Context, movimientoID int64) (dominio.DatosMovimiento, error)
//			DatosCierre(ctx context.Context, turnoID int64, hasta *time.Time) (dominio.DatosCierre, error)
//		}
//		Dependencias suma FuenteCaja FuenteCaja (obligatoria: sin ella NuevosManejadores falla)
//		func (*Manejadores) Caja() outbox.Manejador
//	backend/internal/hardware: Registrar suma EventoCajaImpresionPedida con la misma política.
//
// La fuente devuelve los datos sin Comercio, Tipo (cierre) ni Reimpresion: los
// completa el manejador con Dependencias.Comercio y el payload, y manda
// dominio.ImpresoMovimiento / dominio.ImpresoCierre con Config.Columnas.
// Payload de CajaImpresionPedida:
//
//	{"tipo": "MOVIMIENTO"|"CIERRE_X"|"CIERRE_Z", "movimiento_id"?, "movimiento_tipo"?,
//	 "turno_id", "hasta"?, "reimpresion", "dispositivo_id", "vence_en"}
//
// Avisos (objeto "caja", DispositivoID del payload) al descartar:
//
//	RETIRO:         "No se imprimió el retiro. Revisá la impresora."
//	INGRESO:        "No se imprimió el ingreso. Revisá la impresora."
//	PAGO_PROVEEDOR: "No se imprimió el pago a proveedor. Revisá la impresora."
//	CIERRE_X:       "No se imprimió el Cierre X. Revisá la impresora."
//	CIERRE_Z:       "No se imprimió el Cierre Z Nº 12. Revisá la impresora y apretá F6 para reimprimir."
package servicio_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"pos/backend/internal/hardware/dominio"
	"pos/backend/internal/hardware/servicio"
	"pos/backend/internal/shared/outbox"
)

var (
	aperturaTurno = time.Date(2026, 12, 5, 11, 0, 0, 0, time.UTC)  // 08:00 en Buenos Aires
	cierreTurno   = time.Date(2026, 12, 5, 23, 15, 0, 0, time.UTC) // 20:15 en Buenos Aires
)

// Los mismos datos que los golden de hardware/dominio (sin Comercio, Tipo ni Reimpresion).
func movRetiro() dominio.DatosMovimiento {
	return dominio.DatosMovimiento{Tipo: "RETIRO", MontoCentavos: 5_000_000, Concepto: "Depósito en el banco", Operador: "Dueño", FechaHora: t0}
}

func movIngreso() dominio.DatosMovimiento {
	return dominio.DatosMovimiento{Tipo: "INGRESO", MontoCentavos: 1_000_000, Concepto: "Cambio del banco", Operador: "Dueño", FechaHora: t0}
}

func movPago() dominio.DatosMovimiento {
	return dominio.DatosMovimiento{Tipo: "PAGO_PROVEEDOR", MontoCentavos: 4_000_000, Concepto: "Fact. 0001-123",
		Proveedor: "Distribuidora Sur", Operador: "Dueño", FechaHora: t0}
}

// cierre12 es el turno "completo" del plan (Nº 12), cerrado con $19.500.
func cierre12() dominio.DatosCierre {
	return dominio.DatosCierre{
		TurnoID: 12, Apertura: aperturaTurno, Hasta: cierreTurno, Operador: "Dueño",
		FondoFijoCentavos: 5_000_000, CantidadVentas: 2,
		VentasPorMedio:           []dominio.TotalMedio{{Medio: "EFECTIVO", MontoCentavos: 170_000}, {Medio: "FIADO", MontoCentavos: 250_000}},
		CobrosCCEfectivoCentavos: 300_000, IngresosCentavos: 1_000_000, RetirosCentavos: 500_000, PagosProveedorCentavos: 4_000_000,
		Movimientos: []dominio.MovimientoCierre{
			{Tipo: "INGRESO", MontoCentavos: 1_000_000, Concepto: "Cambio del banco"},
			{Tipo: "RETIRO", MontoCentavos: 500_000, Concepto: "Depósito en el banco"},
			{Tipo: "PAGO_PROVEEDOR", MontoCentavos: 4_000_000, Proveedor: "Distribuidora Sur", Concepto: "Fact. 0001-123"},
		},
		EsperadoCentavos: 1_970_000, ContadoCentavos: 1_950_000, DiferenciaCentavos: -20_000, TicketsEnEspera: 2,
	}
}

// fuenteCajaFalsa da datos fijos por movimiento y por turno; recuerda el
// hasta pedido y puede fallar a pedido.
type fuenteCajaFalsa struct {
	mu      sync.Mutex
	movs    map[int64]dominio.DatosMovimiento
	cierres map[int64]dominio.DatosCierre
	hastas  []*time.Time
	fallas  []error
	llamado int
}

func nuevaFuenteCajaFalsa() *fuenteCajaFalsa {
	return &fuenteCajaFalsa{
		movs:    map[int64]dominio.DatosMovimiento{7: movRetiro(), 8: movIngreso(), 9: movPago()},
		cierres: map[int64]dominio.DatosCierre{12: cierre12()},
	}
}

var _ servicio.FuenteCaja = (*fuenteCajaFalsa)(nil)

func (f *fuenteCajaFalsa) falla() error {
	f.llamado++
	if len(f.fallas) > 0 {
		err := f.fallas[0]
		f.fallas = f.fallas[1:]
		return err
	}
	return nil
}

func (f *fuenteCajaFalsa) DatosMovimiento(_ context.Context, id int64) (dominio.DatosMovimiento, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.falla(); err != nil {
		return dominio.DatosMovimiento{}, err
	}
	d, ok := f.movs[id]
	if !ok {
		return dominio.DatosMovimiento{}, errors.New("movimiento inexistente")
	}
	return d, nil
}

func (f *fuenteCajaFalsa) DatosCierre(_ context.Context, turnoID int64, hasta *time.Time) (dominio.DatosCierre, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.hastas = append(f.hastas, hasta)
	if err := f.falla(); err != nil {
		return dominio.DatosCierre{}, err
	}
	d, ok := f.cierres[turnoID]
	if !ok {
		return dominio.DatosCierre{}, errors.New("turno inexistente")
	}
	return d, nil
}

type payloadCaja struct {
	Tipo           string     `json:"tipo"`
	MovimientoID   int64      `json:"movimiento_id,omitempty"`
	MovimientoTipo string     `json:"movimiento_tipo,omitempty"`
	TurnoID        int64      `json:"turno_id"`
	Hasta          *time.Time `json:"hasta,omitempty"`
	Reimpresion    bool       `json:"reimpresion"`
	DispositivoID  int64      `json:"dispositivo_id"`
	VenceEn        *time.Time `json:"vence_en,omitempty"`
}

func pMov(id int64, tipo string, venceEn *time.Time) payloadCaja {
	return payloadCaja{Tipo: "MOVIMIENTO", MovimientoID: id, MovimientoTipo: tipo, TurnoID: 12, DispositivoID: 1, VenceEn: venceEn}
}

func pCierre(tipo string, reimpresion bool, venceEn *time.Time) payloadCaja {
	p := payloadCaja{Tipo: tipo, TurnoID: 12, Reimpresion: reimpresion, DispositivoID: 1, VenceEn: venceEn}
	if tipo == "CIERRE_X" {
		h := cierreTurno
		p.Hasta = &h
	}
	return p
}

func (e *entornoHW) caja1(p payloadCaja) int64 {
	return e.publicar(servicio.EventoCajaImpresionPedida, p)
}

func TestCaja_Constantes(t *testing.T) {
	// ADR 0019: nombre del evento y objeto de los avisos.
	if servicio.EventoCajaImpresionPedida != "CajaImpresionPedida" || servicio.ObjetoCaja != "caja" {
		t.Fatalf("evento = %q, objeto = %q", servicio.EventoCajaImpresionPedida, servicio.ObjetoCaja)
	}
}

// 11.1 propuesta 0010 RF-50 RF-69 RF-20 @PC-1 HU-18 HU-20: los bytes que
// salen coinciden con los golden (48 columnas por defecto); sin pulso.
func TestCaja_Manejador_Imprime(t *testing.T) {
	casos := []struct {
		nombre  string
		payload payloadCaja
		golden  string
	}{
		{"retiro", pMov(7, "RETIRO", vence(120*time.Second)), "retiro-48"},
		{"ingreso HU-18", pMov(8, "INGRESO", vence(120*time.Second)), "ingreso-48"},
		{"pago a proveedor HU-20", pMov(9, "PAGO_PROVEEDOR", vence(120*time.Second)), "pago-proveedor-48"},
		{"Cierre X", pCierre("CIERRE_X", false, vence(120*time.Second)), "cierre-x-48"},
		{"Cierre Z faltante", pCierre("CIERRE_Z", false, vence(120*time.Second)), "cierre-z-faltante-48"},
		{"Cierre Z reimpresión (F6)", pCierre("CIERRE_Z", true, vence(120*time.Second)), "cierre-z-reimpresion-48"},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
			id := e.caja1(c.payload)
			if p := e.correr(id); p != 1 {
				t.Fatalf("pasadas = %d; quiero 1", p)
			}
			env := e.imp.Envios()
			if len(env) != 1 || !bytes.Equal(env[0], golden(t, c.golden)) {
				t.Fatalf("envíos = %d; quiero el golden %s", len(env), c.golden)
			}
			if bytes.Contains(env[0], []byte{0x1b, 'p'}) {
				t.Fatal("un impreso de caja lleva ESC p")
			}
			if len(e.avisos.todos()) != 0 {
				t.Fatalf("avisos sin fallas = %+v", e.avisos.todos())
			}
			e.sinErrorEnLog()
		})
	}

	t.Run("el X pide a la fuente el mismo hasta del payload; el Z sin hasta", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.correr(e.caja1(pCierre("CIERRE_X", false, vence(120*time.Second))))
		e.correr(e.caja1(pCierre("CIERRE_Z", false, vence(120*time.Second))))
		if len(e.caja.hastas) != 2 || e.caja.hastas[0] == nil || !e.caja.hastas[0].Equal(cierreTurno) || e.caja.hastas[1] != nil {
			t.Fatalf("hastas pedidos = %v; quiero [%v, nil]", e.caja.hastas, cierreTurno)
		}
	})

	t.Run("42 columnas según la configuración", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresora{Columnas: 42, CajonPin: 2})
		e.correr(e.caja1(pMov(7, "RETIRO", vence(120*time.Second))))
		e.correr(e.caja1(pCierre("CIERRE_Z", false, vence(120*time.Second))))
		env := e.imp.Envios()
		if len(env) != 2 || !bytes.Equal(env[0], golden(t, "retiro-42")) || !bytes.Equal(env[1], golden(t, "cierre-z-faltante-42")) {
			t.Fatal("no salieron los golden de 42 columnas")
		}
	})
}

// RN-13 ADR 0018: el impreso de caja se reintenta con cualquier error dentro
// de 120 s; vencido o sin salir, se descarta con aviso (objeto caja); payload
// ilegible, sin vence_en o con tipo desconocido se descarta con Warn, nunca ERROR.
func TestCaja_Ventana(t *testing.T) {
	t.Run("reintenta y sale", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.imp.FallarProximos(servicio.ErrNoEnviado, servicio.ErrIncierto)
		id := e.caja1(pMov(7, "RETIRO", vence(120*time.Second)))
		if p := e.correr(id); p != 3 {
			t.Fatalf("pasadas = %d; quiero 3", p)
		}
		if env := e.imp.Envios(); len(env) != 1 || !bytes.Equal(env[0], golden(t, "retiro-48")) {
			t.Fatal("no salió el retiro")
		}
		if s := e.avisos.estados(); !mismos(s, []string{servicio.AvisoReintentando, servicio.AvisoOK}) {
			t.Fatalf("avisos = %v; quiero [reintentando ok]", s)
		}
		e.sinErrorEnLog()
	})

	t.Run("si falla la fuente (base ocupada) también reintenta", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.caja.fallas = []error{errors.New("database is locked")}
		id := e.caja1(pCierre("CIERRE_Z", false, vence(120*time.Second)))
		if p := e.correr(id); p != 2 {
			t.Fatalf("pasadas = %d; quiero 2", p)
		}
		if len(e.imp.Envios()) != 1 {
			t.Fatal("no salió el Z")
		}
	})

	descartes := []struct {
		nombre  string
		payload payloadCaja
		mensaje string
	}{
		{"retiro", pMov(7, "RETIRO", vence(120*time.Second)), "No se imprimió el retiro. Revisá la impresora."},
		{"ingreso", pMov(8, "INGRESO", vence(120*time.Second)), "No se imprimió el ingreso. Revisá la impresora."},
		{"pago a proveedor", pMov(9, "PAGO_PROVEEDOR", vence(120*time.Second)), "No se imprimió el pago a proveedor. Revisá la impresora."},
		{"Cierre X", pCierre("CIERRE_X", false, vence(120*time.Second)), "No se imprimió el Cierre X. Revisá la impresora."},
		{"Cierre Z", pCierre("CIERRE_Z", false, vence(120*time.Second)), "No se imprimió el Cierre Z Nº 12. Revisá la impresora y apretá F6 para reimprimir."},
		{"reimpresión del Z", pCierre("CIERRE_Z", true, vence(120*time.Second)), "No se imprimió el Cierre Z Nº 12. Revisá la impresora y apretá F6 para reimprimir."},
	}
	for _, c := range descartes {
		t.Run("sin impresora 120 s: "+c.nombre, func(t *testing.T) {
			e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
			e.imp.FallarProximos(muchos(servicio.ErrNoEnviado, 20)...)
			e.correr(e.caja1(c.payload))
			if e.imp.Intentos() != 6 || len(e.imp.Envios()) != 0 {
				t.Fatalf("intentos = %d, envíos = %d; quiero 6 y 0", e.imp.Intentos(), len(e.imp.Envios()))
			}
			todos := e.avisos.todos()
			if s := e.avisos.estados(); !mismos(s, []string{servicio.AvisoReintentando, servicio.AvisoDescartado}) {
				t.Fatalf("avisos = %v; quiero [reintentando descartado]", s)
			}
			for _, a := range todos {
				if a.Objeto != servicio.ObjetoCaja || a.DispositivoID != 1 || a.Mensaje == "" {
					t.Errorf("aviso = %+v; quiero objeto caja y dispositivo 1", a)
				}
			}
			if last := todos[len(todos)-1]; last.Mensaje != c.mensaje {
				t.Errorf("mensaje = %q; quiero %q", last.Mensaje, c.mensaje)
			}
			e.conWarn()
			e.sinErrorEnLog()
		})
		t.Run("vencido al tomarlo: "+c.nombre, func(t *testing.T) {
			e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
			id := e.caja1(c.payload)
			e.reloj.Avanzar(121 * time.Second)
			e.correr(id)
			if e.imp.Intentos() != 0 {
				t.Fatalf("intentos = %d; quiero 0", e.imp.Intentos())
			}
			todos := e.avisos.todos()
			if len(todos) != 1 || todos[0].Estado != servicio.AvisoDescartado || todos[0].Mensaje != c.mensaje {
				t.Fatalf("avisos = %+v; quiero un descartado con %q", todos, c.mensaje)
			}
			e.conWarn()
		})
	}

	t.Run("payload sin vence_en, ilegible o con tipo desconocido: PROCESADO sin intentar", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.correr(e.caja1(pMov(7, "RETIRO", nil)))
		e.correr(e.publicar(servicio.EventoCajaImpresionPedida, map[string]any{"tipo": 3, "vence_en": "mañana"}))
		otro := pCierre("CIERRE_Y", false, vence(120*time.Second))
		e.correr(e.caja1(otro))
		if e.imp.Intentos() != 0 {
			t.Fatalf("intentos = %d; quiero 0", e.imp.Intentos())
		}
		e.conWarn()
		e.sinErrorEnLog()
	})
}

// RNF-08: el mismo evento entregado dos veces imprime una sola vez; otro
// evento del mismo cierre (reimpresión) sale de nuevo.
func TestCaja_Idempotencia(t *testing.T) {
	e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
	m, err := servicio.NuevosManejadores(e.deps)
	if err != nil {
		t.Fatal(err)
	}
	h := m.Caja()
	p, _ := json.Marshal(pCierre("CIERRE_Z", false, vence(120*time.Second)))
	ev := outbox.Evento{ID: 51, Tipo: servicio.EventoCajaImpresionPedida, Payload: p, Intento: 1}

	e.imp.FallarProximos(servicio.ErrNoEnviado)
	if _, err := h.Manejar(t.Context(), ev); err == nil {
		t.Fatal("con ErrNoEnviado Manejar tiene que devolver error (reintento)")
	}
	ev.Intento = 2
	if _, err := h.Manejar(t.Context(), ev); err != nil {
		t.Fatalf("2.º intento: %v", err)
	}
	ev.Intento = 3
	if _, err := h.Manejar(t.Context(), ev); err != nil {
		t.Fatalf("nueva entrega: %v", err)
	}
	if n := len(e.imp.Envios()); n != 1 {
		t.Fatalf("envíos = %d; quiero 1", n)
	}
	p2, _ := json.Marshal(pCierre("CIERRE_Z", true, vence(120*time.Second)))
	if _, err := h.Manejar(t.Context(), outbox.Evento{ID: 52, Tipo: servicio.EventoCajaImpresionPedida, Payload: p2, Intento: 1}); err != nil {
		t.Fatal(err)
	}
	if env := e.imp.Envios(); len(env) != 2 || !bytes.Equal(env[1], golden(t, "cierre-z-reimpresion-48")) {
		t.Fatalf("envíos = %d; quiero la reimpresión como segundo", len(env))
	}
}

// Propuesta 0009 RF-39 ADR 0018: el manejador del cajón acepta el payload de
// contabilidad (movimiento_id en lugar de venta_id); el pulso se reintenta
// solo con ErrNoEnviado, se descarta a los 60 s y una escritura parcial no
// se repite.
func TestCajon_PayloadMovimiento(t *testing.T) {
	type pCajonMov struct {
		MovimientoID  int64      `json:"movimiento_id"`
		DispositivoID int64      `json:"dispositivo_id"`
		VenceEn       *time.Time `json:"vence_en,omitempty"`
	}
	t.Run("sale el pulso después de un ErrNoEnviado", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.imp.FallarProximos(servicio.ErrNoEnviado)
		id := e.publicar(servicio.EventoCajonAperturaPedida, pCajonMov{MovimientoID: 7, DispositivoID: 1, VenceEn: vence(60 * time.Second)})
		if p := e.correr(id); p != 2 {
			t.Fatalf("pasadas = %d; quiero 2", p)
		}
		if env := e.imp.Envios(); len(env) != 1 || !bytes.Equal(env[0], pulso(t, dominio.ConfigImpresoraPorDefecto().CajonPin)) {
			t.Fatalf("envíos = %q; quiero solo el pulso", env)
		}
		e.sinErrorEnLog()
	})
	t.Run("escritura parcial: no se repite", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.imp.FallarProximos(servicio.ErrIncierto)
		id := e.publicar(servicio.EventoCajonAperturaPedida, pCajonMov{MovimientoID: 7, DispositivoID: 1, VenceEn: vence(60 * time.Second)})
		if p := e.correr(id); p != 1 || e.imp.Intentos() != 1 {
			t.Fatalf("pasadas = %d, intentos = %d; quiero 1 y 1", p, e.imp.Intentos())
		}
		todos := e.avisos.todos()
		if len(todos) != 1 || todos[0].Objeto != servicio.ObjetoCajon || todos[0].Mensaje != "No se pudo abrir el cajón. Revisá la impresora." {
			t.Fatalf("avisos = %+v", todos)
		}
	})
	t.Run("sin impresora 60 s: 5 intentos y descarte", func(t *testing.T) {
		e := nuevoEntornoHW(t, dominio.ConfigImpresoraPorDefecto())
		e.imp.FallarProximos(muchos(servicio.ErrNoEnviado, 20)...)
		id := e.publicar(servicio.EventoCajonAperturaPedida, pCajonMov{MovimientoID: 7, DispositivoID: 1, VenceEn: vence(60 * time.Second)})
		e.correr(id)
		if e.imp.Intentos() != 5 || len(e.imp.Envios()) != 0 {
			t.Fatalf("intentos = %d, envíos = %d; quiero 5 y 0", e.imp.Intentos(), len(e.imp.Envios()))
		}
		e.conWarn()
		e.sinErrorEnLog()
	})
}
