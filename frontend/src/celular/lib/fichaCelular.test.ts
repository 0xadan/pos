// T-AND1-02 tandas 2 y 4, RF-23 RF-30 (decisión del Dueño, 2026-12-29): «Proveedor» y «Vendido en 7 días» en la ficha del Dueño, y
// el nombre sugerido por el código en la hoja del que no existe.
import { describe, expect, it } from 'vitest'
import { ErrorApi, type Api } from '../../lib/api'
import type { Rol } from './apiCelular'
import { crearCatalogo } from './fichaCelular'

const producto = (extra: object) => ({
  id: 7,
  referencia: null,
  nombre: 'Queso cremoso',
  marca: null,
  categoria_id: 2,
  proveedor_id: 3,
  tipo: 'PESABLE',
  codigo_generico: null,
  plu: null,
  costo_centavos: 1_350_000,
  precio_venta_centavos: null,
  precio_kg_centavos: 1_890_000,
  margen_estimado_pb: null,
  precio_actualizado_en: '2026-12-01T00:00:00Z',
  activo: true,
  created_at: '2026-12-01T00:00:00Z',
  updated_at: '2026-12-01T00:00:00Z',
  deleted_at: null,
  contenido_milesimas: null,
  unidad_contenido: null,
  stock_milesimas: null,
  stock_minimo: null,
  grupo_precio: null,
  ...extra,
})

/** Contesta lo que se le arma; el resto de la ficha falla, que es un dato de más. */
function armar(rol: Rol, rutas: Record<string, unknown>) {
  const pedidos: string[] = []
  const api = {
    pedir: async (metodo: string, ruta: string) => {
      pedidos.push(`${metodo} ${ruta}`)
      if (!(ruta in rutas)) throw new ErrorApi('no_encontrado', 'No está.', 404)
      return rutas[ruta]
    },
  } as unknown as Api
  return { catalogo: crearCatalogo(api, rol), pedidos }
}

const RESUMEN = '/api/productos/7/ventas-resumen'

describe('ficha del Dueño', () => {
  it('trae el proveedor y lo vendido en 7 días, en kilos si es pesable', async () => {
    const { catalogo } = armar('DUENO', {
      '/api/productos/7': producto({ proveedor_nombre: 'Lácteos del Sur' }),
      [RESUMEN]: { vendido_7_dias_milesimas: 6400 },
    })
    expect(await catalogo.ficha(7)).toMatchObject({ proveedor: 'Lácteos del Sur', vendido7: '6,400 kg', categoriaId: 2 })
  })

  it('por unidad va en unidades; sin proveedor, sin el dato', async () => {
    const { catalogo } = armar('DUENO', {
      '/api/productos/7': producto({ tipo: 'NORMAL', precio_kg_centavos: null, precio_venta_centavos: 485_000 }),
      [RESUMEN]: { vendido_7_dias_milesimas: 23_000 },
    })
    expect(await catalogo.ficha(7)).toMatchObject({ proveedor: null, vendido7: '23 u' })
  })

  it('trae cuántas unidades son de cada código (RF-42)', async () => {
    const codigo = (c: string, u: number) => ({ codigo: c, producto_id: 7, unidades_por_pack: u, precio_pack_centavos: null, created_at: '2026-12-01T00:00:00Z', updated_at: '2026-12-01T00:00:00Z' })
    const { catalogo } = armar('DUENO', { '/api/productos/7': producto({}), '/api/productos/7/codigos': [codigo('779', 1), codigo('1779', 12)] })
    expect((await catalogo.ficha(7)).packs).toEqual({ '779': 1, '1779': 12 })
  })

  it('sin respuesta del resumen la ficha abre igual', async () => {
    const { catalogo } = armar('DUENO', { '/api/productos/7': producto({}) })
    expect((await catalogo.ficha(7)).vendido7).toBeNull()
  })

  it('el Cajero no llama a lo que es solo del Dueño', async () => {
    const { catalogo, pedidos } = armar('CAJERO', {
      '/api/productos/7': producto({ costo_centavos: undefined }),
      [RESUMEN]: { vendido_7_dias_milesimas: 6400 },
    })
    expect(await catalogo.ficha(7)).toMatchObject({ proveedor: null, vendido7: null })
    expect(pedidos).not.toContain(`GET ${RESUMEN}`)
  })
})

// T-NUE-158 (hallazgo A1), RF-14 RF-30: la ficha del celular dice la escalera vigente.
describe('la oferta por escalera en la ficha', () => {
  const codigo = { codigo: '779', producto_id: 7, unidades_por_pack: 1, precio_pack_centavos: null, created_at: '2026-12-01T00:00:00Z', updated_at: '2026-12-01T00:00:00Z' }
  const ficha = (extra: object) =>
    armar('CAJERO', {
      '/api/productos/7': producto({ nombre: 'Leche 1 L', tipo: 'NORMAL', precio_kg_centavos: null, precio_venta_centavos: 185_000 }),
      '/api/productos/7/codigos': [codigo],
      '/api/caja/consultor/779?origen=lector': {
        producto: { producto_id: 7, nombre: 'Leche 1 L', precio_oferta_centavos: null, oferta_cantidad: null, ...extra },
      },
    }).catalogo.ficha(7)

  it('dice desde cuántas y a cuánto cada una', async () => {
    const f = await ficha({ oferta_escalera: { oferta_id: 4, cantidad_desde: 2, precio_centavos: 175_000 } })
    expect(f.oferta).toBe('2 o más: $1.750,00 c/u')
  })

  it('sin escalera ni otra oferta, «Ninguna vigente»', async () => {
    expect((await ficha({ oferta_escalera: null })).oferta).toBe('Ninguna vigente')
  })
})

// T-NUE-159, RF-14 RF-30: con una oferta por categoría, la ficha muestra el precio rebajado que manda el servidor.
describe('la oferta por categoría en la ficha', () => {
  it('dice el precio con el descuento, nunca $0', async () => {
    const codigo = { codigo: '779', producto_id: 7, unidades_por_pack: 1, precio_pack_centavos: null, created_at: '2026-12-01T00:00:00Z', updated_at: '2026-12-01T00:00:00Z' }
    const { catalogo } = armar('CAJERO', {
      '/api/productos/7': producto({ nombre: 'Leche 1 L', tipo: 'NORMAL', precio_kg_centavos: null, precio_venta_centavos: 185_000 }),
      '/api/productos/7/codigos': [codigo],
      '/api/caja/consultor/779?origen=lector': {
        producto: { producto_id: 7, nombre: 'Leche 1 L', precio_oferta_centavos: 166_500, oferta_cantidad: null, oferta_escalera: null },
      },
    })
    expect((await catalogo.ficha(7)).oferta).toBe('$1.665,00')
  })
})

describe('el nombre por el código', () => {
  const EAN = '/api/catalogo/ean/7790040133402'
  const respuesta = (estado: string, nombre: string) => ({ estado, nombre, marca: '', cantidad: '', fuente: 'x', producto_id: null })

  it.each<Rol>(['DUENO', 'CAJERO'])('%s: lo propone si la fuente lo encontró', async (rol) => {
    const { catalogo } = armar(rol, { [EAN]: respuesta('encontrado', 'Galletitas Oreo 118 g') })
    expect(await catalogo.nombrePorCodigo('7790040133402')).toBe('Galletitas Oreo 118 g')
  })

  it.each([
    ['no_encontrado', 'Algo'],
    ['sin_conexion', ''],
    ['encontrado', '  '],
  ])('estado %s con «%s»: nada', async (estado, nombre) => {
    const { catalogo } = armar('CAJERO', { [EAN]: respuesta(estado, nombre) })
    expect(await catalogo.nombrePorCodigo('7790040133402')).toBeNull()
  })

  it('si la consulta falla, no rompe nada', async () => {
    expect(await armar('CAJERO', {}).catalogo.nombrePorCodigo('7790040133402')).toBeNull()
  })
})

describe('ficha del Encargado (RN-30, lámina 04f)', () => {
  it('ve el costo sin ganancia; no ve lo vendido, el proveedor ni el stock, y no pide ventas', async () => {
    const { catalogo, pedidos } = armar('ENCARGADO', { '/api/productos/7': producto({ proveedor_nombre: 'Lácteos del Sur', stock_milesimas: 3000 }) })
    expect(await catalogo.ficha(7)).toMatchObject({ costo: 1_350_000, conGanancia: false, proveedor: null, vendido7: null, stock: null })
    expect(pedidos).not.toContain(`GET ${RESUMEN}`)
  })
  it('el Dueño ve la ganancia', async () => {
    const { catalogo } = armar('DUENO', { '/api/productos/7': producto({}) })
    expect(await catalogo.ficha(7)).toMatchObject({ conGanancia: true })
  })
})
