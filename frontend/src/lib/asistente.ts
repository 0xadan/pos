// Textos y formas puras de la pantalla del Asistente (RF-82, RN-24; T-PC5-10). Sin DOM ni runas.
// El backend manda los textos de aviso, el cupo y los importes ya formateados: acá solo se decide la FORMA
// (tono, nombre corto de cada función, tabla de datos). Nunca se recalcula un importe ni se usa parseFloat.
import { ErrorApi } from './api'
import { validarFotoLocal } from './boletaVista'
import { cuandoVisible } from './fechaAR'

export const MENSAJE_SIN_CONEXION_IA = 'No me pude conectar con la IA. Revisá internet; la caja sigue funcionando igual.'
export const MENSAJE_ALGO_FALLO = 'Algo falló. Probá de nuevo.'
export const MAX_LETRAS_CONSULTA = 1000

/** Las de lectura (decisión 5 de T-PC5-10 y T-NUE-156), las 5 de borrador (decisión 1 de T-PC6-09) y lo que la IA pide sin tener. */
export const NOMBRES_FUNCION: Readonly<Record<string, string>> = {
  ventas_resumen: 'Ventas del período',
  productos_mas_vendidos: 'Más vendidos',
  buscar_producto: 'Buscar producto',
  historial_precio_costo: 'Historial de precio y costo',
  etiquetas_pendientes: 'Etiquetas pendientes',
  ofertas_vigentes: 'Ofertas vigentes',
  cobros_recibidos: 'Cobros recibidos',
  caja_turno_actual: 'Turno de caja',
  rentabilidad: 'Rentabilidad',
  compras_resumen: 'Compras',
  comparar_costos: 'Comparar costos',
  encolar_etiquetas: 'Poner etiquetas',
  proponer_oferta: 'Armar oferta',
  armar_cartel: 'Cartel',
  cargar_boleta: 'Leer boleta',
  armar_reposicion: 'Armar pedido',
  cambiar_precio: 'Cambiar un precio',
  que_falta: 'Qué falta reponer',
  vencimientos: 'Vencimientos',
  ventas_por_hora_y_dia: 'Ventas por hora y día',
  mermas: 'Mermas',
  pagos_pendientes: 'Pagos a proveedores',
  fiado_totales: 'Fiado en totales',
  facturado_vs_tope: 'Facturado y tope',
}

/** Nombre corto de una función, o null si no está en la tabla. */
export function nombreCorto(herramienta: string): string | null {
  return Object.hasOwn(NOMBRES_FUNCION, herramienta) ? (NOMBRES_FUNCION[herramienta] ?? null) : null
}

/** «Para probar»: preguntas de ejemplo. */
export const EJEMPLOS: readonly string[] = [
  '¿Cómo vengo este mes contra el anterior?',
  '¿Qué me conviene reponer mañana?',
  'Armá una oferta con lo que no se mueve',
]

export type TonoPaso = 'exito' | 'error' | 'aviso'
export const ESTADO_PASO: Readonly<Record<string, { texto: string; tono: TonoPaso }>> = {
  OK: { texto: '✓ Bien', tono: 'exito' },
  RECHAZADA: { texto: '✕ Rechazada', tono: 'error' },
  ARGUMENTOS_INVALIDOS: { texto: '! Mal pedida', tono: 'aviso' },
  ERROR: { texto: '✕ Falló', tono: 'error' },
}

export function estadoDelPaso(estado: string): { texto: string; tono: TonoPaso } {
  return Object.hasOwn(ESTADO_PASO, estado) ? ESTADO_PASO[estado]! : { texto: estado, tono: 'aviso' }
}

export interface PasoAsistente {
  id: number
  numero: number
  herramienta: string
  argumentos: unknown
  estado: string
  resultado: unknown
  filas: number
  recortado: boolean
}

/** El motivo de un paso que falló (`{error: texto}` del backend), para ponerlo bajo el nombre. Solo texto. */
export function motivoDelPaso(p: Pick<PasoAsistente, 'estado' | 'resultado'>): string | null {
  if (p.estado !== 'ERROR' || typeof p.resultado !== 'object' || p.resultado === null) return null
  const e = (p.resultado as Record<string, unknown>).error
  return typeof e === 'string' && e.trim() !== '' ? e : null
}

/** «Ver datos» solo con el paso bien y filas. */
export function puedeVerDatos(p: Pick<PasoAsistente, 'estado' | 'filas'>): boolean {
  return p.estado === 'OK' && p.filas > 0
}

const FECHA_ISO = /^(\d{4})-(\d{2})-(\d{2})$/

function textoValor(v: unknown): string {
  if (typeof v === 'string') {
    const m = FECHA_ISO.exec(v)
    return m ? `${m[3]}/${m[2]}` : v
  }
  if (typeof v === 'number' || typeof v === 'boolean') return String(v)
  if (v === null || v === undefined) return '—'
  return JSON.stringify(v)
}

/** El período que se consultó («últimos 7 días», «del 10/12 al 16/12»); sin fechas en el pedido, ''. */
export function periodoDePedido(argumentos: unknown): string {
  if (typeof argumentos !== 'object' || argumentos === null || Array.isArray(argumentos)) return ''
  const { dias, desde, hasta } = argumentos as Record<string, unknown>
  if (typeof dias === 'number') return dias === 1 ? 'hoy' : `últimos ${dias} días`
  if (desde !== undefined && hasta !== undefined) return `del ${textoValor(desde)} al ${textoValor(hasta)}`
  if (desde !== undefined) return `desde el ${textoValor(desde)}`
  if (hasta !== undefined) return `hasta el ${textoValor(hasta)}`
  return ''
}

/** El nombre del paso: el de la tabla o, si no está, el de la función sin guiones bajos. */
export function nombrePaso(herramienta: string): string {
  const texto = herramienta.replaceAll('_', ' ')
  return nombreCorto(herramienta) ?? texto.charAt(0).toUpperCase() + texto.slice(1)
}

export interface ColumnaDatos {
  clave: string
  titulo: string
  derecha: boolean
}
export interface TablaDatos {
  columnas: ColumnaDatos[]
  filas: string[][]
}

const TITULOS: Readonly<Record<string, string>> = {
  producto: 'Producto',
  nombre: 'Nombre',
  cantidad: 'Cantidad',
  monto: 'Monto',
  neto: 'Neto',
  ventas: 'Ventas',
  devoluciones: 'Devoluciones',
  ganancia: 'Ganancia',
  costo: 'Costo',
  comision: 'Comisión',
  neta: 'Neta',
  fecha: 'Fecha',
  proveedor: 'Proveedor',
  total: 'Total',
  precio: 'Precio',
  tickets: 'Tickets',
  clientes_con_deuda: 'Clientes con deuda',
  de_0_a_30_dias: 'De 0 a 30 días',
  de_31_a_60_dias: 'De 31 a 60 días',
  mas_de_60_dias: 'Más de 60 días',
  en_tramite: 'En trámite',
}
const DERECHA = /(^|_)(monto|cantidad|neto|neta|ganancia|costo|total|ventas|devoluciones|comision|precio|tickets|compras|descuento|anterior|nuevo|facturado|en_tramite|tope|disponible)/
const OCULTAS = /(_centavos|_milesimas|_id|_pb)$|^(recortado|unidad|estimada|truncado)$/

function titulo(clave: string): string {
  if (Object.hasOwn(TITULOS, clave)) return TITULOS[clave]!
  const t = clave.replaceAll('_', ' ')
  return t.charAt(0).toUpperCase() + t.slice(1)
}

function esEscalar(v: unknown): v is string | number {
  return typeof v === 'string' || typeof v === 'number'
}

/** Un importe `{centavos, texto}` se muestra con su texto; una lista de nombres, separada por comas. */
function aplanar(v: unknown): unknown {
  if (Array.isArray(v)) return v.length > 0 && v.every((x) => typeof x === 'string') ? v.join(', ') : v
  if (typeof v !== 'object' || v === null) return v
  const o = v as { centavos?: unknown; texto?: unknown }
  return typeof o.centavos === 'number' && typeof o.texto === 'string' ? o.texto : v
}

function aplanarObjeto(o: object): Record<string, unknown> {
  return Object.fromEntries(Object.entries(o).map(([k, v]) => [k, aplanar(v)]))
}

function primerArreglo(o: Record<string, unknown>): unknown[] | null {
  for (const v of Object.values(o)) {
    if (Array.isArray(v) && v.length > 0 && v.every((x) => typeof x === 'object' && x !== null && !Array.isArray(x))) return v
  }
  return null
}

/**
 * Arma la tabla del resultado de un paso. El primer arreglo de objetos son las filas; si no hay, una tabla de dos
 * columnas (dato / valor) con los escalares. Oculta lo de uso interno (`*_centavos`, `*_milesimas`, `*_id`, booleanos);
 * muestra los textos ya formateados tal cual. Un resultado que no es un objeto devuelve null.
 */
export function tablaDeResultado(resultado: unknown): TablaDatos | null {
  if (typeof resultado !== 'object' || resultado === null || Array.isArray(resultado)) return null
  const obj = resultado as Record<string, unknown>
  const arr = primerArreglo(obj)
  if (arr) {
    const filasObj = arr.map((f) => aplanarObjeto(f as object))
    const claves: string[] = []
    for (const f of filasObj) for (const [k, v] of Object.entries(f)) if (!OCULTAS.test(k) && esEscalar(v) && !claves.includes(k)) claves.push(k)
    if (claves.length === 0) return null
    return {
      columnas: claves.map((clave) => ({ clave, titulo: titulo(clave), derecha: DERECHA.test(clave) })),
      filas: filasObj.map((f) => claves.map((k) => (esEscalar(f[k]) ? textoValor(f[k]) : '—'))),
    }
  }
  const pares = Object.entries(aplanarObjeto(obj)).filter(([k, v]) => !OCULTAS.test(k) && esEscalar(v))
  if (pares.length === 0) return null
  // Solo un aviso (pocos clientes con deuda): la frase sola, sin «Dato / Valor».
  if (pares.length === 1 && pares[0]![0] === 'aviso') return { columnas: [{ clave: 'aviso', titulo: 'Aviso', derecha: false }], filas: [[textoValor(pares[0]![1])]] }
  return {
    columnas: [
      { clave: 'dato', titulo: 'Dato', derecha: false },
      { clave: 'valor', titulo: 'Valor', derecha: true },
    ],
    filas: pares.map(([k, v]) => [titulo(k), textoValor(v)]),
  }
}

export function etiquetaUso(n: number): string {
  return n === 1 ? 'Usó 1 consulta' : `Usó ${n} consultas`
}

/** «Usó 3 consultas: compras, más vendidos y buscar producto.» */
export function detalleUso(pasos: readonly Pick<PasoAsistente, 'herramienta'>[]): string {
  const nombres = [...new Set(pasos.map((p) => nombrePaso(p.herramienta).toLowerCase()))]
  const lista = nombres.length > 1 ? `${nombres.slice(0, -1).join(', ')} y ${nombres.at(-1)}` : (nombres[0] ?? '')
  return `${etiquetaUso(pasos.length)}: ${lista}.`
}

/** «Vence en 23 h 58 min» (enteros; ya vencida, «Venció»). `ahora` se inyecta en pruebas. */
export function textoVenceEn(venceEn: string, ahora: Date = new Date()): string {
  const t = Date.parse(venceEn)
  if (Number.isNaN(t)) return ''
  const min = Math.floor((t - ahora.getTime()) / 60000)
  if (min <= 0) return 'Venció'
  const h = Math.floor(min / 60)
  const m = min % 60
  return h === 0 ? `Vence en ${m} min` : `Vence en ${h} h ${m} min`
}

/** «2,4 MB» o «320 KB», con enteros (1 MB = 1.048.576 bytes; un decimal, redondeado). */
export function textoPeso(bytes: number): string {
  const MB = 1024 * 1024
  if (bytes < MB) return `${Math.max(1, Math.round(bytes / 1024))} KB`
  const decimas = Math.floor((bytes * 10 + MB / 2) / MB)
  return `${Math.floor(decimas / 10)},${decimas % 10} MB`
}

/** Misma regla que «Leer boleta» (RF-72): null si la foto sirve, o el texto del backend. */
export function validarAdjunto(f: { type: string; size: number }): string | null {
  return validarFotoLocal(f)
}

/** «Hoy 10:42» o «14/12 11:05» (Buenos Aires), como en todo el sistema. `hoy` se inyecta en pruebas. */
export function fechaHistorial(iso: string, hoy: Date = new Date()): string {
  return cuandoVisible(new Date(iso), hoy)
}

export type TonoAviso = 'ambar' | 'azul' | 'rojo' | 'neutro'
export interface Aviso {
  tono: TonoAviso
  texto: string
  /** La consulta llegó y no se pudo contestar: se titula «No pude responder eso.». */
  sinRespuesta?: true
}

/** La respuesta en trozos para dibujar las `**negritas**`; el resto queda como texto (nunca HTML del modelo). */
export function trozosConNegrita(texto: string): Array<{ texto: string; negrita: boolean }> {
  return texto
    .split(/\*\*([^*\n]+)\*\*/)
    .map((t, i) => ({ texto: t, negrita: i % 2 === 1 }))
    .filter((t) => t.texto !== '')
}

/** Forma del aviso por `respuesta.estado` (el texto lo manda el backend). RESPONDIDO no lleva aviso. */
export const TONO_POR_ESTADO: Readonly<Record<string, TonoAviso>> = {
  SIN_CONEXION: 'ambar',
  CORTADO_PASOS: 'ambar',
  CORTADO_TIEMPO: 'ambar',
  RESPUESTA_INVALIDA: 'ambar',
  CLAVE_RECHAZADA: 'rojo',
  CANCELADO: 'neutro',
}

export function avisoDeEstado(estado: string, texto: string): Aviso | null {
  if (estado === 'RESPONDIDO') return null
  const tono = TONO_POR_ESTADO[estado] ?? 'ambar'
  return tono === 'neutro' ? { tono, texto } : { tono, texto, sinRespuesta: true }
}

export type MotivoNoDisponible = 'desactivado' | 'ia_desactivada' | 'sin_clave' | 'clave_danada' | 'sin_verificar'

/** Textos del contrato (los mismos de los 409); `GET /estado` solo manda el motivo. */
export const MOTIVOS_NO_DISPONIBLE: Readonly<Record<MotivoNoDisponible, string>> = {
  desactivado: 'El asistente está desactivado. Activalo en Configuración.',
  ia_desactivada: 'La IA está desactivada.',
  sin_clave: 'Falta activar la IA.',
  clave_danada: 'Volvé a cargar la clave de la IA.',
  sin_verificar: 'Entrá como Dueño con tu PIN para usar el asistente.',
}

export function esMotivo(m: unknown): m is Exclude<MotivoNoDisponible, 'sin_verificar'> {
  return m === 'desactivado' || m === 'ia_desactivada' || m === 'sin_clave' || m === 'clave_danada'
}

export type ResultadoError =
  | { tipo: 'aviso'; aviso: Aviso; bordeRojo?: boolean; cupoCerrado?: boolean; ocupado?: boolean }
  | { tipo: 'nodisponible'; motivo: MotivoNoDisponible; texto: string }
  | { tipo: 'ignorar' }

/** Qué hacer con un error HTTP del asistente, por código (el texto es el del backend, tal cual). */
export function avisoDeError(e: unknown): ResultadoError {
  if (!(e instanceof ErrorApi)) return { tipo: 'aviso', aviso: { tono: 'rojo', texto: MENSAJE_ALGO_FALLO } }
  switch (e.codigo) {
    case 'cupo_agotado':
      return { tipo: 'aviso', aviso: { tono: 'ambar', texto: e.message }, cupoCerrado: true }
    case 'asistente_ocupado':
      return { tipo: 'aviso', aviso: { tono: 'azul', texto: e.message }, ocupado: true }
    case 'datos_invalidos':
      return { tipo: 'aviso', aviso: { tono: 'rojo', texto: e.message }, bordeRojo: true }
    case 'boleta_invalida':
    case 'boleta_muy_grande':
    case 'padre_inactivo':
    case 'conversacion_no_existe':
      return { tipo: 'aviso', aviso: { tono: 'rojo', texto: e.message } }
    case 'dueno_sin_verificar':
    case 'sin_operador': // el celular, con la llave del Dueño vencida
      return { tipo: 'nodisponible', motivo: 'sin_verificar', texto: e.message }
    case 'asistente_desactivado':
      return { tipo: 'nodisponible', motivo: 'desactivado', texto: e.message }
    case 'ia_desactivada':
      return { tipo: 'nodisponible', motivo: 'ia_desactivada', texto: e.message }
    case 'ia_sin_clave':
      return { tipo: 'nodisponible', motivo: e.message === MOTIVOS_NO_DISPONIBLE.clave_danada ? 'clave_danada' : 'sin_clave', texto: e.message }
    case 'sin_consulta_en_curso':
      return { tipo: 'ignorar' }
    case 'sin_conexion':
      return { tipo: 'aviso', aviso: { tono: 'ambar', texto: MENSAJE_SIN_CONEXION_IA } }
    default:
      return { tipo: 'aviso', aviso: { tono: 'rojo', texto: MENSAJE_ALGO_FALLO } }
  }
}

/** Lo que hace cada botón de las tarjetas de borrador (RF-83): los pone quien abre el asistente. */
export interface AccionesBorrador {
  onVerEtiquetas: () => void
  onVerImagen: (ofertaId: number) => void
  onCartel: (ofertaId: number) => void
  onRevisarOferta: (ofertaId: number) => void
  onRevisarCompra: (lecturaId: number) => void
  onVerCompra: (compraId: number) => void
  onLeerBoleta: () => void
  onVerPedido: (pedidoId: number) => void
  onComprobarCompra: (lecturaId: number) => void
}
