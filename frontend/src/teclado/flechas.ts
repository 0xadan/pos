// Flechas en filas de opciones (RN-15). `flechaOcupada` dice si la flecha es del elemento con foco; si no lo es, queda
// para elegir en una fila (el medio de pago, un rubro, un modo). Las filas con foco la mueven con `moverEnFila`; las
// que no lo toman porque el cursor sigue en un campo, con `elegirConFlecha` desde la ventana.

const ELIGEN_SOLOS = 'select, input[type="radio"], input[type="range"], [role="radio"], [role="tab"], [role="option"]'
/** Campos cuyas flechas no mueven nada: se tratan como un botón. */
const SIN_CURSOR: ReadonlySet<string> = new Set(['checkbox', 'button', 'submit', 'reset', 'file'])
const DE_TEXTO: ReadonlySet<string> = new Set(['', 'text', 'search', 'tel', 'url', 'password', 'email', 'number', 'textarea'])
const ELEGIDA = '[aria-checked="true"], [aria-selected="true"], [aria-pressed="true"]'

/** La flecha es del elemento con foco: mueve el cursor de un texto, o la usa el control o el grupo. */
export function flechaOcupada(ev: KeyboardEvent): boolean {
  if (ev.defaultPrevented || ev.shiftKey) return true
  const el = ev.target as (Element & { type?: string; value?: string; selectionStart?: number | null; selectionEnd?: number | null }) | null
  if (el === null || typeof el.matches !== 'function') return false
  if (el.matches(ELIGEN_SOLOS)) return true
  const horizontal = ev.key === 'ArrowLeft' || ev.key === 'ArrowRight'
  if (!el.matches('input, textarea')) return false
  const tipo = el.type ?? ''
  if (SIN_CURSOR.has(tipo)) return false
  if (!DE_TEXTO.has(tipo)) return true
  const valor = el.value ?? ''
  if (!horizontal || valor === '') return false
  const inicio = el.selectionStart ?? null
  // Todo seleccionado es un campo sin tocar (así abren los importes): la flecha ya elige.
  if (inicio === 0 && el.selectionEnd === valor.length) return false
  if (inicio === null || inicio !== el.selectionEnd) return true
  return inicio !== (ev.key === 'ArrowLeft' ? 0 : valor.length)
}

/** El vecino, dando la vuelta; sin ninguna elegida (-1), la primera al ir a la derecha y la última al volver. */
export function indiceVecino(actual: number, paso: -1 | 1, total: number): number {
  if (actual < 0) return paso > 0 ? 0 : total - 1
  return (actual + paso + total) % total
}

/** Fila con foco: las cuatro flechas pasan a la opción vecina, la enfocan y la eligen. */
export function moverEnFila(ev: KeyboardEvent & { currentTarget: Element }, selector = 'button'): void {
  const paso = ev.key === 'ArrowRight' || ev.key === 'ArrowDown' ? 1 : ev.key === 'ArrowLeft' || ev.key === 'ArrowUp' ? -1 : 0
  if (paso === 0 || ev.altKey || ev.ctrlKey || ev.metaKey) return
  const opciones = [...ev.currentTarget.querySelectorAll<HTMLElement>(selector)].filter((o) => !o.matches(':disabled'))
  const i = opciones.indexOf(document.activeElement as HTMLElement)
  if (i < 0) return
  ev.preventDefault()
  const destino = opciones[indiceVecino(i, paso, opciones.length)]
  // Con una sola opción no se vuelve a tocar: en un filtro, el segundo toque lo saca.
  if (destino === opciones[i]) return
  destino.focus()
  destino.click()
}

/**
 * Fila sin foco (el cursor sigue en un campo): ← → eligen la vecina cuando la flecha está libre. Va en
 * `<svelte:window onkeydown>`; con otra ventana encima (PIN) no hace nada.
 */
export function elegirConFlecha(ev: KeyboardEvent, fila: Element | null | undefined): void {
  const paso = ev.key === 'ArrowRight' ? 1 : ev.key === 'ArrowLeft' ? -1 : 0
  if (paso === 0 || ev.altKey || ev.ctrlKey || ev.metaKey || !fila?.isConnected || flechaOcupada(ev)) return
  const ventana = fila.closest('[role="dialog"]')
  if (ventana !== null && ev.target !== document.body && !ventana.contains(ev.target as Node)) return
  const opciones = [...fila.querySelectorAll<HTMLButtonElement>('button:not(:disabled)')]
  if (opciones.length === 0) return
  const destino = opciones[indiceVecino(opciones.findIndex((o) => o.matches(ELEGIDA)), paso, opciones.length)]
  ev.preventDefault()
  destino.click()
}
