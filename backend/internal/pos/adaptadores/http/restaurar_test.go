package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

// RF-02, RN-21: deshacer el último renglón quitado mientras el ticket siga como quedó.
func TestHTTP_RestaurarRenglon(t *testing.T) {
	a := nuevaAPI(t, true)
	a.sembrarProducto("Galletitas", 80_000, "7790005000001")
	a.sembrarProducto("Coca-Cola 2.25L", 150_000, "7790895000997")
	ticket := func(r respuesta) ventaEsperaJSON {
		var cuerpo struct {
			Venta ventaEsperaJSON `json:"venta"`
		}
		if err := json.Unmarshal(r.cuerpo, &cuerpo); err != nil {
			t.Fatalf("%v (%s)", err, r.cuerpo)
		}
		return cuerpo.Venta
	}
	escanear := func(cod string) ventaEsperaJSON {
		a.post("/api/caja/ticket/escanear", `{"codigo":"`+cod+`","origen":"lector"}`).quiere(t, http.StatusOK)
		return ticket(a.get("/api/caja/ticket").quiere(t, http.StatusOK))
	}
	escanear("7790005000001")
	v := escanear("7790005000001")
	item := v.Items[0].ID
	supr := fmt.Sprintf("/api/caja/ticket/items/%d/supr", item)
	restaurar := fmt.Sprintf("/api/ventas/%d/items/%d/restaurar", v.ID, item)
	sinDeshacer := func(cuando string) {
		if cod := a.post(restaurar, "").quiere(t, http.StatusConflict).codigoError(t); cod != "sin_deshacer" {
			t.Errorf("%s: %s", cuando, cod)
		}
	}
	sinDeshacer("sin haber quitado nada")

	// Una unidad, y después la línea entera: deshacer vuelve un solo paso.
	for _, quiero := range []int64{2000, 1000} {
		a.post(supr, "").quiere(t, http.StatusOK)
		got := ticket(a.post(restaurar, "").quiere(t, http.StatusOK))
		if len(got.Items) != 1 || got.Items[0].CantidadMilesimas != quiero || got.TotalFinalCentavos != quiero*80 {
			t.Errorf("restaurado = %+v; quiero %d", got, quiero)
		}
		sinDeshacer("dos veces")
		if quiero == 2000 {
			a.post(supr, "").quiere(t, http.StatusOK)
		}
	}

	a.post(supr, "").quiere(t, http.StatusOK)
	escanear("7790895000997")
	sinDeshacer("después de agregar otro producto")

	var n int
	if err := a.base.Escritor().QueryRowContext(t.Context(),
		`SELECT count(*) FROM log_auditoria WHERE accion = 'ITEM_RESTAURADO' AND entidad_id = ?`, item).Scan(&n); err != nil || n != 2 {
		t.Errorf("auditoría = %d, %v", n, err)
	}
}

// RF-10, RF-21, RN-04, RN-09: vaciar el ticket suelta la factura, el cliente, la nota y el documento que quedó de un
// cobro cancelado (el siguiente no los hereda) y «Deshacer» los devuelve, sin pisar lo que ya se le puso al ticket
// vacío. Si ya se eligió otro cliente, el documento del anterior no vuelve.
func TestHTTP_VaciarTicketSueltaFacturaClienteYNota(t *testing.T) {
	a := nuevaAPICobro(t, conAPICuitsFacturables(cuitFacA))
	a.sembrarProducto("Yerba", 250_000, "7790001000011")
	a.sembrarProducto("Coca", 150_000, "7790895000997")
	rosa := a.crearCliente("Rosa", 5_000_000, 0)
	juan := a.crearCliente("Juan", 5_000_000, 0)
	type ticket struct {
		ID        int64   `json:"id"`
		Facturar  bool    `json:"facturar_manual"`
		ClienteID *int64  `json:"cliente_id"`
		Nota      *string `json:"nota"`
		Cliente   *struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
		Items []struct {
			ID int64 `json:"id"`
		} `json:"items"`
	}
	leer := func(st int, b []byte) ticket {
		t.Helper()
		var r struct {
			Venta ticket `json:"venta"`
		}
		if err := json.Unmarshal(b, &r); err != nil || st != http.StatusOK {
			t.Fatalf("respuesta = %d %s (%v)", st, b, err)
		}
		return r.Venta
	}
	quiero := func(cuando string, v ticket, facturar bool, cliente int64, nota string) {
		t.Helper()
		var id, idFicha int64
		if v.ClienteID != nil {
			id = *v.ClienteID
		}
		if v.Cliente != nil {
			idFicha = v.Cliente.ID
		}
		var n string
		if v.Nota != nil {
			n = *v.Nota
		}
		if v.Facturar != facturar || id != cliente || idFicha != cliente || n != nota {
			t.Errorf("%s: factura %v, cliente %d (ficha %d), nota %q; quiero %v, %d, %q", cuando, v.Facturar, id, idFicha, n, facturar, cliente, nota)
		}
	}
	supr := func(id int64) ticket { return leer(a.post(fmt.Sprintf("/api/caja/ticket/items/%d/supr", id), "")) }
	const dni = "27999888"
	documento := func(cuando, nro string) {
		t.Helper()
		var got string
		if r := a.aptitud().Fijado; r != nil {
			got = r.DocNro
		}
		if got != nro {
			t.Errorf("%s: documento %q; quiero %q", cuando, got, nro)
		}
	}

	a.escanear("7790001000011")
	a.escanear("7790895000997")
	a.asignarCliente(rosa)
	v := leer(a.put("/api/caja/ticket/factura", `{"facturar":true}`))
	leer(a.put(fmt.Sprintf("/api/ventas/%d/nota", v.ID), `{"nota":"Envolver"}`))
	a.sql(`UPDATE venta SET receptor_doc_tipo = 96, receptor_doc_nro = ?, receptor_condicion_iva = 5 WHERE id = ?`, dni, v.ID)
	yerba, coca := v.Items[0].ID, v.Items[1].ID
	restaurar := fmt.Sprintf("/api/ventas/%d/items/%d/restaurar", v.ID, coca)

	quiero("queda un renglón", supr(yerba), true, rosa, "Envolver")
	documento("queda un renglón", dni)
	quiero("vaciado", supr(coca), false, 0, "")
	quiero("vaciado, en la base", leer(a.get("/api/caja/ticket")), false, 0, "")
	documento("vaciado", "")

	quiero("deshecho", leer(a.post(restaurar, "")), true, rosa, "Envolver")
	quiero("deshecho, en la base", leer(a.get("/api/caja/ticket")), true, rosa, "Envolver")
	documento("deshecho", dni)

	supr(coca)
	a.asignarCliente(juan)
	quiero("deshecho con otro cliente ya elegido", leer(a.post(restaurar, "")), true, juan, "Envolver")
	documento("deshecho con otro cliente ya elegido", "")

	supr(coca)
	a.escanear("7790001000011")
	quiero("el siguiente cliente", leer(a.get("/api/caja/ticket")), false, 0, "")
}

// RF-02, RN-21: quitar el renglón entero (la X) es un solo paso: se audita una vez y «Deshacer» devuelve todas
// las unidades con su descuento.
func TestHTTP_QuitarRenglonEnteroYDeshacer(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Coca", 150_000, "7790895000997")
	a.sembrarProducto("Yerba", 250_000, "7790001000011")
	leer := func(st int, b []byte) ventaEsperaJSON {
		t.Helper()
		var r struct {
			Venta ventaEsperaJSON `json:"venta"`
		}
		if err := json.Unmarshal(b, &r); err != nil || st != http.StatusOK {
			t.Fatalf("respuesta = %d %s (%v)", st, b, err)
		}
		return r.Venta
	}
	for range 3 {
		a.escanear("7790895000997")
	}
	v := leer(a.get("/api/caja/ticket"))
	coca := v.Items[0].ID
	quitar := fmt.Sprintf("/api/caja/ticket/items/%d/quitar", coca)
	restaurar := fmt.Sprintf("/api/ventas/%d/items/%d/restaurar", v.ID, coca)
	auditados := func(quiero int) {
		t.Helper()
		var n int
		if err := a.base.Escritor().QueryRowContext(t.Context(), `SELECT count(*) FROM log_auditoria
			WHERE accion = 'ITEM_BORRADO' AND entidad_id = ? AND json_extract(detalle_json, '$.cantidad_anterior_milesimas') = 3000
			AND json_extract(detalle_json, '$.cantidad_nueva_milesimas') = 0`, coca).Scan(&n); err != nil || n != quiero {
			t.Errorf("auditoría = %d, %v; quiero %d", n, err, quiero)
		}
	}

	if got := leer(a.post(quitar, "")); len(got.Items) != 0 || got.TotalFinalCentavos != 0 {
		t.Errorf("quitado = %+v", got)
	}
	auditados(1)
	if got := leer(a.post(restaurar, "")); len(got.Items) != 1 || got.Items[0].CantidadMilesimas != 3000 || got.TotalFinalCentavos != 450_000 {
		t.Errorf("restaurado = %+v; quiero 3 unidades y 450000", got)
	}

	// Con un descuento en el renglón y otro producto en el ticket.
	a.escanear("7790001000011")
	leer(a.post("/api/caja/ticket/ajustes", fmt.Sprintf(`{"tipo":"DESCUENTO","alcance":"ITEM","item_id":%d,"modo":"IMPORTE","valor":50000,"pin":"%s"}`, coca, pinHTTPPrueba)))
	if got := leer(a.post(quitar, "")); len(got.Items) != 1 || got.TotalFinalCentavos != 250_000 {
		t.Errorf("quitado con descuento = %+v; quiero solo la yerba", got)
	}
	auditados(2)
	leer(a.post(restaurar, ""))
	if got := leer(a.get("/api/caja/ticket")); len(got.Items) != 3 || got.Items[0].CantidadMilesimas != 3000 || got.TotalFinalCentavos != 650_000 {
		t.Errorf("restaurado con descuento, en la base = %+v; quiero 650000", got)
	}

	leer(a.post(quitar, ""))
	if st, b := a.post(quitar, ""); st != http.StatusNotFound || a.codigoErr(b) != "no_existe" {
		t.Errorf("quitar dos veces = %d %s; quiero 404 no_existe", st, b)
	}
}
