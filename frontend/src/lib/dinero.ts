// Dinero en el cliente (RNF-12): importes como enteros en centavos, sin
// punto flotante. Espejo de shared/dinero de Go con los mismos vectores
// (testdata/dinero/formato.json y parseo.json). T-PC1-09.
//
// El parseo es más estricto que el de Go: rechaza signos, separadores de
// miles y más de 2 decimales, así «20.000» no se toma como $20.

/** Tope de un importe tecleado: $100.000.000 (como dinero.MaxImporteCentavos). */
export const MAX_IMPORTE_CENTAVOS = 10_000_000_000

/** Tope del multiplicador de caja N* (RF-27, Sección 5). */
export const MAX_MULTIPLICADOR = 1000

/** Tope de peso en un pesable: 1.000.000 g = 1.000 kg (RF-63, RN-06). */
export const MAX_GRAMOS_PESABLE = 1_000_000

/** Texto más largo que se intenta entender. */
const MAX_LARGO = 64

/** Dígitos del tope en pesos (100000000): un entero más largo ya se pasa. */
const MAX_DIGITOS_PESOS = 9

const PATRON = /^([0-9]+)(?:[.,]([0-9]{1,2}))?$/
const PATRON_MILESIMAS = /^([0-9]+)(?:[.,]([0-9]{1,3}))?$/
const PATRON_ENTERO = /^[0-9]+$/

const MAX_SEGURO_BIG = BigInt(Number.MAX_SAFE_INTEGER)
const MIN_SEGURO_BIG = BigInt(Number.MIN_SAFE_INTEGER)

function exigirEnteroSeguro(n: number, nombre: string): void {
  if (!Number.isSafeInteger(n)) throw new RangeError(`${nombre} no es un entero seguro: ${n}`)
}

function aEnteroSeguro(b: bigint, nombre: string): number {
  if (b > MAX_SEGURO_BIG || b < MIN_SEGURO_BIG) {
    throw new RangeError(`${nombre} desborda entero seguro`)
  }
  return Number(b)
}

/** División entera con redondeo mitad lejos de cero usando BigInt (den > 0n). */
function dividirRedondeandoBig(num: bigint, den: bigint): bigint {
  if (den <= 0n) throw new RangeError('divisor no positivo')
  let q = num / den
  let r = num % den
  if (r < 0n) r = -r
  if (2n * r >= den) {
    q += num < 0n ? -1n : 1n
  }
  return q
}

/** Agrupa de a tres con punto: 1234567 → "1.234.567". Para enteros (número o sus dígitos). */
export function miles(n: number | string | bigint): string {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, '.')
}

/** El signo menos tipográfico (U+2212) de las pantallas. `formatearPantalla` usa el guion. */
export const MENOS = '−'

/** Algo que se resta: «−$4.500», siempre sin espacio. */
export function formatearRestado(centavos: number): string {
  return `${MENOS}${formatearPantalla(centavos)}`
}

/** `formatearPantalla` con el signo menos tipográfico en los negativos. */
export function formatearConMenos(centavos: number): string {
  return centavos < 0 ? formatearRestado(-centavos) : formatearPantalla(centavos)
}

/** Precio de un pesable: «$12.000 el kilo», igual en todas las pantallas. */
export function precioElKilo(centavos: number): string {
  return `${formatearPantalla(centavos)} el kilo`
}

/** Los tres decimales de un resto de milésimas, sin los ceros de más: 500 → "5", 0 → "". */
export function fraccionSinCeros(resto: number | bigint): string {
  return String(resto).padStart(3, '0').replace(/0+$/, '')
}

/** Como `formatearKg` sin ceros de más: "1,5 kg", "2 kg". */
export function formatearKgCorto(gramosMilesimas: number): string {
  return formatearKg(gramosMilesimas).replace(/,?0+ kg$/, ' kg')
}

/** Puntos básicos → porcentaje exacto sin el «%»: 1000 → "10", 1050 → "10,5", 825 → "8,25". Para pb ≥ 0. */
export function porcentajeSinCeros(pb: number): string {
  const resto = pb % 100
  const enteros = (pb - resto) / 100
  if (resto === 0) return String(enteros)
  return `${enteros},${String(resto).padStart(2, '0').replace(/0$/, '')}`
}

/** Décimas de punto de |pb|, con la mitad hacia arriba: 1235 → 124 (12,4 %). */
export function decimasDePb(pb: number): number {
  const n = Math.abs(pb) + 5
  return (n - (n % 10)) / 10
}

/**
 * Formato de pantalla: "$1.250,50", "$20.000" (sin ",00"), "-$30".
 * Recibe centavos enteros seguros (Number.isSafeInteger).
 */
export function formatearPantalla(centavos: number): string {
  if (!Number.isSafeInteger(centavos)) throw new RangeError(`centavos no enteros: ${centavos}`)
  const signo = centavos < 0 ? '-' : ''
  const abs = Math.abs(centavos)
  const resto = abs % 100
  const pesos = (abs - resto) / 100 // exacto: abs - resto es múltiplo de 100
  const decimales = resto === 0 ? '' : `,${String(resto).padStart(2, '0')}`
  return `${signo}$${miles(pesos)}${decimales}`
}

/** Como `formatearPantalla`, siempre con centavos (como `dinero.FormatearImpreso` de Go): "$8.400,00". */
export function formatearImpreso(centavos: number): string {
  return formatearPantalla(centavos) + (centavos % 100 === 0 ? ',00' : '')
}

/**
 * Texto del cajero → centavos enteros, o null si no se entiende o está fuera
 * de 0..MAX_IMPORTE_CENTAVOS. Acepta espacios alrededor y ',' o '.' como
 * separador decimal con 1 o 2 decimales. Todo con aritmética entera sobre el
 * texto.
 */
export function parsearCentavos(texto: string): number | null {
  if (texto.length > MAX_LARGO) return null
  const m = PATRON.exec(texto.trim())
  if (m === null) return null
  const entero = m[1].replace(/^0+(?=\d)/, '')
  if (entero.length > MAX_DIGITOS_PESOS) return null
  const decimales = (m[2] ?? '').padEnd(2, '0')
  const centavos = Number(entero) * 100 + Number(decimales)
  if (!Number.isSafeInteger(centavos) || centavos < 0 || centavos > MAX_IMPORTE_CENTAVOS) return null
  return centavos
}

/**
 * Multiplicador entero positivo N* (1..1000). Acepta espacios y ceros a la
 * izquierda; rechaza 0, negativos, decimales y desbordes.
 */
export function parsearMultiplicador(texto: string): number | null {
  if (texto.length > MAX_LARGO) return null
  const limpio = texto.trim()
  if (!PATRON_ENTERO.test(limpio)) return null
  const sinCeros = limpio.replace(/^0+(?=\d)/, '')
  if (sinCeros.length > 4) return null
  const n = Number(sinCeros)
  if (!Number.isSafeInteger(n) || n < 1 || n > MAX_MULTIPLICADOR) return null
  return n
}

/**
 * Formatea una cantidad en milésimas enteras sin punto flotante:
 * 1000 → "1", 4000 → "4", 250 → "0,250 kg", 1500 → "1,500 kg".
 */
export function formatearCantidadEntera(milesimas: number): string {
  if (!Number.isSafeInteger(milesimas) || milesimas < 0) {
    throw new RangeError(`milésimas no válidas: ${milesimas}`)
  }
  const b = BigInt(milesimas)
  const resto = b % 1000n
  const enteros = b / 1000n
  if (resto === 0n) return String(enteros)
  return `${enteros},${String(resto).padStart(3, '0')} kg`
}

/**
 * Vista previa de importe para pesable (RN-06, RNF-12):
 * redondea precioCentavos * cantidadMilesimas / 1000 mitad lejos de cero con BigInt.
 */
export function importeLinea(precioCentavos: number, cantidadMilesimas: number): number {
  exigirEnteroSeguro(precioCentavos, 'precioCentavos')
  exigirEnteroSeguro(cantidadMilesimas, 'cantidadMilesimas')
  if (precioCentavos < 0) throw new RangeError(`precio negativo: ${precioCentavos}`)
  const res = dividirRedondeandoBig(BigInt(precioCentavos) * BigInt(cantidadMilesimas), 1000n)
  return aEnteroSeguro(res, 'importeLinea')
}

/**
 * Precio de un pack (RF-34, RNF-12), igual que el ticket del backend: el
 * precio propio del pack si lo tiene; si no, unidades × precio unitario
 * (con BigInt, sin float).
 */
export function precioPack(unidadesPorPack: number, precioUnitarioCentavos: number, precioPackPropio: number | null): number {
  exigirEnteroSeguro(unidadesPorPack, 'unidadesPorPack')
  exigirEnteroSeguro(precioUnitarioCentavos, 'precioUnitarioCentavos')
  if (unidadesPorPack < 1) throw new RangeError(`unidades por pack inválidas: ${unidadesPorPack}`)
  if (precioUnitarioCentavos < 0) throw new RangeError(`precio negativo: ${precioUnitarioCentavos}`)
  if (precioPackPropio !== null) {
    exigirEnteroSeguro(precioPackPropio, 'precioPackPropio')
    if (precioPackPropio < 0) throw new RangeError(`precio de pack negativo: ${precioPackPropio}`)
    return precioPackPropio
  }
  return aEnteroSeguro(BigInt(unidadesPorPack) * BigInt(precioUnitarioCentavos), 'precioPack')
}

/**
 * Vista previa de gramos para venta por importe (RN-06, CP-40, RNF-12):
 * redondea importeCentavos * 1000 / precioKgCentavos mitad lejos de cero con BigInt.
 */
export function gramosPorImporte(importeCentavos: number, precioKgCentavos: number): number {
  exigirEnteroSeguro(importeCentavos, 'importeCentavos')
  exigirEnteroSeguro(precioKgCentavos, 'precioKgCentavos')
  if (importeCentavos < 0) throw new RangeError(`importe negativo: ${importeCentavos}`)
  if (precioKgCentavos <= 0) throw new RangeError(`precio/kg inválido: ${precioKgCentavos}`)
  const res = dividirRedondeandoBig(BigInt(importeCentavos) * 1000n, BigInt(precioKgCentavos))
  return aEnteroSeguro(res, 'gramosPorImporte')
}

/**
 * Precio informativo cada 100 g para fiambres (RF-63, RNF-12):
 * redondea precioKgCentavos / 10 mitad lejos de cero con BigInt.
 */
export function precioCada100g(precioKgCentavos: number): number {
  exigirEnteroSeguro(precioKgCentavos, 'precioKgCentavos')
  if (precioKgCentavos < 0) throw new RangeError(`precio/kg negativo: ${precioKgCentavos}`)
  const res = dividirRedondeandoBig(BigInt(precioKgCentavos), 10n)
  return aEnteroSeguro(res, 'precioCada100g')
}

/**
 * Gramos enteros positivos (1..MAX_GRAMOS_PESABLE) desde input de pesable.
 * Acepta espacios alrededor y ceros a la izquierda; rechaza 0, signos, decimales y exceso.
 */
export function parsearGramosEnteros(texto: string): number | null {
  if (texto.length > MAX_LARGO) return null
  const limpio = texto.trim()
  if (!PATRON_ENTERO.test(limpio)) return null
  const sinCeros = limpio.replace(/^0+(?=\d)/, '')
  if (sinCeros.length > 7) return null
  const n = Number(sinCeros)
  if (!Number.isSafeInteger(n) || n < 1 || n > MAX_GRAMOS_PESABLE) return null
  return n
}

/**
 * Formatea milésimas de kg siempre en kilos con 3 decimales y coma, sin "x" delante:
 * 250 → "0,250 kg", 1000 → "1,000 kg", 1500 → "1,500 kg".
 */
export function formatearKg(gramosMilesimas: number): string {
  if (!Number.isSafeInteger(gramosMilesimas) || gramosMilesimas < 0) {
    throw new RangeError(`gramos no válidos: ${gramosMilesimas}`)
  }
  const b = BigInt(gramosMilesimas)
  const enteros = b / 1000n
  const resto = b % 1000n
  return `${enteros},${String(resto).padStart(3, '0')} kg`
}

/**
 * Convierte centavos enteros a texto editable para el campo de importe:
 * 0 → "0", 50 → "0,50", 300_000 → "3000", 12_505 → "125,05".
 */
export function centavosAEntrada(centavos: number): string {
  if (!Number.isSafeInteger(centavos) || centavos < 0) {
    throw new RangeError(`centavos no válidos: ${centavos}`)
  }
  const b = BigInt(centavos)
  const pesos = b / 100n
  const resto = b % 100n
  if (resto === 0n) return String(pesos)
  return `${pesos},${String(resto).padStart(2, '0')}`
}

/**
 * Porcentaje positivo en puntos básicos (1% = 100 pb, 10,5% = 1050 pb).
 * Rechaza 0, negativos, más de 2 decimales o > 9999,99%.
 */
export function parsearPuntosBasicos(texto: string): number | null {
  const pb = parsearPuntosBasicosNoNegativo(texto)
  return pb !== null && pb > 0 ? pb : null
}

/**
 * Porcentaje no negativo en puntos básicos (0% = 0 pb, 10,5% = 1050 pb).
 * Rechaza negativos, más de 2 decimales o > 10000%.
 */
export function parsearPuntosBasicosNoNegativo(texto: string): number | null {
  if (texto.length > MAX_LARGO) return null
  const m = PATRON.exec(texto.trim())
  if (m === null) return null
  const entero = m[1].replace(/^0+(?=\d)/, '')
  if (entero.length > 4) return null
  const decimales = (m[2] ?? '').padEnd(2, '0')
  const pb = Number(entero) * 100 + Number(decimales)
  if (!Number.isSafeInteger(pb) || pb < 0 || pb > 1_000_000) return null
  return pb
}

/**
 * Recargo por cuotas en puntos básicos sobre una base en centavos (RN-04, RNF-12):
 * redondea baseCentavos * recargoPb / 10_000 mitad lejos de cero con BigInt.
 */
export function calcularRecargoCuotas(baseCentavos: number, recargoPb: number): number {
  exigirEnteroSeguro(baseCentavos, 'baseCentavos')
  exigirEnteroSeguro(recargoPb, 'recargoPb')
  if (baseCentavos <= 0 || baseCentavos > MAX_IMPORTE_CENTAVOS) {
    throw new RangeError(`baseCentavos fuera de rango: ${baseCentavos}`)
  }
  if (recargoPb < 0 || recargoPb > 1_000_000) {
    throw new RangeError(`recargoPb fuera de rango: ${recargoPb}`)
  }
  const recargo = aEnteroSeguro(
    dividirRedondeandoBig(BigInt(baseCentavos) * BigInt(recargoPb), 10_000n),
    'calcularRecargoCuotas',
  )
  if (recargo > MAX_IMPORTE_CENTAVOS - baseCentavos) {
    throw new RangeError('total con recargo supera MAX_IMPORTE_CENTAVOS')
  }
  return recargo
}

/**
 * Cantidad en milésimas enteras (1 unidad = 1000; 0,250 kg = 250) sin float.
 * Vacío devuelve 0.
 */
export function parsearCantidadMilesimas(texto: string, permiteDecimales: boolean): number | null {
  if (texto.length > MAX_LARGO) return null
  const limpio = texto.trim()
  if (limpio === '') return 0
  if (!permiteDecimales) {
    if (!PATRON_ENTERO.test(limpio)) return null
    const sinCeros = limpio.replace(/^0+(?=\d)/, '')
    if (sinCeros.length > 4) return null
    const n = Number(sinCeros) * 1000
    return Number.isSafeInteger(n) && n >= 0 ? n : null
  }
  const m = PATRON_MILESIMAS.exec(limpio)
  if (m === null) return null
  const entero = m[1].replace(/^0+(?=\d)/, '')
  if (entero.length > 4) return null
  const decimales = (m[2] ?? '').padEnd(3, '0')
  const mil = Number(entero) * 1000 + Number(decimales)
  return Number.isSafeInteger(mil) && mil >= 0 ? mil : null
}

/**
 * Costo unitario de un pack, solo para mostrar (RF-65, RNF-12): mitad lejos de
 * cero, igual que el backend (testdata/dinero/pack.json).
 */
export function costoUnitarioDePack(costoPackCentavos: number, unidades: number): number {
  exigirEnteroSeguro(costoPackCentavos, 'costoPackCentavos')
  exigirEnteroSeguro(unidades, 'unidades')
  if (costoPackCentavos < 0) throw new RangeError(`costo negativo: ${costoPackCentavos}`)
  if (unidades < 1) throw new RangeError(`unidades inválidas: ${unidades}`)
  return aEnteroSeguro(dividirRedondeandoBig(BigInt(costoPackCentavos), BigInt(unidades)), 'costoUnitarioDePack')
}

/**
 * Precio de venta desde un costo y la ganancia de su categoría (RF-40, RF-42), como dominio.PrecioDesdeCosto en Go
 * (testdata/dinero/precio_desde_costo.json): al múltiplo más cercano, con la mitad para arriba, y nunca por debajo del costo.
 */
export function precioDesdeCosto(costoCentavos: number, margenPb: number, multiploCentavos: number): number {
  exigirEnteroSeguro(costoCentavos, 'costoCentavos')
  exigirEnteroSeguro(margenPb, 'margenPb')
  exigirEnteroSeguro(multiploCentavos, 'multiploCentavos')
  if (costoCentavos <= 0) throw new RangeError(`costo inválido: ${costoCentavos}`)
  if (margenPb < 0 || multiploCentavos < 0) throw new RangeError('margen o múltiplo negativo')
  const costo = BigInt(costoCentavos)
  const exacto = costo + dividirRedondeandoBig(costo * BigInt(margenPb), 10_000n)
  const m = BigInt(multiploCentavos)
  if (m === 0n) return aEnteroSeguro(exacto, 'precioDesdeCosto')
  const haciaArriba = (n: bigint) => ((n + m - 1n) / m) * m
  const resto = exacto % m
  const cercano = exacto > m && resto < m - resto ? exacto - resto : haciaArriba(exacto)
  return aEnteroSeguro(cercano < costo ? haciaArriba(costo) : cercano, 'precioDesdeCosto')
}

/**
 * Lo que cuesta esa cantidad con el bulto a ese precio (RF-78), como dominio.ImporteEncargo en Go
 * (testdata/compras/encargo.json): mitad lejos de cero.
 */
export function importeDeBultos(precioBultoCentavos: number, cantidadMilesimas: number, unidadesPorBulto: number): number {
  exigirEnteroSeguro(precioBultoCentavos, 'precioBultoCentavos')
  exigirEnteroSeguro(cantidadMilesimas, 'cantidadMilesimas')
  exigirEnteroSeguro(unidadesPorBulto, 'unidadesPorBulto')
  if (precioBultoCentavos < 0 || cantidadMilesimas < 0) throw new RangeError('precio o cantidad negativos')
  if (unidadesPorBulto < 1) throw new RangeError(`unidades por bulto inválidas: ${unidadesPorBulto}`)
  const res = dividirRedondeandoBig(BigInt(precioBultoCentavos) * BigInt(cantidadMilesimas), BigInt(unidadesPorBulto) * 1000n)
  return aEnteroSeguro(res, 'importeDeBultos')
}

/** a×b/d truncado hacia cero, con el producto en BigInt (RN-08, RN-25): como dinero.MultiplicarDividirHaciaCero. */
export function multiplicarDividirHaciaCero(a: number, b: number, d: number): number {
  exigirEnteroSeguro(a, 'a')
  exigirEnteroSeguro(b, 'b')
  exigirEnteroSeguro(d, 'd')
  if (d <= 0) throw new RangeError('divisor no positivo')
  return aEnteroSeguro((BigInt(a) * BigInt(b)) / BigInt(d), 'multiplicarDividirHaciaCero')
}

/**
 * Reparte un ajuste según los importes (RN-08), como dinero.Prorratear: cada parte truncada hacia cero y el resto al
 * peso mayor (empate: el primero). La suma es exactamente el ajuste.
 */
export function prorratear(ajuste: number, pesos: readonly number[]): number[] {
  if (pesos.length === 0 || pesos.some((p) => !Number.isSafeInteger(p) || p < 0)) throw new RangeError('pesos de prorrateo inválidos')
  const total = pesos.reduce((s, p) => s + p, 0)
  if (total === 0) throw new RangeError('pesos de prorrateo inválidos')
  const mayor = pesos.reduce((m, p, i) => (p > pesos[m] ? i : m), 0)
  const partes = pesos.map((p) => multiplicarDividirHaciaCero(ajuste, p, total))
  partes[mayor] += ajuste - partes.reduce((s, p) => s + p, 0)
  return partes
}
