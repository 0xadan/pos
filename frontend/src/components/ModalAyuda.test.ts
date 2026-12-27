// RF-27 (auditoría 2026-12-26, U-074): la ayuda dice que con Alt se ven las teclas y cómo se usa «N*».
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import ModalAyuda from './ModalAyuda.svelte'

describe('ModalAyuda', () => {
  it('cuenta lo de Alt y lo de 3*', () => {
    const h = render(ModalAyuda, { props: { filas: [], fijas: [], eliminadas: [], bloqueadas: [], reservadas: [], teclaCerrar: 'H' } }).body
    expect(h).toContain('Mantené Alt y las teclas se ven sobre cada botón.')
    // Propuesta 0160-12: lo de «3*» va en su fila de la ayuda, no en el pie.
    expect(h).not.toContain('Para varios iguales')
  })
})
