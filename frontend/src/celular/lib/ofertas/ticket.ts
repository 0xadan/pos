// Sumar, restar y sacar renglones como la caja (pos/dominio/ticket.go y pos/servicio/ticket.go). Funciones puras: si
// algo no se puede, tiran ErrorTicket y el ticket recibido queda igual.
import { gramosPorImporte, importeLinea, MAX_GRAMOS_PESABLE, MAX_IMPORTE_CENTAVOS, MAX_MULTIPLICADOR, precioPack } from '../../../lib/dinero'
import type { CodigoCopia, OfertaCopia, ProductoCopia } from '../copia'
import { aLineas, aplicarALineas, aRenglones, recortar, siguienteId, totalDe } from './motor'
import { incluye, masReciente, ofertasCon, ofertasDelTicket, type OfertaTicket } from './reglas'
import { ErrorTicket, type Linea, type Renglon } from './tipos'

const MAX_RENGLONES = 500
const MSG_AJUSTE_OFERTA = 'El descuento de la oferta se quita solo: sacá el producto que lo da.'
const MSG_NO_SUMA = 'Ese producto ya no se puede sumar: escanealo de nuevo.'

export interface Datos {
  ofertas: readonly OfertaCopia[]
  productos: ReadonlyMap<number, ProductoCopia>
  /** El ajuste «agrupar escaneos» de la caja; encendido si no se dice. */
  agrupar?: boolean
}

export interface Pedido {
  producto: ProductoCopia
  /** El código con el que entró; sin código (buscado o tocado) es la unidad suelta. */
  codigo?: CodigoCopia
  /** Unidades o veces (N*). No va en un pesable. */
  multiplicador?: number
  /** Pesable: por peso. */
  gramos?: number
  /** Pesable por importe, o el precio de un genérico. */
  importeCentavos?: number
}

/** El ticket después de un cambio; ultimo es la posición del renglón tocado, para destacarlo. */
export interface Ticket {
  renglones: Renglon[]
  totalCentavos: number
  ultimo: number | null
}

function exigir(condicion: boolean, mensaje: string): asserts condicion {
  if (!condicion) throw new ErrorTicket(mensaje)
}

const enteroEntre = (n: number, min: number, max: number): boolean => Number.isInteger(n) && n >= min && n <= max

function exigirImporte(n: number): void {
  exigir(Number.isInteger(n) && n > 0, 'El importe tiene que ser mayor a $0.')
  exigir(n <= MAX_IMPORTE_CENTAVOS, 'El importe no puede superar $100.000.000.')
}

/** El precio de oferta más bajo que mejora el normal (empate: la más reciente). */
function mejorPrecio(ofertas: readonly OfertaTicket[], productoId: number, normal: number): OfertaTicket | undefined {
  let mejor: OfertaTicket | undefined
  for (const o of ofertas) {
    if (o.tipo !== 'PRECIO' || !incluye(o, productoId) || o.precio_centavos >= normal) continue
    if (!mejor || o.precio_centavos < mejor.precio_centavos || (o.precio_centavos === mejor.precio_centavos && masReciente(o, mejor))) mejor = o
  }
  return mejor
}

/** Si la oferta baja el precio con el precio de hoy del producto. */
function conviene(o: OfertaTicket, p: ProductoCopia, precio: number, datos: Datos): boolean {
  if (o.tipo === 'PRECIO') return o.precio_centavos < precio
  if (o.tipo === 'CANTIDAD') return o.precio_centavos < importeLinea(precio, o.cantidad_minima * 1000)
  if (o.tipo !== 'COMBO') return false
  const normal = o.items.reduce((s, it) => {
    const suyo = it.producto_id === p.id ? precio : (datos.productos.get(it.producto_id)?.precio_centavos ?? 0)
    return s + importeLinea(suyo, it.cantidad_milesimas)
  }, 0)
  return o.precio_centavos < normal
}

/** La oferta que toma el renglón de un producto suelto al nacer, y su precio. Con dos o más, decide aplicarOfertas. */
function conOferta(p: ProductoCopia, precio: number, vigentes: readonly OfertaTicket[], datos: Datos): { oferta: number | null; precio: number } {
  let mejor: OfertaTicket | undefined
  if (ofertasCon(vigentes, p.id) <= 1) {
    for (const o of vigentes) {
      if (incluye(o, p.id) && conviene(o, p, precio, datos) && (!mejor || masReciente(o, mejor))) mejor = o
    }
  }
  if (!mejor) return { oferta: null, precio }
  return { oferta: mejor.id, precio: mejor.tipo === 'PRECIO' ? mejor.precio_centavos : precio }
}

type Nueva = Pick<Linea, 'tipo' | 'oferta_id' | 'cantidad_milesimas' | 'unidades_por_pack' | 'precio_unitario_centavos' | 'importe_centavos' | 'por_importe'>

function agregar(items: Linea[], p: ProductoCopia, nueva: Nueva): number {
  const id = siguienteId(items)
  items.push({ id, ajustado: null, producto_id: p.id, descripcion: recortar(p.nombre), ...nueva })
  return id
}

function sumarPesable(items: Linea[], p: ProductoCopia, pedido: Pedido, vigentes: readonly OfertaTicket[]): number {
  const { gramos, importeCentavos } = pedido
  exigir((gramos === undefined) !== (importeCentavos === undefined), 'Ingresá los gramos o el importe del pesable.')
  const porImporte = importeCentavos !== undefined
  let precio = p.precio_centavos
  let oferta: number | null = null
  // Por importe, siempre la oferta por kilo más barata: el importe no cambia y suben los gramos (ADR 0125).
  if (precio !== null && (porImporte || ofertasCon(vigentes, p.id) <= 1)) {
    const mejor = mejorPrecio(vigentes, p.id, precio)
    if (mejor) [oferta, precio] = [mejor.id, mejor.precio_centavos]
  }
  exigir(precio !== null && precio > 0, 'Ese pesable no tiene precio por kilo cargado.')
  let cantidad: number
  let importe: number
  if (porImporte) {
    exigirImporte(importeCentavos)
    cantidad = gramosPorImporte(importeCentavos, precio)
    exigir(cantidad >= 1, 'Ese importe da menos de 1 gramo.')
    importe = importeCentavos
  } else {
    exigir(enteroEntre(gramos!, 1, MAX_GRAMOS_PESABLE), 'Ingresá entre 1 y 1.000.000 gramos.')
    cantidad = gramos!
    importe = importeLinea(precio, cantidad)
  }
  return agregar(items, p, {
    tipo: 'PESABLE',
    oferta_id: oferta,
    cantidad_milesimas: cantidad,
    unidades_por_pack: 1,
    precio_unitario_centavos: precio,
    importe_centavos: importe,
    por_importe: porImporte,
  })
}

function sumarUnidades(items: Linea[], p: ProductoCopia, pedido: Pedido, vigentes: readonly OfertaTicket[], datos: Datos): number {
  const veces = pedido.multiplicador ?? 1
  const pack = Math.max(pedido.codigo?.unidades_por_pack ?? 1, 1)
  const precioDePack = pedido.codigo?.precio_pack_centavos ?? null
  exigir(p.precio_centavos !== null && p.precio_centavos >= 0, 'Ese producto no se puede agregar por código.')

  let precio = p.precio_centavos
  let oferta: number | null = null
  // Un pack no tiene oferta: es de la unidad.
  if (precioDePack === null && pack <= 1) ({ oferta, precio } = conOferta(p, precio, vigentes, datos))
  const enPacks = precioDePack !== null
  if (enPacks) precio = precioPack(pack, precio, precioDePack)
  const cantidad = (enPacks ? veces : veces * pack) * 1000
  const porPack = enPacks ? pack : 1

  if (datos.agrupar ?? true) {
    const igual = items.find(
      (l) =>
        l.tipo === 'PRODUCTO' &&
        l.cantidad_milesimas > 0 &&
        l.producto_id === p.id &&
        l.precio_unitario_centavos === precio &&
        l.unidades_por_pack === porPack &&
        l.oferta_id === oferta,
    )
    if (igual) {
      igual.cantidad_milesimas += cantidad
      igual.importe_centavos = importeLinea(precio, igual.cantidad_milesimas)
      return igual.id
    }
  }
  return agregar(items, p, {
    tipo: 'PRODUCTO',
    oferta_id: oferta,
    cantidad_milesimas: cantidad,
    unidades_por_pack: porPack,
    precio_unitario_centavos: precio,
    importe_centavos: importeLinea(precio, cantidad),
    por_importe: false,
  })
}

function sumar(items: Linea[], pedido: Pedido, ofertas: readonly OfertaTicket[], datos: Datos): number {
  const p = pedido.producto
  const vigentes = ofertas.filter((o) => o.vigente)
  if (p.tipo === 'PESABLE') return sumarPesable(items, p, pedido, vigentes)
  const veces = pedido.multiplicador ?? 1
  exigir(enteroEntre(veces, 1, MAX_MULTIPLICADOR), 'El multiplicador tiene que ser un entero entre 1 y 1000.')
  if (p.tipo === 'NORMAL') return sumarUnidades(items, p, pedido, vigentes, datos)
  const importe = pedido.importeCentavos ?? 0
  exigirImporte(importe)
  return agregar(items, p, {
    tipo: 'GENERICO',
    oferta_id: null,
    cantidad_milesimas: veces * 1000,
    unidades_por_pack: 1,
    precio_unitario_centavos: importe,
    importe_centavos: importeLinea(importe, veces * 1000),
    por_importe: false,
  })
}

/** Cierra un cambio: recalcula las ofertas y arma lo que ve la pantalla. */
function cerrar(items: Linea[], ofertas: readonly OfertaTicket[], tocado: number | null): Ticket {
  aplicarALineas(items, ofertas)
  const renglones = aRenglones(items)
  const activas = items.filter((l) => l.cantidad_milesimas > 0)
  let ultimo = activas.findIndex((l) => l.id === tocado)
  if (ultimo < 0) ultimo = activas.findLastIndex((l) => l.tipo !== 'AJUSTE')
  return { renglones, totalCentavos: totalDe(renglones), ultimo: ultimo < 0 ? null : ultimo }
}

/** Suma un producto (escaneado, buscado, pesado o genérico). */
export function sumarProducto(renglones: readonly Renglon[], pedido: Pedido, datos: Datos, ahora: Date): Ticket {
  const items = aLineas(renglones)
  const ofertas = ofertasDelTicket(items, datos.ofertas, ahora)
  const tocado = sumar(items, pedido, ofertas, datos)
  const t = cerrar(items, ofertas, tocado)
  // Lo que la PC no aceptaría al pasar la venta se frena antes de cobrarla.
  exigir(t.renglones.length <= MAX_RENGLONES, 'El ticket tiene demasiados renglones.')
  exigir(t.totalCentavos <= MAX_IMPORTE_CENTAVOS, 'El total no puede superar $100.000.000.')
  return t
}

/** El código de pack que suma otro igual a un renglón de ese precio (RF-34). */
function elegirPack(codigos: readonly CodigoCopia[], unidades: number, precio: number): CodigoCopia {
  const packs = codigos.filter((c) => c.unidades_por_pack === unidades && c.precio_pack_centavos !== null)
  exigir(packs.length > 0, MSG_NO_SUMA)
  const igual = packs.find((c) => c.precio_pack_centavos === precio)
  if (igual) return igual
  exigir(
    packs.every((c) => c.precio_pack_centavos === packs[0].precio_pack_centavos),
    'Ese pack tiene más de un código: escaneá el que corresponde.',
  )
  return packs[0]
}

/** El «+» de un renglón: como volver a escanearlo, al precio de hoy. */
export function sumarUno(renglones: readonly Renglon[], posicion: number, datos: Datos, ahora: Date): Ticket {
  const r = renglones[posicion]
  exigir(r !== undefined, 'Eso no existe en el ticket.')
  exigir(r.tipo !== 'PESABLE', 'A un pesable no se le suma una unidad: pesalo de nuevo.')
  exigir(r.tipo !== 'GENERICO', 'Un importe libre no se suma: cargalo de nuevo.')
  exigir(r.tipo === 'PRODUCTO' && r.producto_id !== null, 'Esa línea no se puede sumar.')
  const producto = datos.productos.get(r.producto_id)
  exigir(producto !== undefined && producto.tipo === 'NORMAL', MSG_NO_SUMA)
  const codigo = r.unidades_por_pack > 1 ? elegirPack(producto.codigos, r.unidades_por_pack, r.precio_unitario_centavos) : undefined
  return sumarProducto(renglones, { producto, codigo }, datos, ahora)
}

function sacar(renglones: readonly Renglon[], posicion: number, completa: boolean, datos: Datos, ahora: Date): Ticket {
  const items = aLineas(renglones)
  const l = items[posicion]
  exigir(l !== undefined, 'Eso no existe en el ticket.')
  exigir(l.tipo !== 'AJUSTE', MSG_AJUSTE_OFERTA)
  let tocado: number | null = null
  if (!completa && l.tipo === 'PRODUCTO' && l.cantidad_milesimas > 1000) {
    l.cantidad_milesimas -= 1000
    l.importe_centavos = importeLinea(l.precio_unitario_centavos, l.cantidad_milesimas)
    tocado = l.id
  } else {
    l.cantidad_milesimas = 0
    l.importe_centavos = 0
  }
  // Los descuentos de ese renglón se anulan y se vuelven a calcular.
  for (const a of items) {
    if (a.tipo === 'AJUSTE' && a.ajustado === l.id) a.cantidad_milesimas = a.importe_centavos = 0
  }
  return cerrar(items, ofertasDelTicket(items, datos.ofertas, ahora), tocado)
}

/** Saca una unidad de un producto; un pesable o un genérico, el renglón entero (Supr). */
export const restarUno = (renglones: readonly Renglon[], posicion: number, datos: Datos, ahora: Date): Ticket =>
  sacar(renglones, posicion, false, datos, ahora)

/** Saca el renglón entero. */
export const quitarRenglon = (renglones: readonly Renglon[], posicion: number, datos: Datos, ahora: Date): Ticket =>
  sacar(renglones, posicion, true, datos, ahora)
