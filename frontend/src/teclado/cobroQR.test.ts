// T-PC2-03: teclado y lector con la espera del QR abierta. RN-15, RF-08 @PC-2.
// Contrato: ContextoCaja.esperandoQR (va con modalAbierto y cobroAbierto).
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { Atajo } from '../lib/teclado'
import { accionCaja, type ContextoCaja } from './caja'
import { crearMapa } from './mapa'
import { AVISO_COBRO, destinoLectura } from './modos'

const crudo = JSON.parse(readFileSync(new URL('../../../testdata/teclado/catalogo.json', import.meta.url), 'utf8'))
const ATAJOS = (crudo as { acciones: Atajo[] }).acciones

const tecla = (key: string, extra: object = {}) => ({
  key, code: '', altKey: false, ctrlKey: false, shiftKey: false, metaKey: false, repeat: false, ...extra,
})
const ctx = {
  turno: 'abierto', modalAbierto: true, enviando: false, cobroAbierto: true, cobroPaso: 'qr',
  esperandoQR: true, mapa: crearMapa(ATAJOS),
} as ContextoCaja

describe('esperando el pago con QR', () => {
  it('Esc y Alt+V cancelan', () => {
    expect(accionCaja(tecla('Escape'), ctx)).toBe('cancelar')
    expect(accionCaja(tecla('v', { altKey: true, code: 'KeyV' }), ctx)).toBe('cancelar')
  })
  it.each(['Enter', 'p', 'j', 'm', 'h', '1', '3', '5', 'F5', 'F11', ' '])('%j no hace nada', (k) => {
    expect(accionCaja(tecla(k), ctx)).toBe('ninguna')
  })
  it('el lector se ignora', () => {
    expect(destinoLectura({ modal: 'cobro', busqueda: false, turno: 'abierto' })).toEqual({ tipo: 'ignorar', aviso: AVISO_COBRO })
  })
})
