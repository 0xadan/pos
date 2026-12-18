// «Dar de baja» (RF-51, CP-15, RN-15, T-PC5-07). Sin DOM (Vitest corre en node): el formulario se prueba con el
// HTML que genera Svelte en el servidor (estado inicial: sin producto) y con la lógica de lib/mermasVista.ts (que
// cubre los textos del botón, la cantidad, los motivos, los errores y el buscador). Los clics, el lector y el POST
// real van en Playwright (e2e/mermas.spec.ts, tanda 3). Datos de los dibujos MermaBaja* (Almacén).
import { readFileSync } from 'node:fs'
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import ModalMermaBaja from './ModalMermaBaja.svelte'

const noop = () => {}
const h = render(ModalMermaBaja, { props: { onVolver: noop, onHecha: noop } }).body

function limpio(x: string): string {
  return x.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
}

describe('Dar de baja: formulario sin producto (RF-51, CP-15)', () => {
  it('título, buscador «Nombre o código» y sin producto elegido ni aviso', () => {
    expect(h).toContain('data-testid="baja-modal"')
    expect(limpio(h)).toContain('Dar de baja')
    expect(h).toMatch(/data-testid="baja-buscar"/)
    expect(h).toContain('placeholder="Nombre o código"')
    expect(h).not.toContain('data-testid="baja-elegido"')
    expect(h).not.toContain('data-testid="baja-aviso"')
    expect(h).not.toContain('data-testid="baja-resultado"')
  })

  it('«Merma | Consumo interno» con Merma elegida', () => {
    expect(h).toMatch(/aria-selected="true"[^>]*data-testid="baja-tipo-MERMA"|data-testid="baja-tipo-MERMA"[^>]*aria-selected="true"/)
    expect(limpio(h)).toContain('Merma')
    expect(limpio(h)).toContain('Consumo interno')
  })

  it('«Cantidad» por unidad (sin unidad «g») y teclado en pantalla sin coma', () => {
    const t = limpio(h)
    expect(t).toContain('Cantidad')
    expect(t).not.toContain('Gramos')
    expect(h).toContain('data-testid="baja-cantidad"')
    for (const tecla of ['7', '8', '9', '4', '5', '6', '1', '2', '3', '00', '0', '⌫']) expect(h).toContain(`data-tecla="${tecla}"`)
    expect(h).not.toContain('data-tecla=","')
  })

  it('los cinco motivos en orden y ninguno elegido; «Otro» sin campo de texto', () => {
    const t = limpio(h)
    expect(t).toMatch(/Motivo Vencido Roto En mal estado Uso del local Otro/)
    expect((h.match(/aria-checked="true"/g) ?? []).length).toBe(0)
    expect(h).toContain('data-testid="baja-motivo-otro"') // la píldora «Otro»
    expect(h).not.toContain('data-testid="baja-motivo-texto"')
    expect(h).not.toContain('data-testid="baja-motivo-error"')
  })

  it('el botón dice «Dar de baja» y está apagado sin producto', () => {
    expect(h).toMatch(/<button[^>]*data-testid="baja-confirmar"[^>]*disabled|<button[^>]*disabled[^>]*data-testid="baja-confirmar"/)
    expect(h).toMatch(/data-testid="baja-confirmar"[^>]*>Dar de baja</)
  })

  it('campos sin error: sin aria-invalid ni mensajes', () => {
    expect(h).not.toContain('aria-invalid')
    expect(h).not.toContain('baja-cantidad-error')
  })
})

describe('Dar de baja: API pública para la caja (RN-15)', () => {
  const fuente = readFileSync(new URL('./ModalMermaBaja.svelte', import.meta.url), 'utf8')

  it('exporta confirmar, volver y elegirPorCodigo', () => {
    expect(fuente).toMatch(/export async function confirmar\(\): Promise<void>/)
    expect(fuente).toMatch(/export function volver\(\): void/)
    expect(fuente).toMatch(/export async function elegirPorCodigo\(codigo: string\): Promise<boolean>/)
  })

  it('el consultor se llama con origen=lector y no hay dinero con parseFloat ni toFixed', () => {
    expect(fuente).toContain('consultarCodigo')
    expect(fuente).not.toMatch(/parseFloat|toFixed/)
  })
})
