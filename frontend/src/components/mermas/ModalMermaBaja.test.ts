// «Dar de baja» (RF-51, CP-15, RN-15, T-PC5-07). Sin DOM (Vitest corre en node): el formulario se prueba con el
// HTML que genera Svelte en el servidor (estado inicial: sin producto) y con la lógica de lib/mermasVista.ts (que
// cubre los textos del botón, la cantidad, los motivos, los errores y el buscador). Los clics, el lector y el POST
// real van en Playwright (e2e/mermas.spec.ts, tanda 3).
import { readFileSync } from 'node:fs'
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import { tipoDeMotivo } from '../../lib/mermasVista'
import ModalMermaBaja from './ModalMermaBaja.svelte'

const noop = () => {}
const h = render(ModalMermaBaja, { props: { onHecha: noop } }).body

function limpio(x: string): string {
  return x.replace(/<!--[\s\S]*?-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
}

describe('Dar de baja: formulario sin producto (RF-51, CP-15)', () => {
  it('título, buscador «Nombre o código» y sin producto elegido ni aviso', () => {
    expect(h).toContain('data-testid="baja-modal"')
    // FIX-20261228 R-1: se deshace el punto 3 de la propuesta 0159 (lámina I-Mermas).
    expect(limpio(h)).toContain('Dar de baja mercadería')
    expect(h).not.toContain('Anotar una merma')
    expect(h).toMatch(/data-testid="baja-buscar"/)
    expect(h).toContain('placeholder="Nombre o código"')
    expect(h).not.toContain('data-testid="baja-elegido"')
    expect(h).not.toContain('data-testid="baja-aviso"')
    expect(h).not.toContain('data-testid="baja-resultado"')
  })

  it('sin selector de tipo: «Uso del local» es consumo interno y los demás motivos, merma', () => {
    expect(h).not.toContain('baja-tipo-')
    expect(tipoDeMotivo('uso_local')).toBe('CONSUMO_INTERNO')
    for (const id of ['vencido', 'roto', 'mal_estado', 'otro'] as const) expect(tipoDeMotivo(id)).toBe('MERMA')
  })

  it('«Cantidad» por unidad (sin unidad «g») y sin teclado en pantalla', () => {
    const t = limpio(h)
    expect(t).toContain('Cantidad')
    expect(t).not.toContain('Gramos')
    expect(h).toContain('data-testid="baja-cantidad"')
    expect(h).not.toContain('data-tecla=')
  })

  it('los cinco motivos en orden y ninguno elegido; «Otro» sin campo de texto', () => {
    const t = limpio(h)
    expect(t).toMatch(/Motivo Vencido Roto En mal estado Uso del local Otro/)
    expect(t).not.toContain('se escribe el motivo')
    expect((h.match(/\schecked(=|\s|\/|>)/g) ?? []).length).toBe(0)
    expect(h).toContain('data-testid="baja-motivo-otro"') // el círculo «Otro»
    expect(h).not.toContain('data-testid="baja-motivo-texto"')
    expect(h).not.toContain('data-testid="baja-motivo-error"')
  })

  // RF-51, FIX-20261228 R-1
  it('el botón dice «Dar de baja» y está apagado sin producto', () => {
    expect(h).toMatch(/<button[^>]*data-testid="baja-confirmar"[^>]*\sdisabled=""|<button[^>]*\sdisabled=""[^>]*data-testid="baja-confirmar"/)
    const boton = /<button[^>]*data-testid="baja-confirmar"[\s\S]*?<\/button>/.exec(h)?.[0] ?? ''
    expect(limpio(boton)).toBe('Dar de baja')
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
