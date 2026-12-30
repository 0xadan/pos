// La compra encargada en el celular de quien compra (RF-78, RN-27; láminas 04 y 04m): la cuenta, qué se responde y los
// textos. Nada de esto mueve la caja, los costos ni los precios: lo revisa el Dueño en la PC.
import { formatearKg, importeDeBultos, multiplicarDividirHaciaCero } from '../../lib/dinero'
import type { Anotacion } from './anotaciones'
import { plata } from './fichaCelular'

export type Resultado = 'LLEVADO' | 'MENOS' | 'NO_HABIA' | 'CARO' | 'REEMPLAZO'
export type Motivo = 'SE_ACABO' | 'QUEDA_POCO' | 'SE_VENDE'

export interface Respuesta {
  resultado: Resultado
  /** Unidades o kilos, en milésimas; 0 si no se llevó. */
  cantidad: number
  porBulto: number
  /** El de hoy; null si no se cargó. */
  precioBulto: number | null
  reemplazo: { id: number; nombre: string } | null
  /** ISO. */
  hora: string
  /** La anotación con que se mandó, si se respondió en este celular. */
  clave?: string
}

export interface RenglonCompra {
  id: number
  productoId: number
  nombre: string
  pesable: boolean
  rubro: string
  motivo: Motivo | null
  /** Milésimas. */
  cantidad: number
  porBulto: number
  piezas: number | null
  /** Por unidad o por kilo; null sin costo cargado o si el pedido va «sin costos». */
  ultimoCosto: number | null
  respuesta: Respuesta | null
}

export interface Compra {
  id: number
  proveedor: string
  compradorId: number
  comprador: string
  mandadoPor: string
  mandadoEn: string
  conCostos: boolean
  tope: number
  efectivo: number
  /** Puntos básicos. */
  consultarDesde: number
  renglones: RenglonCompra[]
  /** Hojas de la boleta sacadas. */
  fotos: number
  /** «Terminé la compra» ya se tocó. */
  terminada: boolean
}

interface RespuestaCruda {
  resultado: Resultado
  cantidad_milesimas: number
  unidades_por_bulto: number
  precio_bulto_centavos: number | null
  reemplazo_producto_id: number | null
  reemplazo_nombre: string | null
  anotada_en: string
}
export interface CompraCruda {
  pedido_id: number
  proveedor_nombre: string
  comprador_id: number
  comprador_nombre: string
  mandado_por: string
  mandado_en: string
  incluye_costos: boolean
  tope_centavos: number
  efectivo_centavos: number
  consultar_desde_pb: number
  fotos_subidas: number
  renglones: Array<{
    id: number
    producto_id: number
    descripcion: string
    tipo: string
    rubro_nombre: string
    motivo: Motivo | null
    cantidad_milesimas: number
    unidades_por_bulto: number
    piezas: number | null
    ultimo_costo_centavos: number | null
    respuesta: RespuestaCruda | null
  }>
}

export const leerCompra = (c: CompraCruda): Compra => ({
  id: c.pedido_id,
  proveedor: c.proveedor_nombre,
  compradorId: c.comprador_id,
  comprador: c.comprador_nombre,
  mandadoPor: c.mandado_por,
  mandadoEn: c.mandado_en,
  conCostos: c.incluye_costos,
  tope: c.tope_centavos,
  efectivo: c.efectivo_centavos,
  consultarDesde: c.consultar_desde_pb,
  fotos: c.fotos_subidas,
  terminada: false,
  renglones: c.renglones.map((r) => ({
    id: r.id,
    productoId: r.producto_id,
    nombre: r.descripcion,
    pesable: r.tipo === 'PESABLE',
    rubro: r.rubro_nombre,
    motivo: r.motivo,
    cantidad: r.cantidad_milesimas,
    porBulto: r.unidades_por_bulto,
    piezas: r.piezas,
    ultimoCosto: r.ultimo_costo_centavos,
    respuesta: r.respuesta && {
      resultado: r.respuesta.resultado,
      cantidad: r.respuesta.cantidad_milesimas,
      porBulto: r.respuesta.unidades_por_bulto,
      precioBulto: r.respuesta.precio_bulto_centavos,
      reemplazo: r.respuesta.reemplazo_producto_id === null ? null : { id: r.respuesta.reemplazo_producto_id, nombre: r.respuesta.reemplazo_nombre ?? '' },
      hora: r.respuesta.anotada_en,
    },
  })),
})

// ── Lo anotado en este celular ──

const cambiarRespuesta = (c: Compra, itemId: number, f: (r: RenglonCompra) => Respuesta | null): Compra => ({
  ...c,
  renglones: c.renglones.map((r) => (r.id === itemId ? { ...r, respuesta: f(r) } : r)),
})

function respuestaDe(a: Anotacion): Respuesta {
  const d = a.datos
  return {
    resultado: d.resultado!,
    cantidad: d.cantidad_milesimas ?? 0,
    porBulto: d.unidades_por_bulto ?? 1,
    precioBulto: d.precio_bulto_centavos ?? null,
    reemplazo: d.reemplazo_producto_id === undefined ? null : { id: d.reemplazo_producto_id, nombre: a.reemplazo ?? '' },
    hora: a.hora,
    clave: a.clave,
  }
}

/** Le pone a la compra lo que dice una anotación. */
export function aplicarAnotacion(c: Compra, a: Anotacion): Compra {
  if (a.datos.pedido_id !== c.id) return c
  if (a.tipo === 'COMPRA_TERMINADA') return { ...c, terminada: true }
  if (a.tipo !== 'COMPRA_RESPUESTA') return c
  return cambiarRespuesta(c, a.datos.item_id!, () => respuestaDe(a))
}

/** Se descartó una anotación: lo que decía ya no vale. */
export function olvidarAnotacion(c: Compra, a: Anotacion): Compra {
  if (a.datos.pedido_id !== c.id) return c
  if (a.tipo === 'COMPRA_TERMINADA') return { ...c, terminada: false }
  if (a.tipo === 'COMPRA_FOTO') return { ...c, fotos: Math.max(0, c.fotos - 1) }
  if (a.tipo !== 'COMPRA_RESPUESTA') return c
  return cambiarRespuesta(c, a.datos.item_id!, (r) => (r.respuesta?.clave === a.clave ? null : r.respuesta))
}

/**
 * Lo que bajó de la PC con lo que este celular sabe y la PC quizás todavía no. De cada renglón vale lo que falta subir;
 * si no hay, la respuesta más nueva: una bajada que salió antes que la subida no la pisa.
 */
export function combinar(bajadas: readonly Compra[], locales: readonly Compra[], cola: readonly Anotacion[]): Compra[] {
  return bajadas.map((b) => {
    const l = locales.find((x) => x.id === b.id)
    const enCola = cola.filter((a) => a.tipo === 'COMPRA_FOTO' && a.datos.pedido_id === b.id).length
    const base: Compra = {
      ...b,
      terminada: b.terminada || l?.terminada === true,
      fotos: Math.max(l?.fotos ?? 0, b === l ? 0 : b.fotos + enCola),
      renglones: b.renglones.map((r) => {
        const mia = l?.renglones.find((x) => x.id === r.id)?.respuesta ?? null
        const gana = mia !== null && (r.respuesta === null || Date.parse(mia.hora) >= Date.parse(r.respuesta.hora))
        return gana ? { ...r, respuesta: mia } : r
      }),
    }
    return cola.reduce(aplicarAnotacion, base)
  })
}

// ── La cuenta ──

/** Lo pesable casi nunca pesa lo pedido: con menos es «menos»; con lo mismo o más, llevado. */
export const resultadoPorPeso = (pedida: number, pesada: number): Resultado => (pesada < pedida ? 'MENOS' : 'LLEVADO')
/** Los kilos anotados de un pesable, si no son los pedidos. */
export function otroPeso(r: RenglonCompra): number | null {
  const x = r.respuesta
  return r.pesable && (x?.resultado === 'LLEVADO' || x?.resultado === 'MENOS') && x.cantidad !== r.cantidad ? x.cantidad : null
}
/** «Lo llevé»: lo pedido. En un pesable ya pesado queda ese peso, para corregir solo el precio. */
export function loLlevado(r: RenglonCompra): { resultado: Resultado; cantidad: number } {
  const cantidad = otroPeso(r) ?? r.cantidad
  return { resultado: resultadoPorPeso(r.cantidad, cantidad), cantidad }
}

export const importeDe = (r: Respuesta): number => (r.cantidad === 0 || r.precioBulto === null ? 0 : importeDeBultos(r.precioBulto, r.cantidad, r.porBulto))
export const gastado = (c: Compra): number => c.renglones.reduce((s, r) => s + (r.respuesta ? importeDe(r.respuesta) : 0), 0)
export const respondidos = (c: Compra): number => c.renglones.filter((r) => r.respuesta !== null).length
export const sinResponder = (c: Compra): RenglonCompra[] => c.renglones.filter((r) => r.respuesta === null)

/** El último costo del bulto; null si no se sabe. */
export const ultimoBulto = (r: RenglonCompra): number | null => (r.ultimoCosto === null || r.ultimoCosto <= 0 ? null : importeDeBultos(r.ultimoCosto, r.porBulto * 1000, 1))

export interface Aumento {
  /** Puntos básicos, cortados hacia cero: nunca se lee más de lo que subió. */
  pb: number
  consultar: boolean
}
/** Contra la última vez, como dominio.AumentoEncargo (HU-10). null: no hay con qué comparar. */
export function aumento(precioBulto: number, antes: number | null, desde: number): Aumento | null {
  if (antes === null || antes <= 0) return null
  const pb = multiplicarDividirHaciaCero(precioBulto - antes, 10_000, antes)
  return { pb, consultar: pb >= desde }
}

export function textoAumento(precioBulto: number, antes: number): string {
  if (precioBulto === antes) return 'Igual que la última vez'
  const entero = Math.trunc(Math.abs(multiplicarDividirHaciaCero(precioBulto - antes, 100, antes)))
  return `${entero === 0 ? 'Apenas' : `${entero} %`} más ${precioBulto > antes ? 'caro' : 'barato'} que la última vez`
}

// ── Textos ──

export const cuantosProductos = (n: number): string => (n === 1 ? '1 producto' : `${n} productos`)
const kilos = (milesimas: number): string => formatearKg(milesimas).replace(/,?0+(?= kg)/, '')

/** «2 bultos de 12», «3 unidades», «12 kg» o «3 piezas (12 kg)». */
export function textoCantidad(r: { pesable: boolean; cantidad: number; porBulto: number; piezas?: number | null }): string {
  if (r.pesable) {
    const kg = kilos(r.cantidad)
    return r.piezas == null ? kg : `${r.piezas === 1 ? '1 pieza' : `${r.piezas} piezas`} (${kg})`
  }
  const n = r.cantidad / (r.porBulto * 1000)
  if (r.porBulto > 1) return `${n === 1 ? '1 bulto' : `${n} bultos`} de ${r.porBulto}`
  return n === 1 ? '1 unidad' : `${n} unidades`
}

/** Cómo se compra: «el bulto», «el kilo» o «la unidad». */
export const cadaCuanto = (r: Pick<RenglonCompra, 'pesable' | 'porBulto'>): string => (r.pesable ? 'el kilo' : r.porBulto > 1 ? 'el bulto' : 'la unidad')

export function textoRespuesta(r: RenglonCompra): string {
  const x = r.respuesta
  if (x === null) return ''
  switch (x.resultado) {
    case 'LLEVADO':
    case 'MENOS':
      // Lo que se llevó entero no repite la cantidad.
      if (x.resultado === 'LLEVADO' && otroPeso(r) === null) return `Lo llevaste · ${plata(importeDe(x))}`
      return `Llevaste ${textoCantidad({ pesable: r.pesable, cantidad: x.cantidad, porBulto: x.porBulto })} · ${plata(importeDe(x))}`
    case 'NO_HABIA':
      return 'No había'
    case 'CARO':
      return 'Estaba caro'
    case 'REEMPLAZO':
      return `Llevaste ${x.reemplazo?.nombre ?? 'otro'} · ${plata(importeDe(x))}`
  }
}

/** Compra el mismo Dueño que la mandó («Voy yo»): no hay a quién avisarle ni quien deba nada. */
export const voyYo = (c: Compra): boolean => c.comprador === c.mandadoPor

/** Sin número: quien compra elige el contacto. */
export const enlaceWhatsApp = (texto: string): string => `https://wa.me/?text=${encodeURIComponent(texto)}`

export function textoAvisarle(c: Compra, r: RenglonCompra, precioBulto: number, antes: number): string {
  const que = r.porBulto > 1 ? `el bulto de ${r.porBulto}` : cadaCuanto(r)
  return `${r.nombre} en ${c.proveedor}: hoy ${plata(precioBulto)} ${que}, la última vez ${plata(antes)}. ${textoAumento(precioBulto, antes)}. Pedido: ${textoCantidad(r)}. ¿Lo llevo?`
}

export function textoOferta(proveedor: string, nombre: string, o: { pesable: boolean; unidades: number; packCentavos: number; cadaUnoCentavos: number }): string {
  const cuanto = o.pesable ? `${plata(o.packCentavos)} el kilo` : o.unidades === 1 ? `${plata(o.packCentavos)} c/u` : `${o.unidades} u a ${plata(o.packCentavos)} (${plata(o.cadaUnoCentavos)} c/u)`
  return `Oferta en ${proveedor}: ${nombre}, ${cuanto}`
}

export interface Rendicion {
  gastado: number
  llevados: number
  menos: number
  noHabia: number
  caros: number
  reemplazos: number
  /** Lo que tiene que devolver; negativo si puso de su plata; null si no llevó efectivo. */
  vuelto: number | null
}
export function rendicion(c: Compra): Rendicion {
  const de = (x: Resultado): number => c.renglones.filter((r) => r.respuesta?.resultado === x).length
  const g = gastado(c)
  return { gastado: g, llevados: de('LLEVADO'), menos: de('MENOS'), noHabia: de('NO_HABIA'), caros: de('CARO'), reemplazos: de('REEMPLAZO'), vuelto: c.efectivo === 0 ? null : c.efectivo - g }
}

/** Lado más largo de una foto de boleta: se lee bien y no tarda en subir con datos. */
const LADO_FOTO = 2200
/** Si no se puede achicar, va como la sacó la cámara. */
export async function achicarFoto(foto: Blob): Promise<Blob> {
  try {
    const img = await createImageBitmap(foto, { imageOrientation: 'from-image' })
    const escala = Math.min(1, LADO_FOTO / Math.max(img.width, img.height))
    const lienzo = document.createElement('canvas')
    lienzo.width = Math.round(img.width * escala)
    lienzo.height = Math.round(img.height * escala)
    lienzo.getContext('2d')!.drawImage(img, 0, 0, lienzo.width, lienzo.height)
    img.close()
    const chica = await new Promise<Blob | null>((si) => lienzo.toBlob(si, 'image/jpeg', 0.85))
    return chica !== null && chica.size < foto.size ? chica : foto
  } catch {
    return foto
  }
}
