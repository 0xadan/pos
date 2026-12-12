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
package servicio_test

import (
	"context"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/adaptadores/cortes"
	"pos/backend/internal/fiscal/adaptadores/falso"
	"pos/backend/internal/fiscal/adaptadores/sqlite"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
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
