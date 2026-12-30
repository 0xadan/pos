// T-AND1-02, tanda 2: etiquetas desde el celular (RF-15, CP-14, HU-09, riesgo R5).
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"path/filepath"
	"testing"
	"time"
)

type respuestaEtiqueta struct {
	ID       int64 `json:"id"`
	YaEstaba *bool `json:"ya_estaba"`
}

func (c *telefono) encolar(producto int64) respuestaEtiqueta {
	c.t.Helper()
	s, b := c.pedir("POST", "/api/etiquetas", map[string]any{"producto_id": producto})
	var r respuestaEtiqueta
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil || r.ID == 0 || r.YaEstaba == nil {
		c.t.Fatalf("encolar = %d %s; quiero 201 con ya_estaba", s, b)
	}
	return r
}

type respuestaImprimir struct {
	Impresas  []int64 `json:"impresas"`
	FallidaID *int64  `json:"fallida_id"`
	Mensaje   string  `json:"mensaje"`
}

func (c *telefono) imprimir(ids ...int64) respuestaImprimir {
	c.t.Helper()
	s, b := c.pedir("POST", "/api/etiquetas/imprimir", map[string]any{"ids": ids})
	var r respuestaImprimir
	if s != http.StatusOK || json.Unmarshal(b, &r) != nil {
		c.t.Fatalf("imprimir = %d %s", s, b)
	}
	return r
}

// R5: «Deshacer» no puede descartar una etiqueta que ya estaba en la cola.
func TestCelular_EtiquetaYaEstaba_R5(t *testing.T) {
	p := nuevoCatalogoPC(t)
	id := p.producto("Aceite Natura 900 ml", "NORMAL", 300_000, 0)
	// El alta de la PC puede haber dejado la suya: se descarta para empezar sin ninguna.
	if _, err := p.limpiarCola(); err != "" {
		t.Fatal(err)
	}
	uno := p.anaTel.encolar(id)
	dos := p.anaTel.encolar(id)
	if *uno.YaEstaba || !*dos.YaEstaba || uno.ID != dos.ID {
		t.Errorf("primera %v (%d), segunda %v (%d)", *uno.YaEstaba, uno.ID, *dos.YaEstaba, dos.ID)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM cola_etiqueta WHERE producto_id = ? AND estado = 'PENDIENTE'", id); n != 1 {
		t.Errorf("pendientes = %d", n)
	}
}

// limpiarCola descarta desde la PC lo pendiente; el texto es el motivo de la falla.
func (p pcConCelulares) limpiarCola() (int, string) {
	p.t.Helper()
	s, b := p.pedir("GET", "/api/etiquetas", nil, nil)
	var ets []struct {
		ID int64 `json:"id"`
	}
	if s != http.StatusOK || json.Unmarshal(b, &ets) != nil {
		return 0, "cola = " + string(b)
	}
	for _, e := range ets {
		if s, b := p.post("/api/etiquetas/"+itoa(e.ID)+"/descartar", map[string]any{}); s >= 300 {
			return 0, "descartar = " + string(b)
		}
	}
	return len(ets), ""
}

// CP-14 HU-09: cambiar el precio en el celular y la etiqueta sale en la impresora de la caja en el mismo pedido.
func TestCelular_HU09_EtiquetaDesdeElCelular_CP14(t *testing.T) {
	p := nuevoCatalogoPC(t)
	id := p.producto("Yerba 500g", "NORMAL", 250_000, 200_000)
	r := p.anaTel.precio(id, pedidoPrecio(290_000, 250_000, "h-1")).ok(t)
	if r.EtiquetaID == nil {
		t.Fatalf("sin etiqueta: %s", r.cuerpo)
	}
	impresora := filepath.Join(p.dir, "impresora-falsa.bin")
	antes := len(leerImpresora(impresora))
	inicio := time.Now()
	res := p.anaTel.imprimir(*r.EtiquetaID)
	salio := leerImpresora(impresora)[antes:]
	if d := time.Since(inicio); d > 3*time.Second {
		t.Errorf("tardó %v", d)
	}
	if len(res.Impresas) != 1 || res.FallidaID != nil || !bytes.Contains(salio, []byte("2.900")) || bytes.Count(salio, corteESCPOS) != 1 {
		t.Fatalf("imprimir = %+v; impresora = %q", res, salio)
	}
	total := len(leerImpresora(impresora))
	if res := p.anaTel.imprimir(*r.EtiquetaID); len(res.Impresas) != 0 || len(leerImpresora(impresora)) != total {
		t.Errorf("repetir imprimió otra: %+v", res)
	}
}

// HU-09: «Imprimir 7 etiquetas» manda 7 trabajos.
func TestCelular_HU09_SieteEnGondola(t *testing.T) {
	p := nuevoCatalogoPC(t)
	var productos []int64
	for i := range 7 {
		productos = append(productos, p.producto("Góndola "+itoa(int64(i+1)), "NORMAL", 100_000, 0))
	}
	if _, err := p.limpiarCola(); err != "" {
		t.Fatal(err)
	}
	var ids []int64
	for _, id := range productos {
		ids = append(ids, p.anaTel.encolar(id).ID)
	}
	impresora := filepath.Join(p.dir, "impresora-falsa.bin")
	antes := len(leerImpresora(impresora))
	res := p.anaTel.imprimir(ids...)
	if n := bytes.Count(leerImpresora(impresora)[antes:], corteESCPOS); len(res.Impresas) != 7 || n != 7 {
		t.Errorf("impresas = %d, cortes = %d; quiero 7", len(res.Impresas), n)
	}
}

// CP-14: si la impresora falla, se dice cuál y queda pendiente.
func TestCelular_EtiquetaImpresoraCaida_CP14(t *testing.T) {
	env, dir := envCelulares(t)
	env["POS_IMPRESORA"] = filepath.Join(dir, "no-existe", "lp0")
	p := conCelulares(t, arrancarCelulares(t, env, dir))
	id := p.producto("Aceite Natura 900 ml", "NORMAL", 300_000, 0)
	if _, err := p.limpiarCola(); err != "" {
		t.Fatal(err)
	}
	et := p.anaTel.encolar(id)
	res := p.anaTel.imprimir(et.ID)
	if res.FallidaID == nil || *res.FallidaID != et.ID || len(res.Impresas) != 0 || res.Mensaje == "" {
		t.Errorf("imprimir = %+v", res)
	}
	if n := consultar(t, p.dir, "SELECT count(*) FROM cola_etiqueta WHERE id = ? AND estado = 'PENDIENTE'", et.ID); n != 1 {
		t.Errorf("quedó pendiente = %d", n)
	}
}
