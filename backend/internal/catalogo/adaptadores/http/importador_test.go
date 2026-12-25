// RF-49, CP-12, @PC-1 HU-05, RF-37, RN-21, RNF-12, RNF-04: API HTTP del
// importador StarPOS (config, previsualizar, importar multipart/text-csv hasta
// 10 MiB con 413 archivo_muy_grande, exportar csv/json y 409 falta_dueno).
// T-PC1-06.
package http_test

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	catalogohttp "pos/backend/internal/catalogo/adaptadores/http"
	"pos/backend/internal/catalogo/adaptadores/sqlite"
	"pos/backend/internal/catalogo/dominio"
	"pos/backend/internal/catalogo/servicio"
	"pos/backend/internal/shared/auditoria"
	"pos/backend/internal/shared/servidor"
)

type respuestaHTTP struct {
	codigo  int
	cuerpo  []byte
	headers http.Header
}

func leerCSVRepoHTTP(t *testing.T, nombre string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "..", "testdata", "starpos", nombre))
	if err != nil {
		t.Fatalf("leer testdata/starpos/%s: %v", nombre, err)
	}
	return b
}

func (a *api) pedirMultipart(ruta, nombreArchivo string, archivoBytes []byte, opcionesJSON string) respuestaHTTP {
	a.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if archivoBytes != nil {
		fw, err := mw.CreateFormFile("archivo", nombreArchivo)
		if err != nil {
			a.t.Fatal(err)
		}
		if _, err := fw.Write(archivoBytes); err != nil {
			a.t.Fatal(err)
		}
	}
	if opcionesJSON != "" {
		if err := mw.WriteField("opciones", opcionesJSON); err != nil {
			a.t.Fatal(err)
		}
	}
	if err := mw.Close(); err != nil {
		a.t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, ruta, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	w := httptest.NewRecorder()
	a.mux.ServeHTTP(w, req)
	return respuestaHTTP{codigo: w.Code, cuerpo: w.Body.Bytes(), headers: w.Header()}
}

func (a *api) pedirCrudo(metodo, ruta, contentType string, cuerpo []byte) respuestaHTTP {
	a.t.Helper()
	req := httptest.NewRequest(metodo, ruta, bytes.NewReader(cuerpo))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	w := httptest.NewRecorder()
	a.mux.ServeHTTP(w, req)
	return respuestaHTTP{codigo: w.Code, cuerpo: w.Body.Bytes(), headers: w.Header()}
}

func (r respuestaHTTP) aRespuesta() respuesta {
	return respuesta{codigo: r.codigo, cuerpo: r.cuerpo}
}

// RF-49, CP-12, @PC-1 HU-05, RF-37, RN-21, RNF-12: config, previsualización,
// importación multipart (ARTICULOS1.csv > 64 KiB) y text/csv (; Windows-1252),
// actualización con historial IMPORTACION y exportación CSV/JSON.
func TestAPI_ImportarStarPOS_FlujoCompleto_CP12(t *testing.T) {
	a := nuevaAPI(t, true)

	// 1. GET config vigente.
	cfg := a.pedir(http.MethodGet, "/api/catalogo/importar/starpos/config", nil).quiere(t, 200).objeto(t)
	if num(t, cfg, "referencia_inicial") != 50000 || num(t, cfg, "max_archivo_bytes") != 10<<20 ||
		cfg["sumar_iva_al_costo"] != true || cfg["incluir_inactivos"] != false || cfg["actualizar_existentes"] != false {
		t.Errorf("config = %v", cfg)
	}
	eq, ok := cfg["equivalencias"].(map[string]any)
	if !ok {
		t.Fatalf("falta equivalencias en config: %v", cfg)
	}
	prefijos, _ := eq["prefijos"].(map[string]any)
	if prefijos["Ver"] != "04" || prefijos["HU"] != "05" {
		t.Errorf("prefijos = %v", prefijos)
	}

	// 2. Previsualizar ARTICULOS1.csv (~435 KiB > 64 KiB) por multipart sin escribir en SQLite.
	rawArt1 := leerCSVRepoHTTP(t, "ARTICULOS1.csv")
	prev := a.pedirMultipart("/api/catalogo/importar/starpos/previsualizar", "ARTICULOS1.csv", rawArt1, "").
		aRespuesta().quiere(t, 200).objeto(t)
	prevTot := prev["totales"].(map[string]any)
	if num(t, prevTot, "leidos") != 1934 || num(t, prevTot, "importados") != 1899 ||
		num(t, prevTot, "descartados_genericos") != 4 || num(t, prevTot, "inactivos_omitidos") != 31 ||
		num(t, prevTot, "renumerados") != 292 {
		t.Fatalf("totales previsualizar = %v", prevTot)
	}
	if n := a.contar("SELECT count(*) FROM producto"); n != 6 {
		t.Fatalf("previsualizar escribió productos (%d)", n)
	}

	// 3. Importar ARTICULOS1.csv por multipart.
	imp := a.pedirMultipart("/api/catalogo/importar/starpos", "ARTICULOS1.csv", rawArt1, "")
	imp.aRespuesta().quiere(t, 200)
	impObj := imp.aRespuesta().objeto(t)
	impTot := impObj["totales"].(map[string]any)
	if num(t, impTot, "importados") != 1899 || num(t, impTot, "errores") != 0 {
		t.Fatalf("totales importar = %v", impTot)
	}
	if n := a.contar("SELECT count(*) FROM producto WHERE activo = 1"); n != 1905 {
		t.Errorf("productos activos = %d; quiero 1905", n)
	}
	// Verificar *_centavos enteros en el JSON de detalle.
	detalles := impObj["detalle"].([]any)
	if len(detalles) != 1934 {
		t.Fatalf("len(detalle) = %d; quiero 1934", len(detalles))
	}
	primero := detalles[0].(map[string]any)
	_ = num(t, primero, "precio_centavos")
	_ = num(t, primero, "costo_centavos")

	// 4. Importar CSV ";" Windows-1252 con "Azúcar" vía text/csv y query param.
	csvWin := bytes.Join([][]byte{
		[]byte("referencia;nombre;barra;precio;costo;iva;tipo;activo"),
		[]byte("7001;Az\xfacar Org\xe1nica 500g;7790007000011;350.0;200.0;21.0;NORMAL;S"),
		[]byte("1523;Verduleria;Ver1356;0.0;0.0;21.0;PRECIO-LIBRE;S"),
	}, []byte("\n"))
	rText := a.pedirCrudo(http.MethodPost, "/api/catalogo/importar/starpos?sumar_iva_al_costo=false", "text/csv", csvWin)
	rText.aRespuesta().quiere(t, 200)
	var nombreAzucar string
	var costoAzucar int64
	if err := a.base.Lector().QueryRowContext(t.Context(),
		"SELECT nombre, costo_centavos FROM producto WHERE referencia = '7001' AND activo = 1").
		Scan(&nombreAzucar, &costoAzucar); err != nil {
		t.Fatalf("leer 7001: %v", err)
	}
	if nombreAzucar != "Azúcar Orgánica 500g" || costoAzucar != 20_000 {
		t.Errorf("7001 = (%q, %d); quiero (\"Azúcar Orgánica 500g\", 20000)", nombreAzucar, costoAzucar)
	}

	// 5. Reimportar con actualizar_existentes=true → HISTORIAL_PRECIO IMPORTACION y LOG_AUDITORIA.
	a.reloj.Avanzar(time.Minute)
	csvAct := []byte("referencia;nombre;barra;precio;costo;iva\n505;Fugaz Azúcar 1kg;7798918990188;150.0;82.6446;21.0\n")
	act := a.pedirMultipart("/api/catalogo/importar/starpos", "act.csv", csvAct, `{"actualizar_existentes":true}`)
	act.aRespuesta().quiere(t, 200)
	actObj := act.aRespuesta().objeto(t)
	if num(t, actObj["totales"].(map[string]any), "actualizados") != 1 {
		t.Fatalf("actualizados = %v; quiero 1", actObj["totales"])
	}
	var prod505 int64
	if err := a.base.Lector().QueryRowContext(t.Context(),
		"SELECT id FROM producto WHERE referencia = '505' AND activo = 1").Scan(&prod505); err != nil {
		t.Fatal(err)
	}
	if n := a.contar("SELECT count(*) FROM historial_precio WHERE producto_id = ? AND origen = 'IMPORTACION'", prod505); n != 2 {
		t.Errorf("historial IMPORTACION para 505 = %d; quiero 2", n)
	}
	if n := a.contar("SELECT count(*) FROM log_auditoria WHERE entidad_id = ? AND accion IN ('PRECIO_CAMBIADO','COSTO_CAMBIADO')", prod505); n != 2 {
		t.Errorf("auditoría para 505 = %d; quiero 2", n)
	}

	// 6. Exportar resumen de la importación de ARTICULOS1 (> 64 KiB) en CSV y JSON.
	expCSV := a.pedirCrudo(http.MethodPost, "/api/catalogo/importar/starpos/exportar?formato=csv", "application/json", imp.cuerpo)
	if expCSV.codigo != 200 {
		t.Fatalf("exportar csv = %d %s", expCSV.codigo, expCSV.cuerpo)
	}
	if ct := expCSV.headers.Get("Content-Type"); ct != "text/csv; charset=utf-8" {
		t.Errorf("Content-Type = %q; quiero text/csv; charset=utf-8", ct)
	}
	if cd := expCSV.headers.Get("Content-Disposition"); cd != `attachment; filename="resumen-importacion.csv"` {
		t.Errorf("Content-Disposition = %q", cd)
	}
	if xcto := expCSV.headers.Get("X-Content-Type-Options"); xcto != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q; quiero nosniff", xcto)
	}
	if !strings.Contains(string(expCSV.cuerpo), "Arcor Azúcar Mascabo 500g") ||
		!strings.Contains(string(expCSV.cuerpo), "Cepita Naranja 1,5L") {
		t.Error("el CSV exportado no preserva Azúcar o Cepita Naranja 1,5L")
	}
	if _, err := csv.NewReader(bytes.NewReader(expCSV.cuerpo)).ReadAll(); err != nil {
		t.Errorf("CSV exportado inválido: %v", err)
	}

	expJSON := a.pedirCrudo(http.MethodPost, "/api/catalogo/importar/starpos/exportar?formato=json", "application/json", imp.cuerpo)
	if expJSON.codigo != 200 {
		t.Fatalf("exportar json = %d %s", expJSON.codigo, expJSON.cuerpo)
	}
	if mt, _, _ := mime.ParseMediaType(expJSON.headers.Get("Content-Type")); mt != "application/json" {
		t.Errorf("Content-Type json = %q", expJSON.headers.Get("Content-Type"))
	}
	var roundTrip map[string]any
	if err := json.Unmarshal(expJSON.cuerpo, &roundTrip); err != nil {
		t.Errorf("JSON exportado inválido: %v", err)
	}

	// 7. Rechazos 400 datos_invalidos (campos desconocidos, sin archivo, query inválida).
	a.pedirMultipart("/api/catalogo/importar/starpos/previsualizar", "a.csv", csvAct, `{"campo_raro":true}`).
		aRespuesta().quiereError(t, 400, "datos_invalidos")
	a.pedirMultipart("/api/catalogo/importar/starpos/previsualizar", "", nil, "").
		aRespuesta().quiereError(t, 400, "datos_invalidos")
	a.pedirCrudo(http.MethodPost, "/api/catalogo/importar/starpos?sumar_iva_al_costo=quizas", "text/csv", csvWin).
		aRespuesta().quiereError(t, 400, "datos_invalidos")
	a.pedirCrudo(http.MethodPost, "/api/catalogo/importar/starpos/exportar?formato=csv", "application/json", []byte(`{"extra":1}`)).
		aRespuesta().quiereError(t, 400, "datos_invalidos")
	a.pedirCrudo(http.MethodPost, "/api/catalogo/importar/starpos/exportar?formato=xml", "application/json", imp.cuerpo).
		aRespuesta().quiereError(t, 400, "datos_invalidos")
}

// csvDeTamanoExacto arma un CSV válido de exactamente tamanoBytes bytes usando
// una columna extra no mapeada para rellenar sin generar miles de filas en SQLite.
func csvDeTamanoExacto(t *testing.T, tamanoBytes int) []byte {
	t.Helper()
	cabecera := "referencia;nombre;barra;precio;extra\n"
	prefijo := "5000;Producto Grande;7790001000011;100.0;"
	if tamanoBytes <= len(cabecera)+len(prefijo)+1 {
		t.Fatalf("tamaño %d muy chico", tamanoBytes)
	}
	var buf bytes.Buffer
	buf.Grow(tamanoBytes)
	buf.WriteString(cabecera)
	buf.WriteString(prefijo)
	relleno := tamanoBytes - buf.Len() - 1
	buf.Write(bytes.Repeat([]byte{'x'}, relleno))
	buf.WriteByte('\n')
	if buf.Len() != tamanoBytes {
		t.Fatalf("len=%d != %d", buf.Len(), tamanoBytes)
	}
	return buf.Bytes()
}

// RF-49, RNF-04: acepta exactamente 10 MiB y rechaza con 413 archivo_muy_grande
// al superar 10 MiB + 1 byte, dejando intacto el tope de 64 KiB en opciones y JSON común.
func TestAPI_ImportarStarPOS_Limite10MiB_413(t *testing.T) {
	a := nuevaAPI(t, true)
	const diezMiB = 10 << 20

	exacto := csvDeTamanoExacto(t, diezMiB)
	excedido := csvDeTamanoExacto(t, diezMiB+1)

	// Exactamente 10 MiB: aceptado en text/csv y multipart.
	a.pedirCrudo(http.MethodPost, "/api/catalogo/importar/starpos/previsualizar", "text/csv", exacto).
		aRespuesta().quiere(t, 200)
	a.pedirMultipart("/api/catalogo/importar/starpos/previsualizar", "10mib.csv", exacto, "").
		aRespuesta().quiere(t, 200)
	a.pedirMultipart("/api/catalogo/importar/starpos", "10mib.csv", exacto, "").
		aRespuesta().quiere(t, 200)

	// 10 MiB + 1 byte: 413 archivo_muy_grande en todos los endpoints de carga y exportar.
	a.pedirCrudo(http.MethodPost, "/api/catalogo/importar/starpos/previsualizar", "text/csv", excedido).
		aRespuesta().quiereError(t, http.StatusRequestEntityTooLarge, "archivo_muy_grande")
	a.pedirCrudo(http.MethodPost, "/api/catalogo/importar/starpos", "text/csv", excedido).
		aRespuesta().quiereError(t, http.StatusRequestEntityTooLarge, "archivo_muy_grande")
	a.pedirMultipart("/api/catalogo/importar/starpos/previsualizar", "grande.csv", excedido, "").
		aRespuesta().quiereError(t, http.StatusRequestEntityTooLarge, "archivo_muy_grande")
	a.pedirMultipart("/api/catalogo/importar/starpos", "grande.csv", excedido, "").
		aRespuesta().quiereError(t, http.StatusRequestEntityTooLarge, "archivo_muy_grande")

	jsonGigante := append([]byte(`{"formato":{"codificacion":"`+strings.Repeat("a", diezMiB)+`"}}`), '\n')
	a.pedirCrudo(http.MethodPost, "/api/catalogo/importar/starpos/exportar?formato=csv", "application/json", jsonGigante).
		aRespuesta().quiereError(t, http.StatusRequestEntityTooLarge, "archivo_muy_grande")

	// Tope de 64 KiB intacto en opciones y endpoints JSON comunes.
	opcionesGigantes := `{"actualizar_existentes":false,"mapeo":{"nombre":"` + strings.Repeat("n", 64<<10) + `"}}`
	a.pedirMultipart("/api/catalogo/importar/starpos/previsualizar", "ok.csv", []byte("referencia;nombre;precio\n5001;Ok;10.0\n"), opcionesGigantes).
		aRespuesta().quiereError(t, 400, "datos_invalidos")
	a.pedir(http.MethodPost, "/api/productos", `{"nombre":"`+strings.Repeat("a", 70_000)+`"}`).
		quiereError(t, 400, "datos_invalidos")
}

// RN-21, RF-37, RF-49: 409 falta_dueno en rioplatense y sin escrituras parciales
// al reimportar actualizando precios/costos cuando el Dueño no tiene PIN.
func TestAPI_ImportarStarPOS_FaltaDueno_409(t *testing.T) {
	a := armarAPI(t, true) // Dueño sin PIN
	csvInicial := []byte("referencia;nombre;barra;precio\n5001;Yerba Test;7790001000011;100.0\n")
	a.pedirMultipart("/api/catalogo/importar/starpos", "ini.csv", csvInicial, "").
		aRespuesta().quiere(t, 200)

	csvAct := []byte(
		"referencia;nombre;barra;precio\n" +
			"5002;Producto Que No Debe Quedar;7790001000028;200.0\n" +
			"5001;Yerba Test;7790001000011;150.0\n",
	)
	r := a.pedirMultipart("/api/catalogo/importar/starpos", "act.csv", csvAct, `{"actualizar_existentes":true}`)
	r.aRespuesta().quiereError(t, http.StatusConflict, "falta_dueno")
	if !strings.Contains(string(r.cuerpo), "Primero configurá el PIN del Dueño") {
		t.Errorf("mensaje = %s; quiero mención en rioplatense al PIN del Dueño", r.cuerpo)
	}
	if n := a.contar("SELECT count(*) FROM producto WHERE referencia = '5002'"); n != 0 {
		t.Errorf("quedó 5002 tras 409 falta_dueno")
	}
	var precio int64
	if err := a.base.Lector().QueryRowContext(t.Context(),
		"SELECT precio_venta_centavos FROM producto WHERE referencia = '5001'").Scan(&precio); err != nil {
		t.Fatal(err)
	}
	if precio != 10_000 {
		t.Errorf("precio de 5001 = %d; quiero 10000 sin modificar", precio)
	}
}

// CWE-1236, RF-49: exportación CSV HTTP con X-Content-Type-Options: nosniff,
// neutralización de payloads (=, +, -, @, \t, \r) y mensaje de tope dinámico.
func TestAPI_ImportarStarPOS_ExportarSanitizaFormulas_CWE1236(t *testing.T) {
	a := nuevaAPI(t, true)

	payload := `{
		"formato": {"codificacion": "UTF-8", "separador": ";", "columnas_detectadas": [], "mapeo_aplicado": {}},
		"totales": {"leidos": 6, "importados": 6, "actualizados": 0, "sin_cambios": 0, "descartados": 0, "descartados_genericos": 0, "inactivos_omitidos": 0, "renumerados": 0, "advertencias": 0, "duplicados": 0, "errores": 0, "categorias_a_crear": [], "categorias_creadas": []},
		"detalle": [
			{"fila": 2, "resultado": "IMPORTADO", "nombre": "=CMD|' /C calc'!A0", "precio_centavos": 100, "costo_centavos": 50, "mensaje": "Importado"},
			{"fila": 3, "resultado": "IMPORTADO", "nombre": "+1+1", "precio_centavos": 100, "costo_centavos": 50, "mensaje": "Importado"},
			{"fila": 4, "resultado": "IMPORTADO", "nombre": "-1+1", "precio_centavos": 100, "costo_centavos": 50, "mensaje": "Importado"},
			{"fila": 5, "resultado": "IMPORTADO", "nombre": "@SUM(1+1)", "precio_centavos": 100, "costo_centavos": 50, "mensaje": "Importado"},
			{"fila": 6, "resultado": "IMPORTADO", "nombre": "\t=1", "precio_centavos": 100, "costo_centavos": 50, "mensaje": "Importado"},
			{"fila": 7, "resultado": "IMPORTADO", "nombre": "\r=1", "precio_centavos": 100, "costo_centavos": 50, "mensaje": "Importado"}
		]
	}`
	exp := a.pedirCrudo(http.MethodPost, "/api/catalogo/importar/starpos/exportar?formato=csv", "application/json", []byte(payload))
	if exp.codigo != http.StatusOK {
		t.Fatalf("exportar = %d %s", exp.codigo, exp.cuerpo)
	}
	if xcto := exp.headers.Get("X-Content-Type-Options"); xcto != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q; quiero nosniff", xcto)
	}
	records, err := csv.NewReader(bytes.NewReader(exp.cuerpo)).ReadAll()
	if err != nil {
		t.Fatalf("CSV inválido: %v\n%s", err, exp.cuerpo)
	}
	if len(records) != 9 {
		t.Fatalf("len(records) = %d; quiero 9", len(records))
	}
	wants := []string{"'=CMD|' /C calc'!A0", "'+1+1", "'-1+1", "'@SUM(1+1)", "'\t=1", "'\r=1"}
	for i, want := range wants {
		got := records[3+i][8]
		if got != want {
			t.Errorf("fila %d nombre = %q; quiero %q", i, got, want)
		}
	}

	// Límite dinámico en 413 archivo_muy_grande (sin hardcodear "10 MiB").
	cfg := dominio.ConfigImportadorPorDefecto()
	cfg.MaxArchivoBytes = 2048
	aud := auditoria.NuevoServicio(a.reloj, a.base, servicio.Acciones()...)
	svc := servicio.NuevoConConfig(a.base, sqlite.NuevoRepositorio(a.base), a.reloj, aud, cfg)
	mux := conCaja(servidor.NuevoMux("v-prueba", catalogohttp.Rutas(svc)))

	req := httptest.NewRequest(http.MethodPost, "/api/catalogo/importar/starpos/previsualizar", bytes.NewReader(bytes.Repeat([]byte("a"), 2049)))
	req.Header.Set("Content-Type", "text/csv")
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	if w.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d; quiero 413", w.Code)
	}
	if !strings.Contains(w.Body.String(), "2 KiB") || strings.Contains(w.Body.String(), "10 MiB") {
		t.Errorf("body 413 = %s; quiero 2 KiB sin 10 MiB hardcodeado", w.Body.String())
	}
}
