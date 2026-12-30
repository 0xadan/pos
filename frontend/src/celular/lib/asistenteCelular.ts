// El asistente en el celular (RF-82, RN-24; láminas 04b y 04j): plazos, y cómo entran los datos en el ancho del
// teléfono. Los importes llegan escritos por el backend: acá no se calcula ninguno.
import { ErrorApi, type Api } from '../../lib/api'
import {
  motivoDelPaso,
  nombrePaso,
  periodoDePedido,
  puedeVerDatos,
  tablaDeResultado,
  textoVenceEn,
  type MotivoNoDisponible,
  type PasoAsistente,
  type TablaDatos,
} from '../../lib/asistente'
import type { Borrador } from '../../lib/asistenteApi'
import { plata } from './fichaCelular'
import type { ApiCelular } from './apiCelular'

/** El servidor corta la consulta a los 90 s y contesta igual: se espera un poco más. */
export const ESPERA_RESPUESTA_MS = 100_000
/** La foto viaja por los datos del teléfono antes de que empiecen a correr los 90 s. */
export const ESPERA_CON_FOTO_MS = 180_000

/** Las sugeridas: un toque pregunta. */
export const SUGERIDAS: ReadonlyArray<{ rotulo: string; pregunta: string }> = [
  { rotulo: 'Vendido hoy por medio de pago', pregunta: '¿Cuánto se vendió hoy por medio de pago?' },
  { rotulo: 'Lo más vendido del mes', pregunta: '¿Qué fue lo más vendido del mes?' },
  { rotulo: 'Etiquetas pendientes', pregunta: '¿Qué etiquetas hay pendientes?' },
  { rotulo: 'Cómo va la ganancia', pregunta: '¿Cómo va la ganancia del mes?' },
]

/** `alVencer`: la llave del Dueño ya no vale; hay que volver a pedir el PIN. */
export function apiAsistente(api: Pick<ApiCelular, 'pedir'>, alVencer?: () => void): Api {
  return {
    pedir: async (metodo, ruta, cuerpo, opciones) => {
      const signal = opciones?.signal
      const pregunta = ruta === '/api/asistente/mensajes'
      try {
        return await api.pedir(
          metodo,
          ruta,
          cuerpo,
          pregunta ? { esperaMs: cuerpo instanceof FormData ? ESPERA_CON_FOTO_MS : ESPERA_RESPUESTA_MS, ...(signal ? { signal } : {}) } : undefined,
        )
      } catch (err) {
        if (err instanceof ErrorApi && err.codigo === 'sin_operador') alVencer?.()
        throw err
      }
    },
  }
}

type Paso = Omit<PasoAsistente, 'id' | 'numero'>

const MEDIOS: Readonly<Record<string, string>> = { EFECTIVO: 'Efectivo', TRANSFERENCIA: 'Transferencia', QR: 'QR', TARJETA: 'Tarjeta' }
const GRUPOS: Readonly<Record<string, string>> = { medios: 'Por medio de pago', rubros: 'Por rubro', dias: 'Por día' }

export interface GrupoDatos {
  titulo: string
  tabla: TablaDatos
}
export interface ConsultaUsada {
  titulo: string
  motivo: string | null
  recortado: boolean
  grupos: GrupoDatos[]
}

/** El backend escribe los importes redondos sin centavos; en el celular van siempre con dos. */
const conCentavos = (celda: string): string => (/^-?\$[\d.]+$/.test(celda) ? `${celda},00` : celda)
const importesCompletos = (t: TablaDatos): TablaDatos => ({ ...t, filas: t.filas.map((f) => f.map(conCentavos)) })

/** Cada lista del resultado, en su orden. */
function listas(resultado: unknown): GrupoDatos[] {
  if (typeof resultado !== 'object' || resultado === null || Array.isArray(resultado)) return []
  const out: GrupoDatos[] = []
  for (const [k, v] of Object.entries(resultado)) {
    if (!Array.isArray(v) || v.length === 0) continue
    const tabla = tablaDeResultado({ [k]: v })
    if (!tabla) continue
    if (k === 'medios') tabla.filas = tabla.filas.map((f) => f.map((c) => MEDIOS[c] ?? c))
    out.push({ titulo: GRUPOS[k] ?? '', tabla: importesCompletos(tabla) })
  }
  return out
}

/** Los datos sueltos (totales). El período ya está en el título. */
function sueltos(resultado: unknown): GrupoDatos[] {
  if (typeof resultado !== 'object' || resultado === null || Array.isArray(resultado)) return []
  const tabla = tablaDeResultado(Object.fromEntries(Object.entries(resultado).filter(([k, v]) => k !== 'desde' && k !== 'hasta' && !Array.isArray(v))))
  return tabla ? [{ titulo: '', tabla: importesCompletos(tabla) }] : []
}

const MAX_EN_GLOBO = 6

/** Los pares que van dentro del globo: una sola consulta, con una lista corta de dos columnas. Si no, nada. */
export function datosEnGlobo(pasos: readonly Paso[]): string[][] {
  const [p] = pasos
  if (pasos.length !== 1 || !puedeVerDatos(p)) return []
  const tabla = listas(p.resultado)[0]?.tabla
  return tabla && tabla.columnas.length === 2 && tabla.filas.length <= MAX_EN_GLOBO ? tabla.filas : []
}

const nombre = (p: Paso): string => (p.herramienta === 'ventas_resumen' ? 'Ventas' : nombrePaso(p.herramienta))

function periodo(p: Paso): string {
  const a = p.argumentos as { desde?: unknown; hasta?: unknown } | null
  const unDia = typeof a?.desde === 'string' && a.desde === a.hasta
  return periodoDePedido(unDia ? { desde: a.desde } : p.argumentos).replace(unDia ? /^desde el / : /$^/, '')
}

const conPeriodo = (p: Paso): string => [nombre(p), periodo(p)].filter((x) => x !== '').join(' · ')

export function datosUsados(pasos: readonly Paso[]): ConsultaUsada[] {
  return pasos.map((p) => ({
    titulo: conPeriodo(p),
    motivo: motivoDelPaso(p) ?? (p.estado === 'OK' ? null : 'No se pudo consultar.'),
    recortado: p.recortado,
    grupos: p.estado === 'OK' ? [...sueltos(p.resultado), ...listas(p.resultado)] : [],
  }))
}

const minuscula = (t: string): string => t.charAt(0).toLowerCase() + t.slice(1)

export function textoUsados(pasos: readonly Paso[]): string {
  const [p] = pasos
  return `Datos usados: ${pasos.length === 1 ? minuscula(conPeriodo(p)) : [...new Set(pasos.map((x) => minuscula(nombre(x))))].join(', ')}`
}

export interface TarjetaBorrador {
  titulo: string
  texto?: string
  boton?: { texto: string; ruta: string }
}

/** Lo que dejó armado (RF-83). Nada se aplica desde acá: abre la lista donde se decide, o dice que es en la PC. */
export function tarjetaDe(b: Borrador, simple: boolean, ahora?: Date): TarjetaBorrador {
  switch (b.tipo) {
    case 'COMPRA_A_REVISAR': {
      const vence = textoVenceEn(b.venceEn, ahora)
      return {
        titulo: ['Compra a revisar', ...(b.totalCentavos === undefined ? [] : [plata(b.totalCentavos)])].join(' · '),
        texto: vence === 'Venció' ? 'Ya no está para revisar.' : `Revisala en la PC, en Compras.${vence === '' ? '' : ` ${vence}.`}`,
      }
    }
    case 'OFERTA':
      return { titulo: 'Oferta en borrador', boton: { texto: 'Ver las ofertas', ruta: simple ? '#/ofertas' : '#/compras/ofertas' } }
    case 'PEDIDO':
      return { titulo: 'Pedido en borrador', boton: { texto: 'Ver los pedidos', ruta: simple ? '#/pedidos' : '#/compras/pedidos' } }
    case 'ETIQUETAS': {
      const n = b.etiquetaIds.length + b.yaEstaban.length
      return { titulo: `${n === 1 ? '1 etiqueta' : `${n} etiquetas`} en Imprimir`, boton: { texto: 'Ver las etiquetas', ruta: '#/imprimir' } }
    }
  }
}

export function textoCupo(cupo: { usados: number; total: number }, lecturas: number | null): string {
  const quedan = Math.max(0, cupo.total - cupo.usados)
  const boletas = lecturas === null ? '' : ` y ${lecturas === 1 ? '1 lectura' : `${lecturas} lecturas`} de boleta`
  return `Te ${quedan === 1 ? 'queda' : 'quedan'} ${quedan} de ${cupo.total} consultas${boletas} hoy.`
}

const EN_LA_PC = 'en la PC, en Configuración › Asistente e IA.'

export function sinRespuesta(motivo: MotivoNoDisponible): { titulo: string; texto: string } {
  switch (motivo) {
    case 'sin_clave':
      return { titulo: 'Falta activar la IA', texto: `La clave se carga ${EN_LA_PC}` }
    case 'clave_danada':
      return { titulo: 'No se puede leer la clave guardada', texto: `Cargala de nuevo ${EN_LA_PC}` }
    case 'sin_verificar':
      return { titulo: 'Entrá de nuevo con tu PIN', texto: 'El asistente es solo para el Dueño.' }
    default:
      return { titulo: 'El asistente está apagado', texto: `Se prende ${EN_LA_PC}` }
  }
}
