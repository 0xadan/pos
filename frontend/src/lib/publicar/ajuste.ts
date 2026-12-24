// Corte del texto que no entra en la pieza. `medir` se inyecta: en la pantalla es el canvas; en Vitest, uno falso.
/** `peso` (por defecto 800) es el de la letra con que se pinta el texto. */
export type Medir = (texto: string, tam: number, peso?: number) => number

/** Recorta por caracteres hasta que `texto…` entre en `ancho`. */
export function cortarConPuntos(texto: string, ancho: number, tam: number, medir: Medir): string {
  let t = texto.trimEnd()
  while (t.length > 0 && medir(`${t}…`, tam) > ancho) t = t.slice(0, -1).trimEnd()
  return `${t}…`
}
