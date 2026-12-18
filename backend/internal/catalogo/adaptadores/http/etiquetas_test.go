// RF-15 RF-13 @PC-1 (T-PC1-20, 02-plan.md "Diseño > API", decisión 4): cola
// de etiquetas por HTTP.
//
//	GET  /api/etiquetas?estado=PENDIENTE|IMPRESA|DESCARTADA → 200 [{id,producto_id,nombre,motivo,estado,impresa_en,created_at}]
//	POST /api/etiquetas {producto_id} | {codigo} → 201 la etiqueta (MANUAL)
//	POST /api/etiquetas/{id}/descartar → 204
//	POST /api/etiquetas/imprimir {ids} → 200 {impresas:[id…], fallida_id: id|null, mensaje}
//
// Una falla de la impresora no es error HTTP: la etiqueta queda PENDIENTE y
// la respuesta lo dice (hueco 13).
package http_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"testing"

	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/shared/raster"
)

const rutaEtiquetas = "/api/etiquetas"

// impresoraEtiquetasFalsa cumple servicio.ImpresoraEtiquetas; falla en la
// llamada fallarEn (1 = la primera; 0 = nunca).
type impresoraEtiquetasFalsa struct {
	mu       sync.Mutex
	llamadas int
	fallarEn int
	impresas []dominio.DatosEtiqueta
}

func (f *impresoraEtiquetasFalsa) ImprimirEtiqueta(_ context.Context, d dominio.DatosEtiqueta) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.llamadas++
	if f.llamadas == f.fallarEn {
		return errors.New("impresora sin papel")
	}
	f.impresas = append(f.impresas, d)
	return nil
}

// ImprimirImagen cumple el puerto de T-PC6-21 (etiquetas con modelo); estas pruebas no lo usan.
func (f *impresoraEtiquetasFalsa) ImprimirImagen(context.Context, *raster.Mapa) error { return nil }

func apiEtiquetas(t *testing.T) (*api, *impresoraEtiquetasFalsa) {
	t.Helper()
	a := nuevaAPI(t, true)
	imp := &impresoraEtiquetasFalsa{}
	a.svc.FijarImpresoraEtiquetas(imp)
	return a, imp
}

// RF-15 decisión 4: agregar, listar, descartar e imprimir.
func TestHTTP_Etiquetas(t *testing.T) {
	a, imp := apiEtiquetas(t)
	yerba := id(t, a.pedir("POST", "/api/productos", a.yerba("1001")).quiere(t, 201).objeto(t))
	a.pedir("POST", fmt.Sprintf("/api/productos/%d/codigos", yerba), map[string]any{
		"codigo": "7790000000010", "unidades_por_pack": 1, "precio_pack_centavos": nil,
	}).quiere(t, http.StatusCreated)
	jamon := id(t, a.pedir("POST", "/api/productos", a.jamon()).quiere(t, 201).objeto(t))

	ej := a.pedir("POST", rutaEtiquetas, map[string]any{"producto_id": jamon}).quiere(t, http.StatusCreated).objeto(t)
	if num(t, ej, "producto_id") != jamon || ej["nombre"] != "Jamón cocido" || ej["motivo"] != "PRODUCTO_NUEVO" ||
		ej["estado"] != "PENDIENTE" || ej["impresa_en"] != nil || ej["created_at"] == nil {
		t.Errorf("etiqueta = %v; quiero la del jamón (la del alta, PRODUCTO_NUEVO), PENDIENTE", ej)
	}
	ey := a.pedir("POST", rutaEtiquetas, map[string]any{"codigo": "7790000000010"}).quiere(t, http.StatusCreated).objeto(t)
	if num(t, ey, "producto_id") != yerba {
		t.Errorf("por código = %v; quiero la yerba", ey)
	}

	l := a.pedir("GET", rutaEtiquetas+"?estado=PENDIENTE", nil).quiere(t, 200).lista(t)
	if len(l) != 2 {
		t.Fatalf("pendientes = %v; quiero 2", l)
	}

	a.pedir("POST", fmt.Sprintf("%s/%d/descartar", rutaEtiquetas, id(t, ej)), nil).quiere(t, http.StatusNoContent)
	a.pedir("POST", fmt.Sprintf("%s/%d/descartar", rutaEtiquetas, id(t, ej)), nil).
		quiereError(t, http.StatusConflict, "etiqueta_no_pendiente")
	if l := a.pedir("GET", rutaEtiquetas+"?estado=DESCARTADA", nil).quiere(t, 200).lista(t); len(l) != 1 {
		t.Errorf("descartadas = %v; quiero 1", l)
	}

	r := a.pedir("POST", rutaEtiquetas+"/imprimir", map[string]any{"ids": []int64{id(t, ey)}}).quiere(t, 200).objeto(t)
	impresas, _ := r["impresas"].([]any)
	if len(impresas) != 1 || r["fallida_id"] != nil {
		t.Errorf("imprimir = %v; quiero impresas [%d] y fallida_id null", r, id(t, ey))
	}
	if len(imp.impresas) != 1 || imp.impresas[0].CodigoBarras != "7790000000010" || imp.impresas[0].PrecioCentavos != 450000 {
		t.Errorf("impresora = %+v; quiero la yerba a $4.500 con su EAN", imp.impresas)
	}
	ims := a.pedir("GET", rutaEtiquetas+"?estado=IMPRESA", nil).quiere(t, 200).lista(t)
	if len(ims) != 1 || ims[0]["impresa_en"] == nil {
		t.Errorf("impresas = %v; quiero 1 con impresa_en", ims)
	}
	if l := a.pedir("GET", rutaEtiquetas+"?estado=PENDIENTE", nil).quiere(t, 200).lista(t); len(l) != 0 {
		t.Errorf("pendientes = %v; quiero ninguna", l)
	}
}

// RF-15 hueco 13: si la impresora falla, 200 con fallida_id y mensaje; queda PENDIENTE.
func TestHTTP_Etiquetas_FallaImpresora(t *testing.T) {
	a, imp := apiEtiquetas(t)
	imp.fallarEn = 1
	yerba := id(t, a.pedir("POST", "/api/productos", a.yerba("1001")).quiere(t, 201).objeto(t))
	et := id(t, a.pedir("POST", rutaEtiquetas, map[string]any{"producto_id": yerba}).quiere(t, 201).objeto(t))

	r := a.pedir("POST", rutaEtiquetas+"/imprimir", map[string]any{"ids": []int64{et}}).quiere(t, 200).objeto(t)
	impresas, _ := r["impresas"].([]any)
	if len(impresas) != 0 || num(t, r, "fallida_id") != et {
		t.Errorf("imprimir = %v; quiero impresas [] y fallida_id %d", r, et)
	}
	if m, _ := r["mensaje"].(string); m == "" {
		t.Errorf("mensaje vacío: %v", r)
	}
	if l := a.pedir("GET", rutaEtiquetas+"?estado=PENDIENTE", nil).quiere(t, 200).lista(t); len(l) != 1 {
		t.Errorf("pendientes = %v; quiero 1", l)
	}
}

// RF-15: validación de los pedidos.
func TestHTTP_Etiquetas_Errores(t *testing.T) {
	a, _ := apiEtiquetas(t)
	yerba := id(t, a.pedir("POST", "/api/productos", a.yerba("1001")).quiere(t, 201).objeto(t))
	var generico int64
	if err := a.base.Lector().QueryRowContext(t.Context(),
		"SELECT id FROM producto WHERE codigo_generico = '01'").Scan(&generico); err != nil {
		t.Fatal(err)
	}

	for nombre, cuerpo := range map[string]any{
		"vacío": map[string]any{}, "los dos": map[string]any{"producto_id": yerba, "codigo": "1001"},
		"id no positivo": map[string]any{"producto_id": 0}, "no JSON": "{",
	} {
		t.Run("agregar "+nombre, func(t *testing.T) {
			a.pedir("POST", rutaEtiquetas, cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos")
		})
	}
	a.pedir("POST", rutaEtiquetas, map[string]any{"producto_id": generico}).
		quiereError(t, http.StatusConflict, "etiqueta_sin_precio")
	a.pedir("POST", rutaEtiquetas, map[string]any{"producto_id": 99_999}).quiereError(t, http.StatusNotFound, "no_existe")
	a.pedir("POST", rutaEtiquetas, map[string]any{"codigo": "7790000000997"}).quiereError(t, http.StatusNotFound, "no_existe")

	a.pedir("GET", rutaEtiquetas+"?estado=OTRO", nil).quiereError(t, http.StatusBadRequest, "datos_invalidos")
	a.pedir("POST", rutaEtiquetas+"/99999/descartar", nil).quiereError(t, http.StatusNotFound, "no_existe")
	a.pedir("POST", rutaEtiquetas+"/abc/descartar", nil).quiereError(t, http.StatusBadRequest, "datos_invalidos")

	for nombre, cuerpo := range map[string]any{
		"ids vacíos": map[string]any{"ids": []int64{}}, "sin ids": map[string]any{},
		"ids null": map[string]any{"ids": nil}, "id no positivo": map[string]any{"ids": []int64{0}},
	} {
		t.Run("imprimir "+nombre, func(t *testing.T) {
			a.pedir("POST", rutaEtiquetas+"/imprimir", cuerpo).quiereError(t, http.StatusBadRequest, "datos_invalidos")
		})
	}
}
