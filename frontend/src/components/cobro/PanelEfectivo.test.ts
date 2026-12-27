// RF-06 RF-67 (auditoría 2026-12-26, U-119): con un solo pago en efectivo «Agregar» no se ve; aparece al recibir de
// menos (ahí empieza un pago en partes). Guarda su lugar para que los billetes no se corran bajo el mouse.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import PanelEfectivo from './PanelEfectivo.svelte'

const agregar = (falta: string | null): string => {
  const html = render(PanelEfectivo, {
    props: {
      tramoId: 1, recibido: '', enviando: false, vuelto: '—', falta,
      teclas: { billete1000: 'F5', billete2000: 'F6', billete10000: 'F7', billete20000: 'F8', justo: 'J' },
      onRecibidoInput: () => {}, onRecibidoKeydown: () => {}, onBillete: () => {}, onAgregar: () => {},
    },
  }).body
  return html.match(/<button[^>]*data-testid="cobro-agregar"[^>]*>/)?.[0] ?? ''
}

describe('«Agregar» en efectivo', () => {
  it('sin nada que agregar no se ve', () => {
    expect(agregar(null)).toMatch(/class="[^"]*\binvisible\b/)
  })

  it('al recibir de menos se ve y se puede tocar', () => {
    expect(agregar('$500')).not.toBe('')
    expect(agregar('$500')).not.toMatch(/\binvisible\b|\sdisabled[\s=>]/)
  })
})
