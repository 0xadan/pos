// RF-10 RN-01 RN-15 RN-16 CP-07 @PC-3 HU-08 (T-PC3-04): PUT /api/caja/ticket/factura (tecla C) y cuit_factura en
// POST /api/caja/ticket/cobrar, bajo servidor.ProtegerOrigen y sesion.Exigir.
//
//	PUT /api/caja/ticket/factura {"facturar":bool} → 200 {"venta":VentaJSON,"cuits":[{"cuit","razon_social"}]}
//	  400 datos_invalidos (sin "facturar"), 401 sin_sesion, 403 Origin ajeno,
//	  409 sin_cuit_facturable, 409 factura_tras_cobro, 409 sin_ticket/datos_invalidos si no hay ticket
//	POST /api/caja/ticket/cobrar {"pagos":[...],"cuit_factura"?:string} → 409 cuit_factura_requerido / cuit_factura_invalido
package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	posservicio "pos/backend/internal/pos/servicio"
	"pos/backend/internal/shared/db"
)

const (
	cuitFacA = "20123456786"
	cuitFacB = "27123456780"
)

type cuitsFalsos []string

func (c cuitsFalsos) CuitsParaFacturar(context.Context, db.Ejecutor) ([]posservicio.CuitFacturable, error) {
	var out []posservicio.CuitFacturable
	for _, x := range c {
		out = append(out, posservicio.CuitFacturable{CUIT: x, RazonSocial: "Almacén " + x})
	}
	return out, nil
}

func (a *cobroAPI) put(ruta, cuerpo string) (int, []byte) {
	return a.hacer("PUT", ruta, &cuerpo, map[string]string{"Origin": "http://" + hostPropio}, true)
}

type respFactura struct {
	Venta struct {
		FacturarManual bool `json:"facturar_manual"`
	} `json:"venta"`
	Cuits []struct {
		CUIT        string `json:"cuit"`
		RazonSocial string `json:"razon_social"`
	} `json:"cuits"`
}

func decodificarFactura(t *testing.T, b []byte) respFactura {
	t.Helper()
	var r respFactura
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("JSON %s: %v", b, err)
	}
	return r
}

// RN-15 / RF-10: C enciende y apaga la marca y devuelve los CUIT aptos.
func TestHTTP_AlternarFactura_EnciendeYApaga(t *testing.T) {
	a := nuevaAPICobro(t, conAPICuitsFacturables(cuitFacA, cuitFacB))
	a.sembrarProducto("Yerba", 250_000, "7790001000011")
	a.escanear("7790001000011")
	st, b := a.put("/api/caja/ticket/factura", `{"facturar":true}`)
	if st != http.StatusOK {
		t.Fatalf("PUT factura = %d %s", st, b)
	}
	r := decodificarFactura(t, b)
	if !r.Venta.FacturarManual || len(r.Cuits) != 2 || r.Cuits[0].CUIT != cuitFacA || r.Cuits[1].CUIT != cuitFacB || r.Cuits[0].RazonSocial == "" {
		t.Fatalf("respuesta = %+v; quiero marca encendida y los dos CUIT", r)
	}
	st, b = a.get("/api/caja/ticket")
	if st != http.StatusOK || !decodificarFactura(t, b).Venta.FacturarManual {
		t.Errorf("GET ticket = %d %s; quiero la marca encendida", st, b)
	}
	if st, b = a.put("/api/caja/ticket/factura", `{"facturar":false}`); st != http.StatusOK || decodificarFactura(t, b).Venta.FacturarManual {
		t.Errorf("apagar = %d %s; quiero marca apagada", st, b)
	}
}

// Datos inválidos, sin sesión, sin ticket, sin CUIT apto y con un cobro abierto.
func TestHTTP_AlternarFactura_Errores(t *testing.T) {
	a := nuevaAPICobro(t, conAPICuitsFacturables(cuitFacA))
	if st, b := a.put("/api/caja/ticket/factura", `{}`); st != http.StatusBadRequest || a.codigoErr(b) != "datos_invalidos" {
		t.Errorf("sin facturar = %d %s; quiero 400 datos_invalidos", st, b)
	}
	if st, b := a.put("/api/caja/ticket/factura", `{"facturar":true}`); st < 400 {
		t.Errorf("sin ticket = %d %s; quiero error", st, b)
	}
	cuerpo := `{"facturar":true}`
	if st, _ := a.hacer("PUT", "/api/caja/ticket/factura", &cuerpo, map[string]string{"Origin": "http://" + hostPropio}, false); st != http.StatusUnauthorized {
		t.Errorf("sin sesión = %d; quiero 401", st)
	}
	if st, _ := a.hacer("PUT", "/api/caja/ticket/factura", &cuerpo, map[string]string{"Origin": "http://otro.example"}, true); st != http.StatusForbidden {
		t.Errorf("Origin ajeno = %d; quiero 403", st)
	}

	sin := nuevaAPICobro(t)
	sin.sembrarProducto("Yerba", 250_000, "7790001000011")
	sin.escanear("7790001000011")
	if st, b := sin.put("/api/caja/ticket/factura", `{"facturar":true}`); st != http.StatusConflict || sin.codigoErr(b) != "sin_cuit_facturable" {
		t.Errorf("sin CUIT apto = %d %s; quiero 409 sin_cuit_facturable", st, b)
	}
}

// RN-16 / dec. 3: con C y efectivo, dos CUIT aptos exigen cuit_factura; uno de la lista cobra; uno ajeno es inválido.
func TestHTTP_Cobrar_CuitFactura(t *testing.T) {
	a := nuevaAPICobro(t, conAPICuitsFacturables(cuitFacA, cuitFacB))
	a.sembrarProducto("Yerba", 250_000, "7790001000011")
	a.escanear("7790001000011")
	if st, b := a.put("/api/caja/ticket/factura", `{"facturar":true}`); st != http.StatusOK {
		t.Fatalf("PUT factura = %d %s", st, b)
	}
	pagos := `"pagos":[{"medio":"EFECTIVO","monto_centavos":250000,"efectivo_recibido_centavos":250000}]`
	if st, b := a.post("/api/caja/ticket/cobrar", `{`+pagos+`}`); st != http.StatusConflict || a.codigoErr(b) != "cuit_factura_requerido" {
		t.Errorf("sin cuit_factura = %d %s; quiero 409 cuit_factura_requerido", st, b)
	}
	if st, b := a.post("/api/caja/ticket/cobrar", `{`+pagos+`,"cuit_factura":"20999999991"}`); st != http.StatusConflict || a.codigoErr(b) != "cuit_factura_invalido" {
		t.Errorf("CUIT ajeno = %d %s; quiero 409 cuit_factura_invalido", st, b)
	}
	if st, b := a.post("/api/caja/ticket/cobrar", `{`+pagos+`,"cuit_factura":"`+cuitFacB+`"}`); st != http.StatusOK {
		t.Fatalf("cobrar con CUIT B = %d %s", st, b)
	}
	var payload string
	if err := a.base.Lector().QueryRowContext(t.Context(), `SELECT payload_json FROM outbox WHERE evento = 'VentaConfirmada'`).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	var p struct {
		Politica       string `json:"politica"`
		FacturarManual bool   `json:"facturar_manual"`
		CuitFactura    string `json:"cuit_factura"`
	}
	_ = json.Unmarshal([]byte(payload), &p)
	if p.Politica != "digitales" || !p.FacturarManual || p.CuitFactura != cuitFacB {
		t.Errorf("payload = %+v; quiero digitales, C y CUIT B", p)
	}
}

// Con un cobro abierto (EsperandoPago) la marca no se toca: «Marcá la factura antes de cobrar.».
func TestHTTP_AlternarFactura_ConCobroAbierto(t *testing.T) {
	a := nuevaAPICobro(t, conAPICuitsFacturables(cuitFacA))
	a.sembrarProducto("Yerba", 250_000, "7790001000011")
	a.escanear("7790001000011")
	if _, err := a.base.Escritor().ExecContext(t.Context(), `UPDATE venta SET estado = 'EsperandoPago' WHERE estado = 'EnCurso'`); err != nil {
		t.Fatal(err)
	}
	st, b := a.put("/api/caja/ticket/factura", `{"facturar":true}`)
	if st != http.StatusConflict || a.codigoErr(b) != "factura_tras_cobro" {
		t.Errorf("con cobro abierto = %d %s; quiero 409 factura_tras_cobro", st, b)
	}
}

// T-PC3-05: sin rubros cargados el CUIT factura todo y sin caché rige el respaldo.
func (cuitsFalsos) RubrosHabilitados(context.Context, db.Ejecutor, string) ([]int64, error) {
	return nil, nil
}

func (cuitsFalsos) CondicionesIVA(context.Context, db.Ejecutor) ([]int, error) { return nil, nil }

// SugerenciaTope: sin topes en este falso (T-PC3-09).
func (cuitsFalsos) SugerenciaTope(context.Context, db.Ejecutor) (posservicio.SugerenciaTope, error) {
	return posservicio.SugerenciaTope{}, nil
}

// RN-04 / CP-07 (corrección C1 de PC-3): marcar o desmarcar la factura con un cliente asignado devuelve la venta con
// el cliente cargado. Antes salía "cliente": null con "cliente_id" puesto y la caja perdía el cliente (fiado con C).
func TestHTTP_AlternarFactura_ConservaCliente(t *testing.T) {
	a := nuevaAPICobro(t, conAPICuitsFacturables(cuitFacA))
	a.sembrarProducto("Yerba", 250_000, "7790001000011")
	a.escanear("7790001000011")
	id := a.crearCliente("Rosa", 5_000_000, 120_000)
	a.asignarCliente(id)
	type ventaConCliente struct {
		Venta struct {
			ClienteID *int64 `json:"cliente_id"`
			Cliente   *struct {
				ID            int64  `json:"id"`
				Nombre        string `json:"nombre"`
				SaldoCentavos int64  `json:"saldo_centavos"`
			} `json:"cliente"`
		} `json:"venta"`
	}
	for _, facturar := range []string{"true", "false"} {
		st, b := a.put("/api/caja/ticket/factura", `{"facturar":`+facturar+`}`)
		if st != http.StatusOK {
			t.Fatalf("PUT factura %s = %d %s", facturar, st, b)
		}
		var r ventaConCliente
		if err := json.Unmarshal(b, &r); err != nil {
			t.Fatalf("JSON %s: %v", b, err)
		}
		if r.Venta.ClienteID == nil || *r.Venta.ClienteID != id || r.Venta.Cliente == nil ||
			r.Venta.Cliente.ID != id || r.Venta.Cliente.Nombre != "Rosa" || r.Venta.Cliente.SaldoCentavos != 120_000 {
			t.Errorf("facturar=%s: venta = %s; quiero cliente_id %d y cliente Rosa con saldo 120000", facturar, b, id)
		}
	}
}
