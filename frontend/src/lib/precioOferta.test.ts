// RF-14 RF-30 RF-63 RN-06 RN-18 @PC-5 HU-11, propuesta 0130 (T-NUE-135): el precio de oferta en la caja, por unidad y por kilo.
import { describe, expect, it, vi } from 'vitest'
import { crearClienteBusqueda, productoDeFila } from './busqueda'
import { llevaOferta } from './lineaTicket'
import { crearClientePanel } from './panel'
import { alCambiarElDia } from './ofertasVista'
import { enOferta, mapearPrecioOferta, textoPorCantidad } from './precioOferta'
import { piePrecio } from './precioPanel'
import { mapearVenta, type ItemTicket, type VentaJSON } from './ticket'

const api = (r: unknown) => ({ pedir: async () => r }) as never
const TOMATE = { producto_id: 9, nombre: 'Tomate redondo', tipo: 'PESABLE', codigo_generico: null, plu: 305, precio_venta_centavos: null, precio_kg_centavos: 240_000, categoria_id: 4, categoria_nombre: 'Verdulería', rubro_id: 4, rubro_nombre: 'Verdulería', activo: true, precio_oferta_centavos: 190_000, oferta_id: 7 }
const COCA = { ...TOMATE, producto_id: 1, nombre: 'Coca', tipo: 'NORMAL', plu: null, precio_venta_centavos: 395_000, precio_kg_centavos: null, precio_oferta_centavos: 350_000 }

describe('enOferta', () => {
  it('cambia el precio que corresponde: por kilo o por unidad', () => {
    expect(piePrecio(enOferta({ tipo: 'PESABLE', precioKgCentavos: 240_000, precioVentaCentavos: null, precioOfertaCentavos: 190_000 })!)).toBe('$1.900 el kilo')
    expect(piePrecio(enOferta({ tipo: 'PESABLE', precioKgCentavos: 1_490_000, precioVentaCentavos: null, precioOfertaCentavos: 1_200_000, rubroNombre: 'Fiambrería' })!)).toBe('$1.200 los 100 g')
    expect(piePrecio(enOferta({ tipo: 'NORMAL', precioKgCentavos: null, precioVentaCentavos: 395_000, precioOfertaCentavos: 350_000 })!)).toBe('$3.500')
  })
  it('sin oferta (o con un dato que no sirve) no hay precio de oferta', () => {
    for (const precioOfertaCentavos of [null, undefined, 0]) expect(enOferta({ tipo: 'PESABLE', precioKgCentavos: 240_000, precioVentaCentavos: null, precioOfertaCentavos })).toBeNull()
    expect(enOferta({ tipo: 'PRECIO_LIBRE', precioKgCentavos: null, precioVentaCentavos: 0, precioOfertaCentavos: 100 })).toBeNull()
  })
})

// CP-102 (propuesta 0146)
describe('textoPorCantidad', () => {
  it('«2 por $3.500» y nada si no hay o el dato no sirve', () => {
    const de = (cantidad: number, precio_centavos: number) => textoPorCantidad(mapearPrecioOferta({ oferta_cantidad: { oferta_id: 1, cantidad, precio_centavos } }))
    expect(de(2, 350_000)).toBe('2 por $3.500')
    for (const [c, p] of [[1, 350_000], [2, 0], [2.5, 350_000]]) expect(de(c, p)).toBeNull()
    expect(textoPorCantidad(mapearPrecioOferta({ oferta_cantidad: null }))).toBeNull()
  })
})

describe('las consultas de la caja traen el precio normal y el de oferta', () => {
  it('panel y código', async () => {
    const p = await crearClientePanel(api({ turno_id: 1, mas_usados: [TOMATE], categorias: [] })).obtener()
    expect(p.masUsados[0]).toMatchObject({ precioKgCentavos: 240_000, precioOfertaCentavos: 190_000, ofertaId: 7 })
    expect(await crearClientePanel(api({ producto: TOMATE })).consultarCodigo('305')).toMatchObject({ precioKgCentavos: 240_000, precioOfertaCentavos: 190_000, ofertaId: 7 })
  })
  it('búsqueda y consultor, también al elegir de la lista por nombre', async () => {
    const r = await crearClienteBusqueda(api({ resultados: [COCA], hay_mas: false })).buscar('articulo', 'coca')
    expect(r.resultados[0]).toMatchObject({ precioVentaCentavos: 395_000, precioOfertaCentavos: 350_000 })
    expect(productoDeFila(r.resultados[0])).toMatchObject({ precioOfertaCentavos: 350_000, ofertaId: 7 })
    expect(await crearClienteBusqueda(api({ producto: TOMATE })).consultarPrecio('305', 'teclado')).toMatchObject({ precioOfertaCentavos: 190_000, ofertaId: 7 })
  })
})

describe('la palabra «Oferta» en el ticket: todas las ofertas de precio', () => {
  const it_ = (o: Partial<ItemTicket>): ItemTicket => ({ id: 1, productoId: 9, tipo: 'PRODUCTO', descripcion: 'x', cantidadMilesimas: 1000, unidadesPorPack: 1, precioUnitarioCentavos: 100, importeCentavos: 100, ...o })
  it('por unidad y por kilo', () => {
    for (const tipo of ['PRODUCTO', 'PESABLE'] as const) {
      const l = it_({ tipo, ofertaId: 7, ofertaTipo: 'PRECIO' })
      expect(llevaOferta(l, [l])).toBe(true)
    }
  })
  it('con dos que se pisan, la línea que tiene encima el ajuste de precio', () => {
    const l = it_({})
    const aj = it_({ id: 2, tipo: 'AJUSTE', itemAjustadoId: 1, ofertaId: 7, ofertaTipo: 'PRECIO', importeCentavos: -20 })
    expect(llevaOferta(l, [l, aj])).toBe(true)
    expect(llevaOferta(aj, [l, aj])).toBe(false)
    expect(llevaOferta(l, [l, { ...aj, cantidadMilesimas: 0 }])).toBe(false)
  })
  it('sin oferta, por cantidad, combo, cruzada o categoría: no', () => {
    expect(llevaOferta(it_({}), [])).toBe(false)
    // Por categoría (C-Venta-oferta-categoria): renglón a precio normal, sin etiqueta, y el descuento debajo.
    for (const ofertaTipo of ['CANTIDAD', 'COMBO', 'CRUZADA', 'CATEGORIA'] as const) {
      const l = it_({ ofertaId: 7, ofertaTipo })
      expect(llevaOferta(l, [l, it_({ id: 2, tipo: 'AJUSTE', itemAjustadoId: 1, ofertaId: 7, ofertaTipo })])).toBe(false)
    }
  })
  it('oferta_tipo llega del backend', () => {
    const v = { id: 1, numero_ticket: 1, turno_id: 1, estado: 'EnCurso', fecha_hora: '', total_bruto_centavos: 0, ajustes_centavos: 0, total_final_centavos: 0, unidades: 0, ultimo_item_id: null, items: [{ id: 1, producto_id: 9, oferta_id: 7, oferta_tipo: 'PRECIO', tipo: 'PESABLE', descripcion: 'x', cantidad_milesimas: 800, unidades_por_pack: 1, precio_unitario_centavos: 150_000, importe_centavos: 120_000 }] } as VentaJSON
    expect(mapearVenta(v).items[0].ofertaTipo).toBe('PRECIO')
  })
})

// CP-88: con la caja abierta de un día para el otro, el panel se vuelve a pedir una vez al pasar la medianoche de Buenos Aires.
describe('alCambiarElDia', () => {
  it('avisa una vez por día y se corta', () => {
    vi.useFakeTimers()
    try {
      vi.setSystemTime(new Date('2026-12-26T02:57:30Z')) // 23:57:30 del 25
      const avisar = vi.fn()
      const cortar = alCambiarElDia(avisar)
      vi.advanceTimersByTime(2 * 60_000)
      expect(avisar).not.toHaveBeenCalled()
      vi.advanceTimersByTime(60_000)
      expect(avisar).toHaveBeenCalledTimes(1)
      vi.advanceTimersByTime(10 * 60_000)
      expect(avisar).toHaveBeenCalledTimes(1)
      cortar()
      vi.advanceTimersByTime(24 * 3_600_000)
      expect(avisar).toHaveBeenCalledTimes(1)
    } finally {
      vi.useRealTimers()
    }
  })
})
