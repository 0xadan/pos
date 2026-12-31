// Compras que nacen con los datos ya puestos (propuesta 0067): «Llegó» en un pedido enviado, «Corregir» una compra y
// «Cargar compra» desde la ficha del proveedor. Los costos son finales, en centavos; la persona los revisa antes de guardar.
import { borradorVacio, precioProveedorDe, type Borrador, type LineaBorrador } from './compra'
import type { Compra, ItemCompra } from './comprasApi'
import { OPCIONES_IVA, type ClienteCostoImpuestos, type ResultadoCosto } from './costoImpuestos'
import { centavosAEntrada, costoUnitarioDePack } from './dinero'
import { pbAEntrada } from './formProducto'
import { impuestosDesdePreferencia, impuestosPorDefecto, type ImpuestosBoleta } from './impuestosBoleta'
import type { ClienteProductos, Producto } from './productosApi'
import type { FichaProveedor } from './proveedores'
import { compraDeLoRespondido, type EncargoPC } from './encargo'
import { textoFaltaron, type Recepcion } from './recepcion'
import type { Pedido } from './reposicionApi'

export interface CompraPrecargada {
  borrador: Borrador
  /** Qué conviene revisar; null = nada. */
  aviso: string | null
}

interface Renglon {
  productoId: number
  cantidadMilesimas: number
  unidadesPorPack: number
  /** null = el costo que tiene hoy el producto. */
  costoUnitarioCentavos: number | null
  /** El del pack entero, tal como se pagó: gana sobre el de la unidad. */
  costoPackCentavos?: number
}

/** Un renglón como línea del borrador; por pack solo si la cantidad es de packs enteros. */
export function lineaPrecargada(r: Renglon, p: Pick<Producto, 'nombre' | 'tipo' | 'costoCentavos'>): LineaBorrador {
  const costo = r.costoPackCentavos === undefined ? (r.costoUnitarioCentavos ?? p.costoCentavos) : costoUnitarioDePack(r.costoPackCentavos, r.unidadesPorPack)
  const base = { productoId: r.productoId, descripcion: p.nombre, cantidadMilesimas: r.cantidadMilesimas, costoUnitarioCentavos: costo }
  if (p.tipo === 'NORMAL' && r.unidadesPorPack > 1 && r.cantidadMilesimas % (r.unidadesPorPack * 1000) === 0) {
    const costoPack = r.costoPackCentavos ?? costo * r.unidadesPorPack
    return {
      ...base,
      modo: 'PACK',
      unidadesPorPack: r.unidadesPorPack,
      packs: r.cantidadMilesimas / (r.unidadesPorPack * 1000),
      costoPackCentavos: costoPack,
      precioProveedorCentavos: costoPack,
    }
  }
  return {
    ...base,
    ...(p.tipo === 'PESABLE' ? { pesable: true as const } : {}),
    modo: 'UNIDAD',
    unidadesPorPack: 1,
    packs: null,
    costoPackCentavos: null,
    precioProveedorCentavos: costo,
  }
}

async function lineas(renglones: readonly Renglon[], productosApi: Pick<ClienteProductos, 'ver'>): Promise<{ lineas: LineaBorrador[]; salteados: number }> {
  const productos = await Promise.all(renglones.map((r) => productosApi.ver(r.productoId)))
  const r = renglones.flatMap((x, i) => {
    const p = productos[i]!
    return p.activo && p.tipo !== 'PRECIO_LIBRE' ? [lineaPrecargada(x, p)] : []
  })
  return { lineas: r, salteados: renglones.length - r.length }
}

function conSalteados(texto: string, n: number): string {
  if (n === 0) return texto
  return `${texto} ${n === 1 ? 'Quedó afuera 1 producto dado de baja.' : `Quedaron afuera ${n} productos dados de baja.`}`
}

export async function compraDesdePedido(p: Pedido, productosApi: Pick<ClienteProductos, 'ver'>, hoy: string): Promise<CompraPrecargada> {
  const r = await lineas(p.items.map((i) => ({ ...i, costoUnitarioCentavos: null })), productosApi)
  return {
    borrador: { ...borradorVacio(crypto.randomUUID(), hoy), proveedorId: p.proveedorId, pedidoId: p.id, lineas: r.lineas },
    aviso: conSalteados('Es lo que pediste, con el último costo de cada producto. Comparalo con la boleta y corregí lo que cambió.', r.salteados),
  }
}

/** «Llegó» en una compra encargada: lo que se llevó, con el precio que pagó (RF-78). */
export async function compraDesdeEncargo(p: Pedido, e: EncargoPC, productosApi: Pick<ClienteProductos, 'ver'>, hoy: string): Promise<CompraPrecargada> {
  const { renglones, sinResponder, promediados } = compraDeLoRespondido(e)
  const promedio = promediados.map((n) => ` ${n} lo llevó a más de un precio: va el promedio.`).join('')
  const r = await lineas(renglones.map((x) => ({ ...x, costoUnitarioCentavos: null })), productosApi)
  const falta = sinResponder === 0 ? '' : sinResponder === 1 ? ' Quedó afuera 1 producto sin responder.' : ` Quedaron afuera ${sinResponder} productos sin responder.`
  return {
    borrador: { ...borradorVacio(crypto.randomUUID(), hoy), proveedorId: p.proveedorId, pedidoId: p.id, lineas: r.lineas },
    aviso: conSalteados(`Es lo que anotó ${e.comprador}, con el precio de hoy. Comparalo con la boleta y corregí lo que cambió.${promedio}${falta}`, r.salteados),
  }
}

/** «Llegó» en un pedido recibido con el celular: solo lo que llegó, con el último costo (RF-98, CP-117). */
export async function compraDesdeRecepcion(p: Pedido, rec: Recepcion, productosApi: Pick<ClienteProductos, 'ver'>, hoy: string): Promise<CompraPrecargada> {
  const llegaron = rec.renglones.filter((x) => x.recibidaMilesimas > 0)
  const r = await lineas(llegaron.map((x) => ({ productoId: x.productoId, cantidadMilesimas: x.recibidaMilesimas, unidadesPorPack: x.unidadesPorPack, costoUnitarioCentavos: null })), productosApi)
  const falta = rec.faltaron === 0 ? '' : ` ${textoFaltaron(rec.faltaron)}`
  return {
    borrador: { ...borradorVacio(crypto.randomUUID(), hoy), proveedorId: p.proveedorId, pedidoId: p.id, lineas: r.lineas },
    aviso: conSalteados(`Es lo que recibiste con el celular, con el último costo de cada producto. Comparalo con la boleta y corregí lo que cambió.${falta}`, r.salteados),
  }
}

const MAX_LINEAS_CALCULO = 200

/** Precio sin impuestos de lo que se compró, en la misma unidad que su costo; null si la compra no lo guardó. */
type ItemConNeto = ItemCompra & { costoNetoUnitarioCentavos: number }

/**
 * Los porcentajes con los que se cargó una compra: no se guardan, se deducen de sus importes. Cada producto lleva uno de
 * los IVA de la lista y «otros» es uno solo. Prueba «otros» del más redondo al más fino y vale el primero que explica el
 * costo de todos; null si ninguno.
 */
export function deducirImpuestos(c: Compra): { otrosPb: number; ivas: Map<number, number> } | null {
  // Un renglón sin cargo (bonificado) no dice nada de los impuestos.
  const conCosto = c.items.filter((i) => i.costoUnitarioCentavos > 0)
  const items = conCosto.filter((i): i is ItemConNeto => (i.costoNetoUnitarioCentavos ?? 0) > 0)
  if (c.ivaCentavos === undefined || items.length === 0 || items.length !== conCosto.length) return null
  const subtotal = items.reduce((t, i) => t + i.costoNetoUnitarioCentavos * i.cantidadMilesimas, 0) / 1000
  const aproximado = ((c.percepcionesCentavos ?? 0) * 10_000) / subtotal
  const sumado = (i: ItemConNeto): number => (i.costoUnitarioCentavos / i.costoNetoUnitarioCentavos - 1) * 10_000
  const ivas = new Map(
    items.map((i) => {
      const iva = sumado(i) - aproximado
      return [i.productoId, OPCIONES_IVA.reduce((a, b) => (Math.abs(b.pb - iva) < Math.abs(a.pb - iva) ? b : a)).pb as number]
    }),
  )
  // El más caro da el porcentaje más preciso.
  const caro = items.reduce((a, b) => (b.costoNetoUnitarioCentavos > a.costoNetoUnitarioCentavos ? b : a))
  const otros = sumado(caro) - (ivas.get(caro.productoId) ?? 0)
  const explica = (pb: number): boolean =>
    pb >= 0 &&
    pb <= 10_000 &&
    items.every((i) => {
      // En diezmilésimas de centavo, sin dividir: la mitad sube, como redondea el backend.
      const resto = i.costoNetoUnitarioCentavos * (10_000 + (ivas.get(i.productoId) ?? 0) + pb) - i.costoUnitarioCentavos * 10_000
      // Por pack se redondeó dos veces: al sacar el neto por unidad y al sacar el costo por unidad.
      const margen = i.unidadesPorPack > 1 ? 15_000 : 5_000
      return resto >= -margen && resto < margen
    })
  const candidatos = (c.percepcionesCentavos ?? 0) === 0 ? [0] : [100, 50, 10, 5, 1].map((paso) => Math.round(otros / paso) * paso)
  const otrosPb = candidatos.find(explica)
  return otrosPb === undefined ? null : { otrosPb, ivas }
}

/** Las líneas con su precio sin impuestos y el IVA que calcula el backend; el costo final sigue siendo el que se guardó. */
async function conImpuestos(c: Compra, ls: LineaBorrador[], costoApi: ClienteCostoImpuestos): Promise<{ impuestos: ImpuestosBoleta; lineas: LineaBorrador[] } | null> {
  const d = ls.length === 0 || ls.length > MAX_LINEAS_CALCULO ? null : deducirImpuestos(c)
  if (d === null) return null
  const netos = new Map(c.items.map((i) => [i.productoId, i.costoNetoUnitarioCentavos ?? 0]))
  // El IVA de la boleta es el que más se repite; el que tenga otro lo lleva como propio.
  const veces = (pb: number): number => ls.filter((l) => d.ivas.get(l.productoId) === pb).length
  const ivaPb = OPCIONES_IVA.reduce((a, b) => (veces(b.pb) > veces(a.pb) ? b : a)).pb
  const ivaDe = (l: LineaBorrador): number => d.ivas.get(l.productoId) ?? ivaPb
  const nuevas = ls.map((l) => ({
    ...l,
    precioProveedorCentavos: (netos.get(l.productoId) ?? 0) * (l.modo === 'PACK' ? l.unidadesPorPack : 1),
    ivaPropioPb: ivaDe(l) === ivaPb ? null : ivaDe(l),
  }))
  const r = await costoApi.calcular(nuevas.map((l) => ({ netoCentavos: precioProveedorDe(l), ivaPb: ivaDe(l), otrosImpuestosPb: d.otrosPb })))
  const coincide = (l: LineaBorrador, x: ResultadoCosto): boolean =>
    Math.abs((l.modo === 'PACK' ? costoUnitarioDePack(x.finalCentavos, l.unidadesPorPack) : x.finalCentavos) - l.costoUnitarioCentavos) <= (l.modo === 'PACK' ? 1 : 0)
  if (!nuevas.every((l, i) => coincide(l, r[i]!))) return null
  return {
    impuestos: { ...impuestosPorDefecto(), modo: 'SUMAR', ivaPb, otros: pbAEntrada(d.otrosPb) },
    lineas: nuevas.map((l, i) => ({ ...l, ivaProveedorCentavos: r[i]!.ivaCentavos })),
  }
}

const AVISO_SIN_IMPUESTOS = 'Los costos son los finales: no se pudieron traer los impuestos de la boleta.'

export async function compraParaCorregir(c: Compra, productosApi: Pick<ClienteProductos, 'ver'>, hoy: string, costoApi: ClienteCostoImpuestos): Promise<CompraPrecargada> {
  const r = await lineas(c.items, productosApi)
  const teniaImpuestos = c.ivaCentavos !== undefined || c.percepcionesCentavos !== undefined
  const imp = teniaImpuestos ? await conImpuestos(c, r.lineas, costoApi) : null
  const vence = c.pago?.estado === 'PENDIENTE' ? c.pago.vence : null
  return {
    borrador: {
      ...borradorVacio(crypto.randomUUID(), hoy),
      proveedorId: c.proveedorId,
      fecha: c.fecha,
      numero: c.numeroComprobante ?? '',
      pedidoId: c.pedidoId,
      lineas: imp?.lineas ?? r.lineas,
      ...(imp !== null ? { impuestos: imp.impuestos } : {}),
      descuento: c.descuentoCentavos === undefined ? '' : centavosAEntrada(c.descuentoCentavos),
      ...(vence !== null ? { pago: { estado: 'PENDIENTE' as const, vence } } : {}),
    },
    aviso: conSalteados(`La compra anterior quedó anulada. Corregí lo que estaba mal y guardá esta.${teniaImpuestos && imp === null ? ` ${AVISO_SIN_IMPUESTOS}` : ''}`, r.salteados),
  }
}

export function compraDeProveedor(p: FichaProveedor, sumaImpuestos: boolean, hoy: string): CompraPrecargada {
  const b = borradorVacio(crypto.randomUUID(), hoy)
  return { borrador: { ...b, proveedorId: p.id, ...(sumaImpuestos ? { impuestos: impuestosDesdePreferencia(p) } : {}) }, aviso: null }
}
