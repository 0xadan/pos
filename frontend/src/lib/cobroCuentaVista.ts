// Cobro de cuenta (Alt+W) como el lienzo (T-DIS-05, tanda 6): lo que la pantalla calcula para mostrar. Puro, sin
// DOM ni float: el monto se escribe en pesos como texto («entrada» canónica "12500", "1234,5") y se pasa a centavos
// enteros con parsearCentavos de lib/dinero. El backend sigue siendo la fuente de verdad del cobro.
// La entrada, su formato y el teclado numérico son los del cobro (lib/montoEntrada.ts, lib/tecladoNumerico.ts).
import type { ImpresionDefault, ImpresionModo } from './clientesApi'
import { resolverImpresion } from './cobro'
import { centavosAEntrada, formatearPantalla, parsearCentavos } from './dinero'
import { entradaDesdeTexto, sinComaFinal } from './montoEntrada'

/** Entrada → centavos enteros (la coma final de mientras se escribe no cuenta); '' → null. */
export function centavosDeEntradaCC(entrada: string): number | null {
  const e = entradaDesdeTexto(entrada)
  if (e === '') return null
  return parsearCentavos(sinComaFinal(e))
}

/** Centavos → entrada canónica (para precargar la deuda). Con saldo a favor no hay deuda: 0. */
export function entradaDeCentavosCC(centavos: number): string {
  return centavosAEntrada(Math.max(0, centavos))
}

export interface LineaSaldoCC {
  tipo: 'al_dia' | 'debe' | 'supera'
  texto: string
}

/** «Vuelto» del cobro de cuenta en efectivo: «—» sin monto, $0 si es exacto, «Falta efectivo» si no alcanza. */
export function vueltoTextoCC(montoCentavos: number | null, recibidoCentavos: number | null): string {
  if (montoCentavos === null || montoCentavos <= 0) return '—'
  if (recibidoCentavos === null) return formatearPantalla(0)
  if (recibidoCentavos < montoCentavos) return 'Falta efectivo'
  return formatearPantalla(recibidoCentavos - montoCentavos)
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

/** Cobrar la cuenta desde la ficha del cliente sin turno abierto (T-DIS-12, propuesta 0058). */
export const MENSAJE_SIN_TURNO_COBRO = 'Abrí el turno para cobrar.'
export const MENSAJE_SIN_TURNO_ANULAR = 'Abrí el turno para anular el cobro.'

/** «Imprimir el comprobante» sigue la configuración del ticket (RF-47); sin haberla leído, no se promete papel. */
export function imprimirCC(f: { impresionModo: ImpresionModo; impresionDefault: ImpresionDefault } | null, elegido: boolean | null): boolean {
  return f === null ? (elegido ?? false) : resolverImpresion(f.impresionModo, f.impresionDefault, elegido)
}
