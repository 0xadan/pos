package auditoria

import (
	"encoding/json"
	"testing"
)

// RF-46: la frase de cada acción sale del detalle.
func TestFrase(t *testing.T) {
	casos := []struct {
		accion, detalle, nombre string
		numero                  int64
		quiero                  string
	}{
		{"CIERRE_Z", `{"diferencia_centavos":-200000}`, "", 0, "Faltaron $2.000"},
		{"CIERRE_Z", `{"diferencia_centavos":0}`, "", 0, "Sin diferencia"},
		{"TURNO_ABIERTO", `{"fondo_fijo_centavos":2000000}`, "", 0, "Con $20.000"},
		{"DESCUENTO_MANUAL", `{"modo":"PORCENTAJE","valor":1000}`, "Descuento", 1266, "10 % a la venta 1.266"},
		{"DEVOLUCION_REGISTRADA", `{"monto_centavos":150000,"motivo":"x"}`, "", 1170, "Venta 1.170 · $1.500"},
		{"FIADO_SOBRE_LIMITE", `{"monto_fiado_centavos":620000}`, "Jorge Ramírez", 3, "Jorge Ramírez · $6.200"},
		{"DEUDA_INICIAL_CORREGIDA", `{"cliente_id":7,"movimiento_id":9,"anterior_centavos":5000000,"nuevo_centavos":0,"motivo":"Error al pasar el cuaderno"}`, "Marta Giménez", 0, "Marta Giménez · $50.000 → $0 · «Error al pasar el cuaderno»"},
		{"AJUSTE_STOCK", `{"antes":"30 u.","despues":"28 u.","motivo":"Conté el estante"}`, "Yerba 1kg", 0, "Yerba 1kg · 30 u. → 28 u. · «Conté el estante»"},
		{"CONTEO_STOCK_APLICADO", `{"contados":8,"ajustes":1}`, "", 0, "8 productos contados · 1 corregido"},
		{"CONTEO_STOCK_APLICADO", `{"contados":1,"ajustes":0}`, "", 0, "1 producto contado · 0 corregidos"},
		{"COMPRA_PEDIDO_CAMBIADO", `{"proveedor_id":2,"compra":"Compra del 17/12","antes":"Pedido del 10/12","despues":"Pedido del 17/12","pedido_anterior_id":3,"pedido_nuevo_id":4}`, "Distribuidora Sur", 0, "Distribuidora Sur · Compra del 17/12 · Pedido del 10/12 → Pedido del 17/12"},
		{"COBRO_CC_ANULADO", `{"cliente_id":7,"pago_id":3,"movimiento_id":9,"medio":"EFECTIVO","monto_centavos":800000,"turno_original_id":1,"turno_id":2,"motivo":"Cliente equivocado"}`, "Marta Giménez", 0, "Marta Giménez · $8.000 · «Cliente equivocado»"},
		{"LOTE_CONTROLADO", `{"nombre":"Posnet Caja","lote":"12","esperado_centavos":8000000,"declarado_centavos":7500000,"diferencia_centavos":-500000,"cerrado":true,"nota":"Devolución en la terminal"}`, "Posnet Caja", 0, "Lote 12 · Posnet Caja · $75.000 · Faltaron $5.000 · «Devolución en la terminal»"},
		{"LOTE_CONTROLADO", `{"lote":"12","declarado_centavos":8000000,"diferencia_centavos":0,"cerrado":true}`, "Posnet Caja", 0, "Lote 12 · Posnet Caja · $80.000 · Sin diferencia"},
		{"LIMITE_FIADO_CAMBIADO", `{"anterior_centavos":4000000,"nuevo_centavos":6000000}`, "Marta Giménez", 0, "Marta Giménez · $40.000 → $60.000"},
		{"COMPROBANTE_REENVIADO", `{"motivo":"Faltaba un dígito del DNI"}`, "", 1281, "Venta 1.281 · «Faltaba un dígito del DNI»"},
		{"PAGO_QR_SIN_VENTA", `{"motivo":"monto_distinto"}`, "", 0, ""},
		{"CUOTAS_DISTINTAS", `{"cuotas_elegidas":3,"cuotas_pagadas":1,"recargo_centavos":120000}`, "", 1271, "Venta 1.271 · 3 → 1 cuotas · recargo de $1.200"},
		{"CUOTAS_DISTINTAS", `{"cuotas_elegidas":1,"cuotas_pagadas":6,"recargo_centavos":0}`, "", 1271, "Venta 1.271 · 1 → 6 cuotas"},
		{"PIN_RECHAZADO", `{"motivo":"incorrecto"}`, "", 0, ""},
		{"CAJON_ABIERTO", `{"origen":"caja"}`, "", 0, ""},
	}
	for _, c := range casos {
		d := detalleResumen{}
		if err := json.Unmarshal([]byte(c.detalle), &d); err != nil {
			t.Fatal(err)
		}
		if got := frase(c.accion, d, c.nombre, c.numero); got != c.quiero {
			t.Errorf("%s %s = %q; quiero %q", c.accion, c.detalle, got, c.quiero)
		}
	}
}
