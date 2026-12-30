// T-AND2-01, RF-24 RF-95 CP-105: lo puro de la copia de datos.
import { describe, expect, it } from 'vitest'
import { aplicar, buscar, controlDa, fichaDe, ofertaDe, paraRol, porCodigo, sugeridoDe, type CatalogoBajado, type OfertaCopia, type ProductoCopia } from './copia'

const producto = (id: number, extra: Partial<ProductoCopia> = {}): ProductoCopia => ({
  id,
  nombre: `Producto ${id}`,
  marca: null,
  tipo: 'NORMAL',
  categoria_id: 1,
  codigo_generico: null,
  plu: null,
  precio_centavos: 100_000,
  codigos: [],
  ...extra,
})
const YERBA = producto(1, { nombre: 'Yerba Playadito 1 kg', marca: 'Playadito', precio_centavos: 485_000, costo_centavos: 362_000, proveedor_id: 9, codigos: [{ codigo: '7790387000129', unidades_por_pack: 1, precio_pack_centavos: null }] })
const JAMON = producto(2, { nombre: 'Jamón cocido', tipo: 'PESABLE', plu: 101, precio_centavos: 1_200_000 })
const bajado = (extra: Partial<CatalogoBajado> = {}): CatalogoBajado => ({
  cursor: 'c1',
  completa: true,
  productos: [YERBA, JAMON],
  borrados: [],
  rubros: [{ id: 5, nombre: 'Almacén' }],
  categorias: [{ id: 1, nombre: 'Infusiones', rubro_id: 5 }],
  proveedores: [{ id: 9, nombre: 'Maxiconsumo' }],
  control: { productos: 2, codigos: 1, suma_precios_centavos: 1_685_000 },
  ...extra,
})
const oferta = (extra: Partial<OfertaCopia>): OfertaCopia => ({
  id: 1,
  titulo: 'x',
  tipo: 'PRECIO',
  precio_centavos: 450_000,
  cantidad_minima: 0,
  descuento_centavos: 0,
  descuento_pb: 0,
  vigencia_desde: '2026-12-28T03:00:00.000Z',
  vigencia_hasta: '2027-01-05T02:59:59.000Z',
  dias_semana: [],
  items: [{ producto_id: 1, cantidad_milesimas: 1000, rol: 'ITEM' }],
  ...extra,
})
const otras = { ofertas: [], cuentas: [{ id: 1, nombre: 'MP', rubro_id: null, transferencia: true, qr: false, tarjeta: false }], clientes: [{ id: 3, nombre: 'Marta', queda_centavos: null }], vendedores: [{ id: 2, nombre: 'Ana', rol: 'CAJERO' as const }], comoVende: { fiado: true, controlarLotes: false, agrupar: true, balanza: null } }
const DUENO = aplicar(null, bajado(), otras, 'DUENO', 1000)
// Miércoles 30/12/2026, 15:00 en Buenos Aires.
const AHORA = new Date('2026-12-30T18:00:00Z')

describe('aplicar lo que cambió', () => {
  it('una diferencia cambia lo que vino, saca lo dado de baja y deja el resto', () => {
    const c = aplicar(DUENO, bajado({ cursor: 'c2', completa: false, productos: [{ ...YERBA, precio_centavos: 499_000 }], borrados: [2] }), otras, 'DUENO', 2000)
    expect([...c.productos.keys()]).toEqual([1])
    expect(c.productos.get(1)?.precio_centavos).toBe(499_000)
    expect(c.meta).toMatchObject({ cursor: 'c2', cuando: 2000 })
    expect(DUENO.productos.size).toBe(2)
  })
  it('una entera reemplaza a la anterior', () => {
    expect([...aplicar(DUENO, bajado({ productos: [producto(7)] }), otras, 'DUENO', 1).productos.keys()]).toEqual([7])
  })
  it('el control mira cantidad de productos, de códigos y suma de precios', () => {
    const bien = bajado().control
    expect(controlDa(DUENO, bien)).toBe(true)
    expect(controlDa(DUENO, { ...bien, productos: 3 })).toBe(false)
    expect(controlDa(DUENO, { ...bien, codigos: 2 })).toBe(false)
    expect(controlDa(DUENO, { ...bien, suma_precios_centavos: 1_685_001 })).toBe(false)
  })
})

describe('lo que no puede ver otra persona', () => {
  it('sale el Dueño: se van costos y proveedores, y la próxima baja todo', () => {
    for (const rol of [null, 'CAJERO'] as const) {
      const c = paraRol(DUENO, rol)
      expect(JSON.stringify([...c.productos.values()])).not.toMatch(/costo|proveedor/)
      expect(c.partes.proveedores).toEqual([])
      expect(c.partes.clientes).toHaveLength(1)
      expect(c.meta).toMatchObject({ cursor: null, rol: 'CAJERO', cuando: 1000 })
    }
    expect(DUENO.productos.get(1)?.costo_centavos).toBe(362_000)
  })
  it('el Encargado no se queda con clientes ni cuentas', () => {
    const c = paraRol(DUENO, 'ENCARGADO')
    expect(c.partes.clientes).toEqual([])
    expect(c.partes.cuentas).toEqual([])
    expect(c.partes).toMatchObject({ vendedores: [], comoVende: null })
    expect(c.productos.get(1)).not.toHaveProperty('costo_centavos')
  })
  it('la misma persona, o un Cajero que sale, no cambia nada', () => {
    expect(paraRol(DUENO, 'DUENO')).toBe(DUENO)
    const cajero = paraRol(DUENO, 'CAJERO')
    expect(paraRol(cajero, null)).toBe(cajero)
  })
})

describe('consultar', () => {
  it('busca por palabras sin tildes, por marca y por el principio del código', () => {
    const nombres = (t: string) => buscar(DUENO, t).map((r) => r.nombre)
    expect(nombres('JAMON coc')).toEqual(['Jamón cocido'])
    expect(nombres('playadito yerba')).toEqual(['Yerba Playadito 1 kg'])
    expect(nombres('7790387')).toEqual(['Yerba Playadito 1 kg'])
    expect(nombres('101')).toEqual(['Jamón cocido'])
    expect(nombres('fideos')).toEqual([])
    expect(buscar(DUENO, '')).toEqual([
      { id: 2, nombre: 'Jamón cocido', detalle: '101 · Almacén', precio: '$12.000,00 el kilo', deCopia: new Date(1000) },
      { id: 1, nombre: 'Yerba Playadito 1 kg', detalle: '7790387000129 · Almacén', precio: '$4.850,00', deCopia: new Date(1000) },
    ])
  })
  it('el lector solo mira códigos de barras; a mano, también el PLU (RN-20)', () => {
    expect(porCodigo(DUENO, ['x', '7790387000129'], 'lector')).toEqual({ id: 1, nombre: 'Yerba Playadito 1 kg', codigo: '7790387000129' })
    expect(porCodigo(DUENO, ['101'], 'lector')).toBeNull()
    expect(porCodigo(DUENO, ['101'], 'teclado')?.id).toBe(2)
  })
  it('la ficha trae cuántas unidades son de cada código (RF-42)', () => {
    const conPack = producto(1, { codigos: [{ codigo: '779', unidades_por_pack: 1, precio_pack_centavos: null }, { codigo: '1779', unidades_por_pack: 12, precio_pack_centavos: null }] })
    const c = { ...DUENO, productos: new Map([[1, conPack]]) }
    expect(fichaDe(c, 1, true, AHORA)?.packs).toEqual({ '779': 1, '1779': 12 })
  })
  it('la ficha dice de cuándo es, y el costo solo con permiso', () => {
    expect(fichaDe(DUENO, 1, true, AHORA)).toMatchObject({ precio: 485_000, costo: 362_000, conGanancia: true, proveedor: 'Maxiconsumo', rubro: 'Almacén', deCopia: new Date(1000) })
    expect(fichaDe(DUENO, 1, false, AHORA)).toMatchObject({ costo: null, conGanancia: false, proveedor: null, stock: null })
    expect(fichaDe(DUENO, 99, true, AHORA)).toBeNull()
  })
})

describe('la oferta de hoy', () => {
  const con = (...ofertas: Partial<OfertaCopia>[]) => ofertaDe({ ...DUENO, partes: { ...DUENO.partes, ofertas: ofertas.map(oferta) } }, YERBA, AHORA)
  it('precio, la más barata; nunca una que no baja', () => {
    expect(con({})).toBe('$4.500,00')
    expect(con({}, { id: 2, precio_centavos: 440_000 })).toBe('$4.400,00')
    expect(con({ precio_centavos: 485_000 })).toBe('Ninguna vigente')
  })
  it('por cantidad solo si le gana al precio de hoy', () => {
    const dos = { id: 3, tipo: 'CANTIDAD' as const, cantidad_minima: 2, precio_centavos: 900_000 }
    expect(con(dos)).toBe('2 × $9.000,00')
    expect(con({ precio_centavos: 450_000 }, dos)).toBe('$4.500,00')
  })
  it('entre dos por cantidad, la que deja la unidad más barata; empatadas, la que empezó última (como la PC)', () => {
    const cant = (id: number, minima: number, precio: number, desde = '2026-12-28T03:00:00.000Z') => ({ id, tipo: 'CANTIDAD' as const, cantidad_minima: minima, precio_centavos: precio, vigencia_desde: desde })
    expect(con(cant(3, 4, 1_500_000), cant(9, 2, 800_000))).toBe('4 × $15.000,00')
    expect(con(cant(1, 2, 800_000, '2026-12-20T03:00:00.000Z'), cant(2, 4, 1_600_000, '2026-12-01T03:00:00.000Z'))).toBe('2 × $8.000,00')
    expect(con(cant(1, 2, 800_000), cant(2, 4, 1_600_000))).toBe('4 × $16.000,00')
    expect(con(cant(1, 1, 300_000))).toBe('Ninguna vigente')
  })
  it('un pack, un precio libre y un pesable por cantidad no tienen; sin código no se dice nada (como la PC)', () => {
    const c = { ...DUENO, partes: { ...DUENO.partes, ofertas: [oferta({}), oferta({ id: 2, tipo: 'CANTIDAD', cantidad_minima: 2, precio_centavos: 800_000 })] } }
    const pack = { codigo: '1', unidades_por_pack: 6, precio_pack_centavos: null }
    expect(ofertaDe(c, { ...YERBA, codigos: [pack] }, AHORA)).toBe('Ninguna vigente')
    expect(ofertaDe(c, { ...YERBA, codigos: [{ ...pack, unidades_por_pack: 1, precio_pack_centavos: 400_000 }] }, AHORA)).toBe('Ninguna vigente')
    expect(ofertaDe(c, { ...YERBA, tipo: 'PRECIO_LIBRE' }, AHORA)).toBe('Ninguna vigente')
    expect(ofertaDe(c, { ...YERBA, tipo: 'PESABLE' }, AHORA)).toBe('$4.500,00')
    expect(ofertaDe(c, { ...YERBA, codigos: [] }, AHORA)).toBeNull()
  })
  it('el domingo es el día 7', () => {
    const c = { ...DUENO, partes: { ...DUENO.partes, ofertas: [oferta({ dias_semana: [7] })] } }
    expect(ofertaDe(c, YERBA, new Date('2027-01-03T18:00:00Z'))).toBe('$4.500,00')
    expect(ofertaDe(c, YERBA, AHORA)).toBe('Ninguna vigente')
  })
  it('fuera de la vigencia o del día, no', () => {
    expect(con({ vigencia_desde: '2026-12-31T03:00:00.000Z' })).toBe('Ninguna vigente')
    expect(con({ vigencia_hasta: '2026-12-30T17:59:59.000Z' })).toBe('Ninguna vigente')
    expect(con({ dias_semana: [3] })).toBe('$4.500,00')
    expect(con({ dias_semana: [4] })).toBe('Ninguna vigente')
  })
  it('el día es el de Buenos Aires: a las 23 del miércoles todavía es miércoles', () => {
    const c = { ...DUENO, partes: { ...DUENO.partes, ofertas: [oferta({ dias_semana: [3] })] } }
    expect(ofertaDe(c, YERBA, new Date('2026-12-31T02:00:00Z'))).toBe('$4.500,00')
    expect(ofertaDe(c, YERBA, new Date('2026-12-31T03:30:00Z'))).toBe('Ninguna vigente')
  })
})

describe('la ganancia habitual (RF-42, HU-10)', () => {
  const con = aplicar(null, bajado({ categorias: [{ id: 1, nombre: 'Aceites', rubro_id: 5, margen_pb: 3500 }], redondeo_centavos: 5000 }), otras, 'DUENO', 1000)
  it('da el precio sugerido sin conexión', () => {
    expect(sugeridoDe(con, 200_000, 1)).toBe(270_000)
  })
  it('no inventa: sin la ganancia de esa categoría, sin redondeo o pasado del máximo', () => {
    expect(sugeridoDe(con, 200_000, 2)).toBeNull()
    expect(sugeridoDe(DUENO, 200_000, 1)).toBeNull()
    expect(sugeridoDe(con, 9_000_000_000, 1)).toBeNull()
  })
  it('se borra al entrar otra persona, junto con los costos (RF-95)', () => {
    for (const rol of ['CAJERO', 'ENCARGADO', null] as const) {
      const c = paraRol(con, rol)
      expect(JSON.stringify(c.partes)).not.toContain('margen')
      expect(c.partes.redondeo_centavos).toBeUndefined()
      expect(sugeridoDe(c, 200_000, 1)).toBeNull()
    }
  })
})
