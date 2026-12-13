// T-DIS-01 Tanda 0. F1. Verifica la transcripción de las listas de modales de
// CajaPC.svelte contra la tabla modalesCaja.json (calculada del código actual) y
// con todos los pares de banderas (actúa la de menor posición). RN-15 ADR-0013.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import {
  BANDERAS,
  ORDEN_CANCELAR,
  ORDEN_CONFIRMAR,
  cancelarModalActivo,
  confirmarModalActivo,
  modalAbierto,
  modalAbiertoSinConsultor,
  sinBanderas,
  soloBandera,
  tipoModal,
  type Bandera,
  type TipoModalRef,
} from './modalesCaja.referencia'

interface Fila {
  abre: string
  dialogo: string
  modalAbierto: boolean
  sinConsultor: boolean
  tipoModal: TipoModalRef
  alLeer: unknown
  cancelar: number | null
  confirmar: number | null
}

const bruto = JSON.parse(readFileSync(new URL('./modalesCaja.json', import.meta.url), 'utf8')) as {
  filas: (Fila & { bandera: string })[]
}
const filas: Record<string, Fila> = Object.fromEntries(bruto.filas.map((f) => [f.bandera, f]))

describe('modalesCaja.json: una fila por bandera (T-DIS-01 F1)', () => {
  it('tiene las 21 banderas', () => {
    expect(Object.keys(filas).sort()).toEqual([...BANDERAS].sort())
  })

  describe.each(BANDERAS)('%s sola', (bandera) => {
    const f = filas[bandera]!
    const b = soloBandera(bandera)
    it('modalAbierto', () => expect(modalAbierto(b)).toBe(f.modalAbierto))
    it('modalAbiertoSinConsultor', () => expect(modalAbiertoSinConsultor(b)).toBe(f.sinConsultor))
    it('tipoModal', () => expect(tipoModal(b)).toBe(f.tipoModal))
    it('Esc: posición en el orden (la tabla cuenta desde 1)', () => {
      const pos = cancelarModalActivo(b) === null ? null : ORDEN_CANCELAR.indexOf(bandera)
      expect(pos).toBe(f.cancelar === null ? null : f.cancelar - 1)
    })
    it('Enter: posición en el orden (la tabla cuenta desde 1)', () => {
      const pos = confirmarModalActivo(b) === null ? null : ORDEN_CONFIRMAR.indexOf(bandera)
      expect(pos).toBe(f.confirmar === null ? null : f.confirmar - 1)
    })
  })
})

describe('modalesCaja.referencia: precedencias (T-DIS-01 F1)', () => {
  it('ninguna bandera: false / null / sin acción', () => {
    const b = sinBanderas()
    expect(modalAbierto(b)).toBe(false)
    expect(modalAbiertoSinConsultor(b)).toBe(false)
    expect(tipoModal(b)).toBeNull()
    expect(cancelarModalActivo(b)).toBeNull()
    expect(confirmarModalActivo(b)).toBeNull()
  })

  it('reabriendo: modal abierto y tipo cobro, pero Esc y Enter no hacen nada', () => {
    const b = soloBandera('reabriendo')
    expect(modalAbierto(b)).toBe(true)
    expect(tipoModal(b)).toBe('cobro')
    expect(cancelarModalActivo(b)).toBeNull()
    expect(confirmarModalActivo(b)).toBeNull()
  })

  it('esperaQR: Esc la cancela, Enter no hace nada', () => {
    const b = soloBandera('esperaQR')
    expect(cancelarModalActivo(b)).toBe('esperaQR')
    expect(confirmarModalActivo(b)).toBeNull()
  })

  it('consultor: Enter consulta (posición propia), no cuenta como «otro modal»', () => {
    expect(confirmarModalActivo(soloBandera('consultor'))).toBe('consultor')
    expect(modalAbiertoSinConsultor(soloBandera('consultor'))).toBe(false)
    expect(modalAbiertoSinConsultor(soloBandera('consultor', 'espera'))).toBe(true)
  })

  it('ejemplos del plan: ajuste+cobro cierra ajuste; esperaQR+cobro cancela esperaQR; consultor+etiquetas actúa etiquetas', () => {
    expect(cancelarModalActivo(soloBandera('ajuste', 'cobro'))).toBe('ajuste')
    expect(cancelarModalActivo(soloBandera('esperaQR', 'cobro'))).toBe('esperaQR')
    expect(cancelarModalActivo(soloBandera('consultor', 'etiquetas'))).toBe('etiquetas')
  })

  it('precedencia de tipoModal: campo_codigo > consultor > pesable > cobro > ignorar', () => {
    expect(tipoModal(soloBandera('rapido', 'consultor', 'pesable', 'cobro', 'fondo'))).toBe('campo_codigo')
    expect(tipoModal(soloBandera('etiquetas', 'consultor'))).toBe('campo_codigo')
    expect(tipoModal(soloBandera('consultor', 'pesable', 'cobro', 'fondo'))).toBe('consultor')
    expect(tipoModal(soloBandera('pesable', 'cobro', 'fondo'))).toBe('pesable')
    expect(tipoModal(soloBandera('cobro', 'fondo'))).toBe('cobro')
    expect(tipoModal(soloBandera('fondo'))).toBe('ignorar')
  })

  const orden = (arr: readonly Bandera[]) => arr
  it.each(pares(ORDEN_CANCELAR))('Esc con %s + %s: actúa la de menor posición', (a, b) => {
    const esperado = orden(ORDEN_CANCELAR).indexOf(a) < ORDEN_CANCELAR.indexOf(b) ? a : b
    expect(cancelarModalActivo(soloBandera(a, b))).toBe(esperado)
  })

  it.each(pares(ORDEN_CONFIRMAR))('Enter con %s + %s: actúa la de menor posición', (a, b) => {
    const esperado = ORDEN_CONFIRMAR.indexOf(a) < ORDEN_CONFIRMAR.indexOf(b) ? a : b
    expect(confirmarModalActivo(soloBandera(a, b))).toBe(esperado)
  })

  it('todos los pares de las 21 banderas (incluida reabriendo) mantienen modalAbierto y el orden de Esc', () => {
    for (let i = 0; i < BANDERAS.length; i++)
      for (let j = i + 1; j < BANDERAS.length; j++) {
        const b = soloBandera(BANDERAS[i]!, BANDERAS[j]!)
        expect(modalAbierto(b)).toBe(true)
        const actua = cancelarModalActivo(b)
        const pos = [BANDERAS[i]!, BANDERAS[j]!].map((x) => ORDEN_CANCELAR.indexOf(x)).filter((p) => p >= 0)
        expect(actua === null ? null : ORDEN_CANCELAR.indexOf(actua)).toBe(pos.length === 0 ? null : Math.min(...pos))
      }
  })
})

function pares(lista: readonly Bandera[]): [Bandera, Bandera][] {
  const r: [Bandera, Bandera][] = []
  for (let i = 0; i < lista.length; i++) for (let j = i + 1; j < lista.length; j++) r.push([lista[i]!, lista[j]!])
  return r
}
