// RF-27 T-DIS-04 (carril D, lienzo Ayuda): cuatro columnas por tema con el texto corto del catálogo
// (testdata/teclado/catalogo.json, el mismo que lee Go); manda el catálogo, no el lienzo.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { Atajo } from './teclado'
import { columnasAyuda, compactarTeclas, unirTeclas } from './ayudaColumnas'
import { ETAPA_ACTUAL, FILAS_MEDIO_COBRO, filasAyuda, filasFijas } from '../teclado/mapa'
import { ACCIONES_IMPLEMENTADAS } from '../teclado/acciones'

const CATALOGO = JSON.parse(readFileSync(new URL('../../../testdata/teclado/catalogo.json', import.meta.url), 'utf8')) as { acciones: Atajo[] }
const FIJAS = [...filasFijas(['0', '1', '2', '3', '4', '5', '6', '7', '8', '9', '*', 'Enter', 'Esc', ',', '.']), ...FILAS_MEDIO_COBRO]

describe('unirTeclas', () => {
  it('flechas con espacio, Alt seguidas con rango', () => {
    expect(unirTeclas(['↑', '↓'])).toBe('↑ ↓')
    expect(unirTeclas(['Alt+1', 'Alt+2', 'Alt+3', 'Alt+4', 'Alt+5'])).toBe('Alt+1…5')
    expect(unirTeclas(['F5'])).toBe('F5')
  })
})

describe('columnasAyuda con el catálogo real', () => {
  const cols = columnasAyuda(filasAyuda(CATALOGO.acciones, ACCIONES_IMPLEMENTADAS, ETAPA_ACTUAL), FIJAS)

  it('cuatro columnas en el orden del lienzo', () => {
    expect(cols.map((c) => c.titulo)).toEqual(['Venta', 'Cobro y panel', 'Turno y dinero', 'Otros'])
  })
  it('cada acción del catálogo aparece una vez', () => {
    const acciones = cols.flatMap((c) => c.filas.flatMap((f) => f.acciones))
    expect(acciones.sort()).toEqual(CATALOGO.acciones.map((a) => a.accion).sort())
  })
  it('entra sin scroll: hasta 13 filas por columna (cuerpo del lienzo de 1240×612)', () => {
    for (const c of cols) expect(c.filas.length, c.titulo).toBeLessThanOrEqual(13)
  })
  it('las que comparten texto van en una fila', () => {
    const venta = cols[0].filas
    expect(venta.find((f) => f.texto === 'Moverse por las líneas')).toMatchObject({ tecla: '↑ ↓', acciones: ['linea_anterior', 'linea_siguiente'] })
    expect(cols[1].filas.find((f) => f.texto === 'Pestañas del panel')?.tecla).toBe('Alt+1…5')
  })
  it('las de etapas posteriores, en gris con su etapa', () => {
    const otros = cols[3].filas
    // T-PC4-02 (cambio a propósito): cambiar_usuario (U) ya está habilitada y no lleva «· PC-4».
    const fU = cols.flatMap((c) => c.filas).find((f) => f.acciones[0] === 'cambiar_usuario')
    expect(fU).toMatchObject({ disponible: true })
    expect(fU?.texto).not.toContain('PC-4')
    // T-PC6-04 (cambio a propósito, RF-19): stock_articulo (Alt+S) ya está habilitada, sin «PC-6».
    const fS = otros.find((f) => f.acciones[0] === 'stock_articulo')
    expect(fS).toMatchObject({ disponible: true })
    expect(fS?.texto).not.toContain('PC-6')
  })
  it('las teclas fijas también están, con texto corto', () => {
    const fijas = cols.flatMap((c) => c.filas.filter((f) => f.fija).map((f) => `${f.tecla}=${f.texto}`))
    expect(fijas).toEqual(expect.arrayContaining(['N*=Multiplicar cantidad', '01…09=Genérico (importe libre)', 'Enter=Agregar o confirmar', 'Esc=Volver o limpiar', 'Alt+1…5=Medio de pago (cobro)', '0…9=Monto (cobro)']))
    expect(fijas).toHaveLength(8)
  })
})

describe('columnasAyuda sin tema (backend viejo)', () => {
  it('todo cae en «Otros» con la descripción larga', () => {
    const cols = columnasAyuda(
      [{ accion: 'cobrar', tecla: 'Espacio', descripcion: 'Cobrar el ticket', modo: 'escaneo', disponible: true, nota: null }],
      [],
    )
    expect(cols[3].filas).toEqual([{ acciones: ['cobrar'], texto: 'Cobrar el ticket', tecla: 'Espacio', disponible: true, fija: false }])
  })
})

// T-DIS-04 (comparador, 10): «Bloqueadas» entra en dos o tres renglones sin truncar (táctil: sin title).
describe('compactarTeclas', () => {
  it('agrupa Ctrl+0…9 y las Ctrl+letra y deja las demás', () => {
    const t = ['F12', 'Alt', 'Ctrl+R', 'Ctrl+W', 'Ctrl++', 'Ctrl+Tab']
    expect(compactarTeclas(t)).toBe('F12, Alt, Ctrl+R W + Tab')
    const todas = [
      'F12', 'Alt', 'Ctrl+R', 'Ctrl+W', 'Ctrl+Q', 'Ctrl+P', 'Ctrl+F', 'Ctrl++', 'Ctrl+-', 'Ctrl+Tab',
      'Ctrl+1', 'Ctrl+2', 'Ctrl+3', 'Ctrl+4', 'Ctrl+5', 'Ctrl+6', 'Ctrl+7', 'Ctrl+8', 'Ctrl+9',
      'Ctrl+0', 'Ctrl+L', 'Ctrl+T', 'Ctrl+N', 'Ctrl+U', 'Ctrl+Shift+Supr', 'Shift+F10',
    ]
    expect(compactarTeclas(todas)).toBe('F12, Alt, Ctrl+Shift+Supr, Shift+F10, Ctrl+0…9, Ctrl+R W Q P F + - Tab L T N U')
  })
  it('sin los diez dígitos no los resume', () => {
    expect(compactarTeclas(['Ctrl+1', 'Ctrl+2'])).toBe('Ctrl+1 2')
    expect(compactarTeclas(['N', 'L'])).toBe('N, L')
  })
})
