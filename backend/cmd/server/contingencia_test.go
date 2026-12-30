// RF-95, RN-28, HU-24 @AND-2 (T-AND2-04): pasar a la caja las ventas hechas sin sistema. Servidor entero, adaptadores falsos.
package main

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

const (
	rutaRevisar    = "/api/celular/ventas-sin-sistema/revisar"
	rutaPasar      = "/api/celular/ventas-sin-sistema/pasar"
	rutaPendientes = "/api/celular/ventas-sin-sistema/pendientes"
)

type ventaPasada struct {
	Clave        string `json:"clave"`
	Estado       string `json:"estado"`
	Motivo       string `json:"motivo"`
	VentaID      int64  `json:"venta_id"`
	NumeroTicket int64  `json:"numero_ticket"`
	Unida        bool   `json:"unida"`
	Esperando    bool   `json:"esperando"`
}

type ventaRevisada struct {
	Clave        string `json:"clave"`
	Estado       string `json:"estado"`
	Motivo       string `json:"motivo"`
	SuperaLimite bool   `json:"supera_limite"`
	Exceso       int64  `json:"exceso_centavos"`
	Precios      []struct {
		Descripcion     string `json:"descripcion"`
		CobradoCentavos int64  `json:"cobrado_centavos"`
		ActualCentavos  int64  `json:"actual_centavos"`
	} `json:"precios"`
	EsperaCobro bool `json:"espera_cobro"`
	Cobros      []struct {
		ID int64 `json:"id"`
	} `json:"cobros"`
}

func haceHoras(h float64) time.Time {
	return time.Now().UTC().Add(-time.Duration(h * float64(time.Hour))).Truncate(time.Millisecond)
}

// ventaCel es una yerba cobrada en efectivo sin sistema, a precioCent.
func (v venderPC) ventaCel(clave string, hora time.Time, precioCent int64, cambios map[string]any) map[string]any {
	m := map[string]any{"clave": clave, "hora": db.Fecha(hora), "usuario_id": v.dueno(), "sin_comprobar": true,
		"renglones": []map[string]any{{"tipo": "PRODUCTO", "producto_id": v.yerba, "descripcion": "Yerba venta", "cantidad_milesimas": 1000,
			"unidades_por_pack": 1, "precio_unitario_centavos": precioCent, "importe_centavos": precioCent}},
		"total_centavos": precioCent, "medio": "EFECTIVO", "recibido_centavos": precioCent}
	for k, x := range cambios {
		if x == nil {
			delete(m, k)
		} else {
			m[k] = x
		}
	}
	return m
}

func digital(medio string, cuenta int64) map[string]any {
	m := map[string]any{"medio": medio, "cuenta_cobro_id": cuenta, "recibido_centavos": nil}
	if medio == "TARJETA" {
		m["marca"], m["cuotas"] = "Visa", 1
	}
	return m
}

func lote(ventas ...map[string]any) map[string]any { return map[string]any{"ventas": ventas} }

func (c *telefono) pasar(cuerpo map[string]any) []ventaPasada {
	c.t.Helper()
	s, b := c.pedir("POST", rutaPasar, cuerpo)
	var r struct {
		Ventas []ventaPasada `json:"ventas"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
		c.t.Fatalf("pasar = %d %s", s, b)
	}
	return r.Ventas
}

func (c *telefono) revisar(cuerpo map[string]any) (bool, []ventaRevisada) {
	c.t.Helper()
	s, b := c.pedir("POST", rutaRevisar, cuerpo)
	var r struct {
		PidePIN bool            `json:"pide_pin"`
		Ventas  []ventaRevisada `json:"ventas"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
		c.t.Fatalf("revisar = %d %s", s, b)
	}
	return r.PidePIN, r.Ventas
}

func quiereEstados(t *testing.T, r []ventaPasada, estados ...string) {
	t.Helper()
	if len(r) != len(estados) {
		t.Fatalf("respuesta = %+v; quiero %d ventas", r, len(estados))
	}
	for i, e := range estados {
		if r[i].Estado != e {
			t.Fatalf("venta %d = %+v; quiero %s", i, r[i], e)
		}
	}
}

// CP-109, CP-110, HU-24: entra a la hora y al precio cobrados; pasarla de nuevo no duplica nada.
func TestSinSistema_PasaUnaSolaVez(t *testing.T) {
	v := nuevoVenderPC(t, false)
	ejecutar(t, v.dir, "UPDATE producto SET controla_stock = 1 WHERE id = ?", v.yerba)
	stock := consultar(t, v.dir, "SELECT stock_milesimas FROM producto WHERE id = ?", v.yerba)
	hora := haceHoras(2)
	l := lote(v.ventaCel("k-1", hora, 190_000, map[string]any{"recibido_centavos": 200_000}))

	_, rev := v.duenoTel.revisar(l)
	if len(rev) != 1 || rev[0].Estado != "lista" || len(rev[0].Precios) != 1 || rev[0].Precios[0].CobradoCentavos != 190_000 || rev[0].Precios[0].ActualCentavos != precioVenta {
		t.Fatalf("revisar = %+v; quiero el aviso de precio 190.000 → 300.000", rev)
	}
	if n := consultar(t, v.dir, "SELECT count(*) FROM venta"); n != 0 {
		t.Fatalf("revisar escribió %d ventas", n)
	}
	r := v.duenoTel.pasar(l)
	quiereEstados(t, r, "pasada")
	otra := v.duenoTel.pasar(l)
	quiereEstados(t, otra, "ya_pasada")
	if otra[0].VentaID != r[0].VentaID || otra[0].NumeroTicket != r[0].NumeroTicket {
		t.Errorf("la segunda vez = %+v; quiero la misma venta %+v", otra[0], r[0])
	}
	if got := texto(t, v.dir, "SELECT fecha_hora || estado || origen FROM venta WHERE clave_contingencia = 'k-1'"); got != db.Fecha(hora)+"ConfirmadaCONTINGENCIA" {
		t.Errorf("venta = %s", got)
	}
	for q, quiero := range map[string]int{
		"SELECT count(*) FROM venta":                     1,
		"SELECT total_final_centavos FROM venta":         190_000,
		"SELECT vuelto_centavos FROM pago":               10_000,
		"SELECT costo_unitario_centavos FROM item_venta": 200_000,
		"SELECT count(*) FROM pago":                      1,
		"SELECT sin_comprobar FROM venta_contingencia":   1,
		"SELECT count(*) FROM comprobante_fiscal":        0,
		"SELECT count(*) FROM outbox WHERE evento IN ('CajonAperturaPedida','TicketImpresionPedida')":              0,
		"SELECT count(*) FROM log_auditoria WHERE accion = 'VENTAS_CONTINGENCIA_PASADAS'":                          1,
		"SELECT json_extract(detalle_json,'$.total_centavos') FROM log_auditoria WHERE accion LIKE 'VENTAS_CONT%'": 190_000,
	} {
		if n := consultar(t, v.dir, q); n != quiero {
			t.Errorf("%s = %d; quiero %d", q, n, quiero)
		}
	}
	if n := consultar(t, v.dir, "SELECT stock_milesimas FROM producto WHERE id = ?", v.yerba); n != stock-1000 {
		t.Errorf("stock = %d; quiero %d (una sola vez)", n, stock-1000)
	}

	// La misma clave con otro total no pisa ni entra.
	cambiada := v.duenoTel.pasar(lote(v.ventaCel("k-1", hora, 180_000, nil)))
	quiereEstados(t, cambiada, "rechazada")
	if cambiada[0].Motivo == "" || consultar(t, v.dir, "SELECT count(*) FROM venta") != 1 {
		t.Errorf("la misma clave con otros datos = %+v", cambiada)
	}
}

// CP-112: con un Cajero, sin el PIN del Dueño no entra nada.
func TestSinSistema_CajeroPidePIN(t *testing.T) {
	v := nuevoVenderPC(t, false)
	l := lote(v.ventaCel("k-1", haceHoras(1), precioVenta, nil))
	if pide, _ := v.anaTel.revisar(l); !pide {
		t.Error("revisar con Ana no dice que pide el PIN")
	}
	if pide, _ := v.duenoTel.revisar(l); pide {
		t.Error("revisar con el Dueño dice que pide el PIN")
	}
	s, b := v.anaTel.pedir("POST", rutaPasar, l)
	quiereError(t, "sin PIN", s, b, http.StatusConflict, "pin_requerido", "")
	l["pin"] = "9999"
	s, b = v.anaTel.pedir("POST", rutaPasar, l)
	quiereError(t, "PIN malo", s, b, http.StatusForbidden, "pin_incorrecto", "")
	if n := consultar(t, v.dir, "SELECT count(*) FROM venta"); n != 0 {
		t.Fatalf("sin el PIN entraron %d ventas", n)
	}
	l["pin"] = pinBueno
	quiereEstados(t, v.anaTel.pasar(l), "pasada")
	if n := consultar(t, v.dir, "SELECT count(*) FROM venta_contingencia WHERE pasada_por <> autorizado_por AND autorizado_por = ?", v.dueno()); n != 1 {
		t.Error("no quedó quién la pasó y quién la autorizó")
	}
}

// RN-28: una venta que no cierra se rechaza sola; las demás entran. Sin turno abierto no entra ninguna.
func TestSinSistema_UnaMalaNoFrenaElResto(t *testing.T) {
	v := venderSinTurno(t, false)
	buena, mala := v.ventaCel("k-1", haceHoras(3), precioVenta, nil), v.ventaCel("k-2", haceHoras(2), precioVenta, map[string]any{"total_centavos": 1})
	sinProducto := v.ventaCel("k-3", haceHoras(1), precioVenta, nil)
	sinProducto["renglones"].([]map[string]any)[0]["producto_id"] = 99999
	s, b := v.duenoTel.pedir("POST", rutaPasar, lote(buena))
	quiereError(t, "sin turno", s, b, http.StatusConflict, "sin_turno", "")
	v.abrirTurno()
	r := v.duenoTel.pasar(lote(mala, buena, sinProducto, buena))
	quiereEstados(t, r, "rechazada", "pasada", "rechazada", "ya_pasada")
	if n := consultar(t, v.dir, "SELECT count(*) FROM venta"); n != 1 {
		t.Errorf("ventas = %d; quiero 1", n)
	}
	s, b = v.duenoTel.pedir("POST", rutaPasar, lote())
	quiereError(t, "vacío", s, b, http.StatusBadRequest, "datos_invalidos", "")
}

// CP-123, RN-28.4: el fiado entra con la fecha de la venta aunque supere el límite o el cliente esté de baja; el producto
// dado de baja, con su nombre y su precio.
func TestSinSistema_FiadoYBajas(t *testing.T) {
	v := nuevoVenderPC(t, false)
	s, b := v.post("/api/clientes", map[string]any{"nombre": "Rosa", "limite_centavos": 200_000, "pin": pinBueno})
	if s != http.StatusCreated {
		t.Fatalf("cliente = %d %s", s, b)
	}
	cliente := consultar(t, v.dir, "SELECT id FROM cliente WHERE nombre = 'Rosa'")
	ejecutar(t, v.dir, "UPDATE cliente SET activo = 0, deleted_at = updated_at WHERE id = ?", cliente)
	ejecutar(t, v.dir, "UPDATE producto SET activo = 0, deleted_at = updated_at WHERE id = ?", v.yerba)
	hora := haceHoras(4)
	l := lote(v.ventaCel("k-1", hora, 500_000, map[string]any{"medio": "FIADO", "cliente_id": cliente, "recibido_centavos": nil}))
	if _, rev := v.anaTel.revisar(l); !rev[0].SuperaLimite || rev[0].Exceso != 300_000 || rev[0].Estado != "lista" {
		t.Errorf("revisar = %+v; quiero que supere el límite", rev)
	}
	l["pin"] = pinBueno
	quiereEstados(t, v.anaTel.pasar(l), "pasada")
	if got := texto(t, v.dir, "SELECT fecha_hora FROM movimiento_cc WHERE tipo = 'CARGO'"); got != db.Fecha(hora) {
		t.Errorf("fecha del cargo = %s; quiero %s", got, db.Fecha(hora))
	}
	for q, quiero := range map[string]int{
		"SELECT monto_centavos FROM movimiento_cc WHERE tipo = 'CARGO'":          500_000,
		"SELECT count(*) FROM log_auditoria WHERE accion = 'FIADO_SOBRE_LIMITE'": 1,
		"SELECT count(*) FROM comprobante_fiscal":                                0,
	} {
		if n := consultar(t, v.dir, q); n != quiero {
			t.Errorf("%s = %d; quiero %d", q, n, quiero)
		}
	}
}

// CP-123: un límite en cero es «sin límite», igual que al fiar en la caja.
func TestSinSistema_FiadoSinLimite(t *testing.T) {
	v := nuevoVenderPC(t, false)
	if s, b := v.post("/api/clientes", map[string]any{"nombre": "Rosa", "limite_centavos": 0, "pin": pinBueno}); s != http.StatusCreated {
		t.Fatalf("cliente = %d %s", s, b)
	}
	cliente := consultar(t, v.dir, "SELECT id FROM cliente WHERE nombre = 'Rosa'")
	ejecutar(t, v.dir, "UPDATE cliente SET limite_centavos = 0 WHERE id = ?", cliente)
	l := lote(v.ventaCel("k-1", haceHoras(1), 500_000, map[string]any{"medio": "FIADO", "cliente_id": cliente, "recibido_centavos": nil}))
	if _, rev := v.anaTel.revisar(l); rev[0].SuperaLimite {
		t.Error("sin límite no puede superarlo")
	}
	l["pin"] = pinBueno
	quiereEstados(t, v.anaTel.pasar(l), "pasada")
	if n := consultar(t, v.dir, "SELECT count(*) FROM log_auditoria WHERE accion = 'FIADO_SOBRE_LIMITE'"); n != 0 {
		t.Errorf("auditoría de límite = %d; quiero 0", n)
	}
}
