// T-DIS-04 carril A: presentación de la lista de clientes (lienzo Cliente; decisión 9: deudores primero).
import { describe, expect, it } from 'vitest'
import { iniciales, insigniaCliente, ordenarDeudoresPrimero, ordenarPorNombre, textoLimiteFiado, type ClienteFila } from './iniciales'

describe('iniciales', () => {
  it.each([
    ['María Gómez', 'MG'],
    ['Gómez Hnos.', 'GH'],
    ['Ana', 'A'],
    ['  rosa   gómez  ', 'RG'],
    ['Juan Carlos Pérez', 'JC'],
    ['"El Tano" Rossi', 'ET'],
    ['Ñato Ávila', 'ÑÁ'],
    ['', ''],
  ])('%j → %j', (nombre, esperado) => {
    expect(iniciales(nombre)).toBe(esperado)
  })
})

function fila(nombre: string, saldo: number, estado: ClienteFila['estadoDeuda'] = saldo > 0 ? 'dentro_limite' : 'sin_deuda'): ClienteFila {
  return { nombre, saldoCentavos: saldo, limiteCentavos: 0, estadoDeuda: estado }
}

describe('ordenarDeudoresPrimero', () => {
  it('deudores primero sin cambiar el orden dentro de cada grupo', () => {
    const lista = [fila('Ana', 0), fila('Beto', 500), fila('Carla', 0), fila('Dani', 100, 'limite_superado')]
    expect(ordenarDeudoresPrimero(lista).map((c) => c.nombre)).toEqual(['Beto', 'Dani', 'Ana', 'Carla'])
    expect(lista.map((c) => c.nombre)).toEqual(['Ana', 'Beto', 'Carla', 'Dani'])
  })
  it('saldo a favor (negativo) va con los que no deben', () => {
    expect(ordenarDeudoresPrimero([fila('A', -100), fila('B', 1)]).map((c) => c.nombre)).toEqual(['B', 'A'])
  })
  it('lista vacía', () => {
    expect(ordenarDeudoresPrimero([])).toEqual([])
  })
})

describe('textoLimiteFiado', () => {
  it('con límite y sin límite (fía sin tope)', () => {
    expect(textoLimiteFiado(5_000_000)).toBe('Límite de fiado $50.000')
    expect(textoLimiteFiado(0)).toBe('Fiado sin tope')
  })
})

describe('insigniaCliente', () => {
  it('debe, pasó el límite y al día', () => {
    expect(insigniaCliente(fila('A', 1_250_000))).toEqual({ texto: 'Debe $12.500', tono: 'deuda' })
    expect(insigniaCliente(fila('A', 1_250_050, 'limite_superado'))).toEqual({
      texto: 'Debe $12.500,50 · pasó el límite',
      tono: 'superado',
    })
    expect(insigniaCliente(fila('A', 0))).toEqual({ texto: '✓ Al día', tono: 'al_dia' })
    expect(insigniaCliente(fila('A', -500))).toEqual({ texto: '✓ Al día', tono: 'al_dia' })
  })
})

// RF-21 (auditoría 2026-12-26, U-077): el acento no manda al final.
describe('ordenarPorNombre', () => {
  it('«María» va antes que «Marta» y «Álvarez» antes que «Bravo»', () => {
    const entrada = ['Bravo', 'Marta', 'María', 'Álvarez'].map((n) => fila(n, 0))
    expect(ordenarPorNombre(entrada).map((c) => c.nombre)).toEqual(['Álvarez', 'Bravo', 'María', 'Marta'])
    expect(entrada[0].nombre).toBe('Bravo')
  })
})
