// T-AND2-02, RF-42 RN-30 @AND-2: qué ve cada persona en la hoja de la calculadora (lámina 04k).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import HojaMayorista from '../componentes/HojaMayorista.svelte'
import type { Ficha } from '../lib/fichaCelular'

const nada = () => {}
const ficha = (extra: Partial<Ficha> = {}) =>
  ({ id: 1, nombre: 'Aceite Natura 900 ml', pesable: false, sinPrecioFijo: false, costo: 241_000, conGanancia: true, packs: { '779': 1, '1779': 12 }, categoriaId: 1, proveedor: null, ...extra }) as Ficha
const hoja = (f: Ficha, guardar: boolean, codigo = '779') =>
  render(HojaMayorista, {
    props: { ficha: f, codigo, guardar, guardado: nada, cerrar: nada, mayorista: { sugerido: () => null, proveedores: () => Promise.resolve([]), guardar: () => Promise.resolve('guardado' as const) } },
  }).body.replace(/<!--.*?-->/g, '')

describe('la hoja de la calculadora', () => {
  it('recién leído: el último costo y «Guardar» apagado', () => {
    const h = hoja(ficha(), true)
    expect(h).toContain('Tu último costo: $2.410,00')
    expect(h).toMatch(/disabled[^>]*>Guardar este costo/)
  })
  it('el código de un pack trae las unidades puestas', () => {
    expect(hoja(ficha(), true, '1779')).toMatch(/name="unidades"[^>]*value="12"|value="12"[^>]*name="unidades"/)
  })
  it('el Encargado no guarda y sin conexión no ve el costo', () => {
    const h = hoja(ficha({ costo: null, conGanancia: false, deCopia: new Date() }), false)
    expect(h).toContain('Tu último costo se ve con conexión')
    expect(h).not.toContain('Guardar')
  })
  it('RN-29 sin conexión se guarda igual y dice de cuándo son los precios', () => {
    const h = hoja(ficha({ deCopia: new Date() }), true)
    expect(h).toContain('Precios de la copia de hoy')
    expect(h).toContain('Guardar este costo')
    expect(h).not.toContain('hace falta conexión')
  })
  it('lo que va por peso pide un solo dato, y un genérico no se guarda', () => {
    const h = hoja(ficha({ pesable: true }), true)
    expect(h).toContain('Precio por kilo')
    expect(h).not.toContain('Unidades')
    expect(hoja(ficha({ sinPrecioFijo: true }), true)).not.toContain('Guardar')
  })
})
