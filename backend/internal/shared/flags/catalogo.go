package flags

import "slices"

// Aplica dice cuándo tiene efecto el cambio de un flag.
type Aplica string

// Momentos en que se aplica un flag editable.
const (
	AplicaInstante Aplica = "instante"
	AplicaReinicio Aplica = "reinicio"
)

// Flag describe una clave de primer nivel de features.json para la pantalla
// de Configuración. Etapa es la del requisito que la usa.
type Flag struct {
	Clave    string
	Etapa    string
	Editable bool
	Aplica   Aplica // solo si es editable
}

var catalogo = []Flag{
	{Clave: "politica_facturacion", Etapa: "PC-3"},
	{"impresion_modo", "PC-1", true, AplicaInstante},
	{"impresion_default", "PC-1", true, AplicaInstante},
	{"redondeo_precio_multiplo_centavos", "PC-1", true, AplicaInstante},
	{Clave: "arca_tope_consumidor_final_centavos", Etapa: "PC-3"},
	{Clave: "arca_condicion_iva_receptor_default", Etapa: "PC-3"},
	{Clave: "monotributo_alerta_pct", Etapa: "PC-3"},
	{"stock_control_global", "PC-6", true, AplicaInstante},
	{Clave: "balanza_serie_enabled", Etapa: "PC-4"},
	{"balanza_ean", "PC-4", true, AplicaInstante},
	{"fiado_enabled", "PC-1", true, AplicaInstante},
	{"fiado_plazo_dias", "PC-4", true, AplicaInstante},
	{Clave: "listas_precios_enabled", Etapa: "PC-6"},
	{Clave: "reparto_enabled", Etapa: "PC-6"},
	{Clave: "visor_cliente_enabled", Etapa: "PC-5"},
	{"ia_module_enabled", "PC-1", true, AplicaInstante},
	{"asistente_enabled", "PC-5", true, AplicaInstante},
	{Clave: "multi_cuit_enabled", Etapa: "PC-3"},
	{"terminales", "PC-2", true, AplicaInstante},
	{"mp_integracion_enabled", "PC-2", true, AplicaInstante},
	{"mp_qr_vencimiento", "PC-2", true, AplicaInstante},
	{claveControlarLotes, "PC-5", true, AplicaInstante},
	{Clave: "transferencia_ventana", Etapa: "PC-2"},
	{"agrupar_escaneos", "PC-1", true, AplicaInstante},
	{"lector_umbral_ms", "PC-1", true, AplicaInstante},
	{"mas_usados", "PC-1", true, AplicaInstante},
	{"mas_usados_activo", "PC-1", true, AplicaInstante},
	{"busqueda", "PC-5", true, AplicaInstante},
	{Clave: "pin_intentos_max", Etapa: "PC-4"},
	{Clave: "alerta_costo_pb", Etapa: "PC-5"},
	{"precio_desactualizado_dias", "PC-6", true, AplicaInstante},
	{Clave: "pendiente_cae_alerta_horas", Etapa: "PC-3"},
	{Clave: "cert_arca_alerta_dias", Etapa: "PC-3"},
	{ClaveEfectivoAvisoRetiro, "PC-4", true, AplicaInstante},
	{Clave: "oferta_margen_minimo_pb", Etapa: "PC-5"},
	{Clave: "oferta_monto_aviso_pb", Etapa: "PC-5"},
	{"fuentes_codigos", "PC-1", true, AplicaInstante},
	{Clave: "sorteos", Etapa: "PC-6"},
	{Clave: "sorteo_gratis_por_dia", Etapa: "PC-6"},
}

// Catalogo devuelve una entrada por clave de Features, en orden (copia).
func Catalogo() []Flag { return slices.Clone(catalogo) }
