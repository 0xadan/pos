// RF-20, RF-91, RF-43, RF-10 (propuesta 0059, punto 3): lo pendiente bajo «Abrir turno», solo si hay algo y sin
// robar el foco al lector (RN-15). Se prueba el HTML de svelte/server; los clics van en e2e.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import CajaSinTurno from './CajaSinTurno.svelte'

const base = {
  mostrarCobros: false, cobros: [], cuentas: [], resaltados: [] as number[], cargando: false, actualizando: false,
  error: null, onAbrirTurno: () => {}, onActualizar: () => {},
}
const html = (extra: Record<string, unknown> = {}): string => render(CajaSinTurno, { props: { ...base, ...extra } }).body

describe('CajaSinTurno: pendientes', () => {
  it('sin pendientes queda como siempre: sin lista', () => {
    const h = html()
    expect(h).toContain('Abrir turno (F)')
    expect(h).not.toContain('sin-turno-pendientes')
  })

  it('notas, facturas y pagos: cada uno con su cantidad y su destino', () => {
    const h = html({ notasPendientes: 2, facturasPendientes: 1, pagosPorVencer: 3 })
    expect(h).toContain('2 notas pendientes')
    expect(h).toContain('1 factura sin CAE')
    expect(h).toContain('3 pagos a proveedores por vencer')
    expect(h).toContain('href="#/facturacion-pendiente"')
    expect(h).toContain('href="#/compras"')
    expect(h.match(/tabindex="-1"/g)?.length).toBeGreaterThanOrEqual(4)
  })

  it('una sola nota va en singular y sin las demás filas', () => {
    const h = html({ notasPendientes: 1 })
    expect(h).toContain('1 nota pendiente')
    expect(h).not.toContain('pendiente-facturas')
    expect(h).not.toContain('pendiente-pagos')
  })
})
