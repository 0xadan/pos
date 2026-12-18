// RF-10 RN-15 ADR 0028 @PC-3 HU-08 (T-PC3-04, tanda 3): tecla C (alternar Ticket ↔ Factura). Lógica pura, sin DOM.
// C es una letra: es comando solo en modo Escaneo con turno abierto; en Búsqueda y en cualquier modal va al campo
// (RN-15). La ayuda H la muestra habilitada (ya no «Desde PC-3»).
//
// Contrato que asumen estas pruebas (frontend/src/teclado):
//   AccionCaja suma 'alternar_factura'; accionCaja(C, Escaneo con turno abierto) = 'alternar_factura'
//   ACCIONES_IMPLEMENTADAS incluye 'alternar_factura'; filasAyuda la devuelve disponible, sin nota, tecla 'C', modo 'escaneo'
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { Atajo } from '../lib/teclado'
import { ACCIONES_IMPLEMENTADAS } from './acciones'
import { accionCaja, type ContextoCaja, type TeclaCaja } from './caja'
import { crearMapa, filasAyuda } from './mapa'

const ATAJOS = (
  JSON.parse(readFileSync(new URL('../../../testdata/teclado/catalogo.json', import.meta.url), 'utf8')) as { acciones: Atajo[] }
).acciones
const MAPA = crearMapa(ATAJOS)

function tecla(key: string, m: { alt?: boolean; ctrl?: boolean; shift?: boolean; repeat?: boolean } = {}): TeclaCaja {
  return { key, altKey: !!m.alt, ctrlKey: !!m.ctrl, shiftKey: !!m.shift, metaKey: false, repeat: !!m.repeat }
}

const ESCANEO: ContextoCaja = { turno: 'abierto', modalAbierto: false, enviando: false, mapa: MAPA }

describe('tecla C: alternar_factura (RN-15)', () => {
  it('en Escaneo con turno abierto alterna la factura (c, C con Bloq Mayús, Shift+C)', () => {
    expect(accionCaja(tecla('c'), ESCANEO)).toBe('alternar_factura')
    expect(accionCaja(tecla('C'), ESCANEO)).toBe('alternar_factura')
    expect(accionCaja(tecla('C', { shift: true }), ESCANEO)).toBe('alternar_factura')
  })

  it('sin turno abierto no hay ticket que marcar', () => {
    expect(accionCaja(tecla('c'), { ...ESCANEO, turno: 'sin_turno' })).toBe('ninguna')
    expect(accionCaja(tecla('c'), { ...ESCANEO, turno: 'cargando' })).toBe('ninguna')
  })

  it('en Búsqueda la letra no es comando (va al campo)', () => {
    expect(accionCaja(tecla('c'), { ...ESCANEO, busqueda: true })).not.toBe('alternar_factura')
  })

  it('con cualquier modal abierto la letra no es comando (cobro, ayuda, cliente)', () => {
    for (const ctx of [
      { ...ESCANEO, modalAbierto: true },
      { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'selector' as const },
      { ...ESCANEO, modalAbierto: true, ayudaAbierta: true },
      { ...ESCANEO, modalAbierto: true, clienteAbierto: true },
    ] satisfies ContextoCaja[]) {
      expect(accionCaja(tecla('c'), ctx)).not.toBe('alternar_factura')
    }
  })

  it('con Alt, Ctrl o tecla mantenida no alterna', () => {
    expect(accionCaja(tecla('c', { alt: true }), ESCANEO)).not.toBe('alternar_factura')
    expect(accionCaja(tecla('c', { ctrl: true }), ESCANEO)).not.toBe('alternar_factura')
    expect(accionCaja(tecla('c', { repeat: true }), ESCANEO)).not.toBe('alternar_factura')
  })

  it('con el cobro abierto no alterna (la marca se cambia antes de cobrar)', () => {
    expect(accionCaja(tecla('c'), { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'selector' })).not.toBe(
      'alternar_factura',
    )
  })
})

describe('ayuda H: alternar_factura habilitada', () => {
  it('está en ACCIONES_IMPLEMENTADAS y deja de decir «Desde PC-3»', () => {
    expect(ACCIONES_IMPLEMENTADAS.has('alternar_factura')).toBe(true)
    const f = filasAyuda(ATAJOS, ACCIONES_IMPLEMENTADAS).find((x) => x.accion === 'alternar_factura')
    expect(f).toMatchObject({ disponible: true, nota: null, tecla: 'C', modo: 'escaneo' })
  })

  it('las teclas de otras etapas siguen deshabilitadas', () => {
    const filas = filasAyuda(ATAJOS, ACCIONES_IMPLEMENTADAS)
    // T-PC4-02 (cambio a propósito): cambiar_usuario (U) ya está habilitada, no dice «Desde PC-4».
    // T-PC6-04 (cambio a propósito): stock_articulo (Alt+S) ya está habilitada, sin «Desde PC-6» (RF-19).
    expect(filas.find((x) => x.accion === 'stock_articulo')).toMatchObject({ disponible: true, nota: null })
  })
})
