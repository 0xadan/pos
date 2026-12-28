// T-DIS-01 Tanda 4a. F1. Módulo nuevo `teclado/modalesCaja.ts`, comparado con el
// oráculo de la Tanda 0 (modalesCaja.referencia.ts + modalesCaja.json) y, para
// las 2^21 combinaciones de banderas, con la referencia. RN-15 ADR-0013.
//
// Contrato fijado (derivado de CajaPC.svelte L272-319, 515-536, 546-619, 1694-1736):
//   export type EstadoModalesCaja = Record<Bandera, boolean>   // las 21 banderas (la 21 es de T-DIS-02) de modalesCaja.json
//   export function hayModalAbierto(e): boolean                // = modalAbierto
//   export function hayModalSinConsultor(e): boolean           // = modalAbiertoSinConsultor
//   export function tipoModalCaja(e): TipoModal | null         // precedencia campo_codigo > consultor > pesable > cobro > ignorar
//   export function bloqueoDeLectura(e): 'cobro' | 'modal' | null
//       'cobro' = cobro o esperaQR (paso 1 de alLeer); 'modal' = espera, ayuda, cliente, cobroCC,
//       cancelar, caja, ajuste, cajon, consultarVentas, informe o senaEnvase (paso 2); si no, null.
//   export function modalActivo(e, 'cancelar' | 'confirmar'): Bandera | null   // Esc / Enter; una sola tabla de orden
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import {
  bloqueoDeLectura,
  hayModalAbierto,
  hayModalSinConsultor,
  modalActivo,
  tipoModalCaja,
  type EstadoModalesCaja,
} from './modalesCaja'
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
} from '../lib/testdata/modalesCaja.referencia'
import { alLeer } from '../lib/testdata/lecturaCaja.referencia'

interface Fila {
  bandera: Bandera
  modalAbierto: boolean
  sinConsultor: boolean
  tipoModal: TipoModalRef
  alLeer: number
  cancelar: number | null
  confirmar: number | null
}
const { filas } = JSON.parse(readFileSync(new URL('../lib/testdata/modalesCaja.json', import.meta.url), 'utf8')) as {
  filas: Fila[]
}

function estado(...activas: Bandera[]): EstadoModalesCaja {
  return soloBandera(...activas)
}

describe('modalesCaja contra modalesCaja.json, una bandera sola (T-DIS-01 F1)', () => {
  it.each(filas)('$bandera', (f) => {
    const e = estado(f.bandera)
    expect(hayModalAbierto(e)).toBe(f.modalAbierto)
    expect(hayModalSinConsultor(e)).toBe(f.sinConsultor)
    expect(tipoModalCaja(e)).toBe(f.tipoModal)
    const esc = modalActivo(e, 'cancelar')
    expect(esc === null ? null : ORDEN_CANCELAR.indexOf(esc as Bandera) + 1).toBe(f.cancelar)
    if (f.cancelar !== null) expect(esc).toBe(f.bandera)
    const enter = modalActivo(e, 'confirmar')
    expect(enter === null ? null : ORDEN_CONFIRMAR.indexOf(enter as Bandera) + 1).toBe(f.confirmar)
    if (f.confirmar !== null) expect(enter).toBe(f.bandera)
  })

  it('ninguna bandera: false / null', () => {
    const e = sinBanderas()
    expect(hayModalAbierto(e)).toBe(false)
    expect(hayModalSinConsultor(e)).toBe(false)
    expect(tipoModalCaja(e)).toBeNull()
    expect(bloqueoDeLectura(e)).toBeNull()
    expect(modalActivo(e, 'cancelar')).toBeNull()
    expect(modalActivo(e, 'confirmar')).toBeNull()
  })

  it('diferencias explícitas: reabriendo no actúa, esperaQR solo cancela, consultor no cuenta sin consultor', () => {
    expect(modalActivo(estado('reabriendo'), 'cancelar')).toBeNull()
    expect(modalActivo(estado('reabriendo'), 'confirmar')).toBeNull()
    expect(modalActivo(estado('esperaQR'), 'cancelar')).toBe('esperaQR')
    expect(modalActivo(estado('esperaQR'), 'confirmar')).toBeNull()
    expect(hayModalSinConsultor(estado('consultor'))).toBe(false)
    expect(hayModalSinConsultor(estado('reabriendo'))).toBe(false)
    expect(modalActivo(estado('esperaQR', 'cobro'), 'cancelar')).toBe('esperaQR')
    expect(modalActivo(estado('ajuste', 'cobro'), 'cancelar')).toBe('ajuste')
  })
})

describe('ventanita del PIN encima de otro modal (RN-15, RN-21; T-DIS-04 tanda 0)', () => {
  it.each(['ajuste', 'senaEnvase', 'consultarVentas', 'rapido', 'etiquetas', 'consultor', 'pesable'] as const)('sobre %s: ignora la lectura y Esc/Enter van a la ventanita', (abajo) => {
    const e = estado('pin', abajo)
    expect(tipoModalCaja(e)).toBe('ignorar')
    expect(bloqueoDeLectura(e)).toBe('modal')
    expect(modalActivo(e, 'cancelar')).toBe('pin')
    expect(modalActivo(e, 'confirmar')).toBe('pin')
  })
})

describe('modalesCaja contra la referencia en las 2^21 combinaciones (T-DIS-01 F1)', () => {
  const ext = (n: number): EstadoModalesCaja => {
    const e = sinBanderas()
    for (let i = 0; i < BANDERAS.length; i++) e[BANDERAS[i]!] = (n & (1 << i)) !== 0
    return e
  }
  const bloqueoReferencia = (e: EstadoModalesCaja): 'cobro' | 'modal' | null => {
    const d = alLeer(
      '7790895000997',
      { tipo: 'ticket' },
      {
        banderas: e,
        codigoSinTeclaConsultor: '7790895000997',
        ticketEnviando: false,
        operandoEspera: false,
        esperaEnviando: false,
        busquedaAbierta: false,
        entradaCodigo: '',
        multiplicador: 1,
        colaLlena: false,
      },
    )
    if (d.tipo === 'error' && d.fila === 1) return 'cobro'
    if (d.tipo === 'error' && d.fila === 2) return 'modal'
    return null
  }

  it('los 5 resultados + bloqueoDeLectura coinciden en todas', { timeout: 120_000 }, () => {
    const malas: string[] = []
    for (let n = 0; n < 1 << BANDERAS.length; n++) {
      const e = ext(n)
      if (
        hayModalAbierto(e) !== modalAbierto(e) ||
        tipoModalCaja(e) !== tipoModal(e) ||
        hayModalSinConsultor(e) !== modalAbiertoSinConsultor(e) ||
        modalActivo(e, 'cancelar') !== cancelarModalActivo(e) ||
        modalActivo(e, 'confirmar') !== confirmarModalActivo(e) ||
        bloqueoDeLectura(e) !== bloqueoReferencia(e)
      ) {
        malas.push(n.toString(2))
        if (malas.length >= 5) break
      }
    }
    expect(malas).toEqual([])
  })
})
