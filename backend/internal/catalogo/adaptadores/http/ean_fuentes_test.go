// RF-12 y CP-13 (T-DIS-22, propuesta 0062, ADR 0080): GET /api/catalogo/ean/{codigo} dice de qué fuente vino
// cada dato y ofrece la foto sugerida con su atribución; la miniatura (GET …/foto-sugerida) y «Usar esta foto»
// (POST /api/productos/{id}/foto/sugerida) las resuelve el servidor a partir del código: nunca reciben una
// dirección. Consultor y descargador falsos (POS_EAN=falso): nada sale a la red.
package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pos/backend/internal/catalogo/adaptadores/falso"
)

type apiSugerida struct {
	*apiFotos
	descargas *falso.DescargadorFoto
}

func nuevaAPISugerida(t *testing.T) *apiSugerida {
	t.Helper()
	a := nuevaAPIFotos(t)
	a.svc.FijarConsultorEAN(falso.NuevoConsultorEAN(falso.ModoNormal))
	d := falso.NuevoDescargadorFoto()
	a.svc.FijarDescargadorFotoEAN(d)
	return &apiSugerida{apiFotos: a, descargas: d}
}

const rutaMiniatura = rutaEAN + falso.EANEncontrado + "/foto-sugerida"

// RF-12 CP-13: la respuesta del alta trae la fuente de cada dato y la foto sugerida (una ruta de este servidor)
// con fuente, licencia y enlace a la ficha.
func TestHTTP_EAN_FuentesYFotoSugerida_CP13(t *testing.T) {
	a := nuevaAPISugerida(t)
	m := a.pedir("GET", rutaEAN+falso.EANEncontrado, nil).quiere(t, http.StatusOK).objeto(t)
	if texto(t, m, "estado") != "encontrado" || texto(t, m, "nombre") != "Galletitas de agua 300 g" || texto(t, m, "fuente") != "falso" {
		t.Fatalf("respuesta = %v", m)
	}
	fuentes, ok := m["fuentes"].(map[string]any)
	if !ok || fuentes["nombre"] != "falso" || fuentes["marca"] != "falso" || fuentes["cantidad"] != "falso" || len(fuentes) != 3 {
		t.Errorf("fuentes = %#v; quiero nombre, marca y cantidad con su fuente", m["fuentes"])
	}
	foto, ok := m["foto_sugerida"].(map[string]any)
	if !ok {
		t.Fatalf("foto_sugerida = %#v; quiero un objeto", m["foto_sugerida"])
	}
	quiero := map[string]any{"url": rutaMiniatura, "fuente": "falso", "licencia": "", "enlace": falso.FichaEncontrado}
	for k, v := range quiero {
		if foto[k] != v {
			t.Errorf("foto_sugerida.%s = %#v; quiero %#v", k, foto[k], v)
		}
	}
	if len(foto) != len(quiero) {
		t.Errorf("foto_sugerida = %v; quiero solo %v", foto, quiero)
	}
	// La dirección de afuera no viaja a la pantalla: la imagen se pide a este servidor.
	if crudo := string(a.pedir("GET", rutaEAN+falso.EANEncontrado, nil).cuerpo); strings.Contains(crudo, falso.FotoEncontrado) {
		t.Errorf("la respuesta expone la dirección remota de la foto: %s", crudo)
	}
	if a.descargas.Llamadas() != 0 {
		t.Errorf("consultar el código bajó %d fotos; nada se descarga solo", a.descargas.Llamadas())
	}

	// Sin datos: fuentes vacías y foto_sugerida null (presente).
	for _, codigo := range []string{falso.EANNoEncontrado, falso.EANSinConexion, "123"} {
		m := a.pedir("GET", rutaEAN+codigo, nil).quiere(t, http.StatusOK).objeto(t)
		if v, hay := m["foto_sugerida"]; !hay || v != nil {
			t.Errorf("%s: foto_sugerida = %#v (presente %v); quiero null", codigo, v, hay)
		}
		if f, _ := m["fuentes"].(map[string]any); f == nil || f["nombre"] != "" || f["marca"] != "" || f["cantidad"] != "" {
			t.Errorf("%s: fuentes = %#v; quiero las tres vacías", codigo, m["fuentes"])
		}
	}
}

// RF-12: la miniatura sale de este servidor, ya revisada, como imagen.
func TestHTTP_FotoSugerida_Miniatura(t *testing.T) {
	a := nuevaAPISugerida(t)
	if w := a.bin("GET", rutaMiniatura, nil, nil); w.Code != http.StatusNotFound {
		t.Fatalf("antes de consultar el código: %d; quiero 404 (la sugerencia sale de la caché, no de la red)", w.Code)
	}
	a.pedir("GET", rutaEAN+falso.EANEncontrado, nil).quiere(t, http.StatusOK)
	w := a.bin("GET", rutaMiniatura, nil, nil)
	if w.Code != http.StatusOK {
		t.Fatalf("miniatura: %d %s", w.Code, w.Body)
	}
	if ct := w.Header().Get("Content-Type"); ct != "image/png" {
		t.Errorf("Content-Type = %q; quiero image/png", ct)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Error("falta X-Content-Type-Options: nosniff")
	}
	if !bytes.HasPrefix(w.Body.Bytes(), []byte("\x89PNG\r\n\x1a\n")) {
		t.Errorf("el cuerpo no es un PNG: %q", w.Body.Bytes()[:8])
	}
	a.bin("GET", rutaMiniatura, nil, nil)
	if n := a.descargas.Llamadas(); n != 1 {
		t.Errorf("hubo %d descargas; quiero 1", n)
	}
	if es, _ := os.ReadDir(a.dir); len(es) != 0 {
		t.Errorf("ver la miniatura dejó %d archivos en la carpeta de fotos", len(es))
	}

	quiereErrorMsj(t, a.bin("GET", rutaEAN+falso.EANNoEncontrado+"/foto-sugerida", nil, nil), 404, "sin_foto_sugerida", "No hay una foto sugerida para ese código.")
	quiereErrorMsj(t, a.bin("GET", rutaEAN+"123/foto-sugerida", nil, nil), 404, "sin_foto_sugerida", "No hay una foto sugerida para ese código.")
	if w := a.bin("GET", rutaEAN+"abc/foto-sugerida", nil, nil); w.Code != http.StatusBadRequest {
		t.Errorf("código con letras: %d; quiero 400", w.Code)
	}
}

// descargadorRoto falla siempre.
type descargadorRoto struct{}

func (descargadorRoto) Descargar(context.Context, string) ([]byte, error) {
	return nil, errors.New("host no permitido")
}

// RF-12, RF-56: «Usar esta foto» con el código del producto la guarda como su foto, con la atribución; la ficha
// del producto la devuelve.
func TestHTTP_FotoSugerida_Usar(t *testing.T) {
	a := nuevaAPISugerida(t)
	a.pedir("GET", rutaEAN+falso.EANEncontrado, nil).quiere(t, http.StatusOK)
	p := id(t, a.pedir("POST", "/api/productos", a.yerba("4001")).quiere(t, 201).objeto(t))
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", p), codigo(falso.EANEncontrado, 1, nil)).quiere(t, 201)
	ruta := fmt.Sprintf("/api/productos/%d/foto/sugerida", p)

	// Antes: el detalle trae foto_atribucion null.
	det := a.pedir("GET", fmt.Sprintf("/api/productos/%d", p), nil).quiere(t, 200).objeto(t)
	if v, hay := det["foto_atribucion"]; !hay || v != nil {
		t.Errorf("foto_atribucion = %#v (presente %v); quiero null", v, hay)
	}

	m := a.pedir("POST", ruta, map[string]any{"codigo": falso.EANEncontrado}).quiere(t, http.StatusOK).objeto(t)
	if !strings.HasPrefix(texto(t, m, "foto_url"), fmt.Sprintf("/api/productos/%d/foto?v=", p)) || texto(t, m, "formato") != "png" {
		t.Errorf("respuesta = %v", m)
	}
	atrib, _ := m["atribucion"].(map[string]any)
	if atrib == nil || atrib["fuente"] != "falso" || atrib["enlace"] != falso.FichaEncontrado {
		t.Errorf("atribucion = %#v", m["atribucion"])
	}
	if w := a.bin("GET", fmt.Sprintf("/api/productos/%d/foto", p), nil, nil); w.Code != 200 || w.Header().Get("Content-Type") != "image/png" {
		t.Errorf("la foto del producto: %d %s", w.Code, w.Header().Get("Content-Type"))
	}
	det = a.pedir("GET", fmt.Sprintf("/api/productos/%d", p), nil).quiere(t, 200).objeto(t)
	da, _ := det["foto_atribucion"].(map[string]any)
	if da == nil || da["fuente"] != "falso" || da["licencia"] != "" || da["enlace"] != falso.FichaEncontrado {
		t.Errorf("foto_atribucion del detalle = %#v", det["foto_atribucion"])
	}
	// El archivo de atribución queda al lado de la foto.
	es, _ := filepath.Glob(filepath.Join(a.dir, "*.atribucion.json"))
	if len(es) != 1 {
		t.Fatalf("archivos de atribución = %v; quiero 1", es)
	}
	crudo, _ := os.ReadFile(es[0])
	var guardada map[string]string
	if err := json.Unmarshal(crudo, &guardada); err != nil || guardada["fuente"] != "falso" {
		t.Errorf("archivo de atribución = %s", crudo)
	}

	// Rechazos: nunca se acepta una dirección, solo el código del producto.
	a.pedir("POST", ruta, map[string]any{"url": "https://malo.example/a.jpg"}).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", ruta, map[string]any{"codigo": "https://malo.example/a.jpg"}).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", ruta, `no es json`).quiereError(t, 400, "datos_invalidos")
	a.pedir("POST", ruta, map[string]any{"codigo": falso.EANNoEncontrado}).quiereError(t, 404, "sin_foto_sugerida")
	a.pedir("POST", "/api/productos/abc/foto/sugerida", map[string]any{"codigo": falso.EANEncontrado}).quiereError(t, 400, "datos_invalidos")
	otro := a.yerba("4002")
	otro["nombre"] = "Otra yerba"
	o := id(t, a.pedir("POST", "/api/productos", otro).quiere(t, 201).objeto(t))
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/foto/sugerida", o), map[string]any{"codigo": falso.EANEncontrado}).quiereError(t, 400, "datos_invalidos")
	if w := a.bin("GET", fmt.Sprintf("/api/productos/%d/foto", o), nil, nil); w.Code != 404 {
		t.Errorf("el otro producto quedó con foto: %d", w.Code)
	}
}

// RF-12: si la foto no se puede bajar, el alta no se rompe: 502 con un mensaje claro y el producto sin foto.
func TestHTTP_FotoSugerida_DescargaFalla(t *testing.T) {
	a := nuevaAPISugerida(t)
	a.svc.FijarDescargadorFotoEAN(descargadorRoto{})
	a.pedir("GET", rutaEAN+falso.EANEncontrado, nil).quiere(t, http.StatusOK)
	p := id(t, a.pedir("POST", "/api/productos", a.yerba("4001")).quiere(t, 201).objeto(t))
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", p), codigo(falso.EANEncontrado, 1, nil)).quiere(t, 201)
	const msj = "No se pudo traer la foto sugerida. Probá de nuevo o subí una foto."
	quiereErrorMsj(t, a.bin("GET", rutaMiniatura, nil, nil), 502, "foto_sugerida_no_disponible", msj)
	cuerpo, _ := json.Marshal(map[string]any{"codigo": falso.EANEncontrado})
	quiereErrorMsj(t, a.bin("POST", fmt.Sprintf("/api/productos/%d/foto/sugerida", p), cuerpo, nil), 502, "foto_sugerida_no_disponible", msj)
	if w := a.bin("GET", fmt.Sprintf("/api/productos/%d/foto", p), nil, nil); w.Code != 404 {
		t.Errorf("el producto quedó con foto: %d", w.Code)
	}
}

// RF-12 (T-NUE-28): un producto ya cargado con su código puede pedir la foto sugerida aunque nunca se haya
// consultado; buscar no baja la foto y usarla la guarda con su atribución.
func TestHTTP_FotoSugerida_ProductoGuardado_RF12(t *testing.T) {
	a := nuevaAPISugerida(t)
	y := id(t, a.pedir("POST", "/api/productos", a.yerba("5001")).quiere(t, http.StatusCreated).objeto(t))
	ruta := fmt.Sprintf("/api/productos/%d/foto/sugerida", y)
	a.pedir("POST", ruta+"/buscar", nil).quiereError(t, http.StatusNotFound, "sin_foto_sugerida")
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", y), codigo(falso.EANEncontrado, 1, nil)).quiere(t, http.StatusCreated)
	m := a.pedir("POST", ruta+"/buscar", nil).quiere(t, http.StatusOK).objeto(t)
	// ADR 0135: cada opción lleva su fuente en la dirección; la primera va también suelta.
	const urlFalso = rutaMiniatura + "?fuente=falso"
	if m["codigo"] != falso.EANEncontrado || m["url"] != urlFalso || m["fuente"] != "falso" {
		t.Fatalf("sugerida = %v", m)
	}
	ops, _ := m["opciones"].([]any)
	if len(ops) != 1 {
		t.Fatalf("opciones = %v; quiero 1", m["opciones"])
	}
	if op, _ := ops[0].(map[string]any); op["codigo"] != falso.EANEncontrado || op["url"] != urlFalso || op["fuente"] != "falso" {
		t.Errorf("opción = %v", ops[0])
	}
	if a.descargas.Llamadas() != 0 {
		t.Error("buscar no tiene que bajar la foto")
	}
	a.pedir("POST", ruta, map[string]any{"codigo": falso.EANEncontrado}).quiere(t, http.StatusOK)
}
