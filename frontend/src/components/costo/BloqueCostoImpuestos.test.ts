// RF-92 (T-DIS-13): «Sumar impuestos» se despliega dentro del formulario, sin ventana. HTML del servidor (render de
// svelte/server); los cálculos con la API van en e2e/costo-impuestos.spec.ts.
import { readFileSync } from 'node:fs'
import { render } from 'svelte/server'
import { describe, expect, it, vi } from 'vitest'
import type { ClienteCostoImpuestos, EstadoCosto } from '../../lib/costoImpuestos'
import BloqueCostoImpuestos from './BloqueCostoImpuestos.svelte'

const cliente: ClienteCostoImpuestos = { calcular: vi.fn(async () => []) }
const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const props = (estado: EstadoCosto, abierto: boolean) => ({ estado, abierto, cliente, alAlternar: () => {}, alCosto: () => {} })

describe('BloqueCostoImpuestos (RF-92)', () => {
  it('cerrado: solo el botón, con aria-expanded=false', () => {
    const h = render(BloqueCostoImpuestos, { props: props({ modo: 'FINAL', ivaPb: 2100, otros: '0', neto: '' }, false) }).body
    expect(h).toMatch(/data-testid="sumar-impuestos"[^>]*aria-expanded="false"|aria-expanded="false"[^>]*data-testid="sumar-impuestos"/)
    expect(h).not.toContain('costo-modo-sumar')
  })
  it('abierto en «Falta sumar»: precio del proveedor, IVA, otros y desglose en el mismo formulario', () => {
    const h = render(BloqueCostoImpuestos, { props: { ...props({ modo: 'SUMAR', ivaPb: 1050, otros: '3', neto: '' }, true), nota: 'Así pasa los precios Sur.' } }).body
    const t = texto(h)
    expect(h).toContain('id="costo-precio"')
    expect(h).toContain('data-testid="costo-iva-1050"')
    expect(t).toContain('Precio que te pasó el proveedor')
    expect(t).toContain('IVA 10,5 %')
    expect(t).toContain('Otros impuestos 3 %')
    expect(t).toContain('Costo final')
    expect(t).toContain('Así pasa los precios Sur.')
    expect(h).not.toContain('role="dialog"')
  })
  it('abierto en «Ya es el precio final»: no pide el precio del proveedor', () => {
    const h = render(BloqueCostoImpuestos, { props: props({ modo: 'FINAL', ivaPb: 2100, otros: '0', neto: '' }, true) }).body
    expect(h).toContain('data-testid="costo-modo-final"')
    expect(h).not.toContain('id="costo-precio"')
    expect(texto(h)).toContain('ya es el final')
  })
  it('la ficha del producto ya no abre una ventana para los impuestos', () => {
    const src = readFileSync('src/components/productos/FormProducto.svelte', 'utf8')
    expect(src).not.toContain('ModalCostoImpuestos')
    expect(src).toContain('BloqueCostoImpuestos')
  })
})
