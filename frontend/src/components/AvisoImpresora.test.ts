// RF-39, RF-47 (auditoría 2026-12-26, U-006 y U-004): una sola franja por la impresora y se cierra con la ✕.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { AvisoImpresora as Aviso, ObjetoImpresora } from '../lib/impresora'
import AvisoImpresora from './AvisoImpresora.svelte'

const aviso = (objeto: ObjetoImpresora, mensaje: string, estado: Aviso['estado'] = 'descartado'): Aviso => ({ estado, objeto, numeroTicket: 1, dispositivoId: 1, mensaje })
const html = (avisos: Partial<Record<ObjetoImpresora, Aviso>>): string =>
  render(AvisoImpresora, { props: { avisos: { ticket: null, cajon: null, caja: null, ...avisos }, onCerrar: () => {} } }).body

describe('AvisoImpresora', () => {
  it('ticket y cajón: una franja, el cajón primero y una sola ✕', () => {
    const h = html({ ticket: aviso('ticket', 'No se imprimió el ticket 1.'), cajon: aviso('cajon', 'No se pudo abrir el cajón.') })
    expect(h.match(/role="alert"/g)).toHaveLength(1)
    expect(h.match(/Cerrar aviso/g)?.length).toBe(h.match(/<button/g)!.length * 2) // nombre y title de la única ✕
    expect(h.match(/<button/g)).toHaveLength(1)
    expect(h.indexOf('No se pudo abrir el cajón.')).toBeLessThan(h.indexOf('No se imprimió el ticket 1.'))
    expect(h).toContain('data-testid="aviso-impresora-ticket"')
    expect(h).toContain('data-testid="aviso-impresora-cajon"')
  })
  it('mientras solo reintenta va en ámbar; si algo se descartó, en rojo', () => {
    expect(html({ ticket: aviso('ticket', 'Reintentando.', 'reintentando') })).toContain('data-tono="aviso"')
    expect(html({ ticket: aviso('ticket', 'Reintentando.', 'reintentando'), cajon: aviso('cajon', 'Sin cajón.') })).toContain('data-tono="error"')
  })
})
