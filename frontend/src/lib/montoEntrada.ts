// Monto que se escribe en pesos (T-DIS-05, tanda 4): del texto tecleado o pegado a la «entrada» canónica
// ("20000", "1250,5") y de ahí al texto con formato ("$20.000", "$1.250,5"). Todo sobre texto y enteros:
// nada de float. La entrada canónica es la que entiende `parsearCentavos` de lib/dinero (salvo la coma
// final, que existe solo mientras se escribe). Reglas: los puntos son siempre separadores de miles; la
// coma es el decimal (con 2 como máximo); lo demás se descarta.

/** Dígitos de pesos que entran (el tope de un importe es $100.000.000). */
export const MAX_DIGITOS_PESOS = 9

/** Texto tecleado/pegado → entrada canónica; '' si no hay dígitos ni coma. */
export function entradaDesdeTexto(texto: string): string {
  let pesos = ''
  let decimales = ''
  let hayComa = false
  for (const c of texto) {
    if (c === ',') {
      hayComa = true
    } else if (c >= '0' && c <= '9') {
      if (hayComa) {
        if (decimales.length < 2) decimales += c
      } else {
        pesos += c
      }
    }
  }
  pesos = pesos.replace(/^0+(?=\d)/, '').slice(0, MAX_DIGITOS_PESOS)
  if (pesos === '' && !hayComa && decimales === '') return ''
  if (pesos === '') pesos = '0'
  return hayComa ? `${pesos},${decimales}` : pesos
}

/** Agrupa de a tres con punto: "1234567" → "1.234.567". */
function agrupar(digitos: string): string {
  return digitos.replace(/\B(?=(\d{3})+(?!\d))/g, '.')
}

/** Entrada canónica → texto visible: "20000" → "$20.000"; "1250," → "$1.250,"; '' → ''. */
export function formatearEntrada(entrada: string): string {
  const canonica = entradaDesdeTexto(entrada)
  if (canonica === '') return ''
  const i = canonica.indexOf(',')
  if (i === -1) return `$${agrupar(canonica)}`
  return `$${agrupar(canonica.slice(0, i))}${canonica.slice(i)}`
}

/** La entrada sin la coma que quedó al final (la que entiende `parsearCentavos`). */
export function sinComaFinal(entrada: string): string {
  return entrada.endsWith(',') ? entrada.slice(0, -1) : entrada
}

/** El «.» del teclado numérico (con Bloq Num), que es la coma decimal; el del teclado principal separa miles. */
export function esPuntoNumerico(ev: Pick<KeyboardEvent, 'key' | 'code' | 'ctrlKey' | 'altKey' | 'metaKey'>): boolean {
  return ev.code === 'NumpadDecimal' && ev.key === '.' && !ev.ctrlKey && !ev.altKey && !ev.metaKey
}

/**
 * Texto recién escrito con forma de miles pero con coma («1,250»: el punto del numérico y tres dígitos): devuelve
 * la entrada que quedó («1,25») para avisar que son pocos pesos; si no, null.
 */
export function marcaPuntoDecimal(texto: string): string | null {
  return /^\$?[1-9]\d{0,2},\d{3}/.test(texto) ? entradaDesdeTexto(texto) : null
}

/** Agrega la coma decimal si todavía no hay una (la tecla «.» del teclado numérico). */
export function conComaDecimal(entrada: string): string {
  if (entrada.includes(',')) return entrada
  return `${entrada === '' ? '0' : entrada},`
}

/**
 * La tecla «.» del teclado numérico en un campo con cursor o selección (CampoConUnidad): pone la coma decimal
 * donde está el cursor o en lugar de lo elegido, con «0» adelante si no queda nada antes («,5» no se entiende).
 * Si ya hay una coma fuera de lo elegido, no cambia nada. Devuelve el texto nuevo y el cursor tras la coma.
 */
export function comaEnCursor(texto: string, inicio: number, fin: number): { texto: string; cursor: number } | null {
  const antes = texto.slice(0, inicio)
  const despues = texto.slice(fin)
  if (antes.includes(',') || despues.includes(',')) return null
  const coma = antes === '' ? '0,' : ','
  return { texto: `${antes}${coma}${despues}`, cursor: antes.length + coma.length }
}
