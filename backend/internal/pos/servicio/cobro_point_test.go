// RF-53, RF-06, RF-07, RN-03, RN-08, RN-12, RN-14, RN-21, RNF-08, RNF-13,
// CP-22, CP-36 @PC-2: cobro con Mercado Pago Point en pos/servicio sobre SQLite
// temporal, reloj falso y TerminalPoint falsa. T-PC2-06, tanda 2.
//
// Contrato esperado de producción:
//
//	pagos/servicio:
//		func (s *Servicio) ConPoint(t dominio.TerminalTarjeta) *Servicio
//	pos/servicio:
//		const AccionCobroPointManual = "COBRO_POINT_MANUAL" // registrada en Acciones()
//		const MedioPointCobro = "POINT"
//		ConfigQR suma Point bool (true cuando "mp_point" está en terminales)
//		type PedidoCobroPoint struct {
//			CuentaCobroID int64
//			MontoCentavos dinero.Centavos
//			Cuotas        int
//			RecargoPB     dinero.PuntosBasicos
//			Imprimir      *bool
//		}
//		func (s *Servicio) IniciarCobroPoint(ctx context.Context, p PedidoCobroPoint) (CobroQR, error)
//		Reutiliza CobroQRActual, VerificarCobroQR, CancelarCobroQR, PasarCobroQRAManual, SeguirCobrosQR.
package servicio_test

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	pagosfalso "pos/backend/internal/pagos/adaptadores/falso"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	pagosusuarios "pos/backend/internal/pagos/adaptadores/usuarios"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagosservicio "pos/backend/internal/pagos/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posusuarios "pos/backend/internal/pos/adaptadores/usuarios"
	"pos/backend/internal/pos/dominio"
	"pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/operador"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/usuarios"
)

const (
	codPoint  = "7793333333333"
	codPoint2 = "7794444444444"
)

// terminalPointEspia envuelve TerminalPoint para inyectar hooks o respuestas
// puntuales en integración sin perder la simulación determinista.
type terminalPointEspia struct {
	*pagosfalso.TerminalPoint
	mu          sync.Mutex
	alCobrar    func()
	alConsultar func()
	overrideCob func(context.Context, pagosdominio.PedidoTerminalCobro) (pagosdominio.RespuestaTerminal, error)
	overrideCon func(context.Context, pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error)
	overrideCan func(context.Context, pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error)
}

func (t *terminalPointEspia) Cobrar(ctx context.Context, p pagosdominio.PedidoTerminalCobro) (pagosdominio.RespuestaTerminal, error) {
	t.mu.Lock()
	hook := t.alCobrar
	ov := t.overrideCob
	t.mu.Unlock()
	if hook != nil {
		hook()
	}
	if ov != nil {
		return ov(ctx, p)
	}
	return t.TerminalPoint.Cobrar(ctx, p)
}

func (t *terminalPointEspia) Consultar(ctx context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
	t.mu.Lock()
	hook := t.alConsultar
	ov := t.overrideCon
	t.mu.Unlock()
	if hook != nil {
		hook()
	}
	if ov != nil {
		return ov(ctx, p)
	}
	return t.TerminalPoint.Consultar(ctx, p)
}

func (t *terminalPointEspia) Cancelar(ctx context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
	t.mu.Lock()
	ov := t.overrideCan
	t.mu.Unlock()
	if ov != nil {
		return ov(ctx, p)
	}
	return t.TerminalPoint.Cancelar(ctx, p)
}

type entornoPoint struct {
	*entornoCobro
	tp     *terminalPointEspia
	avisos *avisosQR
	pagos  *pagosservicio.Servicio
	cfg    servicio.ConfigQR
	cuenta int64
}

func nuevoEntornoPoint(t *testing.T, tokenPoint registro.Secreto) *entornoPoint {
	t.Helper()
	if tokenPoint == "" {
		tokenPoint = "TEST-point-ok-1"
	}
	base := nuevoEntornoCobro(t)
	tp := &terminalPointEspia{TerminalPoint: pagosfalso.NuevaTerminalPoint(base.reloj)}
	e := &entornoPoint{
		entornoCobro: base,
		tp:           tp,
		avisos:       &avisosQR{},
		cfg:          servicio.ConfigQR{Integrado: true, Point: true, Vencimiento: 15 * time.Minute},
	}
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	aud := auditoria.NuevoServicio(e.reloj, e.base, append(pagosservicio.Acciones(), usuarios.Acciones()...)...)
	e.pagos = pagosservicio.Nuevo(e.base, pagossqlite.NuevoRepositorio(e.base).ConCifrador(cif), pagosusuarios.Nuevo(e.usu), e.reloj, aud).
		ConMercadoPago(pagosfalso.NuevaCuentasMP()).
		ConOrdenesMP(pagosfalso.NuevasOrdenesMP(e.reloj)).
		ConPoint(e.tp)

	ctx, pinD := conCaja(t), registro.Secreto(pinDuenoPrueba)
	if _, err := e.pagos.CrearCuit(ctx, pagosdominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Almacén"}, pinD); err != nil {
		t.Fatal(err)
	}
	e.cuenta = e.crearCuentaPoint("MP Point", tokenPoint, true, "TERM-1")
	e.reiniciar()
	e.prepararProducto("Aceite", 495_000, codPoint)
	e.prepararProducto("Queso", 1_000_000, codPoint2)
	return e
}

func (e *entornoPoint) crearCuentaPoint(nombre string, token registro.Secreto, admiteTarjeta bool, terminalID string) int64 {
	e.t.Helper()
	ctx, pinD := conCaja(e.t), registro.Secreto(pinDuenoPrueba)
	c, err := e.pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{
		CUIT:          "20123456786",
		Tipo:          pagosdominio.TipoCuentaManual,
		Nombre:        nombre,
		AdmiteQR:      true,
		AdmiteTarjeta: admiteTarjeta,
	}, pinD)
	if err != nil {
		e.t.Fatal(err)
	}
	if token != "" {
		if _, err := e.pagos.ConectarMP(ctx, c.ID, token, pinD); err != nil {
			e.t.Fatal(err)
		}
		if terminalID != "" {
			if _, err := e.pagos.GuardarTerminalMP(ctx, c.ID, terminalID, pinD); err != nil {
				e.t.Fatal(err)
			}
		}
	}
	return c.ID
}

func (e *entornoPoint) reiniciar() {
	contAdapt := poscont.Nuevo(e.cont)
	e.pos = servicio.NuevoCompleto(e.base, possqlite.NuevoRepositorio(e.base), contAdapt, poscat.Nuevo(e.cat),
		contAdapt, contAdapt, posusuarios.Nuevo(e.usu), e.outbox, e.reloj, e.aud, true, true, "preguntar", "no_imprimir").
		ConPagos(pospagos.Nuevo(e.pagos)).
		ConCobroQR(pospagos.Nuevo(e.pagos), func() servicio.ConfigQR { return e.cfg }, e.avisos)
}

func (e *entornoPoint) seguir() {
	e.t.Helper()
	if err := e.pos.SeguirCobrosQR(e.t.Context()); err != nil {
		e.t.Fatalf("SeguirCobrosQR: %v", err)
	}
}

func (e *entornoPoint) estados(venta int64) string {
	e.t.Helper()
	var s string
	if err := e.base.Lector().QueryRowContext(e.t.Context(), `SELECT v.estado || '/' || i.estado FROM venta v
		JOIN intento_cobro i ON i.venta_id = v.id WHERE v.id = ? ORDER BY i.numero DESC LIMIT 1`, venta).Scan(&s); err != nil {
		e.t.Fatalf("estados(%d): %v", venta, err)
	}
	return s
}

func (e *entornoPoint) quieroEstados(venta int64, quiero string) {
	e.t.Helper()
	if got := e.estados(venta); got != quiero {
		e.t.Fatalf("venta/intento = %s; quiero %s", got, quiero)
	}
}

func (e *entornoPoint) texto(q string, args ...any) string {
	e.t.Helper()
	var s string
	if err := e.base.Lector().QueryRowContext(e.t.Context(), q, args...).Scan(&s); err != nil {
		e.t.Fatalf("%s: %v", q, err)
	}
	return s
}

func (e *entornoPoint) sinPagosNiAjustes(ventaID int64) {
	e.t.Helper()
	if p := e.contar("SELECT count(*) FROM pago"); p != 0 {
		e.t.Fatalf("pagos = %d; quiero 0", p)
	}
	if o := e.contar("SELECT count(*) FROM outbox"); o != 0 {
		e.t.Fatalf("outbox = %d; quiero 0", o)
	}
	if a := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", ventaID); a != 0 {
		e.t.Fatalf("ajustes huérfanos = %d; quiero 0", a)
	}
}

// RF-53, RF-06, RN-03, RN-08, RN-12 @PC-2: flujo completo MP Point con y sin
// recargo en PB, AJUSTE solo al confirmar (sin huérfanos), un único PAGO
// TARJETA con id_externo único, outbox sin abrir cajón.
func TestCobroPoint_FlujoCompleto_SinYConRecargo_RF53_RN08_RN12(t *testing.T) {
	t.Run("sin recargo (cuotas 1, pb 0) y llamada fuera de tx", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		v := e.escanear(codPoint, 1)

		var alCobrar string
		e.tp.alCobrar = func() {
			alCobrar = e.estados(v.ID)
			ctx, cancelar := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancelar()
			if _, err := e.base.Escritor().ExecContext(ctx, "UPDATE intento_cobro SET respuesta_json = respuesta_json"); err != nil {
				t.Errorf("Cobrar corrió dentro de una transacción: %v", err)
			}
		}

		c, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta,
			MontoCentavos: 495_000,
			Cuotas:        1,
			RecargoPB:     0,
			Imprimir:      ptr(true),
		})
		if err != nil {
			t.Fatalf("IniciarCobroPoint: %v", err)
		}
		if alCobrar != "EsperandoPago/Creado" {
			t.Errorf("al cobrar = %q; quiero EsperandoPago/Creado", alCobrar)
		}
		if c.VentaID != v.ID || c.Medio != "POINT" || c.Estado != "EsperandoPago" || c.MontoCentavos != 495_000 {
			t.Fatalf("cobro = %+v", c)
		}
		e.sinPagosNiAjustes(v.ID)

		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.seguir()
		_, _ = e.pos.VerificarCobroQR(conCaja(t)) // ya confirmada: no duplica

		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", v.ID); n != 0 {
			t.Fatalf("sin recargo no debe crear AJUSTE, got %d", n)
		}
		if n := e.contar(`SELECT count(*) FROM pago p JOIN intento_cobro i ON i.id = p.intento_cobro_id
			WHERE p.venta_id = ? AND p.medio = 'TARJETA' AND p.cuenta_cobro_id = ? AND p.monto_centavos = 495000
			AND p.id_externo LIKE 'mp:PAY%' AND p.aprobado_manual = 0 AND p.estado = 'APROBADO'`, v.ID, e.cuenta); n != 1 {
			t.Fatalf("pago TARJETA integrado = %d; quiero 1", n)
		}
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'") != 1 {
			t.Fatal("pago u outbox duplicado")
		}
		if n := e.contar(`SELECT count(*) FROM outbox WHERE json_extract(payload_json, '$.abrir_cajon') = 0
			AND json_extract(payload_json, '$.imprimir') = 1`); n != 1 {
			t.Error("MP Point no debe abrir el cajón y debe respetar imprimir")
		}
	})

	t.Run("con recargo por cuotas en PB: AJUSTE solo al confirmar", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		v := e.escanear(codPoint2, 1) // $10.000 = 1_000_000

		c, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta,
			MontoCentavos: 1_000_000,
			Cuotas:        3,
			RecargoPB:     1500, // 15% = 150_000 -> total 1_150_000
			Imprimir:      ptr(false),
		})
		if err != nil {
			t.Fatalf("IniciarCobroPoint: %v", err)
		}
		if c.MontoCentavos != 1_150_000 || c.Medio != "POINT" {
			t.Fatalf("cobro = %+v; quiero monto 1_150_000 y medio POINT", c)
		}
		// Mientras espera pago, NO existe AJUSTE en el ticket.
		e.sinPagosNiAjustes(v.ID)

		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")

		if n := e.contar(`SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'
			AND importe_centavos = 150000`, v.ID); n != 1 {
			t.Fatalf("AJUSTE al confirmar = %d; quiero 1 de 150000", n)
		}
		if tot := e.contar("SELECT total_final_centavos FROM venta WHERE id = ?", v.ID); tot != 1_150_000 {
			t.Fatalf("total_final_centavos = %d; quiero 1150000", tot)
		}
		if aj := e.contar("SELECT ajustes_centavos FROM venta WHERE id = ?", v.ID); aj != 150_000 {
			t.Fatalf("ajustes_centavos = %d; quiero 150000", aj)
		}
		if n := e.contar(`SELECT count(*) FROM pago WHERE venta_id = ? AND medio = 'TARJETA'
			AND monto_centavos = 1150000 AND id_externo LIKE 'mp:PAY%'`, v.ID); n != 1 {
			t.Fatalf("pago TARJETA con recargo = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM outbox WHERE json_extract(payload_json, '$.abrir_cajon') = 0"); n != 1 {
			t.Error("no debe abrir cajón")
		}
	})

	t.Run("redondeo mitad lejos de cero en recargo PB (RN-08)", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		e.prepararProducto("Caramelo", 10_010, "7795555555555")
		v := e.escanear("7795555555555", 1)

		// 10_010 * 500 / 10_000 = 500.5 -> 501; total = 10_511
		c, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta,
			MontoCentavos: 10_010,
			Cuotas:        2,
			RecargoPB:     500,
			Imprimir:      ptr(false),
		})
		if err != nil {
			t.Fatalf("IniciarCobroPoint: %v", err)
		}
		if c.MontoCentavos != 10_511 {
			t.Fatalf("monto con redondeo mitad lejos de cero = %d; quiero 10511", c.MontoCentavos)
		}
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if tot := e.contar("SELECT total_final_centavos FROM venta WHERE id = ?", v.ID); tot != 10_511 {
			t.Fatalf("total_final_centavos = %d; quiero 10511", tot)
		}
	})

	t.Run("RN-12 id_externo único: pago externo ya usado no confirma otra venta", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		e.escanear(codPoint, 1)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		extUsado := e.texto("SELECT id_externo FROM pago LIMIT 1")

		// Segunda venta recibe el mismo id_externo desde la terminal: no se confirma.
		e.tp.mu.Lock()
		e.tp.overrideCon = func(_ context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
			return pagosdominio.RespuestaTerminal{
				Estado:    pagosdominio.TerminalAprobado,
				OrdenID:   p.OrdenID,
				PagoID:    extUsado[len("mp:"):],
				IDExterno: &extUsado,
				StatusMP:  "processed",
				Cuotas:    1,
			}, nil
		}
		e.tp.mu.Unlock()

		v2 := e.escanear(codPoint, 1)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}
		_ = e.pos.SeguirCobrosQR(t.Context())
		if got := e.estados(v2.ID); got == "Confirmada/Aprobado" {
			t.Fatalf("venta 2 no debía confirmarse con pago externo repetido: %s", got)
		}
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM outbox") != 1 {
			t.Fatal("se creó un segundo pago u outbox")
		}
	})
}

// RF-53, RF-07 @PC-2: validaciones previas para iniciar cobro Point.
func TestCobroPoint_ValidacionesPrevias_RF53_RF07(t *testing.T) {
	casos := []struct {
		nombre  string
		armar   func(e *entornoPoint, p *servicio.PedidoCobroPoint)
		sinPago bool
	}{
		{"mp_integracion_enabled apagado", func(e *entornoPoint, _ *servicio.PedidoCobroPoint) { e.cfg.Integrado = false }, true},
		{"mp_point deshabilitado en terminales", func(e *entornoPoint, _ *servicio.PedidoCobroPoint) { e.cfg.Point = false }, true},
		{"cuenta manual sin MP", func(e *entornoPoint, p *servicio.PedidoCobroPoint) {
			p.CuentaCobroID = e.crearCuentaPoint("Manual", "", true, "TERM-M")
		}, true},
		{"cuenta MP sin admite_tarjeta", func(e *entornoPoint, p *servicio.PedidoCobroPoint) {
			p.CuentaCobroID = e.crearCuentaPoint("Sin Tarjeta", "TEST-usuario-2-sintarj", false, "TERM-2")
		}, true},
		{"cuenta MP sin terminal_id", func(e *entornoPoint, p *servicio.PedidoCobroPoint) {
			p.CuentaCobroID = e.crearCuentaPoint("Sin Terminal", "TEST-usuario-3-sinterm", true, "")
		}, true},
		{"cuenta dada de baja", func(e *entornoPoint, p *servicio.PedidoCobroPoint) {
			if _, err := e.pagos.BajaCuenta(conCaja(e.t), p.CuentaCobroID, pinDuenoPrueba); err != nil {
				e.t.Fatal(err)
			}
		}, true},
		// T-PC2-07: el parcial ya vale (base <= restante); lo que no vale es pasarse del total.
		{"monto base mayor al restante", func(_ *entornoPoint, p *servicio.PedidoCobroPoint) { p.MontoCentavos++ }, true},
		{"cuotas menor a 1", func(_ *entornoPoint, p *servicio.PedidoCobroPoint) { p.Cuotas = 0 }, true},
		{"recargo negativo", func(_ *entornoPoint, p *servicio.PedidoCobroPoint) { p.RecargoPB = -100 }, true},
	}

	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			e := nuevoEntornoPoint(t, "TEST-point-ok-1")
			v := e.escanear(codPoint, 1)
			p := servicio.PedidoCobroPoint{
				CuentaCobroID: e.cuenta,
				MontoCentavos: 495_000,
				Cuotas:        1,
				RecargoPB:     0,
				Imprimir:      ptr(false),
			}
			c.armar(e, &p)
			if _, err := e.pos.IniciarCobroPoint(conCaja(t), p); err == nil {
				t.Fatal("esperaba error de validación previa")
			}
			if n := len(e.tp.LlamadasCobro()); n != 0 {
				t.Errorf("llamó a Cobrar %d veces; quiero 0", n)
			}
			if n := e.contar("SELECT count(*) FROM intento_cobro"); n != 0 {
				t.Errorf("creó %d intentos; quiero 0", n)
			}
			if got := e.texto("SELECT estado FROM venta WHERE id = ?", v.ID); got != "EnCurso" {
				t.Errorf("estado venta = %s; quiero EnCurso", got)
			}
		})
	}

	t.Run("repetir IniciarCobroPoint idéntico no crea otro intento ni llama Cobrar", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		e.escanear(codPoint, 1)
		p := servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 3, RecargoPB: 1500, Imprimir: ptr(false),
		}
		c1, err := e.pos.IniciarCobroPoint(conCaja(t), p)
		if err != nil {
			t.Fatal(err)
		}
		c2, err := e.pos.IniciarCobroPoint(conCaja(t), p)
		if err != nil {
			t.Fatal(err)
		}
		if c1.Numero != c2.Numero || len(e.tp.LlamadasCobro()) != 1 || e.contar("SELECT count(*) FROM intento_cobro") != 1 {
			t.Fatalf("repetido creó duplicado: c1=%+v c2=%+v cobros=%d", c1, c2, len(e.tp.LlamadasCobro()))
		}
	})
}

// RF-53 @PC-2: 409 already_queued_order_for_terminal (ErrTerminalOcupada)
// rechaza el intento y vuelve la venta a EnCurso sin dejar AJUSTE huérfano.
func TestCobroPoint_TerminalOcupada409_RF53(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ocupada-1")
	v := e.escanear(codPoint2, 1)

	_, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
		CuentaCobroID: e.cuenta,
		MontoCentavos: 1_000_000,
		Cuotas:        3,
		RecargoPB:     1500,
		Imprimir:      ptr(false),
	})
	if codigoPos(err) != "terminal_ocupada" {
		t.Fatalf("err = %v; quiero código terminal_ocupada", err)
	}
	e.quieroEstados(v.ID, "EnCurso/Rechazado")
	e.sinPagosNiAjustes(v.ID)
	if tot := e.contar("SELECT total_final_centavos FROM venta WHERE id = ?", v.ID); tot != 1_000_000 {
		t.Errorf("total_final_centavos = %d; quiero 1000000 sin recargo", tot)
	}
}

// CP-22, RN-14, RNF-13 @PC-2: timeout en Cobrar o durante la espera donde la
// terminal sí aprobó: Consultar obligatorio recupera la aprobación y confirma
// con un único PAGO, sin emitir un segundo Cobrar.
func TestCobroPoint_TimeoutRecuperable_CP22(t *testing.T) {
	t.Run("timeout en Cobrar (sin OrdenID) recupera por Consultar sin segundo Cobrar", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-timeout-ok-1")
		v := e.escanear(codPoint2, 1)

		c, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta,
			MontoCentavos: 1_000_000,
			Cuotas:        3,
			RecargoPB:     1500,
			Imprimir:      ptr(false),
		})
		if err != nil {
			t.Fatalf("IniciarCobroPoint en timeout inicial: %v", err)
		}
		if c.VentaID != v.ID || c.Medio != "POINT" {
			t.Fatalf("cobro = %+v", c)
		}
		e.sinPagosNiAjustes(v.ID)
		if n := len(e.tp.LlamadasCobro()); n != 1 {
			t.Fatalf("LlamadasCobro tras Iniciar = %d; quiero 1", n)
		}

		// La terminal aprobó luego de 10s; Consultar obligatorio recupera la orden.
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")

		cobros := e.tp.LlamadasCobro()
		if len(cobros) != 1 {
			// Si reenviara idempotente, al menos misma clave; preferimos 1 solo Cobrar vía Consultar.
			for _, p := range cobros {
				if p.ClaveIdempotencia != cobros[0].ClaveIdempotencia || p.ReferenciaExterna != cobros[0].ReferenciaExterna {
					t.Fatalf("emitió segundo Cobrar con otra clave/referencia: %+v", cobros)
				}
			}
			t.Fatalf("LlamadasCobro = %d; quiero 1 (Consultar sin segundo Cobrar)", len(cobros))
		}
		if len(e.tp.LlamadasConsulta()) == 0 {
			t.Fatal("esperaba al menos una llamada a Consultar")
		}
		if n := e.contar("SELECT count(*) FROM pago WHERE venta_id = ? AND monto_centavos = 1150000 AND id_externo LIKE 'mp:PAY%'", v.ID); n != 1 {
			t.Fatalf("pagos = %d; quiero 1 único PAGO", n)
		}
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE' AND importe_centavos = 150000", v.ID); n != 1 {
			t.Fatalf("AJUSTE = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'"); n != 1 {
			t.Fatalf("outbox = %d; quiero 1", n)
		}
	})

	t.Run("timeout durante espera donde la terminal aprobó", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		v := e.escanear(codPoint, 1)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}

		e.tp.FallarCon(pagosdominio.ErrMPSinConexion)
		for range 3 {
			e.seguir()
		}
		a, err := e.pos.CobroQRActual(conCaja(t))
		if err != nil || a == nil || !a.SinConexion {
			t.Fatalf("tras 3 fallos = %+v, %v; quiero SinConexion", a, err)
		}
		e.sinPagosNiAjustes(v.ID)

		e.tp.ApruebaSiempre()
		e.reloj.Avanzar(10 * time.Second)
		res, err := e.pos.VerificarCobroQR(conCaja(t))
		if err != nil || res.Estado != "Aprobado" {
			t.Fatalf("VerificarCobroQR = %+v, %v", res, err)
		}
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if n := len(e.tp.LlamadasCobro()); n != 1 {
			t.Errorf("LlamadasCobro = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM pago WHERE venta_id = ?", v.ID); n != 1 {
			t.Fatalf("pagos = %d; quiero 1", n)
		}
	})
}

// CP-36, RN-03 @PC-2: tras rechazo o vencimiento, el nuevo intento lleva
// idempotency_key y external_reference nuevas (venta-{id}-{n+1}) y nunca deja
// dos pagos ni AJUSTE huérfano.
func TestCobroPoint_NuevoIntentoTrasRechazoOVencimiento_CP36(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-rechaza-1")
	v := e.escanear(codPoint2, 1)

	if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
		CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 3, RecargoPB: 1500, Imprimir: ptr(false),
	}); err != nil {
		t.Fatal(err)
	}
	e.reloj.Avanzar(10 * time.Second)
	e.seguir()
	e.quieroEstados(v.ID, "EnCurso/Rechazado")
	e.sinPagosNiAjustes(v.ID)

	// Reemplazo del token al bueno en la misma cuenta y reintento 2.
	if _, err := e.pagos.ConectarMP(conCaja(t), e.cuenta, "TEST-point-ok-1", pinDuenoPrueba); err != nil {
		t.Fatal(err)
	}
	c2, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
		CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 3, RecargoPB: 1500, Imprimir: ptr(false),
	})
	if err != nil {
		t.Fatalf("intento 2: %v", err)
	}
	if c2.Numero != 2 {
		t.Fatalf("numero = %d; quiero 2", c2.Numero)
	}

	cobros := e.tp.LlamadasCobro()
	if len(cobros) != 2 {
		t.Fatalf("cobros = %d; quiero 2", len(cobros))
	}
	p1, p2 := cobros[0], cobros[1]
	if p1.ClaveIdempotencia == p2.ClaveIdempotencia {
		t.Errorf("reusó ClaveIdempotencia: %s", p2.ClaveIdempotencia)
	}
	if p1.ReferenciaExterna != fmt.Sprintf("venta-%d-1", v.ID) || p2.ReferenciaExterna != fmt.Sprintf("venta-%d-2", v.ID) {
		t.Errorf("referencias = %q y %q", p1.ReferenciaExterna, p2.ReferenciaExterna)
	}

	// Simulamos vencimiento en intento 2 y reintento 3.
	e.tp.mu.Lock()
	e.tp.overrideCon = func(_ context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
		return pagosdominio.RespuestaTerminal{
			Estado:   pagosdominio.TerminalCancelado,
			OrdenID:  p.OrdenID,
			StatusMP: "expired",
		}, nil
	}
	e.tp.mu.Unlock()
	e.seguir()
	e.quieroEstados(v.ID, "EnCurso/Vencido")
	e.sinPagosNiAjustes(v.ID)

	e.tp.mu.Lock()
	e.tp.overrideCon = nil
	e.tp.mu.Unlock()
	c3, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
		CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 1, RecargoPB: 0, Imprimir: ptr(false),
	})
	if err != nil || c3.Numero != 3 {
		t.Fatalf("intento 3 = %+v, %v", c3, err)
	}
	e.reloj.Avanzar(10 * time.Second)
	e.seguir()
	e.quieroEstados(v.ID, "Confirmada/Aprobado")
	if n := e.contar("SELECT count(*) FROM pago"); n != 1 {
		t.Fatalf("pagos = %d; quiero 1", n)
	}
}

// RF-53, RN-03 @PC-2: cancelación 200 inmediata y 202 Accepted (CancelacionPendiente)
// donde el poller sigue consultando hasta canceled o processed.
func TestCobroPoint_Cancelar200Y202_RF53(t *testing.T) {
	t.Run("200 cancela inmediato sin AJUSTE", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		v := e.escanear(codPoint2, 1)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 3, RecargoPB: 1500, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}
		c, err := e.pos.CancelarCobroQR(conCaja(t))
		if err != nil || c.Estado != "Cancelado" {
			t.Fatalf("CancelarCobroQR = %+v, %v; quiero Cancelado", c, err)
		}
		e.quieroEstados(v.ID, "EnCurso/Cancelado")
		e.sinPagosNiAjustes(v.ID)
	})

	t.Run("202 Accepted sigue consultándose hasta canceled", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-202-1")
		v := e.escanear(codPoint2, 1)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 3, RecargoPB: 1500, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}

		c, err := e.pos.CancelarCobroQR(conCaja(t))
		if err != nil {
			t.Fatalf("CancelarCobroQR 202: %v", err)
		}
		if c.Estado != "EsperandoPago" {
			t.Fatalf("tras 202 debe seguir EsperandoPago hasta confirmación final; got %+v", c)
		}
		e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")

		// Antes de 2s sigue en cancelación pendiente; a los 2s resuelve canceled.
		e.seguir()
		e.quieroEstados(v.ID, "EsperandoPago/EsperandoPago")

		e.reloj.Avanzar(2 * time.Second)
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Cancelado")
		e.sinPagosNiAjustes(v.ID)
	})

	t.Run("202 Accepted pero terminal aprobó antes: confirma sin perder pago", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-202-1")
		v := e.escanear(codPoint, 1)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}
		// Override: cancelar devuelve 202 (CancelacionPendiente) pero Consultar ya ve processed.
		e.tp.mu.Lock()
		e.tp.overrideCan = func(_ context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
			return pagosdominio.RespuestaTerminal{
				Estado:               pagosdominio.TerminalPendiente,
				OrdenID:              p.OrdenID,
				StatusMP:             "at_terminal",
				CancelacionPendiente: true,
			}, nil
		}
		ext := "mp:PAY-202-OK"
		e.tp.overrideCon = func(_ context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
			return pagosdominio.RespuestaTerminal{
				Estado:    pagosdominio.TerminalAprobado,
				OrdenID:   p.OrdenID,
				PagoID:    "PAY-202-OK",
				IDExterno: &ext,
				StatusMP:  "processed",
				Cuotas:    1,
			}, nil
		}
		e.tp.mu.Unlock()

		c, err := e.pos.CancelarCobroQR(conCaja(t))
		if err != nil {
			t.Fatalf("CancelarCobroQR: %v", err)
		}
		// Puede haber confirmado en el Consultar inmediato tras 202 o en el siguiente seguir().
		if c.Estado == "EsperandoPago" {
			e.seguir()
		}
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if n := e.contar("SELECT count(*) FROM pago WHERE id_externo = 'mp:PAY-202-OK'"); n != 1 {
			t.Fatalf("pagos = %d; quiero 1", n)
		}
	})
}

// RN-14, RN-21 @PC-2: pase a carga manual por PasarCobroQRAManual tras Timeout,
// caída o action_required: ejecuta Consultar obligatorio; si no aprobó, cierra
// el intento a Cancelado, devuelve la venta intacta a EnCurso sin AJUSTE,
// audita COBRO_POINT_MANUAL y permite cobrar manualmente por el monto completo;
// si el Consultar previo había aprobado, confirma la venta en vez de pasar.
func TestCobroPoint_PasarAManual_RN14(t *testing.T) {
	t.Run("con MP respondiendo normal rechaza PasarCobroQRAManual", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		e.escanear(codPoint, 1)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}
		if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); codigoPos(err) != "mp_responde" {
			t.Fatalf("err = %v; quiero mp_responde", err)
		}
	})

	t.Run("tras caída / Timeout ejecuta Consultar, queda Timeout pasado a mano, audita COBRO_POINT_MANUAL y cobra monto completo", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		v := e.escanear(codPoint2, 1) // 1_000_000
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 3, RecargoPB: 1500, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}

		e.tp.FallarCon(pagosdominio.ErrMPSinConexion)
		for range 3 {
			e.seguir()
		}
		consultasAntes := len(e.tp.LlamadasConsulta())

		res, err := e.pos.PasarCobroQRAManual(conCaja(t))
		if err != nil {
			t.Fatalf("PasarCobroQRAManual: %v", err)
		}
		// T-PC2-07 (cambia, P5): ya no pasa a Cancelado; queda Timeout con pasado_manual hasta que MP lo cierre.
		if res.Estado != "Timeout" {
			t.Errorf("estado intento tras pasar a manual Point = %q; quiero Timeout", res.Estado)
		}
		if len(e.tp.LlamadasConsulta()) <= consultasAntes {
			t.Error("RN-14: PasarCobroQRAManual debe ejecutar Consultar obligatorio antes de pasar a manual")
		}
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		e.sinPagosNiAjustes(v.ID)
		if tot := e.contar("SELECT total_final_centavos FROM venta WHERE id = ?", v.ID); tot != 1_000_000 {
			t.Fatalf("total_final_centavos = %d; quiero 1000000 intacto", tot)
		}
		if !slices.Contains(servicio.Acciones(), "COBRO_POINT_MANUAL") {
			t.Error("Acciones() debe incluir COBRO_POINT_MANUAL")
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_POINT_MANUAL'"); n != 1 {
			t.Fatalf("auditorías COBRO_POINT_MANUAL = %d; quiero 1", n)
		}

		// Cobro manual posterior por el monto completo ($10.000) funciona sin errores.
		if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{
			Tramos: []dominio.TramoCobro{{
				Medio:                    dominio.MedioEfectivo,
				MontoCentavos:            1_000_000,
				EfectivoRecibidoCentavos: cent(1_000_000),
			}},
		}); err != nil {
			t.Fatalf("cobro manual tras RN-14: %v", err)
		}
		if got := e.texto("SELECT estado FROM venta WHERE id = ?", v.ID); got != "Confirmada" {
			t.Errorf("estado final = %s; quiero Confirmada", got)
		}
	})

	t.Run("tras action_required permite PasarCobroQRAManual (queda Timeout) sin AJUSTE y con auditoría", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-action-1")
		v := e.escanear(codPoint2, 1)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 3, RecargoPB: 1500, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}
		e.seguir() // recibe action_required

		consultasAntes := len(e.tp.LlamadasConsulta())
		res, err := e.pos.PasarCobroQRAManual(conCaja(t))
		if err != nil {
			t.Fatalf("PasarCobroQRAManual en action_required: %v", err)
		}
		if res.Estado != "Timeout" { // T-PC2-07 (cambia): antes Cancelado
			t.Errorf("estado = %q; quiero Timeout", res.Estado)
		}
		if len(e.tp.LlamadasConsulta()) <= consultasAntes {
			t.Error("debe consultar antes de pasar a manual")
		}
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		e.sinPagosNiAjustes(v.ID)
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_POINT_MANUAL'"); n != 1 {
			t.Fatalf("auditorías COBRO_POINT_MANUAL = %d; quiero 1", n)
		}
	})

	t.Run("RN-14 si Consultar previo en PasarCobroQRAManual encuentra aprobación, confirma en vez de pasar", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		v := e.escanear(codPoint2, 1)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 3, RecargoPB: 1500, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}

		e.tp.FallarCon(pagosdominio.ErrMPSinConexion)
		for range 3 {
			e.seguir()
		}
		// Vuelve la red y la terminal ya aprobó antes de que el cajero toque Pasar a Manual.
		e.tp.ApruebaSiempre()
		e.reloj.Avanzar(10 * time.Second)

		res, err := e.pos.PasarCobroQRAManual(conCaja(t))
		if err != nil {
			t.Fatalf("PasarCobroQRAManual cuando ya aprobó: %v", err)
		}
		if res.Estado != "Aprobado" {
			t.Errorf("estado = %q; quiero Aprobado (no debía pasar a manual)", res.Estado)
		}
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if n := e.contar("SELECT count(*) FROM pago WHERE venta_id = ? AND monto_centavos = 1150000", v.ID); n != 1 {
			t.Fatalf("pagos = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE' AND importe_centavos = 150000", v.ID); n != 1 {
			t.Fatalf("AJUSTE = %d; quiero 1", n)
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_POINT_MANUAL'"); n != 0 {
			t.Errorf("no debía auditar COBRO_POINT_MANUAL si confirmó, got %d", n)
		}
	})
}

// Revisión T-PC2-06:
//   - Hallazgo 1: fallarPoint desde Creado hacia Vencido/Cancelado pasa por EsperandoPago (nunca Timeout -> Vencido).
//   - Hallazgo 2: tras 429 en IniciarCobroPoint, un rechazo definitivo posterior en avanzarPoint
//     rechaza el intento (Creado -> Rechazado) y devuelve la venta a EnCurso; y si OrdenID == ""
//     pasado VenceEn + margen, cierra sin seguir emitiendo POST /v1/orders vencidos.
//   - Hallazgo 3: si Point informa MontoCentavos distinto al intento, rechaza confirmación y audita.
func TestCobroPoint_Reenvio429RechazoYVencimientoSinOrden_RF53_RN03(t *testing.T) {
	rechazos := []struct {
		nombre string
		err    error
	}{
		{"ErrTerminalOcupada", pagosdominio.ErrTerminalOcupada},
		{"ErrOrdenMPRechazada", pagosdominio.ErrOrdenMPRechazada},
		{"ErrMPTokenRechazado", pagosdominio.ErrMPTokenRechazado},
	}

	for _, tc := range rechazos {
		t.Run("429 inicial seguido de "+tc.nombre+" rechaza Creado->Rechazado", func(t *testing.T) {
			e := nuevoEntornoPoint(t, "TEST-point-limite5-1")
			v := e.escanear(codPoint2, 1)

			c, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
				CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 3, RecargoPB: 1500, Imprimir: ptr(false),
			})
			if err != nil {
				t.Fatalf("IniciarCobroPoint con 429: %v", err)
			}
			if c.Estado != "Creado" {
				t.Fatalf("estado inicial tras 429 = %s; quiero Creado", c.Estado)
			}
			e.quieroEstados(v.ID, "EsperandoPago/Creado")

			// Pasada la espera del 429, el reintento en avanzarPoint recibe rechazo definitivo.
			e.reloj.Avanzar(6 * time.Second)
			e.tp.FallarCon(tc.err)
			e.seguir()

			e.quieroEstados(v.ID, "EnCurso/Rechazado")
			e.sinPagosNiAjustes(v.ID)
			if tot := e.contar("SELECT total_final_centavos FROM venta WHERE id = ?", v.ID); tot != 1_000_000 {
				t.Errorf("total_final_centavos = %d; quiero 1000000 intacto", tot)
			}
		})
	}

	t.Run("Creado sin OrdenID (tras 429) pasado VenceEn + margen cierra Vencido vía EsperandoPago sin nuevo POST", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-limite5-1")
		v := e.escanear(codPoint, 1)

		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}
		e.quieroEstados(v.ID, "EsperandoPago/Creado")
		cobrosIniciales := len(e.tp.LlamadasCobro())

		// Avanza pasado vencimiento (15m) + margen (30s).
		e.reloj.Avanzar(16 * time.Minute)
		e.seguir()

		e.quieroEstados(v.ID, "EnCurso/Vencido")
		e.sinPagosNiAjustes(v.ID)
		if got := len(e.tp.LlamadasCobro()); got != cobrosIniciales {
			t.Errorf("LlamadasCobro = %d; no debía emitir otro POST vencido (tenía %d)", got, cobrosIniciales)
		}
		if got := len(e.tp.LlamadasConsulta()); got != 0 {
			t.Errorf("LlamadasConsulta = %d; no debía consultar sin orden vencida", got)
		}
	})

	t.Run("Timeout sin OrdenID pasado VenceEn + margen cierra Cancelado sin emitir POST vencido", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-caido-1")
		v := e.escanear(codPoint, 1)

		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}
		e.quieroEstados(v.ID, "EsperandoPago/Timeout")
		cobrosIniciales := len(e.tp.LlamadasCobro())

		e.reloj.Avanzar(16 * time.Minute)
		e.seguir()

		e.quieroEstados(v.ID, "EnCurso/Cancelado")
		e.sinPagosNiAjustes(v.ID)
		// Auditoría 2026-12-22, M1: el cliente pudo haber pagado. No se dice «venció»: se avisa y se audita, como con QR.
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionCobroQRSinConfirmar); n != 1 {
			t.Errorf("auditorías de cobro sin confirmar = %d; quiero 1", n)
		}
		if l, err := e.pos.PagosQRSinVenta(conCaja(t)); err != nil || len(l) != 1 || !strings.Contains(l[0].Mensaje, "cobro con tarjeta") ||
			!strings.Contains(l[0].Mensaje, "revisá en Mercado Pago") {
			t.Errorf("aviso = %+v, %v; quiero «cobro con tarjeta… revisá en Mercado Pago»", l, err)
		}
		if av := e.avisos.de("cobro_qr"); len(av) == 0 || av[len(av)-1]["sin_confirmar"] != true {
			t.Errorf("último cobro_qr = %v; quiero sin_confirmar", av)
		}
		if got := len(e.tp.LlamadasCobro()); got != cobrosIniciales {
			t.Errorf("LlamadasCobro = %d; no debía emitir otro POST vencido", got)
		}
		if got := len(e.tp.LlamadasConsulta()); got != 0 {
			t.Errorf("LlamadasConsulta = %d; no debía reenviar POST vía Consultar vencido", got)
		}
	})

	t.Run("Cobrar tras 429 con respuesta inmediata canceled transiciona a Cancelado y EnCurso", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-limite5-1")
		v := e.escanear(codPoint, 1)
		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
			CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1, Imprimir: ptr(false),
		}); err != nil {
			t.Fatal(err)
		}
		e.quieroEstados(v.ID, "EsperandoPago/Creado")

		e.reloj.Avanzar(6 * time.Second)
		e.tp.mu.Lock()
		e.tp.overrideCob = func(_ context.Context, _ pagosdominio.PedidoTerminalCobro) (pagosdominio.RespuestaTerminal, error) {
			return pagosdominio.RespuestaTerminal{
				Estado:   pagosdominio.TerminalCancelado,
				OrdenID:  "ORD-CAN-1",
				StatusMP: "canceled",
			}, nil
		}
		e.tp.mu.Unlock()
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Cancelado")
		e.sinPagosNiAjustes(v.ID)
	})
}

func TestCobroPoint_MontoDistintoNoConfirmaYAvisa_RF53(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	v := e.escanear(codPoint2, 1) // 1_000_000

	if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
		CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 3, RecargoPB: 1500, Imprimir: ptr(false),
	}); err != nil {
		t.Fatal(err)
	}

	ext := "mp:PAY-MONTO-MAL"
	e.tp.mu.Lock()
	e.tp.overrideCon = func(_ context.Context, p pagosdominio.PedidoTerminalEstado) (pagosdominio.RespuestaTerminal, error) {
		return pagosdominio.RespuestaTerminal{
			Estado:        pagosdominio.TerminalAprobado,
			OrdenID:       p.OrdenID,
			PagoID:        "PAY-MONTO-MAL",
			IDExterno:     &ext,
			MontoCentavos: 100, // intento era 1_150_000
			StatusMP:      "processed",
			Cuotas:        3,
		}, nil
	}
	e.tp.mu.Unlock()

	e.seguir()

	e.quieroEstados(v.ID, "EsperandoPago/Timeout")
	e.sinPagosNiAjustes(v.ID)

	quiero := "Mercado Pago informa un pago de " + dinero.FormatearPantalla(100) + " y el cobro era de " +
		dinero.FormatearPantalla(1_150_000) + ". Revisalo en Mercado Pago."
	a, err := e.pos.CobroQRActual(conCaja(t))
	if err != nil || a == nil || !a.RevisarPago || a.Mensaje != quiero {
		t.Fatalf("CobroQRActual = %+v, %v; quiero RevisarPago=true y %q", a, err, quiero)
	}
	for nombre, fn := range map[string]func() error{
		"verificar": func() error { _, err := e.pos.VerificarCobroQR(conCaja(t)); return err },
		"cancelar":  func() error { _, err := e.pos.CancelarCobroQR(conCaja(t)); return err },
	} {
		err := fn()
		if codigoPos(err) != "pago_no_coincide" || !strings.Contains(err.Error(), quiero) {
			t.Fatalf("%s: err = %v; quiero pago_no_coincide con %q", nombre, err, quiero)
		}
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRNoCoincide); n != 1 {
		t.Fatalf("auditorías PAGO_QR_NO_COINCIDE = %d; quiero 1", n)
	}
}

// ---------------------------------------------------------------------------
// T-PC2-07, tanda 2b: Point en mixtos (recargo atómico) y Point pasado a mano.
// Sin símbolos nuevos: IniciarCobroPoint acepta una base <= restante; los
// códigos de error nuevos son "intento_sin_resolver" y "pago_sin_cerrar".
// ---------------------------------------------------------------------------

const (
	sinResolverPoint = "Esta venta (o la cuenta MP Point, venta 1) tiene un cobro pasado a mano que Mercado Pago todavía no cerró. Cobrá a mano o en efectivo."
	pagoSinCerrarPnt = "El cliente ya pagó $4.950 por Mercado Pago. Cobrá esta venta con esa cuenta para cerrarla " +
		"(el pago se vincula solo); no la canceles ni la cambies."
)

// cuentaQR da de alta una cuenta MP con QR (usuario 9) en la caja falsa.
func (e *entornoPoint) cuentaQR(nombre string) int64 {
	e.t.Helper()
	id := e.crearCuentaPoint(nombre, "TEST-usuario-9-qr", false, "")
	if _, err := e.pagos.ElegirCajaMP(conCaja(e.t), id, "S1", "CAJA1", registro.Secreto(pinDuenoPrueba)); err != nil {
		e.t.Fatal(err)
	}
	return id
}

// conTerminalManual deja lista la terminal falsa para el cobro de tarjeta a mano.
func (e *entornoPoint) conTerminalManual() { e.pagos.ConTerminal(pagosfalso.NuevaTerminal()) }

func (e *entornoPoint) iniciarPoint(base int64, cuotas int, pb dinero.PuntosBasicos) servicio.CobroQR {
	e.t.Helper()
	c, err := e.pos.IniciarCobroPoint(conCaja(e.t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta,
		MontoCentavos: dinero.Centavos(base), Cuotas: cuotas, RecargoPB: pb, Imprimir: ptr(false)})
	if err != nil {
		e.t.Fatalf("IniciarCobroPoint(%d): %v", base, err)
	}
	return c
}

func (e *entornoPoint) cajonesAbiertos() int {
	return e.contar(`SELECT count(*) FROM outbox WHERE json_extract(payload_json, '$.abrir_cajon') = 1`)
}

// aManualPoint lleva el cobro Point abierto a "pasado a mano" con la red caída (RN-14).
func (e *entornoPoint) aManualPoint() {
	e.t.Helper()
	e.tp.FallarCon(pagosdominio.ErrMPSinConexion)
	for range 3 {
		e.seguir()
	}
	if _, err := e.pos.PasarCobroQRAManual(conCaja(e.t)); err != nil {
		e.t.Fatalf("PasarCobroQRAManual: %v", err)
	}
	e.tp.ApruebaSiempre()
}

// otroServicio es un servicio nuevo sobre la misma base, como tras un reinicio.
func (e *entornoPoint) otroServicio() *servicio.Servicio {
	contAdapt := poscont.Nuevo(e.cont)
	return servicio.NuevoCompleto(e.base, possqlite.NuevoRepositorio(e.base), contAdapt, poscat.Nuevo(e.cat),
		contAdapt, contAdapt, posusuarios.Nuevo(e.usu), e.outbox, e.reloj, e.aud, true, true, "preguntar", "no_imprimir").
		ConPagos(pospagos.Nuevo(e.pagos)).
		ConCobroQR(pospagos.Nuevo(e.pagos), func() servicio.ConfigQR { return e.cfg }, e.avisos)
}

func (e *entornoPoint) tarjetaManual(base int64, cuotas int, pb dinero.PuntosBasicos) dominio.TramoCobro {
	return dominio.TramoCobro{Medio: dominio.MedioTarjeta, MontoCentavos: dinero.Centavos(base), CuentaCobroID: &e.cuenta,
		MarcaTarjeta: ptrS("Visa"), Ultimos4: ptrS("1234"), Cuotas: ptrI(cuotas), RecargoPB: pb, Lote: ptrS("001"), Cupon: ptrS("0042")}
}

// RF-06, RF-53, RN-04, RN-08 "QR + Point": Point al final o primero, con AJUSTE solo al aprobar
// y totales exactos; el recargo no se mezcla con el tramo QR.
func TestCobroMixto_DosDigitales_Y_PointRecargo(t *testing.T) {
	t.Run("QR 4.000 primero y Point 6.000 con 15% al final", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		cuentaQR := e.cuentaQR("MP QR")
		v := e.escanear(codPoint2, 1) // $10.000
		if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuentaQR, MontoCentavos: 400_000}); err != nil {
			t.Fatal(err)
		}
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
		e.sinPagosNiAjustes(v.ID)

		if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta,
			MontoCentavos: 600_001, Cuotas: 3, RecargoPB: 1500}); err == nil {
			t.Fatal("aceptó una base mayor al restante")
		}
		if len(e.tp.LlamadasCobro()) != 0 || e.contar("SELECT count(*) FROM intento_cobro") != 1 {
			t.Fatal("el rechazo llamó a la terminal o dejó un intento")
		}
		c := e.iniciarPoint(600_000, 3, 1500) // recargo 90.000
		if c.MontoCentavos != 690_000 || c.Medio != "POINT" || c.Numero != 2 {
			t.Fatalf("cobro Point = %+v; quiero 690000 (base + recargo), intento 2", c)
		}
		e.sinPagosNiAjustes(v.ID) // el AJUSTE recién nace al aprobar

		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE' AND importe_centavos = 90000", v.ID); n != 1 ||
			e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", v.ID) != 1 {
			t.Fatalf("AJUSTE de 90000 = %d; quiero exactamente 1", n)
		}
		if e.contar("SELECT total_final_centavos FROM venta WHERE id = ?", v.ID) != 1_090_000 || e.contar("SELECT ajustes_centavos FROM venta WHERE id = ?", v.ID) != 90_000 {
			t.Fatal("total_final tiene que ser 1090000 con 90000 de ajustes")
		}
		if e.contar("SELECT count(*) FROM pago WHERE medio = 'QR' AND monto_centavos = 400000 AND cuenta_cobro_id = ? AND id_externo LIKE 'mp:PAY%' AND aprobado_manual = 0", cuentaQR) != 1 ||
			e.contar("SELECT count(*) FROM pago WHERE medio = 'TARJETA' AND monto_centavos = 690000 AND cuenta_cobro_id = ? AND id_externo LIKE 'mp:PAY%' AND aprobado_manual = 0", e.cuenta) != 1 ||
			e.contar("SELECT sum(monto_centavos) FROM pago") != 1_090_000 || e.contar("SELECT count(*) FROM pago") != 2 {
			t.Fatal("tienen que ser 2 PAGO integrados que suman 1090000")
		}
		if e.contar("SELECT count(*) FROM outbox") != 1 || e.cajonesAbiertos() != 0 {
			t.Fatal("un solo VentaConfirmada y sin cajón")
		}
	})

	t.Run("Point 4.000 con 10% primero y QR por el restante al final", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		cuentaQR := e.cuentaQR("MP QR")
		v := e.escanear(codPoint2, 1)
		if c := e.iniciarPoint(400_000, 2, 1000); c.MontoCentavos != 440_000 { // recargo 40.000
			t.Fatalf("cobro Point = %+v; quiero 440000", c)
		}
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE' AND importe_centavos = 40000", v.ID); n != 1 {
			t.Fatalf("AJUSTE de 40000 = %d; quiero 1 ya aprobado el 1.º tramo", n)
		}
		if e.contar("SELECT total_final_centavos FROM venta WHERE id = ?", v.ID) != 1_040_000 || e.contar("SELECT count(*) FROM pago") != 0 || e.contar("SELECT count(*) FROM outbox") != 0 {
			t.Fatal("tras el 1.º tramo: total 1040000 y todavía sin PAGO ni outbox")
		}
		if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuentaQR, MontoCentavos: 600_001}); err == nil {
			t.Fatal("aceptó un QR mayor al restante de 600000")
		}
		if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuentaQR, MontoCentavos: 600_000}); err != nil {
			t.Fatal(err)
		}
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago WHERE medio = 'TARJETA' AND monto_centavos = 440000") != 1 ||
			e.contar("SELECT count(*) FROM pago WHERE medio = 'QR' AND monto_centavos = 600000") != 1 ||
			e.contar("SELECT sum(monto_centavos) FROM pago") != 1_040_000 || e.contar("SELECT count(*) FROM pago") != 2 {
			t.Fatal("tienen que ser TARJETA 440000 + QR 600000")
		}
		if e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", v.ID) != 1 ||
			e.contar("SELECT count(*) FROM outbox") != 1 || e.cajonesAbiertos() != 0 {
			t.Fatal("1 solo AJUSTE, 1 solo VentaConfirmada y sin cajón")
		}
	})
}

// RN-08, RN-14, CP-22 "recargo atómico e idempotente": el processed llega dos veces (la vuelta ya había
// consultado cuando otro servicio, como tras un reinicio, lo entregó antes): 1 solo AJUSTE, y la venta
// sigue EsperandoPago con su tramo Aprobado.
func TestPointRecargoMixto_Idempotente(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	v := e.escanear(codPoint2, 1)                                          // $10.000
	if c := e.iniciarPoint(400_000, 3, 1500); c.MontoCentavos != 460_000 { // recargo 60.000
		t.Fatalf("cobro Point = %+v; quiero 460000", c)
	}
	e.reloj.Avanzar(10 * time.Second)

	var entradas atomic.Int32
	e.tp.mu.Lock()
	e.tp.alConsultar = func() {
		if entradas.Add(1) != 1 {
			return
		}
		if err := e.otroServicio().SeguirCobrosQR(t.Context()); err != nil { // entrega completa del processed
			t.Errorf("servicio nuevo: %v", err)
		}
	}
	e.tp.mu.Unlock()
	e.seguir() // esta vuelta ya tenía el processed en la mano: no puede duplicar ni fallar

	e.quieroEstados(v.ID, "EsperandoPago/Aprobado")
	chequear := func(donde string) {
		t.Helper()
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", v.ID); n != 1 {
			t.Fatalf("%s: AJUSTE = %d; quiero 1", donde, n)
		}
		if e.contar("SELECT total_final_centavos FROM venta WHERE id = ?", v.ID) != 1_060_000 || e.contar("SELECT ajustes_centavos FROM venta WHERE id = ?", v.ID) != 60_000 {
			t.Fatalf("%s: total_final tiene que ser 1060000 con 60000 de ajustes", donde)
		}
		if e.contar("SELECT count(*) FROM pago") != 0 || e.contar("SELECT count(*) FROM outbox") != 0 {
			t.Fatalf("%s: no tiene que haber PAGO ni outbox con la venta sin cubrir", donde)
		}
		e.quieroEstados(v.ID, "EsperandoPago/Aprobado") // nunca vuelve a EnCurso
	}
	chequear("tras la doble entrega")
	if entradas.Load() < 2 {
		t.Fatalf("Consultar = %d veces; quiero que la entrega cruzada haya ocurrido", entradas.Load())
	}
	consultas := len(e.tp.LlamadasConsulta())
	e.reiniciar()
	e.seguir()
	chequear("tras reiniciar")
	if len(e.tp.LlamadasConsulta()) != consultas {
		t.Error("el seguidor volvió a consultar un intento ya Aprobado")
	}

	res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
		{Medio: dominio.MedioEfectivo, MontoCentavos: 600_000, EfectivoRecibidoCentavos: cent(600_000)}}})
	if err != nil || res.Venta.Estado != dominio.VentaConfirmada {
		t.Fatalf("cierre por el restante de 600000 = %+v, %v", res.Venta, err)
	}
	if e.contar("SELECT count(*) FROM pago WHERE medio = 'TARJETA' AND monto_centavos = 460000 AND id_externo LIKE 'mp:PAY%' AND aprobado_manual = 0") != 1 ||
		e.contar("SELECT sum(monto_centavos) FROM pago") != 1_060_000 || e.contar("SELECT count(*) FROM pago") != 2 ||
		e.contar("SELECT count(*) FROM outbox") != 1 || e.cajonesAbiertos() != 1 {
		t.Fatal("tienen que ser 2 PAGO (1.060.000), 1 outbox y 1 pulso (Efectivo)")
	}
}

// RF-77, RN-14, ADR 0031, P5 (Point): pasar a mano deja Timeout con pasado_manual y bloquea otro
// integrado en la misma venta, la misma cuenta u otra cuenta; con el pago llegado el texto manda a
// cerrar la venta; al vencer, MP lo confirma Cancelado y la terminal queda libre.
func TestTimeoutPasadoManual_BloqueoYCierre(t *testing.T) {
	t.Run("bloquea la venta y la cuenta", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		cuentaQR := e.cuentaQR("MP QR")
		v := e.escanear(codPoint, 1)
		e.iniciarPoint(495_000, 1, 0)
		e.aManualPoint()
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		if got := e.contar("SELECT COALESCE(json_extract(respuesta_json, '$.pasado_manual'), 0) FROM intento_cobro"); got != 1 {
			t.Fatalf("pasado_manual = %d; quiero 1", got)
		}
		intentarPoint := func() error {
			_, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1})
			return err
		}
		if err := intentarPoint(); codigoPos(err) != "intento_sin_resolver" || mensajePos(err) != sinResolverPoint {
			t.Fatalf("Point en la misma venta = %v; quiero intento_sin_resolver «%s»", err, sinResolverPoint)
		}
		if _, err := e.pos.IniciarCobroQR(conCaja(t), servicio.PedidoCobroQR{CuentaCobroID: cuentaQR, MontoCentavos: 495_000}); codigoPos(err) != "intento_sin_resolver" ||
			mensajePos(err) != sinResolverPoint {
			t.Fatalf("QR en la misma venta = %v; quiero intento_sin_resolver «%s»", err, sinResolverPoint)
		}
		if e.contar("SELECT count(*) FROM intento_cobro") != 1 || len(e.tp.LlamadasCobro()) != 1 {
			t.Fatal("el rechazo dejó un intento o llamó a la terminal")
		}
		// La venta se cobra a mano y la terminal sigue sin resolver para la venta siguiente.
		if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{
			{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(495_000)}}}); err != nil {
			t.Fatal(err)
		}
		e.escanear(codPoint, 1)
		if err := intentarPoint(); codigoPos(err) != "intento_sin_resolver" || mensajePos(err) != sinResolverPoint {
			t.Fatalf("Point en la venta 2 = %v; quiero intento_sin_resolver «%s» (la venta 1)", err, sinResolverPoint)
		}
	})

	t.Run("con el pago ya llegado manda a cobrar con esa cuenta", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		v := e.escanear(codPoint, 1)
		e.iniciarPoint(495_000, 1, 0)
		e.aManualPoint()
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		quiero := "La venta 1 ya tiene un pago de Mercado Pago sin cerrar: cobrala con esa cuenta para terminarla."
		_, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1})
		if codigoPos(err) != "intento_sin_resolver" || mensajePos(err) != quiero {
			t.Fatalf("err = %v; quiero intento_sin_resolver «%s»", err, quiero)
		}
	})

	t.Run("vence: MP lo confirma Cancelado y la terminal queda libre", func(t *testing.T) {
		e := nuevoEntornoPoint(t, "TEST-point-action-1")
		v := e.escanear(codPoint, 1)
		c := e.iniciarPoint(495_000, 1, 0)
		e.seguir() // action_required
		if _, err := e.pos.PasarCobroQRAManual(conCaja(t)); err != nil {
			t.Fatal(err)
		}
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		e.seguir()
		// Hallazgo 2 (ronda 1): con MP respondiendo, la primera vuelta cancela y consulta sin esperar vence_en.
		e.quieroEstados(v.ID, "EnCurso/Cancelado")
		e.reloj.Avanzar(c.VenceEn.Sub(e.reloj.Ahora()) + 31*time.Second)
		e.seguir()
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Cancelado")
		e.escanear(codPoint, 1)
		c2, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1})
		if err != nil {
			t.Fatalf("la terminal tendría que estar libre: %v", err)
		}
		if c2.Estado != "EsperandoPago" || len(e.tp.LlamadasCobro()) != 2 {
			t.Fatalf("cobro = %+v, llamadas = %d", c2, len(e.tp.LlamadasCobro()))
		}
	})
}

// CU-01 Alt. D, RN-08, RN-12 "Point tardío cobrado a mano con cuotas": el processed de base + recargo
// vincula al PAGO manual sin insertar otro AJUSTE; otro monto va a D1 auditado.
func TestPointTardio_ManualBaseMasRecargo(t *testing.T) {
	armar := func(t *testing.T) (*entornoPoint, dominio.Venta) {
		t.Helper()
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		e.conTerminalManual()
		v := e.escanear(codPoint2, 1) // $10.000
		e.iniciarPoint(1_000_000, 3, 1000)
		e.aManualPoint()
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		return e, v
	}
	t.Run("monto igual: vincula sin AJUSTE nuevo", func(t *testing.T) {
		e, v := armar(t)
		res, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{e.tarjetaManual(1_000_000, 3, 1000)}})
		if err != nil || res.Venta.Estado != dominio.VentaConfirmada || res.RecargoTarjetaCentavos != 100_000 {
			t.Fatalf("cierre manual = %+v, %v", res, err)
		}
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", v.ID); n != 1 {
			t.Fatalf("AJUSTE = %d; quiero 1 (el del cierre manual)", n)
		}
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM pago WHERE medio = 'TARJETA' AND monto_centavos = 1100000 AND aprobado_manual = 1 AND id_externo LIKE 'mp:PAY%'") != 1 ||
			e.contar("SELECT count(*) FROM outbox") != 1 || e.contar("SELECT total_final_centavos FROM venta WHERE id = ?", v.ID) != 1_100_000 {
			t.Fatal("tiene que quedar 1 PAGO manual de 1100000 con id_externo, 1 outbox y total 1100000")
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta); n != 0 {
			t.Errorf("D1 auditados = %d; quiero 0", n)
		}
	})
	t.Run("otro monto: D1 auditado, el PAGO queda sin id_externo", func(t *testing.T) {
		e, v := armar(t)
		if _, err := e.pos.CobrarTicket(conCaja(t), servicio.CobrarPedido{Tramos: []dominio.TramoCobro{e.tarjetaManual(1_000_000, 3, 500)}}); err != nil {
			t.Fatal(err) // 5%: 1.050.000
		}
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if n := e.contar("SELECT count(*) FROM item_venta WHERE venta_id = ? AND tipo = 'AJUSTE'", v.ID); n != 1 {
			t.Fatalf("AJUSTE = %d; quiero 1 (el recargo del cierre manual)", n)
		}
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM pago WHERE id_externo IS NOT NULL") != 0 {
			t.Fatal("el pago de la terminal no puede quedar como PAGO de esta venta")
		}
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta); n != 1 {
			t.Fatalf("D1 auditados = %d; quiero 1", n)
		}
		if len(e.avisos.de("cobro_qr_sin_venta")) != 1 {
			t.Fatalf("avisos = %v; quiero 1 cobro_qr_sin_venta", e.avisos.lista)
		}
	})
}

// CU-01 Alt. D, RN-12, RN-14, RN-21, CP-22, Notas 2, 3 y 5 (Point): el processed del Point pasado a
// mano llega antes o después del cierre; Efectivo o venta cancelada van a D1; con D6 no se cancela.
func TestPasadoManual_CarreraD6Cierre(t *testing.T) {
	armar := func(t *testing.T) (*entornoPoint, dominio.Venta) {
		t.Helper()
		e := nuevoEntornoPoint(t, "TEST-point-ok-1")
		e.conTerminalManual()
		v := e.escanear(codPoint, 1) // $4.950
		e.iniciarPoint(495_000, 1, 0)
		e.aManualPoint()
		return e, v
	}
	efectivo := dominio.TramoCobro{Medio: dominio.MedioEfectivo, MontoCentavos: 495_000, EfectivoRecibidoCentavos: cent(495_000)}

	t.Run("D6 antes del cierre: el cierre vincula en el acto", func(t *testing.T) {
		e, v := armar(t)
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		if l, err := e.pos.PagosQRSinCobrar(conCaja(t)); err != nil || len(l) != 1 || l[0].VentaID != v.ID || l[0].MontoCentavos != 495_000 {
			t.Fatalf("D6 = %+v, %v", l, err)
		}
		e.cobrar(e.tarjetaManual(495_000, 1, 0))
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago") != 1 || e.contar("SELECT count(*) FROM pago WHERE medio = 'TARJETA' AND aprobado_manual = 1 AND id_externo LIKE 'mp:PAY%'") != 1 ||
			e.contar("SELECT count(*) FROM outbox") != 1 || len(e.avisos.de("cobro_qr_sin_venta")) != 0 {
			t.Fatal("tiene que quedar 1 PAGO con id_externo, 1 outbox y ningún aviso sin venta")
		}
		if e.contar("SELECT count(*) FROM item_venta WHERE tipo = 'AJUSTE'") != 0 {
			t.Fatal("la tarjeta sin cuotas no lleva AJUSTE")
		}
	})
	t.Run("D6 y cierre en Efectivo: D1 una sola vez", func(t *testing.T) {
		e, v := armar(t)
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.cobrar(efectivo)
		e.seguir()
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta); n != 1 ||
			len(e.avisos.de("cobro_qr_sin_venta")) != 1 || e.contar("SELECT count(*) FROM pago WHERE id_externo IS NOT NULL") != 0 || e.contar("SELECT count(*) FROM pago") != 1 {
			t.Fatalf("D1: auditorías = %d, avisos = %d; quiero 1 y 1, y solo el PAGO en Efectivo", n, len(e.avisos.de("cobro_qr_sin_venta")))
		}
	})
	t.Run("venta Cancelada antes del processed: D1 y el Timeout pasa a Aprobado", func(t *testing.T) {
		e, v := armar(t)
		if _, err := e.pos.CancelarTicket(conCaja(t), "se fue"); err != nil {
			t.Fatalf("F11 con un Timeout sin pago: %v", err)
		}
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		e.seguir()
		e.quieroEstados(v.ID, "Cancelada/Aprobado")
		e.sinPagosNiAjustes(v.ID)
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta); n != 1 || len(e.avisos.de("cobro_qr_sin_venta")) != 1 {
			t.Fatalf("D1: auditorías = %d, avisos = %d; quiero 1 y 1", n, len(e.avisos.de("cobro_qr_sin_venta")))
		}
	})
	t.Run("D6 y después F11: no se cancela", func(t *testing.T) {
		e, v := armar(t)
		e.reloj.Avanzar(10 * time.Second)
		e.seguir()
		_, err := e.pos.CancelarTicket(conCaja(t), "se fue")
		if codigoPos(err) != "pago_sin_cerrar" || mensajePos(err) != pagoSinCerrarPnt {
			t.Fatalf("F11 con D6 = %v; quiero pago_sin_cerrar «%s»", err, pagoSinCerrarPnt)
		}
		e.quieroEstados(v.ID, "EnCurso/Timeout")
	})
	t.Run("Nota 5: al vencer el Timeout, un processed no va directo a Cancelado", func(t *testing.T) {
		e, v := armar(t)
		e.reloj.Avanzar(16*time.Minute + 31*time.Second)
		e.seguir()
		e.quieroEstados(v.ID, "EnCurso/Timeout")
		if l, err := e.pos.PagosQRSinCobrar(conCaja(t)); err != nil || len(l) != 1 {
			t.Fatalf("D6 = %+v, %v", l, err)
		}
		e.cobrar(e.tarjetaManual(495_000, 1, 0))
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if e.contar("SELECT count(*) FROM pago WHERE medio = 'TARJETA' AND aprobado_manual = 1 AND id_externo LIKE 'mp:PAY%'") != 1 {
			t.Fatal("no vinculó el pago")
		}
	})
	t.Run("Nota 5: venta ya cerrada en Efectivo al vencer: D1", func(t *testing.T) {
		e, v := armar(t)
		e.cobrar(efectivo)
		e.reloj.Avanzar(16*time.Minute + 31*time.Second)
		e.seguir()
		e.seguir()
		e.quieroEstados(v.ID, "Confirmada/Aprobado")
		if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ?", servicio.AccionPagoQRSinVenta); n != 1 {
			t.Fatalf("D1 auditados = %d; quiero 1", n)
		}
	})
}

// B-030 (RF-53, RN-03): si la PC se apagó mandando la orden, un rechazo del reenvío no prueba que no haya una viva en la
// terminal: el cobro queda en Timeout y se sigue consultando.
func TestCobroPoint_RechazoAlReenviarTrasReiniciar_B030(t *testing.T) {
	for _, rechazo := range []error{pagosdominio.ErrTerminalOcupada, pagosdominio.ErrOrdenMPRechazada, pagosdominio.ErrMPTokenRechazado} {
		t.Run(rechazo.Error(), func(t *testing.T) {
			e := nuevoEntornoPoint(t, "TEST-point-limite5-1")
			v := e.escanear(codPoint, 1)
			if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
				CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1, Imprimir: ptr(false),
			}); err != nil {
				t.Fatal(err)
			}
			e.quieroEstados(v.ID, "EsperandoPago/Creado")
			e.reiniciar() // se pierde lo que se sabía del primer envío
			e.reloj.Avanzar(6 * time.Second)
			e.tp.FallarCon(rechazo)
			e.seguir()
			e.quieroEstados(v.ID, "EsperandoPago/Timeout")
		})
	}
}

// B-058: el cobro que terminó por vencimiento lo dice con un dato propio; el que canceló el cajero, no.
func TestCobroPoint_DiceSiVencio_B058(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-limite5-1")
	e.escanear(codPoint, 1)
	c, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
		CuentaCobroID: e.cuenta, MontoCentavos: 495_000, Cuotas: 1, Imprimir: ptr(false),
	})
	if err != nil {
		t.Fatal(err)
	}
	if j, _ := json.Marshal(c); strings.Contains(string(j), "vencido") {
		t.Errorf("esperando = %s; no lleva «vencido»", j)
	}
	e.reloj.Avanzar(16 * time.Minute)
	e.seguir()
	u, err := e.pos.UltimoCobroQRFallido(conCaja(t))
	if err != nil || u == nil {
		t.Fatalf("último fallido = %v, %v", u, err)
	}
	if j, _ := json.Marshal(u); !strings.Contains(string(j), `"vencido":true`) || u.Estado != "Vencido" || u.Mensaje != "El cobro venció." {
		t.Errorf("vencido = %s", j)
	}
}

// B-032, RN-21: el pase a mano del Point queda a nombre de quien lo hizo.
func TestCobroPoint_PasarAManual_AuditaAlOperador_RN21(t *testing.T) {
	e := nuevoEntornoPoint(t, "TEST-point-ok-1")
	v := e.escanear(codPoint2, 1)
	if _, err := e.pos.IniciarCobroPoint(conCaja(t), servicio.PedidoCobroPoint{
		CuentaCobroID: e.cuenta, MontoCentavos: 1_000_000, Cuotas: 1, Imprimir: ptr(false),
	}); err != nil {
		t.Fatal(err)
	}
	e.tp.FallarCon(pagosdominio.ErrMPSinConexion)
	for range 3 {
		e.seguir()
	}
	otro := v.UsuarioID + 1000
	if _, err := e.base.Escritor().ExecContext(t.Context(), `INSERT INTO usuario (id, nombre, rol, created_at, updated_at)
		VALUES (?, 'Marta', 'CAJERO', '2026-12-01T12:00:00.000Z', '2026-12-01T12:00:00.000Z')`, otro); err != nil {
		t.Fatal(err)
	}
	ctx := operador.Con(conCaja(t), operador.Operador{UsuarioID: otro, Rol: operador.RolCajero, DispositivoID: cajaPC.ID})
	if _, err := e.pos.PasarCobroQRAManual(ctx); err != nil {
		t.Fatal(err)
	}
	if n := e.contar("SELECT count(*) FROM log_auditoria WHERE accion = ? AND usuario_id = ?",
		servicio.AccionCobroPointManual, otro); n != 1 {
		t.Fatalf("auditorías a nombre de quien pasó = %d", n)
	}
}
