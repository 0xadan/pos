// CP-10 RN-19 RN-21 7.4 ADR-0045 @PC-3 (T-PC3-08, tanda 2): API de contingencia fiscal.
//
// Contrato fijado (JSON; importes en centavos; fechas ISO UTC; errores {"error":{"codigo","mensaje"}} con el código en
// minúsculas: el adaptador pasa a minúsculas los códigos del dominio, por ejemplo NO_TRABADO -> no_trabado):
//
//	GET  /api/fiscal/pendientes -> 200 {alertas, comprobantes:[...], eventos:[...], omitidos:[...]} (arreglos nunca null;
//	       documento enmascarado: receptor.doc_nro_enmascarado, nunca doc_nro)
//	POST /api/fiscal/comprobantes/{id}/receptor  {pin} -> 200 {doc_tipo, doc_nro, condicion_iva} (solo RechazadaARCA)
//	POST /api/fiscal/comprobantes/{id}/reenviar  {pin, receptor|null} -> 200 comprobante (mismo JSON de /comprobantes)
//	POST /api/fiscal/comprobantes/{id}/descartar {pin, motivo} -> 200 comprobante
//	POST /api/fiscal/comprobantes/{id}/destrabar {pin, motivo, confirmar_conflicto?} -> 200 {resultado, comprobante}
//	Errores: 400 datos_invalidos; 403 pin_incorrecto; 404 no_existe; 409 pin_requerido, no_rechazado, nc_no_se_descarta,
//	nc_sin_correccion, no_trabado, pv_cambiado, receptor_requerido, consulta_fallida, consulta_ambigua,
//	conflicto_arca (con "arca" y "propio": {numero, fecha_cbte, monto_centavos, doc_tipo, doc_nro_enmascarado}).
package http_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/fiscal/adaptadores/falso"
	fiscalhttp "pos/backend/internal/fiscal/adaptadores/http"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

type apiC struct {
	*api
	w *falso.WSFE
	e *servicio.Emisor
}

func nuevaAPIC(t *testing.T) *apiC {
	t.Helper()
	e := fiscaltest.Nuevo(t)
	e.ConCertificado(fiscaltest.CuitA)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	w := falso.NuevoWSFE()
	emi := servicio.NuevoEmisor(e.Base, e.Repo, servicio.NuevoClienteWSFE(e.Base, e.Repo, e.TA, w), e.Reloj)
	ob := outbox.Nuevo(e.Base, e.Reloj, slog.Default())
	servicio.NuevoManejadorEmision(emi).Registrar(ob)
	pol, err := dominio.NuevaPolitica("digitales")
	if err != nil {
		t.Fatal(err)
	}
	svc := e.Svc.ConContingencia(emi, servicio.NuevoManejadorFacturacion(e.Base, pol, ob, e.Reloj), ob)
	mux := servidor.NuevoMux("v-prueba", fiscalhttp.Rutas(svc, slog.Default()))
	return &apiC{api: &api{Entorno: e, h: servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificadorSesion{}, mux, nil), nil)}, w: w, e: emi}
}

func (a *apiC) rechazado(dni int64) int64 {
	a.T.Helper()
	id := a.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{DocTipo: 96, DocNro: dni})
	a.w.Rechazar(10015)
	_ = a.e.Emitir(a.Ctx, id)
	a.w.Rechazar(0)
	a.SQL(`UPDATE comprobante_fiscal SET response_xml = ? WHERE id = ?`,
		fmt.Sprintf(`<Errors><Err><Code>10015</Code><Msg>El DocNro %d no es valido</Msg></Err></Errors>`, dni), id)
	return id
}

func rutaC(id int64, accion string) string {
	return fmt.Sprintf("/api/fiscal/comprobantes/%d/%s", id, accion)
}

func pinJSON(pin string, extra string) string {
	if extra != "" {
		extra = "," + extra
	}
	return fmt.Sprintf(`{"pin":%q%s}`, pin, extra)
}

const pinOK, pinNO = "7391", "1111"

// API: el listado vacío trae arreglos (no null) y exige sesión.
func TestRutasContingencia_ListadoVacioYSesion(t *testing.T) {
	a := nuevaAPIC(t)
	a.hacer("GET", "/api/fiscal/pendientes", "", true, nil).quiere(t, 401)
	r := a.get("/api/fiscal/pendientes").quiere(t, 200)
	var m map[string]json.RawMessage
	if err := json.Unmarshal(r.cuerpo, &m); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"comprobantes", "eventos", "omitidos"} {
		if string(m[k]) != "[]" {
			t.Errorf("%s = %s; quiero []", k, m[k])
		}
	}
	if string(m["alertas"]) != "0" {
		t.Errorf("alertas = %s", m["alertas"])
	}
}

// API: el rechazado se lista con documento enmascarado, texto de ARCA sin el documento y las acciones.
func TestRutasContingencia_ListadoDeUnRechazado(t *testing.T) {
	a := nuevaAPIC(t)
	id := a.rechazado(30123456)
	r := a.get("/api/fiscal/pendientes").quiere(t, 200)
	for _, prohibido := range []string{`"doc_nro"`, "30123456"} {
		if strings.Contains(string(r.cuerpo), prohibido) {
			t.Errorf("el listado no puede traer %q: %s", prohibido, r.cuerpo)
		}
	}
	var p struct {
		Alertas      int `json:"alertas"`
		Comprobantes []struct {
			ID            int64   `json:"id"`
			VentaID       *int64  `json:"venta_id"`
			PagoID        *int64  `json:"pago_id"`
			CUIT          string  `json:"cuit"`
			PuntoVenta    int     `json:"punto_venta"`
			TipoCbte      int     `json:"tipo_cbte"`
			Numero        *int64  `json:"numero"`
			FechaCbte     *string `json:"fecha_cbte"`
			LimiteFecha   *string `json:"limite_fecha"`
			MontoCentavos int64   `json:"monto_centavos"`
			Estado        string  `json:"estado"`
			Intentos      int     `json:"intentos"`
			Creado        string  `json:"creado"`
			Motivo        string  `json:"motivo"`
			Codigo        *string `json:"codigo"`
			Receptor      struct {
				DocTipo           int    `json:"doc_tipo"`
				DocNroEnmascarado string `json:"doc_nro_enmascarado"`
				CondicionIVA      int    `json:"condicion_iva"`
			} `json:"receptor"`
			Rechazo []struct {
				Codigo  int    `json:"codigo"`
				Mensaje string `json:"mensaje"`
			} `json:"rechazo"`
			Acciones []string `json:"acciones"`
			Alerta   bool     `json:"alerta"`
		} `json:"comprobantes"`
	}
	if err := json.Unmarshal(r.cuerpo, &p); err != nil || len(p.Comprobantes) != 1 {
		t.Fatalf("respuesta = %s (%v)", r.cuerpo, err)
	}
	c := p.Comprobantes[0]
	if c.ID != id || c.VentaID == nil || c.PagoID == nil || c.CUIT != fiscaltest.CuitA || c.PuntoVenta != 2 || c.TipoCbte != 11 || c.Numero != nil ||
		c.MontoCentavos != 150000 || c.Estado != "RechazadaARCA" || c.Motivo != "RECHAZADO" || !c.Alerta || p.Alertas != 1 ||
		c.Receptor.DocTipo != 96 || c.Receptor.DocNroEnmascarado != "*****456" || c.Receptor.CondicionIVA != 5 ||
		len(c.Rechazo) != 1 || c.Rechazo[0].Codigo != 10015 || !strings.Contains(c.Rechazo[0].Mensaje, "no es valido") ||
		strings.Join(c.Acciones, ",") != "reenviar,descartar" || c.Creado == "" {
		t.Errorf("comprobante = %+v", c)
	}
}

// API: POST receptor pide PIN y solo vale para un rechazado.
func TestRutasContingencia_Receptor(t *testing.T) {
	a := nuevaAPIC(t)
	id := a.rechazado(30123456)
	if c := a.post(rutaC(id, "receptor"), `{}`).quiere(t, 409).codigoError(t); c != "pin_requerido" {
		t.Errorf("sin PIN = %s", c)
	}
	if c := a.post(rutaC(id, "receptor"), pinJSON(pinNO, "")).quiere(t, 403).codigoError(t); c != "pin_incorrecto" {
		t.Errorf("PIN malo = %s", c)
	}
	r := a.post(rutaC(id, "receptor"), pinJSON(pinOK, "")).quiere(t, 200)
	var rec struct {
		DocTipo      int    `json:"doc_tipo"`
		DocNro       string `json:"doc_nro"`
		CondicionIVA int    `json:"condicion_iva"`
	}
	if cc := r.cab.Get("Cache-Control"); cc != "no-store" {
		t.Errorf("Cache-Control = %q; quiero no-store (lleva el documento completo)", cc)
	}
	if err := json.Unmarshal(r.cuerpo, &rec); err != nil || rec.DocTipo != 96 || rec.DocNro != "30123456" || rec.CondicionIVA != 5 {
		t.Errorf("receptor = %s (%v)", r.cuerpo, err)
	}
	a.post(rutaC(99999, "receptor"), pinJSON(pinOK, "")).quiere(t, 404)
	pend := a.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{})
	if c := a.post(rutaC(pend, "receptor"), pinJSON(pinOK, "")).quiere(t, 409).codigoError(t); c != "no_rechazado" {
		t.Errorf("sobre un pendiente = %s", c)
	}
}

// API: Reenviar con DNI corregido -> 200 con el comprobante PendienteCAE; doble clic -> 409; DNI inválido -> 400.
func TestRutasContingencia_Reenviar(t *testing.T) {
	a := nuevaAPIC(t)
	id := a.rechazado(11111111)
	a.post(rutaC(id, "reenviar"), pinJSON(pinOK, `"receptor":{"doc_tipo":96,"doc_nro":"123","condicion_iva":5}`)).quiere(t, 400)
	a.post(rutaC(id, "reenviar"), pinJSON(pinNO, "")).quiere(t, 403)
	r := a.post(rutaC(id, "reenviar"), pinJSON(pinOK, `"receptor":{"doc_tipo":96,"doc_nro":"30123456","condicion_iva":5}`)).quiere(t, 200)
	var c comprobanteJSON
	if err := json.Unmarshal(r.cuerpo, &c); err != nil || c.ID != id || c.Estado != "PendienteCAE" {
		t.Errorf("respuesta = %s (%v)", r.cuerpo, err)
	}
	if strings.Contains(string(r.cuerpo), "30123456") {
		t.Error("la respuesta no expone el documento")
	}
	if cod := a.post(rutaC(id, "reenviar"), pinJSON(pinOK, "")).quiere(t, 409).codigoError(t); cod != "no_rechazado" {
		t.Errorf("doble clic = %s", cod)
	}
}

// API: Reenviar con el PV cambiado trae el N.º al que hay que volver (409 pv_cambiado).
func TestRutasContingencia_ReenviarPVCambiado(t *testing.T) {
	a := nuevaAPIC(t)
	id := a.rechazado(30123456)
	a.PuntoVenta(fiscaltest.CuitA, 9)
	r := a.post(rutaC(id, "reenviar"), pinJSON(pinOK, "")).quiere(t, 409)
	if r.codigoError(t) != "pv_cambiado" || !strings.Contains(string(r.cuerpo), "N.º 2") {
		t.Errorf("respuesta = %s; quiero pv_cambiado con «N.º 2»", r.cuerpo)
	}
}

// API: Descartar pide motivo y PIN; a la NC no la descarta.
func TestRutasContingencia_Descartar(t *testing.T) {
	a := nuevaAPIC(t)
	id := a.rechazado(30123456)
	a.post(rutaC(id, "descartar"), pinJSON(pinOK, `"motivo":""`)).quiere(t, 400)
	a.post(rutaC(id, "descartar"), pinJSON(pinNO, `"motivo":"x"`)).quiere(t, 403)
	r := a.post(rutaC(id, "descartar"), pinJSON(pinOK, `"motivo":"El cliente no quiso factura"`)).quiere(t, 200)
	var c comprobanteJSON
	if err := json.Unmarshal(r.cuerpo, &c); err != nil || c.Estado != "Descartado" {
		t.Errorf("respuesta = %s (%v)", r.cuerpo, err)
	}
	a.post(rutaC(99999, "descartar"), pinJSON(pinOK, `"motivo":"x"`)).quiere(t, 404)

	fac := a.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{})
	a.Facturar(fac, 1)
	nc := a.NuevaNC(fac, 50000)
	a.SQL(`UPDATE comprobante_fiscal SET estado = 'RechazadaARCA' WHERE id = ?`, nc)
	if cod := a.post(rutaC(nc, "descartar"), pinJSON(pinOK, `"motivo":"x"`)).quiere(t, 409).codigoError(t); cod != "nc_no_se_descarta" {
		t.Errorf("descartar NC = %s", cod)
	}
	if cod := a.post(rutaC(nc, "reenviar"), pinJSON(pinOK, `"receptor":{"doc_tipo":96,"doc_nro":"30123456","condicion_iva":5}`)).quiere(t, 409).codigoError(t); cod != "nc_sin_correccion" {
		t.Errorf("reenviar NC con receptor = %s", cod)
	}
}

// API: Destrabar sin número y mismo PV -> REENCOLADO; sobre un rechazado -> no_trabado; sin motivo -> 400.
func TestRutasContingencia_Destrabar(t *testing.T) {
	a := nuevaAPIC(t)
	id := a.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{})
	a.post(rutaC(id, "destrabar"), pinJSON(pinOK, `"motivo":""`)).quiere(t, 400)
	a.post(rutaC(id, "destrabar"), pinJSON(pinNO, `"motivo":"x"`)).quiere(t, 403)
	r := a.post(rutaC(id, "destrabar"), pinJSON(pinOK, `"motivo":"Se trabó"`)).quiere(t, 200)
	var d struct {
		Resultado   string          `json:"resultado"`
		Comprobante comprobanteJSON `json:"comprobante"`
	}
	if err := json.Unmarshal(r.cuerpo, &d); err != nil || d.Resultado != "REENCOLADO" || d.Comprobante.ID != id || d.Comprobante.Estado != "PendienteCAE" {
		t.Errorf("respuesta = %s (%v)", r.cuerpo, err)
	}
	rech := a.rechazado(30123456)
	if cod := a.post(rutaC(rech, "destrabar"), pinJSON(pinOK, `"motivo":"x"`)).quiere(t, 409).codigoError(t); cod != "no_trabado" {
		t.Errorf("sobre un rechazado = %s", cod)
	}
	a.post(rutaC(99999, "destrabar"), pinJSON(pinOK, `"motivo":"x"`)).quiere(t, 404)
}

// API: la consulta a ARCA falla -> 409 consulta_fallida; con otro contenido -> 409 conflicto_arca con los dos lados.
func TestRutasContingencia_DestrabarConsultaYConflicto(t *testing.T) {
	a := nuevaAPIC(t)
	id := a.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{DocTipo: 96, DocNro: 30123456})
	a.w.PerderRespuestaVeces = 1
	if err := a.e.Emitir(a.Ctx, id); !errors.Is(err, dominio.ErrResultadoIncierto) {
		t.Fatalf("Emitir = %v", err)
	}
	a.Reloj.Avanzar(11 * time.Minute)
	a.w.Err = errors.New("sin red")
	if cod := a.post(rutaC(id, "destrabar"), pinJSON(pinOK, `"motivo":"x"`)).quiere(t, 409).codigoError(t); cod != "consulta_fallida" {
		t.Errorf("consulta caída = %s", cod)
	}
	a.w.Err = nil
	a.w.AlterarEmitido(fiscaltest.CuitA, 2, 11, 1, 99999)
	r := a.post(rutaC(id, "destrabar"), pinJSON(pinOK, `"motivo":"x"`)).quiere(t, 409)
	if r.codigoError(t) != "conflicto_arca" {
		t.Fatalf("conflicto = %s", r.cuerpo)
	}
	// "arca" y "propio" viajan dentro del objeto de error (junto a codigo y mensaje) o a su lado: se buscan en el cuerpo.
	cuerpo := string(r.cuerpo)
	for _, quiero := range []string{`"arca":{`, `"propio":{`, `"monto_centavos":99999`, `"monto_centavos":150000`,
		`"doc_nro_enmascarado":"*****456"`, `"fecha_cbte":"`, `"numero":1`} {
		if !strings.Contains(cuerpo, quiero) {
			t.Errorf("el conflicto no trae %s: %s", quiero, cuerpo)
		}
	}
	if strings.Contains(cuerpo, "30123456") {
		t.Errorf("el conflicto expone el documento: %s", cuerpo)
	}
	// Segundo pedido confirmado: libera.
	rr := a.post(rutaC(id, "destrabar"), pinJSON(pinOK, `"motivo":"x","confirmar_conflicto":true`)).quiere(t, 200)
	if !strings.Contains(string(rr.cuerpo), `"LIBERADO"`) {
		t.Errorf("confirmado = %s", rr.cuerpo)
	}
}
