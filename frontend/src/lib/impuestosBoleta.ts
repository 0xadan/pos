// Impuestos de la boleta (RF-92, CP-75; T-PC6-20, tanda 4b). Una elección vale para todos los productos de una compra
// a mano o de una boleta leída: «Ya es el precio final» o «Falta sumar impuestos» (IVA y otros impuestos), con el IVA
// cambiable por producto. Acá solo se arma el estado, el pedido y los textos: el cálculo lo hace el backend
// (lib/costoImpuestos → POST /api/catalogo/costo-con-impuestos) y nada de esto suma ni redondea un impuesto.
import { estadoInicial as estadoCostoInicial, etiquetaIva, etiquetaOtros, otrosPbDeTexto, type LineaCosto, type ModoCosto, type PreferenciaImpuestos } from './costoImpuestos'

export interface ImpuestosBoleta {
  modo: ModoCosto
  ivaPb: number
  /** % de otros impuestos como se tipea («3», «10,5»). */
  otros: string
  /** «Recordarlo para <proveedor>»: se guarda al guardar la compra con éxito. */
  recordar: boolean
}

export const MENSAJE_OTROS = 'Los otros impuestos van de 0 a 100 %.'
export const MENSAJE_NO_RECORDO = 'No se pudo recordar. La próxima compra va a arrancar en “Ya es el precio final”.'

export function impuestosPorDefecto(): ImpuestosBoleta {
  return { modo: 'FINAL', ivaPb: 2100, otros: '0', recordar: false }
}

/** Arranque desde la preferencia del proveedor; sin preferencia (o sin proveedor), «Ya es el precio final». */
export function impuestosDesdePreferencia(pref: PreferenciaImpuestos | null): ImpuestosBoleta {
  const e = estadoCostoInicial({ preferencia: pref, productoExistente: false })
  return { modo: e.modo, ivaPb: e.ivaPb, otros: e.otros, recordar: false }
}

/** «Otros impuestos» en pb; null si no se entiende o pasa del 100 %. */
export function otrosBoletaPb(i: ImpuestosBoleta): number | null {
  const pb = otrosPbDeTexto(i.otros)
  return pb === null || pb > 10_000 ? null : pb
}

/** ¿Se puede aplicar? «Precio final» siempre; «Falta sumar» con un porcentaje que se entienda. */
export function impuestosValidos(i: ImpuestosBoleta): boolean {
  return i.modo === 'FINAL' || otrosBoletaPb(i) !== null
}

/**
 * Por qué la compra todavía no se puede guardar por lo tipeado en «Otros» de la franja: no se entiende, o se está
 * terminando de aplicar. null = nada pendiente. `tipeado` es lo que se ve en el campo (null = lo ya aplicado).
 */
export function bloqueoDeOtros(aplicados: ImpuestosBoleta, tipeado: string | null): string | null {
  if (aplicados.modo !== 'SUMAR' || tipeado === null) return null
  if (!impuestosValidos({ ...aplicados, otros: tipeado })) return 'Revisá «Otros»: va de 0 a 100 %.'
  return tipeado !== aplicados.otros ? 'Esperá un momento: se están calculando los impuestos.' : null
}

/**
 * Lo que se aplica al tocar un control de la franja con `tipeado` en el campo «Otros». Con «Otros» sin entender, el
 * modo, el IVA y «Recordar» igual responden: se aplican sobre el último «Otros» bueno (o 0) y `quedaTipeado` dice si el
 * campo sigue mostrando lo que no se entendió (al pasar a «Ya es el precio final» se descarta).
 */
export function impuestosAAplicar(aplicados: ImpuestosBoleta, tipeado: string | null, cambio: Partial<ImpuestosBoleta>): { impuestos: ImpuestosBoleta; quedaTipeado: boolean } {
  let nuevo: ImpuestosBoleta = { ...aplicados, otros: tipeado ?? aplicados.otros, ...cambio }
  const seEntiende = impuestosValidos({ ...nuevo, modo: 'SUMAR' })
  if (!seEntiende) nuevo = { ...nuevo, otros: impuestosValidos({ ...aplicados, modo: 'SUMAR' }) ? aplicados.otros : '0' }
  return { impuestos: nuevo, quedaTipeado: !seEntiende && nuevo.modo === 'SUMAR' }
}

/** Pedido a la API para un precio del proveedor, con el IVA de la boleta o el propio del producto. */
export function lineaDeImpuestos(i: ImpuestosBoleta, netoCentavos: number, ivaPropioPb: number | null): LineaCosto | null {
  if (i.modo !== 'SUMAR') return null
  const otros = otrosBoletaPb(i)
  if (otros === null) return null
  return { netoCentavos, ivaPb: ivaPropioPb ?? i.ivaPb, otrosImpuestosPb: otros }
}

/** Lo que se recuerda para el proveedor (PUT /api/proveedores/{id}/impuestos). */
export function preferenciaDeImpuestos(i: ImpuestosBoleta): PreferenciaImpuestos | null {
  const otros = otrosBoletaPb(i)
  if (otros === null) return null
  return { costoSinImpuestos: i.modo === 'SUMAR', ivaPb: i.ivaPb, otrosImpuestosPb: otros }
}

/** El proveedor ya tiene guardado esto mismo (para decir «Recordado para …»). */
export function coincideConPreferencia(i: ImpuestosBoleta, pref: PreferenciaImpuestos | null): boolean {
  if (pref === null || !pref.costoSinImpuestos || i.modo !== 'SUMAR') return false
  return pref.ivaPb === i.ivaPb && pref.otrosImpuestosPb === otrosBoletaPb(i)
}

/** «IVA 21 % y otros impuestos 3 %», «sin IVA y otros impuestos 3 %», «IVA 10,5 %». */
export function textoImpuestos(i: ImpuestosBoleta): string {
  const otros = otrosBoletaPb(i) ?? 0
  const iva = i.ivaPb === 0 ? 'sin IVA' : `IVA ${etiquetaIva(i.ivaPb)}`
  return otros === 0 ? iva : `${iva} y otros impuestos ${etiquetaOtros(otros)}`
}

/** Renglón de la franja «Impuestos de la boleta». */
export function textoFranja(i: ImpuestosBoleta, pref: PreferenciaImpuestos | null, proveedor: string | null): string {
  if (i.modo === 'FINAL') return 'Ya es el precio final. No se suma nada.'
  const recordado = proveedor !== null && proveedor !== '' && coincideConPreferencia(i, pref) ? ` Recordado para ${proveedor}.` : ''
  return `Falta sumar impuestos: ${textoImpuestos(i)}.${recordado}`
}

/**
 * Dónde se ve un error del modal del proveedor: debajo del selector solo si lo produjo la validación del bloque
 * «Cómo pasa los precios»; cualquier otro (CUIT, nombre, backend), al pie. Se decide por el origen, nunca por el texto.
 */
export function ubicarErrorProveedor(error: string | null, origenImpuestos: boolean): { selector: string | null; pie: string | null } {
  if (error === null || error === '') return { selector: null, pie: null }
  return origenImpuestos ? { selector: error, pie: null } : { selector: null, pie: error }
}
