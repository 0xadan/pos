// RF-11 RF-70 RN-02 RN-21 @PC-3 (T-PC3-09, tanda 2): API del tope anual del monotributo, con sesión y origen propio.
//
// Contrato fijado (JSON; importes *_centavos; porcentajes en pb; errores {"error":{"codigo","mensaje"}}):
//
//	GET  /api/fiscal/tope -> 200 {"aclaracion":string,"ventana":{"desde","hasta"},
//	       "cuits":[{"cuit","razon_social","categoria","tope_anual_centavos":int|null,"facturado_centavos","en_tramite_centavos",
//	                 "categoria_invalida":bool,"porcentaje_pb":int|null,"nivel":"sin_tope|normal|amarilla|roja|superado",
//	                 "margen_centavos":int|null,"proyeccion":{"tipo":"meses|sin_datos|superado|sin_tope","meses":int?}}],
//	       "cuit_sugerido":string|null,"recordatorio":null|{"vence":"AAAA-MM-DD"}}      (solo lectura, sin PIN)
//	GET  /api/fiscal/topes -> 200 [{"id","categoria","tope_anual_centavos","vigencia_desde"}]   (nunca null)
//	POST /api/fiscal/topes {categoria,tope_anual_centavos,vigencia_desde,pin} -> 201 {"id",...}
//	PUT  /api/fiscal/topes/{id} {tope_anual_centavos,vigencia_desde,pin} -> 200 {"id",...}
//	Errores: 400 datos_invalidos (también id no numérico y JSON roto), 403 pin_incorrecto, 404 no_existe,
//	         409 pin_requerido / tope_duplicado.
package http_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"pos/backend/internal/fiscal/fiscaltest"
)

type topeJSON struct {
	ID            int64  `json:"id"`
	Categoria     string `json:"categoria"`
	Tope          int64  `json:"tope_anual_centavos"`
	VigenciaDesde string `json:"vigencia_desde"`
}

func cuerpoTope(cat string, tope int64, vig, pin string) string {
	return fmt.Sprintf(`{"categoria":%q,"tope_anual_centavos":%d,"vigencia_desde":%q,"pin":%q}`, cat, tope, vig, pin)
}

func cuerpoEdicion(tope int64, vig, pin string) string {
	return fmt.Sprintf(`{"tope_anual_centavos":%d,"vigencia_desde":%q,"pin":%q}`, tope, vig, pin)
}

func listaTopes(t *testing.T, a *api) []topeJSON {
	t.Helper()
	cuerpo := a.get("/api/fiscal/topes").quiere(t, http.StatusOK).cuerpo
	if strings.TrimSpace(string(cuerpo)) == "null" {
		t.Fatal("GET topes devolvió null; quiero []")
	}
	var l []topeJSON
	if err := json.Unmarshal(cuerpo, &l); err != nil {
		t.Fatalf("JSON %s: %v", cuerpo, err)
	}
	return l
}

// RF-11 RN-21: alta y edición con PIN y auditoría, con todos los códigos de error del contrato.
func TestTope_HTTP(t *testing.T) {
	a := nuevaAPI(t)
	pin := string(fiscaltest.PIN)
	const base = "/api/fiscal/topes"
	cambios := func() int {
		return a.Contar(`SELECT count(*) FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA'`)
	}

	// Sesión y origen.
	a.hacer("GET", base, "", true, nil).quiere(t, http.StatusUnauthorized)
	a.hacer("GET", "/api/fiscal/tope", "", true, nil).quiere(t, http.StatusUnauthorized)
	a.hacer("POST", base, cuerpoTope("C", 1_500_000_000, "2026-01-01", pin), false, map[string]string{"Origin": "http://evil.example"}).quiere(t, http.StatusForbidden)
	if l := listaTopes(t, a); len(l) != 0 {
		t.Fatalf("topes iniciales = %+v; quiero [] (sin semilla)", l)
	}

	// Rechazos que no escriben ni auditan.
	for nombre, c := range map[string]struct {
		cuerpo, codigo string
		estado         int
	}{
		"sin PIN":          {cuerpoTope("C", 1_500_000_000, "2026-01-01", ""), "pin_requerido", http.StatusConflict},
		"PIN malo":         {cuerpoTope("C", 1_500_000_000, "2026-01-01", "0000"), "pin_incorrecto", http.StatusForbidden},
		"categoría L":      {cuerpoTope("L", 1_500_000_000, "2026-01-01", pin), "datos_invalidos", http.StatusBadRequest},
		"tope cero":        {cuerpoTope("C", 0, "2026-01-01", pin), "datos_invalidos", http.StatusBadRequest},
		"vigencia mala":    {cuerpoTope("C", 1, "1/1/2026", pin), "datos_invalidos", http.StatusBadRequest},
		"JSON roto":        {`{"categoria":`, "datos_invalidos", http.StatusBadRequest},
		"tope como número": {`{"categoria":"C","tope_anual_centavos":"mucho","vigencia_desde":"2026-01-01","pin":"` + pin + `"}`, "datos_invalidos", http.StatusBadRequest},
	} {
		if cod := a.post(base, c.cuerpo).quiere(t, c.estado).codigoError(t); cod != c.codigo {
			t.Errorf("%s: código %s; quiero %s", nombre, cod, c.codigo)
		}
	}
	if len(listaTopes(t, a)) != 0 || cambios() != 0 {
		t.Fatal("los rechazos guardaron o auditaron")
	}

	// Alta: 201 con la fila; la categoría llega normalizada.
	var c topeJSON
	if err := json.Unmarshal(a.post(base, cuerpoTope(" c ", 1_500_000_000, "2026-01-01", pin)).quiere(t, http.StatusCreated).cuerpo, &c); err != nil {
		t.Fatal(err)
	}
	if c.ID == 0 || c.Categoria != "C" || c.Tope != 1_500_000_000 || c.VigenciaDesde != "2026-01-01" {
		t.Fatalf("alta = %+v", c)
	}
	if cambios() != 1 {
		t.Errorf("auditorías = %d; quiero 1", cambios())
	}
	// Duplicado y otra vigencia.
	if cod := a.post(base, cuerpoTope("C", 1, "2026-01-01", pin)).quiere(t, http.StatusConflict).codigoError(t); cod != "tope_duplicado" {
		t.Errorf("duplicado: código %s; quiero tope_duplicado", cod)
	}
	a.post(base, cuerpoTope("C", 1_700_000_000, "2026-08-01", pin)).quiere(t, http.StatusCreated)
	if l := listaTopes(t, a); len(l) != 2 || l[0].VigenciaDesde != "2026-01-01" || l[1].VigenciaDesde != "2026-08-01" {
		t.Fatalf("lista = %+v; quiero las dos vigencias de C en orden", l)
	}

	// Edición.
	ruta := fmt.Sprintf("%s/%d", base, c.ID)
	for nombre, cu := range map[string]struct {
		cuerpo, codigo string
		estado         int
	}{
		"sin PIN":          {cuerpoEdicion(1_600_000_000, "2026-01-01", ""), "pin_requerido", http.StatusConflict},
		"PIN malo":         {cuerpoEdicion(1_600_000_000, "2026-01-01", "0000"), "pin_incorrecto", http.StatusForbidden},
		"tope negativo":    {cuerpoEdicion(-5, "2026-01-01", pin), "datos_invalidos", http.StatusBadRequest},
		"vigencia ocupada": {cuerpoEdicion(1_600_000_000, "2026-08-01", pin), "tope_duplicado", http.StatusConflict},
	} {
		if cod := a.put(ruta, cu.cuerpo).quiere(t, cu.estado).codigoError(t); cod != cu.codigo {
			t.Errorf("editar, %s: código %s; quiero %s", nombre, cod, cu.codigo)
		}
	}
	a.put(base+"/9999", cuerpoEdicion(1, "2026-01-01", pin)).quiere(t, http.StatusNotFound)
	if cod := a.put(base+"/abc", cuerpoEdicion(1, "2026-01-01", pin)).quiere(t, http.StatusBadRequest).codigoError(t); cod != "datos_invalidos" {
		t.Errorf("id no numérico: código %s; quiero datos_invalidos", cod)
	}
	antes := cambios()
	var ed topeJSON
	if err := json.Unmarshal(a.put(ruta, cuerpoEdicion(1_600_000_000, "2026-02-01", pin)).quiere(t, http.StatusOK).cuerpo, &ed); err != nil {
		t.Fatal(err)
	}
	if ed.ID != c.ID || ed.Categoria != "C" || ed.Tope != 1_600_000_000 || ed.VigenciaDesde != "2026-02-01" {
		t.Fatalf("edición = %+v", ed)
	}
	if cambios() != antes+1 {
		t.Errorf("auditorías = %d; quiero %d", cambios(), antes+1)
	}
	var crudo string
	if err := a.Base.Lector().QueryRowContext(a.Ctx, `SELECT detalle_json FROM log_auditoria WHERE accion = 'CONFIGURACION_CAMBIADA' ORDER BY id DESC LIMIT 1`).Scan(&crudo); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(crudo, "tope_editado") || strings.Contains(crudo, pin) {
		t.Errorf("detalle = %s; quiero tope_editado y sin el PIN", crudo)
	}
}

// RF-11 RF-70 RN-02: forma del GET /api/fiscal/tope con un CUIT al 60% y otro sin tope cargado.
func TestTope_HTTP_Resumen(t *testing.T) {
	a := nuevaAPI(t)
	a.ConCertificado(fiscaltest.CuitA) // con certificado: solo los aptos se sugieren
	a.Sembrar(fiscaltest.CuitB, true)
	a.PuntoVenta(fiscaltest.CuitA, 2)
	a.SQL(`UPDATE cuit_monotributo SET categoria = 'C' WHERE cuit = ?`, fiscaltest.CuitA)
	a.post("/api/fiscal/topes", cuerpoTope("C", 1_000_000_000, "2026-01-01", string(fiscaltest.PIN))).quiere(t, http.StatusCreated)
	id := a.NuevoComprobante(fiscaltest.CuitA, fiscaltest.DatosComprobante{Monto: 600_000_000})
	a.SQL(`UPDATE comprobante_fiscal SET numero = 1, fecha_cbte = '2026-05-01' WHERE id = ?`, id)
	a.SQL(`UPDATE comprobante_fiscal SET estado = 'FacturadaCAE', cae = '70123456780001', cae_vto = '2027-01-10' WHERE id = ?`, id)

	cuerpo := a.get("/api/fiscal/tope").quiere(t, http.StatusOK).cuerpo
	var r struct {
		Aclaracion string `json:"aclaracion"`
		Ventana    struct{ Desde, Hasta string }
		Cuits      []struct {
			CUIT              string `json:"cuit"`
			Categoria         string `json:"categoria"`
			Tope              *int64 `json:"tope_anual_centavos"`
			Facturado         int64  `json:"facturado_centavos"`
			EnTramite         int64  `json:"en_tramite_centavos"`
			CategoriaInvalida bool   `json:"categoria_invalida"`
			PB                *int64 `json:"porcentaje_pb"`
			Nivel             string `json:"nivel"`
			Margen            *int64 `json:"margen_centavos"`
			Proyeccion        struct {
				Tipo  string `json:"tipo"`
				Meses *int64 `json:"meses"`
			} `json:"proyeccion"`
		} `json:"cuits"`
		Sugerido     *string `json:"cuit_sugerido"`
		Recordatorio *struct {
			Vence string `json:"vence"`
		} `json:"recordatorio"`
	}
	if err := json.Unmarshal(cuerpo, &r); err != nil {
		t.Fatalf("JSON %s: %v", cuerpo, err)
	}
	if r.Aclaracion == "" || r.Ventana.Desde != "2025-12-11" || r.Ventana.Hasta != "2026-12-11" || r.Recordatorio != nil {
		t.Errorf("aclaración %q, ventana %+v, recordatorio %+v", r.Aclaracion, r.Ventana, r.Recordatorio)
	}
	if len(r.Cuits) != 2 {
		t.Fatalf("cuits = %d; quiero 2: %s", len(r.Cuits), cuerpo)
	}
	x := r.Cuits[0]
	if x.CUIT != fiscaltest.CuitA || x.Categoria != "C" || x.Tope == nil || *x.Tope != 1_000_000_000 || x.Facturado != 600_000_000 ||
		x.EnTramite != 0 || x.PB == nil || *x.PB != 6000 || x.Nivel != "normal" || x.Margen == nil || *x.Margen != 400_000_000 ||
		x.Proyeccion.Tipo != "meses" || x.Proyeccion.Meses == nil || *x.Proyeccion.Meses != 5 {
		t.Errorf("A = %+v", x)
	}
	y := r.Cuits[1]
	if y.CUIT != fiscaltest.CuitB || y.Tope != nil || y.PB != nil || y.Margen != nil || y.Nivel != "sin_tope" || y.Proyeccion.Tipo != "sin_tope" {
		t.Errorf("B = %+v; quiero null en tope, porcentaje y margen, y nivel sin_tope", y)
	}
	if r.Sugerido == nil || *r.Sugerido != fiscaltest.CuitA {
		t.Errorf("cuit_sugerido = %v; quiero A", r.Sugerido)
	}
	// Los secretos nunca salen de acá.
	if strings.Contains(string(cuerpo), "cert") {
		t.Errorf("el resumen trae datos del certificado: %s", cuerpo)
	}
}
