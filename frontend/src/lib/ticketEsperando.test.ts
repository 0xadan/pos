// RF-08, RF-80, RN-23, ADR 0113: transferencia que coincide con un ticket sin cobrar.
import { describe, expect, it } from 'vitest'
import { cobroRecibidoDeJSON, contarCobrosPendientes, type CobroRecibido, type EstadoCuentaCobros } from './cobrosRecibidos'
import { etiquetaMotivoARevisar } from './cobrosFacturacion'
import { categoriaCobro } from './cobrosRecibidosVista'
import { dondeTicket, textoAvisoTicket, textoRetomarYCobrar, textoTicketEnEspera, ticketsSinCobrar } from './ticketEsperando'

const JSON_COBRO = {
  id: 1, cuenta_cobro_id: 1, cuenta_nombre: 'Local', operacion_id: '600', monto_centavos: 850_000, fecha_pago: '2026-12-24T14:25:00Z',
  tipo: 'TRANSFERENCIA_CVU', estado: 'ARevisar', pago_id: null, venta_numero_ticket: null, e2e_fin: null, motivo_a_revisar: 'ticket_en_espera',
  tickets: [{ venta_id: 7, numero_ticket: 12, hora: '2026-12-24T14:20:00Z', total_centavos: 850_000, en_espera: true }],
}
const cuentas = [{ cuentaCobroId: 1, verCobros: true }] as unknown as EstadoCuentaCobros[]

describe('ticket en espera (ADR 0113)', () => {
  it('lee el motivo y los tickets', () => {
    const c = cobroRecibidoDeJSON(JSON_COBRO)
    expect(c.motivoARevisar).toBe('ticket_en_espera')
    expect(c.tickets).toEqual([{ ventaId: 7, numeroTicket: 12, hora: '2026-12-24T14:20:00Z', totalCentavos: 850_000, enEspera: true }])
    expect(etiquetaMotivoARevisar('ticket_en_espera')).toBe('Coincide con un ticket sin cobrar')
  })

  it('el aviso dice monto y hora de Buenos Aires, sin nombre', () => {
    const c = cobroRecibidoDeJSON({ ...JSON_COBRO, nombre_pagador: 'Juan P.' })
    const texto = textoAvisoTicket(c.montoCentavos, c.tickets!)
    expect(texto).toEqual({ titulo: 'Llegaron $8.500 por transferencia.', texto: 'Coincide con el ticket en espera de las 11:20.' })
    expect(JSON.stringify(texto)).not.toContain('Juan')
    const dos = [...c.tickets!, { ...c.tickets![0]!, ventaId: 8, hora: '2026-12-24T14:40:00Z' }]
    expect(textoAvisoTicket(c.montoCentavos, dos).texto).toContain('los tickets de las 11:20 y las 11:40')
    expect(dondeTicket({ enEspera: false, estado: 'Cancelada' })).toBe('descartado')
  })

  it('«Retomar y cobrar» dice qué pasa con el ticket abierto y, si hay varios, cuál es (propuesta 0128)', () => {
    const t = { hora: '2026-12-24T14:20:00Z', totalCentavos: 850_000 }
    expect(textoRetomarYCobrar(t, false, false)).toBe('Retomar y cobrar')
    expect(textoRetomarYCobrar(t, true, false)).toBe('Dejar este en espera y cobrar')
    expect(textoRetomarYCobrar(t, false, true)).toBe('Retomar y cobrar el de las 11:20 · $8.500')
    expect(textoRetomarYCobrar(t, true, true)).toBe('Dejar este en espera y cobrar el de las 11:20 · $8.500')
  })

  it('al dejarlo en espera promete avisar solo si la cuenta tiene «Ver cobros»', () => {
    expect(textoTicketEnEspera(true, 'Q').texto).toBe('Te avisamos cuando llegue la transferencia.')
    expect(textoTicketEnEspera(false, 'Q').texto).toBe('Cuando te muestre la transferencia, retomalo con Q.')
  })

  it('para el aviso cuentan solo los tickets que siguen sin cobrar', () => {
    const t = cobroRecibidoDeJSON(JSON_COBRO).tickets![0]!
    const con = (estado: string) => ({ ...t, estado })
    expect(ticketsSinCobrar(['Cancelada', 'Pausada', 'Confirmada', 'EnCurso', 'EsperandoPago'].map(con)).map((x) => x.estado)).toEqual(['Pausada', 'EnCurso', 'EsperandoPago'])
    expect(ticketsSinCobrar([t])).toEqual([t])
    expect(ticketsSinCobrar(undefined)).toEqual([])
  })

  it('el contador «A revisar» no cuenta los ya unidos a una venta', () => {
    const libre = cobroRecibidoDeJSON(JSON_COBRO)
    const unido: CobroRecibido = { ...libre, id: 2, pagoId: 9, ventaNumeroTicket: 12 }
    expect(contarCobrosPendientes([libre, unido], cuentas)).toBe(1)
    expect(categoriaCobro(unido)).toBe('facturados')
    expect(categoriaCobro(libre)).toBe('revisar')
  })
})
