// T-DIS-01 Tanda 0. F2. Verifica la transcripción de `alLeer` (CajaPC.svelte)
// contra lecturaCaja.casos.json (una prueba por fila) y el orden de las filas.
// RN-15 ADR-0013 CP-37 CP-38.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { destinoLectura, type DestinoLectura } from '../../teclado/modos'
import { BANDERAS, soloBandera, tipoModal, type Bandera } from './modalesCaja.referencia'
import { alLeer, type ContextoLectura, type DecisionLectura } from './lecturaCaja.referencia'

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

const { casos } = JSON.parse(readFileSync(new URL('./lecturaCaja.casos.json', import.meta.url), 'utf8')) as { casos: Caso[] }
const filasModales = (
  JSON.parse(readFileSync(new URL('./modalesCaja.json', import.meta.url), 'utf8')) as {
    filas: { bandera: Bandera; alLeer: number }[]
  }
).filas

/** `sinTeclaConsultor` de CajaPC con la tecla ya resuelta. */
function sinTeclaConsultor(codigo: string, tecla: string): string {
  if (tecla.length === 1 && codigo.charAt(0).toUpperCase() === tecla) return codigo.slice(1)
  return codigo
}

function contexto(c: Caso['entrada']): ContextoLectura {
  return {
    banderas: soloBandera(...c.banderas),
    codigoSinTeclaConsultor: sinTeclaConsultor(c.codigo, c.teclaConsultor),
    ticketEnviando: c.ticketEnviando,
    operandoEspera: c.operandoEspera,
    esperaEnviando: c.esperaEnviando,
    busquedaAbierta: c.busquedaAbierta,
    entradaCodigo: c.entradaCodigo,
    multiplicador: c.multiplicador,
    colaLlena: c.colaLlena,
  }
}

function paso(d: DecisionLectura): number {
  switch (d.tipo) {
    case 'error':
      return d.fila
    case 'consultor':
      return 3
    case 'etiquetas':
      return 4
    case 'rapido':
      return 5
    case 'ticket':
      return 8
  }
}

describe('lecturaCaja.casos.json contra la transcripción de alLeer (T-DIS-01 F2)', () => {
  it('tiene al menos una fila por cada paso 1..8', () => {
    expect([...new Set(casos.map((c) => c.paso))].sort()).toEqual([1, 2, 3, 4, 5, 6, 7, 8])
  })

  it.each(casos)('$id: $descripcion', (c) => {
    const d = alLeer(c.entrada.codigo, c.entrada.destino, contexto(c.entrada))
    expect(paso(d)).toBe(c.paso)
    expect(d.tipo).toBe(c.resultado.tipo)
    if (d.tipo === 'error') expect(d.aviso).toBe(c.resultado.aviso)
    if (d.tipo === 'consultor' || d.tipo === 'etiquetas' || d.tipo === 'rapido') expect(d.codigo).toBe(c.resultado.codigo)
    if (d.tipo === 'ticket') expect(d.entrada).toBe(c.resultado.entrada)
  })
})

describe('lecturaCaja.referencia: orden y paso por bandera (T-DIS-01 F2)', () => {
  it.each(BANDERAS)('con %s sola resuelve en el paso de modalesCaja.json', (bandera) => {
    const b = soloBandera(bandera)
    const destino = destinoLectura({ modal: tipoModal(b), busqueda: false, turno: 'abierto' } as Parameters<typeof destinoLectura>[0])
    const d = alLeer('7790895000997', destino, {
      banderas: b,
      codigoSinTeclaConsultor: '7790895000997',
      ticketEnviando: false,
      operandoEspera: false,
      esperaEnviando: false,
      busquedaAbierta: false,
      entradaCodigo: '',
      multiplicador: 1,
      colaLlena: false,
    })
    expect(paso(d)).toBe(filasModales.find((f) => f.bandera === bandera)!.alLeer)
  })

  const base = {
    codigoSinTeclaConsultor: '7790895000997',
    ticketEnviando: false,
    operandoEspera: false,
    esperaEnviando: false,
    busquedaAbierta: false,
    entradaCodigo: '',
    multiplicador: 1,
    colaLlena: false,
  }

  it('cobro gana a un modal abierto a la vez', () => {
    const d = alLeer('7790895000997', { tipo: 'ignorar', aviso: 'x' }, { ...base, banderas: soloBandera('cobro', 'ayuda', 'consultor') })
    expect(d).toMatchObject({ tipo: 'error', fila: 1 })
  })

  it('consultor gana a etiquetas', () => {
    const d = alLeer('7790895000997', { tipo: 'campo_codigo' }, { ...base, banderas: soloBandera('consultor', 'etiquetas') })
    expect(d.tipo).toBe('consultor')
  })

  it('consultor con otro modal que ignora (ayuda) no consulta: error de modal', () => {
    const d = alLeer('V7790895000997', { tipo: 'ticket' }, { ...base, banderas: soloBandera('consultor', 'ayuda') })
    expect(d).toMatchObject({ tipo: 'error', fila: 2 })
  })

  it('consultor + pesable con destino ticket no consulta (otro modal abierto): cae al destino', () => {
    const d = alLeer('V7790895000997', { tipo: 'ignorar', aviso: 'a' }, { ...base, banderas: soloBandera('consultor', 'pesable') })
    expect(d).toMatchObject({ tipo: 'error', fila: 6 })
  })
})
