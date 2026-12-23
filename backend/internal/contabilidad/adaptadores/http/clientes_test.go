// API HTTP de clientes, cuenta corriente y efectivo esperado RN-22 (plan
// T-PC1-15): /api/clientes*, /api/caja/turno/efectivo-esperado bajo
// servidor.ProtegerOrigen y sesion.Exigir (RNF-04, ADR 0003, ADR 0010).
// RF-20, RF-21, RF-44, RF-71, RN-22, CP-29, @PC-1 HU-07, 10.5, RNF-09,
// RNF-10, RNF-12 (enteros *_centavos), RNF-15 (fechas UTC 2006-01-02T15:04:05.000Z).
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/contabilidad/adaptadores/falso"
	contabilidadhttp "pos/backend/internal/contabilidad/adaptadores/http"
	"pos/backend/internal/contabilidad/adaptadores/sqlite"
	"pos/backend/internal/contabilidad/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

var conDecimalesHTTP = regexp.MustCompile(`":\s*-?\d+\.\d+`)

func nuevaAPIConFiado(t *testing.T, conPIN, fiadoEnabled bool) *api {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(apertura)
	aud := auditoria.NuevoServicio(r, b, servicio.Acciones()...)
	ventas := falso.NuevoVentas()
	svc, err := servicio.NuevoConFlags(b, sqlite.NuevoRepositorio(b), ventas, r, aud, flags.MasUsados{Cantidad: 16, Dias: 7}, fiadoEnabled)
	if err != nil {
		t.Fatal(err)
	}
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if conPIN {
		if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID); err != nil {
			t.Fatal(err)
		}
	}
	mux := servidor.NuevoMux("v-prueba", contabilidadhttp.Rutas(svc, nil))
	h := servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificador{}, mux, nil), nil)
	return &api{t: t, h: h, base: b, ventas: ventas, dueno: u.ID}
}

func (a *api) put(ruta, cuerpo string) respuesta {
	a.t.Helper()
	return a.hacer(pedido{metodo: "PUT", ruta: ruta, cuerpo: &cuerpo, cabeceras: map[string]string{"Origin": "http://" + hostPropio}})
}

func (r respuesta) codigoError(t *testing.T) string {
	t.Helper()
	var e struct {
		Error struct {
			Codigo  string `json:"codigo"`
			Mensaje string `json:"mensaje"`
		} `json:"error"`
	}
	if err := json.Unmarshal(r.cuerpo, &e); err != nil {
		t.Fatalf("error JSON inválido %s: %v", r.cuerpo, err)
	}
	if e.Error.Mensaje == "" {
		t.Errorf("error sin mensaje: %s", r.cuerpo)
	}
	return e.Error.Codigo
}

// RF-20, RF-21, RNF-04, RNF-09: sesión (401), Origin/Host (403), método (405);
// ABM/deudores funcionan sin turno abierto, mientras que pagos y efectivo
// esperado exigen turno abierto (409 sin_turno).
func TestHTTP_Clientes_SeguridadYSinTurno(t *testing.T) {
	a := nuevaAPIConFiado(t, true, true)
	vacio := `{}`
	alta := `{"nombre":"Juan Pérez","limite_centavos":2000000,"saldo_inicial_centavos":1500000}`
	pago := `{"clave_solicitud":"k-test","monto_centavos":100000}`

	for _, p := range []pedido{
		{metodo: "GET", ruta: "/api/clientes"},
		{metodo: "POST", ruta: "/api/clientes", cuerpo: &alta},
		{metodo: "GET", ruta: "/api/clientes/1"},
		{metodo: "PUT", ruta: "/api/clientes/1", cuerpo: &vacio},
		{metodo: "POST", ruta: "/api/clientes/1/baja"},
		{metodo: "POST", ruta: "/api/clientes/1/reactivar"},
		{metodo: "GET", ruta: "/api/clientes/1/movimientos"},
		{metodo: "POST", ruta: "/api/clientes/1/pagos", cuerpo: &pago},
		{metodo: "GET", ruta: "/api/clientes/deudores"},
		{metodo: "GET", ruta: "/api/caja/turno/efectivo-esperado"},
	} {
		t.Run("sin sesión "+p.metodo+" "+p.ruta, func(t *testing.T) {
			p.sinCookie = true
			a.hacer(p).quiereError(t, http.StatusUnauthorized, "sin_sesion", msjSinSesion)
		})
		t.Run("Origin ajeno "+p.metodo+" "+p.ruta, func(t *testing.T) {
			p.cabeceras = map[string]string{"Origin": "http://evil.example"}
			a.hacer(p).quiere(t, http.StatusForbidden)
		})
		t.Run("Host ajeno "+p.metodo+" "+p.ruta, func(t *testing.T) {
			p.cabeceras = map[string]string{"Host": "localhost"}
			a.hacer(p).quiere(t, http.StatusForbidden)
		})
	}

	for _, p := range []pedido{
		{metodo: "DELETE", ruta: "/api/clientes/1"},
		{metodo: "POST", ruta: "/api/clientes/deudores", cuerpo: &vacio},
		{metodo: "GET", ruta: "/api/clientes/1/baja"},
		{metodo: "GET", ruta: "/api/clientes/1/pagos"},
		{metodo: "POST", ruta: "/api/caja/turno/efectivo-esperado", cuerpo: &vacio},
	} {
		if r := a.hacer(p); r.codigo != http.StatusMethodNotAllowed {
			t.Errorf("%s %s = %d; quiero 405", p.metodo, p.ruta, r.codigo)
		}
	}

	// Sin turno abierto: alta, listado y deudores funcionan; pago y efectivo esperado -> 409 sin_turno.
	rAlta := a.post("/api/clientes", alta).quiere(t, http.StatusCreated)
	var creado struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	_ = json.Unmarshal(rAlta.cuerpo, &creado)
	a.get("/api/clientes").quiere(t, http.StatusOK)
	a.get("/api/clientes/deudores").quiere(t, http.StatusOK)

	if cod := a.post(fmt.Sprintf("/api/clientes/%d/pagos", creado.Cliente.ID), pago).quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("POST pago sin turno = %s; quiero sin_turno", cod)
	}
	if cod := a.get("/api/caja/turno/efectivo-esperado").quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("GET efectivo-esperado sin turno = %s; quiero sin_turno", cod)
	}
}

// RF-21, RF-44, RF-71, RNF-09, RNF-12, RNF-15: contrato JSON completo de ABM,
// deudores y ficha de movimientos (400/404/409, enteros *_centavos y UTC ...000Z).
func TestHTTP_Clientes_ContratoABMDeudoresYMovimientos(t *testing.T) {
	a := nuevaAPIConFiado(t, true, true)

	// Alta con saldo inicial $15.000, límite $20.000, teléfono y DNI.
	r1 := a.post("/api/clientes", `{
		"nombre":"Juan Pérez",
		"telefono":"11 5555-1234",
		"doc_nro":"30111222",
		"limite_centavos":2000000,
		"saldo_inicial_centavos":1500000
	}`).quiere(t, http.StatusCreated)
	if conDecimalesHTTP.Match(r1.cuerpo) {
		t.Errorf("POST /api/clientes con decimales: %s", r1.cuerpo)
	}
	var c1 struct {
		Cliente struct {
			ID             int64   `json:"id"`
			Nombre         string  `json:"nombre"`
			Telefono       *string `json:"telefono"`
			DocNro         *string `json:"doc_nro"`
			LimiteCentavos int64   `json:"limite_centavos"`
			SaldoCentavos  int64   `json:"saldo_centavos"`
			EstadoDeuda    string  `json:"estado_deuda"`
			Activo         bool    `json:"activo"`
			CreatedAt      string  `json:"created_at"`
			UpdatedAt      string  `json:"updated_at"`
			DeletedAt      *string `json:"deleted_at"`
		} `json:"cliente"`
	}
	if err := json.Unmarshal(r1.cuerpo, &c1); err != nil {
		t.Fatalf("JSON inválido: %v (%s)", err, r1.cuerpo)
	}
	if c1.Cliente.ID <= 0 || c1.Cliente.Nombre != "Juan Pérez" ||
		c1.Cliente.SaldoCentavos != 1_500_000 || c1.Cliente.LimiteCentavos != 2_000_000 ||
		c1.Cliente.EstadoDeuda != "dentro_limite" || !c1.Cliente.Activo ||
		!strings.HasSuffix(c1.Cliente.CreatedAt, ".000Z") || c1.Cliente.DeletedAt != nil {
		t.Errorf("cliente creado = %+v (%s)", c1.Cliente, r1.cuerpo)
	}

	// Segundo cliente con saldo $0 para probar baja/reactivación y edición.
	r2 := a.post("/api/clientes", `{"nombre":"Ana Gómez","limite_centavos":0,"saldo_inicial_centavos":0}`).quiere(t, http.StatusCreated)
	var c2 struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	_ = json.Unmarshal(r2.cuerpo, &c2)

	// GET /api/clientes?q=perez encuentra a Juan sin acento.
	rList := a.get("/api/clientes?q=perez").quiere(t, http.StatusOK)
	var list struct {
		Clientes []struct {
			ID int64 `json:"id"`
		} `json:"clientes"`
	}
	if err := json.Unmarshal(rList.cuerpo, &list); err != nil || len(list.Clientes) != 1 || list.Clientes[0].ID != c1.Cliente.ID {
		t.Errorf("GET ?q=perez = %s; quiero solo Juan", rList.cuerpo)
	}

	// GET /api/clientes/{id} y 404.
	a.get(fmt.Sprintf("/api/clientes/%d", c1.Cliente.ID)).quiere(t, http.StatusOK)
	if cod := a.get("/api/clientes/99999").quiere(t, http.StatusNotFound).codigoError(t); cod != "no_existe" {
		t.Errorf("GET inexistente = %s; quiero no_existe", cod)
	}
	if cod := a.get("/api/clientes/abc").quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
		t.Errorf("GET id inválido = %s; quiero datos_invalidos", cod)
	}

	// PUT /api/clientes/{id} y 409 doc_repetido.
	if cod := a.put(fmt.Sprintf("/api/clientes/%d", c2.Cliente.ID), `{"nombre":"Ana","doc_nro":"30111222","limite_centavos":0}`).
		quiere(t, http.StatusConflict).codigoError(t); cod != "doc_repetido" {
		t.Errorf("PUT doc duplicado = %s; quiero doc_repetido", cod)
	}
	a.put(fmt.Sprintf("/api/clientes/%d", c2.Cliente.ID), `{"nombre":"Ana María Gómez","telefono":"11-3333-4444","doc_nro":"28999111","limite_centavos":500000}`).
		quiere(t, http.StatusOK)

	// Baja con saldo -> 409 cliente_con_saldo; baja sin saldo -> 204; reactivar -> 204.
	if cod := a.post(fmt.Sprintf("/api/clientes/%d/baja", c1.Cliente.ID), "").quiere(t, http.StatusConflict).codigoError(t); cod != "cliente_con_saldo" {
		t.Errorf("baja con saldo = %s; quiero cliente_con_saldo", cod)
	}
	a.post(fmt.Sprintf("/api/clientes/%d/baja", c2.Cliente.ID), "").quiere(t, http.StatusNoContent)
	if cod := a.post(fmt.Sprintf("/api/clientes/%d/baja", c2.Cliente.ID), "").quiere(t, http.StatusConflict).codigoError(t); cod != "cliente_inactivo" {
		t.Errorf("segunda baja = %s; quiero cliente_inactivo", cod)
	}
	if cod := a.put(fmt.Sprintf("/api/clientes/%d", c2.Cliente.ID), `{"nombre":"Ana","limite_centavos":0}`).
		quiere(t, http.StatusConflict).codigoError(t); cod != "cliente_inactivo" {
		t.Errorf("editar inactivo = %s; quiero cliente_inactivo", cod)
	}
	a.post(fmt.Sprintf("/api/clientes/%d/reactivar", c2.Cliente.ID), "").quiere(t, http.StatusNoContent)
	if cod := a.post(fmt.Sprintf("/api/clientes/%d/reactivar", c2.Cliente.ID), "").quiere(t, http.StatusConflict).codigoError(t); cod != "cliente_ya_activo" {
		t.Errorf("reactivar activo = %s; quiero cliente_ya_activo", cod)
	}

	// GET /api/clientes/{id}/movimientos y GET /api/clientes/deudores.
	rMovs := a.get(fmt.Sprintf("/api/clientes/%d/movimientos", c1.Cliente.ID)).quiere(t, http.StatusOK)
	if conDecimalesHTTP.Match(rMovs.cuerpo) {
		t.Errorf("movimientos con decimales: %s", rMovs.cuerpo)
	}
	var movs struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
		Movimientos []struct {
			Tipo          string `json:"tipo"`
			MontoCentavos int64  `json:"monto_centavos"`
			FechaHora     string `json:"fecha_hora"`
		} `json:"movimientos"`
	}
	if err := json.Unmarshal(rMovs.cuerpo, &movs); err != nil || len(movs.Movimientos) != 1 ||
		movs.Movimientos[0].Tipo != "SALDO_INICIAL" || movs.Movimientos[0].MontoCentavos != 1_500_000 ||
		!strings.HasSuffix(movs.Movimientos[0].FechaHora, ".000Z") {
		t.Errorf("movimientos = %s (%v)", rMovs.cuerpo, err)
	}

	rDeud := a.get("/api/clientes/deudores").quiere(t, http.StatusOK)
	var deud struct {
		Deudores []struct {
			Cliente struct {
				ID            int64 `json:"id"`
				SaldoCentavos int64 `json:"saldo_centavos"`
			} `json:"cliente"`
			UltimoMovimiento string `json:"ultimo_movimiento"`
			DiasDeuda        int    `json:"dias_deuda"`
		} `json:"deudores"`
	}
	if err := json.Unmarshal(rDeud.cuerpo, &deud); err != nil || len(deud.Deudores) != 1 ||
		deud.Deudores[0].Cliente.ID != c1.Cliente.ID || !strings.HasSuffix(deud.Deudores[0].UltimoMovimiento, ".000Z") {
		t.Errorf("deudores = %s (%v)", rDeud.cuerpo, err)
	}
	rDeud7 := a.get("/api/clientes/deudores?min_dias=7").quiere(t, http.StatusOK)
	if !strings.Contains(string(rDeud7.cuerpo), `"deudores":[]`) {
		t.Errorf("deudores min_dias=7 recién creado = %s; quiero vacío", rDeud7.cuerpo)
	}

	// Validaciones 400 datos_invalidos.
	for _, malo := range []struct{ metodo, ruta, cuerpo string }{
		{"POST", "/api/clientes", `{"nombre":""}`},
		{"POST", "/api/clientes", `{"nombre":"X","limite_centavos":100.5}`},
		{"POST", "/api/clientes", `{"nombre":"X","saldo_inicial_centavos":-1}`},
		{"POST", "/api/clientes", `{"nombre":"X","doc_nro":"123"}`},
		{"POST", "/api/clientes", `{"nombre":"X","extra":1}`},
		{"POST", "/api/clientes", `{roto`},
		{"GET", "/api/clientes/deudores?min_dias=-1", ``},
		{"GET", "/api/clientes/deudores?min_dias=abc", ``},
	} {
		var resp respuesta
		if malo.metodo == "POST" {
			resp = a.post(malo.ruta, malo.cuerpo)
		} else {
			resp = a.get(malo.ruta)
		}
		if cod := resp.quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
			t.Errorf("%s %s (%s) = %s; quiero datos_invalidos", malo.metodo, malo.ruta, malo.cuerpo, cod)
		}
	}
}

// RF-21, RN-22, CP-29, @PC-1 HU-07, 10.5, RNF-10, RNF-12: POST /api/clientes/{id}/pagos,
// GET /api/caja/turno/efectivo-esperado (sin exponer esperado en GET /api/caja/turno)
// y bloqueo fiado_enabled = false -> 409 no_disponible.
func TestHTTP_Clientes_CobroCC_EfectivoEsperadoYFlags(t *testing.T) {
	a := nuevaAPIConFiado(t, true, true)
	a.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":2000000}`).quiere(t, http.StatusCreated)

	// GET /api/caja/turno sigue sin exponer esperado_efectivo_centavos (arqueo ciego F2).
	rTurno := a.get("/api/caja/turno").quiere(t, http.StatusOK)
	if strings.Contains(string(rTurno.cuerpo), "esperado_efectivo_centavos") {
		t.Errorf("GET /api/caja/turno no debe exponer esperado_efectivo_centavos: %s", rTurno.cuerpo)
	}

	rCli := a.post("/api/clientes", `{"nombre":"Juan Pérez","limite_centavos":2000000,"saldo_inicial_centavos":1500000}`).
		quiere(t, http.StatusCreated)
	var cliResp struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	_ = json.Unmarshal(rCli.cuerpo, &cliResp)

	// Cobro Alt+W de $10.000 con $20.000 recibidos -> vuelto $10.000, saldo $5.000.
	rPago := a.post(fmt.Sprintf("/api/clientes/%d/pagos", cliResp.Cliente.ID),
		`{"clave_solicitud":"k-test","monto_centavos":1000000,"efectivo_recibido_centavos":2000000,"nota":"Abono"}`).quiere(t, http.StatusCreated)
	if conDecimalesHTTP.Match(rPago.cuerpo) {
		t.Errorf("POST pago con decimales: %s", rPago.cuerpo)
	}
	var pagoResp struct {
		Cliente struct {
			SaldoCentavos int64  `json:"saldo_centavos"`
			EstadoDeuda   string `json:"estado_deuda"`
		} `json:"cliente"`
		Movimiento struct {
			Tipo          string `json:"tipo"`
			MontoCentavos int64  `json:"monto_centavos"`
		} `json:"movimiento"`
		Pago struct {
			Medio          string `json:"medio"`
			MontoCentavos  int64  `json:"monto_centavos"`
			VueltoCentavos int64  `json:"vuelto_centavos"`
			Estado         string `json:"estado"`
		} `json:"pago"`
		EfectivoRecibidoCentavos int64 `json:"efectivo_recibido_centavos"`
		SaldoAnteriorCentavos    int64 `json:"saldo_anterior_centavos"`
		SaldoActualCentavos      int64 `json:"saldo_actual_centavos"`
	}
	if err := json.Unmarshal(rPago.cuerpo, &pagoResp); err != nil {
		t.Fatalf("JSON pago inválido: %v (%s)", err, rPago.cuerpo)
	}
	if pagoResp.SaldoAnteriorCentavos != 1_500_000 || pagoResp.SaldoActualCentavos != 500_000 ||
		pagoResp.Cliente.SaldoCentavos != 500_000 || pagoResp.EfectivoRecibidoCentavos != 2_000_000 ||
		pagoResp.Movimiento.Tipo != "PAGO" || pagoResp.Movimiento.MontoCentavos != -1_000_000 ||
		pagoResp.Pago.Medio != "EFECTIVO" || pagoResp.Pago.MontoCentavos != 1_000_000 ||
		pagoResp.Pago.VueltoCentavos != 1_000_000 || pagoResp.Pago.Estado != "APROBADO" {
		t.Errorf("respuesta cobro CC = %+v (%s)", pagoResp, rPago.cuerpo)
	}

	// GET /api/caja/turno/efectivo-esperado -> $20.000 + $10.000 = $30.000.
	rEsp := a.get("/api/caja/turno/efectivo-esperado").quiere(t, http.StatusOK)
	var esp struct {
		TurnoID                      int64 `json:"turno_id"`
		FondoFijoCentavos            int64 `json:"fondo_fijo_centavos"`
		PagosEfectivoVentasCentavos  int64 `json:"pagos_efectivo_ventas_centavos"`
		CobrosCCEfectivoCentavos     int64 `json:"cobros_cc_efectivo_centavos"`
		DevolucionesEfectivoCentavos int64 `json:"devoluciones_efectivo_centavos"`
		EsperadoEfectivoCentavos     int64 `json:"esperado_efectivo_centavos"`
	}
	if err := json.Unmarshal(rEsp.cuerpo, &esp); err != nil {
		t.Fatal(err)
	}
	if esp.TurnoID <= 0 || esp.FondoFijoCentavos != 2_000_000 || esp.CobrosCCEfectivoCentavos != 1_000_000 ||
		esp.PagosEfectivoVentasCentavos != 0 || esp.DevolucionesEfectivoCentavos != 0 ||
		esp.EsperadoEfectivoCentavos != 3_000_000 {
		t.Errorf("efectivo esperado = %+v", esp)
	}

	// Rechazos en pago CC.
	if cod := a.post(fmt.Sprintf("/api/clientes/%d/pagos", cliResp.Cliente.ID), `{"clave_solicitud":"k-2","monto_centavos":600000}`).
		quiere(t, http.StatusConflict).codigoError(t); cod != "abono_supera_deuda" {
		t.Errorf("abono > saldo = %s; quiero abono_supera_deuda", cod)
	}
	if cod := a.post(fmt.Sprintf("/api/clientes/%d/pagos", cliResp.Cliente.ID), `{"clave_solicitud":"k-3","monto_centavos":100000,"efectivo_recibido_centavos":50000}`).
		quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
		t.Errorf("recibido < monto = %s; quiero datos_invalidos", cod)
	}
	if cod := a.post("/api/clientes/999999/pagos", `{"clave_solicitud":"k-4","monto_centavos":100000}`).
		quiere(t, http.StatusNotFound).codigoError(t); cod != "no_existe" {
		t.Errorf("pago a inexistente = %s; quiero no_existe", cod)
	}

	// fiado_enabled = false -> 409 no_disponible en mutaciones y pagos CC.
	aOff := nuevaAPIConFiado(t, true, false)
	aOff.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":2000000}`).quiere(t, http.StatusCreated)
	for _, c := range []struct{ metodo, ruta, body string }{
		{"POST", "/api/clientes", `{"nombre":"Juan"}`},
		{"PUT", "/api/clientes/1", `{"nombre":"Juan","limite_centavos":0}`},
		{"POST", "/api/clientes/1/baja", ""},
		{"POST", "/api/clientes/1/reactivar", ""},
		{"POST", "/api/clientes/1/pagos", `{"clave_solicitud":"k-test","monto_centavos":100000}`},
	} {
		var r respuesta
		if c.metodo == "PUT" {
			r = aOff.put(c.ruta, c.body)
		} else {
			r = aOff.post(c.ruta, c.body)
		}
		if cod := r.quiere(t, http.StatusConflict).codigoError(t); cod != "no_disponible" {
			t.Errorf("%s %s con fiado_enabled=false = %s; quiero no_disponible", c.metodo, c.ruta, cod)
		}
	}
}

type antiguedadJSON struct {
	Tramo0a30   int64   `json:"tramo_0_30_centavos"`
	Tramo31a60  int64   `json:"tramo_31_60_centavos"`
	TramoMas60  int64   `json:"tramo_mas_60_centavos"`
	Vencido     int64   `json:"vencido_centavos"`
	DiasMasVie  int     `json:"dias_deuda_mas_vieja"`
	MasViejaDes *string `json:"deuda_mas_vieja_desde"`
}

type clienteAntJSON struct {
	ID                int64          `json:"id"`
	SaldoCentavos     int64          `json:"saldo_centavos"`
	PlazoDias         *int           `json:"plazo_dias"`
	PlazoEfectivoDias int            `json:"plazo_efectivo_dias"`
	Antiguedad        antiguedadJSON `json:"antiguedad"`
}

func (a *api) cliente(t *testing.T, r respuesta) clienteAntJSON {
	t.Helper()
	var c struct {
		Cliente clienteAntJSON `json:"cliente"`
	}
	if err := json.Unmarshal(r.cuerpo, &c); err != nil {
		t.Fatalf("JSON inválido: %v (%s)", err, r.cuerpo)
	}
	return c.Cliente
}

// movAntes inserta un movimiento con fecha apertura − dias (el turno hay que abrirlo antes).
func (a *api) movAntes(cliente int64, tipo string, monto int64, dias int) {
	a.t.Helper()
	var turno int64
	if err := a.base.Lector().QueryRowContext(a.t.Context(), `SELECT id FROM caja_turno WHERE estado = 'ABIERTO'`).Scan(&turno); err != nil {
		a.t.Fatal(err)
	}
	f := db.Fecha(apertura.Add(-time.Duration(dias) * 24 * time.Hour))
	if _, err := a.base.Escritor().ExecContext(a.t.Context(), `INSERT INTO movimiento_cc
		(cliente_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at) VALUES (?, ?, ?, ?, ?, 0, ?, ?)`,
		cliente, turno, a.dueno, tipo, monto, f, f); err != nil {
		a.t.Fatal(err)
	}
}

// RF-86, CP-62, @PC-4 HU-07 (T-PC4-07): contrato de antigüedad y plazo. La ficha trae plazo_dias (null = general),
// plazo_efectivo_dias y antiguedad; POST/PUT aceptan plazo_dias (PUT: ausente no cambia, null = general, 0/366 → 400);
// deudores acepta min_dias y orden (inválido → 400).
func TestHTTP_ClienteAntiguedadYPlazo(t *testing.T) {
	a := nuevaAPIConFiado(t, true, true)
	a.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":2000000}`).quiere(t, http.StatusCreated)

	juan := a.cliente(t, a.post("/api/clientes", `{"nombre":"Juan Pérez","limite_centavos":2000000}`).quiere(t, http.StatusCreated))
	if juan.PlazoDias != nil || juan.PlazoEfectivoDias != 30 {
		t.Errorf("alta sin plazo = %v / %d; quiero null y 30", juan.PlazoDias, juan.PlazoEfectivoDias)
	}
	a.movAntes(juan.ID, "CARGO", 1_000_000, 70)
	a.movAntes(juan.ID, "CARGO", 500_000, 40)
	a.movAntes(juan.ID, "CARGO", 300_000, 5)
	a.movAntes(juan.ID, "PAGO", -1_200_000, 1)
	ruta := fmt.Sprintf("/api/clientes/%d", juan.ID)

	r := a.get(ruta).quiere(t, http.StatusOK)
	if conDecimalesHTTP.Match(r.cuerpo) {
		t.Errorf("GET cliente con decimales: %s", r.cuerpo)
	}
	desde := db.Fecha(apertura.Add(-40 * 24 * time.Hour))
	got := a.cliente(t, r)
	if got.Antiguedad.MasViejaDes == nil || *got.Antiguedad.MasViejaDes != desde {
		t.Errorf("deuda_mas_vieja_desde = %v; quiero %s", got.Antiguedad.MasViejaDes, desde)
	}
	if got.Antiguedad.Tramo0a30 != 300_000 || got.Antiguedad.Tramo31a60 != 300_000 || got.Antiguedad.TramoMas60 != 0 ||
		got.Antiguedad.Vencido != 300_000 || got.Antiguedad.DiasMasVie != 40 {
		t.Errorf("antiguedad = %+v; quiero 300000/300000/0, vencido 300000, 40 días", got.Antiguedad)
	}
	for _, clave := range []string{`"tramo_0_30_centavos"`, `"tramo_31_60_centavos"`, `"tramo_mas_60_centavos"`, `"vencido_centavos"`,
		`"dias_deuda_mas_vieja"`, `"deuda_mas_vieja_desde"`, `"plazo_dias"`, `"plazo_efectivo_dias"`} {
		if !strings.Contains(string(r.cuerpo), clave) {
			t.Errorf("falta %s en %s", clave, r.cuerpo)
		}
	}
	// La lista y los movimientos traen lo mismo.
	var lista struct {
		Clientes []clienteAntJSON `json:"clientes"`
	}
	if err := json.Unmarshal(a.get("/api/clientes?q=perez").quiere(t, http.StatusOK).cuerpo, &lista); err != nil || len(lista.Clientes) != 1 || lista.Clientes[0].Antiguedad.Vencido != 300_000 {
		t.Errorf("lista = %+v, %v", lista, err)
	}
	var mov struct {
		Cliente clienteAntJSON `json:"cliente"`
	}
	if err := json.Unmarshal(a.get(ruta+"/movimientos").quiere(t, http.StatusOK).cuerpo, &mov); err != nil || mov.Cliente.Antiguedad.Vencido != 300_000 {
		t.Errorf("movimientos.cliente = %+v, %v", mov.Cliente, err)
	}

	// PUT: ausente no cambia; número fija el plazo propio (vencido baja a 0 con 60); null vuelve al general.
	a.put(ruta, `{"nombre":"Juan Pérez","limite_centavos":2000000,"plazo_dias":60}`).quiere(t, http.StatusOK)
	p := a.cliente(t, a.get(ruta).quiere(t, http.StatusOK))
	if p.PlazoDias == nil || *p.PlazoDias != 60 || p.PlazoEfectivoDias != 60 || p.Antiguedad.Vencido != 0 {
		t.Errorf("con plazo 60 = %+v; quiero propio 60 y vencido 0", p)
	}
	a.put(ruta, `{"nombre":"Juan A. Pérez","limite_centavos":2000000}`).quiere(t, http.StatusOK)
	p = a.cliente(t, a.get(ruta).quiere(t, http.StatusOK))
	if p.PlazoDias == nil || *p.PlazoDias != 60 {
		t.Errorf("PUT sin plazo_dias lo cambió: %v; quiero 60", p.PlazoDias)
	}
	a.put(ruta, `{"nombre":"Juan A. Pérez","limite_centavos":2000000,"plazo_dias":null}`).quiere(t, http.StatusOK)
	p = a.cliente(t, a.get(ruta).quiere(t, http.StatusOK))
	if p.PlazoDias != nil || p.PlazoEfectivoDias != 30 || p.Antiguedad.Vencido != 300_000 {
		t.Errorf("PUT con null = %+v; quiero general 30 y vencido 300000", p)
	}
	const msjPlazo = "El plazo de pago tiene que estar entre 1 y 365 días."
	for _, mal := range []string{"0", "366"} {
		a.put(ruta, `{"nombre":"Juan","limite_centavos":0,"plazo_dias":`+mal+`}`).
			quiereError(t, http.StatusBadRequest, "datos_invalidos", msjPlazo)
		a.post("/api/clientes", `{"nombre":"Otro `+mal+`","plazo_dias":`+mal+`}`).
			quiereError(t, http.StatusBadRequest, "datos_invalidos", msjPlazo)
	}
	conPlazo := a.cliente(t, a.post("/api/clientes", `{"nombre":"Con Plazo","plazo_dias":45}`).quiere(t, http.StatusCreated))
	if conPlazo.PlazoDias == nil || *conPlazo.PlazoDias != 45 || conPlazo.PlazoEfectivoDias != 45 {
		t.Errorf("POST con plazo 45 = %+v", conPlazo)
	}

	// Deudores: orden y min_dias.
	var deud struct {
		Deudores []struct {
			Cliente   clienteAntJSON `json:"cliente"`
			DiasDeuda int            `json:"dias_deuda"`
		} `json:"deudores"`
	}
	if err := json.Unmarshal(a.get("/api/clientes/deudores?min_dias=30&orden=antiguedad").quiere(t, http.StatusOK).cuerpo, &deud); err != nil ||
		len(deud.Deudores) != 1 || deud.Deudores[0].Cliente.ID != juan.ID || deud.Deudores[0].Cliente.Antiguedad.DiasMasVie != 40 || deud.Deudores[0].DiasDeuda != 1 {
		t.Errorf("deudores min_dias=30 = %+v, %v; quiero solo Juan (40 d, dias_deuda 1)", deud, err)
	}
	if err := json.Unmarshal(a.get("/api/clientes/deudores?min_dias=41").quiere(t, http.StatusOK).cuerpo, &deud); err != nil || len(deud.Deudores) != 0 {
		t.Errorf("deudores min_dias=41 = %+v, %v; quiero vacío", deud, err)
	}
	a.get("/api/clientes/deudores?orden=saldo").quiere(t, http.StatusOK)
	a.get("/api/clientes/deudores?orden=alfabetico").quiereError(t, http.StatusBadRequest, "datos_invalidos", "El orden de la lista no es válido.")
	a.get("/api/clientes/deudores?min_dias=-1").quiereError(t, http.StatusBadRequest, "datos_invalidos", "Los días mínimos no son válidos.")
	a.get("/api/clientes/deudores?min_dias=abc").quiereError(t, http.StatusBadRequest, "datos_invalidos", "Los días mínimos no son válidos.")
}

// RF-86 RF-75: «Hoy» avisa cuántos clientes tienen la deuda vencida.
func TestHTTP_AvisoDeudaVencida(t *testing.T) {
	a := nuevaAPIConFiado(t, true, true)
	a.post("/api/caja/turno/apertura", `{"fondo_fijo_centavos":2000000}`).quiere(t, http.StatusCreated)
	juan := a.cliente(t, a.post("/api/clientes", `{"nombre":"Juan Pérez","limite_centavos":2000000}`).quiere(t, http.StatusCreated))
	a.movAntes(juan.ID, "CARGO", 300_000, 5)
	a.get("/api/salud/avisos").quiere(t, http.StatusOK).quiereJSON(t, `{"avisos":[]}`)
	a.movAntes(juan.ID, "CARGO", 500_000, 40)
	a.get("/api/salud/avisos").quiere(t, http.StatusOK).quiereJSON(t,
		`{"avisos":[{"codigo":"DEUDA_VENCIDA","nivel":"advertencia","texto":"1 cliente con la deuda vencida.","datos":{"cantidad":1}}]}`)
}
