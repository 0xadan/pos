// RF-32, RF-27, RN-15, HU-03 (@PC-4), T-PC4-02 tanda 1: la tecla U (cambiar_usuario) abre «Cambiar operador».
// Contrato: accionCaja devuelve 'abrir_operador' para U solo en Escaneo y sin modal; ACCIONES_IMPLEMENTADAS suma
// 'cambiar_usuario' y la ayuda H la muestra habilitada (sale del mapa). config/atajos.json no cambia (U ya está).
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { Atajo } from '../lib/teclado'
import { ACCIONES_IMPLEMENTADAS } from './acciones'
import { accionCaja, type ContextoCaja, type TeclaCaja } from './caja'
import { crearMapa, filasAyuda } from './mapa'

const ATAJOS = (JSON.parse(readFileSync(new URL('../../../testdata/teclado/catalogo.json', import.meta.url), 'utf8')) as { acciones: Atajo[] }).acciones
const MAPA = crearMapa(ATAJOS)
const t = (key: string, m: { shift?: boolean; ctrl?: boolean; alt?: boolean; repeat?: boolean } = {}): TeclaCaja => ({
  key, altKey: !!m.alt, ctrlKey: !!m.ctrl, shiftKey: !!m.shift, metaKey: false, repeat: !!m.repeat,
})
const ESCANEO: ContextoCaja = { turno: 'abierto', modalAbierto: false, enviando: false, mapa: MAPA }

describe('teclado: U abre el cambio de operador (RF-32, HU-03)', () => {
  it('cambiar_usuario está en ACCIONES_IMPLEMENTADAS', () => {
    expect(ACCIONES_IMPLEMENTADAS.has('cambiar_usuario')).toBe(true)
  })
  it('u, U (Bloq Mayús) y Shift+U en Escaneo → abrir_operador', () => {
    expect(accionCaja(t('u'), ESCANEO)).toBe('abrir_operador')
    expect(accionCaja(t('U'), ESCANEO)).toBe('abrir_operador')
    expect(accionCaja(t('U', { shift: true }), ESCANEO)).toBe('abrir_operador')
  })
  it('con un ticket en curso también (no lo toca)', () => {
    expect(accionCaja(t('u'), { ...ESCANEO, aviso: true })).toBe('abrir_operador')
  })
  it('no en ráfaga del lector, repetida ni con Ctrl (RN-15)', () => {
    expect(accionCaja(t('u'), { ...ESCANEO, enRafaga: true })).toBe('ninguna')
    expect(accionCaja(t('u', { repeat: true }), ESCANEO)).not.toBe('abrir_operador')
    expect(accionCaja(t('u', { ctrl: true }), ESCANEO)).not.toBe('abrir_operador')
  })
  it('en Búsqueda y en un modal las letras no son comandos (RN-15)', () => {
    expect(accionCaja(t('u'), { ...ESCANEO, busqueda: true })).not.toBe('abrir_operador')
    expect(accionCaja(t('u'), { ...ESCANEO, modalAbierto: true })).not.toBe('abrir_operador')
  })
  it('con el cobro abierto no cambia de operador', () => {
    expect(accionCaja(t('u'), { ...ESCANEO, modalAbierto: true, cobroAbierto: true, cobroPaso: 'selector' })).not.toBe('abrir_operador')
  })
  it('la ayuda H la muestra habilitada y sin «Desde PC-4»', () => {
    const f = filasAyuda(ATAJOS, ACCIONES_IMPLEMENTADAS).find((x) => x.accion === 'cambiar_usuario')
    expect(f).toMatchObject({ disponible: true, nota: null, tecla: 'U', modo: 'escaneo' })
  })
})
