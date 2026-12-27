// API del cobro en efectivo/fiado y cancelación F11 (plan T-PC1-16):
// POST /api/caja/ticket/cobrar y POST /api/caja/ticket/cancelar, montadas bajo
// servidor.ProtegerOrigen y sesion.Exigir (RNF-04, ADR 0003, ADR 0010).
// RF-06, RF-20, RF-26, RF-32, RF-40, RF-47, RF-67, RF-71, RN-08, RN-14, RN-17,
// RN-18, RN-21, RN-22, CP-04, CP-29, CP-31, CP-34, CP-43, HU-04, HU-07, HU-17,
// HU-18 @PC-1, Sección 5, RNF-04 (sin PIN en logs ni respuestas), RNF-12
// (enteros *_centavos sin floats), RNF-15 (fechas UTC 2006-01-02T15:04:05.000Z).
//
// Contrato que asumen estas pruebas (backend/internal/pos/adaptadores/http):
//
//	POST /api/caja/ticket/cobrar →
//		Entrada: {"pagos":[{"medio":"EFECTIVO"|"FIADO","monto_centavos":int,"efectivo_recibido_centavos"?:int}],"imprimir"?:bool,"pin"?:string}
//		200: {"venta": VentaJSON, "pagos":[PagoJSON], "vuelto_centavos":int, "efectivo_recibido_centavos":int, "imprimir":bool}
//	POST /api/caja/ticket/cancelar →
//		Entrada: {"motivo": string} (o {} si el ticket ya quedó con 0 ítems activos)
//		200: {"venta": null, "cancelada": VentaJSON}
//
// Códigos {"error":{"codigo","mensaje"}}:
//   - 400 datos_invalidos, pin_formato
//   - 401 sin_sesion
//   - 403 pin_incorrecto (u Origin/Host ajeno)
//   - 405 método inválido
//   - 409 sin_turno, ticket_vacio, pin_requerido, cliente_requerido, cliente_inactivo,
//     no_disponible, falta_dueno, ticket_modificado, transicion_invalida
package http_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	posdominio "pos/backend/internal/pos/dominio"
	"regexp"
	"strconv"
	"strings"
	"testing"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contdominio "pos/backend/internal/contabilidad/dominio"
	contservicio "pos/backend/internal/contabilidad/servicio"
	fiscaldominio "pos/backend/internal/fiscal/dominio"
	pagosfalso "pos/backend/internal/pagos/adaptadores/falso"
	pagosmanual "pos/backend/internal/pagos/adaptadores/manual"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	pagosusuarios "pos/backend/internal/pagos/adaptadores/usuarios"
	pagosdominio "pos/backend/internal/pagos/dominio"
	pagosservicio "pos/backend/internal/pagos/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	poshttp "pos/backend/internal/pos/adaptadores/http"
	pospagos "pos/backend/internal/pos/adaptadores/pagos"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posusuarios "pos/backend/internal/pos/adaptadores/usuarios"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/registro"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

const pinHTTPPrueba = "7391"

var reUTCISO = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$`)
var reCampoDecimal = regexp.MustCompile(`"[^"]*_(centavos|milesimas)":\s*-?\d+\.\d+`)

type cobroAPI struct {
	t      *testing.T
	h      http.Handler
	base   *db.Base
	cat    *catservicio.Servicio
	cont   *contservicio.Servicio
	logBuf bytes.Buffer
	pos    *posservicio.Servicio // T-DIS-04: para fijar puertos opcionales (impresora del informe)
}

type cfgAPICobro struct {
	abrirTurno       bool
	fiadoEnabled     bool
	impresionModo    string
	impresionDefault string
	cuitsFacturables []string                      // T-PC3-04: CUIT aptos para la factura C (vacío = sin facturación configurada)
	puertoFiscal     posservicio.CuitsFacturables  // T-PC3-05 2b: pisa a cuitsFacturables (rubros y condiciones a medida)
	pagos            posservicio.Pagos             // T-PC3-05 ronda 2: cuentas de cobro para los tramos digitales
	topeReceptor     func() dinero.Centavos        // T-PC3-05 2b: tope de RN-09 en vivo
	comprobantes     posservicio.ComprobantesVenta // T-PC3-06: pertenencia y CAE de los comprobantes de una venta
}

type opcionAPICobro func(*cfgAPICobro)

func conAPICuitsFacturables(cuits ...string) opcionAPICobro {
	return func(c *cfgAPICobro) { c.cuitsFacturables = cuits }
}

func conAPIComprobantes(c posservicio.ComprobantesVenta) opcionAPICobro {
	return func(cfg *cfgAPICobro) { cfg.comprobantes = c }
}

func conAPISinTurno() opcionAPICobro    { return func(c *cfgAPICobro) { c.abrirTurno = false } }
func conAPIFiado(v bool) opcionAPICobro { return func(c *cfgAPICobro) { c.fiadoEnabled = v } }
func conAPIImpresion(m, d string) opcionAPICobro {
	return func(c *cfgAPICobro) { c.impresionModo = m; c.impresionDefault = d }
}

func nuevaAPICobro(t *testing.T, opts ...opcionAPICobro) *cobroAPI {
	t.Helper()
	cfg := cfgAPICobro{
		abrirTurno:       true,
		fiadoEnabled:     true,
		impresionModo:    "preguntar",
		impresionDefault: "no_imprimir",
	}
	for _, o := range opts {
		o(&cfg)
	}

	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	a := &cobroAPI{t: t, base: b}
	logger, err := registro.Nuevo(&a.logBuf, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}

	r := reloj.NuevoFalso(fechaRef)
	acciones := append(append(append(catservicio.Acciones(), contservicio.Acciones()...), posservicio.Acciones()...), usuarios.Acciones()...)
	aud := auditoria.NuevoServicio(r, b, acciones...)
	hash := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	usu := usuarios.NuevoServicio(b, r, hash, aud)
	if _, _, err := usu.AsegurarDueno(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := usu.FijarPINDueno(t.Context(), registro.Secreto(pinHTTPPrueba), cajaPC.ID); err != nil {
		t.Fatal(err)
	}

	a.cat = catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, aud)
	a.cont, err = contservicio.Nuevo(b, contsqlite.NuevoRepositorio(b), contsqlite.NuevoVentas(), r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.abrirTurno {
		ctx := sesion.ConDispositivo(t.Context(), cajaPC)
		if _, err := a.cont.AbrirTurno(ctx, 2_000_000); err != nil {
			t.Fatal(err)
		}
	}

	ob := outbox.Nuevo(b, r, logger)
	contAdapt := poscont.Nuevo(a.cont)
	posSvc := posservicio.NuevoCompleto(
		b,
		possqlite.NuevoRepositorio(b),
		contAdapt,
		poscat.Nuevo(a.cat),
		contAdapt,
		contAdapt,
		posusuarios.Nuevo(usu),
		ob,
		r,
		aud,
		true,
		cfg.fiadoEnabled,
		cfg.impresionModo,
		cfg.impresionDefault,
	)
	if len(cfg.cuitsFacturables) > 0 {
		posSvc.ConFacturacion(cuitsFalsos(cfg.cuitsFacturables), "digitales")
	}
	if cfg.puertoFiscal != nil {
		posSvc.ConFacturacion(cfg.puertoFiscal, "digitales")
	}
	if cfg.pagos != nil {
		posSvc.ConPagos(cfg.pagos)
	}
	if cfg.comprobantes != nil {
		posSvc.ConComprobantes(cfg.comprobantes)
	}
	if cfg.topeReceptor != nil {
		posSvc.ConTopeReceptor(cfg.topeReceptor, fiscaldominio.ExigeIdentificacion)
	}
	a.pos = posSvc
	mux := servidor.NuevoMux("v-prueba", poshttp.Rutas(posSvc, logger))
	a.h = servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificador{}, mux, logger), logger)
	return a
}

func (a *cobroAPI) hacer(metodo, ruta string, cuerpo *string, cabeceras map[string]string, conSesion bool) (int, []byte) {
	a.t.Helper()
	var body *strings.Reader
	if cuerpo != nil {
		body = strings.NewReader(*cuerpo)
	} else {
		body = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, "http://"+hostPropio+ruta, body)
	req.Host = hostPropio
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if conSesion {
		req.AddCookie(&http.Cookie{Name: sesion.NombreCookie, Value: tokenCaja})
	}
	for k, v := range cabeceras {
		if k == "Host" {
			req.Host = v
			continue
		}
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	return rec.Code, rec.Body.Bytes()
}

func (a *cobroAPI) post(ruta, cuerpo string) (int, []byte) {
	return a.hacer("POST", ruta, &cuerpo, map[string]string{"Origin": "http://" + hostPropio}, true)
}

func (a *cobroAPI) get(ruta string) (int, []byte) {
	return a.hacer("GET", ruta, nil, nil, true)
}

func (a *cobroAPI) codigoErr(b []byte) string {
	a.t.Helper()
	var env struct {
		Error struct {
			Codigo string `json:"codigo"`
		} `json:"error"`
	}
	if err := json.Unmarshal(b, &env); err != nil {
		a.t.Fatalf("decodificar error %q: %v", string(b), err)
	}
	return env.Error.Codigo
}

func (a *cobroAPI) sembrarProducto(nombre string, precio int64, cod string) {
	a.t.Helper()
	ctx := sesion.ConDispositivo(a.t.Context(), cajaPC)
	var catID int64
	if err := a.base.Lector().QueryRowContext(a.t.Context(), `SELECT c.id FROM categoria c
		JOIN rubro r ON r.id = c.rubro_id WHERE r.nombre = 'Almacén' AND c.nombre = 'General' AND c.deleted_at IS NULL`).Scan(&catID); err != nil {
		a.t.Fatal(err)
	}
	pv := dinero.Centavos(precio)
	p, err := a.cat.CrearProducto(ctx, catdominio.DatosProducto{
		Nombre:              nombre,
		CategoriaID:         catID,
		Tipo:                catdominio.TipoNormal,
		CostoCentavos:       dinero.Centavos(precio / 2),
		PrecioVentaCentavos: &pv,
	})
	if err != nil {
		a.t.Fatal(err)
	}
	if _, err := a.cat.AgregarCodigo(ctx, p.ID, cod, catdominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		a.t.Fatal(err)
	}
}

func (a *cobroAPI) escanear(cod string) {
	a.t.Helper()
	s, b := a.post("/api/caja/ticket/escanear", `{"codigo":"`+cod+`","origen":"lector","multiplicador":1}`)
	if s != http.StatusOK {
		a.t.Fatalf("escanear %s = %d %s", cod, s, b)
	}
}

func (a *cobroAPI) crearCliente(nombre string, limite, saldo int64) int64 {
	a.t.Helper()
	ctx := sesion.ConDispositivo(a.t.Context(), cajaPC)
	c, err := a.cont.CrearCliente(ctx, contdominio.DatosCliente{
		Nombre:               nombre,
		LimiteCentavos:       dinero.Centavos(limite),
		SaldoInicialCentavos: dinero.Centavos(saldo),
	})
	if err != nil {
		a.t.Fatal(err)
	}
	return c.ID
}

func (a *cobroAPI) asignarCliente(id int64) {
	a.t.Helper()
	b, _ := json.Marshal(map[string]int64{"cliente_id": id})
	s, body := a.post("/api/caja/ticket/cliente", string(b))
	if s != http.StatusOK {
		a.t.Fatalf("asignar cliente %d = %d %s", id, s, body)
	}
}

// RNF-04, ADR 0003, ADR 0010 @PC-1: exige sesión, mismo Origin/Host y método POST.
func TestHTTPCobro_AuthOrigenYMetodo(t *testing.T) {
	a := nuevaAPICobro(t)
	for _, ruta := range []string{"/api/caja/ticket/cobrar", "/api/caja/ticket/cancelar"} {
		body := `{}`
		if s, b := a.hacer("POST", ruta, &body, map[string]string{"Origin": "http://" + hostPropio}, false); s != http.StatusUnauthorized || a.codigoErr(b) != "sin_sesion" {
			t.Fatalf("%s sin sesión = %d %s; quiero 401 sin_sesion", ruta, s, b)
		}
		if s, _ := a.hacer("POST", ruta, &body, map[string]string{"Host": "evil.example", "Origin": "http://" + hostPropio}, true); s != http.StatusForbidden {
			t.Fatalf("%s Host ajeno = %d; quiero 403", ruta, s)
		}
		if s, _ := a.hacer("POST", ruta, &body, map[string]string{"Origin": "http://evil.example"}, true); s != http.StatusForbidden {
			t.Fatalf("%s Origin ajeno = %d; quiero 403", ruta, s)
		}
		if s, _ := a.hacer("GET", ruta, nil, nil, true); s != http.StatusMethodNotAllowed {
			t.Fatalf("GET %s = %d; quiero 405", ruta, s)
		}
	}
}

// RF-06, RF-26, RF-40, RF-47, RF-67, RF-71, CP-04, CP-29, CP-31, CP-43, RNF-12, RNF-15 @PC-1:
// cobro efectivo, fiado y mixto con respuesta JSON en centavos enteros y fechas UTC ...Z.
func TestHTTPCobrar_Efectivo_Fiado_Mixto_Y_FormatoJSON(t *testing.T) {
	t.Run("CP-04 efectivo $4.950 con $5.000 devuelve vuelto, pagos, imprimir y limpia TicketEnCurso", func(t *testing.T) {
		a := nuevaAPICobro(t, conAPIImpresion("preguntar", "no_imprimir"))
		a.sembrarProducto("Aceite", 495_000, "7791000000001")
		a.escanear("7791000000001")

		s, b := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"EFECTIVO","monto_centavos":495000,"efectivo_recibido_centavos":500000}]}`)
		if s != http.StatusOK {
			t.Fatalf("cobrar = %d %s", s, b)
		}
		if reCampoDecimal.Match(b) {
			t.Fatalf("respuesta JSON contiene decimales en centavos/milésimas: %s", b)
		}

		var resp struct {
			Venta struct {
				ID                 int64  `json:"id"`
				Estado             string `json:"estado"`
				FechaHora          string `json:"fecha_hora"`
				TotalFinalCentavos int64  `json:"total_final_centavos"`
			} `json:"venta"`
			Pagos []struct {
				ID             int64  `json:"id"`
				Medio          string `json:"medio"`
				MontoCentavos  int64  `json:"monto_centavos"`
				VueltoCentavos int64  `json:"vuelto_centavos"`
				Estado         string `json:"estado"`
				AutorizadoPor  *int64 `json:"autorizado_por"`
				CreatedAt      string `json:"created_at"`
			} `json:"pagos"`
			VueltoCentavos           int64 `json:"vuelto_centavos"`
			EfectivoRecibidoCentavos int64 `json:"efectivo_recibido_centavos"`
			Imprimir                 bool  `json:"imprimir"`
		}
		if err := json.Unmarshal(b, &resp); err != nil {
			t.Fatalf("unmarshal %s: %v", b, err)
		}
		if resp.Venta.Estado != string(posdominio.VentaConfirmada) || resp.Venta.TotalFinalCentavos != 495_000 ||
			!reUTCISO.MatchString(resp.Venta.FechaHora) {
			t.Fatalf("venta = %+v", resp.Venta)
		}
		if resp.VueltoCentavos != 5_000 || resp.EfectivoRecibidoCentavos != 500_000 || resp.Imprimir {
			t.Fatalf("totales cobro = %+v", resp)
		}
		if len(resp.Pagos) != 1 || resp.Pagos[0].Medio != "EFECTIVO" || resp.Pagos[0].MontoCentavos != 495_000 ||
			resp.Pagos[0].VueltoCentavos != 5_000 || resp.Pagos[0].Estado != "APROBADO" ||
			resp.Pagos[0].AutorizadoPor != nil || !reUTCISO.MatchString(resp.Pagos[0].CreatedAt) {
			t.Fatalf("pagos = %+v", resp.Pagos)
		}

		sGet, bGet := a.get("/api/caja/ticket")
		if sGet != http.StatusOK || strings.TrimSpace(string(bGet)) != `{"venta":null}` {
			t.Fatalf("GET /api/caja/ticket post cobro = %d %s", sGet, bGet)
		}

		// Segundo POST sobre venta ya confirmada -> 409 ticket_vacio y sin duplicados.
		sDup, bDup := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"EFECTIVO","monto_centavos":495000,"efectivo_recibido_centavos":500000}]}`)
		if sDup != http.StatusConflict || a.codigoErr(bDup) != "ticket_vacio" {
			t.Fatalf("segundo cobrar = %d %s; quiero 409 ticket_vacio", sDup, bDup)
		}
		var nVentas, nPagos, nOutbox int
		if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM venta WHERE estado = 'Confirmada'").Scan(&nVentas); err != nil {
			t.Fatal(err)
		}
		if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM pago").Scan(&nPagos); err != nil {
			t.Fatal(err)
		}
		if err := a.base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM outbox WHERE evento = 'VentaConfirmada'").Scan(&nOutbox); err != nil {
			t.Fatal(err)
		}
		if nVentas != 1 || nPagos != 1 || nOutbox != 1 {
			t.Fatalf("conteos tras segundo cobrar = ventas:%d pagos:%d outbox:%d; quiero 1/1/1", nVentas, nPagos, nOutbox)
		}
	})

	t.Run("CP-31 + RF-47 imprimir=true en modo preguntar y mixto efectivo + fiado CP-29/RF-71", func(t *testing.T) {
		a := nuevaAPICobro(t, conAPIImpresion("preguntar", "no_imprimir"))
		cliID := a.crearCliente("Elena", 2_000_000, 0)
		a.sembrarProducto("Yerba", 730_000, "7791000000002")
		a.escanear("7791000000002")
		a.asignarCliente(cliID)

		s, b := a.post("/api/caja/ticket/cobrar", `{
			"pagos":[
				{"medio":"EFECTIVO","monto_centavos":500000,"efectivo_recibido_centavos":1000000},
				{"medio":"FIADO","monto_centavos":230000}
			],
			"imprimir": true
		}`)
		if s != http.StatusOK {
			t.Fatalf("mixto = %d %s", s, b)
		}
		var resp struct {
			Pagos                    []map[string]any `json:"pagos"`
			VueltoCentavos           int64            `json:"vuelto_centavos"`
			EfectivoRecibidoCentavos int64            `json:"efectivo_recibido_centavos"`
			Imprimir                 bool             `json:"imprimir"`
		}
		if err := json.Unmarshal(b, &resp); err != nil {
			t.Fatal(err)
		}
		if len(resp.Pagos) != 2 || resp.VueltoCentavos != 500_000 || resp.EfectivoRecibidoCentavos != 1_000_000 || !resp.Imprimir {
			t.Fatalf("mixto = %+v", resp)
		}
	})
}

// CP-34, RN-21, RNF-04 @PC-1: autorización de fiado sobre límite por HTTP y sin filtrado de PIN.
func TestHTTPCobrar_CP34_PINYSinSecretosEnLogsYRespuesta(t *testing.T) {
	a := nuevaAPICobro(t)
	cliID := a.crearCliente("Pablo", 2_000_000, 1_500_000)
	a.sembrarProducto("Fiambre", 600_000, "7792000000001")
	a.escanear("7792000000001")
	a.asignarCliente(cliID)

	// Sin PIN -> 409 pin_requerido.
	if s, b := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"FIADO","monto_centavos":600000}]}`); s != http.StatusConflict || a.codigoErr(b) != "pin_requerido" {
		t.Fatalf("sin PIN = %d %s; quiero 409 pin_requerido", s, b)
	}

	// Formato inválido -> 400 pin_formato.
	if s, b := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"FIADO","monto_centavos":600000}],"pin":"12"}`); s != http.StatusBadRequest || a.codigoErr(b) != "pin_formato" {
		t.Fatalf("PIN formato = %d %s; quiero 400 pin_formato", s, b)
	}

	// PIN incorrecto -> 403 pin_incorrecto.
	sMalo, bMalo := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"FIADO","monto_centavos":600000}],"pin":"9999"}`)
	if sMalo != http.StatusForbidden || a.codigoErr(bMalo) != "pin_incorrecto" {
		t.Fatalf("PIN malo = %d %s; quiero 403 pin_incorrecto", sMalo, bMalo)
	}
	if strings.Contains(string(bMalo), "9999") {
		t.Fatalf("respuesta expone PIN: %s", bMalo)
	}

	// PIN válido -> 200 con autorizado_por, y ni logs ni respuesta contienen secretos.
	sOK, bOK := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"FIADO","monto_centavos":600000}],"pin":"`+pinHTTPPrueba+`"}`)
	if sOK != http.StatusOK {
		t.Fatalf("PIN válido = %d %s", sOK, bOK)
	}
	var resp struct {
		Pagos []struct {
			AutorizadoPor *int64 `json:"autorizado_por"`
		} `json:"pagos"`
	}
	if err := json.Unmarshal(bOK, &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Pagos) != 1 || resp.Pagos[0].AutorizadoPor == nil || *resp.Pagos[0].AutorizadoPor <= 0 {
		t.Fatalf("autorizado_por = %+v", resp.Pagos)
	}
	for _, aguja := range []string{pinHTTPPrueba, "9999"} {
		if strings.Contains(a.logBuf.String(), aguja) || strings.Contains(string(bOK), aguja) {
			t.Fatalf("secreto %q filtrado en log HTTP o respuesta", aguja)
		}
	}
}

// Validaciones de entrada (400) y reglas de negocio (409) en POST /api/caja/ticket/cobrar.
func TestHTTPCobrar_ErroresDeValidacionYNegocio(t *testing.T) {
	t.Run("400 datos_invalidos por JSON inválido, campo extra y tramos mal formados", func(t *testing.T) {
		a := nuevaAPICobro(t)
		a.sembrarProducto("Pan", 120_000, "7793000000001")
		a.escanear("7793000000001")

		for _, cuerpo := range []string{
			`{malformed`,
			`{"pagos":[{"medio":"EFECTIVO","monto_centavos":120000,"efectivo_recibido_centavos":120000}],"extra":1}`,
			`{"pagos":[]}`,
			`{"pagos":[{"medio":"EFECTIVO","monto_centavos":100000,"efectivo_recibido_centavos":100000}]}`,
			`{"pagos":[{"medio":"EFECTIVO","monto_centavos":120000,"efectivo_recibido_centavos":100000}]}`,
		} {
			if s, b := a.post("/api/caja/ticket/cobrar", cuerpo); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
				t.Fatalf("cuerpo %s = %d %s; quiero 400 datos_invalidos", cuerpo, s, b)
			}
		}
	})

	t.Run("409 sin_turno y ticket_vacio", func(t *testing.T) {
		aSinTurno := nuevaAPICobro(t, conAPISinTurno())
		if s, b := aSinTurno.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"EFECTIVO","monto_centavos":1000,"efectivo_recibido_centavos":1000}]}`); s != http.StatusConflict || aSinTurno.codigoErr(b) != "sin_turno" {
			t.Fatalf("sin turno = %d %s; quiero 409 sin_turno", s, b)
		}

		a := nuevaAPICobro(t)
		if s, b := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"EFECTIVO","monto_centavos":1000,"efectivo_recibido_centavos":1000}]}`); s != http.StatusConflict || a.codigoErr(b) != "ticket_vacio" {
			t.Fatalf("ticket vacío = %d %s; quiero 409 ticket_vacio", s, b)
		}
	})

	t.Run("409 cliente_requerido, cliente_inactivo, no_disponible y falta_dueno", func(t *testing.T) {
		// cliente_requerido
		a := nuevaAPICobro(t)
		a.sembrarProducto("Azúcar", 200_000, "7793000000002")
		a.escanear("7793000000002")
		if s, b := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"FIADO","monto_centavos":200000}]}`); s != http.StatusConflict || a.codigoErr(b) != "cliente_requerido" {
			t.Fatalf("sin cliente = %d %s; quiero 409 cliente_requerido", s, b)
		}

		// cliente_inactivo
		cliID := a.crearCliente("Baja", 500_000, 0)
		a.asignarCliente(cliID)
		if err := a.cont.DarDeBajaCliente(sesion.ConDispositivo(t.Context(), cajaPC), cliID); err != nil {
			t.Fatal(err)
		}
		if s, b := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"FIADO","monto_centavos":200000}]}`); s != http.StatusConflict || a.codigoErr(b) != "cliente_inactivo" {
			t.Fatalf("cliente inactivo = %d %s; quiero 409 cliente_inactivo", s, b)
		}

		// falta_dueno (sin PIN configurado tras abrir turno)
		aSinPIN := nuevaAPICobro(t)
		cliSP := aSinPIN.crearCliente("Tope", 100_000, 100_000)
		aSinPIN.sembrarProducto("Arroz", 50_000, "7793000000003")
		aSinPIN.escanear("7793000000003")
		aSinPIN.asignarCliente(cliSP)
		if _, err := aSinPIN.base.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = NULL WHERE rol = 'DUENO'"); err != nil {
			t.Fatal(err)
		}
		if s, b := aSinPIN.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"FIADO","monto_centavos":50000}],"pin":"`+pinHTTPPrueba+`"}`); s != http.StatusConflict || aSinPIN.codigoErr(b) != "falta_dueno" {
			t.Fatalf("sin PIN dueño = %d %s; quiero 409 falta_dueno", s, b)
		}

		// no_disponible (fiado_enabled=false)
		aSinFiado := nuevaAPICobro(t, conAPIFiado(false))
		ahora := db.Fecha(fechaRef)
		rCli, err := aSinFiado.base.Escritor().ExecContext(t.Context(), `
			INSERT INTO cliente (nombre, limite_centavos, activo, created_at, updated_at)
			VALUES ('Viejo', 500000, 1, ?, ?)`, ahora, ahora)
		if err != nil {
			t.Fatal(err)
		}
		cid, _ := rCli.LastInsertId()
		aSinFiado.sembrarProducto("Sal", 50_000, "7793000000004")
		aSinFiado.escanear("7793000000004")
		if _, err := aSinFiado.base.Escritor().ExecContext(t.Context(),
			"UPDATE venta SET cliente_id = ? WHERE estado = 'EnCurso'", cid); err != nil {
			t.Fatal(err)
		}
		if s, b := aSinFiado.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"FIADO","monto_centavos":50000}]}`); s != http.StatusConflict || aSinFiado.codigoErr(b) != "no_disponible" {
			t.Fatalf("fiado apagado = %d %s; quiero 409 no_disponible", s, b)
		}
	})
}

// HU-17, RN-17, RN-21 @PC-1: POST /api/caja/ticket/cancelar con motivo o vacío.
func TestHTTPCancelar_F11_HU17(t *testing.T) {
	aSinTurno := nuevaAPICobro(t, conAPISinTurno())
	if s, b := aSinTurno.post("/api/caja/ticket/cancelar", `{"motivo":"prueba"}`); s != http.StatusConflict || aSinTurno.codigoErr(b) != "sin_turno" {
		t.Fatalf("cancelar sin turno = %d %s; quiero 409 sin_turno", s, b)
	}

	a := nuevaAPICobro(t)
	if s, b := a.post("/api/caja/ticket/cancelar", `{"motivo":"prueba"}`); s != http.StatusConflict || a.codigoErr(b) != "ticket_vacio" {
		t.Fatalf("cancelar sin ticket = %d %s; quiero 409 ticket_vacio", s, b)
	}

	a.sembrarProducto("Fideos", 150_000, "7794000000001")
	a.escanear("7794000000001")

	for _, malo := range []string{`{malformed`, `{"motivo":"x","extra":1}`, `{}`, `{"motivo":"   "}`} {
		if s, b := a.post("/api/caja/ticket/cancelar", malo); s != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
			t.Fatalf("cancelar %s = %d %s; quiero 400 datos_invalidos", malo, s, b)
		}
	}

	s, b := a.post("/api/caja/ticket/cancelar", `{"motivo":"Cliente desistió"}`)
	if s != http.StatusOK {
		t.Fatalf("cancelar = %d %s", s, b)
	}
	var resp struct {
		Venta     any `json:"venta"`
		Cancelada *struct {
			Estado            string  `json:"estado"`
			MotivoCancelacion *string `json:"motivo_cancelacion"`
		} `json:"cancelada"`
	}
	if err := json.Unmarshal(b, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Venta != nil || resp.Cancelada == nil || resp.Cancelada.Estado != string(posdominio.VentaCancelada) ||
		resp.Cancelada.MotivoCancelacion == nil || *resp.Cancelada.MotivoCancelacion != "Cliente desistió" {
		t.Fatalf("respuesta cancelar = %+v", resp)
	}

	// Ticket vaciado tras Supr se cancela con {} sin motivo.
	a.escanear("7794000000001")
	_, bGet := a.get("/api/caja/ticket")
	var tkt struct {
		Venta struct {
			Items []struct {
				ID int64 `json:"id"`
			} `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(bGet, &tkt); err != nil {
		t.Fatal(err)
	}
	if len(tkt.Venta.Items) != 1 {
		t.Fatalf("items = %+v", tkt.Venta.Items)
	}
	if sSupr, bSupr := a.post("/api/caja/ticket/items/"+strconvI(tkt.Venta.Items[0].ID)+"/supr", ""); sSupr != http.StatusOK {
		t.Fatalf("supr = %d %s", sSupr, bSupr)
	}
	if sVacia, bVacia := a.post("/api/caja/ticket/cancelar", `{}`); sVacia != http.StatusOK {
		t.Fatalf("cancelar vacía = %d %s", sVacia, bVacia)
	}
}

func strconvI(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

type cobroManualAPI struct {
	svcPOS *posservicio.Servicio
	*cobroAPI
	pagos *pagosservicio.Servicio
}

func nuevaAPICobroManual(t *testing.T, term pagosdominio.TerminalTarjeta) *cobroManualAPI {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })

	a := &cobroAPI{t: t, base: b}
	logger, err := registro.Nuevo(&a.logBuf, "json", slog.LevelDebug)
	if err != nil {
		t.Fatal(err)
	}
	r := reloj.NuevoFalso(fechaRef)
	acciones := append(append(append(append(
		catservicio.Acciones(), contservicio.Acciones()...),
		posservicio.Acciones()...), usuarios.Acciones()...),
		pagosservicio.Acciones()...)
	aud := auditoria.NuevoServicio(r, b, acciones...)
	hash := usuarios.NuevoHasheador(cifrado.ClaveAleatoria(), cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1})
	usu := usuarios.NuevoServicio(b, r, hash, aud)
	if _, _, err := usu.AsegurarDueno(t.Context()); err != nil {
		t.Fatal(err)
	}
	if err := usu.FijarPINDueno(t.Context(), registro.Secreto(pinHTTPPrueba), cajaPC.ID); err != nil {
		t.Fatal(err)
	}

	a.cat = catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, aud)
	a.cont, err = contservicio.Nuevo(b, contsqlite.NuevoRepositorio(b), contsqlite.NuevoVentas(), r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	ctx := sesion.ConDispositivo(t.Context(), cajaPC)
	if _, err := a.cont.AbrirTurno(ctx, 2_000_000); err != nil {
		t.Fatal(err)
	}

	pagosSvc := pagosservicio.Nuevo(b, pagossqlite.NuevoRepositorio(b), pagosusuarios.Nuevo(usu), r, aud).ConTerminal(term)
	if _, err := pagosSvc.CrearCuit(ctx, pagosdominio.DatosCuitMonotributo{
		CUIT:        "20123456786",
		RazonSocial: "Almacén Don José",
	}, registro.Secreto(pinHTTPPrueba)); err != nil {
		t.Fatal(err)
	}

	ob := outbox.Nuevo(b, r, logger)
	contAdapt := poscont.Nuevo(a.cont)
	posSvc := posservicio.NuevoCompleto(
		b, possqlite.NuevoRepositorio(b), contAdapt, poscat.Nuevo(a.cat),
		contAdapt, contAdapt, posusuarios.Nuevo(usu), ob, r, aud,
		true, true, "preguntar", "no_imprimir",
	).ConPagos(pospagos.Nuevo(pagosSvc))

	mux := servidor.NuevoMux("v-prueba", poshttp.Rutas(posSvc, logger))
	a.h = servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificador{}, mux, logger), logger)
	return &cobroManualAPI{cobroAPI: a, pagos: pagosSvc, svcPOS: posSvc}
}

func (m *cobroManualAPI) crearCuenta(nombre string, trans, qr, tarjeta bool) int64 {
	m.t.Helper()
	ctx := sesion.ConDispositivo(m.t.Context(), cajaPC)
	c, err := m.pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{
		CUIT:                "20123456786",
		Tipo:                pagosdominio.TipoCuentaManual,
		Nombre:              nombre,
		AdmiteTransferencia: trans,
		AdmiteQR:            qr,
		AdmiteTarjeta:       tarjeta,
	}, registro.Secreto(pinHTTPPrueba))
	if err != nil {
		m.t.Fatalf("CrearCuenta(%s): %v", nombre, err)
	}
	return c.ID
}

// RF-06, RF-46, RF-77, RN-04, RN-21, CP-39, HU-16 @PC-1: HTTP cobro manual y mixto.
func TestCobroManual_MixtoOutboxYOffline(t *testing.T) {
	a := nuevaAPICobroManual(t, pagosmanual.NuevaTerminal())
	cuentaMP := a.crearCuenta("MP Mostrador", true, true, false)

	a.sembrarProducto("Compra almacén", 2_000_000, "7795100000011")
	a.escanear("7795100000011")

	cuerpo := `{"pagos":[{"medio":"EFECTIVO","monto_centavos":700000,"efectivo_recibido_centavos":1000000},{"medio":"QR","monto_centavos":1300000,"cuenta_cobro_id":` + strconvI(cuentaMP) + `}]}`
	s, b := a.post("/api/caja/ticket/cobrar", cuerpo)
	if s != http.StatusOK {
		t.Fatalf("cobrar mixto 1+3 = %d %s", s, b)
	}
	if reCampoDecimal.Match(b) || strings.Contains(string(b), "token_cifrado") {
		t.Fatalf("respuesta con decimales o token_cifrado: %s", b)
	}
	var resp struct {
		RecargoTarjetaCentavos int64 `json:"recargo_tarjeta_centavos"`
		VueltoCentavos         int64 `json:"vuelto_centavos"`
		Pagos                  []struct {
			Medio         string `json:"medio"`
			MontoCentavos int64  `json:"monto_centavos"`
			CuentaCobroID *int64 `json:"cuenta_cobro_id"`
			CreatedAt     string `json:"created_at"`
		} `json:"pagos"`
	}
	if err := json.Unmarshal(b, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.RecargoTarjetaCentavos != 0 || resp.VueltoCentavos != 300_000 || len(resp.Pagos) != 2 {
		t.Fatalf("resp = %+v", resp)
	}
	if resp.Pagos[1].CuentaCobroID == nil || *resp.Pagos[1].CuentaCobroID != cuentaMP || !reUTCISO.MatchString(resp.Pagos[1].CreatedAt) {
		t.Fatalf("pago QR = %+v", resp.Pagos[1])
	}
}

// RF-53, RN-04, RN-12, RNF-13 @PC-1: HTTP tarjeta con recargo, 409 cupón repetido y rechazo de terminal.
func TestTarjetaManual_CuponUnicoYRollback(t *testing.T) {
	tf := pagosfalso.NuevaTerminal()
	a := nuevaAPICobroManual(t, tf)
	cuentaTarj := a.crearCuenta("Posnet Caja", false, false, true)

	a.sembrarProducto("Horma queso", 1_000_000, "7795200000011")
	a.escanear("7795200000011")

	cuerpo := `{"pagos":[{"medio":"TARJETA","monto_centavos":1000000,"cuenta_cobro_id":` + strconvI(cuentaTarj) + `,"marca_tarjeta":"Visa","ultimos4":"1234","cuotas":3,"recargo_pb":1000,"lote":"001","cupon":"0042"}]}`

	// 1. Timeout en TerminalFalsa -> 409 no_disponible sin tocar el ticket.
	tf.FallarCon(pagosdominio.ErrTerminalNoDisponible)
	if s, b := a.post("/api/caja/ticket/cobrar", cuerpo); s != http.StatusConflict || a.codigoErr(b) != "no_disponible" {
		t.Fatalf("timeout terminal = %d %s; quiero 409 no_disponible", s, b)
	}

	// 2. Aprueba -> 200 con recargo_tarjeta_centavos = 100000 y total = 1100000.
	tf.ApruebaSiempre()
	s, b := a.post("/api/caja/ticket/cobrar", cuerpo)
	if s != http.StatusOK {
		t.Fatalf("cobrar tarjeta = %d %s", s, b)
	}
	var resp struct {
		Venta struct {
			ID                 int64 `json:"id"`
			TotalFinalCentavos int64 `json:"total_final_centavos"`
		} `json:"venta"`
		RecargoTarjetaCentavos int64 `json:"recargo_tarjeta_centavos"`
	}
	if err := json.Unmarshal(b, &resp); err != nil {
		t.Fatal(err)
	}
	if resp.RecargoTarjetaCentavos != 100_000 || resp.Venta.TotalFinalCentavos != 1_100_000 {
		t.Fatalf("resp = %+v; quiero recargo=100000 total=1100000", resp)
	}

	// 3. Mismo (cuenta, lote, cupón) en un nuevo ticket -> 409 cupon_repetido y ticket intacto en GET /api/caja/ticket.
	a.escanear("7795200000011")
	if sDup, bDup := a.post("/api/caja/ticket/cobrar", cuerpo); sDup != http.StatusConflict || a.codigoErr(bDup) != "cupon_repetido" {
		t.Fatalf("cupón duplicado = %d %s; quiero 409 cupon_repetido", sDup, bDup)
	} else {
		var dup struct {
			Error struct {
				Mensaje string `json:"mensaje"`
				Venta   int64  `json:"venta_numero_ticket"`
			} `json:"error"`
		}
		if err := json.Unmarshal(bDup, &dup); err != nil || dup.Error.Venta != 1 || dup.Error.Mensaje != "Ese cupón ya se usó en la venta 1." {
			t.Errorf("cupón duplicado = %s", bDup)
		}
	}

	_, bTicket := a.get("/api/caja/ticket")
	var tkt struct {
		Venta struct {
			TotalFinalCentavos int64 `json:"total_final_centavos"`
			AjustesCentavos    int64 `json:"ajustes_centavos"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(bTicket, &tkt); err != nil {
		t.Fatal(err)
	}
	if tkt.Venta.TotalFinalCentavos != 1_000_000 || tkt.Venta.AjustesCentavos != 0 {
		t.Fatalf("ticket tras rollback de cupón duplicado = %+v; quiero total=1000000 ajustes=0", tkt.Venta)
	}

	// 4. Con la tabla del Dueño cargada manda la tabla: un recargo viejo se rechaza y sin mandarlo se aplica.
	a.svcPOS.FijarRecargosCuotas(posdominio.TablaRecargos{{Cuotas: 1}, {Cuotas: 3, RecargoPB: 1200}})
	if s, b := a.post("/api/caja/ticket/cobrar", cuerpo); s != http.StatusConflict || a.codigoErr(b) != "recargo_distinto" {
		t.Fatalf("recargo viejo = %d %s; quiero 409 recargo_distinto", s, b)
	}
	if s, b := a.get("/api/caja/recargos-cuotas"); s != http.StatusOK || !strings.Contains(string(b), `{"configurado":true,"cuotas":[{"cuotas":1,"recargo_pb":0},{"cuotas":3,"recargo_pb":1200}]}`) {
		t.Fatalf("recargos = %d %s", s, b)
	}
	sinRecargo := strings.NewReplacer(`"recargo_pb":1000,`, "", `"0042"`, `"0043"`).Replace(cuerpo)
	s, b = a.post("/api/caja/ticket/cobrar", sinRecargo)
	if s != http.StatusOK || !strings.Contains(string(b), `"recargo_tarjeta_centavos":120000`) {
		t.Fatalf("cobro con la tabla = %d %s", s, b)
	}
}

// RN-22 (auditoría 2026-12-26, N-31): `venta_id` del pedido llega al servicio. Si no es el ticket abierto, 409 y no se
// cobra nada; con el id del ticket abierto, o sin el dato, cobra.
func TestHTTPCobrar_PedidoDeOtraVenta_N31(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Aceite", 495_000, "7791111111111")
	a.escanear("7791111111111")
	pagos := `"pagos":[{"medio":"EFECTIVO","monto_centavos":495000,"efectivo_recibido_centavos":500000}],"imprimir":false`
	s, b := a.post("/api/caja/ticket/cobrar", `{"venta_id":999999,`+pagos+`}`)
	if s != http.StatusConflict || a.codigoErr(b) != "ticket_modificado" {
		t.Fatalf("pedido de otra venta = %d %s; quiero 409 ticket_modificado", s, b)
	}
	s, b = a.get("/api/caja/ticket")
	var tk struct {
		Venta *struct {
			ID     int64  `json:"id"`
			Estado string `json:"estado"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(b, &tk); s != http.StatusOK || err != nil || tk.Venta == nil || tk.Venta.Estado != "EnCurso" {
		t.Fatalf("ticket después del rechazo = %d %s (%v); quiero el mismo, sin cobrar", s, b, err)
	}
	if s, b := a.post("/api/caja/ticket/cobrar", `{"venta_id":`+strconv.FormatInt(tk.Venta.ID, 10)+`,`+pagos+`}`); s != http.StatusOK {
		t.Fatalf("con el id del ticket abierto = %d %s; quiero 200", s, b)
	}
}
