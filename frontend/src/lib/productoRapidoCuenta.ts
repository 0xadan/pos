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

/** Margen sobre el costo final en puntos básicos, al `pasoPb` más cercano (100 = % entero, 10 = un decimal; mitad hacia arriba); null sin costo. */
export function margenPb(precioCentavos: number, costoFinal: number, pasoPb: 100 | 10 = 100): number | null {
  if (costoFinal <= 0) return null
  return Math.floor(((precioCentavos - costoFinal) * (10_000 / pasoPb) + Math.floor(costoFinal / 2)) / costoFinal) * pasoPb
}

/** Margen como se escribe: hasta 4 cifras y un decimal; el punto vale como coma («12.5» → «12,5»). */
export function margenDesdeTexto(texto: string): string {
  const [enteros, ...resto] = texto.replace(/[^0-9.,]/g, '').split(/[.,]/)
  if (resto.length === 0) return enteros.slice(0, 4)
  return `${enteros.slice(0, 4) || '0'},${resto.join('').slice(0, 1)}`
}

/** Precio de venta para un margen en puntos básicos: al peso entero más cercano (mitad hacia arriba), como mínimo $1 y sin que el redondeo baje del costo. */
export function precioDesdeMargen(costoFinal: number, margenPb: number): number {
  const millonesimos = costoFinal * (10_000 + margenPb) // millonésimas de peso
  if (millonesimos <= 0) return 0
  const precio = Math.max(1, Math.floor((millonesimos + 500_000) / 1_000_000)) * 100
  // Piso: solo si el redondeo lo dejó bajo el costo (con margen negativo ya estaba abajo).
  return margenPb >= 0 && precio < costoFinal ? Math.ceil(costoFinal / 100) * 100 : precio
}
