// T-AND2-04. RF-95 RF-03 RN-20 RN-28 CP-123 @AND-2: leer un código, armar la venta y lo que falta del pago, sin conexión.
import { describe, expect, it } from 'vitest'
import type { Copia, CuentaCopia, ProductoCopia } from './copia'
import type { Renglon } from './ofertas'
import { armarVenta, cuentasPara, faltaEnPago, leerCodigo, quedaDe, resumenDe, type Pago, type VentaGuardada } from './ventaSinSistema'

const producto = (p: Partial<ProductoCopia> & { id: number }): ProductoCopia => ({
  nombre: `Producto ${p.id}`,
  marca: null,
  tipo: 'NORMAL',
  categoria_id: 1,
  codigo_generico: null,
  plu: null,
  precio_centavos: 100_000,
  codigos: [],
  ...p,
})
const YERBA = producto({ id: 1, codigos: [{ codigo: '7790387000129', unidades_por_pack: 1, precio_pack_centavos: null }] })
const JAMON = producto({ id: 2, tipo: 'PESABLE', plu: 101, categoria_id: 2, precio_centavos: 1_490_000 })
const PAN = producto({ id: 3, tipo: 'PRECIO_LIBRE', codigo_generico: '02', precio_centavos: null })
const cuenta = (id: number, rubro_id: number | null, tarjeta = true): CuentaCopia => ({ id, nombre: `Cuenta ${id}`, rubro_id, transferencia: true, qr: false, tarjeta })

const COPIA: Copia = {
  meta: { version: 2, cursor: null, rol: 'CAJERO', cuando: 1000, entera: 1000 },
  productos: new Map([YERBA, JAMON, PAN].map((p) => [p.id, p])),
  partes: {
    rubros: [],
    categorias: [
      { id: 1, nombre: 'Almacén', rubro_id: 10 },
      { id: 2, nombre: 'Fiambres', rubro_id: 20 },
    ],
    proveedores: [],
    ofertas: [],
    cuentas: [cuenta(5, 10), cuenta(6, null), cuenta(7, 20), cuenta(8, 20, false)],
    clientes: [],
    vendedores: [],
    comoVende: { fiado: true, controlarLotes: false, agrupar: true, balanza: { prefijos: ['20'], plu_digitos: 5, valor: 'importe', valor_digitos: 5, decimales: 0 } },
  },
}
const conBalanza = (b: object): Copia => ({ ...COPIA, partes: { ...COPIA.partes, comoVende: { ...COPIA.partes.comoVende!, balanza: { ...COPIA.partes.comoVende!.balanza!, ...b } } } })

/** El EAN-13 con su verificador. */
function ean(doce: string): string {
  const s = [...doce].reduce((t, d, i) => t + Number(d) * (i % 2 === 1 ? 3 : 1), 0)
  return doce + ((10 - (s % 10)) % 10)
}

const renglon = (r: Partial<Renglon>): Renglon => ({
  tipo: 'PRODUCTO',
  producto_id: 1,
  oferta_id: null,
  ajusta_a: null,
  descripcion: 'Yerba',
  cantidad_milesimas: 1000,
  unidades_por_pack: 1,
  precio_unitario_centavos: 100_000,
  importe_centavos: 100_000,
  por_importe: false,
  ...r,
})

const venta = (pago: Pago, op: { clave?: string; hora?: string; total?: number } = {}): VentaGuardada =>
  armarVenta({
    clave: op.clave ?? 'k-1',
    hora: new Date(op.hora ?? '2026-12-30T13:24:00.000Z'),
    vendedor: { id: 4, nombre: 'Marta', sinComprobar: true },
    renglones: [renglon({})],
    totalCentavos: op.total ?? 100_000,
    pago,
  })

describe('leer un código (RN-20)', () => {
  it('con el lector, solo códigos de barras; a mano, también genérico y PLU', () => {
    expect(leerCodigo(COPIA, ['7790387000129'], 'lector')).toMatchObject({ tipo: 'producto', producto: { id: 1 }, codigo: { codigo: '7790387000129' } })
    expect(leerCodigo(COPIA, ['101'], 'lector')).toEqual({ tipo: 'no_esta' })
    expect(leerCodigo(COPIA, ['101'], 'teclado')).toMatchObject({ tipo: 'producto', producto: { id: 2 } })
    expect(leerCodigo(COPIA, ['02'], 'teclado')).toMatchObject({ tipo: 'producto', producto: { id: 3 } })
    expect(leerCodigo(COPIA, ['9'], 'teclado')).toEqual({ tipo: 'no_esta' })
  })
  it('RF-03: la etiqueta de la balanza trae el importe o el peso', () => {
    // 20 + PLU 00101 + 04246 pesos
    expect(leerCodigo(COPIA, [ean('200010104246')], 'lector')).toMatchObject({ tipo: 'pesado', producto: { id: 2 }, importeCentavos: 424_600 })
    expect(leerCodigo(conBalanza({ valor: 'peso', decimales: 3 }), [ean('200010100285')], 'lector')).toMatchObject({ tipo: 'pesado', gramos: 285 })
    expect(leerCodigo(conBalanza({ valor: 'peso', decimales: 2 }), [ean('200010100028')], 'lector')).toMatchObject({ gramos: 280 })
  })
  it('una etiqueta mal leída, sin valor o de un PLU que no está no suma nada', () => {
    const buena = ean('200010104246')
    const mala = buena.slice(0, 12) + ((Number(buena[12]) + 1) % 10)
    expect(leerCodigo(COPIA, [mala], 'lector')).toMatchObject({ tipo: 'error', mensaje: expect.stringContaining('no se leyó bien') })
    expect(leerCodigo(COPIA, [ean('200010100000')], 'lector')).toMatchObject({ tipo: 'error', mensaje: 'La etiqueta de la balanza no trae el valor.' })
    expect(leerCodigo(COPIA, [ean('200010204246')], 'lector')).toMatchObject({ tipo: 'error', mensaje: 'No hay un producto con el PLU 102.' })
    // Escrita a mano no es una etiqueta, y sin formato tampoco.
    expect(leerCodigo(COPIA, [buena], 'teclado')).toEqual({ tipo: 'no_esta' })
    expect(leerCodigo({ ...COPIA, partes: { ...COPIA.partes, comoVende: null } }, [buena], 'lector')).toEqual({ tipo: 'no_esta' })
  })
  it('un producto con ese código exacto le gana a la etiqueta', () => {
    const codigo = ean('200010104246')
    const c = { ...COPIA, productos: new Map([...COPIA.productos, [9, producto({ id: 9, codigos: [{ codigo, unidades_por_pack: 1, precio_pack_centavos: null }] })]]) }
    expect(leerCodigo(c, [codigo], 'lector')).toMatchObject({ tipo: 'producto', producto: { id: 9 } })
  })
})

describe('el pago', () => {
  const cta = cuenta(5, 10)
  it('dice qué falta con las mismas reglas que la caja', () => {
    const falta = (p: Pago) => faltaEnPago(p, 100_000)
    expect(falta({ medio: 'EFECTIVO', recibidoCentavos: 99_999 })).toBe('El efectivo no alcanza.')
    expect(falta({ medio: 'EFECTIVO', recibidoCentavos: 100_000 })).toBeNull()
    expect(falta({ medio: 'TRANSFERENCIA' })).not.toBeNull()
    expect(falta({ medio: 'QR', cuenta: cta })).toBeNull()
    expect(falta({ medio: 'FIADO' })).not.toBeNull()
    expect(falta({ medio: 'TARJETA', cuenta: cta })).not.toBeNull()
    expect(falta({ medio: 'TARJETA', cuenta: cta, marca: 'Visa' })).toBeNull()
    expect(falta({ medio: 'TARJETA', cuenta: cta, marca: 'Visa', lote: '12' })).toBe('Falta el cupón.')
    expect(falta({ medio: 'TARJETA', cuenta: cta, marca: 'Visa', cupon: '12', lote: ' ' })).toBe('Falta el lote.')
  })
  it('la venta lleva solo lo del medio elegido', () => {
    const todo = { recibidoCentavos: 200_000, cuenta: cta, marca: 'Visa', lote: ' 7 ', cupon: '', cliente: { id: 8, nombre: 'Rosa', queda_centavos: null } }
    const nada = { recibido_centavos: null, cuenta_cobro_id: null, marca: null, cuotas: null, lote: null, cupon: null, cliente_id: null }
    expect(venta({ medio: 'EFECTIVO', ...todo }).lote).toMatchObject({ ...nada, recibido_centavos: 200_000, usuario_id: 4, sin_comprobar: true, hora: '2026-12-30T13:24:00.000Z' })
    expect(venta({ medio: 'TRANSFERENCIA', ...todo })).toMatchObject({ lote: { ...nada, cuenta_cobro_id: 5 }, cuenta: 'Cuenta 5', cliente: null })
    expect(venta({ medio: 'TARJETA', ...todo }).lote).toMatchObject({ ...nada, cuenta_cobro_id: 5, marca: 'Visa', cuotas: 1, lote: '7' })
    expect(venta({ medio: 'FIADO', ...todo })).toMatchObject({ lote: { ...nada, cliente_id: 8 }, cliente: 'Rosa', cuenta: null })
  })
  // RF-53: el recargo en cuotas lo decide el Dueño en la PC: sin sistema va en 1.
  it('RN-16: primero la cuenta del rubro que más pesa en el ticket', () => {
    const r = [renglon({}), renglon({ producto_id: 2, importe_centavos: 300_000 })]
    expect(cuentasPara(COPIA, 'TARJETA', r).map((c) => c.id)).toEqual([7, 6, 5])
    expect(cuentasPara(COPIA, 'TRANSFERENCIA', [renglon({})]).map((c) => c.id)).toEqual([5, 6, 7, 8])
    expect(cuentasPara(COPIA, 'QR', r)).toEqual([])
    expect(cuentasPara(COPIA, 'EFECTIVO', r)).toEqual([])
  })
})

describe('lo guardado', () => {
  it('resume cantidad, horas y total por medio', () => {
    const l = [venta({ medio: 'EFECTIVO' }, { total: 1_567_650 }), venta({ medio: 'QR' }, { hora: '2026-12-30T12:12:00.000Z', total: 190_000 }), venta({ medio: 'EFECTIVO' }, { hora: '2026-12-30T12:40:00.000Z', total: 372_350 })]
    expect(resumenDe(l)).toEqual({
      cantidad: 3,
      totalCentavos: 2_130_000,
      desde: '2026-12-30T12:12:00.000Z',
      hasta: '2026-12-30T13:24:00.000Z',
      medios: [
        { medio: 'EFECTIVO', cantidad: 2, totalCentavos: 1_940_000 },
        { medio: 'QR', cantidad: 1, totalCentavos: 190_000 },
      ],
    })
  })
  it('CP-123: lo que le queda al cliente cuenta lo ya fiado en este celular', () => {
    const rosa = { id: 8, nombre: 'Rosa', queda_centavos: 200_000 }
    const fiado = venta({ medio: 'FIADO', cliente: rosa }, { total: 150_000 })
    expect(quedaDe(rosa, [])).toBe(200_000)
    expect(quedaDe(rosa, [fiado])).toBe(50_000)
    expect(quedaDe(rosa, [fiado, fiado])).toBe(0)
    expect(quedaDe(rosa, [{ ...fiado, por_error: true }])).toBe(200_000)
    expect(quedaDe({ ...rosa, queda_centavos: null }, [fiado])).toBeNull()
  })
})
