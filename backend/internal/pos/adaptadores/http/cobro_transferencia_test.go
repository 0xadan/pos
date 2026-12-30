// RF-08, RF-77, RN-03, CP-06, ADR 0002 @PC-2: API del cobro por transferencia
// automática, con PagosMP falso y reloj falso. T-PC2-05, tanda 2.
//
//	POST /api/caja/ticket/cobro-transferencia {"cuenta_cobro_id","monto_centavos","imprimir"?} → 200 {"cobro"}
//	POST /api/caja/ticket/cobro-transferencia/confirmar {"pago_id","transferencias_vistas"?,"pin"?} → 200 {"cobro"}
//	GET /cobro-qr y POST /cobro-qr/{verificar|cancelar|manual} sirven a los dos medios
//	WS "cobro_qr" suma medio, candidatas [{id, monto_centavos, creado, e2e_fin}] y ventana_hasta
//	Errores: datos inválidos 400; conflictos 409; sin sesión 401.
package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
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

// grabadorWS guarda lo que el servicio publicaría por /ws.
type grabadorWS struct {
	mu    sync.Mutex
	lista []string
}

func (g *grabadorWS) Publicar(tipo string, datos any) error {
	b, err := json.Marshal(datos)
	if err != nil {
		return err
	}
	g.mu.Lock()
	defer g.mu.Unlock()
	g.lista = append(g.lista, tipo+" "+string(b))
	return nil
}

func (g *grabadorWS) ultimo(tipo string) map[string]any {
	g.mu.Lock()
	defer g.mu.Unlock()
	for i := len(g.lista) - 1; i >= 0; i-- {
		if cuerpo, ok := strings.CutPrefix(g.lista[i], tipo+" "); ok {
			m := map[string]any{}
			_ = json.Unmarshal([]byte(cuerpo), &m)
			return m
		}
	}
	return nil
}

type vistaTransf struct {
	Cobro *struct {
		Numero       int    `json:"numero"`
		Estado       string `json:"estado"`
		Medio        string `json:"medio"`
		VentanaHasta string `json:"ventana_hasta"`
		Candidatas   []struct {
			ID            int64  `json:"id"`
			MontoCentavos int64  `json:"monto_centavos"`
			Creado        string `json:"creado"`
			E2EFin        string `json:"e2e_fin"`
		} `json:"candidatas"`
	} `json:"cobro"`
}

func TestRutasTransferencia_HTTP(t *testing.T) {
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
		ConMercadoPago(pagosfalso.NuevaCuentasMP()).ConOrdenesMP(pagosfalso.NuevasOrdenesMP(r)).ConPagosMP(pagosfalso.NuevosPagosMP(r))
	if _, err := pagos.CrearCuit(ctx, pagosdominio.DatosCuitMonotributo{CUIT: "20123456786", RazonSocial: "Almacén"}, pin); err != nil {
		t.Fatal(err)
	}
	cuenta := func(nombre, alias string, conectar bool) int64 {
		c, err := pagos.CrearCuenta(ctx, pagosdominio.DatosCuentaCobro{CUIT: "20123456786", Tipo: pagosdominio.TipoCuentaManual,
			Nombre: nombre, Alias: &alias, AdmiteTransferencia: true}, pin)
		if err != nil {
			t.Fatal(err)
		}
		if conectar {
			if _, err := pagos.ConectarMP(ctx, c.ID, "TEST-prueba", pin); err != nil {
				t.Fatal(err)
			}
		}
		return c.ID
	}
	cuentaMP, cuentaSinToken := cuenta("MP", "almacen.mp", true), cuenta("Banco", "banco.alias", false)

	logger := slog.New(slog.DiscardHandler)
	adapt := poscont.Nuevo(cont)
	ws, integrado := &grabadorWS{}, true
	esperaDueno := &pagosQueEsperan{Pagos: pospagos.Nuevo(pagos)}
	svc := posservicio.NuevoCompleto(b, possqlite.NuevoRepositorio(b), adapt, poscat.Nuevo(cat), adapt, adapt,
		posusuarios.Nuevo(usu), outbox.Nuevo(b, r, logger), r, aud, true, true, "preguntar", "no_imprimir").
		ConPagos(esperaDueno).
		ConCobroQR(pospagos.Nuevo(pagos), func() posservicio.ConfigQR {
			return posservicio.ConfigQR{Integrado: integrado, Vencimiento: time.Minute, Ventana: posservicio.VentanaDe(3, 5)}
		}, ws)
	a := &cobroAPI{t: t, base: b, h: servidor.ProtegerOrigen(hostPropio,
		sesion.Exigir(verificador{}, servidor.NuevoMux("v", poshttp.Rutas(svc, logger)), logger), logger)}

	var categoria int64
	if err := b.Lector().QueryRowContext(ctx, "SELECT id FROM categoria WHERE nombre = 'General' LIMIT 1").Scan(&categoria); err != nil {
		t.Fatal(err)
	}
	precio := dinero.Centavos(495_000)
	p, err := cat.CrearProducto(ctx, catdominio.DatosProducto{Nombre: "Aceite", CategoriaID: categoria,
		Tipo: catdominio.TipoNormal, PrecioVentaCentavos: &precio})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cat.AgregarCodigo(ctx, p.ID, "7791111111111", catdominio.DatosCodigoBarra{UnidadesPorPack: 1}); err != nil {
		t.Fatal(err)
	}
	escanear := func() {
		t.Helper()
		if _, err := svc.EscanearCodigo(ctx, posservicio.EscanearPedido{Codigo: "7791111111111", Origen: dominio.OrigenLector, Multiplicador: 1}); err != nil {
			t.Fatal(err)
		}
	}
	const rutaT, rutaQR = "/api/caja/ticket/cobro-transferencia", "/api/caja/ticket/cobro-qr"
	llamar := func(metodo, ruta, cuerpo string) (int, []byte, vistaTransf) {
		t.Helper()
		var envio *string
		if metodo == "POST" {
			envio = &cuerpo
		}
		cabeceras := map[string]string{"Origin": "http://" + hostPropio}
		codigo, resp := a.hacer(metodo, ruta, envio, cabeceras, true)
		var v vistaTransf
		_ = json.Unmarshal(resp, &v)
		return codigo, resp, v
	}
	quiero := func(metodo, ruta, cuerpo string, codigo int, estado string) vistaTransf {
		t.Helper()
		got, resp, v := llamar(metodo, ruta, cuerpo)
		leido := ""
		if v.Cobro != nil {
			leido = v.Cobro.Estado
		}
		if got != codigo || leido != estado {
			t.Fatalf("%s %s = %d %s; quiero %d %q", metodo, ruta, got, resp, codigo, estado)
		}
		return v
	}
	cuerpo := func(cuenta int64, monto int64) string {
		return fmt.Sprintf(`{"cuenta_cobro_id":%d,"monto_centavos":%d,"imprimir":false}`, cuenta, monto)
	}

	escanear()
	quiero("POST", rutaT, `{}`, 400, "")
	quiero("POST", rutaT, cuerpo(cuentaMP, 495_001), 400, "") // T-PC2-07: el parcial vale; no más que el restante
	if c, _, _ := llamar("POST", rutaT, cuerpo(cuentaSinToken, 495_000)); c < 400 || c >= 500 {
		t.Errorf("cuenta sin token = %d; quiero un 4xx", c)
	}
	integrado = false
	quiero("POST", rutaT, cuerpo(cuentaMP, 495_000), 409, "") // bandera apagada
	integrado = true
	if n := contarTransf(t, b, "SELECT count(*) FROM intento_cobro"); n != 0 {
		t.Fatalf("los rechazos dejaron %d intentos", n)
	}

	abierto := quiero("POST", rutaT, cuerpo(cuentaMP, 495_000), 200, "EsperandoPago")
	if abierto.Cobro.Medio != "TRANSFERENCIA" || abierto.Cobro.VentanaHasta == "" || len(abierto.Cobro.Candidatas) != 0 {
		t.Fatalf("cobro abierto = %+v", abierto.Cobro)
	}
	if otra := quiero("POST", rutaT, cuerpo(cuentaMP, 495_000), 200, "EsperandoPago"); otra.Cobro.Numero != abierto.Cobro.Numero ||
		contarTransf(t, b, "SELECT count(*) FROM intento_cobro") != 1 {
		t.Fatal("repetir el POST creó otro intento")
	}
	if v := quiero("GET", rutaQR, "", 200, "EsperandoPago"); v.Cobro.Medio != "TRANSFERENCIA" {
		t.Errorf("GET /cobro-qr medio = %q", v.Cobro.Medio)
	}

	// A los 10 s el falso informa la transferencia: aparece como candidata, sin cerrar.
	if err := svc.SeguirCobrosQR(ctx); err != nil {
		t.Fatal(err)
	}
	r.Avanzar(10 * time.Second)
	if err := svc.SeguirCobrosQR(ctx); err != nil {
		t.Fatal(err)
	}
	codigo, crudo, v := llamar("GET", rutaQR, "")
	if codigo != 200 || v.Cobro == nil || v.Cobro.Estado != "EsperandoPago" || len(v.Cobro.Candidatas) != 1 {
		t.Fatalf("GET con candidata = %d %s", codigo, crudo)
	}
	k := v.Cobro.Candidatas[0]
	if k.ID <= 0 || k.MontoCentavos != 495_000 || len(k.E2EFin) != 6 || k.Creado == "" || strings.Contains(string(crudo), "payer") {
		t.Errorf("candidata = %+v; cuerpo %s", k, crudo)
	}
	if m := ws.ultimo("cobro_qr"); m == nil || m["medio"] != "TRANSFERENCIA" || m["ventana_hasta"] == nil ||
		len(m["candidatas"].([]any)) != 1 {
		t.Errorf("WS cobro_qr = %v; quiero medio, ventana_hasta y 1 candidata", m)
	}

	quiero("POST", rutaT+"/confirmar", `{}`, 400, "")
	quiero("POST", rutaT+"/confirmar", `{"pago_id":999999}`, 409, "")
	if c, _ := a.hacer("POST", rutaT+"/confirmar", ptrString(fmt.Sprintf(`{"pago_id":%d}`, k.ID)), nil, false); c != 401 {
		t.Errorf("confirmar sin sesión = %d", c)
	}
	quiero("POST", rutaT+"/confirmar", fmt.Sprintf(`{"pago_id":%d,"transferencias_vistas":["pago-1"],"pin":""}`, k.ID), 200, "Aprobado")
	if n := contarTransf(t, b, "SELECT count(*) FROM pago WHERE medio = 'TRANSFERENCIA' AND id_externo = ? AND aprobado_manual = 0", fmt.Sprintf("mp:%d", k.ID)); n != 1 {
		t.Fatalf("pago TRANSFERENCIA mp:%d = %d", k.ID, n)
	}

	// Verificar, cancelar y manual sirven a los dos medios.
	escanear()
	quiero("POST", rutaT, cuerpo(cuentaMP, 495_000), 200, "EsperandoPago")
	if v := quiero("POST", rutaQR+"/verificar", "{}", 200, "EsperandoPago"); v.Cobro.Medio != "TRANSFERENCIA" {
		t.Errorf("verificar medio = %q", v.Cobro.Medio)
	}
	quiero("POST", rutaQR+"/manual", "{}", 200, "Cancelado")
	quiero("POST", rutaT, cuerpo(cuentaMP, 495_000), 200, "EsperandoPago")
	quiero("POST", rutaQR+"/cancelar", "{}", 200, "Cancelado")
	quiero("GET", rutaQR, "", 200, "")

	// T-NUE-154: confirmar avisa el cobro igual anotado a mano y lee del cuerpo lo ya visto y el PIN.
	amano := dominio.TramoCobro{Medio: dominio.MedioTransferencia, MontoCentavos: 495_000, CuentaCobroID: &cuentaMP}
	if _, err := svc.CobrarTicket(ctx, posservicio.CobrarPedido{Tramos: []dominio.TramoCobro{amano}, TransferenciasVistas: clavesDePagos(t, b)}); err != nil {
		t.Fatal(err)
	}
	r.Avanzar(time.Minute)
	escanear()
	quiero("POST", rutaT, cuerpo(cuentaMP, 495_000), 200, "EsperandoPago")
	if err := svc.SeguirCobrosQR(ctx); err != nil {
		t.Fatal(err)
	}
	r.Avanzar(10 * time.Second)
	if err := svc.SeguirCobrosQR(ctx); err != nil {
		t.Fatal(err)
	}
	v = quiero("GET", rutaQR, "", 200, "EsperandoPago")
	if len(v.Cobro.Candidatas) != 1 {
		t.Fatalf("candidatas = %+v; quiero 1", v.Cobro.Candidatas)
	}
	confirmar := func(vistas, pin string) (int, string, []string) {
		t.Helper()
		codigo, resp, _ := llamar("POST", rutaT+"/confirmar", fmt.Sprintf(`{"pago_id":%d,"transferencias_vistas":%s,"pin":%q}`, v.Cobro.Candidatas[0].ID, vistas, pin))
		var e struct {
			Error struct {
				Codigo    string `json:"codigo"`
				Parecidas []struct {
					Clave string `json:"clave"`
				} `json:"parecidas"`
			} `json:"error"`
		}
		_ = json.Unmarshal(resp, &e)
		var claves []string
		for _, p := range e.Error.Parecidas {
			claves = append(claves, p.Clave)
		}
		return codigo, e.Error.Codigo, claves
	}
	codigo, tipo, claves := confirmar("[]", "")
	if codigo != 409 || tipo != "transferencia_repetida" || len(claves) != 1 {
		t.Fatalf("confirmar con un cobro igual = %d %s %v; quiero 409 y una clave", codigo, tipo, claves)
	}
	vistas := fmt.Sprintf("[%q]", claves[0])
	esperaDueno.espera = true
	if codigo, tipo, _ = confirmar(vistas, ""); codigo < 400 || tipo != "pin_requerido" {
		t.Fatalf("confirmar sin PIN = %d %s; quiero pin_requerido", codigo, tipo)
	}
	if codigo, tipo, _ = confirmar(vistas, pinHTTPPrueba); codigo != 200 {
		t.Fatalf("confirmar con PIN = %d %s; quiero 200", codigo, tipo)
	}
}

// clavesDePagos son las claves de todos los pagos: «es otra» para todos.
func clavesDePagos(t *testing.T, b *db.Base) []string {
	t.Helper()
	var out []string
	for id := 1; id <= contarTransf(t, b, "SELECT COALESCE(max(id), 0) FROM pago"); id++ {
		out = append(out, fmt.Sprintf("pago-%d", id))
	}
	return out
}

// pagosQueEsperan simula que la transferencia es candidata de otro pago cuya factura espera al Dueño.
type pagosQueEsperan struct {
	posservicio.Pagos
	espera bool
}

func (p *pagosQueEsperan) EsperaEleccion(context.Context, db.Ejecutor, string) (bool, error) {
	return p.espera, nil
}

func ptrString(s string) *string { return &s }

func contarTransf(t *testing.T, b *db.Base, q string, args ...any) int {
	t.Helper()
	var n int
	if err := b.Lector().QueryRowContext(t.Context(), q, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return n
}
