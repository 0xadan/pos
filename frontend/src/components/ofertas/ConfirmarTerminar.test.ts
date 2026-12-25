// RF-16 (propuesta 0134): al terminar una oferta con cartel impreso, la ventana recuerda sacarlo.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import ConfirmarTerminar from './ConfirmarTerminar.svelte'

const dibujar = (conCartel: boolean) => render(ConfirmarTerminar, { props: { ocupado: false, conCartel, onConfirmar: () => {}, onCancelar: () => {} } }).body

describe('ConfirmarTerminar', () => {
  it('«Acordate de sacar el cartel.» solo si hay cartel', () => {
    expect(dibujar(true)).toContain('Acordate de sacar el cartel.')
    expect(dibujar(false)).not.toContain('Acordate')
  })
})
