// Rango de fechas invertido (desde después de hasta) en los informes con período: un solo mensaje, un solo
// comportamiento (el de Ganancia): no se pide nada y el error sale junto a los campos de fecha (PildorasPeriodo `error`).
export const MENSAJE_RANGO_INVERTIDO = 'La fecha «Desde» no puede ser posterior a «Hasta».'

/** Ambas fechas (AAAA-MM-DD) escritas y `desde` después de `hasta`. Las fechas ISO se comparan como texto. */
export function rangoInvertido(desde: string, hasta: string): boolean {
  return desde !== '' && hasta !== '' && desde > hasta
}
