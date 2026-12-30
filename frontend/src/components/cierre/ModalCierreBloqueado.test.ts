// RF-20, RF-33 (T-AND1-02, ajustes 13 y 17; láminas Z-Cierre-celular-*): el Cierre Z muestra qué celular tiene la
// venta a medio hacer y deja cancelarla con motivo, en un solo paso también si está cobrando.
import { render } from 'svelte/server'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi, type Api } from '../../lib/api'
import { crearCierreCelular, hayCelular, leerTickets } from '../../stores/cierreCelular.svelte'
import ModalCierreBloqueado from './ModalCierreBloqueado.svelte'

const marta = {
  numero_ticket: 12, productos: 3, venta_id: 7, dispositivo_nombre: 'Celular de Marta', es_celular: true, dado_de_baja: false,
  estado: 'EnCurso', total_centavos: 1_567_650,
}
const lucas = { ...marta, numero_ticket: 13, productos: 1, venta_id: 8, dispositivo_nombre: 'Celular de Lucas', estado: 'EsperandoPago', total_centavos: 840_000 }
const fallo = (codigo: string, mensaje: string, detalle: Record<string, unknown> = {}) => new ErrorApi(codigo, mensaje, 409, detalle)
const enCurso = fallo('cobro_en_curso', 'Ese celular está esperando un cobro. Hay que cancelarlo primero.', { medio: 'QR', monto_centavos: 1_567_650 })
const sinMP = fallo('mp_no_contesta', 'Mercado Pago no contesta. No sabemos si pagó.')

/** Cada respuesta es el resultado (o el error) del pedido que le toca, en orden. */
function armar(tickets: unknown[], ...respuestas: unknown[]) {
  const pedir = vi.fn(async () => {
    const r = respuestas.shift()
    if (r instanceof Error) throw r
    return r ?? {}
  })
  const alResolver = vi.fn()
  const control = crearCierreCelular({ api: { pedir } as unknown as Api, tickets: leerTickets(tickets), alResolver })
  const html = (): string => render(ModalCierreBloqueado, { props: { control, onCerrar: () => {} } }).body.replace(/<!--[^>]*-->/g, '')
  const texto = (): string => html().replace(/<\/?b(\s[^>]*)?>/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ')
  /** Si el botón con ese rótulo está apagado. */
  const apagado = (rotulo: string): boolean => {
    const b = [...html().matchAll(/<button([^>]*)>([\s\S]*?)<\/button>/g)].find((m) => m[2].replace(/<[^>]+>/g, '').trim() === rotulo)
    if (!b) throw new Error(`no está el botón ${rotulo}`)
    return /\sdisabled(=|\s|$)/.test(b[1])
  }
  return { control, pedir, alResolver, texto, apagado }
}

const RUTA = '/api/caja/tickets-celular/7/cancelar'

describe('lista de celulares', () => {
  it('dice qué celular, el total y los productos, y deja cancelar la venta', () => {
    const { texto } = armar([marta])
    expect(texto()).toContain('Todavía no se puede cerrar')
    expect(texto()).toContain('«Celular de Marta» tiene una venta a medio hacer por $15.676,50.')
    expect(texto()).toContain('3 productos.')
    expect(texto()).toContain('Cancelar la venta')
  })

  it('con quién y desde qué hora, si llegan', () => {
    const { texto } = armar([{ ...marta, usuario_nombre: 'Marta', desde: '2026-12-29T22:52:00Z' }])
    expect(texto()).toContain('3 productos · Marta · desde las 19:52.')
  })

  it('dos celulares: un aviso por cada uno, primero el que no está cobrando', () => {
    const t = armar([lucas, marta]).texto()
    expect(t).toContain('«Celular de Lucas» está cobrando $8.400,00.')
    expect(t).toContain('Esperá a que termine. Si el celular no está, cancelá el cobro.')
    expect(t).toContain('Cancelar el cobro')
    expect(t.indexOf('Celular de Marta')).toBeLessThan(t.indexOf('Celular de Lucas'))
  })

  it('con el medio del cobro, lo dice', () => {
    expect(armar([{ ...lucas, medio: 'TRANSFERENCIA' }]).texto()).toContain('está cobrando $8.400,00 con transferencia.')
  })

  it('el ticket de la PC sigue con su aviso', () => {
    const t = armar([marta, { ...marta, venta_id: 9, es_celular: false, productos: 2 }]).texto()
    expect(t).toContain('Hay un ticket abierto con 2 productos.')
    expect(t).toContain('Ir al ticket')
  })

  it('sin ningún celular no es el caso de los celulares', () => {
    expect(hayCelular(leerTickets([{ ...marta, es_celular: false }]))).toBe(false)
    expect(hayCelular(leerTickets(undefined))).toBe(false)
    expect(hayCelular(leerTickets([marta]))).toBe(true)
  })
})

describe('motivo obligatorio', () => {
  it('sin motivo el botón está apagado y confirmar no pide nada', async () => {
    const { control, pedir, texto, apagado } = armar([marta])
    control.abrir(7)
    expect(texto()).toContain('Cancelar la venta del celular')
    expect(texto()).toContain('Se borran los 3 productos ($15.676,50) de «Celular de Marta». No se puede deshacer.')
    expect(texto()).toContain('¿Por qué?')
    expect(apagado('Cancelar la venta')).toBe(true)
    await control.confirmar()
    expect(pedir).not.toHaveBeenCalled()
    expect(texto()).toContain('Elegí por qué se cancela.')
  })

  it('con «Otro» hay que escribirlo', async () => {
    const { control, pedir, texto } = armar([marta])
    control.abrir(7)
    control.elegirMotivo('otro')
    await control.confirmar()
    expect(pedir).not.toHaveBeenCalled()
    expect(texto()).toContain('Escribí el motivo.')
    control.escribirOtro('  Se fue  ')
    await control.confirmar()
    expect(pedir).toHaveBeenCalledWith('POST', RUTA, { motivo: 'Se fue' })
  })

  it('cancelada la venta, se vuelve al cierre', async () => {
    const { control, pedir, alResolver, apagado } = armar([marta])
    control.abrir(7)
    control.elegirMotivo('no_lo_lleva')
    expect(apagado('Cancelar la venta')).toBe(false)
    await control.confirmar()
    expect(pedir).toHaveBeenCalledWith('POST', RUTA, { motivo: 'El cliente no lo lleva' })
    expect(alResolver).toHaveBeenCalledOnce()
  })

  it('al volver a la lista no queda nada elegido', () => {
    const { control, apagado } = armar([marta])
    control.abrir(7)
    control.elegirMotivo('error_carga')
    expect(control.volver()).toBe(true)
    expect(control.vista).toBe('lista')
    expect(control.volver()).toBe(false)
    control.abrir(7)
    expect(apagado('Cancelar la venta')).toBe(true)
  })
})

describe('cobro y venta en un solo paso', () => {
  const cobrando = { ...marta, estado: 'EsperandoPago' }

  it('una ventana pide el motivo y cancela los dos', async () => {
    const { control, pedir, alResolver, texto, apagado } = armar([{ ...cobrando, medio: 'QR' }])
    control.abrir(7)
    expect(texto()).toContain('Cancelar el cobro del celular')
    expect(texto()).toContain('Se cancelan el cobro con QR y la venta de «Celular de Marta»: se borran los 3 productos ($15.676,50).')
    expect(texto()).toContain('Antes se le pregunta a Mercado Pago si el pago entró.')
    expect(apagado('Cancelar el cobro y la venta')).toBe(true)
    control.elegirMotivo('error_carga')
    await control.confirmar()
    expect(pedir).toHaveBeenCalledExactlyOnceWith('POST', RUTA, { motivo: 'Error de carga', cancelar_cobro: true })
    expect(alResolver).toHaveBeenCalledOnce()
  })

  it('mientras pregunta, el botón lo dice y no se puede tocar dos veces', async () => {
    let soltar = (): void => {}
    const pedir = vi.fn(() => new Promise<void>((r) => (soltar = r)))
    const control = crearCierreCelular({ api: { pedir } as unknown as Api, tickets: leerTickets([cobrando]), alResolver: () => {} })
    control.abrir(7)
    control.elegirMotivo('error_carga')
    const uno = control.confirmar()
    void control.confirmar()
    const html = render(ModalCierreBloqueado, { props: { control, onCerrar: () => {} } }).body
    expect(html).toContain('Consultando a Mercado Pago…')
    expect(control.volver()).toBe(true)
    expect(control.vista).toBe('cancelar_cobro')
    expect(pedir).toHaveBeenCalledOnce()
    soltar()
    await uno
  })

  it('el cobro que empezó mientras tanto pasa a la ventana del cobro, con su medio', async () => {
    const { control, pedir, texto } = armar([marta], enCurso)
    control.abrir(7)
    control.elegirMotivo('error_carga')
    await control.confirmar()
    expect(control.vista).toBe('cancelar_cobro')
    expect(texto()).toContain('el cobro con QR')
    await control.confirmar()
    expect(pedir).toHaveBeenLastCalledWith('POST', RUTA, { motivo: 'Error de carga', cancelar_cobro: true })
  })
})

describe('Mercado Pago no contesta', () => {
  async function sinRespuesta(error: ErrorApi, ...despues: unknown[]) {
    const a = armar([{ ...marta, estado: 'EsperandoPago' }], error, ...despues)
    a.control.abrir(7)
    a.control.elegirMotivo('no_lo_lleva')
    await a.control.confirmar()
    return a
  }

  it('dice que no sabemos si pagó, con el motivo ya elegido', async () => {
    const { texto, apagado, alResolver } = await sinRespuesta(sinMP)
    expect(texto()).toContain('Mercado Pago no contesta. No sabemos si pagó.')
    expect(texto()).toContain('Si cancelás igual, se cancelan el cobro y la venta. Si el pago entra después, la caja te avisa.')
    expect(apagado('Cancelar igual')).toBe(false)
    expect(apagado('Probar de nuevo')).toBe(false)
    expect(alResolver).not.toHaveBeenCalled()
  })

  it('a «Cancelar igual» se llega con el teclado', async () => {
    const { control } = await sinRespuesta(sinMP)
    const html = render(ModalCierreBloqueado, { props: { control, onCerrar: () => {} } }).body
    const boton = [...html.matchAll(/<button([^>]*)>([\s\S]*?)<\/button>/g)].find((m) => m[2].includes('Cancelar igual'))!
    expect(boton[1]).not.toContain('tabindex="-1"')
  })

  it('«Probar de nuevo» repite sin forzar', async () => {
    const { control, pedir } = await sinRespuesta(sinMP, sinMP)
    await control.confirmar()
    expect(pedir).toHaveBeenLastCalledWith('POST', RUTA, { motivo: 'El cliente no lo lleva', cancelar_cobro: true })
    expect(control.vista).toBe('sin_respuesta')
  })

  it('«Cancelar igual» fuerza y vuelve al cierre', async () => {
    const { control, pedir, alResolver } = await sinRespuesta(sinMP)
    await control.cancelarIgual()
    expect(pedir).toHaveBeenLastCalledWith('POST', RUTA, { motivo: 'El cliente no lo lleva', cancelar_cobro: true, cancelar_igual: true })
    expect(alResolver).toHaveBeenCalledOnce()
  })

  it('un pago que no coincide va a la misma ventana con el mensaje del servidor', async () => {
    const mensaje = 'Mercado Pago informa un pago de $100 que no coincide con el cobro.'
    const { control, texto, apagado } = await sinRespuesta(fallo('pago_no_coincide', mensaje))
    expect(control.vista).toBe('sin_respuesta')
    expect(texto()).toContain(mensaje)
    expect(texto()).not.toContain('Mercado Pago no contesta')
    expect(texto()).toContain('Si cancelás igual, se cancelan el cobro y la venta. La caja te avisa qué revisar.')
    expect(texto()).not.toContain('Si el pago entra después')
    expect(apagado('Cancelar igual')).toBe(false)
  })
})

describe('el pago ya había llegado', () => {
  const llego = fallo('venta_ya_cobrada', 'El pago llegó: la venta quedó cobrada.')

  it('lo dice y «Seguir con el cierre» lo saca', async () => {
    const { control, alResolver, texto } = armar([{ ...marta, medio: 'QR', estado: 'EsperandoPago' }], llego)
    control.abrir(7)
    control.elegirMotivo('error_carga')
    await control.confirmar()
    expect(texto()).toContain('El pago llegó: la venta quedó cobrada.')
    expect(texto()).toContain('«Celular de Marta» · $15.676,50 con QR.')
    expect(texto()).toContain('Seguir con el cierre')
    expect(alResolver).not.toHaveBeenCalled()
    await control.confirmar()
    expect(alResolver).toHaveBeenCalledOnce()
  })

  it('con otro celular pendiente, sigue en la lista', async () => {
    const { control, alResolver, texto } = armar([marta, lucas], llego)
    control.abrir(7)
    control.elegirMotivo('error_carga')
    await control.confirmar()
    control.seguir()
    expect(control.vista).toBe('lista')
    expect(texto()).toContain('Celular de Lucas')
    expect(texto()).not.toContain('Celular de Marta')
    expect(alResolver).not.toHaveBeenCalled()
  })
})

describe('otros errores', () => {
  it('si la venta ya no está en el celular, el aviso se va', async () => {
    const { control, alResolver } = armar([marta], fallo('venta_no_encontrada', 'Esa venta ya no está abierta en un celular.'))
    control.abrir(7)
    control.elegirMotivo('error_carga')
    await control.confirmar()
    expect(alResolver).toHaveBeenCalledOnce()
  })

  it.each([
    fallo('cobro_parcial', 'Ya se cobró una parte de esta venta.'),
    fallo('pago_sin_cerrar', 'El cliente ya pagó $100 por Mercado Pago.'),
    new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0),
  ])('$codigo: se dice en la ventana y no se da por resuelto', async (e) => {
    const { control, alResolver, texto } = armar([marta], e)
    control.abrir(7)
    control.elegirMotivo('error_carga')
    await control.confirmar()
    expect(texto()).toContain(e.message)
    expect(control.vista).toBe('cancelar_venta')
    expect(alResolver).not.toHaveBeenCalled()
  })
})

describe('el aviso se actualiza solo', () => {
  const RUTA_LISTA = '/api/caja/tickets-celular'

  /** La lista contesta lo que haya en `lista.r` (un Error falla); cancelar queda en lo que haya en `cancelar.r`. */
  function vigilado(tickets: unknown[] = [marta]) {
    vi.useFakeTimers()
    const lista = { r: { tickets } as unknown }
    const cancelar = { r: Promise.resolve({}) as Promise<unknown> }
    const pedir = vi.fn(async (metodo: string) => {
      if (metodo === 'POST') return cancelar.r
      if (lista.r instanceof Error) throw lista.r
      return lista.r
    })
    const alResolver = vi.fn()
    const control = crearCierreCelular({ api: { pedir } as unknown as Api, tickets: leerTickets(tickets), alResolver })
    const cortar = control.vigilar()
    const consultas = () => pedir.mock.calls.filter((c) => c[0] === 'GET').length
    const pasar = (ms = 3000) => vi.advanceTimersByTimeAsync(ms)
    return { control, lista, cancelar, pedir, alResolver, cortar, consultas, pasar }
  }

  afterEach(() => void vi.useRealTimers())

  it('consulta cada 3 s y muestra lo nuevo; al cerrar la ventana se corta', async () => {
    const a = vigilado()
    await a.pasar(2999)
    expect(a.consultas()).toBe(0)
    a.lista.r = { tickets: [{ ...marta, productos: 5 }, lucas] }
    await a.pasar(1)
    expect(a.pedir).toHaveBeenLastCalledWith('GET', RUTA_LISTA)
    expect(a.control.tickets.map((t) => t.productos)).toEqual([5, 1])
    a.cortar()
    await a.pasar(10_000)
    expect(a.consultas()).toBe(1)
  })

  it('sin cambios no rearma la lista (no se pierde el foco)', async () => {
    const a = vigilado()
    const antes = a.control.tickets[0]
    await a.pasar(9000)
    expect(a.consultas()).toBe(3)
    expect(a.control.tickets[0]).toBe(antes)
  })

  it('no pisa un pedido que no contestó', async () => {
    const a = vigilado()
    a.pedir.mockImplementation(() => new Promise(() => {}))
    await a.pasar(12_000)
    expect(a.consultas()).toBe(1)
  })

  it('un error de red o una respuesta rara dejan lo que había, y sigue consultando', async () => {
    const a = vigilado()
    a.lista.r = new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0)
    await a.pasar()
    a.lista.r = {}
    await a.pasar()
    expect(a.consultas()).toBe(2)
    expect(a.control.tickets).toHaveLength(1)
    expect(a.alResolver).not.toHaveBeenCalled()
  })

  it('con la lista vacía vuelve al resumen, una sola vez', async () => {
    const a = vigilado()
    a.control.abrir(7)
    a.lista.r = { tickets: [] }
    await a.pasar(9000)
    expect(a.alResolver).toHaveBeenCalledOnce()
    expect(a.consultas()).toBe(1)
  })

  it('si la venta de la ventana ya no está, vuelve a la lista', async () => {
    const a = vigilado([marta, lucas])
    a.control.abrir(7)
    a.lista.r = { tickets: [lucas] }
    await a.pasar()
    expect(a.control.vista).toBe('lista')
    expect(a.alResolver).not.toHaveBeenCalled()
  })

  it('mientras cancela no cambia la ventana, tampoco con una respuesta que salió antes', async () => {
    const a = vigilado()
    let contestarLista = (_: unknown): void => {}
    a.pedir.mockImplementationOnce(() => new Promise((r) => (contestarLista = r)))
    let soltar = (): void => {}
    a.cancelar.r = new Promise<void>((r) => (soltar = r))
    await a.pasar()
    a.control.abrir(7)
    a.control.elegirMotivo('error_carga')
    const envio = a.control.confirmar()
    contestarLista({ tickets: [] })
    a.lista.r = { tickets: [] }
    await a.pasar(9000)
    expect(a.control.vista).toBe('cancelar_venta')
    expect(a.alResolver).not.toHaveBeenCalled()
    soltar()
    await envio
    expect(a.alResolver).toHaveBeenCalledOnce()
  })
})
