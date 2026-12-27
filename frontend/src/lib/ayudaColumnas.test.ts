// RF-27 (lámina C-Teclas): cinco columnas con el texto corto del catálogo
// (testdata/teclado/catalogo.json, el mismo que lee Go); manda el catálogo, no el lienzo.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { Atajo } from './teclado'
import { columnasAyuda, compactarTeclas, unirTeclas } from './ayudaColumnas'
import { ETAPA_ACTUAL, FILAS_ESPERA, FILAS_MEDIO_COBRO, filasAyuda, filasFijas } from '../teclado/mapa'
import { ACCIONES_IMPLEMENTADAS } from '../teclado/acciones'

const CATALOGO = JSON.parse(readFileSync(new URL('../../../testdata/teclado/catalogo.json', import.meta.url), 'utf8')) as { acciones: Atajo[] }
const FIJAS = [...filasFijas(['0', '1', '2', '3', '4', '5', '6', '7', '8', '9', '*', 'Enter', 'Esc', ',', '.']), ...FILAS_MEDIO_COBRO, ...FILAS_ESPERA]

describe('unirTeclas', () => {
  it('flechas con espacio, Alt seguidas con rango', () => {
    expect(unirTeclas(['↑', '↓'])).toBe('↑ ↓')
    expect(unirTeclas(['Alt+1', 'Alt+2', 'Alt+3', 'Alt+4', 'Alt+5'])).toBe('Alt+1…5')
    expect(unirTeclas(['F5'])).toBe('F5')
  })
})

describe('columnasAyuda con el catálogo real', () => {
  const cols = columnasAyuda(filasAyuda(CATALOGO.acciones, ACCIONES_IMPLEMENTADAS, ETAPA_ACTUAL), FIJAS)

  it('cinco columnas en el orden de la lámina', () => {
    expect(cols.map((c) => c.titulo)).toEqual(['Vender', 'Ticket', 'Caja y turno', 'Al cobrar', 'Ir a'])
  })
  it('cada acción del catálogo aparece una vez', () => {
    const acciones = cols.flatMap((c) => c.filas.flatMap((f) => f.acciones))
    expect(acciones.sort()).toEqual(CATALOGO.acciones.map((a) => a.accion).sort())
  })
  it('entra sin scroll: hasta 13 filas por columna', () => {
    for (const c of cols) expect(c.filas.length, c.titulo).toBeLessThanOrEqual(13)
  })
  it('F3 dice que también sirve esperando una transferencia (RF-08, propuesta 0128)', () => {
    expect(cols[1].filas.find((f) => f.acciones[0] === 'enviar_espera')).toMatchObject({ tecla: 'F3', texto: 'Mandar a espera (también esperando una transferencia)' })
  })
  it('las que comparten texto van en una fila', () => {
    expect(cols[0].filas.find((f) => f.texto === 'Renglón arriba o abajo')).toMatchObject({ tecla: '↑ ↓', acciones: ['linea_anterior', 'linea_siguiente'] })
    expect(cols[4].filas.find((f) => f.texto === 'Pestañas de rápidos')?.tecla).toBe('Alt+1…5')
    expect(cols[3].filas.find((f) => f.texto === 'Medio de pago')?.tecla).toBe('Alt+1…5')
  })
  it('sumar y restar uno van juntas (RF-27, propuesta 0161-35); ventas es una sola entrada (0161-6)', () => {
    expect(cols[0].filas.find((f) => f.texto === 'Sumar o restar uno')).toMatchObject({ tecla: '+ -', disponible: true, acciones: ['sumar_uno', 'restar_uno'] })
    expect(cols[4].filas.find((f) => f.acciones[0] === 'consultar_ventas')?.texto).toBe('Ventas y devoluciones')
  })
  it('las habilitadas no llevan etapa', () => {
    // T-PC4-02 y T-PC6-04: cambiar_usuario (U) y stock_articulo (Alt+S) ya están habilitadas.
    const todas = cols.flatMap((c) => c.filas)
    for (const [accion, etapa] of [['cambiar_usuario', 'PC-4'], ['stock_articulo', 'PC-6']]) {
      const f = todas.find((x) => x.acciones[0] === accion)
      expect(f).toMatchObject({ disponible: true })
      expect(f?.texto).not.toContain(etapa)
    }
  })
  it('las teclas fijas también están, con texto corto', () => {
    const fijas = cols.flatMap((c) => c.filas.filter((f) => f.fija).map((f) => `${f.tecla}=${f.texto}`))
    expect(fijas).toEqual(expect.arrayContaining(['3* y el código=Varios iguales', '01…09=Genérico (importe libre)', 'Enter=Confirmar', 'Esc=Volver', '0…9=Escribir el monto']))
    // Auditoría 2026-12-25, I1: en un importe el «.» del teclado principal separa miles; no es decimal.
    expect(fijas).toContain(',=Decimales (o el punto del numérico)')
    // CP-98 (propuesta 0138): las teclas de «Tickets en espera».
    expect(cols[1].filas.filter((f) => f.fija).map((f) => `${f.tecla}=${f.texto}`)).toEqual(['1…9=En espera: retomar ese', 'Tab=En espera: poner seña'])
    expect(fijas).toHaveLength(9)
  })
})

describe('columnasAyuda con una acción que no está en la lámina', () => {
  it('va a «Ir a» con su texto', () => {
    const cols = columnasAyuda(
      [{ accion: 'accion_nueva', tecla: 'Ñ', descripcion: 'Algo nuevo', modo: 'escaneo', disponible: true, nota: null }],
      [],
    )
    expect(cols[4].filas).toEqual([{ acciones: ['accion_nueva'], texto: 'Algo nuevo', tecla: 'Ñ', disponible: true, fija: false }])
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
