// RF-56, D41: «Fondo quitado» deja volver a la foto anterior.
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import ModalAntesDespues from './ModalAntesDespues.svelte'

const html = (props: Record<string, unknown>) =>
  render(ModalAntesDespues, { props: { antes: 'data:image/png;base64,AA==', despues: '/api/productos/12/foto?v=ab12', onVolver: () => {}, onCerrar: () => {}, ...props } as never }).body
const boton = (h: string) => h.match(/<button[^>]*data-testid="foto-volver-anterior"[^>]*>/)?.[0]

describe('ModalAntesDespues (RF-56)', () => {
  it('ofrece «Volver a la anterior» junto a «Listo»', () => {
    const h = html({})
    expect(boton(h)).toBeDefined()
    expect(h).toContain('Volver a la anterior')
    expect(h).toContain('Listo')
  })
  it('mientras vuelve no se toca dos veces, y el error se ve ahí mismo', () => {
    expect(boton(html({ volviendo: true }))).toContain('disabled')
    expect(html({ error: 'La foto cambió mientras tanto.' })).toContain('La foto cambió mientras tanto.')
  })
})
