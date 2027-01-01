// Textos de una línea del ticket como el diseño (T-DIS-05, tanda 2). Solo presentación: los importes
// los calcula el backend; acá se arma el texto con la aritmética entera de `dinero`.
import { formatearCantidadEntera, formatearConMenos, formatearKg, formatearPantalla, porcentajeSinCeros, precioElKilo } from './dinero'
import type { DescuentoEnPausa, DescuentoMonto, ItemTicket, VentaTicket } from './ticket'

type LineaMinima = Pick<ItemTicket, 'tipo' | 'cantidadMilesimas' | 'unidadesPorPack' | 'precioUnitarioCentavos' | 'productoId' | 'detalle'>

/**
 * Columna de cantidad como el dibujo: siempre el número («1», «3»); en pesables, kilos con tres decimales y coma («0,250»). Sin «×».
 * Un descuento o recargo no lleva cantidad: el «1» no decía nada (U-036).
 */
export function cantidadVisible(it: LineaMinima): string {
  if (it.tipo === 'AJUSTE') return ''
  if (it.tipo === 'PESABLE') return formatearKg(it.cantidadMilesimas).replace(/ kg$/, '')
  return formatearCantidadEntera(it.cantidadMilesimas)
}

/** Segunda línea, solo cuando aporta. */
export function detalleLinea(it: LineaMinima): string {
  if (it.detalle !== undefined) return it.detalle
  if (it.tipo === 'PESABLE') return `${formatearKg(it.cantidadMilesimas)} × ${precioElKilo(it.precioUnitarioCentavos)}`
  if (it.tipo === 'GENERICO') return 'Importe libre'
  const masDeUno = formatearCantidadEntera(it.cantidadMilesimas) !== '1'
  if (it.unidadesPorPack > 1) {
    return masDeUno ? `Pack de ${it.unidadesPorPack} · ${formatearPantalla(it.precioUnitarioCentavos)} c/u` : `Pack de ${it.unidadesPorPack}`
  }
  return masDeUno && it.tipo === 'PRODUCTO' ? `${formatearPantalla(it.precioUnitarioCentavos)} c/u` : ''
}

/** El «+» solo existe en productos comunes y packs (el backend lo valida igual). */
export function puedeSumar(it: LineaMinima): boolean {
  return it.tipo === 'PRODUCTO' && it.productoId !== null
}

/** T-DIS-07 (D5): el renglón elegido lleva «− cantidad +» en comunes y packs, y «Quitar» en el resto. */
/** `+` y `-` sobre el renglón elegido: solo donde tiene los botones; si no, suena error como las demás teclas. */
export function pasoDeRenglon(
  items: readonly Pick<ItemTicket, 'id' | 'tipo' | 'cantidadMilesimas'>[],
  elegidoId: number | null,
  paso: (id: number) => void,
  error: () => void,
): void {
  const it = items.find((i) => i.id === elegidoId)
  if (it !== undefined && controlesLinea(it as ItemTicket) === 'pasos') paso(it.id)
  else error()
}

export function controlesLinea(it: LineaMinima & Pick<ItemTicket, 'ofertaId'>): 'pasos' | 'quitar' | 'ninguno' {
  if (esAjusteOferta(it)) return 'ninguno'
  return puedeSumar(it) ? 'pasos' : 'quitar'
}

/** El ajuste que una oferta pone sobre su línea (RF-84): no se quita a mano. */
export function esAjusteOferta(it: Pick<ItemTicket, 'tipo' | 'ofertaId'>): boolean {
  return it.tipo === 'AJUSTE' && it.ofertaId != null
}

/**
 * La línea lleva la palabra «Oferta» (propuesta 0130): está a un precio de oferta, por unidad o por kilo. Si dos ofertas
 * se pisan, el precio de la línea es el normal y el descuento va en el ajuste que tiene encima.
 */
export function llevaOferta(it: ItemTicket, items: readonly ItemTicket[]): boolean {
  if (it.tipo === 'AJUSTE') return false
  return it.ofertaTipo === 'PRECIO' || items.some((a) => a.tipo === 'AJUSTE' && a.itemAjustadoId === it.id && a.ofertaTipo === 'PRECIO' && a.cantidadMilesimas !== 0)
}

/** El descuento sale de varias líneas a la vez: se muestra una sola vez, sumado. */
const seJunta = (it: ItemTicket): boolean => esAjusteOferta(it) && (it.ofertaTipo === 'CANTIDAD' || it.ofertaTipo === 'ESCALERA' || it.ofertaTipo === 'COMBO')

const esDeMonto = (i: ItemTicket): boolean => i.tipo === 'AJUSTE' && i.ofertaTipo === 'MONTO'

/**
 * El renglón único del descuento por monto (T-NUE-160): el texto sale de los datos del descuento, no del título.
 * Usa el id del primer AJUSTE vivo que lo compone (el anulado, de cantidad 0, ya no está en el ticket).
 */
export function renglonMonto(items: readonly ItemTicket[], d: DescuentoMonto, plata: (centavos: number) => string = formatearPantalla): ItemTicket {
  return {
    id: items.find((i) => esDeMonto(i) && i.cantidadMilesimas !== 0)?.id ?? -d.ofertaId,
    productoId: null,
    itemAjustadoId: null,
    ofertaId: d.ofertaId,
    ofertaTipo: 'MONTO',
    tipo: 'AJUSTE',
    descripcion: `Descuento ${porcentajeSinCeros(d.descuentoPb)} % por llevar ${plata(d.montoMinimoCentavos)} o más`,
    detalle: `sobre ${plata(d.baseCentavos)}`,
    cantidadMilesimas: 1000,
    unidadesPorPack: 1,
    precioUnitarioCentavos: d.importeCentavos,
    importeCentavos: d.importeCentavos,
  }
}

/** Los renglones sin los AJUSTE del descuento por monto, que van juntos en uno al final. */
export function sinAjustesDeMonto(items: readonly ItemTicket[]): ItemTicket[] {
  return items.filter((i) => !esDeMonto(i))
}

const renglonEnPausa = (p: DescuentoEnPausa): ItemTicket => ({
  id: p.itemId,
  productoId: null,
  tipo: 'AJUSTE',
  descripcion: p.descripcion,
  detalle: `${formatearConMenos(p.importeCentavos)} sin aplicar`,
  enPausa: true,
  cantidadMilesimas: 0,
  unidadesPorPack: 1,
  precioUnitarioCentavos: p.importeCentavos,
  importeCentavos: 0,
})

/**
 * Orden de dibujo, igual que el ticket impreso (backend: `RenglonesConOfertas`). Las líneas que entraron en la misma oferta
 * por cantidad, escalera o combo van juntas, desde el lugar de la primera, y el descuento una sola vez debajo de la última, con el
 * id del primer ajuste. Los demás ajustes de oferta van debajo de su línea; el resto conserva su orden. Descarta el
 * AJUSTE anulado, de cantidad 0 (AD-8).
 * Con la venta, al final van los descuentos a mano en pausa y, último, el descuento por monto.
 */
export function ordenarTicket(items: readonly ItemTicket[], venta?: Pick<VentaTicket, 'descuentoMonto' | 'descuentosEnPausa'> | null): ItemTicket[] {
  const monto = venta?.descuentoMonto ?? null
  const pausas = venta?.descuentosEnPausa ?? []
  const enPausa = new Set(pausas.map((p) => p.itemId))
  const vivos = (monto ? sinAjustesDeMonto(items) : [...items]).filter((i) => !(i.tipo === 'AJUSTE' && i.cantidadMilesimas === 0) && !enPausa.has(i.id))
  const lineas = new Set(vivos.filter((i) => i.tipo !== 'AJUSTE').map((i) => i.id))
  const ajustes = vivos.filter((i) => esAjusteOferta(i) && i.itemAjustadoId != null && lineas.has(i.itemAjustadoId))
  const deOferta = new Set(ajustes)
  const puestas = new Set<number>()
  const salida: ItemTicket[] = []
  for (const it of vivos) {
    if (deOferta.has(it) || puestas.has(it.id)) continue
    if (!lineas.has(it.id)) {
      salida.push(it)
      continue
    }
    // Todas las líneas unidas a esta por una oferta, directa o indirectamente.
    const juntas = new Set([it.id])
    const ofertas = new Set<number>()
    for (let antes = -1; antes !== juntas.size + ofertas.size; ) {
      antes = juntas.size + ofertas.size
      for (const a of ajustes) {
        if (!seJunta(a) || !(juntas.has(a.itemAjustadoId!) || ofertas.has(a.ofertaId!))) continue
        juntas.add(a.itemAjustadoId!)
        ofertas.add(a.ofertaId!)
      }
    }
    for (const l of vivos) {
      if (!juntas.has(l.id)) continue
      puestas.add(l.id)
      salida.push(l, ...ajustes.filter((a) => !seJunta(a) && a.itemAjustadoId === l.id))
    }
    for (const id of ofertas) {
      const suyos = ajustes.filter((a) => seJunta(a) && a.ofertaId === id)
      const veces = suyos[0].ofertaVeces ?? 0
      salida.push({
        ...suyos[0],
        descripcion: suyos[0].descripcion + (veces > 1 ? ` (${veces} veces)` : ''),
        importeCentavos: suyos.reduce((t, a) => t + a.importeCentavos, 0),
      })
    }
  }
  salida.push(...pausas.map(renglonEnPausa))
  if (monto) salida.push(renglonMonto(items, monto))
  return salida
}

/**
 * Nombre de un renglón en pantalla. El descuento o recargo que pone el cajero dice a qué se le hizo: «Descuento en
 * Leche…» o «Descuento al ticket» (U-041). La descripción guardada no cambia: la usa el ticket impreso.
 */
export function nombreDeLinea(it: Pick<ItemTicket, 'tipo' | 'descripcion' | 'itemAjustadoId' | 'enPausa'>, items: readonly Pick<ItemTicket, 'id' | 'descripcion'>[]): string {
  if (it.enPausa) return it.descripcion
  if (it.tipo !== 'AJUSTE' || (it.descripcion !== 'Descuento' && it.descripcion !== 'Recargo')) return it.descripcion
  if (it.itemAjustadoId === undefined || it.itemAjustadoId === null) return `${it.descripcion} al ticket`
  const producto = items.find((x) => x.id === it.itemAjustadoId)
  return producto ? `${it.descripcion} en ${producto.descripcion}` : it.descripcion
}
