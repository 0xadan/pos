// La tecla «.» en un campo de importe o de porcentaje (auditoría 2026-12-25, I1 e I3): la del teclado numérico escribe
// la coma decimal donde está el cursor o en lugar de lo elegido. La del teclado principal separa miles, salvo en un
// porcentaje, que no tiene miles. Después avisa con un 'input', así el campo se actualiza por el camino de siempre.
import { esDeRafaga } from '../teclado/lectorDom'
import { comaEnCursor, esPuntoNumerico } from './montoEntrada'

export function escribirComaNumerica(ev: KeyboardEvent, porcentaje = false): void {
  const esPunto = esPuntoNumerico(ev) || (porcentaje && ev.key === '.' && !ev.ctrlKey && !ev.altKey && !ev.metaKey)
  if (!esPunto || esDeRafaga(ev)) return
  ev.preventDefault()
  const c = ev.currentTarget as HTMLInputElement
  const r = comaEnCursor(c.value, c.selectionStart ?? c.value.length, c.selectionEnd ?? c.value.length)
  if (r === null) return
  c.value = r.texto
  // Con inputType: la guarda del lector (lib/rafaga) no lo toma por la vuelta atrás de una lectura.
  c.dispatchEvent(new InputEvent('input', { bubbles: true, inputType: 'insertText', data: ',' }))
  const cursor = c.value.indexOf(',') + 1 // el campo pudo reacomodar los miles
  if (cursor > 0) c.setSelectionRange(cursor, cursor)
}
