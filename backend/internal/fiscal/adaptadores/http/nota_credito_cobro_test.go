// RF-81 RF-38 RN-21 ADR 0044 @PC-3 HU-08 (T-PC3-11, tanda 1): contrato HTTP de la NC de un cobro recibido.
//
//	POST /api/fiscal/cobros-recibidos/{id}/nota-credito {"monto_centavos"?: int (ausente o 0 = total), "pin": "…"}
//	  200 {"id","monto_centavos","estado":"PendienteCAE"} · 403 pin_incorrecto · 400 datos_invalidos (monto negativo o sobre el saldo)
//	  404 no_existe (cobro inexistente) · 409 cobro_sin_factura / nc_por_devolucion / comprobante_pendiente
//	La respuesta no expone doc_nro ni el PIN. Ver (*Servicio).NotaCreditoCobro (fiscal/servicio/nota_credito_cobro_test.go).
package http_test

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	fiscalhttp "pos/backend/internal/fiscal/adaptadores/http"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

func nuevaAPINCCobro(t *testing.T) *api {
	t.Helper()
	e := fiscaltest.Nuevo(t)
	e.ConCertificado(fiscaltest.CuitA)
	e.PuntoVenta(fiscaltest.CuitA, 2)
	ob := outbox.Nuevo(e.Base, e.Reloj, slog.Default())
	pol, err := dominio.NuevaPolitica("digitales")
	if err != nil {
		t.Fatal(err)
	}
	svc := e.Svc.ConFacturacionNC(servicio.NuevoManejadorFacturacion(e.Base, pol, ob, e.Reloj), ob)
	mux := servidor.NuevoMux("v-prueba", fiscalhttp.Rutas(svc, slog.Default()))
	return &api{Entorno: e, h: servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificadorSesion{}, mux, nil), nil)}
}

// cobroFacturado crea un cobro AFacturar con su Factura C emitida (nº 1, $1.500) del CUIT A y devuelve (cobro, factura).
func (a *api) cobroFacturado() (cobro, fac int64) {
	a.T.Helper()
	f := db.Fecha(a.Reloj.Ahora())
	a.SQL(`INSERT INTO cuenta_cobro (cuit, tipo, nombre, admite_transferencia, created_at, updated_at) VALUES (?, 'MANUAL', 'MP', 1, ?, ?)`, fiscaltest.CuitA, f, f)
	a.SQL(`INSERT INTO cobro_recibido (cuenta_cobro_id, id_externo, monto_centavos, fecha_pago, tipo, estado, created_at)
		VALUES ((SELECT max(id) FROM cuenta_cobro), 'mp:h1', 150000, ?, 'TRANSFERENCIA_CVU', 'AFacturar', ?)`, f, f)
	a.SQL(`INSERT INTO comprobante_fiscal (cobro_recibido_id, cuit, punto_venta, tipo_cbte, doc_tipo, doc_nro, condicion_iva_receptor,
		monto_centavos, estado, intentos, created_at, updated_at) VALUES ((SELECT max(id) FROM cobro_recibido), ?, 2, 11, 99, '0', 5, 150000, 'PendienteCAE', 0, ?, ?)`,
		fiscaltest.CuitA, f, f)
	if err := a.Base.Lector().QueryRowContext(a.T.Context(), `SELECT cobro_recibido_id, id FROM comprobante_fiscal ORDER BY id DESC LIMIT 1`).Scan(&cobro, &fac); err != nil {
		a.T.Fatal(err)
	}
	a.Facturar(fac, 1)
	return cobro, fac
}

func rutaNCCobro(id int64) string {
	return fmt.Sprintf("/api/fiscal/cobros-recibidos/%d/nota-credito", id)
}

func TestHTTPNCCobroRecibido(t *testing.T) {
	a := nuevaAPINCCobro(t)
	cobro, fac := a.cobroFacturado()
	a.post(rutaNCCobro(cobro), `{"pin":"7391"}`).quiere(t, 200) // total: la factura queda reservada entera
	// La 2.ª NC choca con la 1.ª, que espera el CAE: 409 nc_pendiente (antes que el chequeo del saldo).
	if cod := a.post(rutaNCCobro(cobro), pinJSON(pinOK, `"monto_centavos":100`)).quiere(t, 409).codigoError(t); cod != "nc_pendiente" {
		t.Errorf("segunda NC = %s; quiero nc_pendiente", cod)
	}
	_ = fac

	b := nuevaAPINCCobro(t)
	c2, _ := b.cobroFacturado()
	b.post(rutaNCCobro(c2), pinJSON(pinNO, "")).quiere(t, 403)
	b.post(rutaNCCobro(c2), pinJSON(pinOK, `"monto_centavos":-1`)).quiere(t, 400)
	b.post(rutaNCCobro(c2), pinJSON(pinOK, `"monto_centavos":150001`)).quiere(t, 400)
	b.post(rutaNCCobro(99999), pinJSON(pinOK, "")).quiere(t, 404)
	r := b.post(rutaNCCobro(c2), pinJSON(pinOK, `"monto_centavos":50000`)).quiere(t, 200)
	var salida struct {
		ID            int64  `json:"id"`
		MontoCentavos int64  `json:"monto_centavos"`
		Estado        string `json:"estado"`
	}
	if err := json.Unmarshal(r.cuerpo, &salida); err != nil || salida.ID == 0 || salida.MontoCentavos != 50000 || salida.Estado != "PendienteCAE" {
		t.Errorf("respuesta = %s (%v); quiero la NC de $500 PendienteCAE", r.cuerpo, err)
	}
	for _, prohibido := range []string{"doc_nro", "7391", `"0"`} {
		if strings.Contains(string(r.cuerpo), prohibido) {
			t.Errorf("la respuesta no tiene que contener %q: %s", prohibido, r.cuerpo)
		}
	}
	if n := b.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13 AND cobro_recibido_id = ?`, c2); n != 1 {
		t.Errorf("NC del cobro = %d; quiero 1 (las rechazadas por PIN o monto no crean nada)", n)
	}
	sinCobro := b.hacer("POST", rutaNCCobro(c2), pinJSON(pinOK, ""), true, nil)
	if sinCobro.codigo != 401 {
		t.Errorf("sin sesión = %d; quiero 401", sinCobro.codigo)
	}
}
