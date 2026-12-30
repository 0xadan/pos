// RF-78, RF-94, RF-18, RN-27, CP-108 (T-AND2-03): la compra encargada vista desde la PC. Enteros, sin float.
import { describe, expect, it } from 'vitest'
import type { Respuesta, RenglonCompra } from '../celular/lib/compra'
import {
  cambioDePrecio,
  compraDeLoRespondido,
  crearClienteEncargo,
  datosDeEncargo,
  diferenciasConBoleta,
  estadoDeEncargo,
  mapearEncargo,
  motivoPC,
  pediste,
  rendicionPC,
  respuestaPC,
  type EncargoPC,
} from './encargo'

const crudo = {
  pedido_id: 9, proveedor_nombre: 'Maxiconsumo', comprador_id: 3, comprador_nombre: 'Ana', mandado_por: 'Carlos', mandado_en: '2026-12-30T12:15:00.000Z',
  incluye_costos: true, tope_centavos: 25_000_000, efectivo_centavos: 25_000_000, consultar_desde_pb: 1000, fotos_subidas: 1, estado: 'ENVIADO', respondidos: 1,
  gastado_centavos: 5_900_000, vuelto_centavos: 19_100_000, cierre: null, fotos: [{ id: 4, created_at: '2026-12-30T14:00:00.000Z' }],
  renglones: [
    { id: 1, producto_id: 11, descripcion: 'Aceite', tipo: 'NORMAL', rubro_nombre: 'Almacén', motivo: 'SE_ACABO', cantidad_milesimas: 24_000, unidades_por_bulto: 12, piezas: null, ultimo_costo_centavos: 241_000,
      respuesta: { resultado: 'LLEVADO', cantidad_milesimas: 24_000, unidades_por_bulto: 12, precio_bulto_centavos: 2_950_000, reemplazo_producto_id: null, reemplazo_nombre: null, anotada_en: '2026-12-30T13:24:00.000Z' } },
    { id: 2, producto_id: 12, descripcion: 'Yerba', tipo: 'NORMAL', rubro_nombre: 'Almacén', motivo: null, cantidad_milesimas: 30_000, unidades_por_bulto: 10, piezas: null, ultimo_costo_centavos: 362_000, respuesta: null },
  ],
}

const resp = (o: Partial<Respuesta> = {}): Respuesta => ({ resultado: 'LLEVADO', cantidad: 24_000, porBulto: 12, precioBulto: 2_950_000, reemplazo: null, hora: '2026-12-30T13:24:00.000Z', ...o })
const reng = (o: Partial<RenglonCompra> = {}): RenglonCompra => ({ id: 1, productoId: 11, nombre: 'Aceite', pesable: false, rubro: 'Almacén', motivo: null, cantidad: 24_000, porBulto: 12, piezas: null, ultimoCosto: 241_000, respuesta: resp(), ...o })
const enc = (renglones: RenglonCompra[], o: Partial<EncargoPC> = {}): EncargoPC => ({ ...mapearEncargo(crudo), renglones, ...o })

describe('mapearEncargo', () => {
  it('trae la cuenta, las hojas y cuándo respondió por última vez', () => {
    const e = mapearEncargo(crudo)
    expect(e).toMatchObject({ id: 9, comprador: 'Ana', gastado: 5_900_000, vuelto: 19_100_000, terminadaEn: null, terminada: false, respondidos: 1, ultimaRespuesta: '2026-12-30T13:24:00.000Z', hojas: [{ id: 4, sacadaEn: '2026-12-30T14:00:00.000Z' }] })
    expect(mapearEncargo({ ...crudo, cierre: { terminada_en: '2026-12-30T14:40:00.000Z', gastado_informado_centavos: 1 } })).toMatchObject({ terminada: true, terminadaEn: '2026-12-30T14:40:00.000Z' })
  })
  it('la última respuesta es la de hora más tarde, esté donde esté', () => {
    const [primero] = crudo.renglones
    const a = (anotada_en: string, id: number) => ({ ...primero!, id, respuesta: { ...primero!.respuesta!, anotada_en } })
    const horas = ['2026-12-30T13:00:00.000Z', '2026-12-30T15:00:00.000Z', '2026-12-30T14:00:00.000Z']
    expect(mapearEncargo({ ...crudo, renglones: horas.map(a) }).ultimaRespuesta).toBe(horas[1])
  })
})

describe('hoja: la foto para leer (RF-41)', () => {
  it('si la PC no la tiene, avisa en vez de mandar la respuesta de error a la IA', async () => {
    const c = crearClienteEncargo({ pedir: async () => undefined as never }, () => 'k', (async () => new Response('no', { status: 404 })) as typeof fetch)
    await expect(c.hoja(9, 4)).rejects.toMatchObject({ codigo: 'sin_foto' })
  })
})

describe('crearClienteEncargo (RF-78)', () => {
  const armar = (r: unknown) => {
    const pedidos: Array<{ metodo: string; ruta: string; cuerpo?: Record<string, unknown> }> = []
    let n = 0
    const api = { pedir: async <T,>(metodo: string, ruta: string, cuerpo?: unknown): Promise<T> => {
      pedidos.push({ metodo, ruta, cuerpo: cuerpo as Record<string, unknown> })
      return r as T
    } }
    return { pedidos, c: crearClienteEncargo(api, () => `k${++n}`) }
  }
  it('repite la clave con los mismos datos si no se supo si entró', async () => {
    const { pedidos, c } = armar(crudo)
    const d = { compradorId: 3, tope: 100, efectivo: 0, consultarDesde: 1000, conCostos: false }
    await c.encargar(9, d)
    expect(pedidos[0]).toEqual({ metodo: 'POST', ruta: '/api/pedidos/9/encargar', cuerpo: { comprador_id: 3, tope_centavos: 100, efectivo_centavos: 0, consultar_desde_pb: 1000, incluye_costos: false, clave_solicitud: 'k1' } })
    const falla = crearClienteEncargo({ pedir: async (_m, _r, cuerpo) => { claves.push((cuerpo as { clave_solicitud: string }).clave_solicitud); throw new Error('x') } }, () => `c${++k}`)
    const claves: string[] = []
    let k = 0
    for (let i = 0; i < 2; i++) await falla.encargar(9, d).catch(() => undefined)
    await falla.encargar(9, { ...d, tope: 200 }).catch(() => undefined)
    expect(claves).toEqual(['c1', 'c1', 'c2'])
  })
})

describe('datosDeEncargo: lo que se escribe en «Mandar la compra»', () => {
  const t = { compradorId: 3, tope: '250.000', efectivo: '', consultar: '10', conCostos: true }
  it('vacío en efectivo es cero', () => expect(datosDeEncargo(t)).toEqual({ ok: true, datos: { compradorId: 3, tope: 25_000_000, efectivo: 0, consultarDesde: 1000, conCostos: true } }))
  it.each([
    [{ compradorId: null }, 'quien', 'Elegí quién va a comprar.'],
    [{ tope: '0' }, 'tope', 'Poné un tope mayor que cero.'],
    [{ tope: '' }, 'tope', 'Poné un tope mayor que cero.'],
    [{ efectivo: 'x' }, 'efectivo', 'Ese importe no es válido.'],
    [{ consultar: '0' }, 'consultar', 'El porcentaje va de 1 a 100.'],
    [{ consultar: '101' }, 'consultar', 'El porcentaje va de 1 a 100.'],
    [{ consultar: '' }, 'consultar', 'El porcentaje va de 1 a 100.'],
  ] as const)('%o → %s', (cambio, campo, error) => expect(datosDeEncargo({ ...t, ...cambio })).toEqual({ ok: false, campo, error }))
  it.each([['1', 100], ['100', 10_000]])('el porcentaje %s entra', (consultar, pb) => {
    expect(datosDeEncargo({ ...t, consultar })).toMatchObject({ ok: true, datos: { consultarDesde: pb } })
  })
})

describe('textos de la tabla', () => {
  it('motivo con ícono y palabra; sin motivo, nada', () => {
    expect([motivoPC('SE_ACABO')?.texto, motivoPC('QUEDA_POCO')?.texto, motivoPC('SE_VENDE')?.texto, motivoPC(null)]).toEqual(['Se acabó', 'Queda poco', 'Se vende', null])
  })
  it('lo pedido, en packs, unidades o kilos', () => {
    expect([pediste(reng()), pediste(reng({ cantidad: 6000, porBulto: 1 })), pediste(reng({ pesable: true, cantidad: 9000, porBulto: 1 })), pediste(reng({ pesable: true, cantidad: 9000, porBulto: 1, piezas: 2 }))]).toEqual(['2 packs', '6 u.', '9 kg', '2 piezas · 9 kg'])
  })
  it.each([
    [resp(), 'listo', 'Lo llevó'],
    [resp({ resultado: 'MENOS', cantidad: 12_000 }), 'atencion', 'Llevó menos: 1 pack'],
    [resp({ resultado: 'NO_HABIA', cantidad: 0, precioBulto: null }), 'apagado', 'No había'],
    [resp({ resultado: 'CARO', cantidad: 0 }), 'atencion', 'Estaba caro'],
    [resp({ resultado: 'REEMPLAZO', reemplazo: { id: 5, nombre: 'Otro' } }), 'info', 'Llevó otro'],
  ] as const)('respuesta %#', (r, tono, texto) => expect(respuestaPC(reng({ respuesta: r }))).toEqual({ tono, texto }))
  it('sin responder no tiene estado', () => expect(respuestaPC(reng({ respuesta: null }))).toBeNull())
  it('menos, en otro bulto, se cuenta con el que llevó', () => {
    expect(respuestaPC(reng({ respuesta: resp({ resultado: 'MENOS', cantidad: 12_000, porBulto: 6 }) }))?.texto).toBe('Llevó menos: 2 packs')
  })
  it('un pesable llevado con más kilos dice cuántos', () => {
    const kg = (cantidad: number) => respuestaPC(reng({ pesable: true, porBulto: 1, cantidad: 9000, respuesta: resp({ cantidad, porBulto: 1 }) }))?.texto
    expect([kg(9000), kg(10_250)]).toEqual(['Lo llevó', 'Llevó 10,25 kg'])
  })
})

describe('cambioDePrecio contra el último costo, truncado (HU-10)', () => {
  // Último costo del pack de 12: $2.410 × 12 = $28.920.
  it.each([
    [2_950_000, { texto: 'Subió 2 %', avisar: false }],
    [2_892_000, { texto: 'Igual', avisar: false }],
    [2_892_100, { texto: 'Subió menos de 1 %', avisar: false }],
    [3_181_200, { texto: 'Subió 10 %', avisar: true }],
    [3_181_199, { texto: 'Subió 9 %', avisar: false }],
    [2_313_600, { texto: 'Bajó 20 %', avisar: false }],
  ])('%i', (precioBulto, quiero) => expect(cambioDePrecio(reng({ respuesta: resp({ precioBulto }) }), 1000)).toEqual(quiero))
  it('sin costo, sin precio o con otro producto no compara', () => {
    expect(cambioDePrecio(reng({ ultimoCosto: null }), 1000)).toBeNull()
    expect(cambioDePrecio(reng({ respuesta: resp({ precioBulto: null }) }), 1000)).toBeNull()
    expect(cambioDePrecio(reng({ respuesta: resp({ resultado: 'REEMPLAZO', reemplazo: { id: 5, nombre: 'Otro' } }) }), 1000)).toBeNull()
  })
})

describe('estadoDeEncargo en la lista de pedidos', () => {
  const e = { compradorNombre: 'Ana', respondidos: 3, terminada: false, conCompra: false }
  it('en el celular, terminada sin boleta y con la compra cargada', () => {
    expect(estadoDeEncargo('ENVIADO', e, 5)).toEqual({ tono: 'info', texto: 'En el celular · 3 de 5' })
    expect(estadoDeEncargo('ENVIADO', { ...e, terminada: true }, 5)).toEqual({ tono: 'atencion', texto: 'Terminada · falta la boleta' })
    expect(estadoDeEncargo('ENVIADO', { ...e, terminada: true, conCompra: true }, 5)).toBeNull()
  })
  it('recibido, anulado o sin encargo: lo de siempre', () => {
    expect(estadoDeEncargo('RECIBIDO', e, 5)).toBeNull()
    expect(estadoDeEncargo('ANULADO', e, 5)).toBeNull()
    expect(estadoDeEncargo('ENVIADO', null, 5)).toBeNull()
  })
})

describe('rendicionPC (CP-108)', () => {
  const e = (efectivo: number, gastado: number, comprador = 'Ana') => enc([], { efectivo, gastado, vuelto: efectivo - gastado, comprador })
  it('devuelve, puso de su plata, justo o sin efectivo', () => {
    expect(rendicionPC(e(25_000_000, 24_185_000))).toEqual({ texto: 'Te devuelve', importe: 815_000 })
    expect(rendicionPC(e(100, 150))).toEqual({ texto: 'Puso de su plata', importe: 50 })
    expect(rendicionPC(e(100, 100))).toEqual({ texto: 'Te devuelve', importe: 0 })
    expect(rendicionPC(e(0, 150))).toBeNull()
  })
  it('si fue el mismo Dueño, no se debe nada', () => {
    expect(rendicionPC(e(100, 150, 'Carlos'))).toEqual({ texto: 'Pusiste de más', importe: 50 })
    expect(rendicionPC(e(150, 100, 'Carlos'))).toEqual({ texto: 'Te sobró', importe: 50 })
  })
})

describe('compraDeLoRespondido: «Llegó: cargar la compra»', () => {
  it('solo lo que se llevó, con el precio de hoy del pack entero y el producto que trajo', () => {
    const r = compraDeLoRespondido(enc([
      reng(),
      reng({ id: 2, productoId: 12, respuesta: resp({ resultado: 'NO_HABIA', cantidad: 0, precioBulto: null }) }),
      reng({ id: 3, productoId: 13, respuesta: resp({ resultado: 'CARO', cantidad: 0 }) }),
      reng({ id: 4, productoId: 14, respuesta: resp({ resultado: 'REEMPLAZO', cantidad: 1000, porBulto: 1, precioBulto: 1_120_000, reemplazo: { id: 55, nombre: 'Chango' } }) }),
      reng({ id: 5, productoId: 15, respuesta: null }),
    ]))
    expect(r).toEqual({
      renglones: [
        { productoId: 11, cantidadMilesimas: 24_000, unidadesPorPack: 12, costoPackCentavos: 2_950_000 },
        { productoId: 55, cantidadMilesimas: 1000, unidadesPorPack: 1, costoPackCentavos: 1_120_000 },
      ],
      sinResponder: 1,
      promediados: [],
    })
  })
  it('el reemplazo entra con el producto que trajo, no con el pedido', () => {
    const r = compraDeLoRespondido(enc([reng({ productoId: 14, respuesta: resp({ resultado: 'REEMPLAZO', reemplazo: { id: 55, nombre: 'Chango' } }) })]))
    expect(r.renglones.map((x) => x.productoId)).toEqual([55])
  })
  const uno = (o: Partial<Respuesta>, id = 1) => reng({ id, respuesta: resp(o) })
  const como = (productoId: number, id: number, o: Partial<Respuesta>) => reng({ id, productoId, respuesta: resp({ resultado: 'REEMPLAZO', reemplazo: { id: 11, nombre: 'Aceite' }, ...o }) })
  it('el mismo producto va siempre en un renglón: mismo precio, se suma y no avisa', () => {
    const r = compraDeLoRespondido(enc([reng(), como(12, 2, { cantidad: 12_000 })]))
    expect(r.renglones).toEqual([{ productoId: 11, cantidadMilesimas: 36_000, unidadesPorPack: 12, costoPackCentavos: 2_950_000 }])
    expect(r.promediados).toEqual([])
  })
  it('mismo bulto a dos precios: el promedio ponderado, y lo nombra', () => {
    const r = compraDeLoRespondido(enc([uno({ cantidad: 10_000, porBulto: 1, precioBulto: 10_000 }), uno({ cantidad: 10_000, porBulto: 1, precioBulto: 12_000 }, 2)]))
    expect(r.renglones).toEqual([{ productoId: 11, cantidadMilesimas: 20_000, unidadesPorPack: 1, costoPackCentavos: 11_000 }])
    expect(r.promediados).toEqual(['Aceite'])
  })
  it('mismo bulto de 12, pesa lo que se llevó de cada precio y la mitad sube', () => {
    // (2 packs × 1.000 + 1 pack × 1.001) / 3 = 1.000,33…
    const r = compraDeLoRespondido(enc([uno({ cantidad: 24_000, precioBulto: 1000 }), uno({ cantidad: 12_000, precioBulto: 1001 }, 2)]))
    expect(r.renglones).toEqual([{ productoId: 11, cantidadMilesimas: 36_000, unidadesPorPack: 12, costoPackCentavos: 1000 }])
    const mitad = compraDeLoRespondido(enc([uno({ cantidad: 12_000, precioBulto: 1000 }), uno({ cantidad: 12_000, precioBulto: 1001 }, 2)]))
    expect(mitad.renglones[0]!.costoPackCentavos).toBe(1001)
  })
  it('bultos distintos: por unidad, importe total sobre cantidad', () => {
    // 1 pack de 12 a $120 y 6 sueltas a $13: $198 / 18 = $11.
    const r = compraDeLoRespondido(enc([uno({ cantidad: 12_000, precioBulto: 12_000 }), uno({ cantidad: 6000, porBulto: 1, precioBulto: 1300 }, 2)]))
    expect(r.renglones).toEqual([{ productoId: 11, cantidadMilesimas: 18_000, unidadesPorPack: 1, costoPackCentavos: 1100 }])
    expect(r.promediados).toEqual(['Aceite'])
  })
  it('bultos distintos al mismo precio por unidad: se juntan sin avisar', () => {
    const r = compraDeLoRespondido(enc([uno({ cantidad: 12_000, precioBulto: 12_000 }), uno({ cantidad: 6000, porBulto: 1, precioBulto: 1000 }, 2)]))
    expect(r.renglones).toEqual([{ productoId: 11, cantidadMilesimas: 18_000, unidadesPorPack: 1, costoPackCentavos: 1000 }])
    expect(r.promediados).toEqual([])
  })
})

describe('diferenciasConBoleta (RF-78, RF-41)', () => {
  const l = (productoId: number, cantidadMilesimas: number, costoUnitarioCentavos: number, nombre = 'Aceite') => ({ productoId, nombre, cantidadMilesimas, costoUnitarioCentavos })
  it('igual, también con el centavo que se pierde al dividir el pack', () => {
    // $29.500 / 12 = $2.458,33…
    expect(diferenciasConBoleta(enc([reng()]), [l(11, 24_000, 245_833)])).toEqual([])
  })
  it('cantidad, precio, falta y sobra', () => {
    const e = enc([
      reng(),
      reng({ id: 2, productoId: 12, nombre: 'Sprite', respuesta: resp({ cantidad: 6000, porBulto: 1, precioBulto: 115_000 }) }),
      reng({ id: 3, productoId: 13, respuesta: resp({ resultado: 'REEMPLAZO', reemplazo: { id: 55, nombre: 'Chango' } }) }),
      reng({ id: 4, productoId: 14, nombre: 'Fideos', respuesta: resp({ resultado: 'NO_HABIA', cantidad: 0, precioBulto: null }) }),
    ])
    expect(diferenciasConBoleta(e, [l(11, 12_000, 245_833), l(12, 6000, 121_000, 'Sprite'), l(14, 1000, 100, 'Fideos')])).toEqual([
      { producto: 'Aceite', texto: 'anotó 24 u. y la boleta dice 12 u.' },
      { producto: 'Sprite', texto: 'anotó $1.150 cada uno y la boleta dice $1.210.' },
      { producto: 'Chango', texto: 'lo llevó y no está en esta boleta.' },
      { producto: 'Fideos', texto: 'está en la boleta y no anotó que lo llevó.' },
    ])
  })
  it('hasta un centavo no es diferencia; con dos, sí', () => {
    expect(diferenciasConBoleta(enc([reng()]), [l(11, 24_000, 245_834)])).toEqual([])
    expect(diferenciasConBoleta(enc([reng()]), [l(11, 24_000, 245_835)])).toHaveLength(1)
  })
  it('anotado a dos precios: coincidir con cualquiera no es diferencia', () => {
    const e = enc([
      reng({ cantidad: 10_000, respuesta: resp({ cantidad: 10_000, porBulto: 1, precioBulto: 10_000 }) }),
      reng({ id: 2, respuesta: resp({ cantidad: 10_000, porBulto: 1, precioBulto: 12_000 }) }),
    ])
    expect(diferenciasConBoleta(e, [l(11, 20_000, 12_001)])).toEqual([])
    expect(diferenciasConBoleta(e, [l(11, 20_000, 10_000)])).toEqual([])
    expect(diferenciasConBoleta(e, [l(11, 20_000, 11_000)])).toHaveLength(1)
  })
  it('por kilo dice el kilo; dos renglones del mismo producto se suman', () => {
    const e = enc([reng({ pesable: true, porBulto: 1, cantidad: 9000, respuesta: resp({ cantidad: 9000, porBulto: 1, precioBulto: 980_000 }) })])
    expect(diferenciasConBoleta(e, [l(11, 4000, 980_000), l(11, 5000, 980_000)])).toEqual([])
    expect(diferenciasConBoleta(e, [l(11, 8500, 990_000)])).toEqual([
      { producto: 'Aceite', texto: 'anotó 9 kg y la boleta dice 8,5 kg.' },
      { producto: 'Aceite', texto: 'anotó $9.800 el kilo y la boleta dice $9.900.' },
    ])
  })
})
