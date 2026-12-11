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
	"fmt"
	"slices"
	"strings"
	"sync"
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
		{"monto parcial distinto del total", func(_ *entornoPoint, p *servicio.PedidoCobroPoint) { p.MontoCentavos-- }, true},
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

	t.Run("tras caída / Timeout ejecuta Consultar, cierra Cancelado, audita COBRO_POINT_MANUAL y cobra monto completo", func(t *testing.T) {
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
		if res.Estado != "Cancelado" {
			t.Errorf("estado intento tras pasar a manual Point = %q; quiero Cancelado", res.Estado)
		}
		if len(e.tp.LlamadasConsulta()) <= consultasAntes {
			t.Error("RN-14: PasarCobroQRAManual debe ejecutar Consultar obligatorio antes de pasar a manual")
		}
		e.quieroEstados(v.ID, "EnCurso/Cancelado")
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

	t.Run("tras action_required permite PasarCobroQRAManual sin AJUSTE y con auditoría", func(t *testing.T) {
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
		if res.Estado != "Cancelado" {
			t.Errorf("estado = %q; quiero Cancelado", res.Estado)
		}
		if len(e.tp.LlamadasConsulta()) <= consultasAntes {
			t.Error("debe consultar antes de pasar a manual")
		}
		e.quieroEstados(v.ID, "EnCurso/Cancelado")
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
