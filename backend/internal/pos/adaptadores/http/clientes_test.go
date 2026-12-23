// API HTTP de asignación de cliente al ticket (plan T-PC1-15):
// POST /api/caja/ticket/cliente y serialización de "cliente" en ticket y espera
// bajo servidor.ProtegerOrigen y sesion.Exigir (RNF-04, ADR 0003, ADR 0010).
// RF-21, RF-71, RNF-04, RNF-09, RNF-10, RNF-12 (enteros *_centavos), RNF-15.
//
// Contrato que asumen estas pruebas (backend/internal/pos/adaptadores/http):
//
//   - POST /api/caja/ticket/cliente {"cliente_id": int | null}
//     → 200 {"venta": VentaSalida | null}
//     Errores: 400 datos_invalidos, 404 no_existe,
//     409 sin_turno | cliente_inactivo | transicion_invalida | no_disponible
//   - VentaSalida suma:
//     "cliente": null | {"id", "nombre", "telefono", "limite_centavos", "saldo_centavos", "estado_deuda"}
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"testing"

	catsqlite "pos/backend/internal/catalogo/adaptadores/sqlite"
	catservicio "pos/backend/internal/catalogo/servicio"
	contsqlite "pos/backend/internal/contabilidad/adaptadores/sqlite"
	contdominio "pos/backend/internal/contabilidad/dominio"
	contservicio "pos/backend/internal/contabilidad/servicio"
	poscat "pos/backend/internal/pos/adaptadores/catalogo"
	poscont "pos/backend/internal/pos/adaptadores/contabilidad"
	poshttp "pos/backend/internal/pos/adaptadores/http"
	possqlite "pos/backend/internal/pos/adaptadores/sqlite"
	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/flags"
	"pos/backend/internal/shared/reloj"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
	"pos/backend/internal/shared/usuarios"
	"pos/backend/migrations"
)

func nuevaAPIConClientes(t *testing.T, abrirTurno, fiadoEnabled bool) *api {
	t.Helper()
	b, err := db.Abrir(t.Context(), filepath.Join(t.TempDir(), "pos.db"), migrations.Archivos)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Cerrar() })
	r := reloj.NuevoFalso(fechaRef)
	acciones := append(append(catservicio.Acciones(), contservicio.Acciones()...), posservicio.Acciones()...)
	aud := auditoria.NuevoServicio(r, b, acciones...)
	u, _, err := usuarios.NuevoServicio(b, r, nil, aud).AsegurarDueno(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.Escritor().ExecContext(t.Context(), "UPDATE usuario SET pin_hash = '$argon2id$prueba' WHERE id = ?", u.ID); err != nil {
		t.Fatal(err)
	}
	cat := catservicio.Nuevo(b, catsqlite.NuevoRepositorio(b), r, aud)
	cont, err := contservicio.NuevoConFlags(b, contsqlite.NuevoRepositorio(b), contsqlite.NuevoVentas(), r, aud, flags.MasUsados{Cantidad: 16, Dias: 7}, fiadoEnabled)
	if err != nil {
		t.Fatal(err)
	}
	adaptCont := poscont.Nuevo(cont)
	posSvc := posservicio.NuevoConClientes(b, possqlite.NuevoRepositorio(b), adaptCont, poscat.Nuevo(cat), adaptCont, r, aud, true, fiadoEnabled)
	mux := servidor.NuevoMux("v-prueba", poshttp.Rutas(posSvc, nil))
	h := servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificador{}, mux, nil), nil)
	a := &api{t: t, h: h, base: b, cat: cat, cont: cont}
	if abrirTurno {
		ctx := sesion.ConDispositivo(t.Context(), cajaPC)
		if _, err := cont.AbrirTurno(ctx, 2_000_000); err != nil {
			t.Fatal(err)
		}
	}
	return a
}

// RF-21, RF-71, RNF-04, RNF-09, RNF-12: seguridad 401/403/405, rechazos
// 400/404/409 y contrato JSON de "cliente" en ticket, escanear, supr y espera.
func TestHTTP_TicketCliente_SeguridadYContrato(t *testing.T) {
	a := nuevaAPIConClientes(t, true, true)
	cuerpo := `{"cliente_id":1}`

	// 1) Seguridad: 401 sin sesión, 403 Origin/Host ajenos, 405 métodos incorrectos.
	rSin := a.hacer(pedido{metodo: "POST", ruta: "/api/caja/ticket/cliente", cuerpo: &cuerpo, sinCookie: true}).quiere(t, http.StatusUnauthorized)
	if cod := rSin.codigoError(t); cod != "sin_sesion" || !strings.Contains(string(rSin.cuerpo), msjSinSesion) {
		t.Errorf("sin sesión = %s; quiero sin_sesion", rSin.cuerpo)
	}
	a.hacer(pedido{metodo: "POST", ruta: "/api/caja/ticket/cliente", cuerpo: &cuerpo, cabeceras: map[string]string{"Origin": "http://evil.example"}}).quiere(t, http.StatusForbidden)
	a.hacer(pedido{metodo: "POST", ruta: "/api/caja/ticket/cliente", cuerpo: &cuerpo, cabeceras: map[string]string{"Host": "localhost"}}).quiere(t, http.StatusForbidden)
	for _, m := range []string{"GET", "PUT", "DELETE"} {
		if r := a.hacer(pedido{metodo: m, ruta: "/api/caja/ticket/cliente"}); r.codigo != http.StatusMethodNotAllowed {
			t.Errorf("%s /api/caja/ticket/cliente = %d; quiero 405", m, r.codigo)
		}
	}

	// 2) Sin turno abierto -> 409 sin_turno.
	aSinTurno := nuevaAPIConClientes(t, false, true)
	if cod := aSinTurno.post("/api/caja/ticket/cliente", cuerpo).quiere(t, http.StatusConflict).codigoError(t); cod != "sin_turno" {
		t.Errorf("sin turno = %s; quiero sin_turno", cod)
	}

	// 3) Sembrar producto, cliente activo (Juan $15.000 / límite $20.000) y cliente inactivo.
	a.sembrarProducto("Coca-Cola 2.25L", 150_000, "7790895000997")
	ctx := sesion.ConDispositivo(t.Context(), cajaPC)
	tel := "11-5555-1234"
	juan, err := a.cont.CrearCliente(ctx, contdominio.DatosCliente{
		Nombre:               "Juan Pérez",
		Telefono:             &tel,
		LimiteCentavos:       2_000_000,
		SaldoInicialCentavos: 1_500_000,
	})
	if err != nil {
		t.Fatal(err)
	}
	inactivo, err := a.cont.CrearCliente(ctx, contdominio.DatosCliente{Nombre: "Inactivo"})
	if err != nil {
		t.Fatal(err)
	}
	if err := a.cont.DarDeBajaCliente(ctx, inactivo.ID); err != nil {
		t.Fatal(err)
	}

	// 4) Errores 400 / 404 / 409.
	for _, malo := range []string{
		`{"cliente_id":0}`,
		`{"cliente_id":-5}`,
		`{"cliente_id":1.5}`,
		`{"cliente_id":"1"}`,
		`{"cliente_id":1,"extra":true}`,
		`{roto`,
		``,
	} {
		r := a.hacer(pedido{
			metodo:    "POST",
			ruta:      "/api/caja/ticket/cliente",
			cuerpo:    &malo,
			cabeceras: map[string]string{"Origin": "http://" + hostPropio},
		})
		if cod := r.quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
			t.Errorf("cuerpo %s = %s; quiero datos_invalidos", malo, cod)
		}
	}
	if cod := a.post("/api/caja/ticket/cliente", `{"cliente_id":999999}`).quiere(t, http.StatusNotFound).codigoError(t); cod != "no_existe" {
		t.Errorf("inexistente = %s; quiero no_existe", cod)
	}
	if cod := a.post("/api/caja/ticket/cliente", fmt.Sprintf(`{"cliente_id":%d}`, inactivo.ID)).quiere(t, http.StatusConflict).codigoError(t); cod != "cliente_inactivo" {
		t.Errorf("inactivo = %s; quiero cliente_inactivo", cod)
	}

	// 5) Quitar cliente cuando no hay venta EnCurso -> {"venta": null}.
	rVacio := a.post("/api/caja/ticket/cliente", `{"cliente_id":null}`).quiere(t, http.StatusOK)
	if strings.TrimSpace(string(rVacio.cuerpo)) != `{"venta":null}` {
		t.Errorf("quitar sin EnCurso = %s; quiero {\"venta\":null}", rVacio.cuerpo)
	}

	// 6) Asignar Juan en ticket vacío -> 200 con venta y cliente poblado, sin floats.
	rAsig := a.post("/api/caja/ticket/cliente", fmt.Sprintf(`{"cliente_id":%d}`, juan.ID)).quiere(t, http.StatusOK)
	if conDecimales.Match(rAsig.cuerpo) {
		t.Errorf("POST /api/caja/ticket/cliente con decimales: %s", rAsig.cuerpo)
	}
	type clienteTicketJSON struct {
		ID             int64   `json:"id"`
		Nombre         string  `json:"nombre"`
		Telefono       *string `json:"telefono"`
		LimiteCentavos int64   `json:"limite_centavos"`
		SaldoCentavos  int64   `json:"saldo_centavos"`
		EstadoDeuda    string  `json:"estado_deuda"`
	}
	var resp struct {
		Venta struct {
			ID        int64              `json:"id"`
			ClienteID *int64             `json:"cliente_id"`
			Cliente   *clienteTicketJSON `json:"cliente"`
			Items     []any              `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(rAsig.cuerpo, &resp); err != nil {
		t.Fatalf("JSON inválido: %v (%s)", err, rAsig.cuerpo)
	}
	if resp.Venta.ClienteID == nil || *resp.Venta.ClienteID != juan.ID ||
		resp.Venta.Cliente == nil || resp.Venta.Cliente.Nombre != "Juan Pérez" ||
		resp.Venta.Cliente.SaldoCentavos != 1_500_000 || resp.Venta.Cliente.LimiteCentavos != 2_000_000 ||
		resp.Venta.Cliente.EstadoDeuda != "dentro_limite" || len(resp.Venta.Items) != 0 {
		t.Errorf("venta asignada = %+v (%s)", resp.Venta, rAsig.cuerpo)
	}

	// 7) GET /api/caja/ticket, POST /escanear, F3 (/espera), Q y Supr preservan "cliente".
	if rGet := a.get("/api/caja/ticket").quiere(t, http.StatusOK); !strings.Contains(string(rGet.cuerpo), `"Juan Pérez"`) {
		t.Errorf("GET /api/caja/ticket sin cliente: %s", rGet.cuerpo)
	}
	rScan := a.post("/api/caja/ticket/escanear", `{"codigo":"7790895000997","origen":"lector"}`).quiere(t, http.StatusOK)
	if !strings.Contains(string(rScan.cuerpo), `"Juan Pérez"`) {
		t.Errorf("POST escanear sin cliente: %s", rScan.cuerpo)
	}
	rPausa := a.post("/api/caja/ticket/espera", "").quiere(t, http.StatusOK)
	if !strings.Contains(string(rPausa.cuerpo), `"Juan Pérez"`) {
		t.Errorf("POST espera sin cliente en pausada: %s", rPausa.cuerpo)
	}
	if rLista := a.get("/api/caja/espera").quiere(t, http.StatusOK); !strings.Contains(string(rLista.cuerpo), `"Juan Pérez"`) {
		t.Errorf("GET espera sin cliente: %s", rLista.cuerpo)
	}
	rRet := a.post(fmt.Sprintf("/api/caja/espera/%d/retomar", resp.Venta.ID), "").quiere(t, http.StatusOK)
	if !strings.Contains(string(rRet.cuerpo), `"Juan Pérez"`) {
		t.Errorf("POST retomar sin cliente: %s", rRet.cuerpo)
	}

	// Quitar cliente con cliente_id: null deja cliente_id: null y cliente: null.
	rQuitar := a.post("/api/caja/ticket/cliente", `{"cliente_id":null}`).quiere(t, http.StatusOK)
	if !strings.Contains(string(rQuitar.cuerpo), `"cliente_id":null`) || !strings.Contains(string(rQuitar.cuerpo), `"cliente":null`) {
		t.Errorf("quitar cliente = %s; quiero cliente_id:null y cliente:null", rQuitar.cuerpo)
	}

	// 8) fiado_enabled = false: elegir cliente sigue funcionando, solo se bloquea fiar (RF-21, T-NUE-46). Con esta
	// base sin clientes, el 1 no existe.
	aOff := nuevaAPIConClientes(t, true, false)
	if cod := aOff.post("/api/caja/ticket/cliente", `{"cliente_id":1}`).quiere(t, http.StatusNotFound).codigoError(t); cod != "no_existe" {
		t.Errorf("fiado_enabled=false = %s; quiero no_existe", cod)
	}
}
