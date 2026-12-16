// T-PC6-11 (pruebas de fallas): ayudas compartidas por las pruebas de fallas (en proceso y de subproceso).
// Nada real: CUIT, PV y certificado de prueba, adaptadores falsos.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"pos/backend/internal/fiscal/certprueba"
	"pos/backend/internal/shared/registro"
)

const cuitFallas = "20123456786"

// llamador es un cliente HTTP que no llama a t.Fatal: sirve desde goroutinas y cuando el servidor puede estar muerto.
type llamador struct {
	addr   string
	cookie registro.Secreto
	hc     *http.Client
}

func nuevoLlamador(addr string, cookie registro.Secreto) llamador {
	return llamador{addr: addr, cookie: cookie, hc: &http.Client{Timeout: 20 * time.Second}}
}

func (l llamador) hacer(metodo, ruta string, cuerpo any) (int, []byte, error) {
	var r io.Reader
	if cuerpo != nil {
		b, err := json.Marshal(cuerpo)
		if err != nil {
			return 0, nil, err
		}
		r = bytes.NewReader(b)
	}
	req, err := http.NewRequest(metodo, "http://"+l.addr+ruta, r)
	if err != nil {
		return 0, nil, err
	}
	if cuerpo != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Origin", "http://"+l.addr)
	if l.cookie != "" {
		req.AddCookie(&http.Cookie{Name: "pos_sesion", Value: string(l.cookie)})
	}
	resp, err := l.hc.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, b, nil
}

// debe hace el pedido y exige el estado esperado.
func (l llamador) debe(t *testing.T, quiero int, metodo, ruta string, cuerpo any) []byte {
	t.Helper()
	s, b, err := l.hacer(metodo, ruta, cuerpo)
	if err != nil {
		t.Fatalf("%s %s: %v", metodo, ruta, err)
	}
	if s != quiero {
		t.Fatalf("%s %s = %d %s; quiero %d", metodo, ruta, s, b, quiero)
	}
	return b
}

func (l llamador) cliente(t *testing.T) clienteAPI {
	return clienteAPI{t: t, addr: l.addr, client: &http.Client{Timeout: 10 * time.Second}, cookie: l.cookie}
}

// codigoError extrae error.codigo de un cuerpo de error.
func codigoError(b []byte) string {
	var e struct {
		Error struct {
			Codigo string `json:"codigo"`
		} `json:"error"`
	}
	_ = json.Unmarshal(b, &e)
	return e.Error.Codigo
}

// prepararCuentaFiscal deja un CUIT con PV 1 y certificado de prueba, y una cuenta de cobro MANUAL de ese CUIT
// (QR y tarjeta). Devuelve el id de la cuenta. Mismo armado que la jornada StarPOS (jornada_starpos_test.go).
func prepararCuentaFiscal(t *testing.T, l llamador) int64 {
	t.Helper()
	l.debe(t, http.StatusCreated, "POST", "/api/cuits", map[string]any{"cuit": cuitFallas, "razon_social": "Almacén Fallas", "pin": pinBueno})
	l.debe(t, http.StatusOK, "PUT", "/api/fiscal/cuits/"+cuitFallas, map[string]any{
		"domicilio": "Calle Falsa 123", "inicio_actividades": "2020-01-01", "iibb": "901-000001-0",
		"punto_venta": 1, "categoria": "C", "pin": pinBueno,
	})
	par, err := certprueba.Generar(cuitFallas, time.Now().AddDate(0, 0, 200))
	if err != nil {
		t.Fatalf("certprueba.Generar: %v", err)
	}
	l.debe(t, http.StatusOK, "POST", "/api/fiscal/cuits/"+cuitFallas+"/certificado", map[string]any{
		"cert_pem": string(par.CertPEM), "clave_pem": string(par.ClavePEM), "pin": pinBueno,
	})
	return crearCuentaManual(t, l, "MP Fallas")
}

// crearCuentaManual crea una cuenta MANUAL (QR y tarjeta) del CUIT de pruebas.
func crearCuentaManual(t *testing.T, l llamador, nombre string) int64 {
	t.Helper()
	b := l.debe(t, http.StatusCreated, "POST", "/api/cuentas-cobro", map[string]any{
		"cuit": cuitFallas, "tipo": "MANUAL", "nombre": nombre, "admite_qr": true, "admite_tarjeta": true, "pin": pinBueno,
	})
	var r struct {
		Cuenta struct {
			ID int64 `json:"id"`
		} `json:"cuenta"`
	}
	if err := json.Unmarshal(b, &r); err != nil || r.Cuenta.ID <= 0 {
		t.Fatalf("alta de cuenta = %s (%v)", b, err)
	}
	return r.Cuenta.ID
}

// crearClienteFallas da de alta un cliente con límite alto (el fiado no pide PIN).
func crearClienteFallas(t *testing.T, l llamador, nombre string) int64 {
	t.Helper()
	b := l.debe(t, http.StatusCreated, "POST", "/api/clientes", map[string]any{"nombre": nombre, "limite_centavos": 1_000_000_000})
	var r struct {
		Cliente struct {
			ID int64 `json:"id"`
		} `json:"cliente"`
	}
	if err := json.Unmarshal(b, &r); err != nil || r.Cliente.ID <= 0 {
		t.Fatalf("alta de cliente = %s (%v)", b, err)
	}
	return r.Cliente.ID
}

// codigoProducto arma un código de 13 dígitos único por índice.
func codigoProducto(i int) string { return fmt.Sprintf("77991%08d", i) }

// ventaDelTicket lee GET /api/caja/ticket.
type ticketResp struct {
	Venta *struct {
		ID                 int64  `json:"id"`
		Estado             string `json:"estado"`
		TotalFinalCentavos int64  `json:"total_final_centavos"`
		Items              []struct {
			ID              int64 `json:"id"`
			ImporteCentavos int64 `json:"importe_centavos"`
		} `json:"items"`
	} `json:"venta"`
}

func verTicket(t *testing.T, l llamador) ticketResp {
	t.Helper()
	var r ticketResp
	if err := json.Unmarshal(l.debe(t, http.StatusOK, "GET", "/api/caja/ticket", nil), &r); err != nil {
		t.Fatal(err)
	}
	return r
}
