// RF-08, RN-03, CP-05 @PC-2: API del cobro con QR. T-PC2-03, tanda 2.
//
//	GET  /api/caja/ticket/cobro-qr → 200 {"cobro": CobroQR | null, "pagos_sin_cobrar": [PagoQRSinCobrar]}
//	POST /api/caja/ticket/cobro-qr {"cuenta_cobro_id","monto_centavos","imprimir"?} → 200 {"cobro"}
//	POST /api/caja/ticket/cobro-qr/{verificar|cancelar|manual} → 200 {"cobro"}; conflictos 409
package http_test

import (
	"encoding/json"
	"fmt"
	"log/slog"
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
	"pos/backend/internal/shared/tiemporeal"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

func TestAPICobroQR_RF08_CP05(t *testing.T) {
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
	pagos := pagosservicio.Nuevo(b, pagossqlite.NuevoRepositorio(b).ConCifrador(cif), pagosusuarios.Nuevo(usu), r, aud).
		ConMercadoPago(pagosfalso.NuevaCuentasMP()).ConOrdenesMP(pagosfalso.NuevasOrdenesMP(r))
	if _, err := pagos.CrearCuit(ctx, pagosdominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Almacén"}, pin); err != nil {
		t.Fatal(err)
	}
	alias := "almacen.mp"
	cuenta, err := pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{CUIT: "20123456786", Tipo: pagosdominio.TipoCuentaManual,
		Nombre: "MP", Alias: &alias, AdmiteQR: true}, pin)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pagos.ConectarMP(ctx, cuenta.ID, "TEST-prueba", pin); err != nil {
		t.Fatal(err)
	}
	if _, err := pagos.ElegirCajaMP(ctx, cuenta.ID, "S1", "CAJA1", pin); err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.DiscardHandler)
	adapt := poscont.Nuevo(cont)
	svc := posservicio.NuevoCompleto(b, possqlite.NuevoRepositorio(b), adapt, poscat.Nuevo(cat), adapt, adapt,
		posusuarios.Nuevo(usu), outbox.Nuevo(b, r, logger), r, aud, true, true, "preguntar", "no_imprimir").
		ConPagos(pospagos.Nuevo(pagos)).
		ConCobroQR(pospagos.Nuevo(pagos), func() posservicio.ConfigQR {
			return posservicio.ConfigQR{Integrado: true, Vencimiento: time.Minute}
		}, tiemporeal.NuevoDifusor())
	a := &cobroAPI{t: t, base: b, h: servidor.ProtegerOrigen(hostPropio,
		sesion.Exigir(verificador{}, servidor.NuevoMux("v", poshttp.Rutas(svc, logger)), logger), logger)}

	var rubroCat int64
	if err := b.Lector().QueryRowContext(ctx, "SELECT id FROM categoria WHERE nombre = 'General' LIMIT 1").Scan(&rubroCat); err != nil {
		t.Fatal(err)
	}
	precio := dinero.Centavos(495_000)
	p, err := cat.CrearProducto(ctx, catdominio.DatosProducto{Nombre: "Aceite", CategoriaID: rubroCat,
		Tipo: catdominio.TipoNormal, PrecioVentaCentavos: &precio})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cat.AgregarCodigo(ctx, p.ID, "7791111111111", catdominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.EscanearCodigo(ctx, posservicio.EscanearPedido{Codigo: "7791111111111", Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
		t.Fatal(err)
	}

	const ruta = "/api/caja/ticket/cobro-qr"
	quiero := func(metodo, ruta, cuerpo string, codigo int, estado string) {
		t.Helper()
		var envio *string
		if cuerpo != "" {
			envio = &cuerpo
		}
		got, resp := a.hacer(metodo, ruta, envio, nil, true)
		var v struct {
			Cobro *struct {
				Estado string `json:"estado"`
			} `json:"cobro"`
		}
		_ = json.Unmarshal(resp, &v)
		leido := ""
		if v.Cobro != nil {
			leido = v.Cobro.Estado
		}
		if got != codigo || leido != estado {
			t.Fatalf("%s %s = %d %s; quiero %d %q", metodo, ruta, got, resp, codigo, estado)
		}
	}
	cuerpo := fmt.Sprintf(`{"cuenta_cobro_id":%d,"monto_centavos":495000,"imprimir":false}`, cuenta.ID)
	quiero("GET", ruta, "", 200, "")
	if _, resp := a.hacer("GET", ruta, nil, nil, true); !strings.Contains(string(resp), `"pagos_sin_cobrar":[]`) {
		t.Errorf("GET = %s", resp)
	}
	// N-39: un inicio de cobro demorado de otra venta no abre nada, en ninguno de los tres.
	for _, r := range []string{ruta, "/api/caja/ticket/cobro-transferencia", "/api/caja/ticket/cobro-point"} {
		otra := strings.TrimSuffix(cuerpo, "}") + `,"venta_id":999999}`
		if code, resp := a.hacer("POST", r, &otra, nil, true); code != 409 || !strings.Contains(string(resp), `"ticket_modificado"`) {
			t.Errorf("POST %s de otra venta = %d %s; quiero 409 ticket_modificado", r, code, resp)
		}
	}
	if _, resp := a.hacer("GET", ruta, nil, nil, true); !strings.Contains(string(resp), `"cobro":null`) {
		t.Fatalf("después del rechazo = %s; no se abrió nada", resp)
	}
	var ventaID int64
	if err := b.Lector().QueryRowContext(ctx, "SELECT max(id) FROM venta").Scan(&ventaID); err != nil {
		t.Fatal(err)
	}
	// M6: con otro total a la vista tampoco se abre nada, en ninguno de los tres.
	for _, r := range []string{ruta, "/api/caja/ticket/cobro-transferencia", "/api/caja/ticket/cobro-point"} {
		viejo := strings.TrimSuffix(cuerpo, "}") + fmt.Sprintf(`,"venta_id":%d,"total_centavos":300000}`, ventaID)
		if code, resp := a.hacer("POST", r, &viejo, nil, true); code != 409 || !strings.Contains(string(resp), `"ticket_modificado"`) {
			t.Errorf("POST %s con el total viejo = %d %s; quiero 409 ticket_modificado", r, code, resp)
		}
	}
	conVenta := strings.TrimSuffix(cuerpo, "}") + fmt.Sprintf(`,"venta_id":%d,"total_centavos":495000}`, ventaID)
	quiero("POST", ruta, conVenta, 200, "EsperandoPago")
	quiero("POST", ruta, conVenta, 200, "EsperandoPago") // repetido: el mismo cobro
	quiero("GET", ruta, "", 200, "EsperandoPago")
	quiero("POST", "/api/caja/ticket/escanear", `{"codigo":"7791111111111","origen":"lector","multiplicador":1}`, 409, "")
	quiero("POST", ruta+"/manual", "{}", 409, "")
	quiero("POST", ruta+"/cancelar", "{}", 200, "Cancelado")
	quiero("POST", ruta, cuerpo, 200, "EsperandoPago")
	r.Avanzar(10 * time.Second)
	quiero("POST", ruta+"/verificar", "{}", 200, "Aprobado")
	quiero("GET", ruta, "", 200, "")
	// H1, H7: el GET trae avisos pendientes y el último cobro fallido.
	if _, resp := a.hacer("GET", ruta, nil, nil, true); !strings.Contains(string(resp), `"pagos_sin_venta":[]`) ||
		!strings.Contains(string(resp), `"ultimo_fallido":null`) {
		t.Errorf("GET = %s", resp)
	}
	entendido := `{"intento_id":1}`
	if code, resp := a.hacer("POST", ruta+"/entendido", &entendido, nil, true); code != 200 ||
		!strings.Contains(string(resp), `"pagos_sin_venta":[]`) {
		t.Errorf("entendido = %d %s", code, resp)
	}
	if code, _ := a.hacer("POST", ruta, &cuerpo, nil, false); code != 401 {
		t.Errorf("sin sesión = %d", code)
	}
}

// RF-06, CP-05, CP-36 (T-PC2-07, tanda 2b): tras aprobar un QR parcial y sin cobro abierto, GET /ticket y
// GET /cobro-qr devuelven pagos_parciales, restante_centavos y cobro_abierto (como hermanos de "venta"/"cobro"),
// y POST /cobrar por el restante confirma. Sin parciales, esas claves no aparecen.
//
//	pagos_parciales: [{"medio","cuenta_cobro_id","monto_centavos","pasado_manual"?}]
//	restante_centavos: int, cobro_abierto: bool
func TestHTTP_TicketParcialSinIntento(t *testing.T) {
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
	pagos := pagosservicio.Nuevo(b, pagossqlite.NuevoRepositorio(b).ConCifrador(cif), pagosusuarios.Nuevo(usu), r, aud).
		ConMercadoPago(pagosfalso.NuevaCuentasMP()).ConOrdenesMP(pagosfalso.NuevasOrdenesMP(r))
	if _, err := pagos.CrearCuit(ctx, pagosdominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Almacén"}, pin); err != nil {
		t.Fatal(err)
	}
	alias := "almacen.mp"
	cuenta, err := pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{CUIT: "20123456786", Tipo: pagosdominio.TipoCuentaManual,
		Nombre: "MP", Alias: &alias, AdmiteQR: true}, pin)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pagos.ConectarMP(ctx, cuenta.ID, "TEST-prueba", pin); err != nil {
		t.Fatal(err)
	}
	if _, err := pagos.ElegirCajaMP(ctx, cuenta.ID, "S1", "CAJA1", pin); err != nil {
		t.Fatal(err)
	}

	logger := slog.New(slog.DiscardHandler)
	adapt := poscont.Nuevo(cont)
	svc := posservicio.NuevoCompleto(b, possqlite.NuevoRepositorio(b), adapt, poscat.Nuevo(cat), adapt, adapt,
		posusuarios.Nuevo(usu), outbox.Nuevo(b, r, logger), r, aud, true, true, "preguntar", "no_imprimir").
		ConPagos(pospagos.Nuevo(pagos)).
		ConCobroQR(pospagos.Nuevo(pagos), func() posservicio.ConfigQR {
			return posservicio.ConfigQR{Integrado: true, Vencimiento: time.Minute}
		}, tiemporeal.NuevoDifusor())
	a := &cobroAPI{t: t, base: b, h: servidor.ProtegerOrigen(hostPropio,
		sesion.Exigir(verificador{}, servidor.NuevoMux("v", poshttp.Rutas(svc, logger)), logger), logger)}

	var cat1 int64
	if err := b.Lector().QueryRowContext(ctx, "SELECT id FROM categoria WHERE nombre = 'General' LIMIT 1").Scan(&cat1); err != nil {
		t.Fatal(err)
	}
	precio := dinero.Centavos(495_000)
	p, err := cat.CrearProducto(ctx, catdominio.DatosProducto{Nombre: "Aceite", CategoriaID: cat1, Tipo: catdominio.TipoNormal, PrecioVentaCentavos: &precio})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cat.AgregarCodigo(ctx, p.ID, "7791111111111", catdominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		t.Fatal(err)
	}

	claves := func(ruta string) (map[string]json.RawMessage, string) {
		t.Helper()
		code, resp := a.hacer("GET", ruta, nil, nil, true)
		if code != 200 {
			t.Fatalf("GET %s = %d %s", ruta, code, resp)
		}
		m := map[string]json.RawMessage{}
		if err := json.Unmarshal(resp, &m); err != nil {
			t.Fatal(err)
		}
		return m, string(resp)
	}
	const rutaTicket, rutaCobro = "/api/caja/ticket", "/api/caja/ticket/cobro-qr"
	nuevas := []string{"pagos_parciales", "restante_centavos", "cobro_abierto"}

	// Sin parciales: ninguna clave nueva.
	if _, err := svc.EscanearCodigo(ctx, posservicio.EscanearPedido{Codigo: "7791111111111", Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
		t.Fatal(err)
	}
	for _, ruta := range []string{rutaTicket, rutaCobro} {
		m, crudo := claves(ruta)
		for _, k := range nuevas {
			if _, hay := m[k]; hay {
				t.Errorf("GET %s sin parciales trae %q: %s", ruta, k, crudo)
			}
		}
	}

	// QR parcial de $2.000 aprobado: la venta sigue EsperandoPago sin intento abierto.
	cuerpoQR := fmt.Sprintf(`{"cuenta_cobro_id":%d,"monto_centavos":200000,"imprimir":false}`, cuenta.ID)
	if code, resp := a.hacer("POST", rutaCobro, &cuerpoQR, map[string]string{"Origin": "http://" + hostPropio}, true); code != 200 {
		t.Fatalf("POST cobro-qr parcial = %d %s", code, resp)
	}
	r.Avanzar(10 * time.Second)
	verificar := "{}"
	if code, resp := a.hacer("POST", rutaCobro+"/verificar", &verificar, map[string]string{"Origin": "http://" + hostPropio}, true); code != 200 ||
		!strings.Contains(string(resp), `"estado":"Aprobado"`) {
		t.Fatalf("verificar = %d %s", code, resp)
	}

	type parcial struct {
		Medio         string `json:"medio"`
		CuentaCobroID int64  `json:"cuenta_cobro_id"`
		MontoCentavos int64  `json:"monto_centavos"`
		PasadoManual  bool   `json:"pasado_manual"`
	}
	type vista struct {
		Venta *struct {
			Estado             string `json:"estado"`
			TotalFinalCentavos int64  `json:"total_final_centavos"`
		} `json:"venta"`
		Cobro            json.RawMessage `json:"cobro"`
		PagosParciales   []parcial       `json:"pagos_parciales"`
		RestanteCentavos *int64          `json:"restante_centavos"`
		CobroAbierto     *bool           `json:"cobro_abierto"`
	}
	quiero := func(ruta string) vista {
		t.Helper()
		_, crudo := claves(ruta)
		var v vista
		if err := json.Unmarshal([]byte(crudo), &v); err != nil {
			t.Fatal(err)
		}
		if len(v.PagosParciales) != 1 || v.PagosParciales[0] != (parcial{Medio: "QR", CuentaCobroID: cuenta.ID, MontoCentavos: 200_000}) ||
			v.RestanteCentavos == nil || *v.RestanteCentavos != 295_000 || v.CobroAbierto == nil || *v.CobroAbierto {
			t.Fatalf("GET %s = %s; quiero 1 parcial QR de 200000, restante 295000 y cobro_abierto=false", ruta, crudo)
		}
		return v
	}
	vt := quiero(rutaTicket)
	if vt.Venta == nil || vt.Venta.Estado != "EsperandoPago" || vt.Venta.TotalFinalCentavos != 495_000 {
		t.Fatalf("venta = %+v; quiero EsperandoPago por 495000", vt.Venta)
	}
	vc := quiero(rutaCobro)
	if s := strings.TrimSpace(string(vc.Cobro)); s != "null" {
		t.Errorf("cobro = %s; quiero null (el último tramo está Aprobado)", s)
	}

	// Cobrar por el restante: cualquier otro monto se rechaza y no deja nada.
	for _, malo := range []string{"295001", "294999"} {
		cuerpo := `{"pagos":[{"medio":"EFECTIVO","monto_centavos":` + malo + `,"efectivo_recibido_centavos":300000}]}`
		if code, resp := a.hacer("POST", rutaTicket+"/cobrar", &cuerpo, map[string]string{"Origin": "http://" + hostPropio}, true); code < 400 {
			t.Fatalf("cobrar %s = %d %s; quiero un error", malo, code, resp)
		}
	}
	var n int
	if err := b.Lector().QueryRowContext(ctx, "SELECT count(*) FROM pago").Scan(&n); err != nil || n != 0 {
		t.Fatalf("pagos tras los rechazos = %d, %v; quiero 0", n, err)
	}
	cuerpo := `{"pagos":[{"medio":"EFECTIVO","monto_centavos":295000,"efectivo_recibido_centavos":300000}]}`
	code, resp := a.hacer("POST", rutaTicket+"/cobrar", &cuerpo, map[string]string{"Origin": "http://" + hostPropio}, true)
	if code != 200 || !strings.Contains(string(resp), `"estado":"Confirmada"`) || !strings.Contains(string(resp), `"vuelto_centavos":5000`) {
		t.Fatalf("cobrar el restante = %d %s", code, resp)
	}
	if err := b.Lector().QueryRowContext(ctx, `SELECT count(*) FROM pago WHERE (medio = 'QR' AND monto_centavos = 200000 AND id_externo LIKE 'mp:%')
		OR (medio = 'EFECTIVO' AND monto_centavos = 295000 AND vuelto_centavos = 5000)`).Scan(&n); err != nil || n != 2 {
		t.Fatalf("PAGO QR + EFECTIVO = %d, %v; quiero 2", n, err)
	}
	m, crudo := claves(rutaTicket)
	for _, k := range nuevas {
		if _, hay := m[k]; hay {
			t.Errorf("GET /ticket tras confirmar trae %q: %s", k, crudo)
		}
	}
}
