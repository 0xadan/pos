// Piezas comunes de las llaves de Configuración (T-DIS-10): «Opciones» se repartió por tema y cada pieza usa estos nombres,
// y la casilla de 24 px.
import { UMBRAL_LECTOR_MAX_MS, UMBRAL_LECTOR_MIN_MS } from '../../lib/configuracionVista'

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
  controlar_lotes: 'Controlar lotes de tarjeta',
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
  efectivo_aviso_retiro_centavos: 'Aviso de retiro',
}

/** Fuentes del alta por código (RF-12, ADR 0080), en el orden en que se consultan. */
export const NOMBRES_FUENTES_CODIGOS = [
  { clave: 'openfoodfacts', nombre: 'Open Food Facts' },
  { clave: 'preciosclaros', nombre: 'Precios Claros' },
  { clave: 'supermercados', nombre: 'Carrefour y Jumbo' },
] as const

export type FuentesCodigos = Record<(typeof NOMBRES_FUENTES_CODIGOS)[number]['clave'], boolean>

/** Atribución de los datos y las fotos del alta por código: va detrás del «?» de la tarjeta, no en el alta. */
export const ATRIBUCION_FUENTES_CODIGOS = 'Datos y fotos de productos: Open Food Facts (ODbL, CC BY-SA), Precios Claros, Carrefour y Jumbo.'

/** Valor de `fuentes_codigos`; lo que falte (backend viejo) cuenta como prendido, igual que en el servidor. */
export function fuentesCodigosDe(v: unknown): FuentesCodigos {
  const o = typeof v === 'object' && v !== null ? (v as Record<string, unknown>) : {}
  return { openfoodfacts: o.openfoodfacts !== false, preciosclaros: o.preciosclaros !== false, supermercados: o.supermercados !== false }
}

/** Casilla de 24 px. */
export const CASILLA = 'm-0 size-[1.5em] flex-none accent-tinta'
