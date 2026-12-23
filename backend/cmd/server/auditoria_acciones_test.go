package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

// RF-46 RN-21 (T-NUE-91): la compra cargada y el producto dado de baja quedan en el registro.
func TestAuditoriaCompraYBaja_RN21(t *testing.T) {
	c := arrancarOfertas(t)
	id := c.producto("Galletitas Rex 150 g", "NORMAL", 100_000, 60_000, "7790895000997", 0)
	s, b := c.post("/api/proveedores", map[string]any{"nombre": "Distribuidora Sur", "cuit": nil, "telefono": nil, "contacto": nil,
		"dias_visita": nil, "notas": nil})
	var prov struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &prov); err != nil || s != http.StatusCreated {
		t.Fatalf("proveedor = %d %s", s, b)
	}
	compra := map[string]any{"clave_solicitud": "compra-auditada-1", "proveedor_id": prov.ID, "fecha": "2026-01-02", "numero_comprobante": nil, "aceptar_numero_repetido": false, "pedido_id": nil,
		"pago": nil, "iva_centavos": nil, "percepciones_centavos": nil, "descuento_centavos": nil,
		"lineas": []map[string]any{{"producto_id": id, "cantidad_milesimas": 2000, "costo_unitario_centavos": 60_000, "modo": "UNIDAD", "packs": 0, "unidades_por_pack": 0}}}
	for range 2 { // la repetición no audita de nuevo
		if s, b = c.post("/api/compras", compra); s >= 300 {
			t.Fatalf("compra = %d %s", s, b)
		}
	}
	if s, b = c.post(fmt.Sprintf("/api/productos/%d/baja", id), nil); s >= 300 {
		t.Fatalf("baja = %d %s", s, b)
	}
	for accion, frase := range map[string]string{
		"COMPRA_CARGADA":        `"resumen":"Distribuidora Sur · $1.200"`,
		"PRODUCTO_DADO_DE_BAJA": `"resumen":"Galletitas Rex 150 g"`,
	} {
		s, b = c.get("/api/auditoria?desde=" + time.Now().AddDate(0, 0, -1).Format(time.DateOnly) + "&hasta=" + time.Now().Format(time.DateOnly) + "&accion=" + accion)
		if s != http.StatusOK || strings.Count(string(b), `"accion":"`+accion+`"`) != 1 || !strings.Contains(string(b), frase) {
			t.Errorf("%s = %d %s", accion, s, b)
		}
	}
}
