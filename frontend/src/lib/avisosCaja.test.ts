// T-DIS-02 Tanda 3: una sola banda de avisos en la caja, con prioridad. RF-31, RF-39, RF-47, RN-09, RN-15,
// ADR 0028. Ronda 1 de F4: el QR subió a la mayor prioridad.
//
// Contrato (función pura, sin DOM ni stores) que asumen estas pruebas:
//
//   export type TipoAviso = 'qr' | 'cuentaQR' | 'codigo' | 'ticket' | 'impresora' | 'cuenta' | 'cuotas' | 'tope' | 'reimpresion' | 'informativo' | 'nota' | 'retiro'  // T-NUE-130: 'retiro' último
//   export const PRIORIDAD_AVISOS: readonly TipoAviso[]
//     // de mayor a menor: QR > QR de una deuda > error de código > ticket sin cobrar > impresora > cuenta > cuotas > tope > reimpresión > informativos
//   export function prioridadAviso(tipo: TipoAviso): number          // 0 = la más alta
//   export function ordenarAvisos<T extends { tipo: TipoAviso }>(avisos: readonly T[]): T[]
//     // por prioridad; estable (mismo tipo = mismo orden de llegada); no muta la entrada
//   export function avisoPrioritario<T extends { tipo: TipoAviso }>(avisos: readonly T[]): T | null
//     // el que muestra la banda; sin avisos, null
import { describe, expect, it } from 'vitest'
import { PRIORIDAD_AVISOS, avisoPrioritario, ordenarAvisos, prioridadAviso, type TipoAviso } from './avisosCaja'

const aviso = (tipo: TipoAviso, id: string = tipo) => ({ tipo, id })

describe('avisosCaja: prioridad de la banda', () => {
  it('el orden es QR > QR de una deuda (T-NUE-124) > error de código > ticket sin cobrar > impresora > cuenta (I10) > cuotas distintas (T-NUE-131) > tope > reimpresión > informativos > nota (T-PC4-08, RF-91) > retiro (T-NUE-130, RF-20)', () => {
    expect(PRIORIDAD_AVISOS).toEqual(['qr', 'cuentaQR', 'codigo', 'ticket', 'impresora', 'cuenta', 'cuotas', 'tope', 'reimpresion', 'informativo', 'nota', 'retiro'])
  })

  it('prioridadAviso: 0 es la más alta y crece en el orden de la lista', () => {
    expect(prioridadAviso('qr')).toBe(0)
    PRIORIDAD_AVISOS.forEach((t, i) => expect(prioridadAviso(t)).toBe(i))
  })

  it.each(PRIORIDAD_AVISOS.map((t, i) => [t, PRIORIDAD_AVISOS.slice(i + 1)] as const).filter(([, resto]) => resto.length > 0))(
    '%s gana contra cada tipo de menor prioridad',
    (tipo, menores) => {
      for (const menor of menores) {
        expect(avisoPrioritario([aviso(menor), aviso(tipo)])?.tipo).toBe(tipo)
        expect(avisoPrioritario([aviso(tipo), aviso(menor)])?.tipo).toBe(tipo)
      }
    },
  )

  it('sin avisos no hay banda', () => {
    expect(avisoPrioritario([])).toBeNull()
  })

  it('con todos los avisos activos se ve el del QR (plata cobrada sin ticket)', () => {
    const todos = [...PRIORIDAD_AVISOS].reverse().map((t) => aviso(t))
    expect(avisoPrioritario(todos)?.tipo).toBe('qr')
  })

  it('ordenarAvisos ordena por prioridad, es estable y no muta la entrada', () => {
    const entrada = [aviso('informativo', 'a'), aviso('qr', 'b'), aviso('qr', 'c'), aviso('impresora', 'd'), aviso('informativo', 'e')]
    const copia = entrada.map((a) => ({ ...a }))
    expect(ordenarAvisos(entrada).map((a) => a.id)).toEqual(['b', 'c', 'd', 'a', 'e'])
    expect(entrada).toEqual(copia)
  })

  it('dos del mismo tipo: gana el primero que llegó', () => {
    expect(avisoPrioritario([aviso('impresora', 'ticket'), aviso('impresora', 'cajon')])?.id).toBe('ticket')
  })
})

describe('avisosCaja: la nota del turno va después de los demás avisos (T-PC4-08, RF-91 CP-72)', () => {
  it.each(['qr', 'codigo', 'impresora', 'tope', 'reimpresion', 'informativo'] as const)('%s tapa a la nota en cualquier orden', (tipo) => {
    expect(avisoPrioritario([aviso('nota'), aviso(tipo)])?.tipo).toBe(tipo)
    expect(avisoPrioritario([aviso(tipo), aviso('nota')])?.tipo).toBe(tipo)
  })
  it('sola, la nota se muestra', () => {
    expect(avisoPrioritario([aviso('nota')])?.tipo).toBe('nota')
  })
})
