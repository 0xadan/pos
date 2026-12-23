// Conteo por billete de la declaración (F2) y del Cierre Z (T-DIS-04 carril C; relevamiento §11; decisión 7 del
// Dueño: las denominaciones del lienzo + $5.000, $200 y $100). RF-20, RN-22: al backend va solo el total
// (`contado_efectivo_centavos`) y, si se contó, el detalle billete por billete (N6). Todo en centavos enteros, sin float.
// Puro, sin DOM ni red.
import { parsearCentavos } from './dinero'
import { entradaDesdeTexto, sinComaFinal } from './montoEntrada'

export interface FilaConteo {
  id: string
  rotulo: string
  /** Valor del billete en centavos; null en «Monedas», que se escribe como importe. */
  denominacionCentavos: number | null
}

export const FILAS_CONTEO: readonly FilaConteo[] = [
  { id: 'b20000', rotulo: '$20.000', denominacionCentavos: 2_000_000 },
  { id: 'b10000', rotulo: '$10.000', denominacionCentavos: 1_000_000 },
  { id: 'b5000', rotulo: '$5.000', denominacionCentavos: 500_000 },
  { id: 'b2000', rotulo: '$2.000', denominacionCentavos: 200_000 },
  { id: 'b1000', rotulo: '$1.000', denominacionCentavos: 100_000 },
  { id: 'b500', rotulo: '$500', denominacionCentavos: 50_000 },
  { id: 'b200', rotulo: '$200', denominacionCentavos: 20_000 },
  { id: 'b100', rotulo: '$100', denominacionCentavos: 10_000 },
  { id: 'monedas', rotulo: 'Monedas', denominacionCentavos: null },
]

/** Texto de cada fila por id (lo que escribió el cajero). */
export type TextosConteo = Record<string, string>

const MAX_DIGITOS_CANTIDAD = 5
const PATRON_CANTIDAD = /^\d+$/

/** Cantidad de billetes: entero de 0 a 99.999; vacío = 0; otra cosa = null. */
export function parsearCantidadBilletes(texto: string): number | null {
  const limpio = texto.trim()
  if (limpio === '') return 0
  if (!PATRON_CANTIDAD.test(limpio)) return null
  const sinCeros = limpio.replace(/^0+(?=\d)/, '')
  if (sinCeros.length > MAX_DIGITOS_CANTIDAD) return null
  return Number(sinCeros)
}

/** Subtotal de la fila en centavos (cantidad × billete, o el importe de Monedas); null si el texto no vale. */
export function subtotalFila(fila: FilaConteo, texto: string): number | null {
  if (fila.denominacionCentavos === null) {
    // Como los demás importes (montoEntrada): el punto es de miles y la coma el decimal («2.50» = $250).
    if (texto.trim() === '') return 0
    const e = entradaDesdeTexto(texto)
    return e === '' ? null : parsearCentavos(sinComaFinal(e))
  }
  const n = parsearCantidadBilletes(texto)
  return n === null ? null : n * fila.denominacionCentavos
}

/** Total contado en centavos y la primera fila que no se entiende (en el orden de la tabla), o null. */
export function totalContado(textos: TextosConteo): { totalCentavos: number; invalida: string | null } {
  let totalCentavos = 0
  let invalida: string | null = null
  for (const f of FILAS_CONTEO) {
    const s = subtotalFila(f, textos[f.id] ?? '')
    if (s === null) invalida ??= f.id
    else totalCentavos += s
  }
  return { totalCentavos, invalida }
}

/** Un renglón del detalle que guarda el backend (N6): un billete o las monedas. */
export type RenglonConteo = { valor_centavos: number; cantidad: number } | { monedas_centavos: number }

/** Las filas con algo, en el orden de la tabla; su suma es `totalContado`. Vacío si no hay nada. */
export function detalleConteo(textos: TextosConteo): RenglonConteo[] {
  const out: RenglonConteo[] = []
  for (const f of FILAS_CONTEO) {
    const s = subtotalFila(f, textos[f.id] ?? '')
    if (s === null || s === 0) continue
    out.push(f.denominacionCentavos === null ? { monedas_centavos: s } : { valor_centavos: f.denominacionCentavos, cantidad: s / f.denominacionCentavos })
  }
  return out
}
