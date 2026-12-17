// Textos de la pieza y del modal «Publicar» (RF-57, RF-73, HU-11). Puros, sin DOM. Los importes salen del backend en
// centavos enteros; acá solo se resta (ahorro) y se formatea en otro módulo.
import type { ItemPublicacion, Publicacion } from '../publicacionApi'

/** Milésimas de kilo → «250 g», «1,5 kg», «1 kg». Solo enteros. */
function pesoTexto(milesimas: number): string {
  if (milesimas < 1000) return `${milesimas} g`
  const kilos = Math.floor(milesimas / 1000)
  const resto = String(milesimas % 1000).padStart(3, '0').replace(/0+$/, '')
  return `${kilos}${resto === '' ? '' : `,${resto}`} kg`
}

/** Unidades de un producto normal: «4» o, si no es entero, «1,5». */
function cantidadTexto(milesimas: number): string {
  const resto = String(milesimas % 1000).padStart(3, '0').replace(/0+$/, '')
  return `${Math.floor(milesimas / 1000)}${resto === '' ? '' : `,${resto}`}`
}

/** «Hamburguesas x4», «200 g de Salame Milán»; cantidad 1 → el nombre. */
export function rotuloItem(it: ItemPublicacion): string {
  if (it.tipoProducto === 'PESABLE') return `${pesoTexto(it.cantidadMilesimas)} de ${it.nombre}`
  if (it.cantidadMilesimas === 1000) return it.nombre
  return `${it.nombre} x${cantidadTexto(it.cantidadMilesimas)}`
}

/** Título grande de la pieza (decisión 6): un ítem → cantidad + producto; varios → título de la oferta. */
export function tituloPieza(p: Publicacion): string {
  if (p.items.length !== 1) return p.titulo
  const it = p.items[0]
  if (p.tipo === 'CANTIDAD' && p.cantidadMinima !== null) return `${p.cantidadMinima} ${it.nombre}`
  // PRECIO: el precio es por kg si es pesable (el rótulo «por kg» va junto al precio), no por la cantidad cargada.
  if (p.tipo === 'PRECIO') return it.nombre
  return rotuloItem(it)
}

/** La banda de la pieza no lleva el punto final (decisión 2). */
export function vigenciaPieza(vigenciaTexto: string): string {
  return vigenciaTexto.replace(/\.$/, '')
}

/** Precio normal − precio de oferta, en centavos; null si no hay ahorro. */
export function ahorro(p: Publicacion): number | null {
  const d = p.precioNormalCentavos - p.precioOfertaCentavos
  return d > 0 ? d : null
}

const FORMATO_FECHA = new Intl.DateTimeFormat('es-AR', {
  timeZone: 'America/Argentina/Buenos_Aires',
  day: '2-digit',
  month: '2-digit',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

/** «Publicada el 15/12 10:20», en hora argentina. */
export function textoPublicada(iso: string): string {
  const partes = Object.fromEntries(FORMATO_FECHA.formatToParts(new Date(iso)).map((x) => [x.type, x.value]))
  return `Publicada el ${partes.day}/${partes.month} ${partes.hour}:${partes.minute}`
}

export function avisoEstado(p: Publicacion): string | null {
  if (p.estado === 'FINALIZADA') return 'Esta oferta ya terminó.'
  if (p.estado === 'BORRADOR' || !p.vigente) return 'Esta oferta no está vigente.'
  return null
}
