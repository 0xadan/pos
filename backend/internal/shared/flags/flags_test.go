// Pruebas de feature flags: RNF-10, documento maestro 10.5 (config/features.json).
// T-PC1-01: carga estricta (campo desconocido o faltante = error), sin float.
package flags_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"pos/backend/internal/shared/flags"
)

// features105 es la copia literal del bloque de 10.5.
const features105 = `{
  "politica_facturacion": "digitales",
  "impresion_modo": "preguntar",
  "impresion_default": "no_imprimir",
  "redondeo_precio_multiplo_centavos": 0,
  "arca_tope_consumidor_final_centavos": 1000000000,
  "arca_condicion_iva_receptor_default": 5,
  "monotributo_alerta_pct": [80, 95],
  "stock_control_global": false,
  "balanza_serie_enabled": false,
  "balanza_ean": { "prefijos": ["20"], "plu_digitos": 5, "valor": "importe", "valor_digitos": 5, "decimales": 0 },
  "fiado_enabled": true,
  "listas_precios_enabled": false,
  "reparto_enabled": false,
  "visor_cliente_enabled": false,
  "ia_module_enabled": true,
  "multi_cuit_enabled": true,
  "terminales": ["manual"],
  "mp_integracion_enabled": false,
  "mp_qr_vencimiento": "PT10M",
  "transferencia_ventana": { "antes_min": 3, "despues_min": 5 },
  "agrupar_escaneos": true,
  "lector_umbral_ms": 50,
  "mas_usados": { "cantidad": 16, "dias": 7 },
  "pin_intentos_max": 5,
  "alerta_costo_pb": 1000,
  "precio_desactualizado_dias": 30,
  "pendiente_cae_alerta_horas": 24,
  "cert_arca_alerta_dias": 30
}`

// esperado105 son los valores de 10.5 ya tipados.
var esperado105 = flags.Features{
	PoliticaFacturacion:             "digitales",
	ImpresionModo:                   "preguntar",
	ImpresionDefault:                "no_imprimir",
	RedondeoPrecioMultiploCentavos:  0,
	ArcaTopeConsumidorFinalCentavos: 1000000000,
	ArcaCondicionIVAReceptorDefault: 5,
	MonotributoAlertaPct:            []int{80, 95},
	StockControlGlobal:              false,
	BalanzaSerieEnabled:             false,
	BalanzaEAN:                      flags.BalanzaEAN{Prefijos: []string{"20"}, PLUDigitos: 5, Valor: "importe", ValorDigitos: 5, Decimales: 0},
	FiadoEnabled:                    true,
	ListasPreciosEnabled:            false,
	RepartoEnabled:                  false,
	VisorClienteEnabled:             false,
	IAModuleEnabled:                 true,
	MultiCUITEnabled:                true,
	Terminales:                      []string{"manual"},
	MPIntegracionEnabled:            false,
	MPQRVencimiento:                 "PT10M",
	TransferenciaVentana:            flags.TransferenciaVentana{AntesMin: 3, DespuesMin: 5},
	AgruparEscaneos:                 true,
	LectorUmbralMs:                  50,
	MasUsados:                       flags.MasUsados{Cantidad: 16, Dias: 7},
	PinIntentosMax:                  5,
	AlertaCostoPB:                   1000,
	PrecioDesactualizadoDias:        30,
	PendienteCAEAlertaHoras:         24,
	CertArcaAlertaDias:              30,
}

func compararCampos(t *testing.T, got, quiero flags.Features) {
	t.Helper()
	vg, vq := reflect.ValueOf(got), reflect.ValueOf(quiero)
	tipo := vq.Type()
	for i := range tipo.NumField() {
		if !reflect.DeepEqual(vg.Field(i).Interface(), vq.Field(i).Interface()) {
			t.Errorf("%s (%s) = %#v; quiero %#v", tipo.Field(i).Name, tipo.Field(i).Tag.Get("json"),
				vg.Field(i).Interface(), vq.Field(i).Interface())
		}
	}
}

func escribir(t *testing.T, contenido []byte) string {
	t.Helper()
	ruta := filepath.Join(t.TempDir(), "features.json")
	if err := os.WriteFile(ruta, contenido, 0o600); err != nil {
		t.Fatal(err)
	}
	return ruta
}

// RNF-10 10.5: el struct tiene exactamente las claves de 10.5, sin float.
func TestFeatures_StructCoincideCon105(t *testing.T) {
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(features105), &m); err != nil {
		t.Fatal(err)
	}
	tipo := reflect.TypeFor[flags.Features]()
	if tipo.NumField() != len(m) {
		t.Errorf("Features tiene %d campos; 10.5 tiene %d claves", tipo.NumField(), len(m))
	}
	var revisar func(reflect.Type, string)
	revisar = func(tp reflect.Type, ruta string) {
		switch tp.Kind() {
		case reflect.Float32, reflect.Float64:
			t.Errorf("%s es float: sin float en flags", ruta)
		case reflect.Struct:
			for i := range tp.NumField() {
				revisar(tp.Field(i).Type, ruta+"."+tp.Field(i).Name)
			}
		case reflect.Slice, reflect.Pointer, reflect.Map:
			revisar(tp.Elem(), ruta+"[]")
		}
	}
	revisar(tipo, "Features")
	for i := range tipo.NumField() {
		tag := tipo.Field(i).Tag.Get("json")
		if _, ok := m[tag]; !ok {
			t.Errorf("campo %s con tag %q no está en 10.5", tipo.Field(i).Name, tag)
		}
	}
}

// RNF-10 10.5: la copia literal de 10.5 y config/features.json del repo cargan
// con esos valores, salvo el redondeo de precios que el Dueño fijó en $50
// para el local (RF-40, commit e808216).
func TestFeaturesRepo(t *testing.T) {
	t.Run("copia de 10.5", func(t *testing.T) {
		f, err := flags.Cargar(escribir(t, []byte(features105)))
		if err != nil {
			t.Fatalf("Cargar(10.5): %v", err)
		}
		compararCampos(t, f, esperado105)
	})

	t.Run("config/features.json del repositorio", func(t *testing.T) {
		ruta := filepath.Join("..", "..", "..", "..", "config", "features.json")
		if _, err := os.Stat(ruta); err != nil {
			t.Fatalf("falta el archivo del repositorio (10.5): %v", err)
		}
		f, err := flags.Cargar(ruta)
		if err != nil {
			t.Fatalf("Cargar(%s): %v", ruta, err)
		}
		quiero := esperado105
		quiero.RedondeoPrecioMultiploCentavos = 5000
		compararCampos(t, f, quiero)
	})
}

// mutar decodifica 10.5, aplica cambio y vuelve a codificar (números exactos).
func mutar(t *testing.T, cambio func(m map[string]any)) []byte {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader([]byte(features105)))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		t.Fatal(err)
	}
	cambio(m)
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func sub(m map[string]any, clave string) map[string]any { return m[clave].(map[string]any) }

// RNF-10 10.5: archivos inválidos no cargan (el servicio no arranca).
func TestFeaturesInvalido(t *testing.T) {
	casos := []struct {
		nombre string
		cambio func(m map[string]any)
	}{
		{"campo desconocido", func(m map[string]any) { m["campo_inventado"] = true }},
		{"campo desconocido anidado", func(m map[string]any) { sub(m, "balanza_ean")["extra"] = 1 }},
		{"falta campo", func(m map[string]any) { delete(m, "fiado_enabled") }},
		{"falta campo con valor cero", func(m map[string]any) { delete(m, "redondeo_precio_multiplo_centavos") }},
		{"falta campo false", func(m map[string]any) { delete(m, "stock_control_global") }},
		{"falta campo anidado", func(m map[string]any) { delete(sub(m, "balanza_ean"), "decimales") }},
		{"falta campo anidado ventana", func(m map[string]any) { delete(sub(m, "transferencia_ventana"), "despues_min") }},
		{"falta objeto", func(m map[string]any) { delete(m, "mas_usados") }},
		{"tipo incorrecto", func(m map[string]any) { m["fiado_enabled"] = "si" }},
		{"lista con tipo incorrecto", func(m map[string]any) { m["terminales"] = []any{1} }},
		{"decimal en entero", func(m map[string]any) { m["lector_umbral_ms"] = json.Number("50.5") }},
		{"decimal en centavos", func(m map[string]any) { m["arca_tope_consumidor_final_centavos"] = json.Number("1000000000.5") }},
		{"decimal en redondeo", func(m map[string]any) { m["redondeo_precio_multiplo_centavos"] = json.Number("0.5") }},
		{"decimal en porcentaje", func(m map[string]any) { m["monotributo_alerta_pct"] = []any{json.Number("80.5"), json.Number("95")} }},
		{"negativo lector", func(m map[string]any) { m["lector_umbral_ms"] = json.Number("-1") }},
		{"negativo pin", func(m map[string]any) { m["pin_intentos_max"] = json.Number("-1") }},
		{"negativo tope", func(m map[string]any) { m["arca_tope_consumidor_final_centavos"] = json.Number("-1") }},
		{"negativo redondeo", func(m map[string]any) { m["redondeo_precio_multiplo_centavos"] = json.Number("-1") }},
		{"negativo anidado", func(m map[string]any) { sub(m, "mas_usados")["cantidad"] = json.Number("-1") }},
		{"negativo alerta cert", func(m map[string]any) { m["cert_arca_alerta_dias"] = json.Number("-1") }},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if _, err := flags.Cargar(escribir(t, mutar(t, c.cambio))); err == nil {
				t.Errorf("Cargar con %s no devolvió error", c.nombre)
			}
		})
	}

	crudos := []struct {
		nombre    string
		contenido string
	}{
		{"JSON truncado", features105[:len(features105)/2]},
		{"vacío", ""},
		{"null", "null"},
		{"lista", "[]"},
		{"datos después del objeto", features105 + "\n{}"},
	}
	for _, c := range crudos {
		t.Run(c.nombre, func(t *testing.T) {
			if _, err := flags.Cargar(escribir(t, []byte(c.contenido))); err == nil {
				t.Errorf("Cargar con %s no devolvió error", c.nombre)
			}
		})
	}

	t.Run("archivo inexistente", func(t *testing.T) {
		if _, err := flags.Cargar(filepath.Join(t.TempDir(), "no-existe.json")); err == nil {
			t.Error("Cargar de un archivo inexistente no devolvió error")
		}
	})
}

// RF-40, RF-47, CP-43, RNF-10, Sec. 10.5 (T-PC1-16): validación estricta de
// enums impresion_modo ("siempre"|"nunca"|"preguntar") e impresion_default
// ("no_imprimir"|"imprimir"), y carga válida con redondeo $50/$100 para CP-43.
func TestFeatures_ImpresionEnums(t *testing.T) {
	t.Run("valores válidos de impresión y redondeo CP-43", func(t *testing.T) {
		for _, modo := range []string{"siempre", "nunca", "preguntar"} {
			for _, def := range []string{"no_imprimir", "imprimir"} {
				for _, mult := range []int64{0, 5000, 10000} {
					b := mutar(t, func(m map[string]any) {
						m["impresion_modo"] = modo
						m["impresion_default"] = def
						m["redondeo_precio_multiplo_centavos"] = mult
					})
					f, err := flags.Cargar(escribir(t, b))
					if err != nil {
						t.Fatalf("Cargar(%s, %s, %d) = %v; quiero nil", modo, def, mult, err)
					}
					if f.ImpresionModo != modo || f.ImpresionDefault != def || f.RedondeoPrecioMultiploCentavos != mult {
						t.Errorf("leído = (%q, %q, %d); quiero (%q, %q, %d)",
							f.ImpresionModo, f.ImpresionDefault, f.RedondeoPrecioMultiploCentavos, modo, def, mult)
					}
				}
			}
		}
	})

	invalidos := []struct {
		nombre string
		cambio func(m map[string]any)
	}{
		{"impresion_modo vacío", func(m map[string]any) { m["impresion_modo"] = "" }},
		{"impresion_modo con mayúsculas", func(m map[string]any) { m["impresion_modo"] = "Preguntar" }},
		{"impresion_modo todo mayúsculas", func(m map[string]any) { m["impresion_modo"] = "SIEMPRE" }},
		{"impresion_modo desconocido", func(m map[string]any) { m["impresion_modo"] = "opcional" }},
		{"impresion_modo con espacios", func(m map[string]any) { m["impresion_modo"] = " preguntar " }},
		{"impresion_modo nulo", func(m map[string]any) { m["impresion_modo"] = nil }},
		{"impresion_default vacío", func(m map[string]any) { m["impresion_default"] = "" }},
		{"impresion_default con mayúsculas", func(m map[string]any) { m["impresion_default"] = "No_imprimir" }},
		{"impresion_default todo mayúsculas", func(m map[string]any) { m["impresion_default"] = "IMPRIMIR" }},
		{"impresion_default desconocido", func(m map[string]any) { m["impresion_default"] = "siempre" }},
		{"impresion_default nulo", func(m map[string]any) { m["impresion_default"] = nil }},
	}
	for _, c := range invalidos {
		t.Run(c.nombre, func(t *testing.T) {
			if _, err := flags.Cargar(escribir(t, mutar(t, c.cambio))); err == nil {
				t.Errorf("Cargar con %s no devolvió error", c.nombre)
			}
		})
	}
}
