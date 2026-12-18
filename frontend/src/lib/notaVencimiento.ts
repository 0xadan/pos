// Nota de vencimiento de un producto (RF-36): hasta 120 letras, texto libre. El campo no usa `maxlength`: se deja
// escribir y se avisa, para que el 400 del backend y el contador digan lo mismo. El backend valida igual.
export const LIMITE_NOTA = 120
export const MENSAJE_NOTA_LARGA = 'La nota de vencimiento puede tener hasta 120 letras.'

/** Letras (no bytes): acentos y emoji cuentan una. */
export function contarLetras(texto: string): number {
  return Array.from(texto).length
}

export function contadorNota(texto: string): string {
  return `${contarLetras(texto)} / ${LIMITE_NOTA}`
}

/** Mensaje de error del cliente, o null si se puede guardar. */
export function errorNota(texto: string): string | null {
  return contarLetras(texto.trim()) > LIMITE_NOTA ? MENSAJE_NOTA_LARGA : null
}

/** Lo que se manda: recortada, y vacía = null (borrar). */
export function normalizarNota(texto: string): string | null {
  const t = texto.trim()
  return t === '' ? null : t
}

export function hayCambioNota(texto: string, guardada: string | null): boolean {
  return normalizarNota(texto) !== guardada
}
