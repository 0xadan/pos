// T-AND2-04, RN-28.9, CP-121: el Cierre Z avisa lo que falta pasar de cada celular.
import { expect, it, vi } from 'vitest'
import { avisosDeCelulares } from './ventasEnCelulares'

it('un aviso por celular, primero los que tienen ventas', async () => {
  const pedir = vi.fn().mockResolvedValue({
    con_ventas: [
      { nombre: 'Celular de Marta', cantidad: 3, total_centavos: 2_130_000, dado_de_baja: true },
      { nombre: 'Celular de Ana', cantidad: 1, total_centavos: 420_000, dado_de_baja: false },
    ],
    sin_conectar: ['Celular de Lucas'],
  })
  expect(await avisosDeCelulares({ pedir } as never)).toEqual([
    { titulo: '«Celular de Marta (dado de baja)» tiene 3 ventas sin pasar por $21.300.', texto: 'Pasalas desde ese celular. Si cerrás antes, entran en el turno que sigue.' },
    { titulo: '«Celular de Ana» tiene 1 venta sin pasar por $4.200.', texto: 'Pasala desde ese celular. Si cerrás antes, entra en el turno que sigue.' },
    { titulo: '«Celular de Lucas» no se conectó desde que volvió el sistema.', texto: 'Puede tener ventas guardadas.' },
  ])
})
