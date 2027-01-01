// Pruebas de feature flags: RNF-10, documento maestro 10.5 (config/features.json).
// T-PC1-01: carga estricta (campo desconocido o faltante = error), sin float.
package flags_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"pos/backend/internal/shared/flags"
)

// features105 es la copia literal del bloque de 10.5, más fuentes_codigos (T-DIS-22, RF-12, ADR 0080: la clave
// todavía no figura en el bloque del documento maestro; es opcional y si falta vale las dos fuentes prendidas).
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
  "fiado_plazo_dias": 30,
  "listas_precios_enabled": false,
  "reparto_enabled": false,
  "visor_cliente_enabled": false,
  "ia_module_enabled": true,
  "asistente_enabled": false,
  "multi_cuit_enabled": true,
  "terminales": ["manual"],
  "mp_integracion_enabled": false,
  "mp_qr_vencimiento": "PT10M",
  "controlar_lotes": false,
  "transferencia_ventana": { "antes_min": 3, "despues_min": 5 },
  "agrupar_escaneos": true,
  "lector_umbral_ms": 50,
  "mas_usados": { "cantidad": 16, "dias": 7 },
  "mas_usados_activo": true,
  "busqueda": { "tolerante": true, "dias_mas_vendidos": 30 },
  "pin_intentos_max": 5,
  "alerta_costo_pb": 1000,
  "precio_desactualizado_dias": 30,
  "pendiente_cae_alerta_horas": 24,
  "cert_arca_alerta_dias": 30,
  "efectivo_aviso_retiro_centavos": 0,
  "oferta_margen_minimo_pb": 1500,
  "oferta_monto_aviso_pb": 9000,
  "sorteos": true,
  "sorteo_gratis_por_dia": 10,
  "fuentes_codigos": { "openfoodfacts": true, "preciosclaros": true }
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
	FiadoPlazoDias:                  30,
	ListasPreciosEnabled:            false,
	RepartoEnabled:                  false,
	VisorClienteEnabled:             false,
	IAModuleEnabled:                 true,
	AsistenteEnabled:                false,
	MultiCUITEnabled:                true,
	Terminales:                      []string{"manual"},
	MPIntegracionEnabled:            false,
	MPQRVencimiento:                 "PT10M",
	ControlarLotes:                  false, // apagada por defecto (ADR 0132)
	TransferenciaVentana:            flags.TransferenciaVentana{AntesMin: 3, DespuesMin: 5},
	AgruparEscaneos:                 true,
	LectorUmbralMs:                  50,
	MasUsados:                       flags.MasUsados{Cantidad: 16, Dias: 7},
	MasUsadosActivo:                 true,
	Busqueda:                        flags.Busqueda{Tolerante: true, DiasMasVendidos: 30},
	PinIntentosMax:                  5,
	AlertaCostoPB:                   1000,
	PrecioDesactualizadoDias:        30,
	PendienteCAEAlertaHoras:         24,
	CertArcaAlertaDias:              30,
	EfectivoAvisoRetiroCentavos:     0,
	OfertaMargenMinimoPB:            1500,
	Sorteos:                         true,
	SorteoGratisPorDia:              10,
	OfertaMontoAvisoPB:              9000,
	// 10.5 no trae «supermercados»: si falta, vale prendida (ADR 0135, punto 6).
	FuentesCodigos: flags.FuentesCodigos{OpenFoodFacts: true, PreciosClaros: true, Supermercados: true},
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
		quiero.TransferenciaVentana.TicketMaxHoras = 12 // opcional (ADR 0113)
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

// RF-03, Sec. 10.5: balanza_ean inválido no arranca; válidos cargan. Plan T-PC4-01.
func TestBalanzaEAN_Validacion_RF03(t *testing.T) {
	def := func(m map[string]any) map[string]any { return sub(m, "balanza_ean") }
	invalidos := []struct {
		nombre string
		cambio func(m map[string]any)
	}{
		{"valor otro", func(m map[string]any) { def(m)["valor"] = "otro" }},
		{"prefijo vacío", func(m map[string]any) { def(m)["prefijos"] = []any{""} }},
		{"sin prefijos", func(m map[string]any) { def(m)["prefijos"] = []any{} }},
		{"prefijo con letra", func(m map[string]any) { def(m)["prefijos"] = []any{"2a"} }},
		{"suma menor a 13", func(m map[string]any) { def(m)["valor_digitos"] = json.Number("4") }},
		{"suma mayor a 13", func(m map[string]any) { def(m)["valor_digitos"] = json.Number("6") }},
		{"suma de un prefijo distinto", func(m map[string]any) { def(m)["prefijos"] = []any{"20", "210"} }},
		{"plu_digitos 2", func(m map[string]any) {
			def(m)["plu_digitos"] = json.Number("2")
			def(m)["valor_digitos"] = json.Number("8")
		}},
		{"decimales 3 con importe", func(m map[string]any) { def(m)["decimales"] = json.Number("3") }},
		{"decimales 4 con peso", func(m map[string]any) {
			def(m)["valor"] = "peso"
			def(m)["decimales"] = json.Number("4")
		}},
		{"decimales mayor que valor_digitos", func(m map[string]any) {
			def(m)["plu_digitos"] = json.Number("9")
			def(m)["valor_digitos"] = json.Number("1")
			def(m)["decimales"] = json.Number("2")
		}},
	}
	for _, c := range invalidos {
		t.Run("inválido "+c.nombre, func(t *testing.T) {
			if _, err := flags.Cargar(escribir(t, mutar(t, c.cambio))); err == nil {
				t.Errorf("Cargar con %s no devolvió error", c.nombre)
			}
		})
	}
	validos := []struct {
		nombre string
		cambio func(m map[string]any)
	}{
		{"por defecto", func(m map[string]any) {}},
		{"peso decimales 3", func(m map[string]any) {
			def(m)["valor"] = "peso"
			def(m)["decimales"] = json.Number("3")
		}},
		{"dos prefijos de distinto largo", func(m map[string]any) {
			def(m)["prefijos"] = []any{"20", "210"}
			def(m)["plu_digitos"] = json.Number("5")
			def(m)["valor_digitos"] = json.Number("4")
			def(m)["decimales"] = json.Number("0")
		}},
	}
	for _, c := range validos {
		t.Run("válido "+c.nombre, func(t *testing.T) {
			if _, err := flags.Cargar(escribir(t, mutar(t, c.cambio))); err != nil {
				t.Errorf("Cargar con %s = %v; quiero nil", c.nombre, err)
			}
		})
	}
}

// RF-03: el config/features.json del repo carga y valida.
func TestCargarFeatures_BalanzaPorDefecto(t *testing.T) {
	f, err := flags.Cargar(filepath.Join("..", "..", "..", "..", "config", "features.json"))
	if err != nil {
		t.Fatalf("Cargar(config/features.json): %v", err)
	}
	if f.BalanzaEAN.Valor != "importe" || f.BalanzaEAN.PLUDigitos != 5 {
		t.Errorf("BalanzaEAN = %+v", f.BalanzaEAN)
	}
}

// RF-03, 10.5 (T-PC4-01, revisión): el prefijo más largo manda aunque no sea el
// último. ["210","20"] con valor_digitos 4 suma 13 (carga); con 5 suma 14 (no carga).
func TestBalanzaEAN_PrefijoMasLargoNoUltimo_RF03(t *testing.T) {
	def := func(m map[string]any) map[string]any { return sub(m, "balanza_ean") }
	armar := func(valorDigitos string) func(m map[string]any) {
		return func(m map[string]any) {
			def(m)["prefijos"] = []any{"210", "20"}
			def(m)["plu_digitos"] = json.Number("5")
			def(m)["valor_digitos"] = json.Number(valorDigitos)
			def(m)["decimales"] = json.Number("0")
		}
	}
	if _, err := flags.Cargar(escribir(t, mutar(t, armar("4")))); err != nil {
		t.Errorf("Cargar con [210 20] y valor_digitos 4 = %v; quiero nil", err)
	}
	if _, err := flags.Cargar(escribir(t, mutar(t, armar("5")))); err == nil {
		t.Error("Cargar con [210 20] y valor_digitos 5 (suma 14) no devolvió error")
	}
}

// RF-86, 10.5 (T-PC4-07): fiado_plazo_dias (1 a 365, por defecto 30). Si falta en un features.json instalado vale 30
// (única clave opcional); 0, 366, negativo o decimal cortan el arranque.
func TestFlags_FiadoPlazoDias(t *testing.T) {
	t.Run("si falta vale 30", func(t *testing.T) {
		b := mutar(t, func(m map[string]any) { delete(m, "fiado_plazo_dias") })
		f, err := flags.Cargar(escribir(t, b))
		if err != nil || f.FiadoPlazoDias != 30 {
			t.Fatalf("Cargar sin la clave = %d, %v; quiero 30 y nil", f.FiadoPlazoDias, err)
		}
		f, err = flags.Decodificar(b)
		if err != nil || f.FiadoPlazoDias != 30 {
			t.Fatalf("Decodificar sin la clave = %d, %v; quiero 30 y nil", f.FiadoPlazoDias, err)
		}
	})
	for _, v := range []string{"1", "30", "45", "365"} {
		t.Run("válido "+v, func(t *testing.T) {
			f, err := flags.Cargar(escribir(t, mutar(t, func(m map[string]any) { m["fiado_plazo_dias"] = json.Number(v) })))
			if err != nil || strconv.Itoa(f.FiadoPlazoDias) != v {
				t.Errorf("Cargar(%s) = %d, %v", v, f.FiadoPlazoDias, err)
			}
		})
	}
	for _, v := range []string{"0", "366", "-1", "1.5", "30.0"} {
		t.Run("inválido "+v, func(t *testing.T) {
			b := mutar(t, func(m map[string]any) { m["fiado_plazo_dias"] = json.Number(v) })
			if _, err := flags.Cargar(escribir(t, b)); err == nil {
				t.Errorf("Cargar(%s) no devolvió error", v)
			}
			if _, err := flags.Decodificar(b); err == nil {
				t.Errorf("Decodificar(%s) no devolvió error", v)
			}
		})
	}
	t.Run("tipo incorrecto o null", func(t *testing.T) {
		for _, v := range []any{"30", nil, true} {
			b := mutar(t, func(m map[string]any) { m["fiado_plazo_dias"] = v })
			if _, err := flags.Cargar(escribir(t, b)); err == nil {
				t.Errorf("Cargar(%v) no devolvió error", v)
			}
		}
	})
	t.Run("catálogo: etapa PC-4, editable, al instante", func(t *testing.T) {
		var hallado bool
		for _, f := range flags.Catalogo() {
			if f.Clave == "fiado_plazo_dias" {
				hallado = true
				if f.Etapa != "PC-4" || !f.Editable || f.Aplica != flags.AplicaInstante {
					t.Errorf("catálogo = %+v; quiero PC-4, editable, AplicaInstante", f)
				}
			}
		}
		if !hallado {
			t.Error("fiado_plazo_dias no está en el catálogo")
		}
	})
	t.Run("Serializar lo escribe siempre", func(t *testing.T) {
		f := esperado105
		f.FiadoPlazoDias = 45
		b, err := flags.Serializar(f)
		if err != nil {
			t.Fatal(err)
		}
		dec := json.NewDecoder(bytes.NewReader(b))
		dec.UseNumber()
		var crudo map[string]any
		if err := dec.Decode(&crudo); err != nil {
			t.Fatal(err)
		}
		if v, ok := crudo["fiado_plazo_dias"].(json.Number); !ok || v.String() != "45" {
			t.Errorf("fiado_plazo_dias serializado = %v; quiero 45 (%s)", crudo["fiado_plazo_dias"], b)
		}
	})
	t.Run("config/features.json del repositorio lo trae en 30", func(t *testing.T) {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "config", "features.json"))
		if err != nil {
			t.Fatal(err)
		}
		var crudo map[string]any
		if err := json.Unmarshal(b, &crudo); err != nil {
			t.Fatal(err)
		}
		if v, ok := crudo["fiado_plazo_dias"].(float64); !ok || v != 30 {
			t.Errorf("config/features.json fiado_plazo_dias = %v; quiero 30", crudo["fiado_plazo_dias"])
		}
	})
}

// RF-87: busqueda es opcional (si falta vale tolerante y 30 días) y la ventana va de 1 a 365.
func TestFlags_Busqueda_RF87(t *testing.T) {
	sin := mutar(t, func(m map[string]any) { delete(m, "busqueda") })
	f, err := flags.Decodificar(sin)
	if err != nil {
		t.Fatal(err)
	}
	if !f.Busqueda.Tolerante || f.Busqueda.DiasMasVendidos != 30 {
		t.Errorf("por defecto = %+v", f.Busqueda)
	}
	for _, dias := range []json.Number{"0", "366"} {
		b := mutar(t, func(m map[string]any) { m["busqueda"] = map[string]any{"tolerante": true, "dias_mas_vendidos": dias} })
		if _, err := flags.Decodificar(b); err == nil {
			t.Errorf("dias_mas_vendidos %s tendría que fallar", dias)
		}
	}
}

// RN-24, 10.5: asistente_enabled es opcional (si falta vale false) y el repo lo trae apagado.
func TestFeatures_AsistenteEnabled(t *testing.T) {
	sin := strings.Replace(features105, "  \"asistente_enabled\": false,\n", "", 1)
	if sin == features105 {
		t.Fatal("no se pudo quitar la clave")
	}
	f, err := flags.Decodificar([]byte(sin))
	if err != nil || f.AsistenteEnabled {
		t.Errorf("sin la clave: %v, %v; quiero false sin error", f.AsistenteEnabled, err)
	}
	f, err = flags.Decodificar([]byte(strings.Replace(features105, `"asistente_enabled": false`, `"asistente_enabled": true`, 1)))
	if err != nil || !f.AsistenteEnabled {
		t.Errorf("con true: %v, %v", f.AsistenteEnabled, err)
	}
	b, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "config", "features.json"))
	if err != nil {
		t.Fatal(err)
	}
	var crudo map[string]any
	if err := json.Unmarshal(b, &crudo); err != nil {
		t.Fatal(err)
	}
	if v, ok := crudo["asistente_enabled"].(bool); !ok || v {
		t.Errorf("config/features.json asistente_enabled = %v; quiero false", crudo["asistente_enabled"])
	}
}

// RF-45, RN-21, 10.5 (T-PC6-05): precio_desactualizado_dias va de 1 a 365; 0, negativo
// o más de 365 se rechazan (Decodificar es la vía del guardado de Configuración).
func TestDecodificar_PrecioDesactualizadoDias(t *testing.T) {
	for _, v := range []string{"1", "30", "365"} {
		t.Run("válido "+v, func(t *testing.T) {
			f, err := flags.Decodificar(mutar(t, func(m map[string]any) { m["precio_desactualizado_dias"] = json.Number(v) }))
			if err != nil || strconv.Itoa(f.PrecioDesactualizadoDias) != v {
				t.Errorf("Decodificar(%s) = %d, %v", v, f.PrecioDesactualizadoDias, err)
			}
		})
	}
	for _, v := range []string{"0", "366", "-1", "-30", "1.5"} {
		t.Run("inválido "+v, func(t *testing.T) {
			_, err := flags.Decodificar(mutar(t, func(m map[string]any) { m["precio_desactualizado_dias"] = json.Number(v) }))
			if err == nil {
				t.Fatalf("Decodificar(%s) no devolvió error", v)
			}
			if !strings.Contains(err.Error(), "precio_desactualizado_dias") {
				t.Errorf("el error no nombra la clave: %v", err)
			}
		})
	}
}

// RF-12 (T-DIS-22, ADR 0080): fuentes_codigos es opcional (si falta, las dos fuentes prendidas: el features.json
// de una instalación anterior sigue cargando) y cada fuente se apaga por separado; un objeto incompleto no carga.
func TestFlags_FuentesCodigos_RF12(t *testing.T) {
	f, err := flags.Decodificar(mutar(t, func(m map[string]any) { delete(m, "fuentes_codigos") }))
	if err != nil || !f.FuentesCodigos.OpenFoodFacts || !f.FuentesCodigos.PreciosClaros {
		t.Fatalf("sin fuentes_codigos = %+v, %v; quiero las dos prendidas", f.FuentesCodigos, err)
	}
	f, err = flags.Decodificar(mutar(t, func(m map[string]any) {
		m["fuentes_codigos"] = map[string]any{"openfoodfacts": true, "preciosclaros": false}
	}))
	if err != nil || !f.FuentesCodigos.OpenFoodFacts || f.FuentesCodigos.PreciosClaros {
		t.Fatalf("Precios Claros apagada = %+v, %v", f.FuentesCodigos, err)
	}
	if _, err := flags.Decodificar(mutar(t, func(m map[string]any) {
		m["fuentes_codigos"] = map[string]any{"openfoodfacts": true}
	})); err == nil || !strings.Contains(err.Error(), "fuentes_codigos.preciosclaros") {
		t.Errorf("objeto incompleto: err = %v; quiero que nombre fuentes_codigos.preciosclaros", err)
	}
	if _, err := flags.Decodificar(mutar(t, func(m map[string]any) {
		m["fuentes_codigos"] = map[string]any{"openfoodfacts": true, "preciosclaros": true, "otra": true}
	})); err == nil {
		t.Error("una fuente desconocida tiene que cortar la carga")
	}
}

// RF-20, 10.5 (propuesta 0135): efectivo_aviso_retiro_centavos es opcional (la PC ya instalada no la tiene: vale 0 =
// sin aviso), no acepta negativos ni nulos y el repositorio la trae apagada.
func TestFlags_EfectivoAvisoRetiro_RF20(t *testing.T) {
	const clave = "efectivo_aviso_retiro_centavos"
	f, err := flags.Decodificar(mutar(t, func(m map[string]any) { delete(m, clave) }))
	if err != nil || f.EfectivoAvisoRetiroCentavos != 0 {
		t.Errorf("sin la clave = %d, %v; quiero 0", f.EfectivoAvisoRetiroCentavos, err)
	}
	f, err = flags.Decodificar(mutar(t, func(m map[string]any) { m[clave] = 20_000_000 }))
	if err != nil || f.EfectivoAvisoRetiroCentavos != 20_000_000 {
		t.Errorf("con $200.000 = %d, %v", f.EfectivoAvisoRetiroCentavos, err)
	}
	for _, v := range []any{-1, nil, json.Number("1.5")} {
		if _, err := flags.Decodificar(mutar(t, func(m map[string]any) { m[clave] = v })); err == nil {
			t.Errorf("%v tendría que fallar", v)
		}
	}
	repo, err := flags.Cargar(filepath.Join("..", "..", "..", "..", "config", "features.json"))
	if err != nil || repo.EfectivoAvisoRetiroCentavos != 0 {
		t.Errorf("config/features.json = %d, %v; quiero apagado", repo.EfectivoAvisoRetiroCentavos, err)
	}
}

// RF-84 (T-NUE-160): oferta_monto_aviso_pb, 0 a 10000; si falta vale 9000.
func TestFlags_OfertaMontoAviso_RF84(t *testing.T) {
	const clave = "oferta_monto_aviso_pb"
	t.Run("si falta vale 9000", func(t *testing.T) {
		b := mutar(t, func(m map[string]any) { delete(m, clave) })
		f, err := flags.Cargar(escribir(t, b))
		if err != nil || f.OfertaMontoAvisoPB != 9000 {
			t.Fatalf("Cargar sin la clave = %d, %v; quiero 9000 y nil", f.OfertaMontoAvisoPB, err)
		}
		f, err = flags.Decodificar(b)
		if err != nil || f.OfertaMontoAvisoPB != 9000 {
			t.Fatalf("Decodificar sin la clave = %d, %v; quiero 9000 y nil", f.OfertaMontoAvisoPB, err)
		}
	})
	for _, v := range []string{"0", "9000", "10000"} {
		t.Run("válido "+v, func(t *testing.T) {
			f, err := flags.Cargar(escribir(t, mutar(t, func(m map[string]any) { m[clave] = json.Number(v) })))
			if err != nil || strconv.Itoa(f.OfertaMontoAvisoPB) != v {
				t.Errorf("Cargar(%s) = %d, %v", v, f.OfertaMontoAvisoPB, err)
			}
		})
	}
	t.Run("inválido", func(t *testing.T) {
		for _, v := range []any{json.Number("-1"), json.Number("10001"), json.Number("1.5"), "9000", nil, true} {
			b := mutar(t, func(m map[string]any) { m[clave] = v })
			if _, err := flags.Decodificar(b); err == nil {
				t.Errorf("Decodificar(%v) no devolvió error", v)
			}
		}
	})
}
