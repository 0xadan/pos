// Piezas comunes de las llaves de Configuración (T-DIS-10): «Opciones» se repartió por tema y cada pieza usa estos nombres,
// la casilla de 24 px y el reparto de las llaves de solo lectura por sección.
import type { Configuracion } from '../../lib/configuracionApi'
import { UMBRAL_LECTOR_MAX_MS, UMBRAL_LECTOR_MIN_MS, textoValorFlag } from '../../lib/configuracionVista'
import type { SeccionConfiguracion } from '../../lib/gestion'

export const NOMBRES: Record<string, string> = {
  politica_facturacion: 'Política de facturación',
  redondeo_precio_multiplo_centavos: 'Redondear precios calculados de a ($, 0 = no)',
  arca_tope_consumidor_final_centavos: 'Tope de consumidor final',
  arca_condicion_iva_receptor_default: 'Condición de IVA por defecto',
  monotributo_alerta_pct: 'Avisos de monotributo (%)',
  stock_control_global: 'Control de stock',
  balanza_serie_enabled: 'Balanza por puerto serie',
  balanza_ean: 'Etiquetas de balanza',
  fiado_enabled: 'Fiado (cuenta corriente)',
  listas_precios_enabled: 'Listas de precios',
  reparto_enabled: 'Reparto',
  visor_cliente_enabled: 'Visor para el cliente',
  ia_module_enabled: 'Ayuda con IA',
  asistente_enabled: 'Asistente de consultas',
  multi_cuit_enabled: 'Varios CUIT',
  terminales: 'Terminales de tarjeta',
  mp_integracion_enabled: 'Integración con Mercado Pago',
  mp_qr_vencimiento: 'Vencimiento del QR (segundos)',
  transferencia_ventana: 'Ventana de transferencias',
  agrupar_escaneos: 'Agrupar escaneos repetidos',
  lector_umbral_ms: `Velocidad del lector (ms, de ${UMBRAL_LECTOR_MIN_MS} a ${UMBRAL_LECTOR_MAX_MS})`,
  mas_usados: 'Más usados',
  pin_intentos_max: 'Intentos de PIN',
  alerta_costo_pb: 'Aviso de cambio de costo',
  precio_desactualizado_dias: 'Precio desactualizado (días, de 1 a 365)',
  pendiente_cae_alerta_horas: 'Aviso de CAE pendiente (horas)',
  cert_arca_alerta_dias: 'Aviso de vencimiento del certificado (días)',
  fiado_plazo_dias: 'Plazo de pago del fiado (días)',
  busqueda: 'Búsqueda tolerante',
  fuentes_codigos: 'Códigos de barras',
}

/** Fuentes del alta por código (RF-12, ADR 0080), en el orden en que se consultan. */
export const NOMBRES_FUENTES_CODIGOS = [
  { clave: 'openfoodfacts', nombre: 'Open Food Facts' },
  { clave: 'preciosclaros', nombre: 'Precios Claros' },
] as const

export type FuentesCodigos = Record<(typeof NOMBRES_FUENTES_CODIGOS)[number]['clave'], boolean>

/** Atribución de los datos y las fotos del alta por código: va detrás del «?» de la tarjeta, no en el alta. */
export const ATRIBUCION_FUENTES_CODIGOS = 'Datos y fotos de productos: Open Food Facts (ODbL, CC BY-SA) y Precios Claros.'

/** Valor de `fuentes_codigos`; lo que falte (backend viejo) cuenta como prendido, igual que en el servidor. */
export function fuentesCodigosDe(v: unknown): FuentesCodigos {
  const o = typeof v === 'object' && v !== null ? (v as Record<string, unknown>) : {}
  return { openfoodfacts: o.openfoodfacts !== false, preciosclaros: o.preciosclaros !== false }
}

/** Casilla de 24 px (boceto ConfigOpciones). */
export const CASILLA = 'm-0 size-[1.5em] flex-none accent-tinta'

/** Sí/No en lugar de una casilla deshabilitada (LEEME-2, decisión 5). */
export function textoSoloLectura(clave: string, valor: unknown): string {
  if (typeof valor === 'boolean') return valor ? 'Sí' : 'No'
  return textoValorFlag(clave, valor)
}

/** Llaves de solo lectura que se muestran en cada sección, según su tema (propuesta 0057). Lo que no figura (agrupar escaneos, lector, más usados, búsqueda, reparto, visor) va a «Caja y teclas». */
export const SOLO_LECTURA_POR_SECCION: Partial<Record<SeccionConfiguracion, readonly string[]>> = {
  balanza: ['balanza_serie_enabled', 'balanza_ean'],
  fiado: ['fiado_enabled', 'fiado_plazo_dias'],
  'precios-y-stock': [
    'redondeo_precio_multiplo_centavos',
    'precio_desactualizado_dias',
    'stock_control_global',
    'listas_precios_enabled',
    'alerta_costo_pb',
    'fuentes_codigos',
  ],
  'cuentas-de-cobro': [
    'mp_integracion_enabled',
    'mp_qr_vencimiento',
    'terminales',
    'transferencia_ventana',
    'politica_facturacion',
    'arca_tope_consumidor_final_centavos',
    'arca_condicion_iva_receptor_default',
    'monotributo_alerta_pct',
    'pendiente_cae_alerta_horas',
    'cert_arca_alerta_dias',
    'multi_cuit_enabled',
  ],
  pin: ['pin_intentos_max'],
  'asistente-e-ia': ['ia_module_enabled', 'asistente_enabled'],
}

const CON_SECCION = new Set(Object.values(SOLO_LECTURA_POR_SECCION).flat())

/** Claves de solo lectura (no editables, sin las de Impresión) que van en la sección dada. */
export function soloLecturaDe(flags: Configuracion['flags'], seccion: SeccionConfiguracion): string[] {
  const propias = SOLO_LECTURA_POR_SECCION[seccion]
  return flags.catalogo
    .filter((f) => !f.editable && !f.clave.startsWith('impresion_'))
    .map((f) => f.clave)
    .filter((c) => (propias ? propias.includes(c) : seccion === 'caja-y-teclas' && !CON_SECCION.has(c)))
}
