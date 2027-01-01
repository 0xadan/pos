// Lo que dice el cartel de una oferta por categoría (RF-16, láminas P-Cartel-categoria-*, T-NUE-159): la categoría, el
// porcentaje y «en productos participantes». Nunca un precio.
import { W, envolver } from './dibujo'
import { porcentajeDePB } from '../../../lib/cartelesTextos'
import type { Partes } from '../../../lib/cartelesApi'
import { formatearPantalla } from '../../../lib/dinero'
import { fechaDMA4, textoDiasElegidos } from '../../../lib/fechaAR'

export const MENOS = 'MENOS'
export const EN_PARTICIPANTES = 'en productos participantes'

export interface TextosCategoria {
  categoria: string
  porcentaje: string
  /** «Martes y jueves»; null si vale todos los días. */
  dias: string | null
  hasta: string
}

export function textosCategoria(p: Partes): TextosCategoria {
  const fecha = fechaDMA4(new Date(Date.parse(p.vigencia.hasta) - 1))
  const todos = p.vigencia.dias_semana.length === 0
  return {
    categoria: p.categoria?.nombre ?? p.titulo,
    porcentaje: `${porcentajeDePB(p.descuento_pb ?? 0)} %`,
    dias: todos ? null : textoDiasElegidos(p.vigencia.dias_semana),
    hasta: `${todos ? 'Hasta' : 'hasta'} el ${fecha}`,
  }
}

/** Nombre del dibujo para el lector de pantalla; el de monto no repite el importe. */
export function etiquetaCartel(p: Partes): string {
  return p.tipo === 'MONTO' ? 'Cartel de descuento por monto' : `Cartel ${p.titulo}`
}

/** «llevando $30.000 o más», la línea propia del cartel por monto (láminas P-Cartel-monto-*, T-NUE-160). */
export function textoLlevando(p: Partes): string {
  return `llevando ${formatearPantalla(p.monto_minimo_centavos ?? 0)} o más`
}

/** Un nombre que no entra va en dos renglones parejos: «YERBAS E» / «INFUSIONES». */
export function renglonesNombre(texto: string, tam: number, ancho: number): string[] {
  if (W(texto, tam) <= ancho) return [texto]
  const palabras = texto.split(/\s+/).filter((x) => x)
  let mejor: string[] | null = null
  let largo = Infinity
  for (let i = 1; i < palabras.length; i++) {
    const dos = [palabras.slice(0, i).join(' '), palabras.slice(i).join(' ')]
    const l = Math.max(W(dos[0], tam), W(dos[1], tam))
    if (l < largo) {
      largo = l
      mejor = dos
    }
  }
  return mejor !== null && largo <= ancho * 1.1 ? mejor : envolver(texto, tam, ancho)
}
