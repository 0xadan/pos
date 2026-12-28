// RF-20, HU-18, CP-96 (propuesta 0135, T-NUE-130): cuándo se pregunta, la X que vuelve en una hora y que
// nada se pide ni se muestra si no está el Dueño verificado.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { HORA_MS, crearEstadoAvisoRetiro } from './avisoRetiro.svelte'

const asentar = () => vi.advanceTimersByTimeAsync(0)
const DUENO = { turnoId: 5, dueno: true, ocupada: false }

function armar(respuestas: Array<boolean | Error>) {
  const pedir = vi.fn(async () => {
    const r = respuestas.length > 1 ? respuestas.shift()! : respuestas[0]
    if (r instanceof Error) throw r
    return r
  })
  return { s: crearEstadoAvisoRetiro(pedir), pedir }
}

beforeEach(() => void vi.useFakeTimers())
afterEach(() => void vi.useRealTimers())

describe('avisoRetiro (RF-20)', () => {
  it('con el Dueño verificado y la caja abierta pregunta y avisa', async () => {
    const { s, pedir } = armar([true])
    s.actualizar(DUENO)
    await asentar()
    expect(pedir).toHaveBeenCalledTimes(1)
    expect(s.visible).toBe(true)
  })

  it.each([
    ['un cajero o el Dueño sin PIN', { ...DUENO, dueno: false }],
    ['la caja cerrada', { ...DUENO, turnoId: null }],
    ['una ventana abierta (el cobro)', { ...DUENO, ocupada: true }],
  ])('con %s ni se pregunta', async (_, c) => {
    const { s, pedir } = armar([true])
    s.actualizar(c)
    await asentar()
    expect(pedir).not.toHaveBeenCalled()
    expect(s.visible).toBe(false)
  })

  it('se pregunta de nuevo al cerrarse la ventana y se va si el retiro alcanzó', async () => {
    const { s, pedir } = armar([true, false])
    s.actualizar(DUENO)
    await asentar()
    s.actualizar({ ...DUENO, ocupada: true })
    s.actualizar(DUENO)
    await asentar()
    expect(pedir).toHaveBeenCalledTimes(2)
    expect(s.visible).toBe(false)
  })

  it('al salir el Dueño se va enseguida, y una respuesta que llega tarde no lo trae', async () => {
    const { s } = armar([true])
    s.actualizar(DUENO)
    s.actualizar({ ...DUENO, dueno: false })
    await asentar()
    expect(s.visible).toBe(false)
  })

  it('si la consulta falla no se muestra nada', async () => {
    const { s } = armar([true, new Error('x')])
    s.actualizar(DUENO)
    await asentar()
    s.actualizar(DUENO)
    await asentar()
    expect(s.visible).toBe(false)
  })

  it('con la X no vuelve por otra venta; en una hora sí, si sigue igual', async () => {
    const { s, pedir } = armar([true])
    s.actualizar(DUENO)
    await asentar()
    s.cerrar()
    s.actualizar(DUENO)
    await vi.advanceTimersByTimeAsync(HORA_MS - 1)
    expect(s.visible).toBe(false)
    const antes = pedir.mock.calls.length
    await vi.advanceTimersByTimeAsync(1)
    expect(pedir).toHaveBeenCalledTimes(antes + 1)
    expect(s.visible).toBe(true)
  })

  it('a la hora, si ya no hay de más, no vuelve', async () => {
    const { s } = armar([true, false])
    s.actualizar(DUENO)
    await asentar()
    s.cerrar()
    await vi.advanceTimersByTimeAsync(HORA_MS)
    expect(s.visible).toBe(false)
  })

  it('la X vale para esa vez: si bajó y se volvió a llenar, avisa sin esperar la hora', async () => {
    const { s } = armar([true, false, true])
    s.actualizar(DUENO)
    await asentar()
    s.cerrar()
    s.actualizar(DUENO)
    await asentar()
    s.actualizar(DUENO)
    await asentar()
    expect(s.visible).toBe(true)
  })

  it('la X no pasa al turno siguiente, y fuera de la caja la hora vence sin preguntar', async () => {
    const { s, pedir } = armar([true])
    s.actualizar(DUENO)
    await asentar()
    s.cerrar()
    s.actualizar({ turnoId: null, dueno: false, ocupada: false })
    const antes = pedir.mock.calls.length
    await vi.advanceTimersByTimeAsync(HORA_MS)
    expect(pedir).toHaveBeenCalledTimes(antes)
    s.actualizar(DUENO)
    await asentar()
    s.cerrar()
    s.actualizar({ ...DUENO, turnoId: 6 })
    await asentar()
    expect(s.visible).toBe(true)
  })
})
