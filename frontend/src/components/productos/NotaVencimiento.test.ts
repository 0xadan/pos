// RF-36: estado inicial de la nota de vencimiento (render de servidor, sin DOM); el clic, el 400 y el Cajero van en
// e2e/productos-nota-vencimiento.spec.ts.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import NotaVencimiento from './NotaVencimiento.svelte'
import type { ClienteProductos } from '../../lib/productosApi'

const productosApi = { cambiarNotaVencimiento: vi.fn() } as unknown as ClienteProductos
const html = (nota: string | null) => render(NotaVencimiento, { props: { productoId: 7, nota, productosApi, alGuardar: () => {} } }).body

describe('NotaVencimiento (RF-36)', () => {
  it('sin nota: contador 0 / 120, «Guardar nota» deshabilitado, sin maxlength ni error', () => {
    const h = html(null)
    expect(h).toContain('0 / 120')
    expect(h).toContain('Guardar nota')
    expect(h).toMatch(/<button[^>]*disabled/)
    expect(h).not.toContain('maxlength')
    expect(h).not.toContain('role="alert"')
  })

  it('con nota guardada: contador y «✓ Guardada»', () => {
    const h = html('Vence 22/12, queda 1 pieza')
    expect(h).toContain('26 / 120')
    expect(h).toContain('✓ Guardada')
    expect(h).toContain('data-estado="guardada"')
  })

  it('una nota guardada de más de 120 letras muestra el error del contrato', () => {
    const h = html('a'.repeat(121))
    expect(h).toContain('121 / 120')
    expect(h).toContain('✕ La nota de vencimiento puede tener hasta 120 letras.')
  })

  it('Dueño (T-DIS-23): sin «Guardar nota»; la nota se guarda con el «Guardar» de la ficha', () => {
    const h = render(NotaVencimiento, { props: { productoId: 7, nota: null, productosApi, alGuardar: () => {}, conBoton: false } }).body
    expect(h).not.toContain('Guardar nota')
    expect(h).not.toContain('nota-boton')
    expect(h).toContain('Por ejemplo: vence el 20/01, vender primero')
  })
})
