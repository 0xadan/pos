// RF-12 RF-40 CP-13: textos del formulario de producto ↔ DatosProducto en
// centavos y puntos básicos enteros (sin float). Plan T-PC1-20, tanda C.
import { describe, expect, it } from 'vitest'
import { CAMPOS_VACIOS, camposDesdeProducto, costoCampoDesdeFinal, puedeSumarImpuestos, centavosDeCampo, datosDesdeCampos, digitosAntes, entradaCanonica, posicionTrasDigitos, importeCampoValido, importeVisible, parsearMargenPb, pbAEntrada, textoSugerencia, margenInicialDeCategoria, pedidoSugerencia, MENSAJE_MARGEN_INVALIDO, MARGEN_SUGERIDO_MAX_PB } from './formProducto'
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
        contenidoMilesimas: null,
        unidadContenido: null,
      },
    })
  })

  it('costo vacío es 0; precio vacío o inválido se rechaza', () => {
    expect(datosDesdeCampos({ ...BASE, precio: '10' })).toMatchObject({ ok: true, datos: { costoCentavos: 0 } })
    expect(datosDesdeCampos({ ...BASE, precio: '' }).ok).toBe(false)
    expect(datosDesdeCampos({ ...BASE, precio: 'abc' }).ok).toBe(false)
    expect(datosDesdeCampos({ ...BASE, costo: 'x', precio: '1' })).toMatchObject({ ok: false, error: 'El costo no es válido.' })
  })

  // Relevamiento completo 76/77 (corrección de Fable): el punto es de miles SOLO si el entero cumple ^\d{1,3}(\.\d{3})+
  // (con o sin ,dd); si no, y sin coma, sigue siendo decimal como siempre. Lo ambiguo o con letras es inválido.
  it.each([
    ['3.300', 330_000],
    ['3300', 330_000],
    ['3.300,50', 330_050],
    ['3.300,5', 330_050],
    ['1.234.567', 123_456_700],
    ['1.234.567,89', 123_456_789],
    ['1.250', 125_000],
    ['12.50', 1_250],
    ['12.5', 1_250],
    ['3.30', 330],
    ['0.5', 50],
    ['1250,5', 125_050],
    ['1250,50', 125_050],
    ['1250,', 125_000],
    [' 900 ', 90_000],
    ['0', 0],
    ['007', 700],
  ])('centavosDeCampo(%j) = %d', (texto, centavos) => {
    expect(centavosDeCampo(texto)).toBe(centavos)
    expect(importeCampoValido(texto)).toBe(true)
  })

  it.each([
    '3,300',
    '1,234.50',
    '1.234.5',
    '1.23.456',
    '12.345.67',
    '1234.567',
    '12.500,123',
    '3.30,5',
    'abc12',
    '12abc',
    '$3300',
    '-100',
    '1 000',
    ',5',
    '.5',
    '3..300',
    '1000000000',
  ])('centavosDeCampo(%j) es inválido, sin normalizar en silencio', (texto) => {
    expect(centavosDeCampo(texto)).toBeNull()
    expect(importeCampoValido(texto)).toBe(false)
  })

  it('vacío no es inválido (el campo decide si hace falta)', () => {
    expect(centavosDeCampo('  ')).toBeNull()
    expect(importeCampoValido('  ')).toBe(true)
  })

  it('entradaCanonica deja la entrada sin miles para editar', () => {
    expect(entradaCanonica('3.300')).toBe('3300')
    expect(entradaCanonica('12.50')).toBe('12,50')
    expect(entradaCanonica('1.234.567,8')).toBe('1234567,80')
    expect(entradaCanonica('abc')).toBeNull()
  })

  it('datosDesdeCampos usa el mismo parseo y avisa el inválido', () => {
    expect(datosDesdeCampos({ ...BASE, costo: '1.234.567', precio: '3.300,50' })).toMatchObject({
      ok: true,
      datos: { costoCentavos: 123_456_700, precioVentaCentavos: 330_050 },
    })
    expect(datosDesdeCampos({ ...BASE, costo: '12.50', precio: '3.30' })).toMatchObject({
      ok: true,
      datos: { costoCentavos: 1_250, precioVentaCentavos: 330 },
    })
    expect(datosDesdeCampos({ ...BASE, precio: '3,300' })).toEqual({ ok: false, error: 'El precio no es válido.' })
    expect(datosDesdeCampos({ ...BASE, tipo: 'PESABLE', precioKg: '1,234.50', plu: '101' })).toEqual({
      ok: false,
      error: 'El precio por kg no es válido.',
    })
  })

  it('el cursor queda junto a los mismos dígitos al cambiar el formato', () => {
    // «1.2|34.567» → «12|34567»
    expect(digitosAntes('1.234.567', 3)).toBe(2)
    expect(posicionTrasDigitos('1234567', 2)).toBe(2)
    // «12|34567» → «1.2|34.567»
    expect(posicionTrasDigitos('1.234.567', 2)).toBe(3)
    expect(posicionTrasDigitos('3.300', 0)).toBe(0)
    expect(posicionTrasDigitos('3.300', 9)).toBe(5)
  })

  it('importeVisible agrupa de a tres sin «$»', () => {
    expect(importeVisible('3300')).toBe('3.300')
    expect(importeVisible('1234567')).toBe('1.234.567')
    expect(importeVisible('3300,5')).toBe('3.300,5')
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
      fotoUrl: null,
      contenidoMilesimas: null,
      unidadContenido: null,
      controlaStock: false,
      controlaStockEfectivo: false,
      stockMilesimas: null,
      notaVencimiento: null,
    }
    expect(camposDesdeProducto(p)).toMatchObject({ costo: '125,05', precioKg: '12000', plu: '101', precio: '', marca: '' })
  })
})

// RF-16, ADR 0068 (T-PC6-18): contenido neto de la ficha (1 = 1 g o 1 ml, enteros).
describe('contenido neto', () => {
  const NORMAL = { ...BASE, costo: '800', precio: '2600' }

  it('400 g por unidad: se manda en gramos', () => {
    const r = datosDesdeCampos({ ...NORMAL, contenido: '400', unidadContenido: 'G' })
    expect(r.ok && r.datos).toMatchObject({ contenidoMilesimas: 400, unidadContenido: 'G' })
  })

  it('Ml: «2.250» con miles son 2250 ml', () => {
    const r = datosDesdeCampos({ ...NORMAL, contenido: '2.250', unidadContenido: 'ML' })
    expect(r.ok && r.datos).toMatchObject({ contenidoMilesimas: 2250, unidadContenido: 'ML' })
  })

  it('Vacio: sin número manda null/null aunque haya unidad', () => {
    const r = datosDesdeCampos({ ...NORMAL, contenido: '  ', unidadContenido: 'ML' })
    expect(r.ok && r.datos).toMatchObject({ contenidoMilesimas: null, unidadContenido: null })
  })

  it('pesable y precio libre mandan null/null aunque el campo tenga algo', () => {
    const kg = datosDesdeCampos({ ...BASE, tipo: 'PESABLE', precioKg: '1000', plu: '101', contenido: '400', unidadContenido: 'G' })
    expect(kg.ok && kg.datos).toMatchObject({ contenidoMilesimas: null, unidadContenido: null })
    const libre = datosDesdeCampos({ ...BASE, tipo: 'PRECIO_LIBRE', codigoGenerico: '01', margen: '30', contenido: '400', unidadContenido: 'G' })
    expect(libre.ok && libre.datos).toMatchObject({ contenidoMilesimas: null, unidadContenido: null })
  })

  it('texto que no es un entero → error del campo', () => {
    for (const t of ['abc', '1,5', '12.5', '-3']) {
      const r = datosDesdeCampos({ ...NORMAL, contenido: t, unidadContenido: 'G' })
      expect(r).toEqual({ ok: false, error: 'El contenido neto no es válido.', campo: 'contenido' })
    }
  })

  it('camposDesdeProducto: 400 g, 2.250 ml y sin dato (g por defecto)', () => {
    const base = { id: 1, referencia: null, nombre: 'x', marca: null, categoriaId: 2, proveedorId: null, tipo: 'NORMAL', codigoGenerico: null, plu: null, costoCentavos: 0, costoReal: false, precioVentaCentavos: 100, precioKgCentavos: null, margenEstimadoPb: null, precioActualizadoEn: '', activo: true, createdAt: '', updatedAt: '', deletedAt: null, fotoUrl: null, notaVencimiento: null, controlaStock: false, controlaStockEfectivo: false, stockMilesimas: null } as const
    expect(camposDesdeProducto({ ...base, contenidoMilesimas: 400, unidadContenido: 'G' })).toMatchObject({ contenido: '400', unidadContenido: 'G' })
    expect(camposDesdeProducto({ ...base, contenidoMilesimas: 2250, unidadContenido: 'ML' })).toMatchObject({ contenido: '2.250', unidadContenido: 'ML' })
    expect(camposDesdeProducto({ ...base, contenidoMilesimas: null, unidadContenido: null })).toMatchObject({ contenido: '', unidadContenido: 'G' })
  })
})

// RF-92 CP-75 (T-PC6-20, tanda 4a): el costo final de «Sumar impuestos» alimenta costo_centavos; el Cajero no ve el selector.
//
// Contrato nuevo (frontend/src/lib/formProducto.ts):
//   puedeSumarImpuestos(rol: RolOperador | null): boolean   // true solo con DUENO (RN-21: costos solo del Dueño)
//   costoCampoDesdeFinal(finalCentavos: number): string     // entrada canónica del campo Costo: 148800 → «1488»
describe('costo con impuestos en el formulario (RF-92)', () => {
  it('Cajero (y sin rol) no ve el selector ni «Sumar impuestos»; el Dueño sí', () => {
    expect(puedeSumarImpuestos('CAJERO')).toBe(false)
    expect(puedeSumarImpuestos(null)).toBe(false)
    expect(puedeSumarImpuestos('DUENO')).toBe(true)
  })

  it('CP-75: «Usar $1.488» → el campo Costo queda en 1488 y costo_centavos = 148.800', () => {
    const costo = costoCampoDesdeFinal(148_800)
    expect(costo).toBe('1488')
    expect(datosDesdeCampos({ ...BASE, costo, precio: '2000' })).toMatchObject({ ok: true, datos: { costoCentavos: 148_800 } })
  })

  it('centavos sueltos y cero: 136200 → «1362», 6100 → «61», 61 → «0,61», 0 → «0»', () => {
    expect(costoCampoDesdeFinal(136_200)).toBe('1362')
    expect(costoCampoDesdeFinal(6_100)).toBe('61')
    expect(costoCampoDesdeFinal(61)).toBe('0,61')
    expect(costoCampoDesdeFinal(0)).toBe('0')
  })

  it('ida y vuelta: el costo final aplicado vuelve igual a centavos (sin float ni pérdida)', () => {
    for (const c of [1, 61, 99, 100, 148_800, 10_000_000_000]) {
      expect(centavosDeCampo(costoCampoDesdeFinal(c))).toBe(c)
    }
  })

  it('un producto existente conserva su costo final al abrirlo: no se le suma nada solo', () => {
    const base = { id: 1, referencia: null, nombre: 'x', marca: null, categoriaId: 2, proveedorId: 7, tipo: 'NORMAL', codigoGenerico: null, plu: null, costoCentavos: 148_800, costoReal: false, precioVentaCentavos: 200_000, precioKgCentavos: null, margenEstimadoPb: null, precioActualizadoEn: '', activo: true, createdAt: '', updatedAt: '', deletedAt: null, fotoUrl: null, notaVencimiento: null, controlaStock: false, controlaStockEfectivo: false, stockMilesimas: null, contenidoMilesimas: null, unidadContenido: null } as const
    const c = camposDesdeProducto(base)
    expect(c.costo).toBe('1488')
    expect(datosDesdeCampos(c)).toMatchObject({ ok: true, datos: { costoCentavos: 148_800 } })
  })
})

// RF-40 (T-DIS-13): «Margen %» al lado de «Calcular». Arranca con el margen de la categoría y se puede cambiar; el
// margen escrito viaja como margen_pb (gana sobre el de la categoría); vacío usa el de la categoría.
describe('margen propio de «Calcular» (RF-40)', () => {
  const cats = [
    { id: 1, rubroId: 1, nombre: 'Bebidas', margenObjetivoPb: 3000, activo: true, controlaStock: false },
    { id: 2, rubroId: 1, nombre: 'Varios', margenObjetivoPb: 0, activo: true, controlaStock: false },
    { id: 3, rubroId: 1, nombre: 'Fiambres', margenObjetivoPb: 4550, activo: true, controlaStock: false },
  ]
  it('arranca con el margen de la categoría elegida; sin categoría o sin margen, vacío', () => {
    expect(margenInicialDeCategoria(1, cats)).toBe('30')
    expect(margenInicialDeCategoria(3, cats)).toBe('45,5')
    expect(margenInicialDeCategoria(2, cats)).toBe('')
    expect(margenInicialDeCategoria(null, cats)).toBe('')
    expect(margenInicialDeCategoria(99, cats)).toBe('')
  })
  it('margen escrito → margenPb (gana sobre la categoría), también para el precio por kg', () => {
    expect(pedidoSugerencia({ tipo: 'NORMAL', costoCentavos: 80_000, categoriaId: 1, margen: '40,1' })).toEqual({ ok: true, costoCentavos: 80_000, categoriaId: 1, margenPb: 4010 })
    expect(pedidoSugerencia({ tipo: 'PESABLE', costoCentavos: 123_456, categoriaId: null, margen: '25' })).toEqual({ ok: true, costoCentavos: 123_456, categoriaId: null, margenPb: 2500 })
    expect(pedidoSugerencia({ tipo: 'NORMAL', costoCentavos: 80_000, categoriaId: null, margen: '0' })).toEqual({ ok: true, costoCentavos: 80_000, categoriaId: null, margenPb: 0 })
    expect(pedidoSugerencia({ tipo: 'NORMAL', costoCentavos: 80_000, categoriaId: null, margen: '1000' })).toMatchObject({ ok: true, margenPb: 100_000 })
  })
  it('margen vacío usa el de la categoría; sin categoría no se puede calcular', () => {
    expect(pedidoSugerencia({ tipo: 'NORMAL', costoCentavos: 80_000, categoriaId: 1, margen: ' ' })).toEqual({ ok: true, costoCentavos: 80_000, categoriaId: 1, margenPb: null })
    expect(pedidoSugerencia({ tipo: 'NORMAL', costoCentavos: 80_000, categoriaId: null, margen: '' })).toBeNull()
  })
  it('sin costo o precio libre: apagado; margen que no se entiende o pasa 1000 %: aviso', () => {
    expect(pedidoSugerencia({ tipo: 'NORMAL', costoCentavos: null, categoriaId: 1, margen: '30' })).toBeNull()
    expect(pedidoSugerencia({ tipo: 'NORMAL', costoCentavos: 0, categoriaId: 1, margen: '30' })).toBeNull()
    expect(pedidoSugerencia({ tipo: 'PRECIO_LIBRE', costoCentavos: 80_000, categoriaId: 1, margen: '30' })).toBeNull()
    for (const m of ['abc', '-5', '1000,01', '30,555']) {
      expect(pedidoSugerencia({ tipo: 'NORMAL', costoCentavos: 80_000, categoriaId: 1, margen: m })).toEqual({ ok: false, error: MENSAJE_MARGEN_INVALIDO })
    }
    expect(MARGEN_SUGERIDO_MAX_PB).toBe(100_000)
  })
})
