// RF-06, RF-27, RF-30, RN-15, D41: los medios del cobro salen del mapa de teclas (se cambian en Configuración) y en
// el consultor las flechas marcan un producto.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { Atajo } from '../lib/teclado'
import { accionCaja, type ContextoCaja, type TeclaCaja } from './caja'
import { crearMapa } from './mapa'

const ATAJOS = (JSON.parse(readFileSync(new URL('../../../testdata/teclado/catalogo.json', import.meta.url), 'utf8')) as { acciones: Atajo[] }).acciones
const t = (key: string, altKey = false): TeclaCaja => ({ key, altKey, ctrlKey: false, shiftKey: false, metaKey: false, repeat: false })
const cambiadas = crearMapa(ATAJOS.map((a) => (a.accion === 'medio_transferencia' ? { ...a, tecla: 'T' } : a.accion === 'medio_qr' ? { ...a, tecla: 'Alt+Q' } : a)))
const COBRO: ContextoCaja = {
  turno: 'abierto', modalAbierto: true, enviando: false, mapa: cambiadas, cobroAbierto: true, cobroPaso: 'efectivo', cobroMedioCambiable: true,
}

describe('medios del cobro con la tecla cambiada (RF-27)', () => {
  it('vale la tecla nueva y la de fábrica deja de andar', () => {
    for (const ctx of [COBRO, { ...COBRO, cobroPaso: 'selector' as const }]) {
      expect(accionCaja(t('t'), ctx)).toBe('elegir_transferencia')
      expect(accionCaja(t('q', true), ctx)).toBe('elegir_qr')
      expect(accionCaja(t('2', true), ctx)).toBe('ninguna')
      expect(accionCaja(t('1', true), ctx)).toBe('elegir_efectivo')
    }
    expect(accionCaja(t('t'), { ...COBRO, transferenciaHabilitada: false })).toBe('sin_cuenta_transferencia')
  })
  it('una letra no cambia el medio mientras se escribe la marca o el cupón, ni en una lectura', () => {
    expect(accionCaja(t('t'), { ...COBRO, enCampoTexto: true })).toBe('ninguna')
    expect(accionCaja(t('t'), { ...COBRO, enRafaga: true })).toBe('ninguna')
  })
  it('sin el mapa cargado siguen las de fábrica', () => {
    expect(accionCaja(t('2', true), { ...COBRO, mapa: null })).toBe('elegir_transferencia')
  })
})

describe('consultor V: flechas (RF-30)', () => {
  const CONSULTOR: ContextoCaja = { turno: 'sin_turno', modalAbierto: true, enviando: false, mapa: cambiadas, consultorAbierto: true }
  it('↑/↓ marcan y Enter confirma', () => {
    expect(accionCaja(t('ArrowUp'), CONSULTOR)).toBe('consultor_anterior')
    expect(accionCaja(t('ArrowDown'), CONSULTOR)).toBe('consultor_siguiente')
    expect(accionCaja(t('Enter'), CONSULTOR)).toBe('confirmar')
  })
})
