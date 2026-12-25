// RF-20 (auditoría I45): el menú dice de qué día es el turno cuando no se abrió hoy.
import { render } from 'svelte/server'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { turno } from '../../stores/turno.svelte'
import MenuPrincipal from './MenuPrincipal.svelte'

function menu(apertura: string): string {
  turno.estado.carga = 'abierto'
  turno.estado.turno = { id: 1, estado: 'ABIERTO', fondoFijoCentavos: 0, apertura, usuario: { id: 1, nombre: 'Dueño' }, dispositivo: { id: 1, nombre: 'Caja' } }
  return render(MenuPrincipal, { props: { activa: 'caja' } }).body.replace(/<!--[^>]*-->/g, '')
}

describe('MenuPrincipal: desde cuándo está abierto el turno', () => {
  beforeEach(() => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-12-14T18:00:00Z'))
  })
  afterEach(() => {
    vi.useRealTimers()
    turno.estado.carga = 'cargando'
    turno.estado.turno = null
  })
  it('de hoy: solo la hora', () => expect(menu('2026-12-14T11:00:00Z')).toContain('Turno desde las 08:00<'))
  it('de ayer: lo dice', () => expect(menu('2026-12-13T11:00:00Z')).toContain('Turno desde ayer 08:00<'))
  it('de antes: con la fecha', () => expect(menu('2026-12-11T11:00:00Z')).toContain('Turno desde el 11/12 08:00<'))
})
