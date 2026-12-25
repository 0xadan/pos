// T-PC2-03: teclado y lector con la espera del QR abierta. RN-15, RF-08 @PC-2.
// Contrato: ContextoCaja.esperandoQR (va con modalAbierto y cobroAbierto).
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { Atajo } from '../lib/teclado'
import { accionCaja, type ContextoCaja } from './caja'
import { DetectorLector } from './lector'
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

// RF-08, RN-15 (propuesta 0128): F3 en la espera de una transferencia que todavía no apareció.
describe('esperando una transferencia', () => {
  const conBoton = { ...ctx, cobroPaso: 'transferencia', puedeAtenderAOtro: true } as ContextoCaja
  it('F3 atiende a otro solo mientras se ofrece el botón', () => {
    expect(accionCaja(tecla('F3'), conBoton)).toBe('enviar_espera')
    expect(accionCaja(tecla('F3'), { ...conBoton, puedeAtenderAOtro: false })).toBe('ninguna')
    expect(accionCaja(tecla('F3'), ctx)).toBe('ninguna')
  })
  it('ni repetida, ni con un pedido en curso, ni en una ráfaga del lector', () => {
    expect(accionCaja(tecla('F3', { repeat: true }), conBoton)).toBe('ninguna')
    expect(accionCaja(tecla('F3'), { ...conBoton, enviando: true })).toBe('ninguna')
    expect(accionCaja(tecla('F3'), { ...conBoton, enRafaga: true })).toBe('ninguna')
  })
  it('vale la tecla configurada y las demás siguen sin hacer nada', () => {
    const mapa = crearMapa(ATAJOS.map((a) => (a.accion === 'enviar_espera' ? { ...a, tecla: 'F9' } : a)))
    expect(accionCaja(tecla('F9'), { ...conBoton, mapa })).toBe('enviar_espera')
    expect(accionCaja(tecla('F3'), { ...conBoton, mapa })).toBe('ninguna')
    for (const k of ['q', 'Enter', '1', ' ']) expect(accionCaja(tecla(k), conBoton)).toBe('ninguna')
  })
})

// T-PC2-06 tanda 3: atajo Espacio -> 4 y bloqueo del lector en espera Point (RN-15, CP-37, RF-53).
describe('esperando el pago con MP Point (RN-15, CP-37)', () => {
  const ctxSelector = {
    turno: 'abierto',
    modalAbierto: true,
    enviando: false,
    cobroAbierto: true,
    cobroPaso: 'selector',
    tarjetaHabilitada: true,
    mapa: crearMapa(ATAJOS),
  } as ContextoCaja

  const ctxPointEspera = {
    turno: 'abierto',
    modalAbierto: true,
    enviando: false,
    cobroAbierto: true,
    cobroPaso: 'tarjeta',
    esperandoQR: true,
    mapa: crearMapa(ATAJOS),
  } as ContextoCaja

  // T-DIS-05, decisión 13: el medio se elige con Alt+1…Alt+5.
  it('en selector, Alt+4 elige tarjeta y en ráfaga se bloquea', () => {
    expect(accionCaja(tecla('4', { altKey: true }), ctxSelector)).toBe('elegir_tarjeta')
    expect(accionCaja(tecla('4', { altKey: true }), { ...ctxSelector, enRafaga: true })).toBe('ninguna')
  })

  it('en espera Point, Esc y Alt+V cancelan y otras teclas/ráfagas no hacen nada', () => {
    expect(accionCaja(tecla('Escape'), ctxPointEspera)).toBe('cancelar')
    expect(accionCaja(tecla('v', { altKey: true, code: 'KeyV' }), ctxPointEspera)).toBe('cancelar')
    for (const k of ['Enter', 'p', 'j', 'm', 'h', '1', '4', 'F5', ' ']) {
      expect(accionCaja(tecla(k), ctxPointEspera)).toBe('ninguna')
      expect(accionCaja(tecla(k), { ...ctxPointEspera, enRafaga: true })).toBe('ninguna')
    }
  })

  it('CP-37: una ráfaga del lector durante la espera Point se ignora sin tocar el ticket', () => {
    const detector = new DetectorLector({ umbralMs: 50 })
    let ts = 100
    let lectura: string | null = null
    for (const ch of '7798001023069') {
      const r = detector.procesar({
        key: ch,
        altKey: false,
        ctrlKey: false,
        metaKey: false,
        shiftKey: false,
        repeat: false,
        timeStamp: ts,
      })
      expect(['inicio', 'rafaga']).toContain(r.tipo)
      expect(accionCaja(tecla(ch), { ...ctxPointEspera, enRafaga: r.tipo === 'rafaga' })).toBe('ninguna')
      ts += 10
    }
    const fin = detector.procesar({
      key: 'Enter',
      altKey: false,
      ctrlKey: false,
      metaKey: false,
      shiftKey: false,
      repeat: false,
      timeStamp: ts,
    })
    if (fin.tipo === 'lectura') lectura = fin.codigo
    expect(lectura).toBe('7798001023069')
    expect(destinoLectura({ modal: 'cobro', busqueda: false, turno: 'abierto' })).toEqual({
      tipo: 'ignorar',
      aviso: AVISO_COBRO,
    })
  })
})
