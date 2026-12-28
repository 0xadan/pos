// Resumen de la cabecera del ticket: «N artículos · 0,250 kg» (T-DIS-02, tanda 2). Solo presentación:
// N son las filas del ticket y los kilos suman las filas pesables (milésimas enteras, sin decimales).
import type { ItemTicket } from './ticket'

export function resumenArticulos(items: readonly ItemTicket[]): { articulos: number; kgMilesimas: number | null } {
  const pesables = items.filter((i) => i.tipo === 'PESABLE')
  return {
    articulos: items.length,
    kgMilesimas: pesables.length === 0 ? null : pesables.reduce((s, i) => s + i.cantidadMilesimas, 0),
  }
}
