import { parsearCentavos } from './dinero'
import { entradaDesdeTexto, sinComaFinal } from './montoEntrada'
// Textos y colores del tope anual (RF-11, RF-70, HU-21). Puro: sin DOM, sin float.
import { porcentajeSinCeros } from './dinero'
export type NivelTope = 'sin_tope' | 'normal' | 'amarilla' | 'roja' | 'superado'
export type ProyeccionTope = { tipo: 'meses'; meses: number } | { tipo: 'sin_datos' | 'superado' | 'sin_tope' }

export function textoProyeccion(p: ProyeccionTope): string {
  switch (p.tipo) {
    case 'meses':
      return `A este ritmo llega al tope en ${p.meses} ${p.meses === 1 ? 'mes' : 'meses'}`
    case 'sin_datos':
      return 'Sin datos para proyectar'
    case 'superado':
      return 'Ya llegó al tope'
    case 'sin_tope':
      return 'Falta cargar el tope'
  }
}

const CLASES: Record<NivelTope, string> = {
  normal: 'bg-slate-100 text-slate-800',
  amarilla: 'bg-yellow-100 text-yellow-900',
  roja: 'bg-red-100 text-red-800',
  superado: 'bg-red-200 text-red-900',
  sin_tope: 'bg-amber-100 text-amber-900',
}

export function claseNivelTope(n: NivelTope): string {
  return CLASES[n]
}

/** pb enteros (10000 = 100%), truncado a 2 decimales y sin ceros de más. */
export function textoPorcentajePB(pb: number | null): string {
  if (pb === null) return '—'
  const v = pb < 0 ? 0 : Math.trunc(pb)
  return `${porcentajeSinCeros(v)}%`
}

const MESES = ['enero', 'febrero', 'marzo', 'abril', 'mayo', 'junio', 'julio', 'agosto', 'septiembre', 'octubre', 'noviembre', 'diciembre']

/** `vence` = AAAA-MM-DD. */
export function textoRecordatorio(vence: string): string {
  const [, m, d] = vence.split('-')
  return `Recategorización hasta el ${Number(d)} de ${MESES[Number(m) - 1]}`
}

export function claveDescarteRecordatorio(turnoId: number, vence: string): string {
  return `pos.tope.recordatorio.${turnoId}.${vence}`
}

/** Aviso corto del cobro para un CUIT en alerta; null si no hace falta. */
const cap = (t: string): string => t.charAt(0).toUpperCase() + t.slice(1)

export function avisoNivelCuit(cuit: string, nivel: NivelTope, pb: number | null, razonSocial?: string): string | null {
  const quien = razonSocial !== undefined && razonSocial.trim() !== '' ? razonSocial.trim() : `el CUIT ${cuit}`
  if (nivel === 'amarilla') return `${cap(quien)} va por el ${textoPorcentajePB(pb)} del tope anual.`
  if (nivel === 'roja') return `Ojo: ${quien} está cerca del tope anual (${textoPorcentajePB(pb)}).`
  if (nivel === 'superado') return `${cap(quien)} ya llegó al tope anual.`
  return null
}

const MILES = /^(\d{1,3}(?:\.\d{3})+)(?:,(\d{0,2}))?$/
const SIN_MILES = /^(\d{1,12})(?:[.,](\d{0,2}))?$/

/**
 * Tope anual escrito → centavos enteros; null si no se entiende o es 0. Acepta «$» y puntos de miles, como lo muestra
 * la lista. No usa MAX_IMPORTE_CENTAVOS: ese límite es de los importes de venta y hay topes que lo pasan.
 */
export function centavosDeTope(texto: string): number | null {
  const t = texto.trim().replace(/^\$\s*/, '')
  const m = MILES.exec(t) ?? SIN_MILES.exec(t)
  if (m === null) return null
  const pesos = m[1].replaceAll('.', '')
  if (pesos.length > 12) return null
  const centavos = Number(pesos + (m[2] ?? '').padEnd(2, '0'))
  return centavos > 0 ? centavos : null
}

/**
 * «Vigente desde» escrito como dd/mm/aaaa → AAAA-MM-DD, la fecha que espera la API.
 * Acepta 1 o 2 dígitos en día y mes y «/», «-» o «.» como separador; null si no es una fecha que exista.
 */
export function fechaDesdeTexto(texto: string): string | null {
  const m = /^(\d{1,2})[/.-](\d{1,2})[/.-](\d{4})$/.exec(texto.trim())
  if (m === null) return null
  const dia = Number(m[1])
  const mes = Number(m[2])
  const anio = Number(m[3])
  if (anio < 1900 || mes < 1 || mes > 12 || dia < 1) return null
  const bisiesto = (anio % 4 === 0 && anio % 100 !== 0) || anio % 400 === 0
  const dias = [31, bisiesto ? 29 : 28, 31, 30, 31, 30, 31, 31, 30, 31, 30, 31][mes - 1]
  if (dia > dias) return null
  return `${m[3]}-${String(mes).padStart(2, '0')}-${String(dia).padStart(2, '0')}`
}

/** AAAA-MM-DD de la API → dd/mm/aaaa del campo; lo que no entiende vuelve igual. */
export function textoDesdeFecha(fecha: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})$/.exec(fecha)
  return m === null ? fecha : `${m[3]}/${m[2]}/${m[1]}`
}

/** Los meses «AAAA-MM» de la ventana del tope, del más nuevo al más viejo (sin futuros: el backend no los admite). */
export function mesesDeVentana(desde: string, hasta: string): string[] {
  const n = (m: string): number => Number(m.slice(0, 4)) * 12 + Number(m.slice(5, 7)) - 1
  const salida: string[] = []
  for (let i = n(hasta); i >= n(desde) && salida.length < 24; i--) salida.push(`${Math.floor(i / 12)}-${String((i % 12) + 1).padStart(2, '0')}`)
  return salida
}

/** «diciembre 2026». */
export function nombreMes(mes: string): string {
  return new Intl.DateTimeFormat('es-AR', { month: 'long', year: 'numeric', timeZone: 'UTC' }).format(new Date(`${mes}-15T12:00:00Z`)).replace(' de ', ' ')
}

/** Lo escrito en «Facturado afuera» → centavos, con las reglas de todo importe: el punto son miles (F-025). */
export function montoExternoCentavos(texto: string): number | null {
  return parsearCentavos(sinComaFinal(entradaDesdeTexto(texto)))
}
