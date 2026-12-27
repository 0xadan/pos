// Auditoría 2026-12-26, U-080: «Ver el turno» abre «Cómo va el turno»; antes llevaba a la caja sin abrir nada.
// El clic y la ventana van en e2e (Vitest corre sin DOM).
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import { stockGlobal } from '../stores/stockGlobal.svelte'

const turno = vi.hoisted(() => ({ estado: { carga: 'abierto' } as { carga: string }, cargar: vi.fn() }))
vi.mock('../stores/turno.svelte', () => ({ turno }))

async function boton(): Promise<string> {
  const { default: Hoy } = await import('./Hoy.svelte')
  const html = render(Hoy).body
  return /<(a|button)\b[^>]*data-testid="hoy-turno"[^>]*>/.exec(html)?.[0] ?? ''
}

describe('Hoy: «Ver el turno»', () => {
  it('con turno abierto es un botón que abre la ventana, no un enlace a la caja', async () => {
    turno.estado.carga = 'abierto'
    expect(await boton()).toMatch(/^<button/)
  })

  it('sin turno no hay nada que mostrar: lleva a la caja', async () => {
    turno.estado.carga = 'sin_turno'
    const b = await boton()
    expect(b).toMatch(/^<a/)
    expect(b).toContain('href="#/"')
  })
})

// Auditoría 2026-12-26, U-080: había dos «Ver» pegados. El del efectivo dice qué muestra. La lámina I-Hoy no dibuja ese
// botón (muestra el importe directo), así que el nombre no la toca.
describe('Hoy: el botón del efectivo en el cajón', () => {
  it('dice «Ver cuánto hay»', async () => {
    turno.estado.carga = 'abierto'
    const { default: Hoy } = await import('./Hoy.svelte')
    const html = render(Hoy).body
    const b = /<button\b[^>]*data-testid="hoy-cajon-ver"[^>]*>(.*?)<\/button>/s.exec(html)?.[1] ?? ''
    expect(b.replace(/<[^>]+>/g, '').trim()).toBe('Ver cuánto hay')
  })
})

// Propuesta 0160, punto 5: con el control de stock apagado no hay nada que mostrar en «Para reponer».
describe('Hoy: «Para reponer» con el stock apagado o prendido', () => {
  const html = async (): Promise<string> => {
    const { default: Hoy } = await import('./Hoy.svelte')
    return render(Hoy).body
  }

  it('apagado, el panel no está', async () => {
    stockGlobal.fijar(false)
    expect(await html()).not.toContain('data-testid="hoy-reponer"')
  })

  it('prendido, está como siempre', async () => {
    stockGlobal.fijar(true)
    expect(await html()).toContain('data-testid="hoy-reponer"')
  })
})
