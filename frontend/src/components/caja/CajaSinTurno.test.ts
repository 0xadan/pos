// RF-20, RF-91, RF-43, RF-10 (propuesta 0059, punto 3): lo pendiente bajo «Abrir turno», solo si hay algo y sin
// robar el foco al lector (RN-15). Se prueba el HTML de svelte/server; los clics van en e2e.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import CajaSinTurno from './CajaSinTurno.svelte'

const base = { onAbrirTurno: () => {} }
const pago = (proveedorNombre: string, diasParaVencer: number) => ({ datos: { proveedorNombre, diasParaVencer } })
const html = (extra: Record<string, unknown> = {}): string => render(CajaSinTurno, { props: { ...base, ...extra } }).body

describe('CajaSinTurno: pendientes', () => {
  it('sin pendientes queda como siempre: sin lista', () => {
    const h = html()
    expect(h).toContain('El turno está cerrado')
    expect(h).toContain('Abrir turno')
    expect(h).not.toContain('sin-turno-pendientes')
  })

  it('notas, facturas y pagos: cada uno con su cantidad y su destino', () => {
    const h = html({ notasPendientes: 2, facturasPendientes: 1, pagos: [pago('Distribuidora Sur', 1), pago('Otro', 1), pago('Otro más', 1)] })
    expect(h).toContain('2 notas del turno anterior')
    expect(h).toContain('1 factura sin terminar.')
    expect(h).toContain('Se reintenta sola.')
    expect(h).toContain('Pago a Distribuidora Sur y 2 más.')
    expect(h).toContain('href="#/facturacion-pendiente"')
    expect(h).toContain('href="#/compras"')
    expect(h.match(/tabindex="-1"/g)?.length).toBeGreaterThanOrEqual(4)
  })

  it('un solo pago dice a quién y cuándo', () => {
    const h = html({ pagos: [pago('Distribuidora Sur', 1)] })
    expect(h).toContain('Pago a Distribuidora Sur.')
    expect(h).toContain('Vence mañana · solo el Dueño')
  })

  it('una sola nota va en singular y sin las demás filas', () => {
    const h = html({ notasPendientes: 1 })
    expect(h).toContain('1 nota del turno anterior')
    expect(h).not.toContain('pendiente-facturas')
    expect(h).not.toContain('pendiente-pagos')
  })
})
