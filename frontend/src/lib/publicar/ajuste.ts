// Achica la letra hasta que el texto entre en 2 líneas (diseno.md decisión 7). `medir` se inyecta: en la
// pantalla es el canvas; en Vitest, uno falso. Al tamaño mínimo, lo que sobra se corta con «…».
/** `peso` (por defecto 800) es el de la letra con que se pinta el texto. */
export type Medir = (texto: string, tam: number, peso?: number) => number

export interface TextoAjustado {
  tam: number
  lineas: string[]
}

/** Recorta por caracteres hasta que `texto…` entre en `ancho`. */
export function cortarConPuntos(texto: string, ancho: number, tam: number, medir: Medir): string {
  let t = texto.trimEnd()
  while (t.length > 0 && medir(`${t}…`, tam) > ancho) t = t.slice(0, -1).trimEnd()
  return `${t}…`
}

/** Reparte las palabras en hasta `maxLineas` líneas; devuelve null si algo no entra a este tamaño. */
function repartir(palabras: string[], ancho: number, tam: number, medir: Medir, maxLineas: number): string[] | null {
  const lineas: string[] = []
  let actual = ''
  for (const p of palabras) {
    const prueba = actual === '' ? p : `${actual} ${p}`
    if (medir(prueba, tam) <= ancho) {
      actual = prueba
      continue
    }
    if (actual === '') return null // una palabra sola ya no entra
    lineas.push(actual)
    if (lineas.length === maxLineas) return null
    if (medir(p, tam) > ancho) return null
    actual = p
  }
  if (actual !== '') lineas.push(actual)
  return lineas.length <= maxLineas ? lineas : null
}

export function ajustarTexto(texto: string, anchoMax: number, tamMax: number, tamMin: number, medir: Medir, maxLineas = 2): TextoAjustado {
  const palabras = texto.split(/\s+/).filter((p) => p !== '')
  for (let tam = tamMax; tam >= tamMin; tam--) {
    const lineas = repartir(palabras, anchoMax, tam, medir, maxLineas)
    if (lineas) return { tam, lineas }
  }
  // Al mínimo y sin lugar: primera línea completa tanto como entre; la segunda lleva el resto con «…».
  const tam = tamMin
  const lineas: string[] = []
  let i = 0
  for (let n = 0; n < maxLineas && i < palabras.length; n++) {
    let actual = ''
    while (i < palabras.length) {
      const prueba = actual === '' ? palabras[i] : `${actual} ${palabras[i]}`
      if (medir(prueba, tam) > anchoMax) break
      actual = prueba
      i++
    }
    if (actual === '') {
      // palabra más ancha que la línea: se corta ella misma
      lineas.push(cortarConPuntos(palabras.slice(i).join(' '), anchoMax, tam, medir))
      return { tam, lineas }
    }
    lineas.push(actual)
  }
  if (i < palabras.length) {
    const ultimo = lineas.length - 1
    lineas[ultimo] = cortarConPuntos(`${lineas[ultimo]} ${palabras.slice(i).join(' ')}`, anchoMax, tam, medir)
  }
  return { tam, lineas }
}
