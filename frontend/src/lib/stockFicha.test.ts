// Fila de stock de la ficha y permisos (RF-19, RN-05, RN-21, T-PC6-04).
import { describe, expect, it } from 'vitest'
import { aplicarTeclaStock } from './stock'
import { controlaStockAEnviar, decidirAlternarStock, textoStockCategoria, vistaFilaStock, type EntradaFilaStock } from './stockFicha'

const base: EntradaFilaStock = {
  global: true,
  duenoVerificado: true,
  categorias: [
    { id: 1, controlaStock: false },
    { id: 2, controlaStock: true },
  ],
  producto: { tipo: 'NORMAL', categoriaId: 1, controlaStock: true, controlaStockEfectivo: true, stockMilesimas: 12000 },
}

describe('vistaFilaStock (RF-19, RN-05)', () => {
  it('Dueño verificado con control: casilla, stock y botón', () => {
    expect(vistaFilaStock(base)).toEqual({ visible: true, casilla: true, ajustar: true, stock: '12 unidades', porCategoria: false })
  })
  it('control global apagado: sin fila aunque sea el Dueño verificado', () => {
    expect(vistaFilaStock({ ...base, global: false }).visible).toBe(false)
  })
  it('alta antes del primer guardar y precio libre: sin fila', () => {
    expect(vistaFilaStock({ ...base, producto: null }).visible).toBe(false)
    expect(vistaFilaStock({ ...base, producto: { ...base.producto!, tipo: 'PRECIO_LIBRE' } }).visible).toBe(false)
  })
  it('Cajero o Dueño sin verificar: solo el stock, sin casilla ni botón; sin control, nada', () => {
    expect(vistaFilaStock({ ...base, duenoVerificado: false })).toEqual({ visible: true, casilla: false, ajustar: false, stock: '12 unidades', porCategoria: false })
    const sin = { ...base.producto!, controlaStock: false, controlaStockEfectivo: false, stockMilesimas: null }
    expect(vistaFilaStock({ ...base, duenoVerificado: false, producto: sin }).visible).toBe(false)
  })
  it('Dueño verificado sin control: casilla, sin stock ni botón', () => {
    const sin = { ...base.producto!, controlaStock: false, controlaStockEfectivo: false, stockMilesimas: null }
    expect(vistaFilaStock({ ...base, producto: sin })).toEqual({ visible: true, casilla: true, ajustar: false, stock: null, porCategoria: false })
  })
  it('lo controla la categoría: casilla sin marcar, «Lo controla la categoría.» y pesable en kg', () => {
    const p = { tipo: 'PESABLE' as const, categoriaId: 2, controlaStock: false, controlaStockEfectivo: true, stockMilesimas: 3250 }
    expect(vistaFilaStock({ ...base, producto: p })).toEqual({ visible: true, casilla: true, ajustar: true, stock: '3,250 kg', porCategoria: true })
  })
})

describe('controla_stock solo si puede y cambió (RN-21)', () => {
  it('Cajero nunca lo manda', () => {
    expect(controlaStockAEnviar(false, true, false)).toBeUndefined()
  })
  it('Dueño verificado: solo si cambió', () => {
    expect(controlaStockAEnviar(true, true, true)).toBeUndefined()
    expect(controlaStockAEnviar(true, true, false)).toBe(true)
    expect(controlaStockAEnviar(true, false, true)).toBe(false)
  })
  it('columna de categorías', () => {
    expect(textoStockCategoria(true)).toBe('Sí')
    expect(textoStockCategoria(false)).toBe('No')
  })
})

describe('teclado del stock nuevo', () => {
  it('dígitos, 00 y borrar; sin ceros a la izquierda', () => {
    expect(aplicarTeclaStock('', '2')).toBe('2')
    expect(aplicarTeclaStock('2', '4')).toBe('24')
    expect(aplicarTeclaStock('4', '00')).toBe('400')
    expect(aplicarTeclaStock('', '0')).toBe('0')
    expect(aplicarTeclaStock('0', '5')).toBe('5')
    expect(aplicarTeclaStock('24', '⌫')).toBe('2')
    expect(aplicarTeclaStock('', '⌫')).toBe('')
    expect(aplicarTeclaStock('5', ',')).toBe('5')
  })
})

describe('Alt+S en la caja (RF-19, RN-15)', () => {
  it('sin elegido nada; sin control, error; con control, alterna', () => {
    expect(decidirAlternarStock(undefined)).toBe('nada')
    expect(decidirAlternarStock({ controlaStockEfectivo: false })).toBe('error')
    expect(decidirAlternarStock({ controlaStockEfectivo: true })).toBe('alternar')
  })
})
