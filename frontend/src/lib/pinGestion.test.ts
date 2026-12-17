// RN-21, RN-15. T-DIS-06 tanda 0 (relevamiento b.12): el PIN de las pantallas de gestión usa la misma
// ventanita que la caja (VentanaPin + TecladoNumerico). El adaptador manda el PIN en el MISMO pedido de antes
// (`accion`): la validación y la auditoría siguen en el backend. Un error de PIN deja la ventanita abierta con
// el mensaje del backend; cualquier otro error se le devuelve a la pantalla que lo pidió.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from './api'
import { arrancarDirectoGestion, ejecutarConPin, MOTIVO_PIN_POR_DEFECTO } from './pinGestion'

describe('ejecutarConPin', () => {
  it('manda el PIN tal cual en el pedido de la pantalla', async () => {
    const accion = vi.fn().mockResolvedValue({ ok: true })
    expect(await ejecutarConPin(accion, '7391')).toEqual({ tipo: 'hecho' })
    expect(accion).toHaveBeenCalledWith('7391')
  })

  it.each(['pin_incorrecto', 'pin_formato', 'pin_requerido'])('%s: queda abierta con el mensaje', async (codigo) => {
    const accion = vi.fn().mockRejectedValue(new ErrorApi(codigo, 'El PIN no es correcto.', 403))
    expect(await ejecutarConPin(accion, '0000')).toEqual({ tipo: 'errorPin', mensaje: 'El PIN no es correcto.' })
  })

  // Revisión F4 (seguridad): con el PIN bloqueado la ventanita queda abierta pero no deja reintentar.
  it('pin_bloqueado: queda abierta con el mensaje y marcada como bloqueada', async () => {
    const accion = vi.fn().mockRejectedValue(new ErrorApi('pin_bloqueado', 'PIN bloqueado por 5 minutos.', 429))
    expect(await ejecutarConPin(accion, '0000')).toEqual({ tipo: 'errorPin', mensaje: 'PIN bloqueado por 5 minutos.', bloqueado: true })
  })

  it('otro error vuelve a la pantalla (por ejemplo, configuración cambiada)', async () => {
    const e = new ErrorApi('configuracion_cambiada', 'Alguien cambió la configuración.', 409)
    const accion = vi.fn().mockRejectedValue(e)
    expect(await ejecutarConPin(accion, '7391')).toEqual({ tipo: 'error', error: e })
    const raro = new Error('x')
    expect(await ejecutarConPin(vi.fn().mockRejectedValue(raro), '7391')).toEqual({ tipo: 'error', error: raro })
  })

  it('motivo por defecto: «Para guardar» / «los cambios»', () => {
    expect(MOTIVO_PIN_POR_DEFECTO).toEqual({ para: 'Para guardar', que: 'los cambios' })
  })
})

// T-PC4-02 (plan §2, RN-21): con el Dueño verificado la ventanita de gestión no se pinta. Se manda `pin: ""` y solo
// aparece si el backend contesta `pin_requerido` (después de refrescar el operador).
//   export async function arrancarDirectoGestion(accion, alPinRequerido): Promise<
//     { tipo: 'terminado' } | { tipo: 'ventana' } | { tipo: 'error'; error: unknown }>
describe('arrancarDirectoGestion', () => {
  it('éxito con pin vacío: terminado, sin ventana ni refresco', async () => {
    const accion = vi.fn().mockResolvedValue(undefined)
    const refrescar = vi.fn()
    expect(await arrancarDirectoGestion(accion, refrescar)).toEqual({ tipo: 'terminado' })
    expect(accion).toHaveBeenCalledWith('')
    expect(refrescar).not.toHaveBeenCalled()
  })

  it('pin_requerido: refresca el operador una vez y pasa a la ventana', async () => {
    const accion = vi.fn().mockRejectedValue(new ErrorApi('pin_requerido', 'Ingresá el PIN del Dueño.', 409))
    const refrescar = vi.fn().mockResolvedValue(undefined)
    expect(await arrancarDirectoGestion(accion, refrescar)).toEqual({ tipo: 'ventana' })
    expect(refrescar).toHaveBeenCalledTimes(1)
  })

  // Revisión F4 ronda 1: cualquier error de PIN refresca el operador; si no es pin_requerido, la ventana abre con el mensaje.
  it('pin_bloqueado: refresca y la ventana abre con ese mensaje; otro error vuelve a la pantalla', async () => {
    const refrescar = vi.fn().mockResolvedValue(undefined)
    const alError = vi.fn()
    const bloqueado = vi.fn().mockRejectedValue(new ErrorApi('pin_bloqueado', 'Demasiados intentos.', 429))
    expect(await arrancarDirectoGestion(bloqueado, refrescar, alError)).toEqual({ tipo: 'ventana' })
    expect(refrescar).toHaveBeenCalledTimes(1)
    expect(alError).toHaveBeenCalledWith({ mensaje: 'Demasiados intentos.', bloqueado: true, hasta: null })
    const e = new ErrorApi('configuracion_cambiada', 'Alguien cambió la configuración.', 409)
    expect(await arrancarDirectoGestion(vi.fn().mockRejectedValue(e), refrescar)).toEqual({ tipo: 'error', error: e })
  })
})
