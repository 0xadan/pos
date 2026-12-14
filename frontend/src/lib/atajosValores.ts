// Atajos de valores y entrada de gramos de los modales de la venta en curso (T-DIS-04, carril A; lienzo
// Pesable y Genérico). Puro, sin DOM y sin float: importes en centavos enteros y pesos en gramos enteros.
// Los valores son constantes del frontend (relevamiento §1.6 y §2.5): no necesitan API.
import { centavosAEntrada, formatearKg, MAX_GRAMOS_PESABLE } from './dinero'
import type { TeclaNumerica } from './tecladoNumerico'

export interface AtajoPeso {
  rotulo: string
  gramos: number
}
export interface AtajoImporte {
  rotulo: string
  centavos: number
}

/** Pesable «Por peso»: 100 g, 250 g, 500 g y 1 kg. */
export const ATAJOS_PESO: readonly AtajoPeso[] = [
  { rotulo: '100 g', gramos: 100 },
  { rotulo: '250 g', gramos: 250 },
  { rotulo: '500 g', gramos: 500 },
  { rotulo: '1 kg', gramos: 1000 },
]

/** Genérico (y Pesable «Por importe»): $500, $1.000 y $2.000. */
export const ATAJOS_IMPORTE: readonly AtajoImporte[] = [
  { rotulo: '$500', centavos: 50_000 },
  { rotulo: '$1.000', centavos: 100_000 },
  { rotulo: '$2.000', centavos: 200_000 },
]

/** Entrada en pesos (la de lib/montoEntrada) de un atajo de importe: 50_000 → "500". */
export function entradaDeAtajoImporte(a: AtajoImporte): string {
  return centavosAEntrada(a.centavos)
}

/** Dígitos de gramos que entran (el tope es MAX_GRAMOS_PESABLE = 1.000.000 g). */
export const MAX_DIGITOS_GRAMOS = String(MAX_GRAMOS_PESABLE).length

/** Texto tecleado o pegado → entrada de gramos: solo dígitos, sin ceros a la izquierda, con tope de largo. */
export function entradaGramosDesdeTexto(texto: string): string {
  let digitos = ''
  for (const c of texto) if (c >= '0' && c <= '9') digitos += c
  return digitos.replace(/^0+(?=\d)/, '').slice(0, MAX_DIGITOS_GRAMOS)
}

/** Entrada de gramos → texto visible con puntos de miles: "1250" → "1.250"; '' → ''. */
export function formatearGramosEntrada(entrada: string): string {
  const e = entradaGramosDesdeTexto(entrada)
  return e.replace(/\B(?=(\d{3})+(?!\d))/g, '.')
}

/** Peso de pantalla para el recuadro «Por importe»: menos de 1 kg en gramos («250 g»), si no en kilos («1,250 kg»). */
export function formatearGramos(gramos: number): string {
  if (!Number.isSafeInteger(gramos) || gramos < 0) throw new RangeError(`gramos no válidos: ${gramos}`)
  return gramos < 1000 ? `${gramos} g` : formatearKg(gramos)
}

/** Tecla del teclado en pantalla sobre la entrada de gramos (⌫ borra el último dígito). */
export function aplicarTeclaGramos(entrada: string, tecla: TeclaNumerica): string {
  if (tecla === '⌫') return entradaGramosDesdeTexto(entrada.slice(0, -1))
  return entradaGramosDesdeTexto(entrada + tecla)
}
