// RF-81 RN-21 RN-23 CP-48 CP-50 @PC-3 HU-08 (T-PC3-11, tanda 1): contratos HTTP de la facturación de cobros recibidos.
//
//	PUT  /api/cuentas-cobro/{id}/facturacion {"activo":bool,"rubro_id":int,"pin":"…"}
//	     -> 200 {"cuenta":{"id","facturar_automatico":bool,"facturar_desde":ISO|null,"rubro_id":int|null},"sin_cambios":bool}
//	     403 pin_incorrecto · 400 datos_invalidos (activar sin rubro, rubro no habilitado en CUIT_RUBRO, cuenta sin MP) · 404 no_existe
//	     GET /api/cuentas-cobro suma facturar_automatico, facturar_desde y rubro_id (sin secretos).
//	POST /api/cobros-recibidos/{id}/facturar        {"pin":"…","confirmar":bool} -> 200 {"ok":true}; 409 pin_requerido / pago_anotado; 400 datos_invalidos (vinculado, sin rubro, estado)
//	POST /api/cobros-recibidos/{id}/no-es-venta     (sin PIN) -> 200 {"cobro":{...,"estado":"NoEsVenta"}}
//	POST /api/cobros-recibidos/{id}/volver-a-revisar (sin PIN) -> 200 {"cobro":{...,"estado":"ARevisar"}}; transición no permitida -> 409
//	GET  /api/cobros-recibidos suma por cobro "comprobante" ({"estado","numero"}|null) y "motivo_a_revisar" (string|null);
//	     importes *_centavos.
package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	fiscaldominio "pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/pagos/adaptadores/falso"
	pagossqlite "pos/backend/internal/pagos/adaptadores/sqlite"
	"pos/backend/internal/pagos/servicio"
	"pos/backend/internal/shared/cifrado"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/dinero"
	"pos/backend/internal/shared/reloj"
)

type pubNulo struct{}

func (pubNulo) Publicar(context.Context, db.Ejecutor, string, any) (int64, error) { return 1, nil }

func nuevaAPIFacturacionCobros(t *testing.T) (a *apiPagos, cuentaID int64, rutaCuenta string) {
	t.Helper()
	cif, err := cifrado.NuevoCifrador(cifrado.ClaveAleatoria())
	if err != nil {
		t.Fatal(err)
	}
	a = nuevaAPIPagos(t, func(s *servicio.Servicio, r *pagossqlite.Repositorio) {
		r.ConCifrador(cif)
		s.ConMercadoPago(falso.NuevaCuentasMP()).ConPagosMP(falso.NuevosPagosMP(reloj.NuevoFalso(fechaRef))).
			ConFacturacionCobros(pubNulo{}, func(context.Context, db.Ejecutor) (dinero.Centavos, error) { return 500_000, nil }, fiscaldominio.ExigeIdentificacion)
	})
	a.post("/api/cuits", fmt.Sprintf(`{"cuit":%q,"razon_social":"Almacén","pin":%q}`, cuitValido, pinPrueba)).quiere(t, http.StatusCreated)
	r := a.post("/api/cuentas-cobro", cuerpoCuenta("MANUAL", "MP Mostrador", "")).quiere(t, http.StatusCreated)
	id := decodificar[resultadoMPJSON](t, r).Cuenta.ID
	ruta := fmt.Sprintf("/api/cuentas-cobro/%d", id)
	a.post(ruta+"/mp", conectar("TEST-recibidos-centinela-http", pinPrueba)).quiere(t, http.StatusOK)
	return a, id, ruta
}

type cuentaFacturacionSalida struct {
	Cuenta struct {
		ID                 int64   `json:"id"`
		FacturarAutomatico bool    `json:"facturar_automatico"`
		FacturarDesde      *string `json:"facturar_desde"`
		RubroID            *int64  `json:"rubro_id"`
	} `json:"cuenta"`
	SinCambios bool `json:"sin_cambios"`
}

func TestHTTPCobrosFacturacion_ActivarPausar(t *testing.T) {
	a, cuentaID, ruta := nuevaAPIFacturacionCobros(t)
	// «Facturarlos solos» exige «Ver los cobros» (I19).
	sinVer := a.put(ruta+"/facturacion", fmt.Sprintf(`{"activo":true,"rubro_id":1,"pin":%q}`, pinPrueba)).quiere(t, http.StatusBadRequest)
	if !strings.Contains(string(sinVer.cuerpo), "Ver los cobros") {
		t.Errorf("facturar sin ver los cobros = %s", sinVer.cuerpo)
	}
	a.put(ruta+"/cobros", fmt.Sprintf(`{"ver_cobros":true,"sonido_cobros":true,"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	malPIN := a.put(ruta+"/facturacion", `{"activo":true,"rubro_id":1,"pin":"0000"}`).quiere(t, http.StatusForbidden)
	if cod := malPIN.codigoError(t); cod != "pin_incorrecto" {
		t.Errorf("código = %q; quiero pin_incorrecto", cod)
	}
	a.put(ruta+"/facturacion", fmt.Sprintf(`{"activo":true,"rubro_id":0,"pin":%q}`, pinPrueba)).quiere(t, http.StatusBadRequest)
	a.put("/api/cuentas-cobro/99999/facturacion", fmt.Sprintf(`{"activo":true,"rubro_id":1,"pin":%q}`, pinPrueba)).quiere(t, http.StatusNotFound)

	ok := a.put(ruta+"/facturacion", fmt.Sprintf(`{"activo":true,"rubro_id":1,"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	s := decodificar[cuentaFacturacionSalida](t, ok)
	if s.SinCambios || !s.Cuenta.FacturarAutomatico || s.Cuenta.FacturarDesde == nil || s.Cuenta.RubroID == nil || *s.Cuenta.RubroID != 1 {
		t.Errorf("activar = %s", ok.cuerpo)
	}
	sin := a.put(ruta+"/facturacion", `{"activo":true,"rubro_id":1}`).quiere(t, http.StatusOK)
	if !decodificar[cuentaFacturacionSalida](t, sin).SinCambios {
		t.Errorf("repetir sin PIN = %s; quiero sin_cambios", sin.cuerpo)
	}
	pausa := a.put(ruta+"/facturacion", fmt.Sprintf(`{"activo":false,"rubro_id":1,"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	if decodificar[cuentaFacturacionSalida](t, pausa).Cuenta.FacturarAutomatico {
		t.Errorf("pausar = %s", pausa.cuerpo)
	}
	if n := a.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'FACTURACION_COBROS_CAMBIADA' AND entidad_id = ?`, cuentaID); n != 2 {
		t.Errorf("auditorías FACTURACION_COBROS_CAMBIADA = %d; quiero 2 (activar y pausar)", n)
	}
	lista := a.get("/api/cuentas-cobro").quiere(t, http.StatusOK)
	for _, c := range []string{`"facturar_automatico":false`, `"facturar_desde"`, `"rubro_id":1`} {
		if !strings.Contains(string(lista.cuerpo), c) {
			t.Errorf("GET cuentas-cobro sin %s: %s", c, lista.cuerpo)
		}
	}
	sinSecretos(t, a, ok, pausa, lista)
}

func TestHTTPCobrosFacturacion_AccionesDelCobro(t *testing.T) {
	a, _, ruta := nuevaAPIFacturacionCobros(t)
	a.put(ruta+"/cobros", fmt.Sprintf(`{"ver_cobros":true,"sonido_cobros":false,"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	a.post("/api/cobros-recibidos/actualizar", `{}`).quiere(t, http.StatusOK)
	lista := decodificar[cobrosRecibidosRespuesta](t, a.get("/api/cobros-recibidos").quiere(t, http.StatusOK))
	var revisar, recibido int64
	for _, c := range lista.Cobros {
		switch c.Estado {
		case "ARevisar":
			revisar = c.ID
		case "Recibido":
			recibido = c.ID
		}
	}
	if revisar == 0 || recibido == 0 {
		t.Fatalf("el MP falso debe dar un cobro ARevisar y uno Recibido: %+v", lista.Cobros)
	}
	rc := func(id int64, accion string) string { return fmt.Sprintf("/api/cobros-recibidos/%d/%s", id, accion) }

	// Sin rubro configurado en la cuenta, facturar a mano se bloquea; con rubro (activar y pausar) pasa, sin PIN.
	conPIN := fmt.Sprintf(`{"pin":%q}`, pinPrueba)
	// RN-21 (T-NUE-101): sin PIN no se factura a mano.
	if cod := a.post(rc(revisar, "facturar"), `{}`).quiere(t, http.StatusConflict).codigoError(t); cod != "pin_requerido" {
		t.Errorf("sin PIN: código = %q; quiero pin_requerido", cod)
	}
	a.post(rc(revisar, "facturar"), `{"pin":"0000"}`).quiere(t, http.StatusForbidden)
	a.post(rc(revisar, "facturar"), conPIN).quiere(t, http.StatusBadRequest)
	a.put(ruta+"/facturacion", fmt.Sprintf(`{"activo":true,"rubro_id":1,"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	a.put(ruta+"/facturacion", fmt.Sprintf(`{"activo":false,"rubro_id":1,"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	a.post(rc(revisar, "facturar"), conPIN).quiere(t, http.StatusOK)
	if n := a.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_FACTURADO_MANUAL'`); n != 1 {
		t.Errorf("auditorías COBRO_FACTURADO_MANUAL = %d; quiero 1", n)
	}
	a.post(rc(99999, "facturar"), conPIN).quiere(t, http.StatusNotFound)

	r := a.post(rc(recibido, "no-es-venta"), `{}`).quiere(t, http.StatusOK)
	var s struct {
		Cobro cobroRecibidoJSON `json:"cobro"`
	}
	if err := json.Unmarshal(r.cuerpo, &s); err != nil || s.Cobro.Estado != "NoEsVenta" || s.Cobro.ID != recibido {
		t.Errorf("no-es-venta = %s (%v)", r.cuerpo, err)
	}
	a.post(rc(recibido, "no-es-venta"), `{}`).quiere(t, http.StatusConflict)
	v := a.post(rc(recibido, "volver-a-revisar"), `{}`).quiere(t, http.StatusOK)
	if err := json.Unmarshal(v.cuerpo, &s); err != nil || s.Cobro.Estado != "ARevisar" {
		t.Errorf("volver-a-revisar = %s (%v)", v.cuerpo, err)
	}
	a.post(rc(recibido, "volver-a-revisar"), `{}`).quiere(t, http.StatusConflict)
	if n := a.contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'COBRO_NO_ES_VENTA'`); n != 2 {
		t.Errorf("auditorías COBRO_NO_ES_VENTA = %d; quiero 2", n)
	}

	l := a.get("/api/cobros-recibidos").quiere(t, http.StatusOK)
	for _, c := range []string{`"comprobante"`, `"motivo_a_revisar"`} {
		if !strings.Contains(string(l.cuerpo), c) {
			t.Errorf("GET cobros-recibidos sin %s: %s", c, l.cuerpo)
		}
	}
	sinSecretos(t, a, r, v, l)
}

// RF-81 RN-23 CP-82 (T-NUE-126): el fiado ya facturado viaja en la lista y en el aviso de «Facturar», y el nombre del
// cliente no va al registro.
func TestHTTPCobrosFacturacion_FiadoYaFacturado(t *testing.T) {
	a, _, ruta := nuevaAPIFacturacionCobros(t)
	a.put(ruta+"/cobros", fmt.Sprintf(`{"ver_cobros":true,"sonido_cobros":false,"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	a.post("/api/cobros-recibidos/actualizar", `{}`).quiere(t, http.StatusOK)
	if _, err := a.base.Escritor().ExecContext(t.Context(), "PRAGMA foreign_keys = OFF"); err != nil {
		t.Fatal(err)
	}
	const f = "2026-12-01T12:00:00.000Z"
	var cobro int64
	var monto int64
	if err := a.base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		if err := tx.QueryRowContext(t.Context(), `SELECT id, monto_centavos FROM cobro_recibido WHERE estado = 'Recibido' ORDER BY id LIMIT 1`).Scan(&cobro, &monto); err != nil {
			return err
		}
		if _, err := tx.ExecContext(t.Context(), `UPDATE cobro_recibido SET estado = 'ARevisar' WHERE id = ?`, cobro); err != nil {
			return err
		}
		if _, err := tx.ExecContext(t.Context(), `INSERT INTO cliente (id, nombre, limite_centavos, activo, created_at, updated_at) VALUES (7, 'Marta G.', 0, 1, ?, ?)`, f, f); err != nil {
			return err
		}
		_, err := tx.ExecContext(t.Context(), `INSERT INTO movimiento_cc (cliente_id, venta_id, turno_id, usuario_id, tipo, monto_centavos, facturado, fecha_hora, created_at)
			VALUES (7, 1, 1, 1, 'CARGO', ?, 1, ?, ?)`, monto, f, f)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	fiados := fmt.Sprintf(`"fiados":[{"cliente_id":7,"cliente":"Marta G.","monto_centavos":%d,"saldo_completo":false}]`, monto)
	lista := a.get("/api/cobros-recibidos").quiere(t, http.StatusOK)
	previa := a.get("/api/cobros-recibidos/cierre-z").quiere(t, http.StatusOK)
	aviso := a.post(fmt.Sprintf("/api/cobros-recibidos/%d/facturar", cobro), fmt.Sprintf(`{"pin":%q}`, pinPrueba)).quiere(t, http.StatusConflict)
	for nombre, r := range map[string]string{"lista": string(lista.cuerpo), "vista previa": string(previa.cuerpo), "aviso": string(aviso.cuerpo)} {
		if !strings.Contains(r, fiados) || !strings.Contains(r, `"fiado_facturado"`) {
			t.Errorf("%s sin %s: %s", nombre, fiados, r)
		}
	}
	if cod := aviso.codigoError(t); cod != "pago_anotado" || !strings.Contains(string(aviso.cuerpo), `"candidatos":[]`) {
		t.Errorf("aviso = %s", aviso.cuerpo)
	}
	if strings.Contains(a.logBuf.String(), "Marta") {
		t.Error("el nombre del cliente quedó en el registro")
	}
}

// RF-81 RN-23 (auditoría 2026-12-27, D20; propuesta 0161, punto 12, U-141): la lista dice por cuánto sale la factura de un
// cobro con plata devuelta, y sus dudas se leen sin PIN. Sin devolución el campo no va.
func TestHTTPCobrosFacturacion_MontoAFacturarYDudas(t *testing.T) {
	a, _, ruta := nuevaAPIFacturacionCobros(t)
	a.put(ruta+"/cobros", fmt.Sprintf(`{"ver_cobros":true,"sonido_cobros":false,"pin":%q}`, pinPrueba)).quiere(t, http.StatusOK)
	a.post("/api/cobros-recibidos/actualizar", `{}`).quiere(t, http.StatusOK)
	if r := a.get("/api/cobros-recibidos").quiere(t, http.StatusOK); strings.Contains(string(r.cuerpo), "monto_a_facturar_centavos") {
		t.Errorf("sin devolución no va monto_a_facturar_centavos: %s", r.cuerpo)
	}
	var cobro, monto int64
	if err := a.base.Lector().QueryRowContext(t.Context(), `SELECT id, monto_centavos FROM cobro_recibido WHERE estado = 'Recibido' ORDER BY id LIMIT 1`).Scan(&cobro, &monto); err != nil {
		t.Fatal(err)
	}
	devolver := func(centavos int64) {
		t.Helper()
		if _, err := a.base.Escritor().ExecContext(t.Context(), `UPDATE cobro_recibido SET monto_devuelto_centavos = ?, estado = 'ARevisar' WHERE id = ?`, centavos, cobro); err != nil {
			t.Fatal(err)
		}
	}
	dudas := fmt.Sprintf("/api/cobros-recibidos/%d/dudas", cobro)

	devolver(1_000)
	quiero := fmt.Sprintf(`"monto_a_facturar_centavos":%d`, monto-1_000)
	lista := a.get("/api/cobros-recibidos").quiere(t, http.StatusOK)
	if strings.Count(string(lista.cuerpo), "monto_a_facturar_centavos") != 1 || !strings.Contains(string(lista.cuerpo), quiero) {
		t.Errorf("lista sin %s: %s", quiero, lista.cuerpo)
	}
	r := a.get(dudas).quiere(t, http.StatusOK)
	for _, c := range []string{`"motivo":"devuelto"`, `"monto_devuelto_centavos":1000`, quiero, `"candidatos":[]`} {
		if !strings.Contains(string(r.cuerpo), c) {
			t.Errorf("dudas sin %s: %s", c, r.cuerpo)
		}
	}

	devolver(monto)
	if l := a.get("/api/cobros-recibidos").quiere(t, http.StatusOK); !strings.Contains(string(l.cuerpo), `"monto_a_facturar_centavos":0`) {
		t.Errorf("con todo devuelto quiero 0: %s", l.cuerpo)
	}
	if r := a.get(dudas); r.codigoError(t) != "cobro_devuelto" {
		t.Errorf("todo devuelto = %d %s", r.codigo, r.cuerpo)
	}
	a.get("/api/cobros-recibidos/99999/dudas").quiere(t, http.StatusNotFound)
	a.get("/api/cobros-recibidos/x/dudas").quiere(t, http.StatusBadRequest)
}

// RN-21 RN-23.3 (auditoría 2026-12-26, B-024; ADR 0084 enmendado): el PIN del pedido llega al servicio. Sin PIN no se
// mira nada; con uno malo, 403; con el bueno, el servicio contesta lo suyo (acá, que ese pago no espera ninguna elección).
func TestHTTPElegirTransferencia_PidePIN_B024(t *testing.T) {
	a, _, _ := nuevaAPIFacturacionCobros(t)
	const ruta = "/api/transferencias-a-elegir/999"
	if cod := a.post(ruta, `{"ninguna":true}`).quiere(t, http.StatusConflict).codigoError(t); cod != "pin_requerido" {
		t.Errorf("sin PIN = %s; quiero pin_requerido", cod)
	}
	if cod := a.post(ruta, `{"ninguna":true,"pin":"0000"}`).quiere(t, http.StatusForbidden).codigoError(t); cod != "pin_incorrecto" {
		t.Errorf("PIN malo = %s; quiero pin_incorrecto", cod)
	}
	r := a.post(ruta, fmt.Sprintf(`{"ninguna":true,"pin":%q}`, pinPrueba))
	if cod := r.codigoError(t); cod == "pin_requerido" || cod == "pin_incorrecto" || r.codigo == http.StatusOK {
		t.Errorf("con el PIN = %d %s; quiero el error del servicio (ese pago no espera nada)", r.codigo, r.cuerpo)
	}
}
