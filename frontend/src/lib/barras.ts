// Barras del Informe de ventas (T-DIS-04 carril C; relevamiento §13.5). Sin style= (CSP): el ancho es una de
// PASOS_BARRA + 1 clases fijas. El paso es la parte del total, de a 5 %, con aritmética entera (redondeo a la
// mitad hacia arriba; es solo dibujo, no dinero). Puro.
export const PASOS_BARRA = 20

/** Paso de 0 a PASOS_BARRA de `monto` sobre `total` (centavos enteros). Negativos y total ≤ 0 → 0. */
export function pasoBarra(monto: number, total: number): number {
  if (!Number.isSafeInteger(monto) || !Number.isSafeInteger(total)) throw new RangeError('centavos no enteros')
  if (monto <= 0 || total <= 0) return 0
  if (monto >= total) return PASOS_BARRA
  // monto * 2 * PASOS_BARRA cabe en un entero seguro para importes de hasta 10^10 centavos.
  return Math.floor((monto * 2 * PASOS_BARRA + total) / (2 * total))
}

/** Escala fija del ancho de las barras (0 a PASOS_BARRA, de a 5 %): clases literales para que Tailwind las vea. */
export const ANCHOS_BARRA: readonly string[] = [
  'w-0', 'w-[5%]', 'w-[10%]', 'w-[15%]', 'w-[20%]', 'w-[25%]', 'w-[30%]', 'w-[35%]', 'w-[40%]', 'w-[45%]', 'w-[50%]',
  'w-[55%]', 'w-[60%]', 'w-[65%]', 'w-[70%]', 'w-[75%]', 'w-[80%]', 'w-[85%]', 'w-[90%]', 'w-[95%]', 'w-full',
]

/** Escala fija del alto de las barras verticales (0 a PASOS_BARRA, de a 5 %), también literal para Tailwind. */
export const ALTOS_BARRA: readonly string[] = [
  'h-0', 'h-[5%]', 'h-[10%]', 'h-[15%]', 'h-[20%]', 'h-[25%]', 'h-[30%]', 'h-[35%]', 'h-[40%]', 'h-[45%]', 'h-[50%]',
  'h-[55%]', 'h-[60%]', 'h-[65%]', 'h-[70%]', 'h-[75%]', 'h-[80%]', 'h-[85%]', 'h-[90%]', 'h-[95%]', 'h-full',
]
