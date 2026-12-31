// T-AND3-03. RF-79 (láminas 04q): los textos del tablero y lo que hay para resolver.
import { describe, expect, it } from 'vitest'
import type { Api } from '../../lib/api'
import { comoAyer, contestoTodo, cuantasHoy, esteTurno, pedirTablero, quienAbrio, renglonesResolver, textoDiferencia, textoTope, tonoTope, type Tablero } from './tableroCelular'

const ahora = new Date('2026-12-30T13:24:00.000Z') // 10:24 en Buenos Aires
const json = {
  hasta: '2026-12-30T13:24:00.000Z',
  hoy_centavos: 880_050,
  ayer_centavos: 700_000,
  ventas: 3,
  medios: [{ medio: 'EFECTIVO', hoy_centavos: 880_050, ayer_centavos: 700_000 }],
  turno: { operador: 'Marta', apertura: '2026-12-30T11:02:00.000Z', vendido_centavos: 880_050 },
  ultimo_cierre: { cierre: '2026-12-30T00:14:00.000Z', diferencia_centavos: -150_000 },
  topes: [
    { cuit: '20300000011', razon_social: 'Adán', porcentaje_pb: 8_239, nivel: 'amarilla' },
    { cuit: '20300000012', razon_social: '', porcentaje_pb: null, nivel: 'sin_tope' },
  ],
}
const leer = (cuerpo: unknown): Promise<Tablero> => pedirTablero({ pedir: async () => cuerpo } as unknown as Api)
const sinEspacioDuro = (t: string) => t.replace(/ /g, ' ')

describe('el día', () => {
  it('lee el tablero', async () => {
    const t = await leer(json)
    expect(t.medios).toEqual([{ medio: 'EFECTIVO', hoyCentavos: 880_050, ayerCentavos: 700_000 }])
    expect(t.ultimoCierre?.diferenciaCentavos).toBe(-150_000)
    expect(t.topes[1]).toEqual({ cuit: '20300000012', razonSocial: '', porcentajePb: null, nivel: 'sin_tope' })
    const vacio = await leer({ ...json, turno: null, ultimo_cierre: null, medios: [], topes: [] })
    expect([vacio.turno, vacio.ultimoCierre]).toEqual([null, null])
  })
  it('un importe que no es entero no se muestra', async () => {
    await expect(leer({ ...json, hoy_centavos: 10.5 })).rejects.toThrow()
  })
  it('quién abrió: la hora, o el día si no fue hoy', async () => {
    const t = await leer(json)
    expect(quienAbrio(t, ahora)).toBe('Abrió Marta, 08:02')
    expect(quienAbrio({ turno: { ...t.turno!, apertura: '2026-12-29T21:00:00.000Z' } }, ahora)).toBe('Abrió Marta, 29/12 18:00')
    expect(quienAbrio({ turno: null }, ahora)).toBe('La caja está cerrada')
  })
  it('«Este turno» solo si no es lo mismo que el día', async () => {
    const t = await leer(json)
    expect(esteTurno(t, ahora)).toBeNull()
    expect(esteTurno({ ...t, turno: null }, ahora)).toBeNull()
    const largo = { ...t, turno: { operador: 'Marta', apertura: '2026-12-29T21:00:00.000Z', vendidoCentavos: 1_000_000 } }
    expect(esteTurno(largo, ahora)).toEqual({ desde: 'Desde 29/12 18:00', monto: '$10.000,00' })
  })
  it('diferencia, tope, ventas y ayer', () => {
    expect([-150_000, 0, 20_000].map(textoDiferencia)).toEqual(['Faltaron $1.500,00', 'Sin diferencia', 'Sobraron $200,00'])
    expect([8_239, 9_999, 10_000, null].map((n) => sinEspacioDuro(textoTope(n)))).toEqual(['82,3 %', '99,9 %', '100 %', 'Sin tope cargado'])
    expect(['normal', 'amarilla', 'roja', 'superado'].map(tonoTope)).toEqual([undefined, 'aten', 'error', 'error'])
    expect([0, 1, 112].map(cuantasHoy)).toEqual(['sin ventas', '1 venta', '112 ventas'])
    expect([0, 700_000].map(comoAyer)).toEqual(['nada', '$7.000,00'])
  })
})

describe('para resolver', () => {
  const nada = { cobros: { cantidad: 0, centavos: 0 }, avisos: [], etiquetas: 0, deudores: { cantidad: 0, centavos: 0 } }
  it('solo lo que tiene algo, en singular o plural', () => {
    expect(renglonesResolver(nada)).toEqual([])
    const uno = { cobros: { cantidad: 1, centavos: 5_000 }, avisos: [{ codigo: 'X', nivel: 'grave' as const, texto: 'ARCA rechazó 1 factura.', datos: {} }], etiquetas: 1, deudores: { cantidad: 1, centavos: 100 } }
    expect(renglonesResolver(uno).map((r) => [r.texto, r.monto ?? r.detalle, r.ruta])).toEqual([
      ['1 cobro a revisar', '$50,00', '#/mas/cobros'],
      ['1 aviso', 'ARCA rechazó 1 factura.', '#/mas/avisos'],
      ['1 etiqueta para imprimir', undefined, '#/imprimir'],
      ['1 cliente debe', '$1,00', '#/mas/clientes'],
    ])
    expect(renglonesResolver({ ...nada, deudores: { cantidad: 4, centavos: 9_645_000 } })[0]).toMatchObject({ texto: '4 clientes deben', monto: '$96.450,00' })
  })
  it('sin una respuesta no se puede decir que está todo al día', () => {
    expect(contestoTodo(nada)).toBe(true)
    expect(contestoTodo({ ...nada, avisos: undefined })).toBe(false)
  })
})
