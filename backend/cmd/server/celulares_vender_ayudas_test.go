// Ayudas de las pruebas de T-AND1-02, tanda 4 (vender desde el celular): servidor entero, adaptadores falsos.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"path/filepath"
	"strconv"
	"testing"
)

const (
	codigoVenta = "7799001000028"
	precioVenta = int64(300_000)
)

type venderPC struct {
	catalogoPC
	yerba int64
}

// nuevoVenderPC: turno abierto, «Yerba venta» a $3.000 y los dos celulares. Con conMP, la integración prendida.
func nuevoVenderPC(t *testing.T, conMP bool) venderPC {
	t.Helper()
	v := venderSinTurno(t, conMP)
	v.abrirTurno()
	return v
}

func venderSinTurno(t *testing.T, conMP bool) venderPC {
	t.Helper()
	env, dir := envCelulares(t)
	flags := map[string]any{"stock_control_global": true} // viene apagado; cada producto decide si lo controla
	if conMP {
		flags["mp_integracion_enabled"] = true
	}
	escribirFeaturesCobro(t, env["POS_DIR_CONFIG"], flags)
	v := venderPC{catalogoPC: conCelulares(t, arrancarCelulares(t, env, dir))}
	v.yerba = v.producto("Yerba venta", "NORMAL", precioVenta, 200_000)
	if s, b := v.post("/api/productos/"+itoa(v.yerba)+"/codigos",
		map[string]any{"codigo": codigoVenta, "unidades_por_pack": 1, "precio_pack_centavos": nil}); s != http.StatusCreated {
		t.Fatalf("código = %d %s", s, b)
	}
	return v
}

func (v venderPC) abrirTurno() {
	v.t.Helper()
	if s, b := v.post("/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo)); s != http.StatusCreated {
		v.t.Fatalf("apertura = %d %s", s, b)
	}
}

// escanear suma n yerbas al ticket del celular.
func (c *telefono) escanear(n int) ventaHTTP {
	c.t.Helper()
	s, b := c.pedir("POST", "/api/caja/ticket/escanear", map[string]any{"codigo": codigoVenta, "origen": "lector", "multiplicador": n})
	if s != http.StatusOK {
		c.t.Fatalf("escanear desde el celular = %d %s", s, b)
	}
	return ventaDe(c.t, b)
}

func efectivo(monto, recibido int64) map[string]any {
	return map[string]any{"medio": "EFECTIVO", "monto_centavos": monto, "efectivo_recibido_centavos": recibido}
}

// cobro es lo que manda el celular al cobrar: siempre venta_id y total_centavos.
func cobro(v ventaHTTP, pagos ...map[string]any) map[string]any {
	return map[string]any{"venta_id": v.ID, "total_centavos": v.TotalFinalCentavos, "pagos": pagos}
}

type cobradoHTTP struct {
	Venta struct {
		ID     int64  `json:"id"`
		Estado string `json:"estado"`
	} `json:"venta"`
	VueltoCentavos int64 `json:"vuelto_centavos"`
	Imprimir       bool  `json:"imprimir"`
}

func (c *telefono) cobrar(cuerpo map[string]any) cobradoHTTP {
	c.t.Helper()
	s, b := c.pedir("POST", "/api/caja/ticket/cobrar", cuerpo)
	var r cobradoHTTP
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.Venta.Estado != "Confirmada" {
		c.t.Fatalf("cobrar desde el celular = %d %s", s, b)
	}
	return r
}

type estadoVentaHTTP struct {
	VentaID        int64  `json:"venta_id"`
	NumeroTicket   int64  `json:"numero_ticket"`
	Estado         string `json:"estado"`
	TotalCentavos  int64  `json:"total_centavos"`
	VueltoCentavos int64  `json:"vuelto_centavos"`
	Medio          string `json:"medio"`
}

func (c *telefono) estadoVenta(id int64) estadoVentaHTTP {
	c.t.Helper()
	s, b := c.pedir("GET", fmt.Sprintf("/api/celular/ventas/%d", id), nil)
	var r estadoVentaHTTP
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil || r.VentaID != id {
		c.t.Fatalf("estado de la venta = %d %s; quiero 200", s, b)
	}
	return r
}

// cuentaMP crea en la PC una cuenta conectada al Mercado Pago falso; medio es "qr" o "transferencia".
func (v venderPC) cuentaMP(medio, token string) int64 {
	v.t.Helper()
	id := v.cuentaManual("MP "+medio, medio)
	ruta := "/api/cuentas-cobro/" + strconv.FormatInt(id, 10) + "/mp"
	if s, b := v.post(ruta, map[string]any{"token": token, "pin": pinBueno}); s != http.StatusOK {
		v.t.Fatalf("conectar MP = %d %s", s, b)
	}
	if medio == "qr" {
		if s, b := v.pedir("PUT", ruta+"/caja", map[string]any{"sucursal_id": "S1", "external_pos_id": "CAJA1", "pin": pinBueno}, v.origin); s != http.StatusOK {
			v.t.Fatalf("elegir caja = %d %s", s, b)
		}
	}
	return id
}

func (v venderPC) cuentaManual(nombre, medio string) int64 {
	v.t.Helper()
	if consultar(v.t, v.dir, "SELECT count(*) FROM cuenta_cobro") == 0 {
		if s, b := v.post("/api/cuits", map[string]any{"cuit": "20123456786", "razon_social": "Almacén", "pin": pinBueno}); s != http.StatusCreated {
			v.t.Fatalf("cuit = %d %s", s, b)
		}
	}
	s, b := v.post("/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL", "nombre": nombre,
		"alias": "elmolino.mp", "admite_" + medio: true, "pin": pinBueno})
	var alta struct {
		Cuenta struct {
			ID int64 `json:"id"`
		} `json:"cuenta"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &alta) != nil {
		v.t.Fatalf("cuenta = %d %s", s, b)
	}
	return alta.Cuenta.ID
}

func (v venderPC) impresora() []byte {
	return leerImpresora(filepath.Join(v.dir, "impresora-falsa.bin"))
}
