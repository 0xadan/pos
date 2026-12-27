// RF-53 RN-12 RN-22 CP-99 (ADR 0132, hallazgo B-019 de la auditoría del 2026-12-26): la tarjeta a mano con
// «Controlar lotes de tarjeta» apagado, que es como viene y como va a trabajar el local. Va por la API, con el
// cableado real de la llave (features.json → servicio de caja): un servicio armado a mano la toma como prendida.
package main

import (
	"encoding/json"
	"net/http"
	"testing"
)

func TestTarjetaAMano_SinLotes_CP99(t *testing.T) {
	c := arrancarStock(t) // turno abierto
	defer apagar(t, c.e)
	c.verificarDueno()

	debe := func(quiero int, metodo, ruta string, cuerpo any) []byte {
		t.Helper()
		s, b := c.pedir(metodo, ruta, cuerpo, c.origin)
		if s != quiero {
			t.Fatalf("%s %s = %d %s; quiero %d", metodo, ruta, s, b, quiero)
		}
		return b
	}
	debe(http.StatusCreated, "POST", "/api/cuits", map[string]any{"cuit": "20123456786", "razon_social": "Almacén", "pin": pinBueno})
	var alta struct {
		Cuenta struct {
			ID int64 `json:"id"`
		} `json:"cuenta"`
	}
	if err := json.Unmarshal(debe(http.StatusCreated, "POST", "/api/cuentas-cobro", map[string]any{"cuit": "20123456786", "tipo": "MANUAL",
		"nombre": "Posnet", "admite_tarjeta": true, "pin": pinBueno}), &alta); err != nil || alta.Cuenta.ID == 0 {
		t.Fatalf("alta de la cuenta: %+v, %v", alta, err)
	}
	const precio, codigo = 250_000, "7790000099001"
	c.producto("Yerba 1 kg", "NORMAL", precio, 150_000, codigo, 0)

	// cobrar escanea un producto y lo cobra entero con la tarjeta a mano; lote y cupón van solo si no están vacíos.
	cobrar := func(lote, cupon string) (int, []byte) {
		t.Helper()
		debe(http.StatusOK, "POST", "/api/caja/ticket/escanear", map[string]any{"codigo": codigo, "origen": "lector", "multiplicador": 1})
		tramo := map[string]any{"medio": "TARJETA", "monto_centavos": precio, "cuenta_cobro_id": alta.Cuenta.ID, "marca_tarjeta": "Visa", "cuotas": 1}
		if lote != "" {
			tramo["lote"] = lote
		}
		if cupon != "" {
			tramo["cupon"] = cupon
		}
		return c.pedir("POST", "/api/caja/ticket/cobrar", map[string]any{"pagos": []map[string]any{tramo}, "imprimir": false}, c.origin)
	}
	confirmada := func(paso string, s int, b []byte) {
		t.Helper()
		if s != http.StatusOK || !contiene(b, `"Confirmada"`) {
			t.Fatalf("%s = %d %s; quiero la venta confirmada", paso, s, b)
		}
	}
	rechazada := func(paso string, s int, b []byte, estado int, codigoError string) {
		t.Helper()
		if s != estado || codigoDe(b) != codigoError {
			t.Fatalf("%s = %d %s; quiero %d %s", paso, s, b, estado, codigoError)
		}
		// La venta rechazada queda abierta con su renglón: se vacía para que el paso siguiente empiece de cero.
		debe(http.StatusOK, "POST", "/api/caja/ticket/cancelar", map[string]any{"motivo": "Prueba"})
	}

	// La llave viene apagada y la caja se entera por /api/caja/features (ADR 0132, puntos 1 y 6).
	if b := debe(http.StatusOK, "GET", "/api/caja/features", nil); !contiene(b, `"controlar_lotes":false`) {
		t.Fatalf("features = %s; quiero controlar_lotes apagada", b)
	}

	// Apagada: dos ventas del mismo monto con la misma cuenta, sin lote ni cupón, se confirman las dos.
	s, b := cobrar("", "")
	confirmada("primera sin lote ni cupón", s, b)
	s, b = cobrar("", "")
	confirmada("segunda sin lote ni cupón, mismo monto", s, b)
	// Cada una pide su factura (RN-04): un pedido de facturación por venta, aunque sean iguales.
	var pedidas int
	if err := abrirBase(t, c.dir).Lector().QueryRowContext(t.Context(),
		`SELECT count(DISTINCT json_extract(payload_json, '$.venta_id')) FROM outbox WHERE evento = 'VentaFacturacionPedida'`).Scan(&pedidas); err != nil {
		t.Fatal(err)
	}
	if pedidas != 2 {
		t.Errorf("ventas con la factura pedida = %d; quiero 2", pedidas)
	}
	// Uno solo de los dos datos se rechaza siempre (punto 2).
	s, b = cobrar("7", "")
	rechazada("lote sin cupón", s, b, http.StatusBadRequest, "datos_invalidos")
	// Si llegan los dos, se guardan y rige la unicidad de siempre (punto 3).
	s, b = cobrar("7", "0001")
	confirmada("con lote y cupón, llave apagada", s, b)
	s, b = cobrar("7", "0001")
	rechazada("mismo lote y cupón, llave apagada", s, b, http.StatusConflict, "cupon_repetido")

	// El Cierre Z muestra el total por cuenta y no trae lotes para controlar (punto 4).
	type resumen struct {
		VentasPorCuenta []struct {
			CuentaCobroID int64 `json:"cuenta_cobro_id"`
			MontoCentavos int64 `json:"monto_centavos"`
		} `json:"ventas_por_cuenta"`
		LotesTarjeta []any `json:"lotes_tarjeta"`
	}
	var previa resumen
	leerPrevia := func() {
		t.Helper()
		var r struct {
			Resumen resumen `json:"resumen"`
		}
		if err := json.Unmarshal(debe(http.StatusOK, "POST", "/api/caja/turno/cierre-z/previa", map[string]any{"contado_efectivo_centavos": 0}), &r); err != nil {
			t.Fatal(err)
		}
		previa = r.Resumen
	}
	leerPrevia()
	if len(previa.VentasPorCuenta) != 1 || previa.VentasPorCuenta[0].CuentaCobroID != alta.Cuenta.ID || previa.VentasPorCuenta[0].MontoCentavos != 3*precio {
		t.Errorf("ventas por cuenta = %+v; quiero la cuenta %d con %d", previa.VentasPorCuenta, alta.Cuenta.ID, 3*precio)
	}
	if len(previa.LotesTarjeta) != 0 {
		t.Errorf("con la llave apagada la previa trae lotes: %v", previa.LotesTarjeta)
	}

	// Se prende desde Configuración, con PIN, y rige al instante: vuelve a exigir lote y cupón.
	sec := c.seccionFlags()
	sec.Valores["controlar_lotes"] = true
	debe(http.StatusOK, "PUT", "/api/configuracion/flags", map[string]any{"huella": sec.Huella, "pin": pinBueno, "valores": sec.Valores})
	if b := debe(http.StatusOK, "GET", "/api/caja/features", nil); !contiene(b, `"controlar_lotes":true`) {
		t.Fatalf("features = %s; quiero controlar_lotes prendida", b)
	}
	s, b = cobrar("", "")
	rechazada("prendida, sin lote ni cupón", s, b, http.StatusBadRequest, "datos_invalidos")
	s, b = cobrar("8", "0002")
	confirmada("prendida, con lote y cupón", s, b)
	s, b = cobrar("8", "0002")
	rechazada("prendida, cupón repetido", s, b, http.StatusConflict, "cupon_repetido")

	// Prendida, la previa trae los lotes del turno abierto: los dos que se cargaron, cada uno con su venta.
	leerPrevia()
	if len(previa.LotesTarjeta) != 2 {
		t.Errorf("con la llave prendida la previa trae %d lotes (%v); quiero 2", len(previa.LotesTarjeta), previa.LotesTarjeta)
	}
	if len(previa.VentasPorCuenta) != 1 || previa.VentasPorCuenta[0].MontoCentavos != 4*precio {
		t.Errorf("ventas por cuenta = %+v; quiero %d", previa.VentasPorCuenta, 4*precio)
	}
}
