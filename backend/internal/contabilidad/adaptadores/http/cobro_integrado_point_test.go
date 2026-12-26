// RF-21 RF-53 RN-03 RN-12 RN-14 RN-21 CP-90 CP-91 (T-NUE-125, propuesta 0131, ADR 0128): cobrar una deuda con MP Point, en 1
// pago y sin recargo. Usa la terminal falsa, que aprueba a los 10 s: ninguna prueba sale a la red.
package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/integrados"
	contabilidaddominio "pos/backend/internal/contabilidad/dominio"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/pagos/adaptadores/falso"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagos "pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/registro"
)

type apiPoint struct {
	*apiQR
	point *falso.TerminalPoint
}

// conPoint conecta el Point; el token elige cómo contesta la terminal falsa.
func conPoint(t *testing.T, token string) *apiPoint {
	t.Helper()
	a := &apiPoint{apiQR: conQR(t)}
	a.point = falso.NuevaTerminalPoint(a.rel)
	usuarioMP, terminal := "777", "PAX_1"
	if err := a.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		if _, err := a.repo.ConectarMP(t.Context(), tx, a.cuenta, pagosdominio.DatosCuentaCobro{MPUserID: &usuarioMP}, registro.Secreto("TEST-"+token+"-x"), a.rel.Ahora()); err != nil {
			return err
		}
		_, err := a.repo.GuardarTerminalMP(t.Context(), tx, a.cuenta, &terminal, a.rel.Ahora())
		return err
	}); err != nil {
		t.Fatal(err)
	}
	a.reiniciar()
	return a
}

func (a *apiPoint) reiniciar() {
	a.limite = pagos.NuevoControlLimiteMP()
	a.svc.ConCobrosIntegrados(a.adaptador(), a.limite, func() servicio.ConfigIntegrado {
		return servicio.ConfigIntegrado{QR: a.prende, Point: a.prende, Vencimiento: 10 * time.Minute}
	}, a.av)
}

func (a *apiPoint) adaptador() *integrados.Adaptador {
	return integrados.Nuevo(pagos.Nuevo(a.base, a.repo, nil, a.rel, auditoria.NuevoServicio(a.rel, a.base, pagos.Acciones()...)).
		ConOrdenesMP(a.mp).ConPoint(a.point).ConControlLimiteMP(a.limite))
}

func (a *apiPoint) abrir(clave string, monto int64) respuesta {
	return a.post(a.qr(""), fmt.Sprintf(`{"medio":"POINT","clave_solicitud":%q,"monto_centavos":%d,"cuenta_cobro_id":%d}`, clave, monto, a.cuenta))
}

type cobroPointJSON struct {
	cobroQRJSON
	RequiereAccion       bool `json:"requiere_accion"`
	CancelacionPendiente bool `json:"cancelacion_pendiente"`
	AvisoCuotas          *struct {
		Elegidas int    `json:"cuotas_elegidas"`
		Pagadas  int    `json:"cuotas_pagadas"`
		Mensaje  string `json:"mensaje"`
		Detalle  string `json:"detalle"`
	} `json:"aviso_cuotas"`
}

func leerPoint(t *testing.T, r respuesta) cobroPointJSON {
	t.Helper()
	var e struct {
		Cobro *cobroPointJSON `json:"cobro"`
	}
	if err := json.Unmarshal(r.cuerpo, &e); err != nil || e.Cobro == nil {
		t.Fatalf("JSON %s: %v", r.cuerpo, err)
	}
	return *e.Cobro
}

func (a *apiPoint) abierto(clave string, monto int64) cobroPointJSON {
	a.t.Helper()
	return leerPoint(a.t, a.abrir(clave, monto).quiere(a.t, http.StatusCreated))
}

func (a *apiPoint) actual() cobroPointJSON {
	a.t.Helper()
	return leerPoint(a.t, a.get(a.qr("")).quiere(a.t, http.StatusOK))
}

func (a *apiPoint) avisos() int {
	a.t.Helper()
	return strings.Count(string(a.get("/api/clientes/cobros-integrados").quiere(a.t, http.StatusOK).cuerpo), `"cliente_nombre":`)
}

func (a *apiPoint) anotarTarjeta(clave string, monto int64) respuesta {
	return a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":%q,"monto_centavos":%d,"medio":"TARJETA","cuenta_cobro_id":%d,
		"marca_tarjeta":"VISA","cuotas":1,"lote":"12","cupon":%q}`, clave, monto, a.cuenta, clave))
}

const nCuotas = `SELECT count(*) FROM log_auditoria WHERE accion = 'CUOTAS_DISTINTAS'`

// CP-90: se registra solo, como tarjeta en 1 pago, sin PIN, cajón ni recargo, y una sola vez.
func TestCobroPoint_CobrarUnaDeuda(t *testing.T) {
	a := conPoint(t, "ok")
	c := a.abierto("p-1", 500_000)
	if c.Estado != "EsperandoPago" || c.Medio != "POINT" || c.Saldo != 800_000 {
		t.Fatalf("cobro = %+v", c)
	}
	p := a.point.LlamadasCobro()
	if len(p) != 1 || p[0].ReferenciaExterna != fmt.Sprintf("cuenta-%d", c.ID) || p[0].ClaveIdempotencia == "" || p[0].TerminalID == nil ||
		*p[0].TerminalID != "PAX_1" || p[0].Cuotas != 1 || p[0].MontoCentavos != 500_000 || p[0].Vencimiento != 10*time.Minute {
		t.Fatalf("pedidos = %+v", p)
	}
	a.reiniciar()
	a.vueltas(8)
	if c = a.actual(); c.Estado != "Aprobado" || c.PagoID == nil || c.Saldo != 300_000 || c.Resultado == nil || c.AvisoCuotas != nil {
		t.Fatalf("cobro = %+v", c)
	}
	if r := leerPoint(t, a.abrir("p-1", 500_000).quiere(t, http.StatusOK)); r.ID != c.ID {
		t.Errorf("repetido = %+v", r)
	}
	a.numeros(map[string]int{nPagos: 1, saldoCC: 300_000, nFacturas: 1, nCajon: 0, nIntegrado: 1, nCuotas: 0,
		`SELECT count(*) FROM pago WHERE medio = 'TARJETA' AND aprobado_manual = 0 AND autorizado_por IS NULL AND id_externo LIKE 'mp:PAY%'
			AND cuotas = 1 AND marca_tarjeta = 'visa' AND lote IS NULL AND cupon IS NULL AND clave_solicitud = 'p-1'`: 1})
	if len(a.point.LlamadasCobro()) != 1 || len(a.mp.pedidos) != 0 {
		t.Error("tenía que salir una sola orden, a la terminal")
	}
}

func TestCobroPoint_Validaciones(t *testing.T) {
	a := conPoint(t, "ok")
	a.prende = false
	a.abrir("p-1", 100).quiereError(t, http.StatusConflict, "no_disponible", "El cobro con Mercado Pago Point está apagado.")
	a.prende = true
	if c := a.abrir("p-1", 900_000).quiere(t, http.StatusConflict).codigoError(t); c != "abono_supera_deuda" {
		t.Errorf("código = %s", c)
	}
	// «POINT» no es un medio para anotar a mano.
	if c := a.post(a.pagos(), fmt.Sprintf(`{"clave_solicitud":"m","monto_centavos":100,"medio":"POINT","cuenta_cobro_id":%d}`, a.cuenta)).
		quiere(t, http.StatusBadRequest).codigoError(t); c != "datos_invalidos" {
		t.Errorf("código = %s", c)
	}
	for _, q := range []string{`UPDATE cuenta_cobro SET admite_point = 0`, `UPDATE cuenta_cobro SET admite_point = 1, terminal_id = NULL`} {
		if _, err := a.base.Escritor().ExecContext(t.Context(), q); err != nil {
			t.Fatal(err)
		}
		if c := a.abrir("p-1", 100).quiere(t, http.StatusBadRequest).codigoError(t); c != "datos_invalidos" {
			t.Errorf("%s: código = %s", q, c)
		}
	}
	a.numeros(map[string]int{`SELECT count(*) FROM intento_cobro_cc`: 0})
}

// RN-14 CP-22: sin respuesta se repite el mismo pedido y la orden recuperada se sigue esperando, no se cancela.
func TestCobroPoint_RespuestaPerdida(t *testing.T) {
	a := conPoint(t, "point-timeout-ok")
	c := a.abierto("p-1", 500_000)
	if c.Estado != "Creado" {
		t.Fatalf("estado = %s", c.Estado)
	}
	a.reiniciar()
	a.vueltas(1)
	if r := a.actual(); r.Estado != "EsperandoPago" || len(a.point.LlamadasCobro()) != 2 {
		t.Fatalf("cobro = %+v", r)
	}
	for _, p := range a.point.LlamadasCobro() {
		q := a.point.LlamadasCobro()[0]
		if p.ClaveIdempotencia != q.ClaveIdempotencia || p.ReferenciaExterna != q.ReferenciaExterna || p.Cuotas != 1 {
			t.Fatalf("el reenvío no es igual: %+v", p)
		}
	}
	a.vueltas(5)
	if r := a.actual(); r.Estado != "Aprobado" {
		t.Fatalf("cobro = %+v", r)
	}
	a.numeros(map[string]int{nPagos: 1, nFacturas: 1})
}

// Una orden recuperada después de varios cortes sigue en la terminal: el cliente puede pagar.
func TestCobroPoint_RecuperadaDespuesDeTimeout(t *testing.T) {
	a := conPoint(t, "ok")
	a.point.FallarCon(pagosdominio.ErrMPSinConexion)
	a.abierto("p-1", 500_000)
	a.vueltas(4)
	if r := a.actual(); r.Estado != "Timeout" || !r.SinConexion {
		t.Fatalf("cobro = %+v", r)
	}
	a.point.FallarCon(nil)
	a.vueltas(2)
	if r := a.actual(); r.Estado != "Timeout" {
		t.Fatalf("cobro = %+v; tenía que seguir esperando", r)
	}
	a.vueltas(6)
	if r := a.actual(); r.Estado != "Aprobado" {
		t.Fatalf("cobro = %+v", r)
	}
	a.numeros(map[string]int{nPagos: 1})
}

func TestCobroPoint_NoSeCobro(t *testing.T) {
	t.Run("terminal ocupada", func(t *testing.T) {
		a := conPoint(t, "point-ocupada")
		if r := a.abierto("p-1", 500_000); r.Estado != "Rechazado" || r.Mensaje != "La terminal Point ya tiene otro cobro en curso." {
			t.Fatalf("cobro = %+v", r)
		}
		a.numeros(map[string]int{nPagos: 0, saldoCC: 800_000})
	})
	t.Run("rechazado", func(t *testing.T) {
		a := conPoint(t, "point-rechaza")
		a.abierto("p-1", 500_000)
		a.vueltas(6)
		if r := a.actual(); r.Estado != "Rechazado" || r.Mensaje != "Mercado Pago rechazó el pago. No se cobró nada." {
			t.Fatalf("cobro = %+v", r)
		}
	})
	t.Run("cancelar", func(t *testing.T) {
		a := conPoint(t, "ok")
		c := a.abierto("p-1", 500_000)
		if r := leerPoint(t, a.accion(c.ID, "cancelar", "").quiere(t, http.StatusOK)); r.Estado != "Cancelado" {
			t.Fatalf("cobro = %+v", r)
		}
		a.abierto("p-2", 500_000)
		if p := a.point.LlamadasCobro(); p[0].ClaveIdempotencia == p[1].ClaveIdempotencia || p[0].ReferenciaExterna == p[1].ReferenciaExterna {
			t.Error("el cobro siguiente tiene que llevar clave y referencia nuevas")
		}
	})
	t.Run("cancelar cuando ya pagó", func(t *testing.T) {
		a := conPoint(t, "ok")
		c := a.abierto("p-1", 500_000)
		a.rel.Avanzar(11 * time.Second)
		if r := leerPoint(t, a.accion(c.ID, "cancelar", "").quiere(t, http.StatusOK)); r.Estado != "Aprobado" || r.Saldo != 300_000 {
			t.Fatalf("cobro = %+v", r)
		}
	})
	t.Run("la terminal tarda en cancelar", func(t *testing.T) {
		a := conPoint(t, "point-202")
		c := a.abierto("p-1", 500_000)
		if r := leerPoint(t, a.accion(c.ID, "cancelar", "").quiere(t, http.StatusOK)); r.Estado != "EsperandoPago" || !r.CancelacionPendiente {
			t.Fatalf("cobro = %+v", r)
		}
		a.vueltas(1)
		if r := a.actual(); r.Estado != "Cancelado" || r.CancelacionPendiente {
			t.Fatalf("cobro = %+v", r)
		}
	})
	t.Run("venció", func(t *testing.T) {
		a := conPoint(t, "point-action") // nadie paga
		a.abierto("p-1", 500_000)
		a.rel.Avanzar(11 * time.Minute)
		a.vueltas(1)
		if r := a.actual(); r.Estado != "Cancelado" || r.Mensaje != "El cobro venció. No se cobró nada." {
			t.Fatalf("cobro = %+v", r)
		}
	})
	t.Run("sin respuesta hasta vencer", func(t *testing.T) {
		a := conPoint(t, "ok")
		a.point.FallarCon(pagosdominio.ErrMPSinConexion)
		a.abierto("p-1", 500_000)
		a.vueltas(1)
		a.point.FallarCon(pagosdominio.ErrTerminalOcupada) // en un reenvío no prueba que no haya orden
		a.vueltas(5)
		if r := a.actual(); r.Estado != "Timeout" {
			t.Fatalf("cobro = %+v", r)
		}
		a.rel.Avanzar(11 * time.Minute)
		a.vueltas(1)
		if r := a.actual(); r.Estado != "Cancelado" || r.Mensaje != "No pudimos confirmar el cobro con tarjeta de $5.000: revisá en Mercado Pago." || a.avisos() != 1 {
			t.Fatalf("cobro = %+v", r)
		}
	})
}

// RN-14: con la terminal trabada se puede pasar a mano aunque Mercado Pago conteste.
func TestCobroPoint_TerminalTrabada(t *testing.T) {
	a := conPoint(t, "point-action")
	c := a.abierto("p-1", 500_000)
	a.vueltas(1)
	r := a.actual()
	if !r.RequiereAccion || r.SinConexion || r.Mensaje != "La terminal espera una acción. Revisala o pasá a cobro manual." {
		t.Fatalf("cobro = %+v", r)
	}
	if r = leerPoint(t, a.accion(c.ID, "manual", "").quiere(t, http.StatusOK)); !r.PasadoManual || r.RequiereAccion || r.Estado != "Timeout" ||
		!strings.HasPrefix(r.Mensaje, "El Point no responde.") {
		t.Fatalf("cobro = %+v", r)
	}
	a.vueltas(1) // la orden vieja se cancela para que nadie la pague
	if r = a.actual(); r.Estado != "Cancelado" {
		t.Fatalf("cobro = %+v", r)
	}
	a.anotarTarjeta("m-1", 500_000).quiere(t, http.StatusCreated)
	a.numeros(map[string]int{nPagos: 1, saldoCC: 300_000})
}

func pointPasadoAMano(t *testing.T, monto int64) (*apiPoint, cobroPointJSON) {
	t.Helper()
	a := conPoint(t, "ok")
	c := a.abierto("p-1", monto)
	if e := a.accion(c.ID, "manual", "").quiere(t, http.StatusConflict).codigoError(t); e != "mp_responde" {
		t.Fatalf("código = %s", e)
	}
	a.point.FallarCon(pagosdominio.ErrMPSinConexion)
	a.vueltas(3)
	if r := leerPoint(t, a.accion(c.ID, "manual", "").quiere(t, http.StatusOK)); !r.PasadoManual {
		t.Fatalf("cobro = %+v", r)
	}
	return a, c
}

// RN-14: antes de pasar a mano se consulta; si ya había pagado, el cobro se registra.
func TestCobroPoint_ManualConsultaAntes(t *testing.T) {
	a := conPoint(t, "ok")
	c := a.abierto("p-1", 500_000)
	a.point.FallarCon(pagosdominio.ErrMPSinConexion)
	a.vueltas(5)
	a.point.FallarCon(nil)
	if r := leerPoint(t, a.accion(c.ID, "manual", "").quiere(t, http.StatusOK)); r.Estado != "Aprobado" || r.PasadoManual {
		t.Fatalf("cobro = %+v", r)
	}
	a.numeros(map[string]int{nPagos: 1})
}

// CP-91, en los dos órdenes, también en una cuenta que solo cobra con el Point (T-NUE-108).
func TestCobroPoint_Tardio(t *testing.T) {
	t.Run("ya anotado: se une", func(t *testing.T) {
		a, _ := pointPasadoAMano(t, 500_000)
		if _, err := a.base.Escritor().ExecContext(t.Context(), `UPDATE cuenta_cobro SET admite_tarjeta_manual = 0`); err != nil {
			t.Fatal(err)
		}
		a.anotarTarjeta("m-1", 500_000).quiere(t, http.StatusCreated)
		a.point.FallarCon(nil)
		a.rel.Avanzar(10 * time.Second) // pagó mientras no había respuesta
		a.vueltas(1)
		if r := a.actual(); r.Estado != "Aprobado" || r.Tardio != "" || r.PagoID == nil {
			t.Fatalf("cobro = %+v", r)
		}
		a.numeros(map[string]int{nPagos: 1, nFacturas: 1, `SELECT count(*) FROM pago WHERE id_externo IS NOT NULL AND clave_solicitud = 'm-1'`: 1})
		// Resuelto el Point, esa cuenta vuelve a no aceptar tarjeta a mano.
		a.anotarTarjeta("m-2", 100_000).quiere(t, http.StatusBadRequest)
	})
	t.Run("sin anotar: avisa y alguien decide", func(t *testing.T) {
		a, c := pointPasadoAMano(t, 500_000)
		a.point.PagarEnCuotas(3)
		a.point.FallarCon(nil)
		a.rel.Avanzar(10 * time.Second) // pagó mientras no había respuesta
		a.vueltas(1)
		r := a.actual()
		if r.Tardio != "PENDIENTE" || r.Mensaje != "Entró un pago con tarjeta de $5.000 de Juan Pérez sin anotar." {
			t.Fatalf("cobro = %+v", r)
		}
		a.numeros(map[string]int{nPagos: 0, saldoCC: 800_000, nFacturas: 0, nCuotas: 0})
		for range 2 {
			a.accion(c.ID, "anotar", "").quiere(t, http.StatusOK)
		}
		a.numeros(map[string]int{nPagos: 1, saldoCC: 300_000, nFacturas: 1, nTardio: 1,
			`SELECT count(*) FROM pago WHERE medio = 'TARJETA' AND cuotas = 3`: 1})
	})
}

// RF-53 CP-85: pagado en otra cantidad de cuotas, se registra igual, avisa y queda auditado una sola vez.
func TestCobroPoint_CuotasDistintas(t *testing.T) {
	a := conPoint(t, "ok")
	a.point.PagarEnCuotas(3)
	c := a.abierto("p-1", 500_000)
	a.vueltas(8)
	r := a.actual()
	if r.Estado != "Aprobado" || r.Saldo != 300_000 || r.AvisoCuotas == nil || r.AvisoCuotas.Elegidas != 1 || r.AvisoCuotas.Pagadas != 3 ||
		r.AvisoCuotas.Mensaje != "Cobro de cuenta de Juan Pérez: se eligió 1 cuota y se pagó en 3." || r.AvisoCuotas.Detalle != "Revisá el costo en Mercado Pago." {
		t.Fatalf("cobro = %+v, aviso = %+v", r, r.AvisoCuotas)
	}
	a.numeros(map[string]int{nPagos: 1, nCuotas: 1, `SELECT count(*) FROM pago WHERE cuotas = 3 AND monto_centavos = 500000`: 1})
	if a.avisos() != 1 {
		t.Fatal("falta el aviso de la caja")
	}
	for range 2 {
		a.accion(c.ID, "visto", "").quiere(t, http.StatusOK)
	}
	if a.avisos() != 0 || a.actual().AvisoCuotas != nil {
		t.Error("el aviso visto sigue")
	}
}

// sinCancelar es un Mercado Pago que contesta las consultas y nunca las cancelaciones.
type sinCancelar struct {
	*integrados.Adaptador
	n *int
}

func (s *sinCancelar) Consultar(context.Context, contabilidaddominio.IntentoCobroCC) (contabilidaddominio.OrdenCobroCC, error) {
	return contabilidaddominio.OrdenCobroCC{ID: "ORD"}, nil
}

func (s *sinCancelar) Cancelar(context.Context, contabilidaddominio.IntentoCobroCC) (bool, error) {
	*s.n++
	return false, contabilidaddominio.ErrMPNoResponde
}

// RN-14: pasado a mano y sin poder cancelar, no se insiste sin fin (mismo tope que la venta, ADR 0035).
func TestCobroPoint_TopeDeCancelaciones(t *testing.T) {
	a, _ := pointPasadoAMano(t, 500_000)
	n := 0
	a.svc.ConCobrosIntegrados(&sinCancelar{Adaptador: a.adaptador(), n: &n}, a.limite, func() servicio.ConfigIntegrado {
		return servicio.ConfigIntegrado{QR: true, Point: true, Vencimiento: 10 * time.Minute}
	}, nil)
	a.vueltas(20)
	if n != 10 {
		t.Errorf("cancelaciones = %d; quiero 10", n)
	}
	if r := a.actual(); r.Estado != "Timeout" {
		t.Errorf("cobro = %+v", r)
	}
}
