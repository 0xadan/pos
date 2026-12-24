// Cuentas en pantalla del alta rápida (lienzo CajaProductoNuevo 00f4): costo final con IVA, ganancia y margen,
// y el precio que sale de un margen. Todo con enteros (centavos y puntos básicos); el backend valida el precio igual.

/** IVA que se suma al costo: 0 = «Incluido». */
export type IvaPb = 0 | 2100 | 1050
export const OPCIONES_IVA: readonly { pb: IvaPb; texto: string }[] = [
  { pb: 0, texto: 'Incluido' },
  { pb: 2100, texto: '+ 21 %' },
  { pb: 1050, texto: '+ 10,5 %' },
]

/** Costo más IVA, redondeado al centavo (mitad lejos de cero). */
export function costoFinalCentavos(costoCentavos: number, ivaPb: IvaPb): number {
  return Math.floor((costoCentavos * (10_000 + ivaPb) + 5_000) / 10_000)
}

/** Margen sobre el costo final en % entero (mitad hacia arriba); null sin costo. */
export function margenPorcentaje(precioCentavos: number, costoFinal: number): number | null {
  if (costoFinal <= 0) return null
  return Math.floor(((precioCentavos - costoFinal) * 100 + Math.floor(costoFinal / 2)) / costoFinal)
}

/** Precio de venta para un margen en %: al peso entero más cercano (mitad hacia arriba), como mínimo $1 y sin que el redondeo baje del costo. */
export function precioDesdeMargen(costoFinal: number, margenPct: number): number {
  const centesimos = costoFinal * (100 + margenPct) // diezmilésimas de peso
  if (centesimos <= 0) return 0
  const precio = Math.max(1, Math.floor((centesimos + 5_000) / 10_000)) * 100
  // Piso: solo si el redondeo lo dejó bajo el costo (con margen negativo ya estaba abajo).
  return margenPct >= 0 && precio < costoFinal ? Math.ceil(costoFinal / 100) * 100 : precio
}
