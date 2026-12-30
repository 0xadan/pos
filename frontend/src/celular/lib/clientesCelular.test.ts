// T-AND1-02 tanda 5, RF-21 (lámina 04e «Clientes y fiado»): «Deben» trae solo a quien debe, primero quien más debe.
//
// Contrato (frontend/src/celular/lib/clientesCelular.ts):
//   listaClientes<C extends { nombre: string; saldoCentavos: number }>(clientes: C[], filtro: 'deben' | 'todos'): C[]
import { describe, expect, it } from 'vitest'
import { listaClientes } from './clientesCelular'

const clientes = [
  { nombre: 'Rubén', saldoCentavos: 525_050 },
  { nombre: 'Ana', saldoCentavos: 0 },
  { nombre: 'Jorge', saldoCentavos: 6_230_000 },
  { nombre: 'Saldo a favor', saldoCentavos: -100 },
]

describe('lista de clientes', () => {
  it('deben y todos', () => {
    expect(listaClientes(clientes, 'deben').map((c) => c.nombre)).toEqual(['Jorge', 'Rubén'])
    const todos = listaClientes(clientes, 'todos').map((c) => c.nombre)
    expect(todos.slice(0, 2)).toEqual(['Jorge', 'Rubén'])
    expect(todos).toHaveLength(4)
  })
})
