// RF-13 @PC-1 "Aumento masivo de precios": validación del pedido en la
// interfaz (porcentaje en puntos básicos, importe en centavos, solo positivos,
// al menos un filtro), cuerpo JSON y formateo de la vista previa. El cálculo
// vive solo en el backend. Plan T-PC1-20, tanda C.
//
// Contrato que asumen estas pruebas (frontend/src/lib/aumento.ts):
//
//   export type TipoAumento = 'PORCENTAJE' | 'IMPORTE'
//   export interface FiltroAumento {
//     categoriaId: number | null; rubroId: number | null; marca: string; proveedorId: number | null
//   }
//   export interface PedidoAumento {
//     filtro: FiltroAumento; tipo: TipoAumento; valorPb: number; valorCentavos: number  // el que no aplica va en 0
//   }
//   export interface FilaAumento {
//     productoId: number; nombre: string; campo: 'PRECIO' | 'PRECIO_KG'; antesCentavos: number; despuesCentavos: number
//   }
//   export const MENSAJE_FILTRO_VACIO: string
//   export const MENSAJE_VALOR_INVALIDO: string
//   export function parsearPorcentajeAumento(texto: string): number | null   // pb 1..1.000.000
//   export function parsearImporteAumento(texto: string): number | null      // centavos > 0
//   export function filtroVacio(f: FiltroAumento): boolean                   // marca con espacios = vacía
//   export function validarAumento(f: FiltroAumento, tipo: TipoAumento, texto: string):
//     { ok: true; pedido: PedidoAumento } | { ok: false; error: string }
//   export function cuerpoAumento(p: PedidoAumento): {
//     filtro: { categoria_id: number; rubro_id: number; marca: string; proveedor_id: number }  // sin filtro = 0 / ""
//     tipo: TipoAumento; valor_pb: number; valor_centavos: number
//   }
//   export function formatearFilaAumento(f: FilaAumento):
//     { nombre: string; campo: string; antes: string; despues: string }  // campo: 'Precio' | 'Precio por kg'
import { describe, expect, it } from 'vitest'
import {
  MENSAJE_FILTRO_VACIO,
  MENSAJE_VALOR_INVALIDO,
  cuerpoAumento,
  filtroVacio,
  formatearFilaAumento,
  parsearImporteAumento,
  parsearPorcentajeAumento,
  validarAumento,
  type FiltroAumento,
} from './aumento'

const SIN_FILTRO: FiltroAumento = { categoriaId: null, rubroId: null, marca: '', proveedorId: null }
const BEBIDAS: FiltroAumento = { ...SIN_FILTRO, categoriaId: 3 }

describe('parsearPorcentajeAumento (RF-13): % → puntos básicos', () => {
  it.each([
    ['10', 1_000],
    ['2,5', 250],
    ['2.5', 250],
    [' 15 ', 1_500],
    ['0,01', 1],
    ['-5', -500],
    ['-2,5', -250],
    ['10000', 1_000_000],
  ])('"%s" → %i pb', (texto, pb) => {
    expect(parsearPorcentajeAumento(texto)).toBe(pb)
  })

  it.each(['', '   ', '0', '0,00', '-100', '2,555', 'diez', '10000,01', '1e3'])('"%s" se rechaza', (texto) => {
    expect(parsearPorcentajeAumento(texto)).toBeNull()
  })
})

describe('parsearImporteAumento (RF-13): $ → centavos', () => {
  it.each([
    ['150', 15_000],
    ['0,50', 50],
    ['1250,5', 125_050],
    ['-100', -10_000],
  ])('"%s" → %i', (texto, centavos) => {
    expect(parsearImporteAumento(texto)).toBe(centavos)
  })

  it.each(['', '0', '0,00', '-', 'cien', '1.250,5'])('"%s" se rechaza', (texto) => {
    expect(parsearImporteAumento(texto)).toBeNull()
  })
})

describe('filtroVacio (RF-13): hace falta al menos un filtro', () => {
  it('sin filtros, o marca con solo espacios, está vacío', () => {
    expect(filtroVacio(SIN_FILTRO)).toBe(true)
    expect(filtroVacio({ ...SIN_FILTRO, marca: '   ' })).toBe(true)
  })

  it('cualquier filtro alcanza', () => {
    expect(filtroVacio(BEBIDAS)).toBe(false)
    expect(filtroVacio({ ...SIN_FILTRO, rubroId: 1 })).toBe(false)
    expect(filtroVacio({ ...SIN_FILTRO, marca: 'Coca' })).toBe(false)
    expect(filtroVacio({ ...SIN_FILTRO, proveedorId: 2 })).toBe(false)
  })
})

describe('validarAumento (RF-13)', () => {
  it('+10% a Bebidas → pedido PORCENTAJE con 1.000 pb', () => {
    expect(validarAumento(BEBIDAS, 'PORCENTAJE', '10')).toEqual({
      ok: true,
      pedido: { filtro: BEBIDAS, tipo: 'PORCENTAJE', valorPb: 1_000, valorCentavos: 0 },
    })
  })

  it('+$150 → pedido IMPORTE en centavos', () => {
    expect(validarAumento(BEBIDAS, 'IMPORTE', '150')).toEqual({
      ok: true,
      pedido: { filtro: BEBIDAS, tipo: 'IMPORTE', valorPb: 0, valorCentavos: 15_000 },
    })
  })

  it('sin filtro → error de filtro', () => {
    expect(validarAumento(SIN_FILTRO, 'PORCENTAJE', '10')).toEqual({ ok: false, error: MENSAJE_FILTRO_VACIO })
  })

  it.each([
    ['PORCENTAJE', '0'],
    ['PORCENTAJE', ''],
    ['IMPORTE', '0'],
    ['IMPORTE', ''],
  ] as const)('%s "%s" → error de valor', (tipo, texto) => {
    expect(validarAumento(BEBIDAS, tipo, texto)).toEqual({ ok: false, error: MENSAJE_VALOR_INVALIDO })
  })

  it('los mensajes están en castellano y son distintos', () => {
    expect(MENSAJE_FILTRO_VACIO).not.toBe('')
    expect(MENSAJE_VALOR_INVALIDO).not.toBe('')
    expect(MENSAJE_FILTRO_VACIO).not.toBe(MENSAJE_VALOR_INVALIDO)
  })
})

describe('cuerpoAumento (RF-13): JSON del backend', () => {
  it('filtros ausentes van en 0 / "" y la marca sin espacios alrededor', () => {
    expect(
      cuerpoAumento({
        filtro: { categoriaId: 3, rubroId: null, marca: '  Coca ', proveedorId: null },
        tipo: 'PORCENTAJE',
        valorPb: 1_000,
        valorCentavos: 0,
      }),
    ).toEqual({
      filtro: { categoria_id: 3, rubro_id: 0, marca: 'Coca', proveedor_id: 0 },
      tipo: 'PORCENTAJE',
      valor_pb: 1_000,
      valor_centavos: 0,
    })
  })

  it('importe', () => {
    expect(
      cuerpoAumento({
        filtro: { categoriaId: null, rubroId: 1, marca: '', proveedorId: 2 },
        tipo: 'IMPORTE',
        valorPb: 0,
        valorCentavos: 15_000,
      }),
    ).toEqual({
      filtro: { categoria_id: 0, rubro_id: 1, marca: '', proveedor_id: 2 },
      tipo: 'IMPORTE',
      valor_pb: 0,
      valor_centavos: 15_000,
    })
  })
})

describe('formatearFilaAumento (RF-13): antes/después de la vista previa', () => {
  it('precio por unidad', () => {
    expect(
      formatearFilaAumento({ productoId: 1, nombre: 'Gaseosa 2,25 L', campo: 'PRECIO', antesCentavos: 250_000, despuesCentavos: 275_000 }),
    ).toEqual({ nombre: 'Gaseosa 2,25 L', campo: 'Precio', antes: '$2.500', despues: '$2.750' })
  })

  it('pesable: precio por kg con centavos', () => {
    expect(
      formatearFilaAumento({ productoId: 2, nombre: 'Queso cremoso', campo: 'PRECIO_KG', antesCentavos: 850_050, despuesCentavos: 935_100 }),
    ).toEqual({ nombre: 'Queso cremoso', campo: 'Precio por kg', antes: '$8.500,50', despues: '$9.351' })
  })
})
