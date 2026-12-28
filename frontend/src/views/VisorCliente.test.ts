// RF-52, RNF-10, punto 96: con el visor apagado o sin conexión, al cliente solo se lo saluda.
import { afterEach, describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import { visor } from '../stores/visor.svelte'
import VisorCliente from './VisorCliente.svelte'

describe('VisorCliente sin mostrar textos del sistema', () => {
  afterEach(() => {
    visor.estado.apagado = false
    visor.estado.sinConexion = false
  })
  it.each([
    ['apagado', 'visor-apagado'],
    ['sinConexion', 'visor-sin-conexion'],
  ] as const)('%s: «¡Bienvenido!» y nada más', (campo, testid) => {
    visor.estado[campo] = true
    const h = render(VisorCliente).body
    expect(h).toContain(`data-testid="${testid}"`)
    expect(h).toContain('¡Bienvenido!')
    expect(h).not.toMatch(/apagado\.|Reconectando|Sin conexión|Gracias/)
  })
})
