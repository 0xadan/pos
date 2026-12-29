// Presentación de la lista de clientes del modal «Cliente de la venta» (T-DIS-04, carril A; lienzo Cliente).
// Puro, sin DOM: iniciales del avatar, orden con deudores primero (decisión 9 del Dueño), renglón del límite
// de fiado e insignia de estado. Importes en centavos enteros, con el formato de lib/dinero.
import { formatearPantalla } from './dinero'

/** Iniciales del avatar: primera letra de las dos primeras palabras («Gómez Hnos.» → «GH», «Ana» → «A»). */
export function iniciales(nombre: string): string {
  const palabras = nombre
    .trim()
    .split(/\s+/)
    .map((p) => p.replace(/^[^\p{L}\p{N}]+/u, ''))
    .filter((p) => p !== '')
  return palabras
    .slice(0, 2)
    .map((p) => [...p][0].toLocaleUpperCase('es-AR'))
    .join('')
}

/** Lo mínimo para ordenar y dibujar una fila. */
export interface ClienteFila {
  nombre: string
  saldoCentavos: number
  limiteCentavos: number
  estadoDeuda: 'sin_deuda' | 'dentro_limite' | 'limite_superado'
}

/**
 * Deudores primero (saldo > 0), sin cambiar el orden en que vino cada grupo (el backend ordena por nombre).
 * Devuelve una copia.
 */
export function ordenarDeudoresPrimero<T extends ClienteFila>(clientes: readonly T[]): T[] {
  return [...clientes.filter((c) => c.saldoCentavos > 0), ...clientes.filter((c) => !(c.saldoCentavos > 0))]
}

/**
 * El nombre que coincide entero con lo buscado va primero, sin mirar mayúsculas, acentos ni espacios de más (la ñ sí
 * cuenta): Enter elige la primera fila. El resto conserva su orden. Devuelve una copia.
 */
export function exactoPrimero<T extends { nombre: string }>(clientes: readonly T[], buscado: string): T[] {
  const limpio = (t: string): string => t.trim().replace(/\s+/g, ' ')
  const q = limpio(buscado)
  const exacto = (c: T): boolean => q !== '' && limpio(c.nombre).localeCompare(q, 'es', { sensitivity: 'base' }) === 0
  return [...clientes.filter(exacto), ...clientes.filter((c) => !exacto(c))]
}

export type TonoInsignia = 'deuda' | 'superado' | 'al_dia'

/** Insignia de la derecha: «Debe $12.500» (ámbar), «Debe $X · pasó el límite» o «✓ Al día» (texto, no solo color). */
export function insigniaCliente(c: ClienteFila): { texto: string; tono: TonoInsignia } {
  if (c.saldoCentavos <= 0) return { texto: '✓ Al día', tono: 'al_dia' }
  const debe = `Debe ${formatearPantalla(c.saldoCentavos)}`
  if (c.estadoDeuda === 'limite_superado') return { texto: `${debe} · pasó el límite`, tono: 'superado' }
  return { texto: debe, tono: 'deuda' }
}

/** Por nombre sin que el acento mande al final (auditoría U-077): el backend ordena por bytes. Devuelve una copia. */
export function ordenarPorNombre<T extends ClienteFila>(clientes: readonly T[]): T[] {
  return [...clientes].sort((a, b) => a.nombre.localeCompare(b.nombre, 'es'))
}
