// SIM-20261228 M1 (RF-08, RF-21, RF-77, ADR 0102): al retomar la espera después de recargar se devuelven sus datos, para que
// «Ya pagó: cargar a mano» siga con ese importe y esa cuenta. El recorrido está en e2e/conectar-pantallas.spec.ts.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { EsperaCC, ResultadoCobroCC } from '../lib/clientesApi'
import { crearEsperaCC, type ApiEsperaCC } from './esperaCC.svelte'
import type { PedidoPin } from './ventanaPin.svelte'

const ESPERA: EsperaCC = {
  id: 4, estado: 'EsperandoPago', cuentaCobroId: 3, montoCentavos: 150_000, desde: '', venceEn: '', buscando: false, aviso: null, pagoId: null, candidatas: [],
}
const armar = (ver: ApiEsperaCC['verEsperaCC']) => crearEsperaCC({ verEsperaCC: ver } as ApiEsperaCC, { alAprobar: () => {}, preguntar: async () => false, pedirPin: () => false })

describe('reanudar', () => {
  it('devuelve la espera abierta', async () => {
    const t = armar(async () => ESPERA)
    expect(await t.reanudar(7)).toEqual(ESPERA)
    expect(t.espera).toEqual(ESPERA)
  })
  it.each([
    ['no hay', async () => null],
    ['ya terminó', async () => ({ ...ESPERA, estado: 'Cancelado' as const })],
    ['sin red', async () => { throw new Error('sin red') }],
  ])('%s: null', async (_n, ver) => {
    const t = armar(ver)
    expect(await t.reanudar(7)).toBeNull()
    expect(t.espera).toBeNull()
  })
  it('si mientras tanto se eligió otro cliente, la respuesta vieja no vale', async () => {
    const t = armar(async (id) => (id === 7 ? ESPERA : null))
    const vieja = t.reanudar(7)
    await t.reanudar(8)
    expect(await vieja).toBeNull()
    expect(t.espera).toBeNull()
  })
})

// RN-03, RN-23, T-NUE-155: confirmar puede preguntar si es la misma transferencia y pedir el PIN del Dueño.
describe('confirmar', () => {
  const HECHO = { pago: { id: 1 } } as unknown as ResultadoCobroCC
  const repetida = (clave: string) =>
    new ErrorApi('transferencia_repetida', 'x', 409, { parecidas: [{ clave, numero_ticket: null, creado: '2026-12-30T09:59:00.000Z', a_mano: true }] })
  const CANDIDATA = { ...ESPERA, candidatas: [{ id: 9, montoCentavos: 150_000, creado: '', e2eFin: '' }] }

  async function conCandidata(respuestas: (ResultadoCobroCC | Error)[], esOtra: boolean) {
    const confirmarEsperaCC = vi.fn<ApiEsperaCC['confirmarEsperaCC']>(async () => {
      const r = respuestas.shift()!
      if (r instanceof Error) throw r
      return r
    })
    const ventanas: PedidoPin[] = []
    const alAprobar = vi.fn()
    const preguntar = vi.fn(async () => esOtra)
    const t = crearEsperaCC({ verEsperaCC: async () => CANDIDATA, confirmarEsperaCC } as unknown as ApiEsperaCC, {
      alAprobar,
      preguntar,
      pedirPin: (p) => ventanas.push(p) > 0,
    })
    await t.reanudar(7)
    return { t, ventanas, alAprobar, preguntar, enviados: () => confirmarEsperaCC.mock.calls }
  }

  it('«Es otra» confirma la misma con lo que se vio', async () => {
    const a = await conCandidata([repetida('pago-1'), HECHO], true)
    await a.t.confirmar()
    expect(a.preguntar).toHaveBeenCalledWith({ montoCentavos: 150_000, parecidas: [expect.objectContaining({ clave: 'pago-1', numeroTicket: null })] })
    expect(a.enviados()).toEqual([[7, 4, 9, []], [7, 4, 9, ['pago-1']]])
    expect(a.alAprobar).toHaveBeenCalledOnce()
    expect(a.t.espera).toBeNull()
  })

  it('«Es la misma» deja la espera como estaba', async () => {
    const a = await conCandidata([repetida('pago-1')], false)
    await a.t.confirmar()
    expect(a.enviados()).toHaveLength(1)
    expect(a.alAprobar).not.toHaveBeenCalled()
    expect(a.t).toMatchObject({ elegida: 9, enviando: false, error: null })
    expect(a.t.espera?.id).toBe(4)
  })

  it('si puede ser de otro pago pide el PIN del Dueño; uno malo no la cierra', async () => {
    const a = await conCandidata([repetida('pago-1'), new ErrorApi('pin_requerido', 'x', 409), new ErrorApi('pin_incorrecto', 'malo', 403), HECHO], true)
    const r = a.t.confirmar()
    await vi.waitFor(() => expect(a.ventanas).toHaveLength(1))
    expect(a.ventanas[0].linea).toBe('La transferencia puede ser de otro pago')
    expect(await a.ventanas[0].enviar('0000')).toHaveProperty('errorPin')
    expect(await a.ventanas[0].enviar('1234')).toEqual({ listo: true })
    await r
    expect(a.enviados().at(-1)).toEqual([7, 4, 9, ['pago-1'], '1234'])
    expect(a.alAprobar).toHaveBeenCalledOnce()
  })

  it('cancelar el PIN no cobra ni muestra un error', async () => {
    const a = await conCandidata([new ErrorApi('pin_requerido', 'x', 409)], true)
    const r = a.t.confirmar()
    await vi.waitFor(() => expect(a.ventanas).toHaveLength(1))
    a.ventanas[0].alCancelar?.()
    await r
    expect(a.t).toMatchObject({ enviando: false, error: null })
    expect(a.t.espera?.id).toBe(4)
  })

  it('otro error queda a la vista', async () => {
    const a = await conCandidata([new ErrorApi('transferencia_usada', 'Esa transferencia ya se usó.', 409)], true)
    await a.t.confirmar()
    expect(a.t.error).toBe('Esa transferencia ya se usó.')
  })

  // Con la llamada en curso el cobro no se cierra; con la pregunta o el PIN abiertos, el teclado es de ellos.
  it('es llamada en curso solo mientras espera a la red', async () => {
    const enRed: Record<string, boolean> = {}
    const respuestas: (ResultadoCobroCC | Error)[] = [repetida('pago-1'), new ErrorApi('pin_requerido', 'x', 409), HECHO]
    const t = crearEsperaCC({
      verEsperaCC: async () => CANDIDATA,
      confirmarEsperaCC: async (_id: number, _e: number, _p: number, vistas: readonly string[] = [], pin?: string) => {
        if (pin === undefined) enRed[vistas.length === 0 ? 'primera' : 'otra'] = t.enviandoRed
        const r = respuestas.shift()!
        if (r instanceof Error) throw r
        return r
      },
    } as unknown as ApiEsperaCC, {
      alAprobar: () => {},
      preguntar: async () => {
        enRed.pregunta = t.enviandoRed
        return true
      },
      pedirPin: (p) => {
        queueMicrotask(() => {
          enRed.pin = t.enviandoRed
          void p.enviar('1234')
        })
        return true
      },
    })
    await t.reanudar(7)
    await t.confirmar()
    expect(enRed).toEqual({ primera: true, pregunta: false, otra: true, pin: false })
    expect(t.enviandoRed).toBe(false)
  })

  it('con otra ventanita del PIN abierta no queda trabado', async () => {
    const t = crearEsperaCC({ verEsperaCC: async () => CANDIDATA, confirmarEsperaCC: async () => { throw new ErrorApi('pin_requerido', 'x', 409) } } as unknown as ApiEsperaCC, {
      alAprobar: () => {}, preguntar: async () => true, pedirPin: () => false,
    })
    await t.reanudar(7)
    await t.confirmar()
    expect(t).toMatchObject({ enviando: false, enviandoRed: false })
  })
})
