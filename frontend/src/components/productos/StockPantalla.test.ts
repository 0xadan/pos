// Pantalla de stock (RF-19, RN-05, RN-15, RN-21, T-PC6-04). Vitest corre en node: HTML del servidor (render) y
// la fuente para los invariantes que dependen del DOM; los clics van en e2e/stock.spec.ts.
import { readFileSync } from 'node:fs'
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { Categoria, ClienteProductos, Rubro } from '../../lib/productosApi'
import FilaStock from './FilaStock.svelte'
import ModalAjustarStock from './ModalAjustarStock.svelte'
import RubrosCategorias from './RubrosCategorias.svelte'

const noop = () => {}
const txt = (h: string) => h.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const fuente = (f: string) => readFileSync(new URL(f, import.meta.url), 'utf8')

const rubros: Rubro[] = [{ id: 1, nombre: 'Almacén', activo: true }]
const categorias: Categoria[] = [
  { id: 1, rubroId: 1, nombre: 'General', margenObjetivoPb: 3000, activo: true, controlaStock: false },
  { id: 2, rubroId: 1, nombre: 'Fiambrería', margenObjetivoPb: 3000, activo: true, controlaStock: true },
]
function cats(p: { stockActivo: boolean; duenoVerificado: boolean }): string {
  return render(RubrosCategorias, { props: { productosApi: {} as ClienteProductos, rubros, categorias, alCambiar: async () => {}, alVolver: noop, ...p } }).body
}

describe('Categorías: columna y casilla de stock (RF-19, RN-21)', () => {
  it('Dueño verificado con control global: columna Sí/No y casilla', () => {
    const h = cats({ stockActivo: true, duenoVerificado: true })
    expect(txt(h)).toContain('Stock')
    expect([...h.matchAll(/data-testid="cat-stock"[^>]*>([^<]*)</g)].map((m) => m[1])).toEqual(['No', 'Sí'])
    expect(h).toContain('data-testid="cat-controlar"')
    expect(txt(h)).toContain('Controlar stock')
  })
  it('control global apagado con Dueño verificado: sin columna ni casilla', () => {
    const h = cats({ stockActivo: false, duenoVerificado: true })
    expect(h).not.toContain('cat-stock')
    expect(h).not.toContain('cat-controlar')
    expect(txt(h)).not.toContain('Stock')
  })
  it('Cajero o Dueño sin verificar: columna sí, casilla no', () => {
    const h = cats({ stockActivo: true, duenoVerificado: false })
    expect(h).toContain('data-testid="cat-stock"')
    expect(h).not.toContain('cat-controlar')
  })
  it('el POST/PUT de categoría solo manda controla_stock si puede y cambió', () => {
    const f = fuente('./RubrosCategorias.svelte')
    expect(f).toContain('controlaStockAEnviar(puedeMarcar, catControla, catControlaInicial)')
  })
})

describe('Ficha: fila de stock', () => {
  const vista = { visible: true, casilla: true, ajustar: true, stock: '12 unidades', porCategoria: false }
  it('casilla, stock y botón', () => {
    const h = render(FilaStock, { props: { vista, controla: true, onControla: noop, onAjustar: noop } }).body
    expect(txt(h)).toContain('Controlar stock')
    expect(txt(h)).toContain('Stock 12 unidades')
    expect(h).toContain('data-testid="stock-ajustar"')
    expect(h).toMatch(/data-testid="stock-controlar"[^>]*checked|checked[^>]*data-testid="stock-controlar"/)
  })
  it('Cajero: solo el stock; categoría: leyenda; sin vista: nada', () => {
    const c = render(FilaStock, { props: { vista: { ...vista, casilla: false, ajustar: false }, controla: false, onControla: noop, onAjustar: noop } }).body
    expect(c).not.toContain('stock-controlar')
    expect(c).not.toContain('stock-ajustar')
    expect(txt(c)).toContain('12 unidades')
    const k = render(FilaStock, { props: { vista: { ...vista, porCategoria: true }, controla: false, onControla: noop, onAjustar: noop } }).body
    expect(txt(k)).toContain('Lo controla la categoría.')
    const n = render(FilaStock, { props: { vista: { visible: false, casilla: false, ajustar: false, stock: null, porCategoria: false }, controla: false, onControla: noop, onAjustar: noop } }).body
    expect(n).not.toContain('fila-stock')
  })
  it('FormProducto no manda controla_stock sin casilla ni en el alta (RN-21)', () => {
    const f = fuente('./FormProducto.svelte')
    expect(f).toContain('controlaStockAEnviar(vistaStock.casilla && id !== null && producto !== null')
    expect(f).toContain('<FilaStock')
  })
})

describe('Modal «Ajustar stock» (RF-19, RN-15)', () => {
  const props = { productoId: 7, nombre: 'Huevos maple x 30', pesable: false, stockActualMilesimas: 10000, releerStock: async () => 0, onCerrar: noop, onHecho: noop }
  it('unidades: título, stock actual, teclado y botón apagado hasta escribir', () => {
    const h = render(ModalAjustarStock, { props }).body
    const t = txt(h)
    expect(t).toContain('Ajustar stock · Huevos maple x 30')
    expect(t).toContain('Stock actual 10 unidades')
    expect(t).toContain('Stock nuevo')
    expect(t).toContain('Motivo')
    for (const k of ['7', '8', '9', '4', '5', '6', '1', '2', '3', '00', '0', '⌫']) expect(h).toContain(`data-tecla="${k}"`)
    expect(h).toMatch(/<button[^>]*data-testid="ajustar-stock-confirmar"[^>]*disabled|<button[^>]*disabled[^>]*data-testid="ajustar-stock-confirmar"/)
    expect(h).not.toContain('ajustar-stock-aviso')
  })
  it('pesable: gramos y stock actual negativo en kg', () => {
    const h = render(ModalAjustarStock, { props: { ...props, pesable: true, stockActualMilesimas: -450 } }).body
    expect(txt(h)).toContain('Stock nuevo en gramos')
    expect(txt(h)).toContain('−0,450 kg')
  })
  it('RN-15: es un diálogo (MarcoModal) y la vista de Productos ignora la lectura con diálogo abierto, con sonido de error', () => {
    expect(render(ModalAjustarStock, { props }).body).toContain('role="dialog"')
    const v = fuente('../../views/Productos.svelte')
    expect(v).toMatch(/if \(hayOtroDialogo\(\)\) audio\.error\(\)/)
  })
})
