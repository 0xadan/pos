// RF-38 RN-21 RN-04 ADR 0093 (T-NUE-40): Nota de Crédito de una venta sin devolución.
//
//	POST /api/ventas/{id}/comprobantes/{cid}/nota-credito {"monto_centavos"?, "motivo", "pin", "clave_solicitud"}
package http_test

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	fiscalhttp "pos/backend/internal/fiscal/adaptadores/http"
	fiscalsqlite "pos/backend/internal/fiscal/adaptadores/sqlite"
	"pos/backend/internal/fiscal/dominio"
	"pos/backend/internal/fiscal/fiscaltest"
	"pos/backend/internal/fiscal/servicio"
	"pos/backend/internal/shared/db"
	"pos/backend/internal/shared/outbox"
	"pos/backend/internal/shared/servidor"
	"pos/backend/internal/shared/sesion"
)

type ncVentaJSON struct {
	ID            int64  `json:"id"`
	ComprobanteID int64  `json:"comprobante_id"`
	MontoCentavos int64  `json:"monto_centavos"`
	Estado        string `json:"estado"`
	Repetida      bool   `json:"repetida"`
}

func nuevaAPINCVenta(t *testing.T) *api {
	t.Helper()
	e := fiscaltest.Nuevo(t)
	ob := outbox.Nuevo(e.Base, e.Reloj, slog.Default())
	pol, err := dominio.NuevaPolitica("digitales")
	if err != nil {
		t.Fatal(err)
	}
	svc := e.Svc.ConFacturacionNC(servicio.NuevoManejadorFacturacion(e.Base, pol, ob, e.Reloj), ob)
	mux := servidor.NuevoMux("v-prueba", fiscalhttp.Rutas(svc, slog.Default()))
	return &api{Entorno: e, h: servidor.ProtegerOrigen(hostPropio, sesion.Exigir(verificadorSesion{}, mux, nil), nil)}
}

func rutaNCVenta(venta, cbte int64) string {
	return fmt.Sprintf("/api/ventas/%d/comprobantes/%d/nota-credito", venta, cbte)
}

func cuerpoNC(monto int64, clave string) string {
	return fmt.Sprintf(`{"pin":%q,"motivo":"Se facturó de más","monto_centavos":%d,"clave_solicitud":%q}`, pinOK, monto, clave)
}

func (a *api) ncVenta(t *testing.T, venta, cbte int64, cuerpo string) ncVentaJSON {
	t.Helper()
	r := a.post(rutaNCVenta(venta, cbte), cuerpo).quiere(t, 200)
	var out ncVentaJSON
	if err := json.Unmarshal(r.cuerpo, &out); err != nil {
		t.Fatalf("respuesta: %s (%v)", r.cuerpo, err)
	}
	return out
}

func TestHTTPNCVenta_ParcialTotalEIdempotencia(t *testing.T) {
	a := nuevaAPINCVenta(t)
	fac, venta := a.comprobanteBase(30123456) // Factura C de $4.950
	a.facturar(fac, 123)

	primera := a.ncVenta(t, venta, fac, cuerpoNC(150000, "envio-1"))
	if primera.MontoCentavos != 150000 || primera.Estado != "PendienteCAE" || primera.Repetida || primera.ComprobanteID != fac {
		t.Fatalf("primera = %+v", primera)
	}
	// La factura no cambia de estado hasta el CAE de la NC, y la NC copia CUIT, PV y receptor.
	if n := a.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE id = ? AND estado = 'FacturadaCAE'`, fac); n != 1 {
		t.Error("la factura no puede cambiar de estado sin el CAE de la NC")
	}
	if n := a.Contar(`SELECT count(*) FROM comprobante_fiscal n JOIN comprobante_fiscal f ON f.id = n.cbte_asociado_id
		WHERE n.id = ? AND n.tipo_cbte = 13 AND n.cuit = f.cuit AND n.punto_venta = f.punto_venta AND n.doc_nro = f.doc_nro`, primera.ID); n != 1 {
		t.Error("la NC tiene que llevar el CUIT, PV y receptor de la factura")
	}
	// Repetir el mismo envío devuelve la misma NC.
	otra := a.ncVenta(t, venta, fac, cuerpoNC(150000, "envio-1"))
	if otra.ID != primera.ID || !otra.Repetida {
		t.Errorf("repetida = %+v; quiero la misma NC %d", otra, primera.ID)
	}
	if cod := a.post(rutaNCVenta(venta, fac), cuerpoNC(100, "envio-1")).quiere(t, 409).codigoError(t); cod != "clave_repetida" {
		t.Errorf("clave con otros datos = %s", cod)
	}
	// Con otra NC pendiente no se puede.
	if cod := a.post(rutaNCVenta(venta, fac), cuerpoNC(100, "envio-2")).quiere(t, 409).codigoError(t); cod != "nc_pendiente" {
		t.Errorf("con NC pendiente = %s", cod)
	}
	a.Facturar(primera.ID, 7)

	// Tope: lo que queda es $3.450.
	r := a.post(rutaNCVenta(venta, fac), cuerpoNC(345001, "envio-3")).quiere(t, 409)
	if r.codigoError(t) != "nc_supera_saldo" || !strings.Contains(string(r.cuerpo), "lo que queda de la factura: $3.450") {
		t.Errorf("sobre el tope = %s", r.cuerpo)
	}
	// Todo lo que queda (sin monto).
	resto := a.ncVenta(t, venta, fac, cuerpoNC(0, "envio-4"))
	if resto.MontoCentavos != 345000 {
		t.Errorf("resto = %+v; quiero 345000", resto)
	}
	if n := a.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13`); n != 2 {
		t.Errorf("NC = %d; quiero 2", n)
	}
	if n := a.Contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'NOTA_CREDITO_VENTA' AND autorizado_por IS NOT NULL`); n != 2 {
		t.Errorf("auditorías = %d; quiero 2 con el Dueño", n)
	}
	// No devuelve plata.
	if n := a.Contar(`SELECT count(*) FROM devolucion`); n != 0 {
		t.Errorf("devoluciones = %d", n)
	}

	// Lo descontado sin devolución queda a la vista del reparto de una devolución posterior.
	repo := fiscalsqlite.NuevoRepositorio(a.Base, nil)
	if err := a.Base.EnLectura(context.Background(), func(q db.Ejecutor) error {
		datos, err := repo.LeerNC(context.Background(), q, venta)
		if err != nil {
			return err
		}
		if len(datos.Facturas) != 1 || datos.Facturas[0].Absorbido != 495000 || datos.Facturas[0].SaldoReservable != 0 {
			t.Errorf("facturas = %+v", datos.Facturas)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestHTTPNCVenta_Rechazos(t *testing.T) {
	a := nuevaAPINCVenta(t)
	fac, venta := a.comprobanteBase(0)
	// En trámite.
	a.post(rutaNCVenta(venta, fac), cuerpoNC(0, "c-1")).quiere(t, 409)
	a.facturar(fac, 1)
	a.post(rutaNCVenta(venta, fac), `{"pin":"1111","motivo":"x","clave_solicitud":"c-2"}`).quiere(t, 403)
	a.post(rutaNCVenta(venta, fac), `{"pin":"7391","motivo":"  ","clave_solicitud":"c-3"}`).quiere(t, 400)
	r := a.post(rutaNCVenta(venta, fac), `{"pin":"7391","motivo":"x"}`).quiere(t, 400)
	if !strings.Contains(string(r.cuerpo), "Falta la clave de la solicitud.") {
		t.Errorf("sin clave = %s", r.cuerpo)
	}
	a.post(rutaNCVenta(venta, fac), cuerpoNC(-1, "c-4")).quiere(t, 400)
	a.post(rutaNCVenta(venta+999, fac), cuerpoNC(0, "c-5")).quiere(t, 404)
	a.post(rutaNCVenta(venta, fac+999), cuerpoNC(0, "c-6")).quiere(t, 404)
	if n := a.Contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 13`); n != 0 {
		t.Errorf("NC = %d; quiero 0", n)
	}
	a.ncVenta(t, venta, fac, cuerpoNC(0, "c-7"))
	for _, q := range []string{`UPDATE nota_credito_venta SET monto_centavos = 1`, `DELETE FROM nota_credito_venta`} {
		err := a.Base.EnTransaccion(context.Background(), func(tx db.Ejecutor) error {
			_, err := tx.ExecContext(context.Background(), q)
			return err
		})
		if err == nil {
			t.Errorf("%s: tiene que fallar (solo agregado)", q)
		}
	}
}

// ADR 0093: después de corregir la factura, la devolución no pide de nuevo la NC por esa parte.
func TestRepartirNC_Absorbido(t *testing.T) {
	f := dominio.FacturaNC{ComprobanteID: 1, PagoID: 1, Medio: "TRANSFERENCIA", Estado: dominio.ConNCParcial, SaldoReservable: 300, Absorbido: 700}
	in := dominio.EntradaNC{Facturas: []dominio.FacturaNC{f}, PagosAprobados: map[string]int{"TRANSFERENCIA": 1},
		Tramos: []dominio.TramoNC{{Medio: "TRANSFERENCIA", MontoCentavos: 1000}}}
	got, err := dominio.RepartirNC(in)
	if err != nil || len(got) != 1 || got[0].MontoCentavos != 300 {
		t.Errorf("reparto = %+v (%v); quiero 300", got, err)
	}
	in.Facturas[0].Absorbido = 0
	if _, err := dominio.RepartirNC(in); err == nil {
		t.Error("sin absorbido tiene que superar el saldo")
	}
}
