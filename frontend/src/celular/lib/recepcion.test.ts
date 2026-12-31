// RF-98, CP-117 (T-AND3-06): lo que llegó de un pedido, renglón por renglón.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { alternar, conBorrador, crearRecepcion, cuanto, leerLlegada, llegoTodo, recibidos, textoFalta, textoLlego, textoTerminar, type RenglonRecepcion } from './recepcion'

const sprite: RenglonRecepcion = { itemId: 7, nombre: 'Sprite 2,25 L', pesable: false, pack: 8, piezas: null, esperada: 16_000, recibida: null }
const suelto = { ...sprite, itemId: 8, pack: 1, esperada: 6_000 }
const queso = { ...sprite, itemId: 9, pesable: true, pack: 1, piezas: 2, esperada: 8_000 }
const con = (r: RenglonRecepcion, recibida: number | null) => ({ ...r, recibida })

describe('textos', () => {
  it('lo pedido, por pack, suelto, por kilo y en piezas', () => {
    expect([cuanto(sprite), cuanto(con({ ...sprite, esperada: 8_000 }, null)), cuanto({ ...sprite, esperada: 12_000 }), cuanto(suelto), cuanto(queso), cuanto({ ...queso, piezas: null })]).toEqual([
      '2 packs de 8',
      '1 pack de 8',
      '12 unidades',
      '6 unidades',
      '2 piezas · 8 kg',
      '8 kg',
    ])
  })
  it('lo que llegó y lo que falta', () => {
    expect(textoLlego(sprite)).toBeNull()
    expect(textoFalta(sprite)).toBeNull()
    expect([textoLlego(con(sprite, 8_000)), textoFalta(con(sprite, 8_000))]).toEqual(['Llegó 1 pack', 'Falta 1 pack'])
    expect([textoLlego(con(sprite, 12_000)), textoFalta(con(sprite, 12_000))]).toEqual(['Llegaron 12 unidades', 'Faltan 4 unidades'])
    expect([textoLlego(con(sprite, 0)), textoFalta(con(sprite, 0))]).toEqual(['No llegó', null])
    expect([textoLlego(con(sprite, 24_000)), textoFalta(con(sprite, 24_000))]).toEqual(['Llegaron 3 packs', null])
    expect([textoLlego(con(queso, 7_850)), textoFalta(con(queso, 7_850))]).toEqual(['Llegaron 7,85 kg', 'Faltan 0,15 kg'])
    expect([textoLlego(con(suelto, 1_000)), textoFalta(con(suelto, 5_000))]).toEqual(['Llegó 1 unidad', 'Falta 1 unidad'])
  })
  it('antes de terminar dice cuántos faltan; sin faltantes no pregunta', () => {
    expect(textoTerminar([con(sprite, 16_000), con(suelto, 7_000)])).toBeNull()
    expect(textoTerminar([con(sprite, 8_000), suelto])).toBe('No llegó 1 producto y 1 llegó incompleto. Queda anotado en el pedido.')
    expect(textoTerminar([con(sprite, 0), suelto, con(queso, 8_000)])).toBe('No llegaron 2 productos. Queda anotado en el pedido.')
    expect(textoTerminar([con(sprite, 1_000), con(suelto, 1_000)])).toBe('2 productos llegaron incompletos. Queda anotado en el pedido.')
  })
})

describe('tildar', () => {
  it('la casilla pone lo pedido y la vuelve a sacar', () => {
    expect(alternar(sprite).recibida).toBe(16_000)
    expect(alternar(con(sprite, 8_000)).recibida).toBeNull()
    expect(alternar(con(sprite, 0)).recibida).toBe(16_000)
  })
  it('«Llegó todo» tilda el resto y no toca lo que ya se anotó', () => {
    const rs = llegoTodo([con(sprite, 8_000), con(suelto, 0), queso])
    expect(rs.map((r) => r.recibida)).toEqual([8_000, 0, 8_000])
    expect(recibidos(rs)).toBe(2)
  })
  it('lo escrito, en packs, unidades o kilos', () => {
    expect(leerLlegada('1', sprite, true)).toBe(8_000)
    expect(leerLlegada('12', sprite, false)).toBe(12_000)
    expect(leerLlegada('7,85', queso, false)).toBe(7_850)
    expect([leerLlegada('', sprite, true), leerLlegada('1,5', sprite, true), leerLlegada('hola', queso, false)]).toEqual([null, null, null])
    // Más de lo que admite un pedido.
    expect(leerLlegada('9999', { ...sprite, pack: 9999 }, true)).toBeNull()
  })
  it('lo tildado sigue si se vuelve a entrar, salvo que el renglón haya cambiado', () => {
    const antes = [con(sprite, 8_000), con(suelto, 6_000)]
    expect(conBorrador([sprite, { ...suelto, esperada: 3_000 }, queso], antes).map((r) => r.recibida)).toEqual([8_000, null, null])
  })
})

describe('cliente', () => {
  it('manda un renglón por producto, con 0 en lo que no se tildó, y repite la clave hasta que entra', async () => {
    let n = 0
    const pedir = vi.fn().mockRejectedValueOnce(new ErrorApi('sin_conexion', 'Sin conexión', 0)).mockResolvedValue({ guardada: true })
    const cliente = crearRecepcion({ pedir }, () => `k-${++n}`)
    const rs = [con(sprite, 8_000), suelto]
    await expect(cliente.terminar(3, rs)).rejects.toThrow()
    await cliente.terminar(3, rs)
    await cliente.terminar(3, rs)
    const cuerpo = (clave: string) => [
      'POST',
      '/api/celular/pedidos/3/recepcion',
      {
        clave_solicitud: clave,
        renglones: [
          { item_id: 7, esperada_milesimas: 16_000, recibida_milesimas: 8_000 },
          { item_id: 8, esperada_milesimas: 6_000, recibida_milesimas: 0 },
        ],
      },
    ]
    expect(pedir.mock.calls).toEqual([cuerpo('k-1'), cuerpo('k-1'), cuerpo('k-2')])
  })
})
