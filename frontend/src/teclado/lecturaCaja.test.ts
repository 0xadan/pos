// T-DIS-01 Tanda 4a. F2. Módulo nuevo `teclado/lecturaCaja.ts`: la decisión de `alLeer`
// de CajaPC.svelte (L546-619) como DATO; el audio, el aviso y la cola los aplica la vista.
// Se compara con lecturaCaja.casos.json (23 casos, 8 pasos) y con la referencia. RN-15 ADR-0013 CP-37 CP-38.
//
// Contrato fijado:
//   export interface EstadoLectura {                 // mismos campos que la referencia (ContextoLectura)
//     banderas: EstadoModalesCaja; codigoSinTeclaConsultor: string; ticketEnviando: boolean
//     operandoEspera: boolean; esperaEnviando: boolean; busquedaAbierta: boolean
//     entradaCodigo: string; multiplicador: number; colaLlena: boolean }
//   export type DecisionLectura =
//     | { tipo: 'error'; aviso: string; fila: number }          // fila = paso 1,2,5,6,7 u 8
//     | { tipo: 'consultor'; codigo: string } | { tipo: 'etiquetas'; codigo: string } | { tipo: 'rapido'; codigo: string }
//     | { tipo: 'ticket'; entrada: string; limpiarEntrada: boolean; tomarMultiplicador: boolean }
//   export function decidirLectura(codigo: string, destino: DestinoLectura, estado: EstadoLectura): DecisionLectura
//   Función pura: no suena, no avisa, no encola. Orden de los pasos: 1 cobro/esperaQR, 2 modales que ignoran,
//   3 consultor, 4 etiquetas, 5 campo_codigo/rapido, 6 destino ignorar, 7 espera en vuelo, 8 ticket (y cola llena).
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { destinoLectura, type DestinoLectura } from './modos'
import { decidirLectura, type EstadoLectura } from './lecturaCaja'
import { BANDERAS, sinBanderas, soloBandera, tipoModal, type Bandera } from '../lib/testdata/modalesCaja.referencia'
import { alLeer, TXT_ESPERA } from '../lib/testdata/lecturaCaja.referencia'

interface Caso {
  id: string
  paso: number
  descripcion: string
  entrada: {
    banderas: Bandera[]
    destino: DestinoLectura
    codigo: string
    teclaConsultor: string
    ticketEnviando: boolean
    operandoEspera: boolean
    esperaEnviando: boolean
    entradaCodigo: string
    multiplicador: number
    busquedaAbierta: boolean
    colaLlena: boolean
  }
  resultado: { tipo: string; aviso?: string; codigo?: string; entrada?: string }
}
const { casos } = JSON.parse(readFileSync(new URL('../lib/testdata/lecturaCaja.casos.json', import.meta.url), 'utf8')) as {
  casos: Caso[]
}

/** `sinTeclaConsultor` de CajaPC con la tecla ya resuelta. */
function sinTecla(codigo: string, tecla: string): string {
  return tecla.length === 1 && codigo.charAt(0).toUpperCase() === tecla ? codigo.slice(1) : codigo
}

function estadoDe(c: Caso['entrada']): EstadoLectura {
  return {
    banderas: soloBandera(...c.banderas),
    codigoSinTeclaConsultor: sinTecla(c.codigo, c.teclaConsultor),
    ticketEnviando: c.ticketEnviando,
    operandoEspera: c.operandoEspera,
    esperaEnviando: c.esperaEnviando,
    busquedaAbierta: c.busquedaAbierta,
    entradaCodigo: c.entradaCodigo,
    multiplicador: c.multiplicador,
    colaLlena: c.colaLlena,
  }
}

describe('decidirLectura contra lecturaCaja.casos.json (T-DIS-01 F2)', () => {
  it('hay casos para los 8 pasos', () => {
    expect([...new Set(casos.map((c) => c.paso))].sort()).toEqual([1, 2, 3, 4, 5, 6, 7, 8])
  })

  it.each(casos)('$id: $descripcion', (c) => {
    const d = decidirLectura(c.entrada.codigo, c.entrada.destino, estadoDe(c.entrada))
    expect(d.tipo).toBe(c.resultado.tipo)
    if (d.tipo === 'error') {
      expect(d.aviso).toBe(c.resultado.aviso)
      expect(d.fila).toBe(c.paso)
    }
    if (d.tipo === 'consultor' || d.tipo === 'etiquetas' || d.tipo === 'rapido') expect(d.codigo).toBe(c.resultado.codigo)
    if (d.tipo === 'ticket') expect(d.entrada).toBe(c.resultado.entrada)
  })

  it('el ticket limpia la entrada salvo en Búsqueda y toma el multiplicador si la entrada lo lleva', () => {
    const base = casos.find((c) => c.id === '8-ticket-3x')!
    expect(decidirLectura(base.entrada.codigo, base.entrada.destino, estadoDe(base.entrada))).toMatchObject({
      tipo: 'ticket',
      limpiarEntrada: true,
      tomarMultiplicador: true,
    })
    const busq = casos.find((c) => c.id === '8-ticket-busqueda')!
    expect(decidirLectura(busq.entrada.codigo, busq.entrada.destino, estadoDe(busq.entrada))).toMatchObject({
      tipo: 'ticket',
      limpiarEntrada: false,
      tomarMultiplicador: false,
    })
    const sin = casos.find((c) => c.id === '8-ticket')!
    expect(decidirLectura(sin.entrada.codigo, sin.entrada.destino, estadoDe(sin.entrada))).toMatchObject({
      limpiarEntrada: true,
      tomarMultiplicador: false,
    })
  })
})

describe('decidirLectura: orden de los pasos (T-DIS-01 F2)', () => {
  const base: Omit<EstadoLectura, 'banderas'> = {
    codigoSinTeclaConsultor: '7790895000997',
    ticketEnviando: false,
    operandoEspera: false,
    esperaEnviando: false,
    busquedaAbierta: false,
    entradaCodigo: '',
    multiplicador: 1,
    colaLlena: false,
  }
  it('cobro gana a un modal que ignora y al consultor', () => {
    const d = decidirLectura('7790895000997', { tipo: 'ignorar', aviso: 'x' }, { ...base, banderas: soloBandera('cobro', 'ayuda', 'consultor') })
    expect(d).toMatchObject({ tipo: 'error', fila: 1 })
  })
  it('consultor gana a etiquetas', () => {
    const d = decidirLectura('7790895000997', { tipo: 'campo_codigo' }, { ...base, banderas: soloBandera('consultor', 'etiquetas') })
    expect(d.tipo).toBe('consultor')
  })
  it('espera en vuelo con cola llena: el paso 7 gana al 8 y avisa lo mismo', () => {
    const d = decidirLectura('7790895000997', { tipo: 'ticket' }, { ...base, banderas: sinBanderas(), operandoEspera: true, colaLlena: true })
    expect(d).toMatchObject({ tipo: 'error', fila: 7, aviso: TXT_ESPERA })
  })
})

describe('decidirLectura contra la referencia en las 2^21 combinaciones (T-DIS-01 F2)', () => {
  it('misma decisión con el destino que da la vista para cada combinación', { timeout: 120_000 }, () => {
    const malas: number[] = []
    for (let n = 0; n < 1 << BANDERAS.length; n++) {
      const b = sinBanderas()
      for (let i = 0; i < BANDERAS.length; i++) b[BANDERAS[i]!] = (n & (1 << i)) !== 0
      const destino = destinoLectura({ modal: tipoModal(b), busqueda: false, turno: 'abierto' } as Parameters<typeof destinoLectura>[0])
      const est: EstadoLectura = {
        banderas: b,
        codigoSinTeclaConsultor: '7790895000997',
        ticketEnviando: false,
        operandoEspera: false,
        esperaEnviando: false,
        busquedaAbierta: false,
        entradaCodigo: '',
        multiplicador: 1,
        colaLlena: false,
      }
      const esperado = alLeer('V7790895000997', destino, est)
      const real = decidirLectura('V7790895000997', destino, est)
      if (JSON.stringify(real) !== JSON.stringify(esperado)) {
        malas.push(n)
        if (malas.length >= 5) break
      }
    }
    expect(malas).toEqual([])
  })
})
