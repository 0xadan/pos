// RF-08, RN-03, CP-06, ADR 0002: dos transferencias iguales se distinguen por el final del código del comprobante.
import type { ComponentProps } from 'svelte'
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { CandidataTransferencia, CobroQR } from '../lib/cobroQR'
import type { PagoParcialCobro } from '../lib/cobro'
import EsperaTransferencia from './EsperaTransferencia.svelte'

const visible = (h: string) =>
  h
    .replace(/<!--[^>]*-->/g, '')
    .replace(/<span class="sr-only">.*?<\/span>/g, '')
    .replace(/<[^>]+>/g, '')
    .replace(/\s+/g, ' ')

const candidata = (id: number, e2eFin: string): CandidataTransferencia => ({ id, montoCentavos: 530_000, creado: '2026-12-25T14:20:00Z', e2eFin })

function pantalla(datos: Partial<CobroQR>, props: Partial<ComponentProps<typeof EsperaTransferencia>> = {}): string {
  const cobro: CobroQR = {
    ventaId: 1, numero: 1, estado: 'EsperandoPago', cuentaCobroId: 1, montoCentavos: 530_000, venceEn: '2026-12-25T14:30:00Z',
    sinConexion: false, mensaje: '', imprimir: false, revisarPago: false, limitado: false, reintentoEn: null,
    medio: 'TRANSFERENCIA', ventanaHasta: '2026-12-25T14:30:00Z', cuotas: 0, recargoPb: 0, recargoCentavos: 0,
    requiereAccion: false, cancelacionPendiente: false, candidatas: [], ...datos,
  }
  return render(EsperaTransferencia, { props: { cobro, enviando: false, onAccion: () => {}, onConfirmar: () => {}, ...props } }).body
}

describe('EsperaTransferencia', () => {
  it('cada renglón muestra «termina en» con el final del código, también para el lector de pantalla', () => {
    const h = pantalla({ candidatas: [candidata(1001, '4F7K2Q'), candidata(1002, '9B3X1Z')] })
    expect(visible(h)).toContain('operación 1001 · termina en 4F7K2Q')
    expect(visible(h)).toContain('operación 1002 · termina en 9B3X1Z')
    expect(h).toMatch(/aria-label="[^"]*operación 1001, termina en 4F7K2Q"/)
  })

  it('la ya usada en otra venta también lo muestra', () => {
    const h = pantalla({ candidatas: [candidata(1001, '4F7K2Q')], usadas: [{ ...candidata(1003, '7C5D8E'), ventaNumeroTicket: 12 }] })
    expect(visible(h)).toContain('operación 1003 · termina en 7C5D8E')
  })

  it('sin el código no dice «termina en»', () => {
    expect(pantalla({ candidatas: [candidata(1001, '')] })).not.toContain('termina en')
  })
})

// RF-08 (propuesta 0128, lámina 0128-1).
describe('Atender a otro mientras llega', () => {
  const BOTON = 'transf-atender-otro'
  const con = { onAtenderAOtro: () => {}, teclaAtender: 'F9', avisa: true }

  it('se ofrece mientras no apareció ninguna, con la tecla a la vista y separado de «Cancelar el cobro»', () => {
    const h = pantalla({}, con)
    expect(visible(h)).toMatch(/Atender a otro mientras llega\s*F9/)
    expect(h.indexOf('Cancelar el cobro')).toBeLessThan(h.indexOf(BOTON))
    expect(visible(h)).toContain('te avisamos cuando llegue la transferencia')
    expect(visible(pantalla({}, { ...con, avisa: false }))).not.toContain('te avisamos')
  })

  it('no se ofrece con una transferencia a la vista, en un pago en partes ni terminada', () => {
    const parte = { medio: 'EFECTIVO', montoCentavos: 100 } as PagoParcialCobro
    expect(pantalla({ candidatas: [candidata(1001, '')] }, con)).not.toContain(BOTON)
    expect(pantalla({}, { ...con, restoCentavos: 100 })).not.toContain(BOTON)
    expect(pantalla({}, { ...con, pagados: [parte] })).not.toContain(BOTON)
    expect(pantalla({ estado: 'Vencido' }, con)).not.toContain(BOTON)
    // Una parte que se pasó a mano no se cobró: el ticket puede ir a espera.
    expect(pantalla({}, { ...con, pagados: [{ ...parte, pasadoManual: true }] })).toContain(BOTON)
  })

  it('sin internet y con la búsqueda terminada también', () => {
    expect(pantalla({ sinConexion: true }, con)).toContain(BOTON)
    expect(pantalla({ ventanaHasta: '2020-01-01T00:00:00Z' }, con)).toContain(BOTON)
  })
})

// F-022 (auditoría 2026-12-26): sin «La ventana de búsqueda terminó».
describe('EsperaTransferencia con la búsqueda terminada', () => {
  it.each([[[]], [[candidata(1001, '4F7K2Q')]]])('lo dice en palabras comunes', (candidatas) => {
    const t = visible(pantalla({ candidatas, ventanaHasta: '2020-01-01T00:00:00Z' }))
    expect(t).not.toContain('ventana')
    expect(t).toContain(candidatas.length > 0 ? 'Dejamos de buscar. Elegí la transferencia o cargala a mano.' : 'No apareció. Podés revisar ahora')
  })
})
