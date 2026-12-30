// Ayudas de las pruebas de T-AND1-04, tanda 2 (borradores, costos, alta y carteles del Encargado): servidor entero.
package main

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/db"
)

// otroEncargado suma un Encargado con su celular ya adentro.
func otroEncargado(t *testing.T, p catalogoPC, nombre, pin string) (*telefono, int64) {
	t.Helper()
	s, b := p.post("/api/usuarios", map[string]any{"nombre": nombre, "rol": "ENCARGADO", "pin_cajero": pin, "pin": pinBueno})
	var r struct {
		Usuario struct {
			ID int64 `json:"id"`
		} `json:"usuario"`
	}
	if s != http.StatusCreated || json.Unmarshal(b, &r) != nil || r.Usuario.ID == 0 {
		t.Fatalf("alta de %s = %d %s", nombre, s, b)
	}
	tel := p.telefono()
	tel.vincular(p.codigo(), "Celu de "+nombre)
	tel.entrar(r.Usuario.ID, pin)
	return tel, r.Usuario.ID
}

// ejecutar escribe en la base para armar un caso que la API no deja armar; devuelve el último id insertado.
func ejecutar(t *testing.T, dir, q string, args ...any) int64 {
	t.Helper()
	b, err := db.AbrirExistenteSinMigrar(t.Context(), dir+"/"+archivoBase)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Cerrar() }()
	var id int64
	err = b.EnTransaccion(t.Context(), func(tx db.Ejecutor) error {
		r, err := tx.ExecContext(t.Context(), q, args...)
		if err != nil {
			return err
		}
		id, err = r.LastInsertId()
		return err
	})
	if err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return id
}

// pide exige el estado y decodifica la respuesta.
func (c *telefono) pide(metodo, ruta string, cuerpo any, estado int) (map[string]any, string) {
	c.t.Helper()
	s, b := c.pedir(metodo, ruta, cuerpo)
	if s != estado {
		c.t.Fatalf("%s %s = %d %s; quiero %d", metodo, ruta, s, b, estado)
	}
	var r map[string]any
	if len(b) > 0 {
		if err := json.Unmarshal(b, &r); err != nil {
			c.t.Fatalf("%s %s = %s: %v", metodo, ruta, b, err)
		}
	}
	return r, string(b)
}

func (c *telefono) rechazo(metodo, ruta string, cuerpo any, estado int, codigo, mensaje string) {
	c.t.Helper()
	s, b := c.pedir(metodo, ruta, cuerpo)
	quiereError(c.t, metodo+" "+ruta, s, b, estado, codigo, mensaje)
}

func objeto(t *testing.T, r map[string]any, clave string) map[string]any {
	t.Helper()
	m, ok := r[clave].(map[string]any)
	if !ok {
		t.Fatalf("falta %q en %v", clave, r)
	}
	return m
}

func lista(t *testing.T, r map[string]any, clave string) []map[string]any {
	t.Helper()
	l, ok := r[clave].([]any)
	if !ok {
		t.Fatalf("falta la lista %q en %v", clave, r)
	}
	out := make([]map[string]any, 0, len(l))
	for _, x := range l {
		m, ok := x.(map[string]any)
		if !ok {
			t.Fatalf("%q: %v", clave, x)
		}
		out = append(out, m)
	}
	return out
}

// campos compara valores exactos; los números van como int.
func campos(t *testing.T, que string, m map[string]any, quiero map[string]any) {
	t.Helper()
	for k, v := range quiero {
		if n, ok := v.(int); ok {
			v = float64(n)
		}
		if n, ok := v.(int64); ok {
			v = float64(n)
		}
		got, hay := m[k]
		if !hay || got != v {
			t.Errorf("%s: %s = %v (está: %v); quiero %v", que, k, got, hay, v)
		}
	}
}

func clavesDe(t *testing.T, que string, m map[string]any, quiero ...string) {
	t.Helper()
	var hay []string
	for k := range m {
		hay = append(hay, k)
	}
	slices.Sort(hay)
	slices.Sort(quiero)
	if !slices.Equal(hay, quiero) {
		t.Errorf("%s: claves = %q; quiero %q", que, hay, quiero)
	}
}

// sinDatosProhibidos revisa a todo nivel que no viajen ganancias, ventas, teléfonos ni el precio mínimo (RN-30, CP-124).
func sinDatosProhibidos(t *testing.T, que, crudo string) {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(crudo), &v); err != nil {
		t.Fatalf("%s: %s", que, crudo)
	}
	var mirar func(any)
	mirar = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			for k, h := range x {
				for _, mal := range []string{"margen", "ganancia", "rentabilidad", "vendid", "ventas", "facturad", "telefono",
					"whatsapp", "precio_minimo", "descuento_maximo"} {
					if strings.Contains(strings.ToLower(k), mal) {
						t.Errorf("%s trae la clave %q: %s", que, k, crudo)
					}
				}
				mirar(h)
			}
		case []any:
			for _, h := range x {
				mirar(h)
			}
		}
	}
	mirar(v)
}

// ofertaCel es el cuerpo de un borrador desde el celular, vigente ahora.
func ofertaCel(titulo, tipo string, producto, precio int64, extra map[string]any) map[string]any {
	m := map[string]any{"titulo": titulo, "tipo": tipo, "producto_id": producto, "precio_centavos": precio,
		"vigencia_desde": time.Now().UTC().Add(-24 * time.Hour).Format(formatoFecha),
		"vigencia_hasta": time.Now().UTC().Add(10 * 24 * time.Hour).Format(formatoFecha)}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func conClave(m map[string]any, clave string) map[string]any {
	out := map[string]any{"clave_solicitud": clave}
	for k, v := range m {
		out[k] = v
	}
	return out
}

// nuevoProveedor lo da de alta en la PC con teléfono, para ver que no viaja al celular.
func (p pcConCelulares) nuevoProveedor(nombre string) int64 {
	p.t.Helper()
	s, b := p.post("/api/proveedores", map[string]any{"nombre": nombre, "cuit": nil, "telefono": "11 5555-1234", "contacto": "Raúl",
		"dias_visita": nil, "notas": nil})
	if s != http.StatusCreated {
		p.t.Fatalf("proveedor %s = %d %s", nombre, s, b)
	}
	return idDe(p.t, b, "")
}
