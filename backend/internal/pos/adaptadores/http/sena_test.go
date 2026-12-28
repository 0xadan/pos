package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

type ticketSena struct {
	ID        int64   `json:"id"`
	Sena      *string `json:"sena"`
	Nota      *string `json:"nota"`
	FechaHora string  `json:"fecha_hora"`
	Items     []struct {
		ID int64 `json:"id"`
	} `json:"items"`
}

func (v ticketSena) texto() string {
	if v.Sena == nil {
		return ""
	}
	return *v.Sena
}

// leerSena exige 200 y lee la venta de campo ("venta" o "pausada").
func leerSena(t *testing.T, campo string, st int, b []byte) ticketSena {
	t.Helper()
	var r map[string]json.RawMessage
	var v ticketSena
	if err := json.Unmarshal(b, &r); err != nil || st != http.StatusOK {
		t.Fatalf("respuesta = %d %s (%v)", st, b, err)
	}
	if err := json.Unmarshal(r[campo], &v); err != nil {
		t.Fatalf("%s = %s (%v)", campo, b, err)
	}
	return v
}

// RF-02 CP-98 (propuesta 0138): la seña se pone en el ticket abierto o en uno en espera, se ve en la lista, va y
// vuelve con el ticket, tiene hasta 30 letras y no mueve el lugar del ticket en la lista.
func TestHTTP_SenaDelTicketEnEspera(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Yerba", 250_000, "7790001000011")
	poner := func(id int64, texto string) (int, []byte) {
		return a.put(fmt.Sprintf("/api/ventas/%d/sena", id), fmt.Sprintf(`{"sena":%q}`, texto))
	}
	guardar := func() ticketSena {
		st, b := a.post("/api/caja/ticket/espera", "")
		return leerSena(t, "pausada", st, b)
	}
	retomar := func(id int64) ticketSena {
		st, b := a.post(fmt.Sprintf("/api/caja/espera/%d/retomar", id), "")
		return leerSena(t, "venta", st, b)
	}
	falla := func(caso string, st int, b []byte, quieroSt int, quiero string) {
		t.Helper()
		if st != quieroSt || a.codigoErr(b) != quiero {
			t.Errorf("%s = %d %s; quiero %d %s", caso, st, b, quieroSt, quiero)
		}
	}
	enLista := func() ticketSena {
		t.Helper()
		st, b := a.get("/api/caja/espera")
		var r struct {
			Tickets []ticketSena `json:"tickets"`
		}
		if err := json.Unmarshal(b, &r); err != nil || st != http.StatusOK || len(r.Tickets) != 1 {
			t.Fatalf("lista = %d %s (%v)", st, b, err)
		}
		return r.Tickets[0]
	}

	// En el ticket abierto: se escribe y después se guarda en espera.
	a.escanear("7790001000011")
	st, b := a.get("/api/caja/ticket")
	v := leerSena(t, "venta", st, b)
	st, b = poner(v.ID, "  campera \n roja ")
	if got := leerSena(t, "venta", st, b); got.texto() != "campera roja" || got.Nota != nil {
		t.Errorf("seña del abierto = %q, nota %v", got.texto(), got.Nota)
	}
	guardado := guardar()
	if guardado.texto() != "campera roja" {
		t.Errorf("guardado sin su seña: %q", guardado.texto())
	}

	// En uno ya guardado: sigue en espera, en el mismo lugar.
	largo := strings.Repeat("ñ", 30)
	st, b = poner(v.ID, largo)
	leerSena(t, "venta", st, b)
	if got := enLista(); got.texto() != largo || got.FechaHora != guardado.FechaHora {
		t.Errorf("en la lista = %q de las %s; quiero la seña nueva y la hora %s", got.texto(), got.FechaHora, guardado.FechaHora)
	}
	st, b = poner(v.ID, largo+"x")
	falla("31 letras", st, b, http.StatusBadRequest, "datos_invalidos")
	st, b = poner(v.ID, "corta\x01m")
	falla("carácter de control", st, b, http.StatusBadRequest, "datos_invalidos")
	st, b = a.put(fmt.Sprintf("/api/ventas/%d/sena", v.ID), `{"sena":`)
	falla("JSON cortado", st, b, http.StatusBadRequest, "datos_invalidos")
	st, b = a.put("/api/ventas/x/sena", `{"sena":"x"}`)
	falla("id inválido", st, b, http.StatusBadRequest, "datos_invalidos")
	st, b = poner(9999, "x")
	falla("inexistente", st, b, http.StatusNotFound, "no_existe")
	if got := enLista(); got.texto() != largo {
		t.Errorf("un rechazo cambió la seña: %q", got.texto())
	}
	if got := retomar(v.ID); got.texto() != largo {
		t.Errorf("retomado sin su seña: %q", got.texto())
	}

	// Descartarlo y deshacer: la copia lleva la seña; el descartado ya no se toca.
	guardar()
	if st, b := a.post(fmt.Sprintf("/api/ventas/%d/descartar", v.ID), `{"motivo":"otro"}`); st != http.StatusNoContent {
		t.Fatalf("descartar = %d %s", st, b)
	}
	st, b = poner(v.ID, "tarde")
	falla("descartado", st, b, http.StatusConflict, "transicion_invalida")
	st, b = a.post(fmt.Sprintf("/api/ventas/%d/recuperar", v.ID), "")
	n := leerSena(t, "venta", st, b)
	if n.ID == v.ID || n.texto() != largo {
		t.Errorf("recuperado = %d con seña %q", n.ID, n.texto())
	}

	// Vacía la quita.
	st, b = poner(n.ID, "  ")
	if got := leerSena(t, "venta", st, b); got.Sena != nil {
		t.Errorf("borrar = %q", got.texto())
	}
}

// RF-02 (propuesta 0138): vaciar el ticket suelta la seña y «Deshacer» la devuelve, como la nota (propuesta 0079, D3).
func TestHTTP_VaciarTicketSueltaLaSena(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Yerba", 250_000, "7790001000011")
	a.escanear("7790001000011")
	leer := func(st int, b []byte) ticketSena { t.Helper(); return leerSena(t, "venta", st, b) }
	v := leer(a.get("/api/caja/ticket"))
	leer(a.put(fmt.Sprintf("/api/ventas/%d/sena", v.ID), `{"sena":"campera roja"}`))

	leer(a.post(fmt.Sprintf("/api/caja/ticket/items/%d/supr", v.Items[0].ID), ""))
	if got := leer(a.get("/api/caja/ticket")); got.Sena != nil {
		t.Errorf("vaciado con seña %q", got.texto())
	}
	leer(a.post(fmt.Sprintf("/api/ventas/%d/items/%d/restaurar", v.ID, v.Items[0].ID), ""))
	if got := leer(a.get("/api/caja/ticket")); got.texto() != "campera roja" {
		t.Errorf("deshecho con seña %q", got.texto())
	}
}

// RF-02, RF-05 (propuesta 0138): con un cobro abierto la seña del ticket contesta lo mismo que F3; la de otro ticket
// en espera se puede poner igual, porque no toca el cobro. Sin turno no se puede.
func TestHTTP_SenaConCobroAbiertoYSinTurno(t *testing.T) {
	a := nuevaAPICobro(t)
	a.sembrarProducto("Yerba", 250_000, "7790001000011")
	abierto := func() ticketSena {
		a.escanear("7790001000011")
		st, b := a.get("/api/caja/ticket")
		return leerSena(t, "venta", st, b)
	}
	otro := abierto()
	a.post("/api/caja/ticket/espera", "")
	v := abierto()
	a.sql(`UPDATE venta SET estado = 'EsperandoPago' WHERE id = ?`, v.ID)

	stF3, bF3 := a.post("/api/caja/ticket/espera", "")
	st, b := a.put(fmt.Sprintf("/api/ventas/%d/sena", v.ID), `{"sena":"x"}`)
	if st != http.StatusConflict || st != stF3 || a.codigoErr(b) != a.codigoErr(bF3) {
		t.Errorf("seña en un cobro = %d %s; F3 = %d %s", st, b, stF3, bF3)
	}
	st, b = a.put(fmt.Sprintf("/api/ventas/%d/sena", otro.ID), `{"sena":"fue a buscar pan"}`)
	if got := leerSena(t, "venta", st, b); got.texto() != "fue a buscar pan" {
		t.Errorf("otro ticket = %q", got.texto())
	}

	sin := nuevaAPICobro(t, conAPISinTurno())
	if st, b := sin.put("/api/ventas/1/sena", `{"sena":"x"}`); st != http.StatusConflict || sin.codigoErr(b) != "sin_turno" {
		t.Errorf("sin turno = %d %s", st, b)
	}
}
