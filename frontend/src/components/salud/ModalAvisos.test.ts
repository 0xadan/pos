// Propuesta 0160, punto 1: abierto desde «Hoy», «Cómo está el sistema» conserva los botones de la puesta en marcha.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import ModalAvisos from './ModalAvisos.svelte'
import type { Aviso } from '../../lib/saludApi'

vi.mock('../../stores/operador.svelte', () => ({ operador: { estado: { rol: 'DUENO' } } }))

const aviso = (codigo: string, datos: Record<string, unknown> = {}): Aviso => ({ codigo, nivel: 'advertencia', texto: `Aviso ${codigo}.`, datos })
const AVISOS = [aviso('TOPE_SIN_CARGAR'), aviso('FACTURADO_AFUERA_SIN_CARGAR', { cuit: '20123456786' }), aviso('RESTAURACION_SIN_PROBAR')]
const html = (desdeHoy: boolean): string => render(ModalAvisos, { props: { avisos: AVISOS, onCerrar: vi.fn(), onNadaAfuera: desdeHoy ? vi.fn() : undefined } }).body

describe('«Cómo está el sistema» desde «Hoy»', () => {
  it('ofrece ir a Facturación, «No facturé nada afuera» y la copia sin la ventanita del PIN', () => {
    const h = html(true)
    expect(h).toContain('Ir a Facturación')
    expect(h).toContain('No facturé nada afuera')
    expect(h).toContain('Ir a Copias')
    expect(h).not.toContain('Ya lo probé')
  })
  it('desde la caja queda como estaba', () => {
    const h = html(false)
    expect(h).not.toContain('No facturé nada afuera')
    expect(h).not.toContain('Ir a Facturación')
    expect(h).toContain('Ya lo probé')
  })
})
