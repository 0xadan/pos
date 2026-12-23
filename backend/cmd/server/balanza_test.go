// T-PC4-01, tanda 3 (proceso): etiquetas de balanza y exportación de PLU en el
// servidor real (run), con sesión y adaptadores falsos. RF-03, RN-06, RN-17,
// RN-20, RN-21, 10.4, ADR 0025, ADR 0028, @PC-4 HU-02. Sin hardware, sin red.
//
// Contrato que asumen estas pruebas:
//   - POST /api/balanza/plu/exportar (sesión + Origin propio, sin cuerpo) →
//     200 {archivo, cantidad, sin_precio, formato, cambiado}; falla de escritura →
//     503 {error:{codigo:"exportacion_plu_fallida", mensaje:"No se pudo escribir el
//     archivo de la balanza. Revisá la carpeta en Configuración."}}.
//   - Escaneo por la API de siempre (POST /api/caja/ticket/escanear): etiqueta
//     inválida = 400 etiqueta_balanza_invalida; PLU sin pesable = 404 plu_no_cargado.
//   - config/balanza.json {archivo_plu, formato_plu} en POS_DIR_CONFIG; sin el
//     archivo rigen los valores por defecto: ruta <POS_DIR_DATOS>/balanza/plu.csv y
//     formato "generico-1". Sección "balanza" de /api/configuracion con valores
//     {archivo_plu, formato_plu}; PUT con PIN, auditada (CONFIGURACION_CAMBIADA),
//     aplica en caliente (pendiente_reinicio=false).
//   - El manejador de PLUBalanzaExportacionPedida está registrado en el outbox:
//     crear un pesable por API deja el archivo escrito sin pedirlo.
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"pos/backend/internal/shared/flags"
	"strings"
	"testing"
	"time"

	"pos/backend/internal/shared/registro"
)

const (
	etiquetaJamon1200   = "2000101012009" // PLU 101, $1.200 (valor 01200, verificador 9)
	etiquetaInvalida    = "2000101012008"
	etiquetaPLU201      = "2000201012008" // PLU 201 sin producto
	mensajeExportFallo  = "No se pudo escribir el archivo de la balanza. Revisá la carpeta en Configuración."
	tiempoEsperaArchivo = 15 * time.Second
)

type cajaBalanza struct {
	cajaConfig
	dir string
}

func arrancarBalanza(t *testing.T, env map[string]string, dir string, tok registro.Secreto) cajaBalanza {
	t.Helper()
	return cajaBalanza{cajaConfig: arrancarConfig(t, env, tok), dir: dir}
}

// crearPesable da de alta un PESABLE por API y devuelve su id.
func (c cajaBalanza) crearPesable(nombre string, plu int, precioKg, costoKg int64) int64 {
	c.t.Helper()
	s, b := c.pedir("GET", "/api/categorias", nil, nil)
	var cats []struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &cats); s != http.StatusOK || err != nil || len(cats) == 0 {
		c.t.Fatalf("GET /api/categorias = %d %s", s, b)
	}
	s, b = c.pedir("POST", "/api/productos", map[string]any{
		"referencia": nil, "nombre": nombre, "marca": nil, "categoria_id": cats[0].ID,
		"proveedor_id": nil, "tipo": "PESABLE", "codigo_generico": nil, "plu": plu,
		"costo_centavos": costoKg, "precio_venta_centavos": nil, "precio_kg_centavos": precioKg,
		"margen_estimado_pb": nil,
	}, c.origin)
	if s != http.StatusCreated {
		c.t.Fatalf("POST /api/productos %s = %d %s", nombre, s, b)
	}
	var p struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(b, &p); err != nil || p.ID == 0 {
		c.t.Fatalf("alta = %s", b)
	}
	return p.ID
}

// crearLosCuatro da de alta los pesables del golden generico-1.csv.
func (c cajaBalanza) crearLosCuatro() {
	c.t.Helper()
	c.crearPesable("Jamón Cocido", 101, 1_200_000, 800_000)
	c.crearPesable("Queso Cremoso", 102, 985_050, 600_000)
	c.crearPesable("Pan Francés", 201, 320_000, 150_000)
	c.crearPesable("Tomate", 301, 249_000, 120_000)
}

func goldenPLU(t *testing.T) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("..", "..", "internal", "catalogo", "dominio", "testdata", "plu", "generico-1.csv"))
	if err != nil {
		t.Fatalf("falta el golden del formato generico-1: %v", err)
	}
	return b
}

// esperarArchivo espera (con tope) a que el worker del outbox deje la ruta con
// ese contenido.
func esperarArchivo(t *testing.T, ruta string, quiero []byte) {
	t.Helper()
	tic := time.NewTicker(25 * time.Millisecond)
	defer tic.Stop()
	tope := time.After(tiempoEsperaArchivo)
	var ultimo []byte
	for {
		ultimo, _ = os.ReadFile(ruta)
		if bytes.Equal(ultimo, quiero) {
			return
		}
		select {
		case <-tic.C:
		case <-tope:
			t.Fatalf("%s no quedó con el contenido esperado en %s\nquiero:\n%q\ntengo:\n%q", ruta, tiempoEsperaArchivo, quiero, ultimo)
		}
	}
}

type exportacionPLU struct {
	Archivo   string `json:"archivo"`
	Cantidad  int    `json:"cantidad"`
	SinPrecio int    `json:"sin_precio"`
	Formato   string `json:"formato"`
	Cambiado  bool   `json:"cambiado"`
}

func (c cajaBalanza) exportar() (int, exportacionPLU, []byte) {
	c.t.Helper()
	s, b := c.pedir("POST", "/api/balanza/plu/exportar", nil, c.origin)
	var r exportacionPLU
	if s == http.StatusOK {
		if err := json.Unmarshal(b, &r); err != nil {
			c.t.Fatalf("respuesta de exportar = %s: %v", b, err)
		}
	}
	return s, r, b
}

func escribirBalanzaJSON(t *testing.T, env map[string]string, contenido string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(env["POS_DIR_CONFIG"], "balanza.json"), []byte(contenido), 0o600); err != nil {
		t.Fatal(err)
	}
}

// 10.4: el botón «Exportar a la balanza» regenera plu.csv completo (idempotente).
func TestAPI_ExportarPLU_200(t *testing.T) {
	env, dir, tok := envConfig(t)
	c := arrancarBalanza(t, env, dir, tok)
	defer apagar(t, c.e)

	rutaPorDefecto := filepath.Join(dir, "balanza", "plu.csv")
	golden := goldenPLU(t)
	c.crearLosCuatro()
	// El worker del outbox ya exporta solo tras cada alta; se espera ese archivo
	// y se lo borra para que el botón tenga algo que escribir (sin Sleep).
	esperarArchivo(t, rutaPorDefecto, golden)
	if err := os.Remove(rutaPorDefecto); err != nil {
		t.Fatal(err)
	}

	s, r, b := c.exportar()
	if s != http.StatusOK {
		t.Fatalf("POST /api/balanza/plu/exportar = %d %s", s, b)
	}
	if r.Archivo != rutaPorDefecto || r.Cantidad != 4 || r.SinPrecio != 0 || r.Formato != "generico-1" || !r.Cambiado {
		t.Errorf("exportar = %+v; quiero {archivo:%s cantidad:4 sin_precio:0 formato:generico-1 cambiado:true}", r, rutaPorDefecto)
	}
	if got, err := os.ReadFile(rutaPorDefecto); err != nil || !bytes.Equal(got, golden) {
		t.Errorf("plu.csv = %q (%v); quiero el golden generico-1.csv", got, err)
	}
	if s, r, b := c.exportar(); s != http.StatusOK || r.Cambiado || r.Cantidad != 4 {
		t.Errorf("segunda exportación = %d %s; quiero 200 con cambiado:false", s, b)
	}

	sinSesion := c.clienteAPI
	sinSesion.cookie = ""
	if s, b := sinSesion.pedir("POST", "/api/balanza/plu/exportar", nil, c.origin); s != http.StatusUnauthorized {
		t.Errorf("sin sesión = %d %s; quiero 401", s, b)
	}
	if s, b := c.pedir("POST", "/api/balanza/plu/exportar", nil, map[string]string{"Origin": "http://evil.example"}); s != http.StatusForbidden {
		t.Errorf("Origin ajeno = %d %s; quiero 403", s, b)
	}
}

// 10.4: si no se puede escribir (la carpeta de destino cuelga de un archivo),
// 503 exportacion_plu_fallida con el mensaje para el Dueño y sin rutas ni causa.
func TestAPI_ExportarPLU_503(t *testing.T) {
	env, dir, tok := envConfig(t)
	archivoComun := filepath.Join(dir, "no-es-carpeta")
	if err := os.WriteFile(archivoComun, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, _ := json.Marshal(map[string]string{"archivo_plu": filepath.Join(archivoComun, "plu.csv"), "formato_plu": "generico-1"})
	escribirBalanzaJSON(t, env, string(cfg))

	c := arrancarBalanza(t, env, dir, tok)
	defer apagar(t, c.e)
	c.crearPesable("Jamón Cocido", 101, 1_200_000, 800_000)

	s, b := c.pedir("POST", "/api/balanza/plu/exportar", nil, c.origin)
	if s != http.StatusServiceUnavailable {
		t.Fatalf("POST /api/balanza/plu/exportar = %d %s; quiero 503", s, b)
	}
	if cod := decodificarCodigoErrorProceso(t, b); cod != "exportacion_plu_fallida" {
		t.Errorf("codigo = %q; quiero exportacion_plu_fallida", cod)
	}
	if !strings.Contains(string(b), mensajeExportFallo) {
		t.Errorf("cuerpo = %s; quiero el mensaje %q", b, mensajeExportFallo)
	}
	if strings.Contains(string(b), archivoComun) {
		t.Errorf("el error no tiene que mostrar rutas del servidor: %s", b)
	}
}

func abrirTurno(c cajaBalanza) {
	c.t.Helper()
	if s, b := c.pedir("POST", "/api/caja/turno/apertura", json.RawMessage(aperturaCuerpo), c.origin); s != http.StatusCreated {
		c.t.Fatalf("apertura = %d %s", s, b)
	}
}

func (c cajaBalanza) escanearLector(codigo string) (int, []byte) {
	c.t.Helper()
	return c.pedir("POST", "/api/caja/ticket/escanear",
		map[string]any{"codigo": codigo, "origen": "lector", "multiplicador": 1}, c.origin)
}

// RF-03 RN-06 RN-17 RN-20 @PC-4 HU-02 "Etiqueta de balanza con importe": la
// lectura de 2000101012009 agrega «Jamón Cocido» por $1.200 (100 g); una
// etiqueta con el verificador mal se rechaza con 400 y el ticket queda igual;
// un PLU sin pesable cargado es 404 plu_no_cargado.
func TestAPI_EscanearEtiqueta_PC4HU02(t *testing.T) {
	env, dir, tok := envConfig(t)
	c := arrancarBalanza(t, env, dir, tok)
	defer apagar(t, c.e)
	abrirTurno(c)
	c.crearPesable("Jamón Cocido", 101, 1_200_000, 800_000)

	s, b := c.escanearLector(etiquetaJamon1200)
	if s != http.StatusOK {
		t.Fatalf("escanear %s = %d %s", etiquetaJamon1200, s, b)
	}
	var r struct {
		Venta struct {
			TotalFinalCentavos int64 `json:"total_final_centavos"`
			Items              []struct {
				Tipo              string `json:"tipo"`
				Descripcion       string `json:"descripcion"`
				CantidadMilesimas int64  `json:"cantidad_milesimas"`
				ImporteCentavos   int64  `json:"importe_centavos"`
			} `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(b, &r); err != nil || len(r.Venta.Items) != 1 {
		t.Fatalf("ticket = %s (%v); quiero 1 línea", b, err)
	}
	it := r.Venta.Items[0]
	if it.Tipo != "PESABLE" || it.Descripcion != "Jamón Cocido" || it.ImporteCentavos != 120_000 || it.CantidadMilesimas != 100 || r.Venta.TotalFinalCentavos != 120_000 {
		t.Errorf("línea = %+v total=%d; quiero PESABLE «Jamón Cocido» 120.000 c, 100 milésimas, total 120.000", it, r.Venta.TotalFinalCentavos)
	}

	for _, caso := range []struct {
		nombre, codigo, codigoError string
		estado                      int
	}{
		{"verificador inválido", etiquetaInvalida, "etiqueta_balanza_invalida", http.StatusBadRequest},
		{"PLU 201 sin pesable cargado", etiquetaPLU201, "plu_no_cargado", http.StatusNotFound},
	} {
		s, b := c.escanearLector(caso.codigo)
		if s != caso.estado || decodificarCodigoErrorProceso(t, b) != caso.codigoError {
			t.Errorf("%s: escanear = %d %s; quiero %d %s", caso.nombre, s, b, caso.estado, caso.codigoError)
		}
	}
	if s, b := c.pedir("GET", "/api/caja/ticket", nil, nil); s != http.StatusOK ||
		!strings.Contains(string(b), `"total_final_centavos":120000`) || strings.Count(string(b), `"descripcion":"Jamón Cocido"`) != 1 {
		t.Errorf("ticket tras los rechazos = %d %s; quiero la misma única línea de $1.200", s, b)
	}
}

// 10.4 hueco 3: sin balanza.json el archivo va a <POS_DIR_DATOS>/balanza/plu.csv
// con formato generico-1; con archivo_plu absoluto va a esa ruta.
func TestServidor_ConfigBalanza_PorDefecto(t *testing.T) {
	t.Run("sin balanza.json", func(t *testing.T) {
		env, dir, tok := envConfig(t)
		c := arrancarBalanza(t, env, dir, tok)
		defer apagar(t, c.e)
		sec := c.seccion("balanza")
		if sec.Valores["archivo_plu"] != "" || sec.Valores["formato_plu"] != "generico-1" {
			t.Errorf("balanza por defecto = %v; quiero archivo_plu vacío y formato_plu generico-1", sec.Valores)
		}
		c.crearPesable("Jamón Cocido", 101, 1_200_000, 800_000)
		esperarArchivo(t, filepath.Join(dir, "balanza", "plu.csv"),
			[]byte("PLU;NOMBRE;PRECIO_KG;TIPO\r\n101;Jamón Cocido;12000,00;PESABLE\r\n"))
	})
	t.Run("con archivo_plu absoluto", func(t *testing.T) {
		env, dir, tok := envConfig(t)
		otra := filepath.Join(t.TempDir(), "compartida", "balanza.csv")
		cfg, _ := json.Marshal(map[string]string{"archivo_plu": otra, "formato_plu": "generico-1"})
		escribirBalanzaJSON(t, env, string(cfg))
		c := arrancarBalanza(t, env, dir, tok)
		defer apagar(t, c.e)
		c.crearPesable("Jamón Cocido", 101, 1_200_000, 800_000)
		esperarArchivo(t, otra, []byte("PLU;NOMBRE;PRECIO_KG;TIPO\r\n101;Jamón Cocido;12000,00;PESABLE\r\n"))
		if _, err := os.Stat(filepath.Join(dir, "balanza", "plu.csv")); !os.IsNotExist(err) {
			t.Errorf("no tiene que escribir en la ruta por defecto (err=%v)", err)
		}
	})
	t.Run("balanza.json inválido no arranca", func(t *testing.T) {
		env, _, _ := envConfig(t)
		escribirBalanzaJSON(t, env, `{"archivo_plu":"relativa/plu.csv","formato_plu":"generico-1"}`)
		esperarError(t, env) // ruta relativa: no arranca (ConfigBalanza.Validar), como un features.json inválido
	})
}

// outbox: el manejador de PLUBalanzaExportacionPedida está registrado, así que
// crear y cambiar un pesable regenera el archivo sin pedirlo.
func TestServidor_ManejadorPLURegistrado(t *testing.T) {
	env, dir, tok := envConfig(t)
	c := arrancarBalanza(t, env, dir, tok)
	defer apagar(t, c.e)
	ruta := filepath.Join(dir, "balanza", "plu.csv")

	id := c.crearPesable("Jamón Cocido", 101, 1_200_000, 800_000)
	esperarArchivo(t, ruta, []byte("PLU;NOMBRE;PRECIO_KG;TIPO\r\n101;Jamón Cocido;12000,00;PESABLE\r\n"))

	cambio := map[string]any{
		"referencia": nil, "nombre": "Jamón Cocido", "marca": nil, "categoria_id": categoriaDe(c, id),
		"proveedor_id": nil, "tipo": "PESABLE", "codigo_generico": nil, "plu": 101,
		"costo_centavos": 800_000, "precio_venta_centavos": nil, "precio_kg_centavos": 1_500_000,
		"margen_estimado_pb": nil,
	}
	if s, b := c.pedir("PUT", "/api/productos/"+itoa(id), cambio, c.origin); s != http.StatusOK {
		t.Fatalf("PUT precio = %d %s", s, b)
	}
	esperarArchivo(t, ruta, []byte("PLU;NOMBRE;PRECIO_KG;TIPO\r\n101;Jamón Cocido;15000,00;PESABLE\r\n"))
}

func itoa(n int64) string {
	b, _ := json.Marshal(n)
	return string(b)
}

func categoriaDe(c cajaBalanza, id int64) int64 {
	c.t.Helper()
	s, b := c.pedir("GET", "/api/productos/"+itoa(id), nil, nil)
	var p struct {
		CategoriaID int64 `json:"categoria_id"`
	}
	if err := json.Unmarshal(b, &p); s != http.StatusOK || err != nil {
		c.t.Fatalf("GET producto = %d %s", s, b)
	}
	return p.CategoriaID
}

// ADR 0025, RN-21: la sección «balanza» se guarda con el PIN del Dueño, queda
// auditada y rige al instante; balanza_ean se cambia en los flags (ADR 0103).
func TestConfiguracion_SeccionBalanza(t *testing.T) {
	env, dir, tok := envConfig(t)
	c := arrancarBalanza(t, env, dir, tok)
	// apagar se llama una sola vez, al final (antes de leer la auditoría).
	c.crearPesable("Jamón Cocido", 101, 1_200_000, 800_000)

	sec := c.seccion("balanza")
	casos := []struct {
		nombre string
		cuerpo map[string]any
		estado int
		codigo string
	}{
		{"sin PIN", map[string]any{"huella": sec.Huella, "valores": map[string]any{"archivo_plu": filepath.Join(dir, "x", "plu.csv"), "formato_plu": "generico-1"}}, http.StatusBadRequest, "pin_formato"},
		{"PIN incorrecto", map[string]any{"huella": sec.Huella, "pin": pinMalo, "valores": map[string]any{"archivo_plu": filepath.Join(dir, "x", "plu.csv"), "formato_plu": "generico-1"}}, http.StatusForbidden, "pin_incorrecto"},
		{"ruta relativa", map[string]any{"huella": sec.Huella, "pin": pinBueno, "valores": map[string]any{"archivo_plu": "relativa/plu.csv", "formato_plu": "generico-1"}}, http.StatusBadRequest, "datos_invalidos"},
		{"formato desconocido", map[string]any{"huella": sec.Huella, "pin": pinBueno, "valores": map[string]any{"archivo_plu": "", "formato_plu": "otro"}}, http.StatusBadRequest, "datos_invalidos"},
		{"campo de más", map[string]any{"huella": sec.Huella, "pin": pinBueno, "valores": map[string]any{"archivo_plu": "", "formato_plu": "generico-1", "extra": 1}}, http.StatusBadRequest, "datos_invalidos"},
	}
	for _, k := range casos {
		if s, b := c.pedir("PUT", "/api/configuracion/balanza", k.cuerpo, c.origin); s != k.estado || decodificarCodigoErrorProceso(t, b) != k.codigo {
			t.Errorf("%s: PUT = %d %s; quiero %d %s", k.nombre, s, b, k.estado, k.codigo)
		}
	}
	if got := c.seccion("balanza").Valores["archivo_plu"]; got != "" {
		t.Fatalf("los rechazos no pueden guardar nada; archivo_plu = %v", got)
	}

	nueva := filepath.Join(dir, "otra-carpeta", "plu.csv")
	c.debeGuardar("balanza", map[string]any{"archivo_plu": nueva})
	if s := c.seccion("balanza"); s.PendienteReinicio || s.Valores["archivo_plu"] != nueva {
		t.Errorf("balanza tras guardar = %+v; quiero la ruta nueva y sin pendiente_reinicio", s)
	}
	if s, r, b := c.exportar(); s != http.StatusOK || r.Archivo != nueva || r.Cantidad != 1 {
		t.Fatalf("exportar tras guardar = %d %s; quiero 200 con archivo %s", s, b, nueva)
	}
	if _, err := os.Stat(nueva); err != nil {
		t.Errorf("el archivo no quedó en la ruta nueva: %v", err)
	}

	// T-NUE-71, RF-03 (ADR 0103): balanza_ean se edita en los flags; un formato que no suma 13 no entra.
	ean := c.seccion("flags").Valores["balanza_ean"].(map[string]any)
	ean["plu_digitos"] = float64(4)
	if s, b := c.guardar("flags", map[string]any{"balanza_ean": ean}); s != http.StatusBadRequest || decodificarCodigoErrorProceso(t, b) != "datos_invalidos" {
		t.Errorf("balanza_ean que no suma 13 = %d %s; quiero 400 datos_invalidos", s, b)
	}
	c.debeGuardar("flags", map[string]any{"balanza_ean": flags.FormatosBalanzaEAN()[1].Valor})
	if s := c.seccion("flags"); s.PendienteReinicio || s.Valores["balanza_ean"].(map[string]any)["valor"] != "peso" {
		t.Errorf("flags tras elegir el peso = %+v", s)
	}

	apagar(t, c.e)
	n := 0
	for _, a := range auditoriasConfig(t, abrirBase(t, dir)) {
		if a.detalle["seccion"] == "balanza" {
			n++
			if a.autorizado == 0 || a.dispositivo != "Caja PC" {
				t.Errorf("auditoría de balanza = %+v; quiero autorizada por el Dueño en «Caja PC»", a)
			}
		}
	}
	if n != 1 {
		t.Errorf("auditorías CONFIGURACION_CAMBIADA de balanza = %d; quiero 1 (solo el guardado bueno)", n)
	}
}
