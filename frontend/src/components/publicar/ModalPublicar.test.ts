// RF-57 HU-11 @PC-5 T-PC5-02: vista inicial del modal «Publicar» (Vitest corre en node: HTML de svelte/server).
// Lo que depende del navegador (canvas, portapapeles, enlace) va en Playwright (e2e/publicar.spec.ts).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import ModalPublicar from './ModalPublicar.svelte'

describe('ModalPublicar al abrir (cargando)', () => {
  const { body } = render(ModalPublicar, { props: { ofertaId: 1, onCerrar: () => {} } })
  it('título «Publicar en WhatsApp», vista previa oculta y las tres acciones apagadas', () => {
    expect(body).toContain('Publicar en WhatsApp')
    expect(body).toMatch(/<canvas[^>]*class="[^"]*hidden/)
    for (const id of ['publicar-copiar-imagen', 'publicar-copiar-texto']) {
      expect(body).toMatch(new RegExp(`<button[^>]*(\\sdisabled=""[^>]*data-testid="${id}"|data-testid="${id}"[^>]*\\sdisabled="")`))
    }
    expect(body).toMatch(/<button[^>]*role="link"[^>]*>/)
    expect(body).toContain('aria-disabled="true"')
    expect(body).not.toContain('web.whatsapp.com')
  })
  it('muestra «Cargando…» como estado', () => {
    expect(body).toMatch(/role="status"[^>]*>(<!--[^>]*-->)*Cargando…</)
  })
})
