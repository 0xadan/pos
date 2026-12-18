// RN-15, RF-51 (CP-15), T-PC5-07: banderas `mermas` (listado) y `mermaBaja` (formulario «Dar de baja»).
import { describe, expect, it } from 'vitest'
import { BANDERAS_MODAL, bloqueoDeLectura, hayModalAbierto, modalActivo, tipoModalCaja, type EstadoModalesCaja } from './modalesCaja'
import { decidirLectura, type EstadoLectura } from './lecturaCaja'

function estado(...activas: string[]): EstadoModalesCaja {
  const e = Object.fromEntries(BANDERAS_MODAL.map((b) => [b, false])) as Record<string, boolean>
  for (const a of activas) e[a] = true
  return e as unknown as EstadoModalesCaja
}

const base: Omit<EstadoLectura, 'banderas'> = {
  codigoSinTeclaConsultor: '7790895000997',
  ticketEnviando: false,
  operandoEspera: false,
  esperaEnviando: false,
  busquedaAbierta: false,
  entradaCodigo: '',
  multiplicador: 1,
  colaLlena: false,
}

describe('modalesCaja: listado `mermas`', () => {
  it('abierto: modo Modal, la lectura se ignora con error, Esc y Enter actúan', () => {
    const e = estado('mermas')
    expect(BANDERAS_MODAL as readonly string[]).toContain('mermas')
    expect(hayModalAbierto(e)).toBe(true)
    expect(tipoModalCaja(e)).toBe('ignorar')
    expect(bloqueoDeLectura(e)).toBe('modal')
    expect(modalActivo(e, 'cancelar')).toBe('mermas')
    expect(modalActivo(e, 'confirmar')).toBe('mermas')
  })
  it('una lectura en el listado suena error y no va al ticket', () => {
    const d = decidirLectura('7790895000997', { tipo: 'ignorar', aviso: 'x' }, { ...base, banderas: estado('mermas') })
    expect(d).toMatchObject({ tipo: 'error', fila: 2 })
  })
})

describe('modalesCaja: formulario `mermaBaja`', () => {
  it('tiene campo de código: la lectura llena el buscador (RN-15)', () => {
    const e = estado('mermaBaja')
    expect(hayModalAbierto(e)).toBe(true)
    expect(tipoModalCaja(e)).toBe('campo_codigo')
    expect(bloqueoDeLectura(e)).toBeNull()
    const d = decidirLectura('7790895000997', { tipo: 'campo_codigo' }, { ...base, banderas: e })
    expect(d).toEqual({ tipo: 'mermaBaja', codigo: '7790895000997' })
  })
  it('Esc y Enter actúan sobre el formulario, no sobre el listado', () => {
    const e = estado('mermaBaja')
    expect(modalActivo(e, 'cancelar')).toBe('mermaBaja')
    expect(modalActivo(e, 'confirmar')).toBe('mermaBaja')
    expect(modalActivo(estado('mermaBaja', 'mermas'), 'cancelar')).toBe('mermaBaja')
  })
  it('la ventanita del PIN o el cobro siguen mandando sobre él', () => {
    expect(tipoModalCaja(estado('mermaBaja', 'pin'))).toBe('ignorar')
    expect(decidirLectura('x', { tipo: 'campo_codigo' }, { ...base, banderas: estado('mermaBaja', 'cobro') })).toMatchObject({ tipo: 'error', fila: 1 })
  })
})
