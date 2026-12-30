// RF-78 RN-27 HU-10 CP-106 CP-108 (T-AND2-03): la cuenta de la compra encargada y lo que se anotó sin conexión. Los
// vectores de testdata/compras/encargo.json son los mismos que verifica Go (catalogo/dominio/encargo_test.go).
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { importeDeBultos } from '../../lib/dinero'
import type { Anotacion, DatosAnotacion, TipoAnotacion } from './anotaciones'
import { combinar, gastado, olvidarAnotacion, rendicion, respondidos, sinResponder, textoRespuesta, aplicarAnotacion, leerCompra, loLlevado, otroPeso, resultadoPorPeso, type CompraCruda, textoAumento, textoAvisarle, textoCantidad, textoOferta, aumento, enlaceWhatsApp, importeDe, type Compra, type RenglonCompra, type Respuesta } from './compra'

interface Vectores {
  renglones: { nombre: string; precio_bulto_centavos: number; unidades_por_bulto: number; cantidad_milesimas: number; importe_centavos: number }[]
  aumentos: { nombre: string; precio_bulto_centavos: number; unidades_por_bulto: number; ultimo_costo_centavos: number; consultar_desde_pb: number; variacion_pb: number; consultar: boolean }[]
}
const v = JSON.parse(readFileSync(new URL('../../../../testdata/compras/encargo.json', import.meta.url), 'utf8')) as Vectores

const renglon = (id: number, mas: Partial<RenglonCompra> = {}): RenglonCompra => ({
  id, productoId: id * 10, nombre: `Producto ${id}`, pesable: false, rubro: 'Almacén', motivo: 'SE_VENDE', cantidad: 24_000, porBulto: 12, piezas: null, ultimoCosto: 241_000, respuesta: null, ...mas,
})
const compra = (mas: Partial<Compra> = {}): Compra => ({
  id: 5, proveedor: 'Maxiconsumo', compradorId: 2, comprador: 'Marta', mandadoPor: 'Adán', mandadoEn: '2026-12-30T10:00:00.000Z', conCostos: true, tope: 25_000_000, efectivo: 25_000_000, consultarDesde: 1000,
  renglones: [renglon(1), renglon(2)], fotos: 0, terminada: false, ...mas,
})
const resp = (hora: string, mas: Partial<Respuesta> = {}): Respuesta => ({ resultado: 'LLEVADO', cantidad: 24_000, porBulto: 12, precioBulto: 2_950_000, reemplazo: null, hora, ...mas })
const anotacion = (clave: string, tipo: TipoAnotacion, datos: DatosAnotacion, hora = '2026-12-30T12:00:00.000Z'): Anotacion => ({ clave, tipo, hora, quien: { id: 2, nombre: 'Marta' }, nombre: 'x', datos: { pedido_id: 5, ...datos } })

describe('la cuenta, igual que en Go', () => {
  it('hay vectores', () => expect([v.renglones.length, v.aumentos.length]).toEqual([5, 6]))
  it.each(v.renglones)('importe: $nombre', (x) => {
    expect(importeDeBultos(x.precio_bulto_centavos, x.cantidad_milesimas, x.unidades_por_bulto)).toBe(x.importe_centavos)
  })
  it.each(v.aumentos)('aumento: $nombre', (x) => {
    const a = aumento(x.precio_bulto_centavos, x.ultimo_costo_centavos * x.unidades_por_bulto, x.consultar_desde_pb)
    if (x.ultimo_costo_centavos === 0) expect(a).toBeNull()
    else expect(a).toEqual({ pb: x.variacion_pb, consultar: x.consultar })
  })
  it('HU-10: el texto nunca dice más de lo que subió', () => {
    expect([textoAumento(3_420_000, 2_892_000), textoAumento(2_950_000, 2_892_000), textoAumento(2_892_100, 2_892_000), textoAumento(2_640_000, 2_892_000), textoAumento(2_892_000, 2_892_000)]).toEqual([
      '18 % más caro que la última vez', '2 % más caro que la última vez', 'Apenas más caro que la última vez', '8 % más barato que la última vez', 'Igual que la última vez',
    ])
  })
})

describe('la rendición (CP-108)', () => {
  const con = (efectivo: number, ...rs: (Respuesta | null)[]) => compra({ efectivo, renglones: rs.map((x, i) => renglon(i + 1, { respuesta: x })) })
  it('$250.000,00 menos $241.850,00: devuelve $8.150,00', () => {
    const c = con(25_000_000, resp('h', { cantidad: 12_000, precioBulto: 24_185_000 }))
    expect(rendicion(c)).toMatchObject({ gastado: 24_185_000, vuelto: 815_000 })
  })
  it('lo que no había o estaba caro no suma, aunque tenga precio', () => {
    const c = con(0, resp('h'), resp('h', { resultado: 'CARO', cantidad: 0 }), resp('h', { resultado: 'NO_HABIA', cantidad: 0, precioBulto: null }), resp('h', { resultado: 'MENOS', cantidad: 12_000 }), resp('h', { resultado: 'REEMPLAZO', cantidad: 6000, porBulto: 6, precioBulto: 100 }), null)
    expect(rendicion(c)).toEqual({ gastado: 5_900_000 + 2_950_000 + 100, llevados: 1, menos: 1, noHabia: 1, caros: 1, reemplazos: 1, vuelto: null })
    expect([respondidos(c), sinResponder(c).length]).toEqual([5, 1])
  })
  it('puso de su plata', () => expect(rendicion(con(5_000_000, resp('h'))).vuelto).toBe(-900_000))
})

describe('lo que este celular sabe y la PC todavía no', () => {
  const TARDE = '2026-12-30T12:30:00.000Z'
  const TEMPRANO = '2026-12-30T12:00:00.000Z'
  const lleva = anotacion('k1', 'COMPRA_RESPUESTA', { item_id: 1, resultado: 'LLEVADO', cantidad_milesimas: 24_000, unidades_por_bulto: 12, precio_bulto_centavos: 2_950_000 })
  const de = (cs: Compra[], id = 1) => cs[0].renglones.find((r) => r.id === id)?.respuesta

  it('una bajada que salió antes que la subida no pisa la respuesta', () => {
    const local = compra({ renglones: [renglon(1, { respuesta: resp(TEMPRANO) }), renglon(2)] })
    expect(de(combinar([compra()], [local], []))?.precioBulto).toBe(2_950_000)
  })
  it('vale la más nueva: la de la PC si es posterior', () => {
    const local = compra({ renglones: [renglon(1, { respuesta: resp(TEMPRANO) })] })
    const pc = compra({ renglones: [renglon(1, { respuesta: resp(TARDE, { resultado: 'CARO', cantidad: 0 }) })] })
    expect(de(combinar([pc], [local], []))?.resultado).toBe('CARO')
  })
  it('lo que falta subir se ve aunque se haya borrado lo guardado', () => {
    const cs = combinar([compra()], [], [lleva])
    expect(de(cs)).toMatchObject({ resultado: 'LLEVADO', clave: 'k1' })
    expect(gastado(cs[0])).toBe(5_900_000)
  })
  it('una terminada no vuelve a aparecer mientras sube, y las fotos sin subir se cuentan', () => {
    expect(combinar([compra()], [], [anotacion('t', 'COMPRA_TERMINADA', { gastado_centavos: 0 })])[0].terminada).toBe(true)
    expect(combinar([compra()], [compra({ terminada: true })], [])[0].terminada).toBe(true)
    expect(combinar([compra({ fotos: 1 })], [], [anotacion('f', 'COMPRA_FOTO', {})])[0].fotos).toBe(2)
  })
  it('la que la PC ya no manda se va', () => expect(combinar([], [compra()], [lleva])).toEqual([]))
  it('al descartar una rechazada deja de valer; si después se cambió, queda la nueva', () => {
    const [c] = combinar([compra()], [], [lleva])
    expect(olvidarAnotacion(c, lleva).renglones[0].respuesta).toBeNull()
    const otra = { ...lleva, clave: 'k2' }
    expect(olvidarAnotacion(combinar([compra()], [], [lleva, otra])[0], lleva).renglones[0].respuesta?.clave).toBe('k2')
  })
})

it('cómo se dice la cantidad', () => {
  const t = (cantidad: number, porBulto: number, pesable = false, piezas: number | null = null) => textoCantidad({ cantidad, porBulto, pesable, piezas })
  expect([t(24_000, 12), t(12_000, 12), t(3000, 1), t(1000, 1), t(12_000, 1, true), t(4235, 1, true), t(12_000, 1, true, 3)]).toEqual(['2 bultos de 12', '1 bulto de 12', '3 unidades', '1 unidad', '12 kg', '4,235 kg', '3 piezas (12 kg)'])
})

it('los mensajes para el Dueño van sin número y sin precio de venta', () => {
  const texto = textoAvisarle(compra(), renglon(1, { nombre: 'Aceite Natura 900 ml' }), 3_420_000, 2_892_000)
  expect(texto).toBe('Aceite Natura 900 ml en Maxiconsumo: hoy $34.200,00 el bulto de 12, la última vez $28.920,00. 18 % más caro que la última vez. Pedido: 2 bultos de 12. ¿Lo llevo?')
  expect(textoOferta('Maxiconsumo', 'Puré Arcor', { pesable: false, unidades: 12, packCentavos: 1_020_000, cadaUnoCentavos: 85_000 })).toBe('Oferta en Maxiconsumo: Puré Arcor, 12 u a $10.200,00 ($850,00 c/u)')
  expect(enlaceWhatsApp('a & b')).toBe('https://wa.me/?text=a%20%26%20b')
  expect(importeDe(resp('h', { precioBulto: null }))).toBe(0)
})

describe('lo que baja de la PC', () => {
  const cruda: CompraCruda = {
    pedido_id: 5, proveedor_nombre: 'Maxiconsumo', comprador_id: 2, comprador_nombre: 'Marta', mandado_por: 'Adán', mandado_en: 'h', incluye_costos: true, tope_centavos: 1, efectivo_centavos: 0, consultar_desde_pb: 1000, fotos_subidas: 2,
    renglones: [{
      id: 1, producto_id: 10, descripcion: 'Aceite', tipo: 'NORMAL', rubro_nombre: 'Almacén', motivo: null, cantidad_milesimas: 1000, unidades_por_bulto: 1, piezas: null, ultimo_costo_centavos: null,
      respuesta: { resultado: 'REEMPLAZO', cantidad_milesimas: 1000, unidades_por_bulto: 1, precio_bulto_centavos: 100, reemplazo_producto_id: 55, reemplazo_nombre: 'Aceite Cocinero', anotada_en: 'h' },
    }],
  }
  it('trae el reemplazo y las fotos ya subidas', () => {
    const c = leerCompra(cruda)
    expect([c.fotos, c.renglones[0].respuesta?.reemplazo]).toEqual([2, { id: 55, nombre: 'Aceite Cocinero' }])
  })
})

describe('lo anotado de otro pedido o descartado', () => {
  const ajena = (tipo: TipoAnotacion) => anotacion('z', tipo, { pedido_id: 9, item_id: 1, resultado: 'CARO' })
  it.each(['COMPRA_RESPUESTA', 'COMPRA_TERMINADA', 'COMPRA_FOTO'] as const)('%s de otro pedido no la cambia', (tipo) => {
    const c = compra({ fotos: 1, renglones: [renglon(1, { respuesta: resp('h', { clave: 'z' }) })] })
    expect(aplicarAnotacion(c, ajena(tipo))).toEqual(c)
    expect(olvidarAnotacion(c, ajena(tipo))).toEqual(c)
  })
  it('las fotos en cola de otro pedido no se cuentan', () => expect(combinar([compra({ fotos: 1 })], [], [ajena('COMPRA_FOTO')])[0].fotos).toBe(1))
  it('un «Terminé» rechazado que se descarta deja la compra sin terminar', () => {
    expect(olvidarAnotacion(compra({ terminada: true }), anotacion('t', 'COMPRA_TERMINADA', {})).terminada).toBe(false)
  })
  it('a la misma hora vale la de este celular', () => {
    const local = compra({ renglones: [renglon(1, { respuesta: resp('2026-12-30T12:00:00.000Z', { clave: 'mia' }) })] })
    const pc = compra({ renglones: [renglon(1, { respuesta: resp('2026-12-30T12:00:00.000Z', { resultado: 'CARO' }) })] })
    expect(combinar([pc], [local], [])[0].renglones[0].respuesta?.clave).toBe('mia')
  })
})

describe('lo pesable, con el peso real', () => {
  const queso = (respuesta: Respuesta | null = null) => renglon(1, { pesable: true, porBulto: 1, cantidad: 12_000, respuesta })
  const pesado = (cantidad: number, resultado: Respuesta['resultado'] = 'LLEVADO') => queso(resp('h', { resultado, cantidad, porBulto: 1, precioBulto: 900_000 }))
  it('menos que lo pedido es «menos»; igual o más, llevado', () => {
    expect([11_999, 12_000, 12_350].map((n) => resultadoPorPeso(12_000, n))).toEqual(['MENOS', 'LLEVADO', 'LLEVADO'])
  })
  it('la lista y la cuenta usan los kilos reales: 12,350 kg a $9.000,00 son $111.150,00', () => {
    const r = pesado(12_350)
    expect(textoRespuesta(r)).toBe('Llevaste 12,35 kg · $111.150,00')
    expect(gastado(compra({ renglones: [r] }))).toBe(11_115_000)
    expect(textoRespuesta(pesado(12_000))).toBe('Lo llevaste · $108.000,00')
  })
  it('«Lo llevé» es lo pedido; con un peso ya anotado, ese peso', () => {
    expect([queso(), pesado(12_350), pesado(11_000, 'MENOS'), pesado(0, 'NO_HABIA'), renglon(1, { respuesta: resp('h', { resultado: 'MENOS', cantidad: 12_000 }) })].map(loLlevado)).toEqual([
      { resultado: 'LLEVADO', cantidad: 12_000 },
      { resultado: 'LLEVADO', cantidad: 12_350 },
      { resultado: 'MENOS', cantidad: 11_000 },
      { resultado: 'LLEVADO', cantidad: 12_000 },
      { resultado: 'LLEVADO', cantidad: 24_000 },
    ])
  })
  it('al reabrir se precarga el peso solo si difiere de lo pedido', () => {
    expect([pesado(12_350), pesado(11_000, 'MENOS'), pesado(12_000), pesado(500, 'REEMPLAZO'), pesado(0, 'NO_HABIA'), queso()].map(otroPeso)).toEqual([12_350, 11_000, null, null, null, null])
    expect(otroPeso(renglon(1, { respuesta: resp('h', { cantidad: 12_000 }) }))).toBeNull()
  })
})
