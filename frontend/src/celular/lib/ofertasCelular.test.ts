// T-AND1-04 tanda 4b, RF-99, RN-25, CP-126: las ofertas en borrador del celular (lámina 04f §6).
import { describe, expect, it } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { crearClienteOfertas, fechasOferta, huellaPrecio, nombreOferta, porDefecto, precioTrasElegir, type DatosOferta } from './ofertasCelular'
import { falloSimple } from './falloSimple'

const cruda = {
  id: 7, titulo: 'Yerba', tipo: 'PRECIO', producto_id: 3, producto_nombre: 'Yerba', pesable: false, precio_centavos: 450_000,
  cantidad_minima: null, vigencia_desde: '2026-12-30T03:00:00.000Z', vigencia_hasta: '2027-01-06T02:59:59.999Z', dias_semana: [],
  armada_por: 'Marta', editable: true, precio_normal_centavos: 485_000, costo_total_centavos: 362_000, costo_estimado: false,
  bajo_minimo: false, se_pisa_con: [], updated_at: '',
}
const datos: DatosOferta = { titulo: '', tipo: 'PRECIO', productoId: 3, precio: 450_000, desde: cruda.vigencia_desde, hasta: cruda.vigencia_hasta }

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
  return { c: crearClienteOfertas(api, () => `clave-${++n}`), pedidos }
}

const corte = () => new ErrorApi('sin_conexion', 'Sin conexión con el local.', 0)

describe('crear una oferta', () => {
  it('repite la clave si no hubo respuesta y la renueva al cambiar los datos', async () => {
    const { c, pedidos } = falso([corte(), corte(), { oferta: cruda }, { oferta: cruda }])
    await expect(c.guardar(datos, null)).rejects.toThrow()
    await expect(c.guardar(datos, null)).rejects.toThrow()
    await c.guardar({ ...datos, precio: 460_000 }, null)
    await c.guardar(datos, null)
    expect(pedidos.map((p) => p.cuerpo?.clave_solicitud)).toEqual(['clave-1', 'clave-1', 'clave-2', 'clave-3'])
    expect(pedidos[0]).toMatchObject({ metodo: 'POST', ruta: '/api/celular/ofertas' })
    expect(pedidos[0].cuerpo).toEqual({
      titulo: '', tipo: 'PRECIO', producto_id: 3, precio_centavos: 450_000, vigencia_desde: cruda.vigencia_desde,
      vigencia_hasta: cruda.vigencia_hasta, clave_solicitud: 'clave-1',
    })
  })
  it('al cambiar una no manda clave, y con cantidad manda la cantidad', async () => {
    const { c, pedidos } = falso([{ oferta: cruda }])
    await c.guardar({ ...datos, tipo: 'CANTIDAD', cantidadMinima: 2, dias: [1, 2] }, 7)
    expect(pedidos[0]).toMatchObject({ metodo: 'PUT', ruta: '/api/celular/ofertas/7' })
    expect(pedidos[0].cuerpo).toMatchObject({ cantidad_minima: 2, dias_semana: [1, 2] })
    expect(pedidos[0].cuerpo).not.toHaveProperty('clave_solicitud')
  })
  it('simular devuelve lo que calcula el servidor', async () => {
    const { c, pedidos } = falso([{ precio_normal_centavos: 970_000, bajo_minimo: true }])
    expect(await c.simular(datos, 7)).toEqual({ precioNormal: 970_000, bajoMinimo: true })
    expect(pedidos[0].ruta).toBe('/api/celular/ofertas/simular')
    expect(pedidos[0].cuerpo).toMatchObject({ oferta_id: 7 })
  })
  it('descartar una que ya no está es como hecho', async () => {
    const { c } = falso([new ErrorApi('no_existe', 'Esa oferta no existe.', 404)])
    await expect(c.descartar(7)).resolves.toBeUndefined()
  })
})

describe('cómo se muestra', () => {
  it('nombre y fechas', async () => {
    const { c } = falso([{ ofertas: [cruda, { ...cruda, tipo: 'CANTIDAD', cantidad_minima: 2, precio_centavos: 350_000 }, { ...cruda, pesable: true }, { ...cruda, titulo: 'Promo verano' }] }])
    const [a, b, k, t] = await c.listar()
    expect(nombreOferta(a)).toBe('Yerba a $4.500,00')
    expect(nombreOferta(b)).toBe('2 Yerba por $3.500,00')
    expect(nombreOferta(k)).toBe('Yerba a $4.500,00 el kilo')
    expect(nombreOferta(t)).toBe('Promo verano')
    expect(fechasOferta(a)).toBe('Del 30/12 al 05/01')
  })
  // T-NUE-158 (hallazgo A2), RN-30: un borrador de escalera llega sin precio; se muestra su título.
  it('una escalera se muestra con su título, nunca a $0', async () => {
    const escalera = { ...cruda, tipo: 'ESCALERA', precio_centavos: 0 }
    const { c } = falso([{ ofertas: [escalera, { ...escalera, titulo: 'Yerba por escalera' }] }])
    const [igualAlProducto, propio] = await c.listar()
    expect(nombreOferta(igualAlProducto)).toBe('Yerba')
    expect(nombreOferta(propio)).toBe('Yerba por escalera')
  })
  it('por defecto desde hoy, por 7 días', () => {
    expect(porDefecto('2026-12-30')).toEqual({ desde: '2026-12-30', hasta: '2027-01-05' })
  })
  it('si el Dueño ya la activó o mandó, se dice así y no se reintenta', () => {
    expect(falloSimple(new ErrorApi('ya_no_es_borrador', 'x', 409))).toMatchObject({ texto: 'El Dueño ya la activó. No se puede cambiar.', probar: false })
    expect(falloSimple(new ErrorApi('pedido_no_editable', 'x', 409))).toMatchObject({ texto: 'El Dueño ya lo mandó. No se puede cambiar.', probar: false })
  })
})

// RF-99 CP-126: el precio escrito y lo que contestó el servidor son de un producto.
describe('precio de oferta y producto', () => {
  it('la huella cambia con el producto', () => {
    expect(huellaPrecio(1, 'PRECIO', 100, null)).not.toBe(huellaPrecio(2, 'PRECIO', 100, null))
  })
  it('al cambiar de producto el precio se vacía; el mismo lo conserva', () => {
    expect(precioTrasElegir(1, 2, '1700')).toBe('')
    expect(precioTrasElegir(1, 1, '1700')).toBe('1700')
  })
})
