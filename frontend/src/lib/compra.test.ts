// Borrador de una compra a proveedor (RF-65, CP-32) y destino de una lectura
// del lector en #/compras (RN-15). Lógica pura, sin DOM ni red. El backend
// valida y calcula igual. Plan T-PC1-21, tanda C.
//
// Contrato que asumen estas pruebas (frontend/src/lib/compra.ts):
//
//   export type ModoCompra = 'UNIDAD' | 'PACK'
//   export interface ProductoCompra { id: number; nombre: string; tipo: 'NORMAL'|'PESABLE'|'PRECIO_LIBRE'; activo: boolean }
//   // Textos del formulario. En PACK, cantidad = packs y costo = costo del pack.
//   export interface CamposLinea { modo: ModoCompra; cantidad: string; costo: string; unidadesPorPack: string }
//   export interface LineaBorrador {
//     productoId: number; descripcion: string; modo: ModoCompra
//     cantidadMilesimas: number; costoUnitarioCentavos: number; unidadesPorPack: number
//     packs: number | null; costoPackCentavos: number | null
//   }
//   export interface Borrador { claveSolicitud: string; proveedorId: number | null; fecha: string; numero: string; lineas: LineaBorrador[] }
//   export function borradorVacio(claveSolicitud: string, fecha: string): Borrador
//   export function armarLinea(p: ProductoCompra, c: CamposLinea): { ok: true; linea: LineaBorrador } | { ok: false; error: string }
//   export function agregarLinea(b: Borrador, l: LineaBorrador): { ok: true; borrador: Borrador } | { ok: false; error: string } // no muta
//   export function quitarLinea(b: Borrador, productoId: number): Borrador // no muta
//   export function totalBorrador(b: Borrador): number // Σ importeLinea
//   export function pedidoCompra(b: Borrador, aceptarNumeroRepetido?: boolean):
//     { ok: true; pedido: Record<string, unknown> } | { ok: false; error: string } // cuerpo de POST /api/compras
//   export type PestanaCompras = 'compras' | 'nueva' | 'proveedores'
//   export function destinoLectura(e: { pestana: PestanaCompras; altaAbierta: boolean; confirmacionAbierta: boolean }):
//     'codigo_compra' | 'alta_producto' | 'ignorar'
import { describe, expect, it } from 'vitest'
import { impuestosPorDefecto } from './impuestosBoleta'
import {
  agregarLinea,
  armarLinea,
  borradorVacio,
  descuentoDe,
  destinoLectura,
  pedidoCompra,
  quitarLinea,
  totalBorrador,
  type Borrador,
  type CamposLinea,
  type LineaBorrador,
  type ProductoCompra,
  esLaMismaCompra,
  lineasRevision,
} from './compra'

const YERBA: ProductoCompra = { id: 1, nombre: 'Yerba 1 kg', tipo: 'NORMAL', activo: true }

describe('M5: el punto separa miles en el costo y en el descuento, como en la ficha del producto', () => {
  const casos: Array<[string, number | null]> = [
    ['1.234,57', 123457],
    ['1.000', 100000],
    ['1.234.567', 123456700],
    ['1234,57', 123457],
    ['1.50', 150],
    ['1.234.5', null],
    ['1,234.50', null],
  ]
  it.each(casos)('«%s» → %s', (texto, centavos) => {
    const r = armarLinea(YERBA, { modo: 'UNIDAD', cantidad: '12', costo: texto, unidadesPorPack: '' })
    if (centavos === null) expect(r).toEqual({ ok: false, error: 'Revisá el costo.' })
    else expect(r).toMatchObject({ ok: true, linea: { costoUnitarioCentavos: centavos } })
    expect(descuentoDe({ ...borradorVacio('k', '2026-12-29'), descuento: texto })).toBe(centavos)
  })
  it('por pack divide el costo del pack ya entendido', () => {
    const r = armarLinea(YERBA, { modo: 'PACK', cantidad: '2', costo: '1.200', unidadesPorPack: '12' })
    expect(r).toMatchObject({ ok: true, linea: { costoPackCentavos: 120000, costoUnitarioCentavos: 10000 } })
  })
})
const JAMON: ProductoCompra = { id: 2, nombre: 'Jamón cocido', tipo: 'PESABLE', activo: true }

const unidad = (cantidad: string, costo: string): CamposLinea => ({ modo: 'UNIDAD', cantidad, costo, unidadesPorPack: '' })
const pack = (packs: string, unidades: string, costo: string): CamposLinea => ({
  modo: 'PACK',
  cantidad: packs,
  costo,
  unidadesPorPack: unidades,
})

function linea(p: ProductoCompra, c: CamposLinea): LineaBorrador {
  const r = armarLinea(p, c)
  if (!r.ok) throw new Error(r.error)
  return r.linea
}

function con(b: Borrador, l: LineaBorrador): Borrador {
  const r = agregarLinea(b, l)
  if (!r.ok) throw new Error(r.error)
  return r.borrador
}

const vacio = () => borradorVacio('clave-1', '2026-12-07')

describe('armarLinea (RF-65)', () => {
  it('por unidad: cantidad y costo tal cual', () => {
    expect(linea(YERBA, unidad('10', '3200'))).toEqual({
      productoId: 1,
      descripcion: 'Yerba 1 kg',
      modo: 'UNIDAD',
      cantidadMilesimas: 10_000,
      costoUnitarioCentavos: 320_000,
      unidadesPorPack: 1,
      packs: null,
      costoPackCentavos: null,
    })
  })

  it('pesable por kg con decimales', () => {
    expect(linea(JAMON, unidad('2,350', '8000'))).toMatchObject({ cantidadMilesimas: 2350, costoUnitarioCentavos: 800_000 })
  })

  it('por pack: 2 packs de 12 a $38.400 = 24 u a $3.200', () => {
    expect(linea(YERBA, pack('2', '12', '38400'))).toMatchObject({
      cantidadMilesimas: 24_000,
      costoUnitarioCentavos: 320_000,
      unidadesPorPack: 12,
      packs: 2,
      costoPackCentavos: 3_840_000,
    })
  })

  it('costo 0 vale (bonificado)', () => {
    expect(linea(YERBA, unidad('1', '0'))).toMatchObject({ costoUnitarioCentavos: 0 })
  })

  it.each([
    ['cantidad 0', YERBA, unidad('0', '100')],
    ['cantidad vacía', YERBA, unidad('', '100')],
    ['decimales en producto por unidad', YERBA, unidad('1,5', '100')],
    ['costo vacío', YERBA, unidad('1', '')],
    ['costo negativo', YERBA, unidad('1', '-1')],
    ['pack de 1', YERBA, pack('1', '1', '100')],
    ['0 packs', YERBA, pack('0', '12', '100')],
    ['pack en pesable', JAMON, pack('1', '12', '100')],
    ['precio libre', { ...YERBA, tipo: 'PRECIO_LIBRE' as const }, unidad('1', '100')],
    ['producto de baja', { ...YERBA, activo: false }, unidad('1', '100')],
  ])('rechaza %s', (_n, p, c) => {
    const r = armarLinea(p, c)
    expect(r.ok).toBe(false)
    if (!r.ok) expect(r.error).not.toBe('')
  })
})

describe('borrador (RF-65)', () => {
  it('agrega, suma redondeando por línea y quita sin mutar', () => {
    const b0 = vacio()
    const b1 = con(b0, linea(YERBA, pack('2', '12', '38400')))
    const b2 = con(b1, linea(JAMON, unidad('2,350', '8000')))
    expect(b0.lineas).toHaveLength(0)
    expect(b1.lineas).toHaveLength(1)
    expect(totalBorrador(b2)).toBe(9_560_000)
    const b3 = quitarLinea(b2, 1)
    expect(b2.lineas).toHaveLength(2)
    expect(b3.lineas.map((l) => l.productoId)).toEqual([2])
    expect(totalBorrador(b3)).toBe(1_880_000)
  })

  it('pack de $10 en 12: el total es 12 × $0,83 = $9,96', () => {
    expect(totalBorrador(con(vacio(), linea(YERBA, pack('1', '12', '10'))))).toBe(996)
  })

  it('rechaza el producto repetido', () => {
    const b = con(vacio(), linea(YERBA, unidad('1', '100')))
    expect(agregarLinea(b, linea(YERBA, unidad('2', '100')))).toEqual({ ok: false, error: 'Ese producto ya está en la compra.' })
  })
})

describe('pedidoCompra (RF-65)', () => {
  const lleno = (): Borrador => ({
    ...con(con(vacio(), linea(YERBA, pack('2', '12', '38400'))), linea(JAMON, unidad('2,350', '8000'))),
    proveedorId: 7,
    numero: ' A-0001 ',
  })

  it('arma el cuerpo por unidad y por pack, con la clave del borrador', () => {
    expect(pedidoCompra(lleno())).toEqual({
      ok: true,
      pedido: {
        clave_solicitud: 'clave-1',
        proveedor_id: 7,
        fecha: '2026-12-07',
        numero_comprobante: 'A-0001',
        pedido_id: null,
        pago: { estado: 'PAGADA' },
        aceptar_numero_repetido: false,
        lineas: [
          { producto_id: 1, modo: 'PACK', packs: 2, unidades_por_pack: 12, costo_pack_centavos: 3_840_000 },
          { producto_id: 2, modo: 'UNIDAD', cantidad_milesimas: 2350, costo_unitario_centavos: 800_000 },
        ],
      },
    })
  })

  // RF-65, RF-43: «Queda a pagar» manda el vencimiento (el backend anota el pago en la agenda); sin fecha no se guarda.
  it('«Queda a pagar» manda estado y vencimiento; sin fecha pide elegirla', () => {
    expect(pedidoCompra({ ...lleno(), pago: { estado: 'PENDIENTE', vence: '2027-01-05' } })).toMatchObject({
      ok: true,
      pedido: { pago: { estado: 'PENDIENTE', vence: '2027-01-05' } },
    })
    expect(pedidoCompra({ ...lleno(), pago: { estado: 'PENDIENTE', vence: '' } })).toEqual({ ok: false, error: 'Elegí cuándo vence el pago.' })
    // «Ya la pagué» no manda una fecha que haya quedado tipeada.
    expect(pedidoCompra({ ...lleno(), pago: { estado: 'PAGADA', vence: '2027-01-05' } })).toMatchObject({ ok: true, pedido: { pago: { estado: 'PAGADA' } } })
  })

  it('el borrador vacío no trae pedido', () => {
    expect(vacio().pedidoId).toBeNull()
  })

  it('número vacío va en null; al confirmar mantiene la clave', () => {
    expect(pedidoCompra({ ...lleno(), numero: '  ' }, true)).toMatchObject({
      ok: true,
      pedido: { clave_solicitud: 'clave-1', numero_comprobante: null, aceptar_numero_repetido: true },
    })
  })

  it.each([
    ['sin proveedor', { proveedorId: null }],
    ['sin fecha', { fecha: '' }],
    ['sin líneas', { lineas: [] }],
  ])('rechaza %s', (_n, cambio) => {
    expect(pedidoCompra({ ...lleno(), ...cambio }).ok).toBe(false)
  })
})

// RN-15: en compras la lectura llena un campo de código; nunca va al ticket.
describe('destinoLectura (RN-15)', () => {
  it.each([
    ['nueva', false, false, 'codigo_compra'],
    ['nueva', true, false, 'alta_producto'],
    ['nueva', false, true, 'ignorar'],
    ['compras', false, false, 'ignorar'],
    ['proveedores', false, false, 'ignorar'],
  ] as const)('%s alta=%s confirmación=%s → %s', (pestana, altaAbierta, confirmacionAbierta, destino) => {
    expect(destinoLectura({ pestana, altaAbierta, confirmacionAbierta })).toBe(destino)
  })

  // T-PC5-09, tanda 1: en #/compras/boleta no hay campo de código; solo «Elegir producto» y «+ Nuevo producto» reciben la lectura.
  it.each([
    [false, false, 'ignorar'],
    [true, false, 'buscar_boleta'],
    [false, true, 'alta_producto'],
    [true, true, 'alta_producto'],
  ] as const)('boleta elegirProducto=%s alta=%s → %s', (elegirProductoAbierto, altaAbierta, destino) => {
    expect(destinoLectura({ pestana: 'boleta', altaAbierta, confirmacionAbierta: false, elegirProductoAbierto })).toBe(destino)
  })

  it('boleta sin el dato de «Elegir producto» ignora la lectura', () => {
    expect(destinoLectura({ pestana: 'boleta', altaAbierta: false, confirmacionAbierta: false })).toBe('ignorar')
  })

  it('fuera de boleta, «Elegir producto» no cambia nada', () => {
    expect(destinoLectura({ pestana: 'nueva', altaAbierta: false, confirmacionAbierta: false, elegirProductoAbierto: true })).toBe('codigo_compra')
  })
})

// T-PC6-02, tanda 1: en #/compras/reposicion solo el buscador del borrador abierto recibe la lectura (RN-15).
describe('destinoLectura en reposicion (RN-15)', () => {
  it.each([
    [true, false, 'buscar_pedido'],
    [true, true, 'ignorar'],
    [false, false, 'ignorar'],
    [false, true, 'ignorar'],
  ] as const)('borradorAbierto=%s modalAbierto=%s → %s', (borradorAbierto, modalAbierto, destino) => {
    expect(destinoLectura({ pestana: 'reposicion', altaAbierta: false, confirmacionAbierta: false, borradorAbierto, modalAbierto })).toBe(destino)
  })

  it('sin los datos nuevos ignora la lectura', () => {
    expect(destinoLectura({ pestana: 'reposicion', altaAbierta: false, confirmacionAbierta: false })).toBe('ignorar')
  })

  it('un alta o una confirmación abiertas también cuentan como modal', () => {
    expect(destinoLectura({ pestana: 'reposicion', altaAbierta: true, confirmacionAbierta: false, borradorAbierto: true })).toBe('ignorar')
    expect(destinoLectura({ pestana: 'reposicion', altaAbierta: false, confirmacionAbierta: true, borradorAbierto: true })).toBe('ignorar')
  })

  it('el borrador abierto no cambia el destino en las otras pestañas', () => {
    expect(destinoLectura({ pestana: 'nueva', altaAbierta: false, confirmacionAbierta: false, borradorAbierto: true })).toBe('codigo_compra')
    expect(destinoLectura({ pestana: 'compras', altaAbierta: false, confirmacionAbierta: false, borradorAbierto: true })).toBe('ignorar')
    expect(destinoLectura({ pestana: 'proveedores', altaAbierta: false, confirmacionAbierta: false, borradorAbierto: true })).toBe('ignorar')
  })
})

// RF-65: con la misma clave el backend devuelve la compra anterior; hay que
// compararla entera, no solo el total.
describe('esLaMismaCompra (RF-65)', () => {
  const linea = (productoId: number, cantidadMilesimas: number, costo: number, unidadesPorPack = 1) => ({
    productoId,
    descripcion: `P${productoId}`,
    modo: 'UNIDAD' as const,
    cantidadMilesimas,
    costoUnitarioCentavos: costo,
    unidadesPorPack,
    packs: null,
    costoPackCentavos: null,
  })
  const borrador = {
    claveSolicitud: 'k',
    proveedorId: 7,
    fecha: '2026-11-30',
    numero: ' A-1 ',
    pedidoId: null,
    lineas: [linea(1, 1000, 2000), linea(2, 2000, 500)],
    descuento: '',
    impuestos: impuestosPorDefecto(),
    pago: { estado: 'PAGADA' as const, vence: '' },
  }
  const item = (productoId: number, cantidadMilesimas: number, costo: number, unidadesPorPack = 1) => ({
    productoId,
    descripcion: `Nombre guardado ${productoId}`,
    cantidadMilesimas,
    unidadesPorPack,
    costoUnitarioCentavos: costo,
  })
  const compra = {
    id: 1,
    proveedorId: 7,
    fecha: '2026-11-30',
    numeroComprobante: 'A-1',
    totalCentavos: 3000,
    pedidoId: null,
    items: [item(1, 1000, 2000), item(2, 2000, 500)],
  }

  it('igual, aunque cambien el orden, la descripción o los espacios del número', () => {
    expect(esLaMismaCompra(borrador, compra)).toBe(true)
    expect(esLaMismaCompra(borrador, { ...compra, items: [...compra.items].reverse() })).toBe(true)
    expect(esLaMismaCompra({ ...borrador, numero: '  ' }, { ...compra, numeroComprobante: null })).toBe(true)
  })

  it('RF-90: pedido_id va en el cuerpo (null sin pedido) y esLaMismaCompra no lo mira: puede haber cambiado (CP-97)', () => {
    const conPedido = { ...borrador, pedidoId: 36 }
    expect(pedidoCompra({ ...conPedido, lineas: [{ ...borrador.lineas[0], modo: 'UNIDAD' }] })).toMatchObject({ ok: true, pedido: { pedido_id: 36 } })
    expect(esLaMismaCompra(conPedido, { ...compra, pedidoId: 36 })).toBe(true)
    // Se guardó con el 36, se perdió la respuesta y después se la pasó a otro pedido: el servidor devuelve el de ahora.
    expect(esLaMismaCompra(conPedido, { ...compra, pedidoId: 37 })).toBe(true)
    expect(esLaMismaCompra(conPedido, compra)).toBe(true)
    expect(esLaMismaCompra(borrador, { ...compra, pedidoId: 36 })).toBe(true)
  })

  it.each([
    ['proveedor', { proveedorId: 8 }],
    ['fecha', { fecha: '2026-11-29' }],
    ['número', { numeroComprobante: 'A-2' }],
    ['sin número', { numeroComprobante: null }],
    ['otro producto', { items: [item(1, 1000, 2000), item(3, 2000, 500)] }],
    ['menos ítems', { items: [item(1, 1000, 2000)] }],
    ['cantidad y costo con igual total', { items: [item(1, 2000, 1000), item(2, 2000, 500)] }],
    ['unidades por pack', { items: [item(1, 1000, 2000, 12), item(2, 2000, 500)] }],
  ])('distinta: %s', (_nombre, cambio) => {
    expect(esLaMismaCompra(borrador, { ...compra, ...cambio })).toBe(false)
  })
})

// RF-72, HU-20 (T-PC5-09, tanda 4): cuerpo de `revisar-costos` para la vista previa de la compra a mano.
describe('lineasRevision', () => {
  const lineaUnidad: LineaBorrador = {
    productoId: 5, descripcion: 'A', modo: 'UNIDAD', cantidadMilesimas: 2000, costoUnitarioCentavos: 115000, unidadesPorPack: 1, packs: null, costoPackCentavos: null,
  }
  const lineaPack: LineaBorrador = {
    productoId: 6, descripcion: 'B', modo: 'PACK', cantidadMilesimas: 16000, costoUnitarioCentavos: 120000, unidadesPorPack: 8, packs: 2, costoPackCentavos: 960000,
  }
  it('PACK usa el costo unitario y no el del pack', () => {
    const b: Borrador = { ...borradorVacio('k', '2026-12-17'), lineas: [lineaUnidad, lineaPack] }
    expect(lineasRevision(b)).toEqual([
      { productoId: 5, costoUnitarioCentavos: 115000 },
      { productoId: 6, costoUnitarioCentavos: 120000 },
    ])
  })
  it('sin líneas no se pide nada', () => {
    expect(lineasRevision(borradorVacio('k', '2026-12-17'))).toBeNull()
  })
  it('con más de 200 líneas no se pide (el backend acepta de 1 a 200)', () => {
    const b: Borrador = { ...borradorVacio('k', '2026-12-17'), lineas: Array.from({ length: 201 }, (_, i) => ({ ...lineaUnidad, productoId: i + 1 })) }
    expect(lineasRevision(b)).toBeNull()
  })
})
