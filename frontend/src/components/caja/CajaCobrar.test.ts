// RF-10 (auditoría 2026-12-26, U-090): sin un CUIT listo, «Pedir factura» está apagado y dice por qué.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { VentaTicket } from '../../lib/ticket'
import CajaCobrar from './CajaCobrar.svelte'

const venta = (facturarManual: boolean) =>
  ({ id: 1, estado: 'EnCurso', items: [{ id: 1, tipo: 'NORMAL', cantidadMilesimas: 1000 }], unidades: 1, totalFinalCentavos: 150_000, facturarManual }) as unknown as VentaTicket
const html = (sinCuit: boolean, marcada = false) =>
  render(CajaCobrar, { props: { venta: venta(marcada), enviando: false, teclaCobrar: 'Espacio', sinCuit, onCobrar: () => {} } }).body
const boton = (h: string) => /<button[^>]*data-testid="boton-factura"[^>]*>/.exec(h)![0]

describe('CajaCobrar: Pedir factura', () => {
  it('sin CUIT listo: apagado, con el motivo al lado', () => {
    const h = html(true)
    expect(boton(h)).toContain('disabled')
    expect(h).toContain('No hay un CUIT listo')
  })
  it('con CUIT: encendido y sin motivo', () => {
    const h = html(false)
    expect(boton(h)).not.toMatch(/\sdisabled[\s=>]/)
    expect(h).not.toContain('No hay un CUIT listo')
  })
  it('ya marcada, se puede sacar aunque no haya CUIT', () => expect(boton(html(true, true))).not.toMatch(/\sdisabled[\s=>]/))
})

describe('CajaCobrar: un solo nombre (propuesta 0161-11)', () => {
  it('marcada sigue diciendo «Pedir factura», sin «Con factura», y el total no cambia', () => {
    const h = html(false, true)
    expect(h).toMatch(/data-testid="ticket-factura-marca"[^>]*>Pedir factura</)
    expect(h).not.toContain('Con factura')
    expect(h).toContain('$1.500')
  })
})
