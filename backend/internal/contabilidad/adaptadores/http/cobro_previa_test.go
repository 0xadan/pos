// RF-21 RN-01 (T-NUE-41): GET /api/clientes/{id}/cobro-previa adelanta la imputación sin escribir nada.
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

type previaJSON struct {
	Debe       int64 `json:"debe_centavos"`
	VaADeber   int64 `json:"va_a_deber_centavos"`
	AFavor     int64 `json:"a_favor_centavos"`
	Facturable int64 `json:"facturable_centavos"`
	Filas      []struct {
		Debia int64 `json:"debia_centavos"`
		Paga  int64 `json:"paga_centavos"`
		Queda int64 `json:"queda_centavos"`
	} `json:"filas"`
}

func TestHTTP_CobroPrevia(t *testing.T) {
	a := nuevaAPIDigital(t)
	previa := func(q string) previaJSON {
		t.Helper()
		var p previaJSON
		r := a.get(fmt.Sprintf("/api/clientes/%d/cobro-previa?%s", a.cliente, q)).quiere(t, http.StatusOK)
		if err := json.Unmarshal(r.cuerpo, &p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	deuda := previa("monto=1").Debe
	if deuda <= 0 {
		t.Fatalf("deuda = %d", deuda)
	}
	antes := a.contar(`SELECT count(*) FROM imputacion_cc`)

	p := previa("monto=300000")
	var paga, debia int64
	for _, f := range p.Filas {
		paga += f.Paga
		debia += f.Debia
		if f.Queda != f.Debia-f.Paga {
			t.Errorf("fila = %+v", f)
		}
	}
	if paga != 300000 || debia != deuda || p.VaADeber != deuda-300000 || p.AFavor != 0 || p.Facturable != 0 {
		t.Errorf("previa = %+v (deuda %d)", p, deuda)
	}
	if q := previa("monto=300000&medio=QR"); q.Facturable <= 0 {
		t.Errorf("por QR tiene que haber algo facturable: %+v", q)
	}
	if q := previa(fmt.Sprintf("monto=%d", deuda+500)); q.AFavor != 500 || q.VaADeber != 0 {
		t.Errorf("de más = %+v", q)
	}
	if n := a.contar(`SELECT count(*) FROM imputacion_cc`); n != antes {
		t.Error("la vista previa no escribe nada")
	}
	a.get(fmt.Sprintf("/api/clientes/%d/cobro-previa?monto=0", a.cliente)).quiere(t, http.StatusBadRequest)
	a.get("/api/clientes/99999/cobro-previa?monto=1").quiere(t, http.StatusNotFound)
}
