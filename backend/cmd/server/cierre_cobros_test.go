package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"pos/backend/internal/shared/db"
)

// RF-81 RF-20 RN-23 RN-16 CP-48 (T-NUE-104): con el binario armado, la factura automática de un cobro recibido no sale al
// llegar sino al Cierre Z, con el CUIT de su cuenta. ARCA no responde (POS_ARCA=falso sin certificado): el cierre termina
// igual y las facturas quedan pendientes en su cola.
func TestRun_CierreZFacturaLosCobros_RN23(t *testing.T) {
	const token = "TEST-recibidos-cierre-104"
	env, dir, sesionCaja := envConfig(t)
	c := arrancarConfig(t, env, sesionCaja)
	defer apagar(t, c.e)
	pedir := func(metodo, ruta string, cuerpo any, quiero int) []byte {
		t.Helper()
		s, b := c.pedir(metodo, ruta, cuerpo, c.origin)
		if s != quiero {
			t.Fatalf("%s %s = %d %s; quiero %d", metodo, ruta, s, b, quiero)
		}
		return b
	}
	pedir("POST", "/api/cuits", map[string]any{"cuit": "20123456786", "razon_social": "Almacén", "pin": pinBueno}, http.StatusCreated)
	var alta struct {
		Cuenta struct {
			ID int64 `json:"id"`
		} `json:"cuenta"`
	}
	if err := json.Unmarshal(pedir("POST", "/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL",
		"nombre": "MP Mostrador", "admite_transferencia": true, "pin": pinBueno}, http.StatusCreated), &alta); err != nil {
		t.Fatal(err)
	}
	cuenta := "/api/cuentas-cobro/" + strconv.FormatInt(alta.Cuenta.ID, 10)
	pedir("POST", cuenta+"/mp", map[string]any{"token": token, "pin": pinBueno}, http.StatusOK)
	pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), http.StatusCreated)

	// La llave prendida desde hace un mes, sin pasar por la pantalla: los cobros del falso son de los últimos minutos.
	base := abrirBase(t, dir)
	if err := base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		if _, err := tx.ExecContext(t.Context(), `UPDATE cuenta_cobro SET facturar_automatico = 1,
			facturar_desde = '2000-01-01T00:00:00.000Z', rubro_id = 1 WHERE id = ?`, alta.Cuenta.ID); err != nil {
			return err
		}
		_, err := tx.ExecContext(t.Context(), `UPDATE cuit_monotributo SET punto_venta = 4`)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	pedir("PUT", cuenta+"/cobros", map[string]any{"ver_cobros": true, "sonido_cobros": true, "pin": pinBueno}, http.StatusOK)

	contar := func(q string) (n int) {
		if err := base.Lector().QueryRowContext(t.Context(), q).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	esperarQue(t, "el poller guarda los cobros del falso", func() bool { return contar(`SELECT count(*) FROM cobro_recibido`) == 3 })
	if n := contar(`SELECT count(*) FROM outbox WHERE evento = 'CobroRecibidoFacturacionPedida'`); n != 0 {
		t.Fatalf("eventos antes del cierre = %d; quiero 0", n)
	}

	type grupo struct {
		Cantidad      int   `json:"cantidad"`
		MontoCentavos int64 `json:"monto_centavos"`
	}
	var ids struct {
		SeFacturan struct {
			IDs []int64 `json:"ids"`
		} `json:"se_facturan"`
	}
	var vista struct {
		SeFacturan grupo `json:"se_facturan"`
		ARevisar   grupo `json:"a_revisar"`
	}
	if err := json.Unmarshal(pedir("GET", "/api/cobros-recibidos/cierre-z", nil, http.StatusOK), &vista); err != nil {
		t.Fatal(err)
	}
	cuerpo := pedir("GET", "/api/cobros-recibidos/cierre-z", nil, http.StatusOK)
	if err := json.Unmarshal(cuerpo, &ids); err != nil || len(ids.SeFacturan.IDs) != 2 {
		t.Fatalf("ids = %+v, %v", ids, err)
	}
	// La transferencia y el envío; el cobro con QR es «otro ingreso» y ya estaba a revisar.
	if vista.SeFacturan != (grupo{2, 470_000}) || vista.ARevisar != (grupo{1, 80_000}) {
		t.Fatalf("vista previa = %+v", vista)
	}
	var previa struct {
		Esperado int64 `json:"esperado_efectivo_centavos"`
	}
	if err := json.Unmarshal(pedir("POST", "/api/caja/turno/cierre-z/previa",
		map[string]any{"contado_efectivo_centavos": 2_000_000}, http.StatusOK), &previa); err != nil {
		t.Fatal(err)
	}
	var z struct {
		Facturas struct {
			Pedidas  int   `json:"pedidas"`
			Monto    int64 `json:"monto_centavos"`
			ARevisar int   `json:"a_revisar"`
		} `json:"facturas_de_cobros"`
	}
	if err := json.Unmarshal(pedir("POST", "/api/caja/turno/cierre-z", map[string]any{
		"contado_efectivo_centavos": 2_000_000, "esperado_visto_centavos": previa.Esperado, "cobros_vistos": ids.SeFacturan.IDs[:1]}, http.StatusOK), &z); err != nil {
		t.Fatal(err)
	}
	if z.Facturas.Pedidas != 1 || z.Facturas.ARevisar != 0 {
		t.Fatalf("cierre = %+v", z.Facturas)
	}
	esperarQue(t, "el worker crea la Factura C del que se vio", func() bool {
		return contar(`SELECT count(*) FROM comprobante_fiscal WHERE tipo_cbte = 11 AND cuit = '20123456786'
			AND doc_tipo = 99 AND condicion_iva_receptor = 5 AND estado = 'PendienteCAE'`) == 1
	})

	// «Facturar» el que quedó, con una devolución anotada: 409 con el mismo código de siempre más los motivos.
	if err := base.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		_, err := tx.ExecContext(t.Context(), `UPDATE cobro_recibido SET monto_devuelto_centavos = 100 WHERE id = ?`, ids.SeFacturan.IDs[1])
		return err
	}); err != nil {
		t.Fatal(err)
	}
	var aviso struct {
		Error struct {
			Codigo     string            `json:"codigo"`
			Candidatos []json.RawMessage `json:"candidatos"`
			Motivos    []struct {
				Motivo        string `json:"motivo"`
				Mensaje       string `json:"mensaje"`
				MontoDevuelto int64  `json:"monto_devuelto_centavos"`
			} `json:"motivos"`
		} `json:"error"`
	}
	facturar := "/api/cobros-recibidos/" + strconv.FormatInt(ids.SeFacturan.IDs[1], 10) + "/facturar"
	if err := json.Unmarshal(pedir("POST", facturar, map[string]any{"pin": pinBueno}, http.StatusConflict), &aviso); err != nil {
		t.Fatal(err)
	}
	if e := aviso.Error; e.Codigo != "pago_anotado" || e.Candidatos == nil || len(e.Motivos) != 1 || e.Motivos[0].Motivo != "devuelto" ||
		e.Motivos[0].MontoDevuelto != 100 || e.Motivos[0].Mensaje == "" {
		t.Fatalf("aviso = %+v", e)
	}
	pedir("POST", facturar, map[string]any{"pin": pinBueno, "confirmar": true}, http.StatusOK)
}
