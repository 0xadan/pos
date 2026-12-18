// Foco de la caja sin depender del cursor (T-DIS-15; RN-15). Lógica pura, sin DOM: qué hace falta cuando el foco
// quedó fuera de un campo (en el `body` o en un elemento que no escribe) y cómo se decide si una tecla tiene que
// ir al campo de la caja. El cableado con el DOM está en focoCajaDom.ts.
//
// La tecla no se reenvía: se mueve el foco al campo ANTES de que el navegador entregue el carácter (oyente de
// captura que corre antes del detector del lector), así el mismo evento escribe una sola vez, donde corresponde.

/** Lo mínimo que se mira de un elemento (un HTMLElement lo cumple; las pruebas usan objetos simples). */
export interface ElementoMirado {
  tagName: string
  isContentEditable?: boolean
  type?: string
  getAttribute(nombre: string): string | null
}

export type ClaseFoco =
  /** Sin foco útil: `body`, `html` o nada. */
  | 'libre'
  /** Campo donde se escribe (texto, número, lista, área o editable). */
  | 'campo'
  /** Botón, enlace u otro control que no escribe. */
  | 'control'
  /** Elemento sin función propia (un contenedor con `tabindex`). */
  | 'inerte'

const TIPOS_SIN_TEXTO = new Set(['button', 'checkbox', 'radio', 'submit', 'reset', 'range', 'color', 'file', 'image'])
const ROLES_CONTROL = new Set(['button', 'link', 'menuitem', 'option', 'tab', 'switch', 'checkbox', 'radio', 'slider'])

export function clasificarFoco(el: ElementoMirado | null): ClaseFoco {
  if (el === null) return 'libre'
  const tag = el.tagName.toUpperCase()
  if (tag === 'BODY' || tag === 'HTML') return 'libre'
  if (el.isContentEditable === true || tag === 'TEXTAREA' || tag === 'SELECT') return 'campo'
  if (tag === 'INPUT') return TIPOS_SIN_TEXTO.has((el.type ?? 'text').toLowerCase()) ? 'control' : 'campo'
  if (tag === 'BUTTON' || tag === 'A' || tag === 'SUMMARY') return 'control'
  const rol = el.getAttribute('role')
  if (rol !== null && ROLES_CONTROL.has(rol)) return 'control'
  return 'inerte'
}

/** ¿El foco quedó donde no sirve (hay que devolverlo al campo de la caja)? Un control con foco se respeta. */
export function debeRecuperarFoco(el: ElementoMirado | null): boolean {
  const c = clasificarFoco(el)
  return c === 'libre' || c === 'inerte'
}

export interface TeclaMirada {
  key: string
  ctrlKey: boolean
  altKey: boolean
  metaKey: boolean
  isComposing?: boolean
}

/**
 * ¿Esta tecla tiene que llevar el foco al campo de la caja antes de actuar? Las imprimibles (dígitos, `*`, `,`, `.`,
 * letras) con el foco fuera de un campo; Enter solo si no hay ningún control con foco (en un botón activa el botón).
 * Con Ctrl, Alt o Meta (atajos) y las teclas de función no: siguen como hoy. La barra espaciadora tampoco (activa
 * el control que tenga el foco).
 */
export function teclaParaCampo(ev: TeclaMirada, foco: ElementoMirado | null): boolean {
  if (ev.ctrlKey || ev.altKey || ev.metaKey || ev.isComposing === true) return false
  const c = clasificarFoco(foco)
  if (c === 'campo') return false
  if (ev.key === 'Enter') return c === 'libre' || c === 'inerte'
  return ev.key.length === 1 && ev.key !== ' '
}
