// T-PC6-06: tablero de auditoría contra el servidor completo
// (RF-46, RN-21, RF-26 PC-4, HU-15 @PC-6 mitad auditoría).
package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

type entradaTablero struct {
	ID        int64  `json:"id"`
	FechaHora string `json:"fecha_hora"`
	Accion    string `json:"accion"`
	Usuario   struct {
		ID     int64  `json:"id"`
		Nombre string `json:"nombre"`
	} `json:"usuario"`
	Autorizante *struct {
		ID     int64  `json:"id"`
		Nombre string `json:"nombre"`
	} `json:"autorizante"`
	Dispositivo struct {
		ID     int64  `json:"id"`
		Nombre string `json:"nombre"`
	} `json:"dispositivo"`
	Entidad   string         `json:"entidad"`
	EntidadID *int64         `json:"entidad_id"`
	Detalle   map[string]any `json:"detalle"`
}

// periodoAuditoria va de ayer a mañana en hora argentina: no depende de la medianoche.
func periodoAuditoria() string {
	zona, err := time.LoadLocation("America/Argentina/Buenos_Aires")
	if err != nil {
		zona = time.FixedZone("ART", -3*3600)
	}
	hoy := time.Now().In(zona)
	return fmt.Sprintf("desde=%s&hasta=%s", hoy.AddDate(0, 0, -1).Format(time.DateOnly), hoy.AddDate(0, 0, 1).Format(time.DateOnly))
}

// HU-15 @PC-6 «Panel del Dueño» (mitad auditoría), RF-46, RN-21: un Cajero devuelve con el PIN
// del Dueño y el Dueño ve la fila con el Cajero, el autorizante, la caja y la venta.
func TestTableroAuditoria_HU15(t *testing.T) {
	c := arrancarOperador(t)
	c.conTurnoYProducto()
	c.ticketConItems(1)
	_, b := c.pedir("GET", "/api/operador", nil, nil)
	var o struct {
		Operador struct {
			ID int64 `json:"usuario_id"`
		} `json:"operador"`
	}
	if err := json.Unmarshal(b, &o); err != nil || o.Operador.ID <= 0 {
		t.Fatalf("operador = %s (%v)", b, err)
	}
	dueno := o.Operador.ID

	ana := c.cajeroEnCaja()
	s, b := c.post("/api/caja/ticket/cobrar", map[string]any{
		"pagos": []map[string]any{{"medio": "EFECTIVO", "monto_centavos": 300_000, "efectivo_recibido_centavos": 300_000}},
	})
	if s != http.StatusOK {
		t.Fatalf("cobrar como Ana = %d %s", s, b)
	}
	var venta struct {
		Venta struct {
			ID int64 `json:"id"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(b, &venta); err != nil || venta.Venta.ID <= 0 {
		t.Fatalf("venta = %s (%v)", b, err)
	}
	if s, b := c.post(fmt.Sprintf("/api/ventas/%d/devoluciones", venta.Venta.ID), map[string]any{
		"clave_solicitud": "k-tablero", "motivo": "Vencido", "total": true, "items": []any{}, "pin": pinBueno,
	}); s != http.StatusCreated {
		t.Fatalf("devolución con PIN = %d %s", s, b)
	}

	// El Dueño vuelve a operar y abre el tablero.
	if s, b := c.post("/api/operador", map[string]any{"usuario_id": dueno, "pin": pinBueno}); s != http.StatusOK {
		t.Fatalf("volver al Dueño = %d %s", s, b)
	}
	s, b = c.pedir("GET", "/api/auditoria?"+periodoAuditoria()+"&accion=DEVOLUCION_REGISTRADA", nil, nil)
	if s != http.StatusOK {
		t.Fatalf("GET /api/auditoria = %d %s", s, b)
	}
	var r struct {
		Entradas []entradaTablero `json:"entradas"`
		Sig      *int64           `json:"siguiente_antes_de"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("respuesta = %s (%v)", b, err)
	}
	if len(r.Entradas) != 1 || r.Sig != nil {
		t.Fatalf("entradas = %d, siguiente %v; quiero 1 y nil: %s", len(r.Entradas), r.Sig, b)
	}
	e := r.Entradas[0]
	if e.Accion != "DEVOLUCION_REGISTRADA" || e.Usuario.ID != ana || e.Usuario.Nombre != "Ana" ||
		e.Autorizante == nil || e.Autorizante.ID != dueno || e.Autorizante.Nombre != "Dueño" ||
		e.Entidad != "devolucion" || e.EntidadID == nil || *e.EntidadID <= 0 || e.Detalle == nil ||
		e.Detalle["venta_id"] != float64(venta.Venta.ID) {
		// La devolución se audita sobre su propia fila (pos/servicio/devolucion.go);
		// la venta va en detalle.venta_id.
		t.Errorf("entrada = %+v", e)
	}
	base := abrirBase(t, c.dir)
	defer func() { _ = base.Cerrar() }()
	var nombre sql.NullString
	if err := base.Lector().QueryRowContext(t.Context(), "SELECT nombre FROM dispositivo WHERE id = ?", e.Dispositivo.ID).Scan(&nombre); err != nil || !nombre.Valid || nombre.String != e.Dispositivo.Nombre || e.Dispositivo.Nombre == "" {
		t.Errorf("dispositivo %+v no coincide con la base (%v, %v)", e.Dispositivo, nombre, err)
	}

	// Consultar no escribe ni se audita.
	var antes, despues int
	_ = base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM log_auditoria").Scan(&antes)
	if s, b := c.pedir("GET", "/api/auditoria?"+periodoAuditoria(), nil, nil); s != http.StatusOK {
		t.Fatalf("GET sin acción = %d %s", s, b)
	}
	_ = base.Lector().QueryRowContext(t.Context(), "SELECT count(*) FROM log_auditoria").Scan(&despues)
	if antes != despues {
		t.Errorf("log_auditoria pasó de %d a %d filas por consultar", antes, despues)
	}

	// /filtros trae el catálogo real y a Ana.
	s, b = c.pedir("GET", "/api/auditoria/filtros", nil, nil)
	var f struct {
		Acciones []string `json:"acciones"`
		Usuarios []struct {
			ID     int64  `json:"id"`
			Nombre string `json:"nombre"`
		} `json:"usuarios"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &f) != nil {
		t.Fatalf("filtros = %d %s", s, b)
	}
	hayAccion, hayAna := false, false
	for _, a := range f.Acciones {
		hayAccion = hayAccion || a == "DEVOLUCION_REGISTRADA"
	}
	for _, u := range f.Usuarios {
		hayAna = hayAna || (u.ID == ana && u.Nombre == "Ana")
	}
	if !hayAccion || !hayAna {
		t.Errorf("filtros = %s; quiero DEVOLUCION_REGISTRADA y Ana", b)
	}
}

// RF-26 PC-4, RF-46: con un Cajero operando, las dos rutas dan 403 sin_permiso.
func TestTableroAuditoria_CajeroRecibe403(t *testing.T) {
	c := arrancarOperador(t)
	c.cajeroEnCaja()
	for _, ruta := range []string{"/api/auditoria?" + periodoAuditoria(), "/api/auditoria/filtros"} {
		if s, b := c.pedir("GET", ruta, nil, nil); s != http.StatusForbidden || codigoDe(b) != "sin_permiso" {
			t.Errorf("%s como Cajero = %d %s; quiero 403 sin_permiso", ruta, s, b)
		}
	}
}
