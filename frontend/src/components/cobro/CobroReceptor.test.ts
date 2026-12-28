// RN-09 (propuesta 0161-13 bis): el documento se corrige antes de cobrar; la frase no dice lo contrario.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import CobroReceptor from './CobroReceptor.svelte'

const html = render(CobroReceptor, {
  props: { obligatorio: false, enviando: false, docTipo: 96, docNro: '', condicionIva: '5', condiciones: [], errorDoc: null, onTipo: () => {}, onNro: () => {}, onCondicion: () => {} },
}).body

describe('datos del cliente para la factura', () => {
  it('dice «Después de cobrar no se cambia.»', () => {
    expect(html).toContain('Después de cobrar no se cambia.')
    expect(html).not.toContain('Una vez cargado')
  })
})
