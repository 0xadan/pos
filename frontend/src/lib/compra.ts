// Borrador de una compra a proveedor (RF-65, CP-32) y destino de una lectura en
// #/compras (RN-15). Lógica pura; el backend valida y calcula igual.
// Plan T-PC1-21, tanda C.
import type { Compra, LineaRevision } from './comprasApi'
import type { LineaCosto, ResultadoCosto } from './costoImpuestos'
import { MAX_IMPORTE_CENTAVOS, costoUnitarioDePack, importeLinea, parsearCantidadMilesimas } from './dinero'
import { centavosDeCampo } from './formProducto'
import { impuestosPorDefecto, lineaDeImpuestos, type ImpuestosBoleta } from './impuestosBoleta'

export type ModoCompra = 'UNIDAD' | 'PACK'

export interface ProductoCompra {
  id: number
  nombre: string
  tipo: 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'
  activo: boolean
}

/** Textos del formulario. En PACK, cantidad = packs y costo = costo del pack. */
export interface CamposLinea {
  modo: ModoCompra
  cantidad: string
  costo: string
  unidadesPorPack: string
}

export interface LineaBorrador {
  productoId: number
  descripcion: string
  modo: ModoCompra
  cantidadMilesimas: number
  costoUnitarioCentavos: number
  unidadesPorPack: number
  packs: number | null
  costoPackCentavos: number | null
  /** Solo para mostrar "kg" y "por kg". */
  pesable?: true
  /**
   * Precio que tipeó la persona, tal cual lo pasó el proveedor (en PACK, el del pack) (RF-92). Los costos de arriba
   * son siempre el FINAL; cambiar los impuestos recalcula desde este precio, nunca desde el final.
   */
  precioProveedorCentavos?: number
  /** IVA que calculó el backend sobre `precioProveedorCentavos` (en PACK, el del pack). */
  ivaProveedorCentavos?: number
  /** IVA de este producto si es distinto al de la boleta; null/ausente = el de la boleta. */
  ivaPropioPb?: number | null
  /** Vencimiento de lo que llegó, «AAAA-MM-DD»: va a la ficha después de guardar, no en la compra (RF-36). */
  venceEl?: string
}

/** Cómo se paga la compra que se está cargando (RF-65, RF-43). `vence` solo cuenta con PENDIENTE. */
export interface PagoBorrador {
  estado: 'PAGADA' | 'PENDIENTE'
  vence: string
}

export function pagoPorDefecto(): PagoBorrador {
  return { estado: 'PAGADA', vence: '' }
}

export const MENSAJE_VENCE = 'Elegí cuándo vence el pago.'

/** `pago` del cuerpo de POST /api/compras y de confirmar la boleta; null si falta la fecha de «Queda a pagar». */
export function pagoDeCuerpo(p: PagoBorrador): { estado: 'PAGADA' } | { estado: 'PENDIENTE'; vence: string } | null {
  if (p.estado === 'PAGADA') return { estado: 'PAGADA' }
  return /^\d{4}-\d{2}-\d{2}$/.test(p.vence) ? { estado: 'PENDIENTE', vence: p.vence } : null
}

export interface Borrador {
  claveSolicitud: string
  proveedorId: number | null
  fecha: string
  numero: string
  /** Pedido enviado del proveedor al que se vincula la compra (RF-90); se fija al guardar. */
  pedidoId: number | null
  lineas: LineaBorrador[]
  /** Bonificación de la boleta, como se tipeó ('' = no hay): baja el total y la deuda, no los costos (RF-41). */
  descuento: string
  /** Impuestos de la boleta (RF-92): «Ya es el precio final» hasta que se elija otra cosa. */
  impuestos: ImpuestosBoleta
  /** «Ya la pagué» (por defecto) o «Queda a pagar» con su vencimiento. */
  pago: PagoBorrador
}

type Falla = { ok: false; error: string }

function falla(error: string): Falla {
  return { ok: false, error }
}

export function borradorVacio(claveSolicitud: string, fecha: string): Borrador {
  return { claveSolicitud, proveedorId: null, fecha, numero: '', pedidoId: null, lineas: [], descuento: '', impuestos: impuestosPorDefecto(), pago: pagoPorDefecto() }
}

/** Entero de 1 a 9999, o null. */
function enteroPositivo(texto: string): number | null {
  const m = parsearCantidadMilesimas(texto, false)
  return m === null || m === 0 ? null : m / 1000
}

export function armarLinea(p: ProductoCompra, c: CamposLinea): { ok: true; linea: LineaBorrador } | Falla {
  if (!p.activo) return falla('Ese producto está dado de baja.')
  if (p.tipo === 'PRECIO_LIBRE') return falla('Los productos de precio libre no se cargan en compras.')
  if (c.modo === 'PACK' && p.tipo !== 'NORMAL') return falla('Por pack solo se cargan productos por unidad.')
  const costo = centavosDeCampo(c.costo)
  if (costo === null) return falla('Revisá el costo.')
  const base = { productoId: p.id, descripcion: p.nombre, modo: c.modo }

  if (c.modo === 'PACK') {
    const packs = enteroPositivo(c.cantidad)
    if (packs === null) return falla('Revisá la cantidad de packs.')
    const unidades = enteroPositivo(c.unidadesPorPack)
    if (unidades === null || unidades < 2) return falla('Un pack tiene que traer 2 unidades o más.')
    const cantidadMilesimas = packs * unidades * 1000
    if (!Number.isSafeInteger(cantidadMilesimas)) return falla('Revisá la cantidad.')
    return {
      ok: true,
      linea: {
        ...base,
        cantidadMilesimas,
        costoUnitarioCentavos: costoUnitarioDePack(costo, unidades),
        unidadesPorPack: unidades,
        packs,
        costoPackCentavos: costo,
      },
    }
  }

  const cantidad = parsearCantidadMilesimas(c.cantidad, p.tipo === 'PESABLE')
  if (cantidad === null || cantidad === 0) return falla('Revisá la cantidad.')
  return {
    ok: true,
    linea: {
      ...base,
      ...(p.tipo === 'PESABLE' ? { pesable: true as const } : {}),
      cantidadMilesimas: cantidad,
      costoUnitarioCentavos: costo,
      unidadesPorPack: 1,
      packs: null,
      costoPackCentavos: null,
    },
  }
}

export function agregarLinea(b: Borrador, l: LineaBorrador): { ok: true; borrador: Borrador } | Falla {
  if (b.lineas.some((x) => x.productoId === l.productoId)) return falla('Ese producto ya está en la compra.')
  const borrador = { ...b, lineas: [...b.lineas, l] }
  let total: number
  try {
    total = totalBorrador(borrador)
  } catch {
    return falla('El total es demasiado grande.')
  }
  if (total > MAX_IMPORTE_CENTAVOS) return falla('El total es demasiado grande.')
  return { ok: true, borrador }
}

export function quitarLinea(b: Borrador, productoId: number): Borrador {
  return { ...b, lineas: b.lineas.filter((l) => l.productoId !== productoId) }
}

export function totalBorrador(b: Borrador): number {
  return b.lineas.reduce((t, l) => t + importeLinea(l.costoUnitarioCentavos, l.cantidadMilesimas), 0)
}

/**
 * El costo por unidad de un pack se redondea (ADR 0022), así que los packs pueden no sumar packs × precio del pack.
 * null = coinciden. Solo para avisarlo: la compra guarda lo calculado.
 */
export function diferenciaPorPack(b: Borrador): { sumanCentavos: number; porPackCentavos: number } | null {
  let suman = 0
  let porPack = 0
  for (const l of b.lineas) {
    if (l.modo !== 'PACK' || l.packs === null || l.costoPackCentavos === null) continue
    suman += importeLinea(l.costoUnitarioCentavos, l.cantidadMilesimas)
    porPack += l.packs * l.costoPackCentavos
  }
  return suman === porPack ? null : { sumanCentavos: suman, porPackCentavos: porPack }
}

/** El descuento de la boleta en centavos (vacío = 0); null si no se entiende. */
export function descuentoDe(b: Borrador): number | null {
  return b.descuento.trim() === '' ? 0 : centavosDeCampo(b.descuento)
}

/** Lo que se paga: los productos menos el descuento de la boleta. */
export function totalConDescuento(b: Borrador): number {
  return Math.max(0, totalBorrador(b) - (descuentoDe(b) ?? 0))
}

export interface Desglose {
  subtotalCentavos: number
  ivaCentavos: number
  percepcionesCentavos: number
}

/** Precio sin impuestos de una unidad (en PACK, el del pack dividido como el costo): el que se ve en el renglón. */
export const costoNetoUnitario = (modo: ModoCompra, precioCentavos: number, unidadesPorPack: number): number =>
  modo === 'PACK' ? costoUnitarioDePack(precioCentavos, unidadesPorPack) : precioCentavos

/** Un renglón con lo que hace falta para desglosar: precio e IVA del proveedor (en PACK, los del pack). */
export interface RenglonDesglose {
  modo: ModoCompra
  cantidadMilesimas: number
  unidadesPorPack: number
  precioCentavos: number
  ivaCentavos: number
}

/**
 * Subtotal sin impuestos, IVA y percepciones (los «otros impuestos») de una boleta a la que se le suman. El IVA es el
 * que calculó el backend por renglón; las percepciones son el resto, así las tres partes suman `total`.
 */
export function desglose(renglones: readonly RenglonDesglose[], total: number, otros: string): Desglose {
  let subtotal = 0
  let iva = 0
  for (const r of renglones) {
    subtotal += importeLinea(costoNetoUnitario(r.modo, r.precioCentavos, r.unidadesPorPack), r.cantidadMilesimas)
    iva += importeLinea(costoNetoUnitario(r.modo, r.ivaCentavos, r.unidadesPorPack), r.cantidadMilesimas)
  }
  const resto = total - subtotal
  // Sin otros impuestos, el centavo que sobre del redondeo por pack es IVA, no una percepción.
  const sinOtros = /^\s*0*([.,]0*)?\s*$/.test(otros)
  const ivaFinal = sinOtros ? Math.max(0, resto) : Math.max(0, Math.min(iva, resto))
  return { subtotalCentavos: subtotal, ivaCentavos: ivaFinal, percepcionesCentavos: Math.max(0, resto - ivaFinal) }
}

/** El desglose del borrador; null si los costos ya son finales o falta el cálculo de algún renglón. */
export function desgloseBorrador(b: Borrador): Desglose | null {
  if (b.impuestos.modo !== 'SUMAR' || b.lineas.length === 0) return null
  const renglones: RenglonDesglose[] = []
  for (const l of b.lineas) {
    if (!tienePrecioProveedor(l) || l.ivaProveedorCentavos === undefined) return null
    renglones.push({ ...l, precioCentavos: precioProveedorDe(l), ivaCentavos: l.ivaProveedorCentavos })
  }
  return desglose(renglones, totalBorrador(b), b.impuestos.otros)
}

/** Cuerpo de POST /api/compras. */
export function pedidoCompra(
  b: Borrador,
  aceptarNumeroRepetido = false,
): { ok: true; pedido: Record<string, unknown> } | Falla {
  if (b.proveedorId === null) return falla('Elegí el proveedor.')
  if (b.fecha === '') return falla('Poné la fecha.')
  if (b.lineas.length === 0) return falla('Agregá al menos un producto.')
  const descuento = descuentoDe(b)
  if (descuento === null) return falla('Revisá el descuento.')
  if (descuento > 0 && descuento >= totalBorrador(b)) return falla('El descuento tiene que ser menor que el total.')
  const pago = pagoDeCuerpo(b.pago)
  if (pago === null) return falla(MENSAJE_VENCE)
  const numero = b.numero.trim()
  const desglose = desgloseBorrador(b)
  return {
    ok: true,
    pedido: {
      clave_solicitud: b.claveSolicitud,
      proveedor_id: b.proveedorId,
      fecha: b.fecha,
      numero_comprobante: numero === '' ? null : numero,
      pedido_id: b.pedidoId,
      pago,
      aceptar_numero_repetido: aceptarNumeroRepetido,
      ...(desglose === null ? {} : { iva_centavos: desglose.ivaCentavos, percepciones_centavos: desglose.percepcionesCentavos }),
      ...(descuento === 0 ? {} : { descuento_centavos: descuento }),
      lineas: b.lineas.map((l) => ({
        // Sin impuestos (por unidad o del pack): solo para mostrarlo después en el detalle.
        ...(desglose === null ? {} : { neto_centavos: precioProveedorDe(l) }),
        ...(l.modo === 'PACK'
          ? {
              producto_id: l.productoId,
              modo: l.modo,
              packs: l.packs,
              unidades_por_pack: l.unidadesPorPack,
              costo_pack_centavos: l.costoPackCentavos,
            }
          : {
              producto_id: l.productoId,
              modo: l.modo,
              cantidad_milesimas: l.cantidadMilesimas,
              costo_unitario_centavos: l.costoUnitarioCentavos,
            }),
      })),
    },
  }
}

/** ¿La línea guarda el precio que tipeó la persona? Sin él, en «Falta sumar» no se puede recalcular (el costo es final). */
export function tienePrecioProveedor(l: LineaBorrador): boolean {
  return l.precioProveedorCentavos !== undefined
}

/**
 * Precio del proveedor de la línea para mostrar y para «precio final» (ahí el costo guardado es el mismo). Nunca se usa
 * para calcular impuestos de una línea que no lo tiene: `pedidoImpuestos` no calcula y `aplicarFinales` la saltea.
 */
export function precioProveedorDe(l: LineaBorrador): number {
  return l.precioProveedorCentavos ?? (l.modo === 'PACK' ? (l.costoPackCentavos ?? 0) : l.costoUnitarioCentavos)
}

/** IVA con el que se calcula la línea: el propio o el de la boleta. */
export function ivaDeLinea(b: Borrador, l: LineaBorrador): number {
  return l.ivaPropioPb ?? b.impuestos.ivaPb
}

/** Deja el costo FINAL de la línea (en PACK, el del pack y el unitario con la división de siempre). */
function conFinal(l: LineaBorrador, final: number): LineaBorrador {
  return l.modo === 'PACK'
    ? { ...l, costoPackCentavos: final, costoUnitarioCentavos: costoUnitarioDePack(final, l.unidadesPorPack) }
    : { ...l, costoUnitarioCentavos: final }
}

/** Línea nueva con el precio que tipeó la persona y el final ya calculado (o el mismo precio si no se suma nada). */
export function lineaConPrecioProveedor(l: LineaBorrador, precioProveedorCentavos: number, final: number): LineaBorrador {
  const linea = { ...conFinal(l, final), precioProveedorCentavos, ivaPropioPb: null }
  delete linea.ivaProveedorCentavos
  return linea
}

/** Lo que se pide a la API: una línea de cada producto, con su precio del proveedor y su IVA. Null si no hay que calcular. */
export function pedidoImpuestos(b: Borrador): { productoIds: number[]; lineas: LineaCosto[] } | null {
  if (b.impuestos.modo !== 'SUMAR' || b.lineas.length === 0 || b.lineas.length > 200) return null
  const lineas: LineaCosto[] = []
  for (const l of b.lineas) {
    if (!tienePrecioProveedor(l)) return null
    const c = lineaDeImpuestos(b.impuestos, precioProveedorDe(l), l.ivaPropioPb ?? null)
    if (c === null) return null
    lineas.push(c)
  }
  return { productoIds: b.lineas.map((l) => l.productoId), lineas }
}

/** Aplica lo que devolvió la API (por producto: si una línea se quitó en el medio, se ignora). */
export function aplicarFinales(b: Borrador, productoIds: number[], resultados: ResultadoCosto[]): Borrador {
  const finales = new Map(productoIds.map((id, i) => [id, resultados[i]]))
  return {
    ...b,
    lineas: b.lineas.map((l) => {
      const r = finales.get(l.productoId)
      return r === undefined || !tienePrecioProveedor(l)
        ? l
        : { ...conFinal(l, r.finalCentavos), precioProveedorCentavos: precioProveedorDe(l), ivaProveedorCentavos: r.ivaCentavos }
    }),
  }
}

/** «Ya es el precio final»: el costo de cada línea vuelve a ser el precio que tipeó la persona. */
export function aplicarPrecioFinal(b: Borrador): Borrador {
  return { ...b, lineas: b.lineas.map((l) => ({ ...conFinal(l, precioProveedorDe(l)), precioProveedorCentavos: precioProveedorDe(l) })) }
}

/** Cambia el IVA de un producto; igual al de la boleta = sin IVA propio. */
export function cambiarIvaLinea(b: Borrador, productoId: number, ivaPb: number): Borrador {
  return { ...b, lineas: b.lineas.map((l) => (l.productoId === productoId ? { ...l, ivaPropioPb: ivaPb === b.impuestos.ivaPb ? null : ivaPb } : l)) }
}

/**
 * Con la misma clave el backend devuelve la compra anterior: dice si es la que
 * se acaba de mandar (RF-65). No mira el orden ni la descripción, ni el pedido: el que vuelve es el de ahora, que pudo
 * cambiar después (propuesta 0136); si no es el original, el backend ya responde 409.
 */
export function esLaMismaCompra(b: Borrador, c: Compra): boolean {
  if (b.proveedorId !== c.proveedorId || b.fecha !== c.fecha) return false
  if (b.numero.trim() !== (c.numeroComprobante ?? '')) return false
  if (descuentoDe(b) !== (c.descuentoCentavos ?? 0)) return false
  if (b.lineas.length !== c.items.length) return false
  const guardados = new Map(c.items.map((i) => [i.productoId, i]))
  return b.lineas.every((l) => {
    const i = guardados.get(l.productoId)
    return (
      i !== undefined &&
      i.cantidadMilesimas === l.cantidadMilesimas &&
      i.costoUnitarioCentavos === l.costoUnitarioCentavos &&
      i.unidadesPorPack === l.unidadesPorPack
    )
  })
}

/**
 * Cuerpo de `POST /api/compras/revisar-costos` para la vista previa (HU-20): de 1 a 200 líneas, cada una con su
 * costo unitario (en PACK, el unitario, no el del pack). Sin líneas, o con más de las que acepta, no se pide.
 */
export function lineasRevision(b: Borrador): LineaRevision[] | null {
  if (b.lineas.length === 0 || b.lineas.length > 200) return null
  return b.lineas.map((l) => ({ productoId: l.productoId, costoUnitarioCentavos: l.costoUnitarioCentavos }))
}

export type PestanaCompras = 'compras' | 'nueva' | 'boleta' | 'proveedores' | 'listas' | 'reposicion'

export function destinoLectura(e: {
  pestana: PestanaCompras
  altaAbierta: boolean
  confirmacionAbierta: boolean
  /** Solo en `boleta` y `listas`: el modal «Elegir producto» (T-PC5-09, T-PC6-01). */
  elegirProductoAbierto?: boolean
  /** Solo en `reposicion`: hay un pedido en borrador abierto (T-PC6-02). */
  borradorAbierto?: boolean
  /** Solo en `reposicion`: un modal (enviar, descartar) está abierto. */
  modalAbierto?: boolean
}): 'codigo_compra' | 'alta_producto' | 'buscar_boleta' | 'buscar_pedido' | 'ignorar' {
  // En «Reposición» solo el buscador del borrador abierto recibe la lectura; la lista y los modales la ignoran.
  if (e.pestana === 'reposicion') {
    const modal = e.modalAbierto === true || e.altaAbierta || e.confirmacionAbierta
    return e.borradorAbierto === true && !modal ? 'buscar_pedido' : 'ignorar'
  }
  // En «Leer boleta» y «Subir lista» no hay campo de código: solo «+ Nuevo producto» y el buscador de «Elegir producto»
  // reciben la lectura. La comparación de listas no tiene ningún campo de código: se ignora (RN-15).
  if (e.pestana === 'boleta' || e.pestana === 'listas') {
    if (e.altaAbierta) return 'alta_producto'
    return e.elegirProductoAbierto === true ? 'buscar_boleta' : 'ignorar'
  }
  if (e.pestana !== 'nueva' || e.confirmacionAbierta) return 'ignorar'
  return e.altaAbierta ? 'alta_producto' : 'codigo_compra'
}
