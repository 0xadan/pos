// T-AND1-02, tanda 1 (RF-33, RN-21, riesgo R2): el Cierre Z dice qué celular tiene una venta a medio hacer, y la PC la
// cancela sin internet. Servidor entero; como en la tanda 1 el celular todavía no vende, su venta se siembra en la base.
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"pos/backend/internal/shared/db"
)

// ventaDelCelular copia el ticket de la caja como venta EnCurso del celular y devuelve su id.
func (p pcConCelulares) ventaDelCelular(nombre string) int64 {
	p.t.Helper()
	b, err := db.AbrirExistenteSinMigrar(p.t.Context(), p.dir+"/"+archivoBase)
	if err != nil {
		p.t.Fatal(err)
	}
	defer func() { _ = b.Cerrar() }()
	r, err := b.Escritor().ExecContext(p.t.Context(), `INSERT INTO venta (numero_ticket, turno_id, usuario_id, dispositivo_id,
		fecha_hora, total_bruto_centavos, ajustes_centavos, total_final_centavos, estado, created_at)
		SELECT v.numero_ticket + 1000, v.turno_id, v.usuario_id, d.id, v.fecha_hora, v.total_bruto_centavos, v.ajustes_centavos,
			v.total_final_centavos, 'EnCurso', v.created_at
		FROM venta v, dispositivo d WHERE v.estado = 'EnCurso' AND d.nombre = ? AND d.tipo = 'PWA'`, nombre)
	if err != nil {
		p.t.Fatal(err)
	}
	id, _ := r.LastInsertId()
	if n, _ := r.RowsAffected(); n != 1 {
		p.t.Fatalf("ventas sembradas = %d", n)
	}
	if _, err := b.Escritor().ExecContext(p.t.Context(), `INSERT INTO item_venta (venta_id, producto_id, rubro_id, tipo, descripcion,
		cantidad_milesimas, unidades_por_pack, precio_unitario_centavos, importe_centavos, costo_unitario_centavos, costo_estimado,
		devuelto_milesimas, created_at)
		SELECT ?, i.producto_id, i.rubro_id, i.tipo, i.descripcion, i.cantidad_milesimas, i.unidades_por_pack,
			i.precio_unitario_centavos, i.importe_centavos, i.costo_unitario_centavos, i.costo_estimado, i.devuelto_milesimas, i.created_at
		FROM item_venta i JOIN venta v ON v.id = i.venta_id JOIN dispositivo d ON d.id = v.dispositivo_id
		WHERE v.estado = 'EnCurso' AND d.tipo = 'CAJA'`, id); err != nil {
		p.t.Fatal(err)
	}
	return id
}

type ticketTrabado struct {
	NumeroTicket      int64  `json:"numero_ticket"`
	Productos         int    `json:"productos"`
	VentaID           int64  `json:"venta_id"`
	DispositivoNombre string `json:"dispositivo_nombre"`
	EsCelular         bool   `json:"es_celular"`
	DadoDeBaja        bool   `json:"dado_de_baja"`
	Estado            string `json:"estado"`
	TotalCentavos     int64  `json:"total_centavos"`
}

// trabado pide el Cierre Z, exige ticket_en_curso y devuelve los tickets por nombre de dispositivo.
func (p pcConCelulares) trabado() map[string]ticketTrabado {
	p.t.Helper()
	s, b := p.post("/api/caja/turno/cierre-z", map[string]any{"contado_efectivo_centavos": 2_000_000, "esperado_visto_centavos": 2_000_000})
	var r struct {
		Error struct {
			Codigo  string          `json:"codigo"`
			Tickets []ticketTrabado `json:"tickets"`
		} `json:"error"`
	}
	if s != http.StatusConflict || json.Unmarshal(b, &r) != nil || r.Error.Codigo != "ticket_en_curso" {
		p.t.Fatalf("Cierre Z = %d %s; quiero 409 ticket_en_curso", s, b)
	}
	out := map[string]ticketTrabado{}
	for _, t := range r.Error.Tickets {
		out[t.DispositivoNombre] = t
	}
	return out
}

func TestCelular_CierreZMuestraElCelular(t *testing.T) {
	p := nuevaPCConCelulares(t)
	p.ticketEnCurso()
	tel := p.telefono()
	tel.vincular(p.codigo(), "Celu de Ana")
	venta := p.ventaDelCelular("Celu de Ana")

	ts := p.trabado()
	cel, pc := ts["Celu de Ana"], ts["Caja PC"]
	if len(ts) != 2 || cel.VentaID != venta || !cel.EsCelular || cel.DadoDeBaja || cel.Estado != "EnCurso" ||
		cel.TotalCentavos != 113_000 || cel.Productos != 1 {
		t.Fatalf("ticket del celular = %+v (%d tickets)", cel, len(ts))
	}
	if pc.VentaID <= 0 || pc.EsCelular || pc.Estado != "EnCurso" || pc.TotalCentavos != 113_000 {
		t.Errorf("ticket de la caja = %+v", pc)
	}
	if _, err := p.bajaDeCelular("Celu de Ana"); err != nil {
		t.Fatal(err)
	}
	if cel = p.trabado()["Celu de Ana"]; !cel.DadoDeBaja || !cel.EsCelular {
		t.Errorf("con el celular dado de baja = %+v", cel)
	}

	if s, b := p.post("/api/caja/ticket/cancelar", map[string]any{"motivo": "prueba"}); s != http.StatusOK {
		t.Fatalf("cancelar el de la caja = %d %s", s, b)
	}
	s, b := p.post(fmt.Sprintf("/api/caja/tickets-celular/%d/cancelar", venta), map[string]any{"motivo": "sin batería"})
	if s != http.StatusOK {
		t.Fatalf("cancelar desde la PC = %d %s", s, b)
	}
	if n := consultar(t, p.dir, `SELECT count(*) FROM log_auditoria WHERE accion = 'TICKET_CANCELADO'
		AND entidad_id = ? AND detalle_json LIKE '%Celu de Ana%'`, venta); n != 1 {
		t.Errorf("auditorías con el nombre del celular = %d; quiero 1", n)
	}
	s, b = p.post("/api/caja/turno/cierre-z", map[string]any{"contado_efectivo_centavos": 2_000_000, "esperado_visto_centavos": 2_000_000})
	if s != http.StatusOK && s != http.StatusCreated {
		t.Errorf("Cierre Z después de cancelar = %d %s", s, b)
	}
}

// bajaDeCelular lo da de baja en la base (la ruta de la PC ya tiene sus pruebas).
func (p pcConCelulares) bajaDeCelular(nombre string) (int64, error) {
	p.t.Helper()
	b, err := db.AbrirExistenteSinMigrar(p.t.Context(), p.dir+"/"+archivoBase)
	if err != nil {
		return 0, err
	}
	defer func() { _ = b.Cerrar() }()
	r, err := b.Escritor().ExecContext(p.t.Context(),
		"UPDATE dispositivo SET activo = 0, deleted_at = created_at WHERE nombre = ? AND tipo = 'PWA'", nombre)
	if err != nil {
		return 0, err
	}
	return r.RowsAffected()
}
