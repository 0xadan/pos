// T-PC1-24, RNF-10, sección 10.5: decodificar y serializar features.json,
// catálogo de flags editables y valores vigentes en caliente.
//
// Contrato:
//
//	func Decodificar(b []byte) (Features, error) // las mismas reglas que Cargar
//	func Serializar(f Features) ([]byte, error)
//	const AplicaInstante, AplicaReinicio
//	type Flag struct { Clave, Etapa string; Editable bool; Aplica <tipo de las constantes> }
//	func Catalogo() []Flag // una entrada por clave de primer nivel de Features
//	func NuevoVigente(f Features) *Vigente
//	func (*Vigente) Actual() Features
//	func (*Vigente) Fijar(f Features)
package flags_test

import (
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"

	"pos/backend/internal/shared/flags"
)

// RNF-10: lo que se serializa se vuelve a leer igual.
func TestSerializar_IdaYVuelta_RNF10(t *testing.T) {
	b, err := flags.Serializar(esperado105)
	if err != nil {
		t.Fatal(err)
	}
	got, err := flags.Decodificar(b)
	if err != nil {
		t.Fatalf("Decodificar(Serializar): %v\n%s", err, b)
	}
	if !reflect.DeepEqual(got, esperado105) {
		t.Errorf("ida y vuelta = %+v", got)
	}
}

// RNF-10: Decodificar es estricto como Cargar.
func TestDecodificar_Estricto_RNF10(t *testing.T) {
	casos := map[string][2]string{
		"modo inválido":    {`"impresion_modo": "preguntar"`, `"impresion_modo": "a veces"`},
		"default inválido": {`"impresion_default": "no_imprimir"`, `"impresion_default": "si"`},
		"decimal":          {`"lector_umbral_ms": 50`, `"lector_umbral_ms": 50.5`},
		"negativo":         {`"lector_umbral_ms": 50`, `"lector_umbral_ms": -1`},
		"null":             {`"fiado_enabled": true`, `"fiado_enabled": null`},
		"desconocido":      {`"fiado_enabled": true`, `"fiado_enabled": true, "otro": 1`},
	}
	if _, err := flags.Decodificar([]byte(features105)); err != nil {
		t.Fatalf("10.5 literal: %v", err)
	}
	for nombre, c := range casos {
		t.Run(nombre, func(t *testing.T) {
			if _, err := flags.Decodificar([]byte(strings.Replace(features105, c[0], c[1], 1))); err == nil {
				t.Error("err = nil")
			}
		})
	}
}

// Decisión del Dueño: editables los que hoy tienen efecto; todos
// al instante (propuesta 0149); los de etapas futuras, con su etapa.
func TestCatalogo_RNF10(t *testing.T) {
	editables := map[string]any{
		"impresion_modo": flags.AplicaInstante, "impresion_default": flags.AplicaInstante,
		"fiado_enabled": flags.AplicaInstante, "agrupar_escaneos": flags.AplicaInstante,
		"lector_umbral_ms": flags.AplicaInstante, "mas_usados": flags.AplicaInstante,
		// T-NUE-69: prender y apagar el panel «Más usados» (RF-63), sin reinicio.
		"mas_usados_activo": flags.AplicaInstante,
		// T-NUE-71: formato de las etiquetas de la balanza (RF-03), con PIN y sin reinicio.
		"balanza_ean":                       flags.AplicaInstante,
		"redondeo_precio_multiplo_centavos": flags.AplicaInstante, "ia_module_enabled": flags.AplicaInstante, "asistente_enabled": flags.AplicaInstante,
		// T-PC2-03, decisión 6: se editan en Configuración.
		"mp_integracion_enabled": flags.AplicaInstante, "mp_qr_vencimiento": flags.AplicaInstante,
		// T-PC2-06: habilitación de Point en Configuración.
		"terminales": flags.AplicaInstante,
		// T-PC4-07: plazo general del fiado (RF-86).
		"fiado_plazo_dias": flags.AplicaInstante,
		// T-PC5-11: búsqueda tolerante y ventana de más vendidos (RF-87).
		"busqueda": flags.AplicaInstante,
		// T-PC6-04: control de stock global (RF-19, RN-05), con PIN y sin reinicio.
		"stock_control_global": flags.AplicaInstante,
		// T-PC6-05: días para marcar un precio como desactualizado (RF-45, RN-21).
		"precio_desactualizado_dias": flags.AplicaInstante,
		// T-DIS-22: fuentes de códigos de barras del alta (RF-12, ADR 0080), con PIN y sin reinicio.
		"fuentes_codigos": flags.AplicaInstante,
		// T-NUE-130: aviso de mucho efectivo en el cajón (RF-20), con PIN y sin reinicio.
		"efectivo_aviso_retiro_centavos": flags.AplicaInstante,
		// T-NUE-142: pedir lote y cupón en la tarjeta a mano (RF-53, ADR 0132), con PIN y sin reinicio.
		"controlar_lotes": flags.AplicaInstante,
	}
	cat := map[string]flags.Flag{}
	for _, f := range flags.Catalogo() {
		if _, ya := cat[f.Clave]; ya {
			t.Errorf("clave repetida %q", f.Clave)
		}
		cat[f.Clave] = f
	}
	tipo := reflect.TypeFor[flags.Features]()
	if len(cat) != tipo.NumField() {
		t.Errorf("catálogo con %d claves; Features tiene %d", len(cat), tipo.NumField())
	}
	etapa := regexp.MustCompile(`^(PC-[1-6]|AND-[1-3])$`)
	for i := range tipo.NumField() {
		clave := tipo.Field(i).Tag.Get("json")
		f, ok := cat[clave]
		if !ok {
			t.Errorf("falta %s en el catálogo", clave)
			continue
		}
		aplica, editable := editables[clave]
		if f.Editable != editable {
			t.Errorf("%s: Editable = %v; quiero %v", clave, f.Editable, editable)
		}
		if editable && any(f.Aplica) != aplica {
			t.Errorf("%s: Aplica = %v; quiero %v", clave, f.Aplica, aplica)
		}
		if !etapa.MatchString(f.Etapa) {
			t.Errorf("%s: etapa %q", clave, f.Etapa)
		}
	}
	for clave, quiero := range map[string]string{"mp_integracion_enabled": "PC-2", "arca_tope_consumidor_final_centavos": "PC-3"} {
		if got := cat[clave].Etapa; got != quiero {
			t.Errorf("%s: etapa %q; quiero %q", clave, got, quiero)
		}
	}
}

// RF-47: el cambio en caliente lo ve quien lee después, sin carreras.
func TestVigente_RF47(t *testing.T) {
	v := flags.NuevoVigente(esperado105)
	if got := v.Actual(); !reflect.DeepEqual(got, esperado105) {
		t.Fatalf("Actual inicial = %+v", got)
	}
	nuevo := esperado105
	nuevo.ImpresionModo = "siempre"
	var wg sync.WaitGroup
	wg.Go(func() { v.Fijar(nuevo) })
	wg.Go(func() { _ = v.Actual() })
	wg.Wait()
	if got := v.Actual().ImpresionModo; got != "siempre" {
		t.Errorf("después de Fijar = %q", got)
	}
}

// RF-53, RF-07, RNF-10 (T-PC2-06): terminales admite ["manual"] y
// ["manual", "mp_point"], y rechaza valores desconocidos o vacíos.
func TestTerminales_Validacion_RF53(t *testing.T) {
	for _, validos := range []string{`["manual"]`, `["manual", "mp_point"]`} {
		t.Run("valido_"+validos, func(t *testing.T) {
			crudo := strings.Replace(features105, `"terminales": ["manual"]`, `"terminales": `+validos, 1)
			f, err := flags.Decodificar([]byte(crudo))
			if err != nil {
				t.Fatalf("Decodificar(%s): %v", validos, err)
			}
			if _, err := flags.Serializar(f); err != nil {
				t.Fatalf("Serializar(%s): %v", validos, err)
			}
		})
	}
	for _, invalidos := range []string{`["desconocido"]`, `["manual", "otro"]`, `["MP_POINT"]`, `[""]`} {
		t.Run("invalido_"+invalidos, func(t *testing.T) {
			crudo := strings.Replace(features105, `"terminales": ["manual"]`, `"terminales": `+invalidos, 1)
			if _, err := flags.Decodificar([]byte(crudo)); err == nil {
				t.Errorf("Decodificar(%s) = nil; quiero error", invalidos)
			}
		})
	}
}
