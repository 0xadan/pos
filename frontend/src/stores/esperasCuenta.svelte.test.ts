// RF-08, RF-21 (I10, ADR 0102): la transferencia de un cobro de cuenta que llega con la ventana cerrada se avisa en la caja.
import { describe, expect, it, vi } from 'vitest'
import type { EsperaCuenta } from '../lib/clientesApi'
import { crearEsperasCuenta } from './esperasCuenta.svelte'

const LLEGO: EsperaCuenta = { esperaId: 4, clienteId: 9, clienteNombre: 'Rosa Díaz', montoCentavos: 500_000, llego: true }
const ESPERANDO: EsperaCuenta = { ...LLEGO, esperaId: 5, clienteId: 10, clienteNombre: 'Pedro', llego: false }

describe('esperasCuenta', () => {
  it('al llegar el aviso por WebSocket relee la lista y avisa solo de las que llegaron', async () => {
    const listarEsperasCC = vi.fn(async () => [LLEGO, ESPERANDO])
    const s = crearEsperasCuenta({ listarEsperasCC })
    s.alMensajeWS({ tipo: 'cobros_recibidos_nuevos', datos: {} })
    expect(listarEsperasCC).not.toHaveBeenCalled()
    s.alMensajeWS({ tipo: 'esperas_cuenta_cambio', datos: {} })
    await vi.waitFor(() => expect(s.avisos).toEqual([LLEGO]))
  })

  it('cerrar el aviso lo saca y no vuelve con la próxima lectura', async () => {
    const s = crearEsperasCuenta({ listarEsperasCC: async () => [LLEGO] })
    await s.cargar()
    s.cerrar(LLEGO.esperaId)
    await s.cargar()
    expect(s.avisos).toEqual([])
  })

  it('un fallo conserva lo último y una respuesta vieja se descarta', async () => {
    let soltar: (l: EsperaCuenta[]) => void = () => {}
    const listarEsperasCC = vi
      .fn()
      .mockReturnValueOnce(new Promise<EsperaCuenta[]>((r) => (soltar = r)))
      .mockResolvedValueOnce([LLEGO])
      .mockRejectedValueOnce(new Error('sin red'))
    const s = crearEsperasCuenta({ listarEsperasCC })
    const vieja = s.cargar()
    await s.cargar()
    soltar([])
    await vieja
    await s.cargar()
    expect(s.avisos).toEqual([LLEGO])
  })
})
