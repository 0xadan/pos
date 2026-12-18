// RF-90, HU-14: guardado automático del borrador del pedido (sin DOM). Plan T-PC6-02, tanda 1.
//
// Contrato que asumen estas pruebas (frontend/src/lib/guardadoBorrador.ts):
//   crearGuardado<E, R>(put: (estado: E) => Promise<R>, op?: { esperaMs?: number; alEstado?(e: EstadoGuardado): void;
//     alGuardar?(r: R, hayCambiosNuevos: boolean): void; alError?(e: unknown): void }): Guardado<E>
//   Guardado: cambiar(e) · vaciar(): Promise<boolean> · cancelar() · estado · pendiente
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { crearGuardado } from './guardadoBorrador'

beforeEach(() => vi.useFakeTimers())
afterEach(() => vi.useRealTimers())

function diferido<T>() {
  let resolver!: (v: T) => void
  let rechazar!: (e: unknown) => void
  const promesa = new Promise<T>((res, rej) => {
    resolver = res
    rechazar = rej
  })
  return { promesa, resolver, rechazar }
}

describe('espera de 400 ms', () => {
  it('no manda nada antes de los 400 ms y manda uno solo después', async () => {
    const put = vi.fn(async (e: number) => e)
    const g = crearGuardado(put)
    g.cambiar(1)
    await vi.advanceTimersByTimeAsync(399)
    expect(put).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1)
    expect(put).toHaveBeenCalledTimes(1)
    expect(put).toHaveBeenCalledWith(1)
  })

  it('cada cambio reprograma: una ráfaga manda un solo PUT con lo último', async () => {
    const put = vi.fn(async (e: number) => e)
    const g = crearGuardado(put)
    g.cambiar(1)
    await vi.advanceTimersByTimeAsync(300)
    g.cambiar(2)
    await vi.advanceTimersByTimeAsync(300)
    g.cambiar(3)
    await vi.advanceTimersByTimeAsync(399)
    expect(put).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1)
    expect(put.mock.calls).toEqual([[3]])
  })

  it('esperaMs se puede cambiar', async () => {
    const put = vi.fn(async (e: number) => e)
    const g = crearGuardado(put, { esperaMs: 50 })
    g.cambiar(1)
    await vi.advanceTimersByTimeAsync(50)
    expect(put).toHaveBeenCalledTimes(1)
  })
})

describe('estado', () => {
  it('guardado → guardando (pendiente y en vuelo) → guardado, y avisa cada cambio una vez', async () => {
    const d = diferido<number>()
    const put = vi.fn(() => d.promesa)
    const estados: string[] = []
    const g = crearGuardado(put, { alEstado: (e) => estados.push(e) })
    expect(g.estado).toBe('guardado')
    g.cambiar(1)
    expect(g.estado).toBe('guardando')
    await vi.advanceTimersByTimeAsync(400)
    expect(g.estado).toBe('guardando')
    d.resolver(1)
    await vi.advanceTimersByTimeAsync(0)
    expect(g.estado).toBe('guardado')
    expect(estados).toEqual(['guardando', 'guardado'])
  })
})

describe('un solo PUT en vuelo, gana lo último', () => {
  it('lo que cambia mientras hay un PUT en vuelo se junta y sale después con la foto más nueva', async () => {
    const d1 = diferido<number>()
    const put = vi.fn<(e: number) => Promise<number>>().mockImplementationOnce(() => d1.promesa).mockImplementation(async (e) => e)
    const g = crearGuardado(put)
    g.cambiar(1)
    await vi.advanceTimersByTimeAsync(400)
    expect(put).toHaveBeenCalledTimes(1)
    g.cambiar(2)
    await vi.advanceTimersByTimeAsync(400)
    g.cambiar(3)
    await vi.advanceTimersByTimeAsync(400)
    expect(put).toHaveBeenCalledTimes(1)
    d1.resolver(1)
    await vi.advanceTimersByTimeAsync(0)
    expect(put.mock.calls).toEqual([[1], [3]])
    expect(g.estado).toBe('guardado')
  })

  it('nunca hay dos PUT a la vez', async () => {
    let enVuelo = 0
    let maximo = 0
    const put = vi.fn(async (e: number) => {
      enVuelo++
      maximo = Math.max(maximo, enVuelo)
      await new Promise((r) => setTimeout(r, 1000))
      enVuelo--
      return e
    })
    const g = crearGuardado(put)
    for (let i = 0; i < 10; i++) {
      g.cambiar(i)
      await vi.advanceTimersByTimeAsync(500)
    }
    const v = g.vaciar()
    await vi.advanceTimersByTimeAsync(10_000)
    await expect(v).resolves.toBe(true)
    expect(maximo).toBe(1)
  })
})

describe('respuesta del PUT (no pisa lo editado)', () => {
  it('avisa si hay cambios más nuevos que lo que se mandó', async () => {
    const d1 = diferido<string>()
    const put = vi.fn<(e: number) => Promise<string>>().mockImplementationOnce(() => d1.promesa).mockImplementation(async (e) => `r${e}`)
    const alGuardar = vi.fn()
    const g = crearGuardado(put, { alGuardar })
    g.cambiar(1)
    await vi.advanceTimersByTimeAsync(400)
    g.cambiar(2)
    d1.resolver('r1')
    await vi.advanceTimersByTimeAsync(0)
    expect(alGuardar).toHaveBeenNthCalledWith(1, 'r1', true)
    await vi.advanceTimersByTimeAsync(400)
    expect(alGuardar).toHaveBeenNthCalledWith(2, 'r2', false)
  })

  it('la respuesta de algo cancelado no se entrega', async () => {
    const d1 = diferido<string>()
    const alGuardar = vi.fn()
    const g = crearGuardado(() => d1.promesa, { alGuardar })
    g.cambiar(1)
    await vi.advanceTimersByTimeAsync(400)
    g.cancelar()
    d1.resolver('tarde')
    await vi.advanceTimersByTimeAsync(0)
    expect(alGuardar).not.toHaveBeenCalled()
    expect(g.estado).toBe('guardado')
  })
})

describe('vaciar', () => {
  it('manda lo pendiente ya, sin esperar los 400 ms, y devuelve true', async () => {
    const put = vi.fn(async (e: number) => e)
    const g = crearGuardado(put)
    g.cambiar(5)
    await expect(g.vaciar()).resolves.toBe(true)
    expect(put).toHaveBeenCalledWith(5)
    await vi.advanceTimersByTimeAsync(1000)
    expect(put).toHaveBeenCalledTimes(1)
  })

  it('sin nada pendiente no manda y devuelve true', async () => {
    const put = vi.fn(async (e: number) => e)
    const g = crearGuardado(put)
    await expect(g.vaciar()).resolves.toBe(true)
    expect(put).not.toHaveBeenCalled()
  })

  it('espera el PUT en vuelo y después manda lo nuevo', async () => {
    const d1 = diferido<number>()
    const put = vi.fn<(e: number) => Promise<number>>().mockImplementationOnce(() => d1.promesa).mockImplementation(async (e) => e)
    const g = crearGuardado(put)
    g.cambiar(1)
    await vi.advanceTimersByTimeAsync(400)
    g.cambiar(2)
    let listo = false
    const v = g.vaciar().then((r) => {
      listo = true
      return r
    })
    await vi.advanceTimersByTimeAsync(0)
    expect(listo).toBe(false)
    expect(put).toHaveBeenCalledTimes(1)
    d1.resolver(1)
    await expect(v).resolves.toBe(true)
    expect(put.mock.calls).toEqual([[1], [2]])
  })

  it('devuelve false si el PUT falla (el modal de envío no abre)', async () => {
    const put = vi.fn(async () => {
      throw new Error('red')
    })
    const g = crearGuardado(put)
    g.cambiar(1)
    await expect(g.vaciar()).resolves.toBe(false)
    expect(g.estado).toBe('error')
  })
})

describe('cancelar', () => {
  it('descarta lo pendiente y apaga el timer', async () => {
    const put = vi.fn(async (e: number) => e)
    const g = crearGuardado(put)
    g.cambiar(1)
    g.cancelar()
    await vi.advanceTimersByTimeAsync(1000)
    expect(put).not.toHaveBeenCalled()
    expect(g.estado).toBe('guardado')
    await expect(g.vaciar()).resolves.toBe(true)
    expect(put).not.toHaveBeenCalled()
  })
})

describe('error y reintento', () => {
  it('un fallo deja estado «error», avisa y guarda lo pendiente para reintentar', async () => {
    const falla = new Error('red')
    const put = vi.fn<(e: number) => Promise<number>>().mockRejectedValueOnce(falla).mockImplementation(async (e) => e)
    const alError = vi.fn()
    const g = crearGuardado(put, { alError })
    g.cambiar(1)
    await vi.advanceTimersByTimeAsync(400)
    expect(g.estado).toBe('error')
    expect(alError).toHaveBeenCalledWith(falla)
    // No reintenta solo en bucle.
    await vi.advanceTimersByTimeAsync(5000)
    expect(put).toHaveBeenCalledTimes(1)
    // El siguiente cambio reintenta con la foto nueva.
    g.cambiar(2)
    expect(g.estado).toBe('guardando')
    await vi.advanceTimersByTimeAsync(400)
    expect(put.mock.calls).toEqual([[1], [2]])
    expect(g.estado).toBe('guardado')
  })

  it('vaciar() reintenta lo que falló sin cambios nuevos', async () => {
    const put = vi.fn<(e: number) => Promise<number>>().mockRejectedValueOnce(new Error('x')).mockImplementation(async (e) => e)
    const g = crearGuardado(put)
    g.cambiar(7)
    await vi.advanceTimersByTimeAsync(400)
    expect(g.estado).toBe('error')
    await expect(g.vaciar()).resolves.toBe(true)
    expect(put.mock.calls).toEqual([[7], [7]])
    expect(g.estado).toBe('guardado')
  })

  it('si falló y mientras tanto hubo un cambio más nuevo, gana el nuevo', async () => {
    const d1 = diferido<number>()
    const put = vi.fn<(e: number) => Promise<number>>().mockImplementationOnce(() => d1.promesa).mockImplementation(async (e) => e)
    const g = crearGuardado(put)
    g.cambiar(1)
    await vi.advanceTimersByTimeAsync(400)
    g.cambiar(2)
    d1.rechazar(new Error('x'))
    await vi.advanceTimersByTimeAsync(0)
    await vi.advanceTimersByTimeAsync(400)
    expect(put.mock.calls).toEqual([[1], [2]])
    expect(g.estado).toBe('guardado')
  })
})
