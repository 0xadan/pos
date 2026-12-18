// RF-15, RF-16, RN-15, T-DIS-12 (propuesta 0058): un solo modal «Etiquetas y carteles» con variante caja o gestion.
import { describe, expect, it } from 'vitest'
import { existsSync, readFileSync } from 'node:fs'

const fuente = readFileSync(new URL('./ModalEtiquetas.svelte', import.meta.url), 'utf8')
const productos = readFileSync(new URL('../views/Productos.svelte', import.meta.url), 'utf8')

describe('ModalEtiquetas único', () => {
  it('no queda el modal duplicado de Productos', () => {
    expect(existsSync(new URL('./productos/ModalEtiquetas.svelte', import.meta.url))).toBe(false)
    expect(productos).toContain("from '../components/ModalEtiquetas.svelte'")
    expect(productos).toContain('variante="gestion"')
  })

  it('las dos variantes conservan sus testid y la pestaña Carteles es para el Dueño en ambas', () => {
    expect(fuente).toContain("'modal-etiquetas' : 'modal-etiquetas-gestion'")
    expect(fuente).toContain("'titulo-etiquetas' : 'titulo-etiquetas-gestion'")
    expect(fuente).toContain('{#if esDueno}')
    expect(fuente).toContain('<ColaCarteles')
  })

  it('la lectura se ignora (false) en Carteles y con Modelos abierto, en las dos variantes (RN-15)', () => {
    expect(fuente).toMatch(/if \(!enEtiquetas \|\| modelosAbierto\) return false/)
    expect(productos).toContain('ok === false && audio.error()')
  })

  it('Esc y Alt+V cierran solo en la variante gestion (en la caja los maneja ella)', () => {
    expect(fuente).toContain('if (esCaja || teclaUsada(ev) || ev.repeat) return')
  })
})
