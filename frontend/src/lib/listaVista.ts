// Textos puros de «Listas de corredores» (RF-17, CU-03, CP-17, RN-24; plan T-PC6-01, tanda 1). Sin DOM. Los motivos son
// los nueve de diseno.md (decisión 8); el contrato da solo códigos. La diferencia en % sale de `diferencia_max_pb`
// (puntos básicos enteros, sin float). Lo que trae la IA es texto (RN-24).
import { fechaCorta } from '../components/compras/fecha'
import { formatearPantalla } from './dinero'
import type { ProductoComparado, TipoProductoLista } from './listasApi'

export const MOTIVOS_LISTA: readonly string[] = [
  'confianza_baja',
  'sin_cruce',
  'ambiguo',
  'codigo_sin_nombre',
  'sin_costo',
  'pack_invalido',
  'repetido',
  'variacion_grande',
  'factor_sospechoso',
]

const TEXTO_MOTIVO: Readonly<Record<string, string>> = {
  confianza_baja: 'Lectura dudosa.',
  sin_cruce: 'No está en el catálogo.',
  ambiguo: 'Hay varios parecidos.',
  codigo_sin_nombre: 'El código no coincide con el nombre.',
  sin_costo: 'No se leyó el costo.',
  pack_invalido: 'El pack no es válido.',
  repetido: 'Ya está en otra línea.',
  variacion_grande: 'Muy distinto del costo actual.',
  factor_sospechoso: 'Revisá si es por pack.',
}

export const TEXTO_PESABLE_POR_PACK = 'Un pesable no va por pack.'

/** Texto del motivo; `pesablePorPack` solo cambia `pack_invalido`. Un código desconocido no tiene texto (null). */
export function textoMotivoLista(codigo: string, pesablePorPack = false): string | null {
  if (codigo === 'pack_invalido' && pesablePorPack) return TEXTO_PESABLE_POR_PACK
  return Object.hasOwn(TEXTO_MOTIVO, codigo) ? (TEXTO_MOTIVO[codigo] ?? null) : null
}

/** Primero lo que impide tildar la línea, después lo que pide revisar, al final la confianza. */
const ORDEN_MOTIVOS: readonly string[] = [
  'sin_costo',
  'pack_invalido',
  'repetido',
  'ambiguo',
  'sin_cruce',
  'codigo_sin_nombre',
  'variacion_grande',
  'factor_sospechoso',
  'confianza_baja',
]

/** El código del motivo que se muestra en la fila (uno solo); null si ninguno tiene texto. */
export function motivoPrincipalLista(motivos: readonly string[]): string | null {
  return ORDEN_MOTIVOS.find((m) => motivos.includes(m)) ?? null
}

/** Cómo se muestra un error al leer la lista. */
export interface ClaseErrorLista {
  tono: 'aviso' | 'error'
  /** Deja «Leer lista» deshabilitado hasta salir de la pantalla. */
  bloquea: boolean
  /** Descarta el archivo elegido (no sirve). */
  limpiaArchivo: boolean
}

export function claseErrorLeerLista(codigo: string): ClaseErrorLista {
  switch (codigo) {
    case 'tope_lecturas':
    case 'ia_desactivada':
    case 'ia_sin_clave':
    case 'ia_clave_danada':
      return { tono: 'aviso', bloquea: true, limpiaArchivo: false }
    case 'lista_invalida':
    case 'lista_muy_grande':
      return { tono: 'error', bloquea: false, limpiaArchivo: true }
    default:
      // ia_no_disponible, ia_clave_rechazada, ia_respuesta_invalida, leyendo_lista, datos_invalidos, padre_inactivo,
      // sin_conexion y lo inesperado: conservan el archivo y se reintenta a mano con el mismo botón.
      return { tono: 'error', bloquea: false, limpiaArchivo: false }
  }
}

export const MENSAJE_LISTA_INVALIDA = 'Ese archivo no se puede leer. Subí un PDF o una foto JPG o PNG.'
export const MENSAJE_LISTA_PESADA = 'El archivo es muy pesado (hasta 10 MB).'
export const MAX_LISTA_BYTES = 10 * 1024 * 1024

/** Misma regla y mismos textos que el backend (RF-17), para no subir lo que va a rechazar. null = sirve. */
export function validarArchivoLista(f: { type: string; size: number }): string | null {
  const tipos = ['application/pdf', 'image/jpeg', 'image/png']
  if (!tipos.includes(f.type) || f.size === 0) return MENSAJE_LISTA_INVALIDA
  if (f.size > MAX_LISTA_BYTES) return MENSAJE_LISTA_PESADA
  return null
}

/** «850 B», «12,3 KB», «2,5 MB»: un decimal, con aritmética entera. */
export function textoPeso(bytes: number): string {
  if (!Number.isSafeInteger(bytes) || bytes < 0) return ''
  if (bytes < 1024) return `${bytes} B`
  const unidad = bytes < 1024 * 1024 ? 1024 : 1024 * 1024
  const sufijo = unidad === 1024 ? 'KB' : 'MB'
  const decimas = Math.floor((bytes * 10) / unidad)
  const entero = Math.floor(decimas / 10)
  const dec = decimas % 10
  return dec === 0 ? `${entero} ${sufijo}` : `${entero},${dec} ${sufijo}`
}

export function textoGuardarCotizaciones(n: number): string {
  return n === 1 ? 'Guardar 1 cotización' : `Guardar ${n} cotizaciones`
}

/** Por qué «Guardar 0 cotizaciones» está apagado (U-092). */
export function motivoSinCotizaciones(n: number): string | null {
  return n === 0 ? 'Tildá las que querés guardar.' : null
}

/** Aviso verde al volver a la comparación: «3 cotizaciones guardadas.». */
export function textoCotizacionesGuardadas(n: number): string {
  return n === 1 ? '1 cotización guardada.' : `${n} cotizaciones guardadas.`
}

export const TEXTO_HAY_MAS = 'Hay más productos. Buscá por nombre para verlos.'

/** Diferencia máxima en %: «—» sin dato o con un solo proveedor; si no, sale de los puntos básicos (sin float). */
export function textoDiferenciaPb(pb: number | null, cantidadProveedores: number): string {
  if (pb === null || cantidadProveedores < 2) return '—'
  // Lienzo 00f4: un decimal y un espacio antes del %, «4,7 %» (mitad hacia arriba, con enteros).
  const decimas = Math.floor((pb + 5) / 10)
  const entero = Math.floor(decimas / 10)
  const dec = decimas % 10
  return `${entero.toLocaleString('es-AR')}${dec === 0 ? '' : `,${dec}`} %`
}

/** «$300» (la diferencia en pesos); null si no se muestra. */
export function textoDiferenciaCentavos(centavos: number, pb: number | null, cantidadProveedores: number): string | null {
  if (pb === null || cantidadProveedores < 2) return null
  return formatearPantalla(centavos)
}

/** Importe por unidad; los pesables van por kilo: «$6.200/kg». */
export function textoPorUnidad(centavos: number, tipo: TipoProductoLista): string {
  return `${formatearPantalla(centavos)}${tipo === 'PESABLE' ? '/kg' : ''}`
}

/** «Costo actual $3.300», «Costo actual ≈ $9.500/kg» (≈ = costo estimado, RN-17). */
export function textoCostoActual(p: Pick<ProductoComparado, 'costoActualCentavos' | 'costoActualReal' | 'productoTipo'>): string {
  return `Costo actual ${p.costoActualReal ? '' : '≈ '}${textoPorUnidad(p.costoActualCentavos, p.productoTipo)}`
}

/** «Pack x6 · $18.000», «Por kilo», «Por unidad». */
export function textoPresentacion(c: { unidadesPorPack: number; precioCostoCentavos: number }, tipo: TipoProductoLista): string {
  if (tipo === 'PESABLE') return 'Por kilo'
  if (c.unidadesPorPack > 1) return `Pack x${c.unidadesPorPack} · ${formatearPantalla(c.precioCostoCentavos)}`
  return 'Por unidad'
}

/** «Actual $1.180»; con pesable «Actual $6.000/kg». */
export function textoActual(centavos: number, tipo: TipoProductoLista): string {
  return `Actual ${textoPorUnidad(centavos, tipo)}`
}

/** «Mayorista Norte · 02/12» (día y mes, del año de `hoy`) o con año si es de otro. */
export function textoOtroProveedor(nombre: string, vigenciaDesde: string, hoy: string): string {
  const [a, m, d] = vigenciaDesde.split('-')
  return `${nombre} · ${a === hoy.slice(0, 4) ? `${d}/${m}` : fechaCorta(vigenciaDesde)}`
}

export function textoSinResultados(q: string): string {
  return `Ninguna cotización de «${q.trim()}».`
}

export const TEXTO_LISTAS_VACIA = 'Todavía no hay listas.'
