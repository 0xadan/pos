// Qué teclas se cancelan (preventDefault) para que el navegador no actúe
// (RNF-16; sección 5, último párrafo: se bloquean F5, Ctrl+R, F12 y los
// atajos propios del navegador). Bloquear no corta la propagación: la tecla
// igual llega a la página (F5 sigue siendo billete en el cobro). Las acciones
// de caja son de T-PC1-11. Pura, sin DOM. T-PC1-08 (b).
//
// Criterio:
//   - F1…F12 (con o sin modificadores), teclas multimedia del navegador
//     (Browser*) y la tecla de menú contextual: bloquear.
//   - Alt (sola o con cualquier tecla) y Meta: bloquear (menús, Alt+←/→).
//   - Ctrl: bloquear salvo lo que usan los campos de texto de la Búsqueda
//     (Ctrl+C/V/X/A/Z/Y, Ctrl+←/→/Inicio/Fin/Retroceso/Supr) y Ctrl solo.
//   - Ctrl+Shift: bloquear todo salvo flechas, Inicio, Fin (selección en
//     la Búsqueda) y Ctrl+Shift+V (pegar sin formato). Así caen Ctrl+Shift+
//     I/J/C (herramientas), Supr (borrar datos de navegación: se llevaría la
//     cookie de la sesión), Retroceso, A, T, N, Q, W, Tab… (revisión ronda 1,
//     ítem 2).
//   - El resto (letras, dígitos, Enter, Esc, Espacio, Tab, flechas…): dejar.

import type { EventoTecla } from './teclasVerificar'

export type Decision = 'bloquear' | 'dejar'
export type TeclaEvento = EventoTecla

const CTRL_PERMITIDAS = new Set(['c', 'v', 'x', 'a', 'z', 'y', 'control', 'shift', 'arrowleft', 'arrowright', 'home', 'end', 'backspace', 'delete'])
const CTRL_SHIFT_PERMITIDAS = new Set(['v', 'control', 'shift', 'arrowleft', 'arrowright', 'arrowup', 'arrowdown', 'home', 'end'])

export function decidir(t: TeclaEvento): Decision {
  const key = t.key
  const k = key.toLowerCase()
  if (/^F\d{1,2}$/.test(key)) return 'bloquear'
  if (key.startsWith('Browser') || key === 'ContextMenu') return 'bloquear'
  if (t.altKey || key === 'Alt') return 'bloquear'
  if (t.metaKey) return 'bloquear'
  if (t.ctrlKey) {
    if (t.shiftKey) return CTRL_SHIFT_PERMITIDAS.has(k) ? 'dejar' : 'bloquear'
    return CTRL_PERMITIDAS.has(k) ? 'dejar' : 'bloquear'
  }
  return 'dejar'
}
