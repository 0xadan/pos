// Vista del Informe de ventas (lienzo 64be, GestInformesVentas): gráfico de barras por día con el mejor día resaltado,
// comparación con la semana pasada y rótulos cortos. Todo con aritmética entera (es solo presentación: los importes
// los calcula el backend). Puro, sin DOM.
import { pasoBarra } from './barras'
import { restarDias } from './periodo'

const DIAS_CORTOS = ['Dom', 'Lun', 'Mar', 'Mié', 'Jue', 'Vie', 'Sáb']
const DIAS_LARGOS = ['domingo', 'lunes', 'martes', 'miércoles', 'jueves', 'viernes', 'sábado']

function diaDeSemana(fecha: string): number {
  const [a, m, d] = fecha.split('-').map(Number)
  return new Date(Date.UTC(a, m - 1, d)).getUTCDay()
}

/** El mismo período, siete días antes. */
export function periodoSemanaAnterior(p: { desde: string; hasta: string }): { desde: string; hasta: string } {
  return { desde: restarDias(p.desde, 7), hasta: restarDias(p.hasta, 7) }
}

/** Variación en % entero (mitad lejos de cero) de `actual` contra `anterior`; null si no hay con qué comparar. */
export function variacionPorcentual(actualCentavos: number, anteriorCentavos: number): number | null {
  if (!Number.isSafeInteger(actualCentavos) || !Number.isSafeInteger(anteriorCentavos) || anteriorCentavos <= 0) return null
  const dif = actualCentavos - anteriorCentavos
  const signo = dif < 0 ? -1 : 1
  return signo * Math.floor((Math.abs(dif) * 200 + anteriorCentavos) / (2 * anteriorCentavos))
}

/** «▲ 6 % contra la semana pasada»; con cero, «= igual que…»; con un solo día, «contra el sábado pasado». Sin base, null. */
export function textoComparacion(pct: number | null, p: { desde: string; hasta: string }): string | null {
  if (pct === null) return null
  const contra = p.desde === p.hasta ? `el ${DIAS_LARGOS[diaDeSemana(p.desde)]} pasado` : 'la semana pasada'
  if (pct === 0) return `= Igual que ${contra}`
  return `${pct > 0 ? '▲' : '▼'} ${Math.abs(pct)} % contra ${contra}`
}

const MESES = ['enero', 'febrero', 'marzo', 'abril', 'mayo', 'junio', 'julio', 'agosto', 'septiembre', 'octubre', 'noviembre', 'diciembre']

/**
 * Con qué se compara un período: un mes en curso (del 1 a hoy) contra el mismo tramo del mes anterior; lo demás, contra
 * los mismos días corridos justo antes (una semana o menos: la semana anterior).
 */
export function periodoAnterior(p: { desde: string; hasta: string }): { desde: string; hasta: string; nombre: string } {
  const [a, m] = p.desde.split('-').map(Number)
  if (p.desde.endsWith('-01') && p.desde.slice(0, 7) === p.hasta.slice(0, 7)) {
    const mesPrevio = m === 1 ? 12 : m - 1
    const anio = m === 1 ? a - 1 : a
    const ultimo = new Date(Date.UTC(anio, mesPrevio, 0)).getUTCDate()
    const dia = Math.min(Number(p.hasta.slice(8, 10)), ultimo)
    const ym = `${anio}-${String(mesPrevio).padStart(2, '0')}`
    return { desde: `${ym}-01`, hasta: `${ym}-${String(dia).padStart(2, '0')}`, nombre: MESES[mesPrevio - 1] }
  }
  const dias = Math.round((Date.parse(p.hasta) - Date.parse(p.desde)) / 86_400_000) + 1
  const salto = dias <= 7 ? 7 : dias
  const desde = restarDias(p.desde, salto)
  const nombre = p.desde === p.hasta ? `el ${DIAS_LARGOS[diaDeSemana(p.desde)]} pasado` : dias <= 7 ? 'la semana pasada' : 'el período anterior'
  return { desde, hasta: restarDias(p.hasta, salto), nombre }
}

/** «diciembre» de un período de un solo mes; null si cruza meses. */
export function nombreMes(p: { desde: string; hasta: string }): string | null {
  return p.desde.slice(0, 7) === p.hasta.slice(0, 7) ? MESES[Number(p.desde.slice(5, 7)) - 1] : null
}

/** «+8,4 %» con un decimal (mitad lejos de cero); null si no hay con qué comparar. */
export function variacionConDecimal(actualCentavos: number, anteriorCentavos: number): { texto: string; sube: boolean } | null {
  if (!Number.isSafeInteger(actualCentavos) || !Number.isSafeInteger(anteriorCentavos) || anteriorCentavos <= 0) return null
  const dif = actualCentavos - anteriorCentavos
  const decimas = Math.floor((Math.abs(dif) * 2000 + anteriorCentavos) / (2 * anteriorCentavos))
  const signo = decimas === 0 ? '' : dif < 0 ? '−' : '+'
  return { texto: `${signo}${Math.floor(decimas / 10)},${decimas % 10} %`, sube: dif >= 0 }
}

/** Monto abreviado de una barra: «$341 mil», «$1,2 M»; debajo de mil pesos, el importe tal cual. */
export function montoAbreviado(centavos: number): string {
  const pesos = Math.round(Math.max(centavos, 0) / 100)
  if (pesos < 1000) return `$${pesos}`
  if (pesos < 1_000_000) return `$${Math.round(pesos / 1000)} mil`
  const decimas = Math.round(pesos / 100_000)
  const entero = Math.floor(decimas / 10)
  const dec = decimas % 10
  return `$${entero}${dec === 0 ? '' : `,${dec}`} M`
}

export interface BarraDia {
  fecha: string
  /** «Lun 14» (con más de siete días, solo «14»). */
  rotulo: string
  monto: string
  /** Paso de 0 a 20 para la clase de alto. */
  paso: number
  mejor: boolean
}

/** Las barras de «Ventas por día»; el mejor día (el de más ventas, el primero si empatan) va resaltado. */
export function barrasPorDia(dias: ReadonlyArray<{ fecha: string; ventasCentavos: number }>): BarraDia[] {
  const max = dias.reduce((m, d) => Math.max(m, d.ventasCentavos), 0)
  const corto = dias.length > 7
  const mejor = max > 0 ? dias.findIndex((d) => d.ventasCentavos === max) : -1
  return dias.map((d, i) => {
    const n = Number(d.fecha.slice(8, 10))
    return {
      fecha: d.fecha,
      rotulo: corto ? String(n) : `${DIAS_CORTOS[diaDeSemana(d.fecha)]} ${n}`,
      monto: montoAbreviado(d.ventasCentavos),
      paso: pasoBarra(d.ventasCentavos, max),
      mejor: i === mejor,
    }
  })
}

/** «El viernes 18 fue el mejor día.» para el lector de pantalla. */
export function descripcionGrafico(dias: ReadonlyArray<{ fecha: string; ventasCentavos: number }>): string {
  const max = dias.reduce((m, d) => Math.max(m, d.ventasCentavos), 0)
  const mejor = max > 0 ? dias.find((d) => d.ventasCentavos === max) : undefined
  if (mejor === undefined) return 'Ventas por día. No hubo ventas.'
  return `Ventas por día. El ${DIAS_LARGOS[diaDeSemana(mejor.fecha)]} ${Number(mejor.fecha.slice(8, 10))} fue el mejor día.`
}
