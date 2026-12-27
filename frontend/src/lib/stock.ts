// Stock opcional (RF-19, RN-05, T-PC6-04): formato y validación del ajuste, todo desde milésimas enteras
// (1000 = 1 unidad o 1 kg), sin punto flotante. El saldo lo calcula el backend; acá solo se muestra y se valida
// lo que se tipea antes de mandarlo (el backend valida igual).

/** Tope del saldo que acepta el backend (±1.000.000.000 milésimas); el ajuste nunca lo pasa. */
export const MAX_STOCK_MILESIMAS = 1_000_000_000
export const MAX_LARGO_MOTIVO = 200
/** El ajuste no pide motivo (propuesta 0149): en los movimientos y la auditoría queda siempre este. */
export const MOTIVO_AJUSTE = 'Conteo'
/** «Avisar cuando queden» que se propone al empezar a controlar un producto (unidades o kg). */
export const STOCK_MINIMO_INICIAL = 5

export const TXT_STOCK_FALTA = 'Escribí el stock nuevo.'
export const TXT_STOCK_INVALIDO = 'Ese stock no es válido.'
export const TXT_STOCK_IGUAL = 'El stock nuevo es igual al actual.'
export const TXT_MOTIVO_FALTA = 'Escribí el motivo del ajuste.'
export const TXT_MOTIVO_LARGO = 'El motivo puede tener hasta 200 letras.'

const MENOS = '−' // «−», como en el diseño (no un guion)

function exigirEntero(n: number): void {
  if (!Number.isSafeInteger(n)) throw new RangeError(`milésimas no válidas: ${n}`)
}

/** Enteros con punto de miles («12.000»), de BigInt, sin Intl. */
function conMiles(n: bigint): string {
  return n.toString().replace(/\B(?=(\d{3})+(?!\d))/g, '.')
}

/**
 * Stock de un producto por unidad: «12 unidades», «1 unidad», «−3 unidades». Si el saldo no es de unidades
 * enteras (no debería) se muestra con tres decimales y coma: «2,500 unidades».
 */
export function formatearStockUnidades(milesimas: number): string {
  exigirEntero(milesimas)
  const neg = milesimas < 0
  const b = BigInt(neg ? -milesimas : milesimas)
  const resto = b % 1000n
  const enteros = b / 1000n
  const signo = neg ? MENOS : ''
  if (resto === 0n) return `${signo}${conMiles(enteros)} ${enteros === 1n ? 'unidad' : 'unidades'}`
  return `${signo}${conMiles(enteros)},${String(resto).padStart(3, '0')} unidades`
}

/** Stock de un pesable en kilos: «3,250 kg», «−0,500 kg» (tres decimales y coma). */
export function formatearStockKg(milesimas: number): string {
  exigirEntero(milesimas)
  const neg = milesimas < 0
  const b = BigInt(neg ? -milesimas : milesimas)
  return `${neg ? MENOS : ''}${conMiles(b / 1000n)},${String(b % 1000n).padStart(3, '0')} kg`
}

/** Stock de un pesable en gramos (las milésimas de kg son gramos): «3.250 g», «−500 g». */
export function formatearStockGramos(milesimas: number): string {
  exigirEntero(milesimas)
  const neg = milesimas < 0
  return `${neg ? MENOS : ''}${conMiles(BigInt(neg ? -milesimas : milesimas))} g`
}

/** Lo que muestra la insignia y la ficha: unidades o kg según el tipo. */
export function formatearStock(milesimas: number, pesable: boolean): string {
  return pesable ? formatearStockKg(milesimas) : formatearStockUnidades(milesimas)
}

/** Texto del botón principal del modal: «Ajustar a 24 unidades» / «Ajustar a 3.250 g». */
export function textoAjustarA(stockNuevoMilesimas: number, pesable: boolean): string {
  return `Ajustar a ${pesable ? formatearStockGramos(stockNuevoMilesimas) : formatearStockUnidades(stockNuevoMilesimas)}`
}

/** Lo que se ve en el campo «Stock nuevo»: solo dígitos y sin ceros a la izquierda (pesable: gramos). */
export function entradaStock(texto: string): string {
  const d = texto.replace(/\D/g, '').replace(/^0+(?=\d)/, '')
  return d.slice(0, 10)
}

/**
 * Entrada del «Stock nuevo» → milésimas enteras. Unidades: enteros × 1000; pesable: gramos = milésimas.
 * `null` si no es un entero entre 0 y el tope. El cero es válido (dejar el stock en 0).
 */
export function parsearStockNuevo(entrada: string, pesable: boolean): number | null {
  const e = entrada.trim()
  if (!/^\d{1,10}$/.test(e)) return null
  const n = Number(e)
  if (!Number.isSafeInteger(n)) return null
  const mil = pesable ? n : n * 1000
  if (!Number.isSafeInteger(mil) || mil < 0 || mil > MAX_STOCK_MILESIMAS) return null
  return mil
}

export interface DatosAjuste {
  stockActualMilesimas: number
  /** Texto del campo «Stock nuevo». */
  entrada: string
  pesable: boolean
  motivo: string
}

export type ValidacionAjuste =
  | { ok: true; stockNuevoMilesimas: number; motivo: string }
  | { ok: false; errores: { stock?: string; motivo?: string } }

/** Validación del ajuste antes de enviar (RF-19): stock nuevo ≥ 0 y distinto del actual, motivo 1 a 200. */
export function validarAjuste(d: DatosAjuste): ValidacionAjuste {
  const errores: { stock?: string; motivo?: string } = {}
  let nuevo: number | null = null
  if (d.entrada.trim() === '') errores.stock = TXT_STOCK_FALTA
  else {
    nuevo = parsearStockNuevo(d.entrada, d.pesable)
    if (nuevo === null) errores.stock = TXT_STOCK_INVALIDO
    else if (nuevo === d.stockActualMilesimas) errores.stock = TXT_STOCK_IGUAL
  }
  const motivo = d.motivo.trim()
  if (motivo === '') errores.motivo = TXT_MOTIVO_FALTA
  else if ([...motivo].length > MAX_LARGO_MOTIVO) errores.motivo = TXT_MOTIVO_LARGO
  if (errores.stock !== undefined || errores.motivo !== undefined || nuevo === null) return { ok: false, errores }
  return { ok: true, stockNuevoMilesimas: nuevo, motivo }
}

/** Tecla del teclado en pantalla sobre el «Stock nuevo»: dígitos y «00» agregan, «⌫» borra (sin coma: enteros o gramos). */
export function aplicarTeclaStock(entrada: string, tecla: string): string {
  if (tecla === '⌫') return entradaStock(entrada.slice(0, -1))
  if (!/^(\d|00)$/.test(tecla)) return entrada
  return entradaStock(entrada + tecla)
}
