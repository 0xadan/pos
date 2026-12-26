// RF-26, RNF-04, RN-21 (propuesta 0126, ADR 0121): la ventana solo dice cómo poner un PIN nuevo; no pide ni manda datos.
// El recorrido (abrir, copiar, cerrar y volver al PIN) va en e2e/pin-olvidado.spec.ts.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import type { ClienteConfiguracion } from '../../lib/configuracionApi'
import { COMANDO_PIN_OLVIDADO } from '../../lib/pinOlvidado'
import Emparejar from '../../views/Emparejar.svelte'
import PinDueno from './PinDueno.svelte'
import PinOlvidado from './PinOlvidado.svelte'

describe('PinOlvidado', () => {
  const html = render(PinOlvidado, { props: { onCerrar() {} } }).body

  it('explica cómo se hace, con el comando y «Cerrar»', () => {
    expect(html).toContain('Con la contraseña de las copias podés poner un PIN nuevo. Se hace en esta PC, desde la terminal, con la contraseña de administrador:')
    expect(html).toContain('value="sudo /opt/pos/scripts/restablecer-pin.sh"')
    expect(html).toContain('Copiar el comando')
    expect(html).toMatch(/>(<!--.*?-->)*Cerrar</)
  })

  it('el botón de copiar anuncia «Copiado», como en Publicar', () => {
    expect(html.match(/<button[^>]*data-testid="pin-olvidado-copiar"[^>]*>/)?.[0]).toContain('aria-live="polite"')
  })

  it('no pide ningún dato: el único campo es el comando, de solo lectura', () => {
    const campos = html.match(/<input[^>]*>/g) ?? []
    expect(campos).toHaveLength(1)
    expect(campos[0]).toContain('readonly')
    expect(html).not.toContain('<form')
  })

  it('el comando es el script que se instala', () => {
    const script = COMANDO_PIN_OLVIDADO.replace('sudo /opt/pos/', '')
    expect(readFileSync(new URL(`../../../../${script}`, import.meta.url), 'utf8')).toContain('dueno-pin restablecer')
  })
})

describe('«¿Olvidaste el PIN?» (RF-26)', () => {
  it.each([
    ['Emparejar', () => render(Emparejar).body],
    ['PIN del Dueño', () => render(PinDueno, { props: { cliente: {} as ClienteConfiguracion } }).body],
  ])('%s: el botón está a la vista y no envía el formulario', (_n, pintar) => {
    const boton = pintar().match(/<button[^>]*data-testid="pin-olvidado"[^>]*>[\s\S]*?<\/button>/)?.[0] ?? ''
    expect(boton).toContain('¿Olvidaste el PIN?')
    expect(boton).toContain('type="button"')
  })
})
