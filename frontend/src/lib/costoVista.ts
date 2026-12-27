// Alertas de costo de una compra (HU-20, HU-12, RF-72; plan T-PC5-09, tandas 3 y 4). Textos puros, sin DOM. El
// backend calcula costos, márgenes y el precio sugerido; acá solo se formatean con `formatearPantalla`. La pantalla
// no calcula porcentajes: «Subió X%» sale de `variacionPb` (`textoVariacion`, lib/boletaVista).
import type { RevisionCosto } from './comprasApi'
import { formatearPantalla } from './dinero'

/** Hay algo que mostrar: el costo subió más que el umbral o el margen quedó bajo, y el costo nuevo es mayor a 0. */
export function alertaVisible(r: RevisionCosto): boolean {
  return (r.alertaCosto || r.margenBajo) && r.costoNuevoCentavos > 0
}

/**
 * U-057: con el sugerido igual al precio de hoy no hay nada para revisar. Con margen bajo se muestra igual: la fila es
 * el aviso (ADR 0057).
 */
export function hayPrecioParaRevisar(r: RevisionCosto): boolean {
  return r.margenBajo || r.precioSugeridoCentavos === null || r.precioSugeridoCentavos !== r.precioVigenteCentavos
}

function importe(centavos: number, pesable: boolean): string {
  return `${formatearPantalla(centavos)}${pesable ? '/kg' : ''}`
}

/** «Precio $1.300 · Sugerido $1.500»; sin precio o sin sugerido se omite esa parte, y sin ninguno da null. */
export function textoPreciosVistaPrevia(r: RevisionCosto, pesable: boolean): string | null {
  const partes: string[] = []
  if (r.precioVigenteCentavos !== null) partes.push(`Precio ${importe(r.precioVigenteCentavos, pesable)}`)
  if (r.precioSugeridoCentavos !== null) partes.push(`Sugerido ${importe(r.precioSugeridoCentavos, pesable)}`)
  return partes.length === 0 ? null : partes.join(' · ')
}

/** «Costo $1.150 · antes $1.000» (con «/kg» en los pesables): lo que dice cada renglón de «Precios de venta para revisar». */
export function textoCostoAlerta(r: RevisionCosto, pesable: boolean): string {
  return `Costo ${importe(r.costoNuevoCentavos, pesable)} · antes ${importe(r.costoAnteriorCentavos, pesable)}`
}

/** El precio vigente con «/kg» en los pesables; sin precio, «—». */
export function textoPrecioVigente(r: RevisionCosto, pesable: boolean): string {
  return r.precioVigenteCentavos === null ? '—' : importe(r.precioVigenteCentavos, pesable)
}

/** El sugerido (costo nuevo + margen de la categoría) supera el precio de hoy, o no hay precio de hoy. */
export function sugeridoSube(r: RevisionCosto): boolean {
  return r.precioSugeridoCentavos !== null && (r.precioVigenteCentavos === null || r.precioSugeridoCentavos > r.precioVigenteCentavos)
}

/**
 * Lo que dice el aviso de costo al cargar la compra. Si el sugerido no supera el precio de hoy, no propone bajarlo; con
 * margen bajo por el redondeo del sugerido, no dice nada. Sin precio de hoy o sin sugerido, tampoco.
 */
export function textoPrecioSugerido(r: RevisionCosto, pesable: boolean): string {
  if (r.precioSugeridoCentavos === null || r.precioVigenteCentavos === null) return ''
  if (sugeridoSube(r)) return `Para mantener tu margen, el precio sugerido es ${importe(r.precioSugeridoCentavos, pesable)} (hoy ${importe(r.precioVigenteCentavos, pesable)}).`
  return r.margenBajo ? '' : 'Tu precio de hoy ya cubre el margen de la categoría.'
}

/**
 * La franja de debajo de la tabla de «Cargar compra»: el primer costo que sube, todavía no visto, con algo para decir del
 * precio. La suba ya la dice el renglón (propuesta 0161, punto 18).
 */
export function avisoCostoCompra(
  lineas: ReadonlyArray<{ productoId: number; descripcion: string; pesable?: boolean }>,
  revisiones: Readonly<Record<number, RevisionCosto | undefined>>,
  vistos: readonly number[],
): { productoId: number; titulo: string; texto: string } | null {
  for (const l of lineas) {
    const r = revisiones[l.productoId]
    if (r === undefined || !alertaVisible(r) || !r.alertaCosto || vistos.includes(l.productoId)) continue
    const texto = textoPrecioSugerido(r, l.pesable === true)
    if (texto !== '') return { productoId: l.productoId, titulo: l.descripcion, texto }
  }
  return null
}

/** «Costo $1.150 · antes $1.000 · Precio $1.300 · Sugerido $1.500» (con «/kg» en los pesables). */
export function detalleAlerta(r: RevisionCosto, pesable: boolean): string {
  const base = `Costo ${importe(r.costoNuevoCentavos, pesable)} · antes ${importe(r.costoAnteriorCentavos, pesable)}`
  const precios = textoPreciosVistaPrevia(r, pesable)
  return precios === null ? base : `${base} · ${precios}`
}

/**
 * Las alertas armadas con las revisiones vigentes de las líneas enviadas (AdD 2): un 200 de repetición trae
 * `alertas_costo: []`. Si a alguna línea le falta su revisión no se muestran tarjetas sueltas: va `noDisponibles`.
 */
export function alertasDesdeRevisiones(revisiones: ReadonlyArray<RevisionCosto | null>): { alertas: RevisionCosto[]; noDisponibles: boolean } {
  if (revisiones.some((r) => r === null)) return { alertas: [], noDisponibles: true }
  return { alertas: (revisiones as RevisionCosto[]).filter(alertaVisible), noDisponibles: false }
}
