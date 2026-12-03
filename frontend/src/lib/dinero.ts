// Dinero en el cliente (RNF-12): importes como enteros en centavos, sin
// punto flotante. Espejo de shared/dinero de Go con los mismos vectores
// (testdata/dinero/formato.json y parseo.json). T-PC1-09.
//
// El parseo es más estricto que el de Go: rechaza signos, separadores de
// miles y más de 2 decimales, así «20.000» no se toma como $20.

/** Tope de un importe tecleado: $100.000.000 (como dinero.MaxImporteCentavos). */
export const MAX_IMPORTE_CENTAVOS = 10_000_000_000

/** Texto más largo que se intenta entender. */
const MAX_LARGO = 64

/** Dígitos del tope en pesos (100000000): un entero más largo ya se pasa. */
const MAX_DIGITOS_PESOS = 9

const PATRON = /^([0-9]+)(?:[.,]([0-9]{1,2}))?$/

/** Agrupa de a tres con punto: "1234567" → "1.234.567". */
function agrupar(digitos: string): string {
  return digitos.replace(/\B(?=(\d{3})+(?!\d))/g, '.')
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
  return `${signo}$${agrupar(String(pesos))}${decimales}`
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
