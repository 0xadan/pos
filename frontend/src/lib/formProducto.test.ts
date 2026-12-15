// RF-12 RF-40 CP-13: textos del formulario de producto ↔ DatosProducto en
// centavos y puntos básicos enteros (sin float). Plan T-PC1-20, tanda C.
import { describe, expect, it } from 'vitest'
import { CAMPOS_VACIOS, camposDesdeProducto, centavosDeCampo, datosDesdeCampos, importeVisible, parsearMargenPb, pbAEntrada, textoSugerencia } from './formProducto'
import type { Producto } from './productosApi'

const BASE = { ...CAMPOS_VACIOS, nombre: ' Galletitas ', categoriaId: 3 }

describe('datosDesdeCampos', () => {
  it('CP-13: normal con precio a mano y costo en centavos; vacíos → null', () => {
    const r = datosDesdeCampos({ ...BASE, costo: '800', precio: '1234,56' })
    expect(r).toEqual({
      ok: true,
      datos: {
        referencia: null,
        nombre: 'Galletitas',
        marca: null,
        categoriaId: 3,
        proveedorId: null,
        tipo: 'NORMAL',
        codigoGenerico: null,
        plu: null,
        costoCentavos: 80_000,
        precioVentaCentavos: 123_456,
        precioKgCentavos: null,
        margenEstimadoPb: null,
      },
    })
  })

  it('costo vacío es 0; precio vacío o inválido se rechaza', () => {
    expect(datosDesdeCampos({ ...BASE, precio: '10' })).toMatchObject({ ok: true, datos: { costoCentavos: 0 } })
    expect(datosDesdeCampos({ ...BASE, precio: '' }).ok).toBe(false)
    expect(datosDesdeCampos({ ...BASE, precio: 'abc' }).ok).toBe(false)
    expect(datosDesdeCampos({ ...BASE, costo: 'x', precio: '1' })).toMatchObject({ ok: false, error: 'El costo no es válido.' })
  })

  it('importes con separador de miles (relevamiento 76/77): «3.300» y «3300» son lo mismo', () => {
    expect(centavosDeCampo('3.300')).toBe(330_000)
    expect(centavosDeCampo('3300')).toBe(330_000)
    expect(centavosDeCampo('3.300,50')).toBe(330_050)
    expect(centavosDeCampo('1.234.567')).toBe(123_456_700)
    expect(centavosDeCampo('1.250,5')).toBe(125_050)
    expect(centavosDeCampo('1250,')).toBe(125_000)
    expect(centavosDeCampo('')).toBeNull()
    expect(datosDesdeCampos({ ...BASE, costo: '1.234.567', precio: '3.300,50' })).toMatchObject({
      ok: true,
      datos: { costoCentavos: 123_456_700, precioVentaCentavos: 330_050 },
    })
  })

  it('importeVisible agrupa de a tres sin «$»', () => {
    expect(importeVisible('3300')).toBe('3.300')
    expect(importeVisible('1234567')).toBe('1.234.567')
    expect(importeVisible('3300,5')).toBe('3.300,5')
    expect(importeVisible('1250,')).toBe('1.250,')
    expect(importeVisible('')).toBe('')
  })

  it('pesable lleva precio por kg y PLU, sin precio por unidad', () => {
    const r = datosDesdeCampos({ ...BASE, tipo: 'PESABLE', precio: '99', precioKg: '12000', plu: '101' })
    expect(r).toMatchObject({ ok: true, datos: { precioKgCentavos: 1_200_000, plu: 101, precioVentaCentavos: null } })
  })

  it('precio libre lleva genérico y margen en pb', () => {
    const r = datosDesdeCampos({ ...BASE, tipo: 'PRECIO_LIBRE', codigoGenerico: '02', margen: '35' })
    expect(r).toMatchObject({ ok: true, datos: { codigoGenerico: '02', margenEstimadoPb: 3_500, precioVentaCentavos: null } })
  })

  it('sin nombre o sin categoría se rechaza', () => {
    expect(datosDesdeCampos({ ...BASE, nombre: '  ', precio: '1' }).ok).toBe(false)
    expect(datosDesdeCampos({ ...BASE, categoriaId: null, precio: '1' }).ok).toBe(false)
  })
})

describe('margen y vuelta desde el producto', () => {
  it('parsearMargenPb acepta 0 y rechaza lo que no entiende', () => {
    expect(parsearMargenPb('0')).toBe(0)
    expect(parsearMargenPb('10,5')).toBe(1_050)
    expect(parsearMargenPb('-1')).toBeNull()
    expect(parsearMargenPb('10001')).toBeNull()
  })

  it('pbAEntrada', () => {
    expect(pbAEntrada(3_500)).toBe('35')
    expect(pbAEntrada(1_050)).toBe('10,5')
    expect(pbAEntrada(1)).toBe('0,01')
  })

  // RF-40, 04-revision #7: con múltiplo 0 no hay redondeo que avisar.
  it('textoSugerencia omite el redondeo si el múltiplo es 0', () => {
    expect(textoSugerencia(3_500, 1_000)).toBe('Margen 35%, redondeado a $10. Podés cambiarlo.')
    expect(textoSugerencia(3_500, 0)).toBe('Margen 35%. Podés cambiarlo.')
  })

  it('camposDesdeProducto usa el formato editable sin float', () => {
    const p: Producto = {
      id: 1,
      referencia: null,
      nombre: 'Queso',
      marca: null,
      categoriaId: 2,
      proveedorId: null,
      tipo: 'PESABLE',
      codigoGenerico: null,
      plu: 101,
      costoCentavos: 12_505,
      costoReal: false,
      precioVentaCentavos: null,
      precioKgCentavos: 1_200_000,
      margenEstimadoPb: null,
      precioActualizadoEn: '',
      activo: true,
      createdAt: '',
      updatedAt: '',
      deletedAt: null,
    }
    expect(camposDesdeProducto(p)).toMatchObject({ costo: '125,05', precioKg: '12000', plu: '101', precio: '', marca: '' })
  })
})
