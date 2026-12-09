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
	nAud := a.contar(`SELECT count(*) FROM log_auditoria WHERE accion = ? AND entidad = 'cuenta_cobro' AND entidad_id = ?`,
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
