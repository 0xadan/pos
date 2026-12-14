// Cobro de cuenta (Alt+W) como el lienzo (T-DIS-05, tanda 6): lo que la pantalla calcula para mostrar. Puro, sin
// DOM ni float: el monto se escribe en pesos como texto («entrada» canónica "12500", "1234,5") y se pasa a centavos
// enteros con parsearCentavos de lib/dinero. El backend sigue siendo la fuente de verdad del cobro.
// Pendiente (anotado en 03-cc.md): unificar entrada/teclado con lib/montoEntrada.ts y lib/tecladoNumerico.ts del
// cobro, que se escribieron en paralelo con la misma regla.
import { centavosAEntrada, formatearPantalla, parsearCentavos } from './dinero'

/** Dígitos de pesos que entran (el tope de un importe es $100.000.000). */
const MAX_DIGITOS_PESOS = 9

/** Texto tecleado o pegado → entrada canónica: los puntos son miles, la coma es el decimal (2 como máximo). */
export function entradaCC(texto: string): string {
  let pesos = ''
  let decimales = ''
  let hayComa = false
  for (const c of texto) {
    if (c === ',') hayComa = true
    else if (c >= '0' && c <= '9') {
      if (!hayComa) pesos += c
      else if (decimales.length < 2) decimales += c
    }
  }
  pesos = pesos.replace(/^0+(?=\d)/, '').slice(0, MAX_DIGITOS_PESOS)
  if (pesos === '' && !hayComa) return ''
  if (pesos === '') pesos = '0'
  return hayComa ? `${pesos},${decimales}` : pesos
}

/** Entrada → texto visible: "12500" → "$12.500"; "1234," → "$1.234,"; '' → ''. */
export function formatearEntradaCC(entrada: string): string {
  const e = entradaCC(entrada)
  if (e === '') return ''
  const i = e.indexOf(',')
  const pesos = i === -1 ? e : e.slice(0, i)
  const resto = i === -1 ? '' : e.slice(i)
  return `$${pesos.replace(/\B(?=(\d{3})+(?!\d))/g, '.')}${resto}`
}

/** Entrada → centavos enteros (la coma final de mientras se escribe no cuenta); '' → null. */
export function centavosDeEntradaCC(entrada: string): number | null {
  const e = entradaCC(entrada)
  if (e === '') return null
  return parsearCentavos(e.endsWith(',') ? e.slice(0, -1) : e)
}

/** Centavos → entrada canónica (para precargar la deuda). */
export function entradaDeCentavosCC(centavos: number): string {
  return centavosAEntrada(centavos)
}

/** Teclas del teclado numérico en el orden del lienzo (3 columnas, de arriba hacia abajo). */
export const TECLAS_CC = ['7', '8', '9', '4', '5', '6', '1', '2', '3', '00', '0', '⌫'] as const
export type TeclaCC = (typeof TECLAS_CC)[number]

/** Entrada nueva después de tocar una tecla (los decimales se escriben con el teclado físico). */
export function aplicarTeclaCC(entrada: string, tecla: TeclaCC): string {
  if (tecla === '⌫') return entradaCC(entrada.slice(0, -1))
  return entradaCC(entrada + tecla)
}

export interface LineaSaldoCC {
  tipo: 'al_dia' | 'debe' | 'supera'
  texto: string
}

/** Línea debajo de los medios: cómo queda la cuenta si paga `montoCentavos`. */
export function lineaSaldoCC(deudaCentavos: number, montoCentavos: number | null): LineaSaldoCC | null {
  if (montoCentavos === null || montoCentavos <= 0) return null
  if (montoCentavos === deudaCentavos) return { tipo: 'al_dia', texto: '✓ Queda al día.' }
  if (montoCentavos < deudaCentavos) {
    return { tipo: 'debe', texto: `Queda debiendo ${formatearPantalla(deudaCentavos - montoCentavos)}.` }
  }
  return { tipo: 'supera', texto: `Supera la deuda de ${formatearPantalla(deudaCentavos)}.` }
}

/** Iniciales de la tarjeta: primera letra de las dos primeras palabras. */
export function inicialesCC(nombre: string): string {
  return nombre
    .split(/\s+/)
    .filter((p) => p !== '')
    .slice(0, 2)
    .map((p) => p[0].toLocaleUpperCase('es-AR'))
    .join('')
}

function normalizar(t: string): string {
  return t.normalize('NFD').replace(/[̀-ͯ]/g, '').toLocaleLowerCase('es-AR')
}

/** Buscador de «Cambiar»: cada palabra tiene que estar en el nombre (sin acentos ni mayúsculas). */
export function filtrarDeudoresCC<T extends { cliente: { nombre: string } }>(lista: T[], texto: string): T[] {
  const partes = normalizar(texto).split(/\s+/).filter((p) => p !== '')
  if (partes.length === 0) return lista
  return lista.filter((d) => {
    const n = normalizar(d.cliente.nombre)
    return partes.every((p) => n.includes(p))
  })
}
