// Textos del modal «Publicar» (RF-57, RF-73, HU-11). Puros, sin DOM. El texto del mensaje lo arma el backend.
import type { Publicacion } from '../publicacionApi'

const FORMATO_FECHA = new Intl.DateTimeFormat('es-AR', {
  timeZone: 'America/Argentina/Buenos_Aires',
  day: '2-digit',
  month: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

/** «Publicada el 15/12 10:20», en hora argentina. */
export function textoPublicada(iso: string): string {
  const partes = Object.fromEntries(FORMATO_FECHA.formatToParts(new Date(iso)).map((x) => [x.type, x.value]))
  return `Publicada el ${partes.day}/${partes.month} ${partes.hour}:${partes.minute}`
}

export function avisoEstado(p: Publicacion): string | null {
  if (p.estado === 'FINALIZADA') return 'Esta oferta ya terminó.'
  if (p.estado === 'BORRADOR' || !p.vigente) return 'Esta oferta no está vigente.'
  return null
}
