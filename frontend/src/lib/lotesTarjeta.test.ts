// RN-22, RF-75, RN-21, CP-93 (propuesta 0132, ADR 0130): la lógica de «Lotes de tarjeta».
import { describe, expect, it, vi } from 'vitest'
import type { Api } from './api'
import { rotuloAccion } from './auditoriaVista'
import { esPantallaGestion, hashAlVolver, pantallaPermitida, seccionNav } from './gestion'
import { formatearPantalla } from './dinero'
import { accionDeAviso, partirAvisoHoy } from './hoyVista'
import { claveLoteTarjeta, crearClienteLotes, cuandoCerro, resultadoLote, textoDiferencia,
  textoDiferenciaTabla, validarControl, type LoteTarjeta } from './lotesTarjeta'

const cierreJSON = (id: number, fecha: string, esperado: number, declarado: number | null = null) => ({
  conciliacion_id: id,
  turno_id: id + 100,
  cierre: fecha,
  cantidad_pagos: 2,
  esperado_centavos: esperado,
  declarado_centavos: declarado,
  diferencia_centavos: declarado === null ? null : declarado - esperado,
})
const loteJSON = {
  cuenta_cobro_id: 7,
  cuenta_nombre: 'Posnet Caja',
  lote: '12',
  cantidad_pagos: 4,
  esperado_centavos: 8_000_000,
  declarado_centavos: null,
  diferencia_centavos: null,
  anulado_otro_turno_centavos: 0,
  por_controlar: true,
  desde: '2026-12-21T23:30:00Z',
  cierres: [cierreJSON(5, '2026-12-21T23:30:00Z', 5_000_000), cierreJSON(6, '2026-12-22T23:30:00Z', 3_000_000)],
  control: null,
}

async function lote(cambios: object = {}): Promise<LoteTarjeta> {
  const api = { pedir: vi.fn().mockResolvedValue({ hubo_lotes: true, por_controlar: [{ ...loteJSON, ...cambios }], controlados: [] }) } as unknown as Api
  return (await crearClienteLotes(api).listar()).porControlar[0]
}

describe('cliente de lotes de tarjeta', () => {
  it('lee la lista con los cierres que abarca cada lote', async () => {
    const l = await lote()
    expect(l).toMatchObject({ cuentaNombre: 'Posnet Caja', lote: '12', cantidadPagos: 4, esperadoCentavos: 8_000_000, declaradoCentavos: null, porControlar: true, control: null })
    expect(l.cierres.map((c) => [c.conciliacionId, c.esperadoCentavos])).toEqual([[5, 5_000_000], [6, 3_000_000]])
  })

  it('controla con todos los cierres del renglón', async () => {
    const pedir = vi.fn().mockResolvedValue({ lote: { ...loteJSON, declarado_centavos: 8_000_000, diferencia_centavos: 0, por_controlar: false } })
    const r = await crearClienteLotes({ pedir } as unknown as Api).controlar(await lote(), { declaradoCentavos: 8_000_000, cerrarConDiferencia: false, nota: '' })
    expect(pedir).toHaveBeenCalledWith('POST', '/api/lotes-tarjeta/controlar', { conciliaciones: [5, 6], declarado_centavos: 8_000_000, cerrar_con_diferencia: false, nota: '' })
    expect(r.porControlar).toBe(false)
  })

  it('el mismo lote conserva su clave cuando entra otro cierre', async () => {
    const antes = await lote({ cierres: [loteJSON.cierres[0]] })
    expect(claveLoteTarjeta(antes)).toBe(claveLoteTarjeta(await lote()))
  })
})

describe('validarControl', () => {
  it.each([
    ['', 'Escribí el total de ventas del lote.'],
    ['100000001', 'El total del lote tiene que estar entre $0 y $100.000.000.'],
  ])('el total %j no sirve', (texto, error) => {
    expect(validarControl(texto, '', false)).toEqual({ ok: false, campo: 'total', error })
  })
  it('acepta cero y la coma que quedó al final', () => {
    expect(validarControl('0', '', false)).toEqual({ ok: true, declaradoCentavos: 0, nota: '' })
    expect(validarControl('80000,', '', false)).toEqual({ ok: true, declaradoCentavos: 8_000_000, nota: '' })
  })
  it('sin nota no se cierra con diferencia; guardar no la pide ni la manda', () => {
    expect(validarControl('75000', '   ', true)).toEqual({ ok: false, campo: 'nota', error: 'Escribí por qué no coincide.' })
    expect(validarControl('75000', ' Devolución ', true)).toEqual({ ok: true, declaradoCentavos: 7_500_000, nota: 'Devolución' })
    expect(validarControl('75000', 'algo', false)).toEqual({ ok: true, declaradoCentavos: 7_500_000, nota: '' })
  })
})

describe('textos', () => {
  it('los días de los cierres, en hora argentina', async () => {
    const con = async (...fechas: string[]) => cuandoCerro((await lote({ cierres: fechas.map((f, i) => cierreJSON(i + 1, f, 100)) })).cierres, new Date('2026-12-28T15:00:00Z'))
    expect(await con('2026-12-22T01:30:00Z')).toBe('21/12')
    expect(await con('2026-12-21T15:00:00Z', '2026-12-21T23:00:00Z')).toBe('21/12 · 2 cierres')
    expect(await con('2026-12-21T23:00:00Z', '2026-12-22T23:00:00Z')).toBe('21/12 y 22/12')
    expect(await con('2026-12-21T23:00:00Z', '2026-12-22T23:00:00Z', '2026-12-23T23:00:00Z')).toBe('21/12 al 23/12')
  })
  it('la diferencia dice si falta o sobra', () => {
    expect(textoDiferencia(-500_000)).toBe('Faltan $5.000')
    expect(textoDiferencia(500_000)).toBe('Sobran $5.000')
    expect(textoDiferencia(0)).toBe('Coincide')
  })
  it('lo que pasó al guardar', async () => {
    expect(resultadoLote(await lote({ por_controlar: false, declarado_centavos: 8_000_000, diferencia_centavos: 0 }))).toBe('Lote 12 controlado: coincide.')
    expect(resultadoLote(await lote({ por_controlar: false, declarado_centavos: 7_500_000, diferencia_centavos: -500_000 }))).toBe('Lote 12 cerrado con diferencia.')
    expect(resultadoLote(await lote({ declarado_centavos: 7_500_000, diferencia_centavos: -500_000 }))).toBe('Lote 12 guardado. Faltan $5.000: queda en la lista.')
  })
})

describe('dónde está y quién la ve', () => {
  it('es una pantalla de Cobros, solo del Dueño', () => {
    expect(esPantallaGestion('lotes-tarjeta')).toBe(true)
    expect(seccionNav('lotes-tarjeta')).toBe('cobros-recibidos')
    expect(hashAlVolver('lotes-tarjeta', [])).toBe('#/')
    expect(pantallaPermitida('lotes-tarjeta', 'CAJERO')).toBe(false)
    expect(pantallaPermitida('lotes-tarjeta', 'DUENO')).toBe(true)
  })
  it('el aviso de «Hoy» es para tener en cuenta y lleva a la lista', () => {
    const p = partirAvisoHoy({ codigo: 'LOTES_SIN_CONTROLAR', nivel: 'advertencia', texto: '2 lotes de tarjeta sin controlar.', datos: { cantidad: 2 } })
    expect(p).toMatchObject({ grupo: 'tener-en-cuenta', titulo: '2 lotes de tarjeta sin controlar.', detalle: 'Compará cada uno con la liquidación.' })
    expect(accionDeAviso('LOTES_SIN_CONTROLAR')).toEqual({ rotulo: 'Ir a Lotes', href: '#/lotes-tarjeta' })
  })
  it('la Auditoría lo dice en claro', () => {
    expect(rotuloAccion('LOTE_CONTROLADO')).toBe('Lote de tarjeta controlado')
  })
})

// U-045: en la tabla va «Faltan $500»; a menos de 1366 la columna es angosta y un importe de millones no entra con la
// palabra: ahí queda el importe con su signo, como antes (e2e `lotes-tarjeta.spec.ts`, «se leen enteros»).
describe('textoDiferenciaTabla', () => {
  it('con lugar, siempre con la palabra', () => {
    expect(textoDiferenciaTabla(-23_456_725, false)).toBe('Faltan $234.567,25')
    expect(textoDiferenciaTabla(50_000, false)).toBe('Sobran $500')
  })
  it('angosta: con la palabra si entra', () => {
    expect(textoDiferenciaTabla(-50_000, true)).toBe('Faltan $500')
    expect(textoDiferenciaTabla(-1_250_000, true)).toBe('Faltan $12.500')
  })
  it('angosta y no entra: el importe con su signo', () => {
    expect(textoDiferenciaTabla(-23_456_725, true)).toBe(formatearPantalla(-23_456_725))
  })
})
