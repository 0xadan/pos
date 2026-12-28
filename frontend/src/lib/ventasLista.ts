// Consultar ventas como el lienzo (T-DIS-04 carril D; RF-33, RF-47, HU-17). Puro, sin DOM.
// Buscador único «Número o importe»: un texto con $, coma o punto es importe; un entero busca por número Y por
// importe (dos consultas a GET /api/ventas que se unen). Importes en centavos enteros, sin float.
import type { VentaResumen } from './devolucionesApi'
import { MAX_IMPORTE_CENTAVOS, miles } from './dinero'
import { nombreMedio } from './devolucionForm'
import { fechaEnAR, horaAR } from './fechaAR'

export type BusquedaVenta =
  | { tipo: 'vacia' }
  | { tipo: 'invalida' }
  | { tipo: 'buscar'; numero: number | null; totalCentavos: number | null }

function centavosDe(pesos: string, decimales: string): number | null {
  const n = BigInt(pesos) * 100n + BigInt(decimales.padEnd(2, '0'))
  if (n <= 0n || n > BigInt(MAX_IMPORTE_CENTAVOS)) return null
  return Number(n)
}

/** Interpreta el texto del buscador. «1500» → número 1500 o $1.500; «$1.500», «1.500», «1500,50» → importe. */
export function interpretarBusqueda(texto: string): BusquedaVenta {
  const t = texto.trim()
  if (t === '') return { tipo: 'vacia' }
  if (/^[0-9]{1,12}$/.test(t)) {
    const n = Number(t)
    if (n <= 0) return { tipo: 'invalida' }
    return { tipo: 'buscar', numero: n, totalCentavos: centavosDe(t, '') }
  }
  const s = t.replace(/^\$\s*/, '')
  let m = /^([0-9]{1,3}(?:\.[0-9]{3})+|[0-9]+)(?:,([0-9]{1,2}))?$/.exec(s)
  if (m) {
    const c = centavosDe(m[1].replace(/\./g, ''), m[2] ?? '')
    return c === null ? { tipo: 'invalida' } : { tipo: 'buscar', numero: null, totalCentavos: c }
  }
  // «12.5» o «12.50»: punto decimal (sin miles posibles).
  m = /^([0-9]+)\.([0-9]{1,2})$/.exec(s)
  if (m) {
    const c = centavosDe(m[1], m[2])
    return c === null ? { tipo: 'invalida' } : { tipo: 'buscar', numero: null, totalCentavos: c }
  }
  return { tipo: 'invalida' }
}

export const ESPERA_VENTAS_MS = 300

/** El buscador de «Ventas» busca solo al dejar de escribir; vaciarlo vuelve al período en el acto. */
export function crearBusquedaSola(e: { buscar: () => void; invalida: () => void }): { escribir(texto: string): void; dejar(): void } {
  let espera: ReturnType<typeof setTimeout> | null = null
  function dejar(): void {
    if (espera !== null) clearTimeout(espera)
    espera = null
  }
  return {
    dejar,
    escribir(texto) {
      dejar()
      if (texto.trim() === '') return e.buscar()
      espera = setTimeout(() => {
        espera = null
        if (interpretarBusqueda(texto).tipo === 'invalida') e.invalida()
        else e.buscar()
      }, ESPERA_VENTAS_MS)
    },
  }
}

/** Une las dos listas sin repetir, de la más nueva a la más vieja (por id). */
export function unirVentas(a: readonly VentaResumen[], b: readonly VentaResumen[]): VentaResumen[] {
  const porId = new Map<number, VentaResumen>()
  for (const v of [...a, ...b]) if (!porId.has(v.id)) porId.set(v.id, v)
  return [...porId.values()].sort((x, y) => y.id - x.id)
}

/** «0087»: número de ticket con 4 dígitos como mínimo. */
export function numeroVenta(n: number): string {
  return String(n).padStart(4, '0')
}

export type TonoInsignia = 'gris' | 'exito' | 'info' | 'aviso' | 'error'

/** «3 artículos» / «1 artículo» (líneas de la venta). */
export function textoArticulos(n: number): string {
  return n === 1 ? '1 artículo' : `${n} artículos`
}

/** Número de comprobante «00001-00000412». */
export function numeroComprobante(puntoVenta: number, numero: number): string {
  return `${String(puntoVenta).padStart(5, '0')}-${String(numero).padStart(8, '0')}`
}

/** «1.283»: número de venta para pantalla (lienzo «POS desde cero»). */
export function numeroVentaCorto(n: number): string {
  return miles(n)
}

/** «Efectivo + Transferencia»; sin medios, «—». */
export function mediosConMas(medios: readonly string[] | undefined): string {
  return (medios ?? []).map(nombreMedio).join(' + ') || '—'
}

export function horaVenta(fechaHora: string): string {
  return horaAR(new Date(fechaHora))
}

/** «Hoy 10:35» o «21/12 10:35»; `hoy` en AAAA-MM-DD (Buenos Aires). */
export function cuandoVenta(fechaHora: string, hoy: string): string {
  const [, mes, dia] = fechaEnAR(new Date(fechaHora)).split('-')
  return `${fechaEnAR(new Date(fechaHora)) === hoy ? 'Hoy' : `${dia}/${mes}`} ${horaVenta(fechaHora)}`
}
