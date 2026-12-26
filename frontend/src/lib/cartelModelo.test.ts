// RF-16 (T-DIS-14, ADR 0078): modelos de cartel subidos por el Dueño en el modal «Cartel». Las claves de la galería,
// los textos de cada marca (sin cuentas: formato de lo que dice `Partes`) y qué modelo se puede elegir en qué medio.
import { describe, expect, it } from 'vitest'
import type { Partes } from './cartelesApi'
import { idSubido, queTraeCartel, rellenoDeCartel, subidoDe, textosDeCartel, vanEnMedio } from './cartelModelo'
import { elegirModelo, rearmar, seleccionInicial } from './cartelesModal'
import { reemplazarMarcasDe, tieneMarcaDePrecio } from './etiquetaModelo'

const PARTES: Partes = {
  oferta_id: 5,
  version: '0123456789abcdef',
  tipo: 'PRECIO',
  estado: 'ACTIVA',
  vigente_ahora: true,
  titulo: 'Aceite',
  banda: '',
  comercio: 'Almacén Don José',
  productos: [
    { producto_id: 1, nombre: 'Aceite Natura 1,5 L', cantidad_milesimas: 1000, pesable: false, presentacion: 'Botella de 1,5 L', codigo_barras: '7790060023684', precio_normal_centavos: 450000, importe_centavos: 450000 },
  ],
  precio_centavos: 399000,
  antes_centavos: 450000,
  ahorro_centavos: 51000,
  porcentaje: 11,
  cada_una_centavos: null,
  condicion: null,
  descuento_centavos: null,
  descuento_pb: null,
  precio_unidad: { unidad: 'L', por_unidad_centavos: 266000, por_100_centavos: 26600, llevando: null },
  vigencia: { desde: '2026-12-14T03:00:00Z', hasta: '2026-12-19T03:00:00Z', dias: 5, dias_semana: [], solo_hoy: false, texto: 'Hasta el sábado' },
  modelos: { vertical: ['precio_gigante'], horizontal: ['precio_gigante'], tira: ['cinta'], a4: ['precio'] },
}

describe('claves de la galería', () => {
  it('ida y vuelta', () => {
    expect(idSubido(7)).toBe('subido:7')
    expect(subidoDe('subido:7')).toBe(7)
    expect(subidoDe('precio_gigante')).toBeNull()
    expect(subidoDe('subido:0')).toBeNull()
    expect(subidoDe('subido:x')).toBeNull()
    expect(subidoDe(null)).toBeNull()
  })
  it('solo en la Epson', () => {
    expect(vanEnMedio('mostrador')).toBe(true)
    expect(vanEnMedio('gondola')).toBe(true)
    expect(vanEnMedio('estante')).toBe(true)
    expect(vanEnMedio('vidriera')).toBe(false)
  })
})

describe('textosDeCartel', () => {
  it('cada marca con el formato de la pantalla', () => {
    expect(textosDeCartel(PARTES)).toEqual({
      nombre: 'Aceite Natura 1,5 L',
      precio: '$3.990',
      precio_antes: '$4.500',
      ahorro: '$510',
      porcentaje: '11 %',
      condicion: '',
      vigencia: 'Hasta el sábado',
      precio_kilo: '',
      precio_100g: '',
      precio_litro: '$2.660',
      precio_100ml: '$266',
      presentacion: 'Botella de 1,5 L',
      comercio: 'Almacén Don José',
    })
    expect(rellenoDeCartel(PARTES).codigoBarras).toBe('7790060023684')
  })
  it('por cantidad: la condición es la banda; un combo lleva el título y sin código', () => {
    const t = textosDeCartel({ ...PARTES, banda: 'LLEVANDO 3', precio_unidad: { unidad: 'KG', por_unidad_centavos: 100000, por_100_centavos: 10000, llevando: 3 } })
    expect(t.condicion).toBe('LLEVANDO 3')
    expect(t.precio_kilo).toBe('$1.000')
    expect(t.precio_100g).toBe('$100')
    expect(t.precio_litro).toBe('')
    const combo = { ...PARTES, tipo: 'COMBO' as const, titulo: 'Fernet + Coca', productos: [PARTES.productos[0], { ...PARTES.productos[0], producto_id: 2, nombre: 'Coca' }] }
    expect(textosDeCartel(combo).nombre).toBe('Fernet + Coca')
    expect(rellenoDeCartel(combo).codigoBarras).toBeNull()
  })
  it('por kilo: el precio, el de antes y el ahorro son siempre los del kilo, también en fiambrería; los 100 g tienen su marca (0130)', () => {
    const jamon = (destacar: 'KG' | '100'): Partes => ({
      ...PARTES,
      productos: [{ ...PARTES.productos[0], nombre: 'Jamón', pesable: true, presentacion: null, precio_normal_centavos: 1_490_000 }],
      precio_centavos: 1_190_000, antes_centavos: 1_490_000, ahorro_centavos: 300_000,
      precio_unidad: { unidad: 'KG', por_unidad_centavos: 1_190_000, por_100_centavos: 119_000, llevando: null, destacar, antes_por_100_centavos: 149_000, ahorro_por_100_centavos: 30_000 },
    })
    for (const d of ['KG', '100'] as const) {
      expect(textosDeCartel(jamon(d)), d).toMatchObject({ precio: '$11.900', precio_antes: '$14.900', ahorro: '$3.000', precio_kilo: '$11.900', precio_100g: '$1.190', presentacion: 'el kilo' })
    }
  })
  it('se reemplaza en una sola pasada: un nombre con marcas sale tal cual', () => {
    const t = textosDeCartel({ ...PARTES, productos: [{ ...PARTES.productos[0], nombre: '{{precio}}' }] })
    expect(reemplazarMarcasDe('{{nombre}} a {{precio}}', t)).toBe('{{precio}} a $3.990')
    expect(reemplazarMarcasDe('{{otra}}', t)).toBe('{{otra}}')
    expect(tieneMarcaDePrecio('Litro {{precio_litro}}')).toBe(true)
    expect(tieneMarcaDePrecio('{{nombre}}')).toBe(false)
  })
})

describe('elegir un modelo subido', () => {
  const sel = seleccionInicial(PARTES, null)
  it('se elige en la Epson si está en la lista de subidos', () => {
    expect(sel.medio).toBe('mostrador')
    expect(elegirModelo(sel, PARTES, 'subido:3', [3]).modelo).toBe('subido:3')
    expect(elegirModelo(sel, PARTES, 'subido:4', [3]).modelo).toBe(sel.modelo)
    expect(elegirModelo({ ...sel, medio: 'vidriera', modelo: 'precio' }, PARTES, 'subido:3', [3]).modelo).toBe('precio')
  })
  it('rearmar lo conserva mientras exista; dado de baja, vuelve al fijo', () => {
    const con = elegirModelo(sel, PARTES, 'subido:3', [3])
    expect(rearmar(con, PARTES, null, [3]).modelo).toBe('subido:3')
    expect(rearmar(con, PARTES, null, []).modelo).toBe('precio_gigante')
  })
})

describe('queTraeCartel', () => {
  it('nombra las marcas en orden y el código de barras', () => {
    expect(queTraeCartel(['precio', 'nombre', 'vigencia'], true)).toEqual(['Nombre', 'Precio', 'Vigencia', 'Código de barras'])
  })
})
