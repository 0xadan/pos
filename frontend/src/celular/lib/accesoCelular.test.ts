// T-AND1-04 tanda 4, RF-99 RN-30 CP-124 CP-128: qué ve cada rol en el celular.
import { describe, expect, it } from 'vitest'
import { botonesDe, conMas, puedeVer, rotuloRol } from './accesoCelular'

const partes = (hash: string) => hash.replace(/^#\//, '').split('/')

describe('rótulos', () => {
  it('tres roles, tres palabras', () => {
    expect([rotuloRol('DUENO'), rotuloRol('CAJERO'), rotuloRol('ENCARGADO')]).toEqual(['Dueño', 'Cajero', 'Encargado'])
  })
})

describe('inicio de la vista simple', () => {
  it('Encargado y Dueño tienen cinco botones; el Cajero, tres', () => {
    const cinco = ['Ver un precio', 'Producto nuevo', 'Etiquetas', 'Ofertas', 'Pedidos']
    expect(botonesDe('ENCARGADO').map((b) => b.texto)).toEqual(cinco)
    expect(botonesDe('DUENO').map((b) => b.texto)).toEqual(cinco)
    expect(botonesDe('CAJERO').map((b) => b.texto)).toEqual(cinco.slice(0, 3))
  })
  it('«Más» solo para Cajero y Dueño', () => {
    expect([conMas('CAJERO'), conMas('DUENO'), conMas('ENCARGADO')]).toEqual([true, true, false])
  })
})

describe('rutas', () => {
  it.each(['#/mas/vender', '#/mas/clientes', '#/mas/clientes/3/cobrar', '#/mas/cobros', '#/mas/avisos'])('%s no es del Encargado', (h) => {
    expect(puedeVer('ENCARGADO', partes(h))).toBe(false)
  })
  it.each(['#/ofertas', '#/pedidos', '#/compras/ofertas', '#/compras/pedidos', '#/imprimir/carteles'])('%s no es del Cajero', (h) => {
    expect(puedeVer('CAJERO', partes(h))).toBe(false)
    expect(puedeVer('ENCARGADO', partes(h))).toBe(true)
    expect(puedeVer('DUENO', partes(h))).toBe(true)
  })
  it('el tablero, solo el Dueño; lo que vence, también el Cajero (RF-79, CP-105)', () => {
    const quienes = (h: string) => (['DUENO', 'CAJERO', 'ENCARGADO'] as const).map((r) => puedeVer(r, partes(h)))
    for (const h of ['#/inicio/hoy', '#/mas/hoy']) expect(quienes(h)).toEqual([true, false, false])
    for (const h of ['#/productos/vencen', '#/mas/vencen']) expect(quienes(h)).toEqual([true, true, false])
  })
  it('avisos, solo el Dueño; lo demás, todos', () => {
    expect(puedeVer('CAJERO', partes('#/mas/avisos'))).toBe(false)
    expect(puedeVer('DUENO', partes('#/mas/avisos'))).toBe(true)
    for (const h of ['#/inicio', '#/precio', '#/productos/4', '#/productos/nuevo', '#/compras', '#/imprimir', '#/mas', '#/escanear']) {
      expect(puedeVer('ENCARGADO', partes(h))).toBe(true)
      expect(puedeVer('CAJERO', partes(h))).toBe(true)
    }
  })
})

// T-AND1-03, RN-24.
describe('asistente', () => {
  it('solo el Dueño', () => {
    expect((['DUENO', 'CAJERO', 'ENCARGADO'] as const).map((r) => puedeVer(r, ['asistente']))).toEqual([true, false, false])
  })
})
