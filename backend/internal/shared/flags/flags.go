// Package flags carga config/features.json (documento maestro 10.5, RNF-10).
package flags

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"reflect"
	"strings"
)

// BalanzaEAN es el formato de las etiquetas EAN-13 de la balanza.
type BalanzaEAN struct {
	Prefijos     []string `json:"prefijos"`
	PLUDigitos   int      `json:"plu_digitos"`
	Valor        string   `json:"valor"`
	ValorDigitos int      `json:"valor_digitos"`
	Decimales    int      `json:"decimales"`
}

// TransferenciaVentana es la ventana de búsqueda de transferencias (RN-03).
type TransferenciaVentana struct {
	AntesMin   int `json:"antes_min"`
	DespuesMin int `json:"despues_min"`
	// TicketMaxHoras: hasta cuántas horas atrás busca el cobro de un ticket que estuvo en espera (ADR 0113). Opcional:
	// sin la clave, o fuera de 1 a 24, vale 12.
	TicketMaxHoras int `json:"ticket_max_horas"`
}

// FormatoBalanzaEAN es un formato de etiqueta que se puede elegir en la pantalla.
type FormatoBalanzaEAN struct {
	Clave  string     `json:"clave"`
	Nombre string     `json:"nombre"`
	Valor  BalanzaEAN `json:"valor"`
}

// FormatosBalanzaEAN son los dos formatos de todos los días (RF-03): prefijo 20, PLU de 5 cifras y el importe en
// pesos enteros o el peso en gramos. Otro formato se escribe a mano en features.json.
func FormatosBalanzaEAN() []FormatoBalanzaEAN {
	return []FormatoBalanzaEAN{
		{"importe", "Empiezan con 20 · llevan el importe",
			BalanzaEAN{Prefijos: []string{"20"}, PLUDigitos: 5, Valor: "importe", ValorDigitos: 5}},
		{"peso", "Empiezan con 20 · llevan el peso",
			BalanzaEAN{Prefijos: []string{"20"}, PLUDigitos: 5, Valor: "peso", ValorDigitos: 5, Decimales: 3}},
	}
}

// MasUsados configura el panel de Más usados.
type MasUsados struct {
	Cantidad int `json:"cantidad"`
	Dias     int `json:"dias"`
}

// Busqueda configura la búsqueda por nombre de la caja (RF-87).
type Busqueda struct {
	Tolerante       bool `json:"tolerante"`         // errores de tipeo y sinónimos; apagada vuelve a RF-01
	DiasMasVendidos int  `json:"dias_mas_vendidos"` // ventana del orden por más vendidos, 1 a 365
}

// FuentesCodigos prende o apaga cada fuente de códigos de barras del alta (RF-12, ADR 0080).
type FuentesCodigos struct {
	OpenFoodFacts bool `json:"openfoodfacts"` // familia Open Food Facts (alimentos, limpieza, mascotas, perfumería)
	PreciosClaros bool `json:"preciosclaros"` // Precios Claros (nombre, marca y presentación)
	Supermercados bool `json:"supermercados"` // Carrefour y Jumbo, solo la foto (ADR 0135); si falta, prendida
}

// Features son los feature flags de 10.5.
type Features struct {
	PoliticaFacturacion             string               `json:"politica_facturacion"`
	ImpresionModo                   string               `json:"impresion_modo"`
	ImpresionDefault                string               `json:"impresion_default"`
	RedondeoPrecioMultiploCentavos  int64                `json:"redondeo_precio_multiplo_centavos"` // múltiplo del precio calculado, en centavos: 5000 = $50; 0 = sin redondeo (RF-40)
	ArcaTopeConsumidorFinalCentavos int64                `json:"arca_tope_consumidor_final_centavos"`
	ArcaCondicionIVAReceptorDefault int                  `json:"arca_condicion_iva_receptor_default"`
	MonotributoAlertaPct            []int                `json:"monotributo_alerta_pct"`
	StockControlGlobal              bool                 `json:"stock_control_global"`
	BalanzaSerieEnabled             bool                 `json:"balanza_serie_enabled"`
	BalanzaEAN                      BalanzaEAN           `json:"balanza_ean"`
	FiadoEnabled                    bool                 `json:"fiado_enabled"`
	FiadoPlazoDias                  int                  `json:"fiado_plazo_dias"` // plazo general de pago del fiado, 1 a 365 (RF-86); si falta vale 30
	ListasPreciosEnabled            bool                 `json:"listas_precios_enabled"`
	RepartoEnabled                  bool                 `json:"reparto_enabled"`
	VisorClienteEnabled             bool                 `json:"visor_cliente_enabled"`
	IAModuleEnabled                 bool                 `json:"ia_module_enabled"`
	AsistenteEnabled                bool                 `json:"asistente_enabled"` // asistente IA de consultas (RN-24); si falta vale false
	MultiCUITEnabled                bool                 `json:"multi_cuit_enabled"`
	Terminales                      []string             `json:"terminales"`
	MPIntegracionEnabled            bool                 `json:"mp_integracion_enabled"`
	MPQRVencimiento                 string               `json:"mp_qr_vencimiento"`
	ControlarLotes                  bool                 `json:"controlar_lotes"` // lote y cupón en la tarjeta a mano (RF-53, RN-22, ADR 0132); si falta vale false
	TransferenciaVentana            TransferenciaVentana `json:"transferencia_ventana"`
	AgruparEscaneos                 bool                 `json:"agrupar_escaneos"`
	LectorUmbralMs                  int                  `json:"lector_umbral_ms"`
	MasUsados                       MasUsados            `json:"mas_usados"`
	MasUsadosActivo                 bool                 `json:"mas_usados_activo"` // panel «Más usados» de la caja (RF-63); si falta, prendido
	Busqueda                        Busqueda             `json:"busqueda"`          // si falta vale {tolerante: true, dias_mas_vendidos: 30}
	PinIntentosMax                  int                  `json:"pin_intentos_max"`
	AlertaCostoPB                   int                  `json:"alerta_costo_pb"`
	PrecioDesactualizadoDias        int                  `json:"precio_desactualizado_dias"`
	PendienteCAEAlertaHoras         int                  `json:"pendiente_cae_alerta_horas"`
	CertArcaAlertaDias              int                  `json:"cert_arca_alerta_dias"`
	EfectivoAvisoRetiroCentavos     int64                `json:"efectivo_aviso_retiro_centavos"` // RF-20: 0 = sin aviso; si falta vale 0. Solo se le manda al Dueño verificado
	OfertaMargenMinimoPB            int                  `json:"oferta_margen_minimo_pb"`        // margen mínimo sobre costo de una oferta, en puntos básicos, 0 a 10000 (RN-25); si falta vale 1500
	OfertaMontoAvisoPB              int                  `json:"oferta_monto_aviso_pb"`          // desde qué parte del monto sale «Le faltan…», 0 a 10000 (RF-84); si falta vale 9000
	FuentesCodigos                  FuentesCodigos       `json:"fuentes_codigos"`                // fuentes de códigos de barras del alta (RF-12); si falta, las dos prendidas
	Sorteos                         bool                 `json:"sorteos"`                        // sorteo con cupones (RF-100); apagado no entrega números; si falta, prendido
	SorteoGratisPorDia              int                  `json:"sorteo_gratis_por_dia"`          // cupones gratis por día sin PIN, 0 a 1000 (RN-32); si falta vale 10
}

const (
	claveFiadoPlazoDias      = "fiado_plazo_dias"
	claveBusqueda            = "busqueda"
	fiadoPlazoDiasPorDefecto = 30

	claveAsistenteEnabled = "asistente_enabled"

	claveFuentesCodigos = "fuentes_codigos"

	claveMasUsadosActivo = "mas_usados_activo"

	claveControlarLotes = "controlar_lotes"

	// ClaveEfectivoAvisoRetiro es la llave del aviso de retiro (RF-20). No le llega al Cajero ni al Dueño sin su PIN.
	ClaveEfectivoAvisoRetiro = "efectivo_aviso_retiro_centavos"

	claveOfertaMargenMinimoPB      = "oferta_margen_minimo_pb"
	ofertaMargenMinimoPBPorDefecto = 1500

	claveOfertaMontoAvisoPB      = "oferta_monto_aviso_pb"
	ofertaMontoAvisoPBPorDefecto = 9000

	claveSorteos              = "sorteos"
	claveSorteoGratisPorDia   = "sorteo_gratis_por_dia"
	sorteoGratisPorDiaDefecto = 10
)

// Cargar lee y valida el archivo de flags en ruta (ver Decodificar). Si
// falla, el servicio no arranca.
func Cargar(ruta string) (Features, error) {
	b, err := os.ReadFile(ruta)
	if err != nil {
		return Features{}, fmt.Errorf("feature flags: %w", err)
	}
	f, err := Decodificar(b)
	if err != nil {
		return Features{}, fmt.Errorf("feature flags %s: %w", ruta, err)
	}
	return f, nil
}

// Decodificar valida el contenido de features.json. Es estricta: un campo
// desconocido, faltante o nulo, un decimal en un entero o un número negativo
// es un error.
func Decodificar(b []byte) (Features, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.DisallowUnknownFields()
	var f Features
	if err := dec.Decode(&f); err != nil {
		return Features{}, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return Features{}, errors.New("datos después del objeto")
	}
	if err := exigirCampos(b, reflect.TypeFor[Features](), ""); err != nil {
		return Features{}, err
	}
	var crudo map[string]json.RawMessage
	if err := json.Unmarshal(b, &crudo); err != nil {
		return Features{}, err
	}
	if _, hay := crudo[claveFiadoPlazoDias]; !hay {
		f.FiadoPlazoDias = fiadoPlazoDiasPorDefecto
	}
	if _, hay := crudo[claveBusqueda]; !hay {
		f.Busqueda = Busqueda{Tolerante: true, DiasMasVendidos: 30}
	}
	if f.Busqueda.DiasMasVendidos < 1 || f.Busqueda.DiasMasVendidos > 365 {
		return Features{}, fmt.Errorf("busqueda.dias_mas_vendidos tiene que estar entre 1 y 365 (es %d)", f.Busqueda.DiasMasVendidos)
	}
	if _, hay := crudo[claveMasUsadosActivo]; !hay {
		f.MasUsadosActivo = true
	}
	if v, hay := crudo[claveFuentesCodigos]; !hay {
		f.FuentesCodigos = FuentesCodigos{OpenFoodFacts: true, PreciosClaros: true, Supermercados: true}
	} else {
		var fuentes map[string]json.RawMessage
		if json.Unmarshal(v, &fuentes) == nil {
			if _, hay := fuentes["supermercados"]; !hay {
				f.FuentesCodigos.Supermercados = true
			}
		}
	}
	if _, hay := crudo[claveOfertaMargenMinimoPB]; !hay {
		f.OfertaMargenMinimoPB = ofertaMargenMinimoPBPorDefecto
	}
	if f.OfertaMargenMinimoPB > 10_000 {
		return Features{}, fmt.Errorf("%s tiene que estar entre 0 y 10000 (es %d)", claveOfertaMargenMinimoPB, f.OfertaMargenMinimoPB)
	}
	if _, hay := crudo[claveOfertaMontoAvisoPB]; !hay {
		f.OfertaMontoAvisoPB = ofertaMontoAvisoPBPorDefecto
	}
	if f.OfertaMontoAvisoPB > 10_000 {
		return Features{}, fmt.Errorf("%s tiene que estar entre 0 y 10000 (es %d)", claveOfertaMontoAvisoPB, f.OfertaMontoAvisoPB)
	}
	if _, hay := crudo[claveSorteos]; !hay {
		f.Sorteos = true
	}
	if _, hay := crudo[claveSorteoGratisPorDia]; !hay {
		f.SorteoGratisPorDia = sorteoGratisPorDiaDefecto
	}
	if f.SorteoGratisPorDia < 0 || f.SorteoGratisPorDia > 1000 {
		return Features{}, fmt.Errorf("%s tiene que estar entre 0 y 1000 (es %d)", claveSorteoGratisPorDia, f.SorteoGratisPorDia)
	}
	if f.PrecioDesactualizadoDias < 1 || f.PrecioDesactualizadoDias > 365 {
		return Features{}, fmt.Errorf("precio_desactualizado_dias tiene que estar entre 1 y 365 (es %d)", f.PrecioDesactualizadoDias)
	}
	if f.FiadoPlazoDias < 1 || f.FiadoPlazoDias > 365 {
		return Features{}, fmt.Errorf("%s tiene que estar entre 1 y 365 (es %d)", claveFiadoPlazoDias, f.FiadoPlazoDias)
	}
	if err := sinNegativos(reflect.ValueOf(f), ""); err != nil {
		return Features{}, err
	}
	if err := validarEnums(f); err != nil {
		return Features{}, err
	}
	return f, nil
}

// Serializar arma features.json y rechaza lo que Decodificar rechaza.
func Serializar(f Features) ([]byte, error) {
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return nil, err
	}
	if _, err := Decodificar(b); err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

func validarEnums(f Features) error {
	switch f.ImpresionModo {
	case "siempre", "nunca", "preguntar":
	default:
		return fmt.Errorf("impresion_modo %q inválido (usar siempre, nunca o preguntar)", f.ImpresionModo)
	}
	switch f.ImpresionDefault {
	case "no_imprimir", "imprimir":
	default:
		return fmt.Errorf("impresion_default %q inválido (usar no_imprimir o imprimir)", f.ImpresionDefault)
	}
	if err := validarBalanzaEAN(f.BalanzaEAN); err != nil {
		return err
	}
	if len(f.Terminales) == 0 {
		return errors.New("terminales no puede estar vacío")
	}
	vistas := make(map[string]bool, len(f.Terminales))
	for _, t := range f.Terminales {
		switch t {
		case "manual", "mp_point":
		default:
			return fmt.Errorf("terminal %q inválida (usar manual o mp_point)", t)
		}
		if vistas[t] {
			return fmt.Errorf("terminal %q repetida", t)
		}
		vistas[t] = true
	}
	return nil
}

// exigirCampos verifica que cada campo del struct esté presente y no sea null,
// también en los objetos anidados.
func exigirCampos(crudo []byte, tipo reflect.Type, ruta string) error {
	var m map[string]json.RawMessage
	if err := json.Unmarshal(crudo, &m); err != nil {
		return err
	}
	if m == nil {
		return fmt.Errorf("%s: se esperaba un objeto", nombreRuta(ruta))
	}
	for i := range tipo.NumField() {
		campo := tipo.Field(i)
		clave := campo.Tag.Get("json")
		valor, ok := m[clave]
		if !ok && ruta == "" && (clave == claveFiadoPlazoDias || clave == claveBusqueda || clave == claveOfertaMargenMinimoPB || clave == claveOfertaMontoAvisoPB || clave == claveAsistenteEnabled || clave == claveFuentesCodigos || clave == claveMasUsadosActivo || clave == claveControlarLotes || clave == ClaveEfectivoAvisoRetiro || clave == claveSorteos || clave == claveSorteoGratisPorDia) {
			continue // claves opcionales: si faltan valen 30, {tolerante, 30}, 1500, false, 0 y las dos fuentes prendidas
		}
		if !ok && ruta == "transferencia_ventana." && clave == "ticket_max_horas" {
			continue
		}
		if !ok && ruta == claveFuentesCodigos+"." && clave == "supermercados" {
			continue
		}
		if !ok || string(bytes.TrimSpace(valor)) == "null" {
			return fmt.Errorf("falta el campo %s", ruta+clave)
		}
		if campo.Type.Kind() == reflect.Struct {
			if err := exigirCampos(valor, campo.Type, ruta+clave+"."); err != nil {
				return err
			}
		}
	}
	return nil
}

// sinNegativos rechaza cualquier entero negativo (ningún flag de 10.5 lo admite).
func sinNegativos(v reflect.Value, ruta string) error {
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		if v.Int() < 0 {
			return fmt.Errorf("%s no puede ser negativo", nombreRuta(ruta))
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if err := sinNegativos(v.Field(i), ruta+"."+v.Type().Field(i).Tag.Get("json")); err != nil {
				return err
			}
		}
	case reflect.Slice:
		for i := range v.Len() {
			if err := sinNegativos(v.Index(i), fmt.Sprintf("%s[%d]", ruta, i)); err != nil {
				return err
			}
		}
	}
	return nil
}

func nombreRuta(ruta string) string {
	ruta = strings.Trim(ruta, ".")
	if ruta == "" {
		return "el archivo"
	}
	return ruta
}

// validarBalanzaEAN exige que el prefijo más largo + PLU + valor + verificador
// sumen 13 dígitos (RF-03); los demás prefijos no pueden ser más largos.
func validarBalanzaEAN(b BalanzaEAN) error {
	if len(b.Prefijos) == 0 {
		return errors.New("balanza_ean.prefijos no puede estar vacío")
	}
	maximo := 0
	for _, p := range b.Prefijos {
		if p == "" {
			return errors.New("balanza_ean.prefijos: prefijo vacío")
		}
		for _, c := range p {
			if c < '0' || c > '9' {
				return fmt.Errorf("balanza_ean.prefijos: %q tiene que ser solo dígitos", p)
			}
		}
		maximo = max(maximo, len(p))
	}
	maxDec := 0
	switch b.Valor {
	case "importe":
		maxDec = 2
	case "peso":
		maxDec = 3
	default:
		return fmt.Errorf("balanza_ean.valor %q inválido (usar importe o peso)", b.Valor)
	}
	if b.PLUDigitos < 3 {
		return errors.New("balanza_ean.plu_digitos tiene que ser 3 o más")
	}
	if b.ValorDigitos < 1 {
		return errors.New("balanza_ean.valor_digitos tiene que ser 1 o más")
	}
	if maximo+b.PLUDigitos+b.ValorDigitos+1 != 13 {
		return errors.New("balanza_ean: prefijo + plu_digitos + valor_digitos + 1 tiene que sumar 13")
	}
	if b.Decimales > maxDec {
		return fmt.Errorf("balanza_ean.decimales no puede pasar de %d con %s", maxDec, b.Valor)
	}
	if b.Decimales > b.ValorDigitos {
		return errors.New("balanza_ean.decimales no puede ser mayor que valor_digitos")
	}
	return nil
}
