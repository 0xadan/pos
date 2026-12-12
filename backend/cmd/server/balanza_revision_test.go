// T-PC4-01, revisión ronda 1 (04-revision.md B1, I1, I2): etiquetas con el
// formato de features.json, ruta de archivo_plu segura y exportación pedida al
// arrancar y al cambiar la sección. RF-03, 10.4, 10.5, RN-06, RN-21, ADR 0025,
// @PC-4 HU-02. Sin hardware, sin red.
//
// Decisión de diseño (I1): la forma de la ruta (limpia, .csv/.txt) la valida
// catalogo/dominio ConfigBalanza.Validar (ver balanza_ruta_test.go); la
// prohibición de carpetas de secretos y de config depende de la instalación, así
// que la aplica cmd/server (decodificarConfigBalanza / sección) con DirSecretos
// y DirConfig. Estas pruebas la miran por el proceso (arranque y PUT).
package main

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

const cabeceraPLU = "PLU;NOMBRE;PRECIO_KG;TIPO\r\n"

// fijarBalanzaEAN reemplaza balanza_ean en el features.json de la carpeta de config.
func fijarBalanzaEAN(t *testing.T, env map[string]string, ean map[string]any) {
	t.Helper()
	ruta := filepath.Join(env["POS_DIR_CONFIG"], "features.json")
	b, err := os.ReadFile(ruta)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	m["balanza_ean"] = ean
	b, _ = json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(ruta, b, 0o600); err != nil {
		t.Fatal(err)
	}
}

type lineaEscaneada struct {
	CantidadMilesimas int64 `json:"cantidad_milesimas"`
	ImporteCentavos   int64 `json:"importe_centavos"`
}

func (c cajaBalanza) escanearUna(codigo string) lineaEscaneada {
	c.t.Helper()
	s, b := c.escanearLector(codigo)
	if s != http.StatusOK {
		c.t.Fatalf("escanear %s = %d %s; quiero 200", codigo, s, b)
	}
	var r struct {
		Venta struct {
			Items []lineaEscaneada `json:"items"`
		} `json:"venta"`
	}
	if err := json.Unmarshal(b, &r); err != nil || len(r.Venta.Items) == 0 {
		c.t.Fatalf("ticket = %s (%v)", b, err)
	}
	return r.Venta.Items[len(r.Venta.Items)-1]
}

// RF-03 RN-06 10.5 @PC-4 HU-02 "Etiqueta de balanza con peso": con balanza_ean
// valor=peso y decimales=3, 2000101012504 trae 1,250 kg y a $12.000/kg son
// $15.000 (hoy la etiqueta del mismo código con importe da otra cosa).
func TestAPI_EscanearEtiqueta_FormatoPesoDecimales3_B1(t *testing.T) {
	env, dir, tok := envConfig(t)
	fijarBalanzaEAN(t, env, map[string]any{"prefijos": []string{"20"}, "plu_digitos": 5, "valor": "peso", "valor_digitos": 5, "decimales": 3})
	c := arrancarBalanza(t, env, dir, tok)
	defer apagar(t, c.e)
	abrirTurno(c)
	c.crearPesable("Jamón Cocido", 101, 1_200_000, 800_000)
	if l := c.escanearUna("2000101012504"); l.CantidadMilesimas != 1250 || l.ImporteCentavos != 1_500_000 {
		t.Errorf("etiqueta de peso = %+v; quiero 1250 milésimas y 1.500.000 c", l)
	}
}

// RF-03 RN-06 10.5: valor=importe con decimales=2: 2000101120001 trae $120,00
// (12.000 c) y a $12.000/kg son 10 g.
func TestAPI_EscanearEtiqueta_FormatoImporteDecimales2_B1(t *testing.T) {
	env, dir, tok := envConfig(t)
	fijarBalanzaEAN(t, env, map[string]any{"prefijos": []string{"20"}, "plu_digitos": 5, "valor": "importe", "valor_digitos": 5, "decimales": 2})
	c := arrancarBalanza(t, env, dir, tok)
	defer apagar(t, c.e)
	abrirTurno(c)
	c.crearPesable("Jamón Cocido", 101, 1_200_000, 800_000)
	if l := c.escanearUna("2000101120001"); l.ImporteCentavos != 12_000 || l.CantidadMilesimas != 10 {
		t.Errorf("etiqueta con decimales 2 = %+v; quiero 12000 c y 10 milésimas", l)
	}
}

// RF-03 10.5: prefijos ["20","210"] (distinto largo; bloque inicial de 3
// dígitos). Las dos etiquetas valen $120 = 12.000 c = 10 g del Jamón.
func TestAPI_EscanearEtiqueta_PrefijosMultiples_B1(t *testing.T) {
	env, dir, tok := envConfig(t)
	fijarBalanzaEAN(t, env, map[string]any{"prefijos": []string{"20", "210"}, "plu_digitos": 5, "valor": "importe", "valor_digitos": 4, "decimales": 0})
	c := arrancarBalanza(t, env, dir, tok)
	defer apagar(t, c.e)
	abrirTurno(c)
	c.crearPesable("Jamón Cocido", 101, 1_200_000, 800_000)
	for _, codigo := range []string{"2100010101204", "2000010101207"} {
		if l := c.escanearUna(codigo); l.ImporteCentavos != 12_000 || l.CantidadMilesimas != 10 {
			t.Errorf("etiqueta %s = %+v; quiero 12000 c y 10 milésimas", codigo, l)
		}
	}
}

// RN-21 ADR 0025 (I1): archivo_plu no puede apuntar dentro de la carpeta de
// secretos ni de config: no arranca con ese balanza.json.
func TestServidor_BalanzaJSON_RutaProhibida_I1(t *testing.T) {
	for nombre, sub := range map[string]string{"secretos": "secretos", "config": "config"} {
		t.Run(nombre, func(t *testing.T) {
			env, dir, _ := envConfig(t)
			cfg, _ := json.Marshal(map[string]string{"archivo_plu": filepath.Join(dir, sub, "plu.csv"), "formato_plu": "generico-1"})
			escribirBalanzaJSON(t, env, string(cfg))
			esperarError(t, env)
		})
	}
}

// RN-21 ADR 0025 (I1): el PUT de la sección con esas rutas (y con ruta sucia o
// extensión rara) es 400 datos_invalidos y no guarda nada.
func TestAPI_ConfigBalanza_RutaProhibida_I1(t *testing.T) {
	env, dir, tok := envConfig(t)
	c := arrancarBalanza(t, env, dir, tok)
	defer apagar(t, c.e)
	otra := t.TempDir()
	for nombre, ruta := range map[string]string{
		"dentro de secretos": filepath.Join(dir, "secretos", "plu.csv"),
		"dentro de config":   filepath.Join(env["POS_DIR_CONFIG"], "plu.csv"),
		"con ..":             otra + string(filepath.Separator) + "a" + string(filepath.Separator) + ".." + string(filepath.Separator) + "plu.csv",
		"extensión .db":      filepath.Join(otra, "plu.db"),
		"sin extensión":      filepath.Join(otra, "plu"),
	} {
		if s, b := c.guardar("balanza", map[string]any{"archivo_plu": ruta}); s != http.StatusBadRequest || decodificarCodigoErrorProceso(t, b) != "datos_invalidos" {
			t.Errorf("%s (%s): PUT = %d %s; quiero 400 datos_invalidos", nombre, ruta, s, b)
		}
	}
	if got := c.seccion("balanza").Valores["archivo_plu"]; got != "" {
		t.Errorf("los rechazos no guardan nada; archivo_plu = %v", got)
	}
}

// 10.4 (I2): con la balanza conectada, el arranque pide una exportación: el
// archivo existe (solo el encabezado) sin crear ni tocar ningún pesable.
func TestServidor_ArranqueExportaPLU_I2(t *testing.T) {
	env, dir, tok := envConfig(t)
	c := arrancarBalanza(t, env, dir, tok)
	defer apagar(t, c.e)
	esperarArchivo(t, filepath.Join(dir, "balanza", "plu.csv"), []byte(cabeceraPLU))
}

// 10.4 (I2): cambiar archivo_plu en caliente pide exportar a la ruta nueva sin
// apretar «Exportar a la balanza».
func TestAPI_ConfigBalanza_AplicarExportaPLU_I2(t *testing.T) {
	env, dir, tok := envConfig(t)
	c := arrancarBalanza(t, env, dir, tok)
	defer apagar(t, c.e)
	esperarArchivo(t, filepath.Join(dir, "balanza", "plu.csv"), []byte(cabeceraPLU))
	nueva := filepath.Join(dir, "otra-carpeta", "plu.csv")
	c.debeGuardar("balanza", map[string]any{"archivo_plu": nueva})
	esperarArchivo(t, nueva, []byte(cabeceraPLU))
}
