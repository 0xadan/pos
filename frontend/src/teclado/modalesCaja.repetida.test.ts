// RN-03 RN-15 (T-NUE-154): «¿Es la misma transferencia?» tapa al cobro. Esc vuelve; Enter y las teclas de abajo no eligen.
import { describe, expect, it } from 'vitest'
import { accionCaja, type ContextoCaja, type TeclaCaja } from './caja'
import { BANDERAS_MODAL, bloqueoDeLectura, modalActivo, tipoModalCaja, type EstadoModalesCaja } from './modalesCaja'

const estado = (...activas: string[]): EstadoModalesCaja =>
  Object.fromEntries(BANDERAS_MODAL.map((b) => [b, activas.includes(b)])) as unknown as EstadoModalesCaja
const tecla = (key: string, extra: Partial<TeclaCaja> = {}): TeclaCaja =>
  ({ key, code: key, repeat: false, altKey: false, ctrlKey: false, metaKey: false, shiftKey: false, ...extra }) as TeclaCaja
const ctx = (extra: Partial<ContextoCaja>): ContextoCaja => ({ modalAbierto: true, enviando: false, mapa: null, repetidaAbierta: true, ...extra }) as ContextoCaja

describe('transferencia repetida (RN-03, RN-15)', () => {
  it.each(['cobro', 'esperaQR'])('encima de %s: Esc es de la pregunta y la lectura se ignora', (abajo) => {
    const e = estado('transferenciaRepetida', abajo)
    expect(modalActivo(e, 'cancelar')).toBe('transferenciaRepetida')
    expect(modalActivo(e, 'confirmar')).toBe('transferenciaRepetida')
    expect(tipoModalCaja(e)).toBe('ignorar')
    expect(bloqueoDeLectura(e)).not.toBeNull()
  })
  it.each([{}, { esperandoQR: true }])('solo Esc actúa (%o)', (extra) => {
    expect(accionCaja(tecla('Escape'), ctx(extra))).toBe('cancelar')
    expect(accionCaja(tecla('Escape', { repeat: true }), ctx(extra))).toBe('ninguna')
    for (const k of ['Enter', '1', '3', 'ArrowDown', 'F3', 'F5', 'c']) expect(accionCaja(tecla(k), ctx(extra))).toBe('ninguna')
  })
})
