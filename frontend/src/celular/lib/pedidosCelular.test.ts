// T-AND1-04 tanda 4b, RF-90, RF-99: los pedidos en borrador del celular (lámina 04f §7).
import { describe, expect, it } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { cambiarCantidad, consultarDesdePb, crearClientePedidos, rotulosMandar, sinCosto, textoCantidad, textoProductos, type Renglon } from './pedidosCelular'

const yerba: Renglon = { productoId: 1, nombre: 'Yerba', pesable: false, cantidad: 1000, pack: 1, piezas: null, costo: 300_000 }
const queso: Renglon = { productoId: 2, nombre: 'Queso', pesable: true, cantidad: 9000, pack: 1, piezas: 2, costo: null }

function falso(respuestas: Array<unknown>) {
  const pedidos: Array<{ metodo: string; ruta: string; cuerpo: Record<string, unknown> | undefined }> = []
  let n = 0
  const api = {
    async pedir<T>(metodo: string, ruta: string, cuerpo?: unknown): Promise<T> {
      pedidos.push({ metodo, ruta, cuerpo: cuerpo as Record<string, unknown> })
      const r = respuestas.shift()
      if (r instanceof Error) throw r
      return r as T
    },
  }
  return { c: crearClientePedidos(api, () => `clave-${++n}`), pedidos }
}
const pedido = { pedido: { id: 4, proveedor_id: 9, proveedor_nombre: 'Vital', armado_por: 'Marta', total_costo_estimado_centavos: null, updated_at: '', items: [] } }

describe('cantidades', () => {
  it('suma de a una o de a un pack; en cero el renglón se va', () => {
    expect(cambiarCantidad([yerba], 1, 1)[0].cantidad).toBe(2000)
    expect(cambiarCantidad([{ ...yerba, cantidad: 12_000, pack: 12 }], 1, 1)[0].cantidad).toBe(24_000)
    expect(cambiarCantidad([yerba], 1, -1)).toEqual([])
  })
  it('por peso va por kilo y, al cambiarlo, deja de decir las piezas', () => {
    expect(textoCantidad(queso)).toBe('2 piezas')
    const [r] = cambiarCantidad([queso], 2, 1)
    expect(r).toMatchObject({ cantidad: 10_000, piezas: null })
    expect(textoCantidad(r)).toBe('10 kg')
    expect(textoCantidad({ ...yerba, cantidad: 12_000 })).toBe('12')
  })
  it('textos', () => {
    expect(textoProductos(1)).toBe('1 producto')
    expect(textoProductos(4)).toBe('4 productos')
    expect(sinCosto([yerba])).toBeNull()
    expect(sinCosto([yerba, queso])).toBe('1 producto sin costo: no entra en la cuenta')
  })
})

describe('guardar un pedido', () => {
  it('repite la clave al reintentar y la renueva al cambiar el pedido', async () => {
    const corte = new ErrorApi('sin_conexion', 'x', 0)
    const { c, pedidos } = falso([corte, corte, pedido])
    await expect(c.guardar(9, [yerba], null)).rejects.toThrow()
    await expect(c.guardar(9, [yerba], null)).rejects.toThrow()
    await c.guardar(9, [yerba, queso], null)
    expect(pedidos.map((p) => p.cuerpo?.clave_solicitud)).toEqual(['clave-1', 'clave-1', 'clave-2'])
    expect(pedidos[2].cuerpo?.items).toEqual([
      { producto_id: 1, cantidad_milesimas: 1000, unidades_por_pack: 1 },
      { producto_id: 2, cantidad_milesimas: 9000, unidades_por_pack: 1, piezas: 2 },
    ])
  })
  it('al cambiarlo va por PUT sin clave; descartar lo que no está es como hecho', async () => {
    const { c, pedidos } = falso([pedido, new ErrorApi('no_existe', 'x', 404)])
    await c.guardar(9, [yerba], 4)
    expect(pedidos[0]).toMatchObject({ metodo: 'PUT', ruta: '/api/celular/pedidos/4' })
    expect(pedidos[0].cuerpo).not.toHaveProperty('clave_solicitud')
    await expect(c.descartar(4)).resolves.toBeUndefined()
  })
})

// T-AND2-03 tanda 3, RF-78, RF-90: mandar la compra.
describe('mandar un pedido', () => {
  const datos = { compradorId: 3, tope: 25_000_000, efectivo: 25_000_000, consultarDesde: 1000, conCostos: true }
  it('guardar devuelve el pedido y lleva el motivo y lo sugerido', async () => {
    const { c, pedidos } = falso([pedido, pedido])
    expect(await c.guardar(9, [{ ...yerba, motivo: 'SE_ACABO', sugerida: 5000 }], null)).toBe(4)
    expect(await c.guardar(9, [yerba], 4)).toBe(4)
    expect(pedidos[0].cuerpo?.items).toEqual([{ producto_id: 1, cantidad_milesimas: 1000, unidades_por_pack: 1, motivo: 'SE_ACABO', cantidad_sugerida_milesimas: 5000 }])
  })
  it('CP-106: si se corta, repite la clave; con otros datos usa otra', async () => {
    const corte = new ErrorApi('sin_conexion', 'x', 0)
    const { c, pedidos } = falso([corte, {}, {}])
    await expect(c.encargar(4, datos)).rejects.toThrow()
    await c.encargar(4, datos)
    await c.encargar(5, datos)
    expect(pedidos.map((p) => [p.ruta, p.cuerpo?.clave_solicitud])).toEqual([
      ['/api/pedidos/4/encargar', 'clave-1'], ['/api/pedidos/4/encargar', 'clave-1'], ['/api/pedidos/5/encargar', 'clave-2'],
    ])
    expect(pedidos[0].cuerpo).toEqual({ comprador_id: 3, tope_centavos: 25_000_000, efectivo_centavos: 25_000_000, consultar_desde_pb: 1000, incluye_costos: true, clave_solicitud: 'clave-1' })
  })
  it('cortado el de un pedido, otro con los mismos datos usa otra clave', async () => {
    const { c, pedidos } = falso([new ErrorApi('sin_conexion', 'x', 0), {}])
    await expect(c.encargar(4, datos)).rejects.toThrow()
    await c.encargar(5, datos)
    expect(pedidos.map((p) => p.cuerpo?.clave_solicitud)).toEqual(['clave-1', 'clave-2'])
  })
  it('el porcentaje para consultar va de 1 a 100', () => {
    expect(['1', '10,5', '100'].map(consultarDesdePb)).toEqual([100, 1050, 10_000])
    expect(['', '0', '0,99', '100,01', '101', '-5', 'x'].map(consultarDesdePb)).toEqual([null, null, null, null, null, null, null])
  })
  it('con «Voy yo» los rótulos hablan de uno mismo, como en la PC', () => {
    expect(rotulosMandar(true)).toMatchObject({ tope: 'No gastar más de', efectivo: 'Efectivo que llevás', consultar: 'Avisarte si algo sube', costos: 'Ver el último costo' })
    expect(rotulosMandar(false)).toMatchObject({ tope: 'Que no gaste más de', efectivo: 'Efectivo que le das', consultar: 'Que te consulte si algo sube', costos: 'Que vea el último costo' })
  })
  it('quiénes pueden y lo de la última vez; quien ya no puede no queda elegido', async () => {
    const compradores = [{ id: 1, nombre: 'Adán', rol: 'DUENO' }, { id: 3, nombre: 'Marta', rol: 'CAJERO' }]
    const ultimo = { comprador_id: 3, tope_centavos: 100, efectivo_centavos: 50, consultar_desde_pb: 1500, incluye_costos: false }
    const { c } = falso([
      { compradores, ultimo, consultar_desde_pb: 1000 },
      { compradores: compradores.slice(0, 1), ultimo, consultar_desde_pb: 1000 },
      { compradores, ultimo: null, consultar_desde_pb: 1000 },
    ])
    expect(await c.opciones()).toEqual({ compradores: [{ id: 1, nombre: 'Adán', dueno: true }, { id: 3, nombre: 'Marta', dueno: false }], elegido: { compradorId: 3, tope: 100, efectivo: 50, consultarDesde: 1500, conCostos: false } })
    expect((await c.opciones()).elegido).toEqual({ compradorId: 1, tope: 100, efectivo: 50, consultarDesde: 1500, conCostos: false })
    expect((await c.opciones()).elegido).toEqual({ compradorId: null, tope: null, efectivo: null, consultarDesde: 1000, conCostos: true })
  })
  it('RF-90: por WhatsApp va sin costos y devuelve el enlace', async () => {
    const { c, pedidos } = falso([{ telefono_valido: true }, { url_whatsapp: 'https://wa.me/549?text=x' }])
    expect(await c.tieneTelefono(4)).toBe(true)
    expect(await c.enviar(4)).toBe('https://wa.me/549?text=x')
    expect(pedidos[1]).toEqual({ metodo: 'POST', ruta: '/api/pedidos/4/enviar', cuerpo: { incluye_costos: false, medio: 'WHATSAPP' } })
  })
})
