// T-DIS-07 tanda 1, D4: genérico conocido > pesable por rubro > rubro > tipo > «etiqueta».
// Contrato esperado en frontend/src/lib/iconoProducto.ts:
//   type NombreIcono = 'fiambre' | 'pan' | 'facturas' | 'verdura' | 'huevos' | 'oferta' | 'almacen'
//                    | 'bebida' | 'lacteo' | 'perfumeria' | 'balanza' | 'etiqueta'   (12, los de IconoProducto.svelte)
//   iconoDe(p: Pick<ProductoPanel,'nombre'|'tipo'|'codigoGenerico'|'rubroNombre'>): NombreIcono
// RF-28 RF-63 HU-02 ADR 0076.
import { describe, expect, it } from 'vitest'
import { iconoDe } from './iconoProducto'
import type { ProductoPanel } from './panel'

type P = Pick<ProductoPanel, 'nombre' | 'tipo' | 'codigoGenerico' | 'rubroNombre'>
const generico = (codigo: string, nombre: string, rubroNombre: string): P => ({ nombre, tipo: 'PRECIO_LIBRE', codigoGenerico: codigo, rubroNombre })
const pesable = (nombre: string, rubroNombre: string): P => ({ nombre, tipo: 'PESABLE', codigoGenerico: null, rubroNombre })
const normal = (nombre: string, rubroNombre: string): P => ({ nombre, tipo: 'NORMAL', codigoGenerico: null, rubroNombre })

describe('iconoDe: genéricos 01–06 por nombre (Main)', () => {
  it.each([
    ['01', 'Fiambres', 'Fiambrería', 'fiambre'],
    ['02', 'Pan', 'Panadería', 'pan'],
    ['03', 'Facturas', 'Panadería', 'facturas'],
    ['04', 'Verdulería', 'Verdulería', 'verdura'],
    ['05', 'Huevos', 'Almacén', 'huevos'],
    ['06', 'Oferta', 'Almacén', 'oferta'],
  ] as const)('%s %s → %s', (cod, nombre, rubro, icono) => {
    expect(iconoDe(generico(cod, nombre, rubro))).toBe(icono)
  })

  it('el genérico conocido gana al rubro y no depende de mayúsculas ni acentos', () => {
    expect(iconoDe(generico('03', 'FACTURAS', 'Panadería'))).toBe('facturas')
    expect(iconoDe(generico('04', 'verduleria', 'Almacén'))).toBe('verdura')
  })
})

describe('iconoDe: pesables por rubro, rubro, tipo y reserva', () => {
  it('pesable de Fiambrería (Jamón cocido) → fiambre; de Verdulería → verdura', () => {
    expect(iconoDe(pesable('Jamón cocido', 'Fiambrería'))).toBe('fiambre')
    expect(iconoDe(pesable('Tomate', 'Verdulería'))).toBe('verdura')
  })

  it('pesable de un rubro sin ícono propio → balanza', () => {
    expect(iconoDe(pesable('Pollo arrollado', 'Rotisería'))).toBe('balanza')
  })

  it('producto común: un ícono por rubro', () => {
    expect(iconoDe(normal('Arroz Gallo Oro 1 kg', 'Almacén'))).toBe('almacen')
    expect(iconoDe(normal('Cerveza Quilmes lata', 'Bebidas'))).toBe('bebida')
    expect(iconoDe(normal('Leche La Serenísima 1 L', 'Lácteos'))).toBe('lacteo')
    expect(iconoDe(normal('Rexona Desodorante', 'Perfumería'))).toBe('perfumeria')
    expect(iconoDe(normal('Pan lactal', 'Panadería'))).toBe('pan')
  })

  it('precio libre sin coincidencia (código 07) y rubro desconocido → etiqueta', () => {
    expect(iconoDe(generico('07', 'Varios', 'Otros'))).toBe('etiqueta')
    expect(iconoDe(normal('Hielo 2 kg', 'Rotisería'))).toBe('etiqueta')
    expect(iconoDe({ nombre: '', tipo: 'NORMAL', codigoGenerico: null, rubroNombre: '' })).toBe('etiqueta')
  })
})

describe('iconoDe: sin código genérico no hay ícono del genérico', () => {
  it('precio libre sin código llamado «Pan» o «Huevos» no se lleva el ícono del genérico', () => {
    expect(iconoDe({ nombre: 'Pan', tipo: 'PRECIO_LIBRE', codigoGenerico: null, rubroNombre: 'Otros' })).toBe('etiqueta')
    expect(iconoDe({ nombre: 'Huevos', tipo: 'PRECIO_LIBRE', codigoGenerico: null, rubroNombre: 'Otros' })).toBe('etiqueta')
  })
  it('producto común «Pan» con código genérico null tampoco: va por su rubro', () => {
    expect(iconoDe({ nombre: 'Pan', tipo: 'NORMAL', codigoGenerico: null, rubroNombre: 'Otros' })).toBe('etiqueta')
    expect(iconoDe({ nombre: 'Pan', tipo: 'NORMAL', codigoGenerico: null, rubroNombre: 'Almacén' })).toBe('almacen')
  })
})
