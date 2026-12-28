// RF-80, RN-21, RNF-04, RNF-12 @PC-2: API HTTP de cobros recibidos y toggles
// por cuenta de cobro (T-PC2-09, tanda 2).
//
// Contrato HTTP bajo sesion.Exigir + servidor.ProtegerOrigen:
//
//	GET  /api/cobros-recibidos (?cuenta_cobro_id=&estado=&limite=)
//	     -> 200 {"cobros":[{"id","cuenta_cobro_id","cuenta_nombre","operacion_id"(string),"monto_centavos"(int64),"fecha_pago","tipo","estado","pago_id","e2e_fin"}],"cuentas":[{"cuenta_cobro_id","cuenta_nombre","ver_cobros","sonido_cobros","ultima_consulta_en","ultimo_intento_en","estado_consulta"}]}
//	POST /api/cobros-recibidos/actualizar {} -> 200 {"ok":true}
//	PUT  /api/cuentas-cobro/{id}/cobros {"ver_cobros","sonido_cobros","pin"} -> 200 {"cuenta":{...},"sin_cambios":bool}
//	cuentaSalida suma "ver_cobros" y "sonido_cobros".
package http_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"

	"pos/backend/internal/pagos/adaptadores/falso"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	"pos/backend/internal/pagos/dominio"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/reloj"
)

type cobroRecibidoJSON struct {
	ID            int64   `json:"id"`
	CuentaCobroID int64   `json:"cuenta_cobro_id"`
	CuentaNombre  string  `json:"cuenta_nombre"`
	OperacionID   string  `json:"operacion_id"`
	MontoCentavos int64   `json:"monto_centavos"`
	FechaPago     string  `json:"fecha_pago"`
	Tipo          string  `json:"tipo"`
	Estado        string  `json:"estado"`
	PagoID        *int64  `json:"pago_id"`
	E2EFin        *string `json:"e2e_fin"`
	// T-PC2-07: número de ticket de la venta vinculada (null si no hay vínculo).
	VentaNumeroTicket *int64 `json:"venta_numero_ticket"`
}

type cuentaConsultaJSON struct {
	CuentaCobroID    int64   `json:"cuenta_cobro_id"`
	CuentaNombre     string  `json:"cuenta_nombre"`
	VerCobros        bool    `json:"ver_cobros"`
	SonidoCobros     bool    `json:"sonido_cobros"`
	UltimaConsultaEn *string `json:"ultima_consulta_en"`
	UltimoIntentoEn  string  `json:"ultimo_intento_en"`
	EstadoConsulta   string  `json:"estado_consulta"`
}

type cobrosRecibidosRespuesta struct {
	Cobros  []cobroRecibidoJSON  `json:"cobros"`
	Cuentas []cuentaConsultaJSON `json:"cuentas"`
}

type cuentaCobrosConfigSalida struct {
	Cuenta struct {
		ID           int64 `json:"id"`
		VerCobros    bool  `json:"ver_cobros"`
		SonidoCobros bool  `json:"sonido_cobros"`
	} `json:"cuenta"`
	SinCambios bool `json:"sin_cambios"`
}

func nuevaAPICobrosRecibidos(t *testing.T) (a *apiPagos, cuentaID int64, rutaCuenta string) {
	t.Helper()
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	mpCuentas := falso.NuevaCuentasMP()
	mpPagos := falso.NuevosPagosMP(reloj.NuevoFalso(fechaRef))
	a = nuevaAPIPagos(t, func(s *servicio.Servicio, r *pagossqlite.Repositorio) {
		r.ConCifrador(cif)
		s.ConMercadoPago(mpCuentas).ConPagosMP(mpPagos)
	})
	a.post("/api/cuits", fmt.Sprintf(`{"cuit":%q,"razon_social":"Almacén","pin":%q}`, cuitValido, pinPrueba)).quiere(t, http.StatusCreated)
	r := a.post("/api/cuentas-cobro", cuerpoCuenta("MANUAL", "MP Mostrador", "")).quiere(t, http.StatusCreated)
	id := decodificar[resultadoMPJSON](t, r).Cuenta.ID
	ruta := fmt.Sprintf("/api/cuentas-cobro/%d", id)
	a.post(ruta+"/mp", conectar("TEST-recibidos-centinela-http", pinPrueba)).quiere(t, http.StatusOK)
	return a, id, ruta
}

// RF-80, RN-21, RNF-04, RNF-12: configurar toggles con PIN/auditoría, actualizar
// manualmente y listar cobros recibidos con filtros, string operacion_id e int64
// monto_centavos, sin exponer payer ni tokens.
func TestCobrosRecibidosHTTP_FlujoCompleto(t *testing.T) {
	a, cuentaID, ruta := nuevaAPICobrosRecibidos(t)

	// Sin cuentas marcadas todavía: listas vacías (no null).
	vacio := a.get("/api/cobros-recibidos").quiere(t, http.StatusOK)
	if !strings.Contains(string(vacio.cuerpo), `"cobros":[]`) || !strings.Contains(string(vacio.cuerpo), `"cuentas":[]`) {
		t.Errorf("respuesta inicial = %s; quiero arreglos []", vacio.cuerpo)
	}

	// PIN incorrecto -> 403.
	malPIN := a.put(ruta+"/cobros", `{"ver_cobros":true,"sonido_cobros":false,"pin":"0000"}`).quiere(t, http.StatusForbidden)
	if cod := malPIN.codigoError(t); cod != dominio.CodigoPINIncorrecto {
		t.Errorf("código = %q; quiero %q", cod, dominio.CodigoPINIncorrecto)
	}

	// PIN correcto -> 200, sin_cambios: false, audita CONFIGURACION_CAMBIADA.
	okRes := a.put(ruta+"/cobros", fmt.Sprintf(`{"ver_cobros":true,"sonido_cobros":false,"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	cfg := decodificar[cuentaCobrosConfigSalida](t, okRes)
	if cfg.SinCambios || !cfg.Cuenta.VerCobros || cfg.Cuenta.SonidoCobros {
		t.Errorf("PUT cobros = %s", okRes.cuerpo)
	}

	// Sin cambios -> 200 sin_cambios: true, sin exigir PIN.
	sinCamRes := a.put(ruta+"/cobros", `{"ver_cobros":true,"sonido_cobros":false}`).quiere(t, http.StatusOK)
	cfg2 := decodificar[cuentaCobrosConfigSalida](t, sinCamRes)
	if !cfg2.SinCambios {
		t.Errorf("esperaba sin_cambios=true, got %s", sinCamRes.cuerpo)
	}

	// Verificar auditoría CONFIGURACION_CAMBIADA (1 alta + 1 conectar + 1 cobros = 3).
	nAud := a.contar(`SELECT count(*) FROM log_auditoria WHERE accion IN (?, 'CUENTA_COBRO_CONECTADA') AND entidad = 'cuenta_cobro' AND entidad_id = ?`,
		auditoria.AccionConfiguracionCambiada, cuentaID)
	if nAud != 3 {
		t.Errorf("auditoría cuenta_cobro = %d; quiero 3", nAud)
	}

	// GET /api/cuentas-cobro refleja ver_cobros y sonido_cobros.
	cuentasResp := a.get("/api/cuentas-cobro").quiere(t, http.StatusOK)
	if !strings.Contains(string(cuentasResp.cuerpo), `"ver_cobros":true`) || !strings.Contains(string(cuentasResp.cuerpo), `"sonido_cobros":false`) {
		t.Errorf("GET cuentas-cobro no expone flags: %s", cuentasResp.cuerpo)
	}

	// POST /api/cobros-recibidos/actualizar consulta el falso ("-recibidos").
	act := a.post("/api/cobros-recibidos/actualizar", `{}`).quiere(t, http.StatusOK)

	// GET /api/cobros-recibidos devuelve los cobros clasificados (sin salidas) y el estado de la cuenta.
	listaResp := a.get("/api/cobros-recibidos").quiere(t, http.StatusOK)
	cuerpoStr := string(listaResp.cuerpo)
	if strings.Contains(strings.ToLower(cuerpoStr), "payer") {
		t.Errorf("la respuesta contiene payer: %s", cuerpoStr)
	}
	res := decodificar[cobrosRecibidosRespuesta](t, listaResp)
	if len(res.Cobros) < 3 {
		t.Fatalf("cobros = %d (%s); quiero al menos 3 (CVU, MP->MP, OTRO)", len(res.Cobros), cuerpoStr)
	}
	for _, c := range res.Cobros {
		if c.OperacionID == "" || c.MontoCentavos <= 0 || c.CuentaNombre != "MP Mostrador" {
			t.Errorf("cobro incompleto = %+v", c)
		}
		// operacion_id tiene que serializarse como string JSON.
		if !strings.Contains(cuerpoStr, fmt.Sprintf(`"operacion_id":%q`, c.OperacionID)) {
			t.Errorf("operacion_id no está serializado como string JSON en %s", cuerpoStr)
		}
	}
	if len(res.Cuentas) != 1 || res.Cuentas[0].EstadoConsulta != "OK" || res.Cuentas[0].UltimaConsultaEn == nil {
		t.Errorf("cuentas = %+v", res.Cuentas)
	}

	// Filtros: estado=ARevisar, cuenta_cobro_id y limite=1.
	rev := a.get(fmt.Sprintf("/api/cobros-recibidos?cuenta_cobro_id=%d&estado=ARevisar&limite=1", cuentaID)).quiere(t, http.StatusOK)
	revDec := decodificar[cobrosRecibidosRespuesta](t, rev)
	if len(revDec.Cobros) != 1 || revDec.Cobros[0].Estado != "ARevisar" {
		t.Errorf("filtro ARevisar = %s", rev.cuerpo)
	}

	sinSecretos(t, a, okRes, act, listaResp, cuentasResp)
}

// RF-80, RN-23, CU-01 (T-PC2-07): un cobro vinculado a una venta expone `pago_id` y
// `venta_numero_ticket` (número visible, no el id interno); sin vínculo ambos son null.
func TestCobrosRecibidosHTTP_VentaNumeroTicketDelVinculo(t *testing.T) {
	a, cuentaID, _ := nuevaAPICobrosRecibidos(t)
	ctx := t.Context()
	if _, err := a.base.Escritor().ExecContext(ctx, "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	const f = "2026-12-09T15:00:00.000Z"
	for _, q := range []string{
		`INSERT INTO venta (id, numero_ticket, turno_id, usuario_id, dispositivo_id, fecha_hora, estado, created_at)
			VALUES (7, 41, 1, 1, 1, '` + f + `', 'Confirmada', '` + f + `')`,
		fmt.Sprintf(`INSERT INTO pago (id, venta_id, turno_id, cuenta_cobro_id, medio, monto_centavos, estado, aprobado_manual, id_externo, created_at)
			VALUES (3, 7, 1, %d, 'TRANSFERENCIA', 350000, 'APROBADO', 1, 'mp:2001', '%s')`, cuentaID, f),
		fmt.Sprintf(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, pago_id, created_at)
			VALUES (%d, 'mp:2001', 350000, '%s', 'TRANSFERENCIA_CVU', 'ARevisar', 3, '%s')`, cuentaID, f, f),
		fmt.Sprintf(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
			VALUES (%d, 'mp:2002', 120000, '%s', 'ENVIO_MP', 'Recibido', '%s')`, cuentaID, f, f),
	} {
		if _, err := a.base.Escritor().ExecContext(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	res := decodificar[cobrosRecibidosRespuesta](t, a.get("/api/cobros-recibidos").quiere(t, http.StatusOK))
	vistos := 0
	for _, c := range res.Cobros {
		switch c.OperacionID {
		case "2001":
			vistos++
			if c.PagoID == nil || *c.PagoID != 3 || c.VentaNumeroTicket == nil || *c.VentaNumeroTicket != 41 || c.Estado != "ARevisar" {
				t.Errorf("cobro 2001 = %+v; quiero pago_id 3 y venta_numero_ticket 41", c)
			}
		case "2002":
			vistos++
			if c.PagoID != nil || c.VentaNumeroTicket != nil {
				t.Errorf("cobro 2002 = %+v; sin vínculo quiero null en ambos", c)
			}
		}
	}
	if vistos != 2 {
		t.Fatalf("cobros vistos = %d; quiero 2 (%+v)", vistos, res.Cobros)
	}
}
