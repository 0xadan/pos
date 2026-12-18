// RF-43: el store de avisos de pagos descarta respuestas viejas y, si falla, deja lo último sin avisar.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { AvisoPago } from '../lib/agendaApi'
import { crearPagosAvisos } from './pagosAvisos.svelte'

const aviso = (id: number): AvisoPago => ({
  codigo: 'PAGO_PROVEEDOR_VENCIDO',
  nivel: 'grave',
  texto: `Venció ${id}`,
  datos: { pagoPendienteId: id, proveedorId: 1, proveedorNombre: 'P', concepto: 'c', montoCentavos: 100, vence: '2026-12-15', diasParaVencer: -1 },
})

describe('pagosAvisos', () => {
  it('carga la cantidad y los avisos', async () => {
    const s = crearPagosAvisos({ avisos: async () => [aviso(1), aviso(2)] })
    expect(s.cantidad).toBe(0)
    await s.cargar()
    expect(s.cantidad).toBe(2)
    expect(s.avisos.map((a) => a.datos.pagoPendienteId)).toEqual([1, 2])
  })

  it('descarta la respuesta vieja si llegó otra más nueva', async () => {
    let soltarVieja!: (a: AvisoPago[]) => void
    const respuestas = [new Promise<AvisoPago[]>((r) => (soltarVieja = r)), Promise.resolve([aviso(7)])]
    const s = crearPagosAvisos({ avisos: () => respuestas.shift()! })
    const vieja = s.cargar()
    await s.cargar()
    soltarVieja([aviso(1), aviso(2), aviso(3)])
    await vieja
    expect(s.avisos.map((a) => a.datos.pagoPendienteId)).toEqual([7])
  })

  it('si falla, queda lo último y no tira', async () => {
    let falla = false
    const s = crearPagosAvisos({
      avisos: async () => {
        if (falla) throw new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0)
        return [aviso(1)]
      },
    })
    await s.cargar()
    falla = true
    await expect(s.cargar()).resolves.toBeUndefined()
    expect(s.cantidad).toBe(1)
  })
})
