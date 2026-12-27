// Textos del modal «Publicar» (RF-57, RF-73, HU-11). Puros, sin DOM. El texto del mensaje lo arma el backend.
import type { Publicacion } from '../publicacionApi'
import { fechaDMHoraSinCero } from '../fechaAR'

/** «Publicada el 15/12 10:20», en hora argentina. */
export function textoPublicada(iso: string): string {
  return `Publicada el ${fechaDMHoraSinCero(new Date(iso))}`
}

export function avisoEstado(p: Publicacion): string | null {
  if (p.estado === 'FINALIZADA') return 'Esta oferta ya terminó.'
  if (p.estado === 'BORRADOR' || !p.vigente) return 'Esta oferta no está vigente.'
  return null
}
