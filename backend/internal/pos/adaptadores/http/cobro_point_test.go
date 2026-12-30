// RF-53, RF-06, RF-07, RN-03, RN-08, RN-12, RN-14, RN-21, RNF-04, RNF-12,
// RNF-13 @PC-2: API HTTP del cobro con Mercado Pago Point. T-PC2-06, tanda 2.
//
//	POST /api/caja/ticket/cobro-point {"cuenta_cobro_id","monto_centavos","cuotas","recargo_pb","imprimir"?} -> 200 {"cobro"}
//	GET  /api/caja/ticket/cobro-qr -> 200 {"cobro": CobroQR | null, ...} (incluye medio="POINT" tras F5)
//	POST /api/caja/ticket/cobro-qr/{verificar|cancelar|manual} -> 200 {"cobro"} sobre intentos POINT
//	Errores: 400 datos_invalidos, 401 sin_sesion, 403 origin ajeno, 409 terminal_ocupada/cobro_en_curso/mp_responde.
package http_test

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catdominio "pos/backend/internal/catalogo/dominio"
	catservicio "pos/backend/internal/catalogo/servicio"
	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contservicio "pos/backend/internal/contabilidad/servicio"
	pagosfalso "pos/backend/internal/pagos/adaptadores/falso"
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
	"pos/backend/internal/pos/dominio"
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

type vistaCobroPoint struct {
	Cobro *struct {
		VentaID       int64  `json:"venta_id"`
		Numero        int    `json:"numero"`
		Estado        string `json:"estado"`
		Medio         string `json:"medio"`
		CuentaCobroID int64  `json:"cuenta_cobro_id"`
		MontoCentavos int64  `json:"monto_centavos"`
		SinConexion   bool   `json:"sin_conexion"`
		Mensaje       string `json:"mensaje"`
	} `json:"cobro"`
}

func TestAPICobroPoint_RF53_RN14(t *testing.T) {
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	ctx := sesion.ConDispositivo(t.Context(), cajaPC)
	r := reloj.NuevoFalso(fechaRef)
	acciones := append(append(append(append(catservicio.Acciones(), contservicio.Acciones()...), posservicio.Acciones()...),
		pagosservicio.Acciones()...), usuarios.Acciones()...)
	aud := auditoria.NuevoServicio(r, b, acciones...)
	usu := usuarios.NuevoServicio(b, r, usuarios.NuevoHasheador(cifrado.ClaveAleatoria(),
		cifrado.ParametrosArgon2{MemoriaKiB: 64, Pasadas: 1, Hilos: 1}), aud)
	if _, _, err := usu.AsegurarDueno(ctx); err != nil {
		t.Fatal(err)
	}
	pin := registro.Secreto(pinHTTPPrueba)
	if err := usu.FijarPINDueno(ctx, pin, cajaPC.ID); err != nil {
		t.Fatal(err)
	}
	cat := catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, aud)
	cont, err := contservicio.Nuevo(b, contsqlite.NuevoRepositorio(b), contsqlite.NuevoVentas(), r, aud, flags.MasUsados{Cantidad: 16, Dias: 7})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cont.AbrirTurno(ctx, 0); err != nil {
		t.Fatal(err)
	}

	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	tp := pagosfalso.NuevaTerminalPoint(r)
	pagos := pagosservicio.Nuevo(b, pagossqlite.NuevoRepositorio(b).ConCifrador(cif), pagosusuarios.Nuevo(usu), r, aud).
		ConMercadoPago(pagosfalso.NuevaCuentasMP()).
		ConOrdenesMP(pagosfalso.NuevasOrdenesMP(r)).
		ConPoint(tp)
	if _, err := pagos.CrearCuit(ctx, pagosdominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Almacén"}, pin); err != nil {
		t.Fatal(err)
	}
	cuenta, err := pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{
		CUIT:          "20123456786",
		Tipo:          pagosdominio.TipoCuentaManual,
		Nombre:        "MP Point",
		AdmiteQR:      true,
		AdmiteTarjeta: true,
	}, pin)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pagos.ConectarMP(ctx, cuenta.ID, "TEST-point-http-1", pin); err != nil {
		t.Fatal(err)
	}
	if _, err := pagos.GuardarTerminalMP(ctx, cuenta.ID, "TERM-1", pin); err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.DiscardHandler)
	adapt := poscont.Nuevo(cont)
	ws := &grabadorWS{}
	svc := posservicio.NuevoCompleto(b, possqlite.NuevoRepositorio(b), adapt, poscat.Nuevo(cat), adapt, adapt,
		posusuarios.Nuevo(usu), outbox.Nuevo(b, r, logger), r, aud, true, true, "preguntar", "no_imprimir").
		ConPagos(pospagos.Nuevo(pagos)).
		ConCobroQR(pospagos.Nuevo(pagos), func() posservicio.ConfigQR {
			return posservicio.ConfigQR{Integrado: true, Point: true, Vencimiento: 15 * time.Minute}
		}, ws)
	a := &cobroAPI{t: t, base: b, h: servidor.ProtegerOrigen(hostPropio,
		sesion.Exigir(verificador{}, servidor.NuevoMux("v", poshttp.Rutas(svc, logger)), logger), logger)}

	var rubroCat int64
	if err := b.Lector().QueryRowContext(ctx, "SELECT id FROM categoria WHERE nombre = 'General' LIMIT 1").Scan(&rubroCat); err != nil {
		t.Fatal(err)
	}
	precio := dinero.Centavos(1_000_000)
	p, err := cat.CrearProducto(ctx, catdominio.DatosProducto{
		Nombre: "Queso", CategoriaID: rubroCat, Tipo: catdominio.TipoNormal, PrecioVentaCentavos: &precio,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cat.AgregarCodigo(ctx, p.ID, "7793333333333", catdominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		t.Fatal(err)
	}
	escanear := func() {
		t.Helper()
		if _, err := svc.EscanearCodigo(ctx, posservicio.EscanearPedido{
			Codigo: "7793333333333", Origen: dominio.OrigenLector, Multiplicador: 1,
		}); err != nil {
			t.Fatal(err)
		}
	}

	contar := func(q string, args ...any) int {
		t.Helper()
		var n int
		if err := b.Lector().QueryRowContext(t.Context(), q, args...).Scan(&n); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
		return n
	}

	const rutaPoint = "/api/caja/ticket/cobro-point"
	const rutaQR = "/api/caja/ticket/cobro-qr"
	dec := func(resp []byte) vistaCobroPoint {
		t.Helper()
		if reCampoDecimal.Match(resp) {
			t.Fatalf("importe con decimales en JSON: %s", resp)
		}
		var v vistaCobroPoint
		if err := json.Unmarshal(resp, &v); err != nil {
			t.Fatalf("JSON inválido %s: %v", resp, err)
		}
		return v
	}

	cuerpo := fmt.Sprintf(`{"cuenta_cobro_id":%d,"monto_centavos":1000000,"cuotas":3,"recargo_pb":1500,"imprimir":false}`, cuenta.ID)

	// Seguridad y validación de entrada.
	if s, _ := a.hacer("POST", rutaPoint, &cuerpo, nil, false); s != http.StatusUnauthorized {
		t.Fatalf("sin sesión = %d; quiero 401", s)
	}
	if s, _ := a.hacer("POST", rutaPoint, &cuerpo, map[string]string{"Origin": "http://ajeno.example"}, true); s != http.StatusForbidden {
		t.Fatalf("Origin ajeno = %d; quiero 403", s)
	}
	if s, _ := a.post(rutaPoint, `{"cuenta_cobro_id":0,"monto_centavos":1000000}`); s != http.StatusBadRequest {
		t.Fatalf("cuenta 0 = %d; quiero 400", s)
	}

	escanear()

	// 409 terminal_ocupada.
	tp.FallarCon(pagosdominio.ErrTerminalOcupada)
	if s, resp := a.post(rutaPoint, cuerpo); s != http.StatusConflict || a.codigoErr(resp) != "terminal_ocupada" {
		t.Fatalf("409 terminal ocupada = %d %s", s, resp)
	}
	tp.ApruebaSiempre()

	// Iniciar Point -> GET cobro-qr devuelve POINT activo (F5) -> cancelar -> nuevo intento -> verificar aprueba.
	s, resp := a.post(rutaPoint, cuerpo)
	if s != http.StatusOK {
		t.Fatalf("POST cobro-point = %d %s", s, resp)
	}
	v := dec(resp)
	if v.Cobro == nil || v.Cobro.Medio != "POINT" || v.Cobro.Estado != "EsperandoPago" || v.Cobro.MontoCentavos != 1_150_000 {
		t.Fatalf("inicio = %s", resp)
	}

	// Recuperación tras F5 con GET /api/caja/ticket/cobro-qr.
	s, resp = a.get(rutaQR)
	if s != http.StatusOK {
		t.Fatalf("GET cobro-qr = %d %s", s, resp)
	}
	if g := dec(resp); g.Cobro == nil || g.Cobro.Medio != "POINT" || g.Cobro.Estado != "EsperandoPago" || g.Cobro.MontoCentavos != 1_150_000 {
		t.Fatalf("GET tras F5 = %s", resp)
	}

	// Ticket bloqueado mientras espera.
	if s, resp := a.post("/api/caja/ticket/escanear", `{"codigo":"7793333333333","origen":"lector","multiplicador":1}`); s != http.StatusConflict || a.codigoErr(resp) != "cobro_en_curso" {
		t.Fatalf("escanear en cobro Point = %d %s", s, resp)
	}

	// Cancelar por /cobro-qr/cancelar sin dejar AJUSTE huérfano.
	if s, resp := a.post(rutaQR+"/cancelar", `{}`); s != http.StatusOK || dec(resp).Cobro.Estado != "Cancelado" {
		t.Fatalf("cancelar = %d %s", s, resp)
	}
	if n := contar("SELECT count(*) FROM item_venta WHERE tipo = 'AJUSTE'"); n != 0 {
		t.Fatalf("quedó AJUSTE huérfano tras cancelar: %d", n)
	}

	// Intento siguiente (tras rechazo 409 #1 y cancelado #2): aprueba tras 10 s y verificar confirma con AJUSTE + PAGO único.
	if s, resp := a.post(rutaPoint, cuerpo); s != http.StatusOK || dec(resp).Cobro.Numero != 3 {
		t.Fatalf("intento 3 = %d %s", s, resp)
	}
	r.Avanzar(10 * time.Second)
	if s, resp := a.post(rutaQR+"/verificar", `{}`); s != http.StatusOK || dec(resp).Cobro.Estado != "Aprobado" {
		t.Fatalf("verificar = %d %s", s, resp)
	}
	if s, resp := a.get(rutaQR); s != http.StatusOK || dec(resp).Cobro != nil {
		t.Fatalf("GET tras aprobar = %d %s; quiero cobro=null", s, resp)
	}
	if n := contar(`SELECT count(*) FROM pago WHERE medio = 'TARJETA' AND monto_centavos = 1150000
		AND id_externo LIKE 'mp:PAY%'`); n != 1 {
		t.Fatalf("pagos TARJETA Point = %d; quiero 1", n)
	}
	if n := contar("SELECT count(*) FROM item_venta WHERE tipo = 'AJUSTE' AND importe_centavos = 150000"); n != 1 {
		t.Fatalf("AJUSTE al confirmar = %d; quiero 1", n)
	}

	// CP-85 (T-NUE-131): pagado en otras cuotas. El aviso va en el GET y se cierra con /entendido.
	tp.PagarEnCuotas(1)
	escanear()
	if s, resp := a.post(rutaPoint, cuerpo); s != http.StatusOK {
		t.Fatalf("cobro en 3 cuotas = %d %s", s, resp)
	}
	r.Avanzar(10 * time.Second)
	if s, resp := a.post(rutaQR+"/verificar", `{}`); s != http.StatusOK || !strings.Contains(string(resp), `"cuotas":3,"cuotas_pagadas":1`) {
		t.Fatalf("verificar = %d %s; quiero cuotas 3 y pagadas 1", s, resp)
	}
	type avisoCuotas struct {
		IntentoID int64 `json:"intento_id"`
		VentaID   int64 `json:"venta_id"`
		Elegidas  int   `json:"cuotas_elegidas"`
		Pagadas   int   `json:"cuotas_pagadas"`
		Recargo   int64 `json:"recargo_centavos"`
		Mensaje   string
		Detalle   string
	}
	leerAvisos := func(resp []byte) (sinVenta []any, out []avisoCuotas) {
		t.Helper()
		var v struct {
			SinVenta []any         `json:"pagos_sin_venta"`
			Avisos   []avisoCuotas `json:"avisos_cuotas"`
		}
		if err := json.Unmarshal(resp, &v); err != nil || v.SinVenta == nil || v.Avisos == nil {
			t.Fatalf("respuesta = %s, %v; quiero los dos arreglos", resp, err)
		}
		return v.SinVenta, v.Avisos
	}
	_, resp = a.get(rutaQR)
	sinVenta, avisos := leerAvisos(resp)
	if len(sinVenta) != 0 || len(avisos) != 1 || avisos[0].VentaID == 0 || avisos[0].Elegidas != 3 || avisos[0].Pagadas != 1 ||
		avisos[0].Recargo != 150_000 || avisos[0].Mensaje == "" || avisos[0].Detalle != "Se cobró un recargo de $1.500." {
		t.Fatalf("GET = %s", resp)
	}
	if u := ws.ultimo("cobro_point_cuotas"); u["intento_id"] != float64(avisos[0].IntentoID) {
		t.Fatalf("/ws = %v", u)
	}
	// Los avisos de cuotas son de la PC: a un celular no van (T-AND1-02, S3).
	mux := http.NewServeMux()
	poshttp.Rutas(svc, slog.New(slog.DiscardHandler))(mux)
	celular := sesion.ConDispositivo(t.Context(), sesion.Dispositivo{ID: cajaPC.ID, Nombre: "Celu", Tipo: sesion.TipoPWA})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(celular, http.MethodGet, rutaQR, nil))
	if _, ajenos := leerAvisos(rec.Body.Bytes()); rec.Code != http.StatusOK || len(ajenos) != 0 {
		t.Fatalf("GET desde un celular = %d %s; quiero avisos_cuotas vacío", rec.Code, rec.Body)
	}
	s, resp = a.post(rutaQR+"/entendido", fmt.Sprintf(`{"intento_id":%d}`, avisos[0].IntentoID))
	if _, quedan := leerAvisos(resp); s != http.StatusOK || len(quedan) != 0 {
		t.Fatalf("entendido = %d %s", s, resp)
	}
	tp.PagarEnCuotas(3)

	// Nuevo ticket: falla red -> 3 verificar -> /cobro-qr/manual (RN-14) -> cobrar efectivo completo.
	escanear()
	if s, resp := a.post(rutaPoint, cuerpo); s != http.StatusOK {
		t.Fatalf("nuevo ticket cobro-point = %d %s", s, resp)
	}
	tp.FallarCon(pagosdominio.ErrMPSinConexion)
	for range 3 {
		s, resp := a.post(rutaQR+"/verificar", `{}`)
		if s != http.StatusOK {
			t.Fatalf("verificar en caída = %d %s", s, resp)
		}
	}
	if s, resp := a.get(rutaQR); s != http.StatusOK || !dec(resp).Cobro.SinConexion {
		t.Fatalf("esperaba SinConexion=true tras 3 fallos: %d %s", s, resp)
	}
	if s, resp := a.post(rutaQR+"/manual", `{}`); s != http.StatusOK || dec(resp).Cobro.Estado != "Timeout" {
		// T-PC2-07 (P5): sin orden cerrada queda Timeout con pasado_manual, para vincular un pago tardío.
		t.Fatalf("manual RN-14 = %d %s; quiero 200 Timeout", s, resp)
	}
	if n := contar("SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_POINT_MANUAL'"); n != 1 {
		t.Fatalf("auditorías COBRO_POINT_MANUAL = %d; quiero 1", n)
	}
	if s, resp := a.post("/api/caja/ticket/cobrar", `{"pagos":[{"medio":"EFECTIVO","monto_centavos":1000000,"efectivo_recibido_centavos":1000000}],"imprimir":false}`); s != http.StatusOK {
		t.Fatalf("cobro manual completo tras RN-14 = %d %s", s, resp)
	}
}
