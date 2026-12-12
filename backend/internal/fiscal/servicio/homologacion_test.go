// Criterio PC-3, RN-10, CP-24, RN-16, RF-38, CP-23 @PC-3 (T-PC3-10, tanda A2): verificadores de la corrida de homologación.
// Integración: SQLite temporal, WSFE falso detrás del decorador de cortes (registro de llamadas), reloj falso. Sin red.
//
// Contrato fijado (sin stubs: no compila hasta que el dev cree estos símbolos), paquete servicio:
//
//	type Esperado struct{ ComprobanteID int64; CUIT string; PV, Tipo int; Monto dinero.Centavos;
//	    CobroRecibidoID, PagoID, AsociadoID int64 }
//	type Informe struct{ Fallas []string }  // sin secretos; más campos a criterio del dev (series, comprobantes, ...)
//	func (Informe) OK() bool                // len(Fallas) == 0
//	func VerificarSeries(ctx context.Context, b *db.Base, cli *ClienteWSFE, esperados []Esperado, reg []cortes.Llamada,
//	    inicio map[dominio.Serie]int64) (Informe, error)
//	    inicio = UltimoAutorizado de cada serie ANTES de la corrida (falta la clave = 0). error = falla de infraestructura;
//	    toda falla de contenido va en Informe.Fallas (todas, no solo la primera), con estas palabras en el texto:
//	    "serie" (último − inicial ≠ esperados de la serie, hueco o repetido), "cae" (CAE de la base ≠ CAE de ARCA),
//	    "monto" (monto de ARCA ≠ base, o Σ/biyección esperado↔autorización por monto), "pendiente" (comprobante sin CAE),
//	    "autoriz" (autorizaciones del registro = SolicitarCAE con CAE del interno ≠ esperados), "condici" (autorización con
//	    CondicionIVA 0: el falso no devuelve XML, así que CP-23 se verifica en Llamada.CondicionIVA y no en request_xml).
//	func VerificarSecuencia(reg []cortes.Llamada) []string  // vacío = bien; ver TestVerificarSecuencia_DetectaReintentoACiegas
//
// T-PC3-10, tanda B2: Corrida y paso de la condición IVA inválida (10245). API esperada, paquete servicio (todavía no existe):
//
//	type OpcionesCorrida struct {
//	    Base      *db.Base
//	    Emisor    *Emisor                           // el real, sobre el cliente con cortes
//	    Cliente   *ClienteWSFE                      // la verdad de ARCA (sin cortes), para VerificarSeries
//	    Registro  func() []cortes.Llamada           // del decorador
//	    Esperados []Esperado                        // la siembra (facturas de cada serie antes que sus NC)
//	    Inicio    map[dominio.Serie]int64           // último autorizado de cada serie antes de la corrida
//	    Reabrir   func(ctx context.Context, id int64) error // RechazadaARCA -> PendienteCAE (RN-19); lo da el llamador
//	    MaxIntentos int                             // por comprobante; superado = error de Corrida
//	    Pausa     time.Duration                     // entre reintentos tras un incierto (1 s real, 0 en pruebas)
//	    Dormir    func(ctx context.Context, d time.Duration) error // nil = espera real; las pruebas la reemplazan
//	}
//	type InformeCorrida struct {
//	    Informe                                     // VerificarSeries
//	    Secuencia []string                          // VerificarSecuencia
//	    Emitidos, Intentos, Inciertos, SerieOcupada, Reabiertos int
//	}
//	func (InformeCorrida) OK() bool                 // Informe.OK() && len(Secuencia) == 0
//	func Corrida(ctx context.Context, o OpcionesCorrida) (InformeCorrida, error)
//	    Emite de a uno con Emisor.Emitir; tras un incierto reintenta el MISMO (Dormir(Pausa) antes) y, antes de resolverlo,
//	    intenta el siguiente de su serie y exige dominio.ErrSerieOcupada (cuenta en SerieOcupada; si lo emite, falla en Informe).
//	    CUITs, series, cantidad, NC y semilla son de la siembra y del decorador (los arma el llamador: servicio no importa sqlite).
//
//	type OpcionesCondicion struct {
//	    Emisor  *Emisor
//	    Lista   []int                               // ids de FEParamGetCondicionIvaReceptor de la corrida
//	    Sembrar func(ctx context.Context, condicion int) (Esperado, error) // deja una factura PendienteCAE con esa condición
//	}
//	type ResultadoCondicion struct {
//	    Condicion int; ComprobanteID int64
//	    NoProbado, Rechazado, Hallazgo bool
//	    Texto string                                // «10245: no probado ...»; hallazgo cita «ADR 0038»
//	}
//	func CondicionInvalida(ctx context.Context, o OpcionesCondicion) (ResultadoCondicion, error)
//	    Elige el menor id en 1..99 que SolicitudCAE.Validar acepta y no está en Lista; sin candidato: NoProbado y no siembra.
//	    Emite una sola vez: rechazo -> Rechazado (número liberado, RN-19); CAE -> Hallazgo. Siempre con CondicionIVAReceptorId > 0.
package servicio_test

import (
	"context"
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
)

type homFx struct {
	*fiscaltest.Entorno
	fal    *falso.WSFE
	dec    *cortes.WSFE
	cli    *servicio.ClienteWSFE
	esp    []servicio.Esperado
	inicio map[dominio.Serie]int64
}

// nuevoHom siembra A (pv 2: 3 facturas y 2 NC) y B (pv 3: 2 facturas y 1 NC) y emite por el Emisor real todos los
// esperados salvo los últimos sinEmitir.
func nuevoHom(t *testing.T, sinEmitir int) *homFx {
	t.Helper()
	e := fiscaltest.Nuevo(t)
	for cuit, pv := range map[string]int{fiscaltest.CuitA: 2, fiscaltest.CuitB: 3} {
		e.ConCertificado(cuit)
		e.PuntoVenta(cuit, pv)
	}
	fal := falso.NuevoWSFE()
	dec := cortes.Nuevo(fal, cortes.Plan{Semilla: 1})
	cli := servicio.NuevoClienteWSFE(e.Base, e.Repo, e.TA, dec)
	esp, err := sqlite.SembrarHomologacion(e.Ctx, e.Base, []sqlite.SerieHomologacion{
		{CUIT: fiscaltest.CuitA, PV: 2, Facturas: 3, NC: 2}, {CUIT: fiscaltest.CuitB, PV: 3, Facturas: 2, NC: 1}}, e.Reloj.Ahora())
	if err != nil {
		t.Fatal(err)
	}
	h := &homFx{Entorno: e, fal: fal, dec: dec, cli: cli, esp: esp, inicio: map[dominio.Serie]int64{}}
	emisor := servicio.NuevoEmisor(e.Base, e.Repo, cli, e.Reloj)
	for _, x := range esp[:len(esp)-sinEmitir] {
		if err := emisor.Emitir(e.Ctx, x.ComprobanteID); err != nil {
			t.Fatalf("emitir %+v: %v", x, err)
		}
	}
	return h
}

func (h *homFx) verificar(t *testing.T, cli *servicio.ClienteWSFE, esp []servicio.Esperado, reg []cortes.Llamada) servicio.Informe {
	t.Helper()
	inf, err := servicio.VerificarSeries(context.Background(), h.Base, cli, esp, reg, h.inicio)
	if err != nil {
		t.Fatalf("VerificarSeries: %v", err)
	}
	return inf
}

// alterador cambia lo que ARCA contesta en una consulta (simula que ARCA tiene otra cosa).
type alterador struct {
	dominio.WSFE
	alterar func(*dominio.ComprobanteARCA)
}

func (a alterador) ConsultarComprobante(ctx context.Context, au dominio.AuthWSFE, pv, tipo int, nro int64) (dominio.ComprobanteARCA, bool, error) {
	c, ok, err := a.WSFE.ConsultarComprobante(ctx, au, pv, tipo, nro)
	if ok && err == nil {
		a.alterar(&c)
	}
	return c, ok, err
}

func hayFalla(inf servicio.Informe, palabra string) bool {
	for _, f := range inf.Fallas {
		if strings.Contains(strings.ToLower(f), palabra) {
			return true
		}
	}
	return false
}

// Criterio PC-3, RN-10, RN-16: sin fallas sembradas el verificador da verde (control de los mutantes).
func TestVerificarSeries_SinFallasEsVerde(t *testing.T) {
	h := nuevoHom(t, 0)
	if inf := h.verificar(t, h.cli, h.esp, h.dec.Registro()); !inf.OK() {
		t.Fatalf("fallas con la corrida sana: %v", inf.Fallas)
	}
	if f := servicio.VerificarSecuencia(h.dec.Registro()); len(f) != 0 {
		t.Fatalf("VerificarSecuencia con la corrida sana: %v", f)
	}
}

// Criterio PC-3, RN-10, CP-24, RN-16, RF-38, CP-23: el verificador detecta cada falla sembrada.
func TestVerificarSeries_DetectaFallas(t *testing.T) {
	porFuera := func(h *homFx, delta int64) {
		s := dominio.Serie{CUIT: fiscaltest.CuitA, PuntoVenta: 2, Tipo: 11}
		ult, err := h.cli.UltimoEnPV(context.Background(), s.CUIT, s.PuntoVenta, s.Tipo)
		if err != nil {
			t.Fatal(err)
		}
		h.fal.EmitirPorFuera(s.CUIT, dominio.NuevaFacturaC(2, ult+delta, h.Reloj.Ahora(), 99, 0, 5000, 5))
	}
	conAlterador := func(h *homFx, f func(*dominio.ComprobanteARCA)) *servicio.ClienteWSFE {
		return servicio.NuevoClienteWSFE(h.Base, h.Repo, h.TA, alterador{WSFE: h.dec, alterar: f})
	}
	// facturaRepetida suma facturas con CAE para el mismo origen (la base real lo impide con índices únicos: se
	// quitan acá para que el verificador sea la última defensa). campo: "pago_id" o "cobro_recibido_id".
	facturaRepetida := func(h *homFx, campo string) []servicio.Esperado {
		esp := append([]servicio.Esperado(nil), h.esp...)
		var origen int64
		if campo == "pago_id" {
			origen = h.NuevoPagoCC(fiscaltest.CuitA, 777)
			esp[0].PagoID = origen
		} else {
			origen = esp[0].CobroRecibidoID
		}
		err := h.Base.EnTransaccion(h.Ctx, func(tx db.Ejecutor) error {
			for _, sql := range []string{`DROP TRIGGER comprobante_fiscal_alta`, `DROP INDEX comprobante_fiscal_pago`, `DROP INDEX comprobante_fiscal_cobro_vigente`} {
				if _, err := tx.ExecContext(h.Ctx, sql); err != nil {
					return err
				}
			}
			for i, n := range []int{900001, 900002} {
				if campo == "cobro_recibido_id" && i == 1 {
					break // la factura original ya cuenta como una: con una copia hay 2
				}
				pago, cobro := any(nil), any(nil)
				if campo == "pago_id" {
					pago = origen
				} else {
					cobro = origen
				}
				f := db.Fecha(h.Reloj.Ahora())
				if _, err := tx.ExecContext(h.Ctx, `INSERT INTO comprobante_fiscal (cobro_recibido_id, pago_id, cuit, punto_venta, tipo_cbte, numero,
					fecha_cbte, doc_tipo, doc_nro, condicion_iva_receptor, monto_centavos, cae, cae_vto, estado, intentos, created_at, updated_at)
					VALUES (?, ?, ?, 2, 11, ?, '2026-12-01', 99, '0', 5, 777, '12345678901234', '2026-12-11', 'FacturadaCAE', 1, ?, ?)`,
					cobro, pago, fiscaltest.CuitA, n, f, f); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		return esp
	}
	casos := []struct {
		nombre  string
		palabra string
		sinEmit int
		mutar   func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada)
	}{
		{"duplicado por fuera (EmitirPorFuera)", "serie", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			porFuera(h, 1)
			return h.cli, h.esp, h.dec.Registro()
		}},
		{"hueco en la numeración", "serie", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			porFuera(h, 2)
			return h.cli, h.esp, h.dec.Registro()
		}},
		{"CAE distinto en ARCA", "cae", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			return conAlterador(h, func(c *dominio.ComprobanteARCA) { c.CAE = "99999999999999" }), h.esp, h.dec.Registro()
		}},
		{"monto cambiado en ARCA", "monto", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			return conAlterador(h, func(c *dominio.ComprobanteARCA) { c.ImpTotalCentavos++ }), h.esp, h.dec.Registro()
		}},
		{"receptor distinto en ARCA", "doc", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			return conAlterador(h, func(c *dominio.ComprobanteARCA) { c.DocNro = 20222222223 }), h.esp, h.dec.Registro()
		}},
		{"NC sin comprobante asociado en ARCA", "asoc", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			return conAlterador(h, func(c *dominio.ComprobanteARCA) { c.Asociados = nil }), h.esp, h.dec.Registro()
		}},
		{"Σ por CUIT distinta (monto esperado cambiado)", "monto", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			esp := append([]servicio.Esperado(nil), h.esp...)
			esp[0].Monto += 100
			return h.cli, esp, h.dec.Registro()
		}},
		{"comprobante sin emitir (pendiente)", "pendiente", 1, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			return h.cli, h.esp, h.dec.Registro()
		}},
		{"dos facturas con CAE para el mismo pago", "repetidas", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			return h.cli, facturaRepetida(h, "pago_id"), h.dec.Registro()
		}},
		{"dos facturas con CAE para el mismo cobro recibido", "repetidas", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			return h.cli, facturaRepetida(h, "cobro_recibido_id"), h.dec.Registro()
		}},
		{"mismo número en dos comprobantes de la serie", "lo llevan los comprobantes", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			// Serie A tipo 11: 3 esperados. Se repite el primero en lugar del segundo: la cantidad cuadra con ARCA
			// (último − inicio = 3) y solo queda el número repetido.
			esp := append([]servicio.Esperado(nil), h.esp...)
			esp[1] = esp[0]
			return h.cli, esp, h.dec.Registro()
		}},
		{"monto de la base distinto del esperado", "monto: comprobante", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			esp := append([]servicio.Esperado(nil), h.esp...)
			esp[0].Monto += 100
			return h.cli, esp, h.dec.Registro()
		}},
		{"suma autorizada menor que la sembrada (falta una autorización)", "la suma de", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			reg := h.dec.Registro()
			for i, l := range reg {
				if l.Op == cortes.OpSolicitarCAE && l.CAE != "" {
					reg = append(reg[:i:i], reg[i+1:]...)
					break
				}
			}
			return h.cli, h.esp, reg
		}},
		{"falta una autorización en el registro", "autoriz", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			reg := h.dec.Registro()
			for i, l := range reg {
				if l.Op == cortes.OpSolicitarCAE && l.CAE != "" {
					reg = append(reg[:i:i], reg[i+1:]...)
					break
				}
			}
			return h.cli, h.esp, reg
		}},
		{"autorización sin condición IVA del receptor", "condici", 0, func(h *homFx) (*servicio.ClienteWSFE, []servicio.Esperado, []cortes.Llamada) {
			reg := h.dec.Registro()
			for i, l := range reg {
				if l.Op == cortes.OpSolicitarCAE && l.CAE != "" {
					reg[i].CondicionIVA = 0
					break
				}
			}
			return h.cli, h.esp, reg
		}},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			h := nuevoHom(t, c.sinEmit)
			cli, esp, reg := c.mutar(h)
			inf := h.verificar(t, cli, esp, reg)
			if inf.OK() || !hayFalla(inf, c.palabra) {
				t.Fatalf("quiero una falla con %q; fallas: %v", c.palabra, inf.Fallas)
			}
		})
	}
}

// Llamadas del registro armadas a mano para VerificarSecuencia.
func solic(nro int64, cae string, err error, llego bool) cortes.Llamada {
	return cortes.Llamada{Op: cortes.OpSolicitarCAE, CUIT: fiscaltest.CuitA, PV: 2, Tipo: 11, Nro: nro,
		CondicionIVA: 5, CAE: cae, Err: err, LlegoAlInterno: llego}
}

func consulta(nro int64, existe bool, err error) cortes.Llamada {
	return cortes.Llamada{Op: cortes.OpConsultarComprobante, CUIT: fiscaltest.CuitA, PV: 2, Tipo: 11, Nro: nro,
		Existe: existe, Err: err, LlegoAlInterno: err == nil}
}

func ultimo() cortes.Llamada {
	return cortes.Llamada{Op: cortes.OpUltimoAutorizado, CUIT: fiscaltest.CuitA, PV: 2, Tipo: 11, LlegoAlInterno: true}
}

// RN-10, CP-24, ADR 0039: tras un SolicitarCAE incierto, lo próximo sobre ese número es consultar; nunca un segundo
// SolicitarCAE de un número que ya llegó con CAE o que la consulta encontró.
func TestVerificarSecuencia_DetectaReintentoACiegas(t *testing.T) {
	const cae = "70123456780001"
	inc := dominio.ErrResultadoIncierto
	casos := []struct {
		nombre string
		reg    []cortes.Llamada
		mal    bool
	}{
		{"incierto, consulta que lo encuentra y fin", []cortes.Llamada{ultimo(), solic(5, cae, inc, true), consulta(5, true, nil)}, false},
		{"incierto que no llegó, consulta dice no existe y reenvía", []cortes.Llamada{ultimo(), solic(5, "", inc, false), consulta(5, false, nil), solic(5, cae, nil, true)}, false},
		{"incierto con otra serie en el medio", []cortes.Llamada{solic(5, cae, inc, true), {Op: cortes.OpSolicitarCAE, CUIT: fiscaltest.CuitB, PV: 3, Tipo: 11, Nro: 1, CAE: cae, LlegoAlInterno: true}, ultimo(), consulta(5, true, nil)}, false},
		{"rechazo firme y se vuelve a pedir el número", []cortes.Llamada{solic(5, "", &dominio.RechazoARCA{}, false), solic(5, cae, nil, true)}, false},
		{"incierto y reintento a ciegas", []cortes.Llamada{solic(5, cae, inc, true), solic(5, "", nil, true)}, true},
		{"incierto, consulta que lo encuentra y reenvío", []cortes.Llamada{solic(5, cae, inc, true), consulta(5, true, nil), solic(5, "", nil, true)}, true},
		{"incierto, consulta con error y reenvío sin consulta resuelta", []cortes.Llamada{solic(5, "", inc, false), consulta(5, false, dominio.ErrWSFENoDisponible), solic(5, cae, nil, true)}, true},
		{"segundo SolicitarCAE de un número que ya tiene CAE", []cortes.Llamada{solic(5, cae, nil, true), solic(5, cae, nil, true)}, true},
		{"incierto y la llamada siguiente sobre el número es UltimoAutorizado y SolicitarCAE", []cortes.Llamada{solic(5, cae, inc, true), ultimo(), solic(5, "", nil, true)}, true},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			f := servicio.VerificarSecuencia(c.reg)
			if c.mal && len(f) == 0 {
				t.Fatal("quiero una violación y volvió vacío")
			}
			if !c.mal && len(f) != 0 {
				t.Fatalf("no quiero violaciones: %v", f)
			}
		})
	}
}

// --- Corrida -------------------------------------------------------------------------------------------------------

type corridaFx struct {
	*fiscaltest.Entorno
	fal    *falso.WSFE
	dec    *cortes.WSFE
	verdad *servicio.ClienteWSFE
	esp    []servicio.Esperado
	inicio map[dominio.Serie]int64
	opt    servicio.OpcionesCorrida
	pausas []time.Duration
}

func nuevaCorrida(t *testing.T, plan cortes.Plan) *corridaFx {
	t.Helper()
	e := fiscaltest.Nuevo(t)
	for cuit, pv := range map[string]int{fiscaltest.CuitA: 2, fiscaltest.CuitB: 3} {
		e.ConCertificado(cuit)
		e.PuntoVenta(cuit, pv)
	}
	fal := falso.NuevoWSFE()
	dec := cortes.Nuevo(fal, plan)
	cli := servicio.NuevoClienteWSFE(e.Base, e.Repo, e.TA, dec)
	verdad := servicio.NuevoClienteWSFE(e.Base, e.Repo, e.TA, fal)
	esp, err := sqlite.SembrarHomologacion(e.Ctx, e.Base, []sqlite.SerieHomologacion{
		{CUIT: fiscaltest.CuitA, PV: 2, Facturas: 4, NC: 1}, {CUIT: fiscaltest.CuitB, PV: 3, Facturas: 3, NC: 1}}, e.Reloj.Ahora())
	if err != nil {
		t.Fatal(err)
	}
	inicio := map[dominio.Serie]int64{}
	for _, x := range esp {
		s := dominio.Serie{CUIT: x.CUIT, PuntoVenta: x.PV, Tipo: x.Tipo}
		n, err := verdad.UltimoEnPV(e.Ctx, s.CUIT, s.PuntoVenta, s.Tipo)
		if err != nil {
			t.Fatal(err)
		}
		inicio[s] = n
	}
	c := &corridaFx{Entorno: e, fal: fal, dec: dec, verdad: verdad, esp: esp, inicio: inicio}
	c.opt = servicio.OpcionesCorrida{
		Base: e.Base, Emisor: servicio.NuevoEmisor(e.Base, e.Repo, cli, e.Reloj).ConPlazo(100 * time.Millisecond),
		Cliente: verdad, Registro: dec.Registro, Esperados: esp, Inicio: inicio, MaxIntentos: 50, Pausa: time.Second,
		Reabrir: func(ctx context.Context, id int64) error {
			return e.Base.EnTransaccion(ctx, func(tx db.Ejecutor) error { return e.Repo.VolverAPendiente(ctx, tx, id, nil, e.Reloj.Ahora()) })
		},
		Dormir: func(_ context.Context, d time.Duration) error { c.pausas = append(c.pausas, d); return nil },
	}
	return c
}

// Criterio PC-3, RN-10, CP-24, RN-16, RN-19, RF-38, CP-23: la Corrida (sin outbox) con cortes sembrados da informe OK; tras un
// incierto el siguiente de la serie recibe ErrSerieOcupada y el mismo comprobante se reintenta tras la pausa.
func TestCorrida_FalsoConCortes(t *testing.T) {
	c := nuevaCorrida(t, cortes.Plan{Semilla: 7, PorCien: map[cortes.Corte]int{
		cortes.PerderRespuesta: 30, cortes.CortarAntes: 10, cortes.Colgar: 5, cortes.RechazarSinEnviar: 10}})
	inf, err := servicio.Corrida(c.Ctx, c.opt)
	if err != nil {
		t.Fatalf("Corrida: %v", err)
	}
	if !inf.OK() {
		t.Fatalf("informe con fallas: %v / secuencia %v", inf.Fallas, inf.Secuencia)
	}
	if inf.Emitidos != 9 || inf.Comprobantes != 9 || inf.Series != 4 {
		t.Errorf("emitidos %d, comprobantes %d, series %d; quiero 9, 9 y 4", inf.Emitidos, inf.Comprobantes, inf.Series)
	}
	if inf.Inciertos < 1 || inf.SerieOcupada < 1 || inf.SerieOcupada > inf.Inciertos {
		t.Errorf("inciertos %d, ErrSerieOcupada vistos %d; quiero al menos un incierto y ErrSerieOcupada para el siguiente", inf.Inciertos, inf.SerieOcupada)
	}
	if inf.Intentos <= inf.Emitidos {
		t.Errorf("intentos %d con %d emitidos: los cortes tendrían que forzar reintentos", inf.Intentos, inf.Emitidos)
	}
	if len(c.pausas) < inf.Inciertos {
		t.Errorf("pausas %d con %d inciertos; quiero una por cada reintento tras un incierto", len(c.pausas), inf.Inciertos)
	}
	for _, p := range c.pausas {
		if p != time.Second {
			t.Errorf("pausa %v; quiero la de las opciones (1 s)", p)
		}
	}
}

// RN-10, CP-24: sin cortes no hay inciertos, ni pausas, ni reintentos; informe OK.
func TestCorrida_SinCortesUnIntentoCadaUno(t *testing.T) {
	c := nuevaCorrida(t, cortes.Plan{Semilla: 7})
	inf, err := servicio.Corrida(c.Ctx, c.opt)
	if err != nil || !inf.OK() {
		t.Fatalf("Corrida = %v, fallas %v / %v", err, inf.Fallas, inf.Secuencia)
	}
	if inf.Intentos != 9 || inf.Inciertos != 0 || inf.SerieOcupada != 0 || len(c.pausas) != 0 || inf.Reabiertos != 0 {
		t.Errorf("intentos %d inciertos %d serie ocupada %d pausas %d reabiertos %d; quiero 9 y todo lo demás en 0",
			inf.Intentos, inf.Inciertos, inf.SerieOcupada, len(c.pausas), inf.Reabiertos)
	}
}

// RN-10: el tope de intentos corta una corrida que no avanza (ARCA caída), con error y sin pausas infinitas.
func TestCorrida_TopeDeIntentos(t *testing.T) {
	c := nuevaCorrida(t, cortes.Plan{Semilla: 7, PorCien: map[cortes.Corte]int{cortes.CortarAntes: 100}})
	c.opt.MaxIntentos = 3
	if _, err := servicio.Corrida(c.Ctx, c.opt); err == nil {
		t.Fatal("Corrida con ARCA caída no devolvió error")
	}
	if len(c.pausas) > 3 {
		t.Errorf("pausas %d; el tope de intentos es 3", len(c.pausas))
	}
}

// --- Condición IVA inválida (10245) ----------------------------------------------------------------------------------

type condFx struct {
	*fiscaltest.Entorno
	fal       *falso.WSFE
	opt       servicio.OpcionesCondicion
	sembradas []int
}

func nuevaCondicion(t *testing.T, lista []int) *condFx {
	t.Helper()
	e := fiscaltest.Nuevo(t)
	e.ConCertificado(fiscaltest.CuitA)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	fal := falso.NuevoWSFE()
	cli := servicio.NuevoClienteWSFE(e.Base, e.Repo, e.TA, fal)
	c := &condFx{Entorno: e, fal: fal}
	c.opt = servicio.OpcionesCondicion{
		Emisor: servicio.NuevoEmisor(e.Base, e.Repo, cli, e.Reloj), Lista: lista,
		Sembrar: func(_ context.Context, cond int) (servicio.Esperado, error) {
			c.sembradas = append(c.sembradas, cond)
			id := e.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 77700, Condicion: cond})
			return servicio.Esperado{ComprobanteID: id, CUIT: fiscaltest.CuitA, PV: 2, Tipo: 11, Monto: 77700}, nil
		},
	}
	return c
}

func (c *condFx) estadoYNumero(id int64) (string, int64) {
	var estado string
	var n int64
	if err := c.Base.Lector().QueryRowContext(c.Ctx, `SELECT estado, COALESCE(numero, 0) FROM comprobante_fiscal WHERE id = ?`, id).Scan(&estado, &n); err != nil {
		c.T.Fatal(err)
	}
	return estado, n
}

// Criterio PC-3, CP-23, RN-19: elige el menor id 1..99 que no está en la lista; ARCA rechaza (10245) y el número se libera.
func TestCondicionInvalida_EligeIdFueraDeLaListaYRechazoLibera(t *testing.T) {
	c := nuevaCondicion(t, []int{1, 2, 3, 5, 6})
	c.fal.Rechazar(10245)
	r, err := servicio.CondicionInvalida(c.Ctx, c.opt)
	if err != nil {
		t.Fatalf("CondicionInvalida: %v", err)
	}
	if r.Condicion != 4 || len(c.sembradas) != 1 || c.sembradas[0] != 4 {
		t.Fatalf("condición %d, sembradas %v; quiero el 4 (menor id fuera de la lista)", r.Condicion, c.sembradas)
	}
	if !r.Rechazado || r.Hallazgo || r.NoProbado {
		t.Errorf("resultado %+v; quiero Rechazado solo", r)
	}
	if estado, n := c.estadoYNumero(r.ComprobanteID); estado != "RechazadaARCA" || n != 0 {
		t.Errorf("comprobante %s número %d; quiero RechazadaARCA con el número liberado (RN-19)", estado, n)
	}
	for _, s := range c.fal.Solicitudes() {
		if s.CondicionIVAReceptorId <= 0 {
			t.Errorf("FECAESolicitar sin CondicionIVAReceptorId: %+v", s)
		}
	}
}

// Criterio PC-3, CP-23: si ARCA acepta el id inválido es un hallazgo para reabrir el ADR 0038.
func TestCondicionInvalida_CAEEsHallazgo(t *testing.T) {
	c := nuevaCondicion(t, []int{5})
	r, err := servicio.CondicionInvalida(c.Ctx, c.opt)
	if err != nil {
		t.Fatalf("CondicionInvalida: %v", err)
	}
	if r.Condicion != 1 || !r.Hallazgo || r.Rechazado || r.NoProbado {
		t.Fatalf("resultado %+v; quiero condición 1 y Hallazgo", r)
	}
	if !strings.Contains(r.Texto, "10245") || !strings.Contains(r.Texto, "0038") {
		t.Errorf("texto %q; quiero que cite 10245 y el ADR 0038", r.Texto)
	}
	if estado, _ := c.estadoYNumero(r.ComprobanteID); estado != "FacturadaCAE" {
		t.Errorf("estado %s; quiero FacturadaCAE (es lo que se reporta como hallazgo)", estado)
	}
}

// Criterio PC-3, CP-23: lista completa (1..99) = «10245: no probado»; no se siembra ni se llama a ARCA.
func TestCondicionInvalida_ListaCompletaNoProbado(t *testing.T) {
	var lista []int
	for i := 1; i <= 99; i++ {
		lista = append(lista, i)
	}
	c := nuevaCondicion(t, lista)
	r, err := servicio.CondicionInvalida(c.Ctx, c.opt)
	if err != nil {
		t.Fatalf("CondicionInvalida: %v", err)
	}
	if !r.NoProbado || r.Hallazgo || r.Rechazado || !strings.Contains(r.Texto, "10245: no probado") {
		t.Fatalf("resultado %+v; quiero NoProbado con «10245: no probado»", r)
	}
	if len(c.sembradas) != 0 || len(c.fal.Solicitudes()) != 0 {
		t.Errorf("sembradas %v, solicitudes %d; quiero ninguna", c.sembradas, len(c.fal.Solicitudes()))
	}
}

// Criterio PC-3, RN-16, CP-24: el paso va fuera de los 100 y del verificador: el comprobante no es un esperado y, corrido
// después de verificar, no cambia lo ya verificado.
func TestCondicionInvalida_FueraDeLosCienYDelVerificador(t *testing.T) {
	h := nuevoHom(t, 0)
	if inf := h.verificar(t, h.cli, h.esp, h.dec.Registro()); !inf.OK() {
		t.Fatalf("antes del paso: %v", inf.Fallas)
	}
	cli := servicio.NuevoClienteWSFE(h.Base, h.Repo, h.TA, h.fal)
	opt := servicio.OpcionesCondicion{Emisor: servicio.NuevoEmisor(h.Base, h.Repo, cli, h.Reloj), Lista: []int{5},
		Sembrar: func(_ context.Context, cond int) (servicio.Esperado, error) {
			id := h.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 88800, Condicion: cond})
			return servicio.Esperado{ComprobanteID: id, CUIT: fiscaltest.CuitA, PV: 2, Tipo: 11, Monto: 88800}, nil
		}}
	r, err := servicio.CondicionInvalida(h.Ctx, opt)
	if err != nil {
		t.Fatalf("CondicionInvalida: %v", err)
	}
	for _, x := range h.esp {
		if x.ComprobanteID == r.ComprobanteID || x.Monto == 88800 {
			t.Fatalf("el comprobante del paso 10245 quedó entre los esperados: %+v", x)
		}
	}
	if r.ComprobanteID == 0 {
		t.Fatal("el resultado no trae el comprobante")
	}
}
