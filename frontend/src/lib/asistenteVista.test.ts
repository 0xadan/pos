// T-PC5-10 tanda 3 (RF-82, RN-24, HU-23, CP-55): la máquina de estados del Asistente con cliente y reloj falsos.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from './api'
import { MOTIVOS_NO_DISPONIBLE } from './asistente'
import type { ClienteAsistente, EstadoAsistente, RespuestaMensaje } from './asistenteApi'
import { crearClienteAsistente } from './asistenteApi'
import { crearAsistente, MAX_FALLOS_SONDEO, MENSAJE_NO_SE_PUDO_CANCELAR, MENSAJE_SE_CORTO, PERIODO_SONDEO_MS, type EstadoVista } from './asistenteVista'
import datos from './fixtures/asistente.json'
import type { Api } from './api'

const estadoOk = (o: Partial<EstadoAsistente> = {}): EstadoAsistente => ({ disponible: true, motivo: null, modelo: 'm', cupoDiario: 30, usadosHoy: 4, maxPasos: 6, plazoSegundos: 90, ocupado: false, ...o })
const mapear = async <T>(x: unknown, f: (c: ReturnType<typeof crearClienteAsistente>) => Promise<T>): Promise<T> =>
  f(crearClienteAsistente({ pedir: vi.fn().mockResolvedValue(x) } as unknown as Api))
const respuesta = (x: unknown = datos.masVendidos) => mapear<RespuestaMensaje>(x, (c) => c.enviar(null, 'x'))
const pagina = (x: unknown = datos.conversaciones) => mapear(x, (c) => c.conversaciones())
const conv = (x: unknown = datos.conversacion) => mapear(x, (c) => c.conversacion(7))
const err = (codigo: string, msg = 'mensaje', estado = 409) => new ErrorApi(codigo, msg, estado)

function armar(c: Partial<Record<keyof ClienteAsistente, unknown>> = {}) {
  const cliente = {
    estado: vi.fn().mockResolvedValue(estadoOk()),
    enviar: vi.fn(),
    cancelar: vi.fn().mockResolvedValue(undefined),
    conversaciones: vi.fn(async () => pagina()),
    conversacion: vi.fn(async () => conv()),
    ...c,
  } as unknown as ClienteAsistente & { [K in keyof ClienteAsistente]: ReturnType<typeof vi.fn> }
  let ultimo!: EstadoVista
  const historia: EstadoVista[] = []
  // Reloj falso: cada espera queda pendiente hasta que la pruebas la libere (o se corte).
  const esperas: Array<() => void> = []
  const esperar = vi.fn((_ms: number, signal: AbortSignal) => new Promise<void>((r) => {
    esperas.push(r)
    signal.addEventListener('abort', () => r(), { once: true })
  }))
  const a = crearAsistente({ cliente, alCambiar: (e) => { ultimo = e; historia.push(e) }, esperar })
  return { a, cliente, esperar, liberar: () => esperas.splice(0).forEach((r) => r()), estado: () => ultimo, historia }
}
const asentar = () => new Promise((r) => setTimeout(r, 0))

describe('entrada', () => {
  it('pide estado e historial en paralelo y queda en «vacio» con el cupo', async () => {
    const x = armar()
    const p = x.a.iniciar()
    expect(x.estado().fase).toBe('cargando')
    await p
    expect(x.cliente.estado).toHaveBeenCalledTimes(1)
    expect(x.cliente.conversaciones).toHaveBeenCalledTimes(1)
    expect(x.estado().fase).toBe('vacio')
    expect(x.estado().cupo).toEqual({ usados: 4, total: 30 })
    expect(x.estado().historial).toHaveLength(2)
    expect(x.estado().siguienteAntesDeId).toBe(6)
  })

  it('cada motivo de «no se puede usar» con el texto del contrato y el historial visible', async () => {
    for (const motivo of ['desactivado', 'ia_desactivada', 'sin_clave', 'clave_danada'] as const) {
      const x = armar({ estado: vi.fn().mockResolvedValue(estadoOk({ disponible: false, motivo })) })
      await x.a.iniciar()
      expect(x.estado().fase).toBe('nodisponible')
      expect(x.estado().noDisponible).toEqual({ motivo, texto: MOTIVOS_NO_DISPONIBLE[motivo] })
      expect(x.estado().historial).toHaveLength(2)
    }
  })

  it('M4: el historial que no se pudo leer se marca, y «Reintentar» lo trae', async () => {
    const x = armar({ conversaciones: vi.fn().mockRejectedValueOnce(new Error('sin red')).mockRejectedValueOnce(new Error('sin red')).mockResolvedValue(pagina()) })
    await x.a.iniciar()
    expect(x.estado().fase).toBe('vacio')
    expect(x.estado().errorHistorial).toBe(true)
    await x.a.releerHistorial()
    expect(x.estado().errorHistorial).toBe(true)
    await x.a.releerHistorial()
    expect(x.estado().errorHistorial).toBe(false)
    expect(x.estado().historial).toHaveLength(2)
  })

  it('Dueño sin verificar: panel sin historial', async () => {
    const f = vi.fn().mockRejectedValue(err('dueno_sin_verificar', 'Entrá como Dueño con tu PIN para usar el asistente.', 403))
    const x = armar({ estado: f, conversaciones: f })
    await x.a.iniciar()
    expect(x.estado().fase).toBe('nodisponible')
    expect(x.estado().noDisponible?.motivo).toBe('sin_verificar')
    expect(x.estado().historial).toEqual([])
  })

  it('entrar con una consulta andando abre su conversación y muestra la respuesta al terminar', async () => {
    const [pregunta, contestada] = datos.conversacion.mensajes
    const x = armar({
      estado: vi.fn().mockResolvedValueOnce(estadoOk({ ocupado: true, conversacionId: 7 })).mockResolvedValue(estadoOk()),
      // Hasta que contesta está guardada solo la pregunta; el historial no cambia.
      conversacion: vi.fn(async () => conv({ ...datos.conversacion, mensajes: [pregunta, contestada] })).mockResolvedValueOnce(await conv({ ...datos.conversacion, mensajes: [pregunta] })),
    })
    await x.a.iniciar()
    expect(x.estado()).toMatchObject({ fase: 'respondiendo', elegida: 7 })
    expect(x.estado().mensajes).toHaveLength(1)
    x.liberar(); await asentar(); await asentar()
    expect(x.estado().fase).toBe('respuesta')
    expect(x.estado().mensajes).toHaveLength(2)
  })

  it('ocupado al abrir: «respondiendo», sondea cada 2 s y al bajar recarga y elige la nueva', async () => {
    const est = vi.fn()
      .mockResolvedValueOnce(estadoOk({ ocupado: true }))
      .mockResolvedValueOnce(estadoOk({ ocupado: true }))
      .mockResolvedValueOnce(estadoOk({ ocupado: false, usadosHoy: 5 }))
    const hist = vi.fn()
      .mockResolvedValueOnce(await pagina({ conversaciones: [], siguiente_antes_de_id: null }))
      .mockResolvedValue(await pagina())
    const x = armar({ estado: est, conversaciones: hist })
    await x.a.iniciar()
    expect(x.estado().fase).toBe('respondiendo')
    expect(x.esperar.mock.calls[0][0]).toBe(PERIODO_SONDEO_MS)
    x.liberar(); await asentar()
    expect(x.estado().fase).toBe('respondiendo')
    x.liberar(); await asentar(); await asentar()
    expect(x.estado().fase).toBe('respuesta')
    expect(x.cliente.conversacion).toHaveBeenCalledWith(7)
    expect(x.estado().cupo).toEqual({ usados: 5, total: 30 })
  })
})

describe('escribir y enviar', () => {
  it('«escribiendo» con texto, ejemplo llena el campo sin enviar, Enviar vacío no hace nada', async () => {
    const x = armar()
    await x.a.iniciar()
    await x.a.enviar()
    expect(x.cliente.enviar).not.toHaveBeenCalled()
    x.a.usarEjemplo('¿Cuánto vendí ayer?')
    expect(x.estado().fase).toBe('escribiendo')
    expect(x.estado().texto).toBe('¿Cuánto vendí ayer?')
    expect(x.cliente.enviar).not.toHaveBeenCalled()
  })

  it('el campo se corta a 1000 letras', async () => {
    const x = armar()
    await x.a.iniciar()
    x.a.escribir('a'.repeat(1200))
    expect(x.estado().texto).toHaveLength(1000)
  })

  it('RESPONDIDO: agrega pregunta y respuesta con pasos, cupo, limpia el campo, recarga el historial y elige la conversación', async () => {
    const x = armar({ enviar: vi.fn(async () => respuesta()) })
    await x.a.iniciar()
    x.a.escribir('  ¿Qué fue lo más vendido esta semana? ')
    const p = x.a.enviar()
    expect(x.estado().fase).toBe('respondiendo')
    expect(x.estado().pendiente).toBe('¿Qué fue lo más vendido esta semana?')
    await p
    expect(x.cliente.enviar).toHaveBeenCalledWith(null, '¿Qué fue lo más vendido esta semana?')
    const e = x.estado()
    expect(e.fase).toBe('respuesta')
    expect(e.mensajes.map((m) => m.rol)).toEqual(['DUENO', 'ASISTENTE'])
    expect(e.mensajes[1]!.pasos[0]!.herramienta).toBe('productos_mas_vendidos')
    expect(e.cupo).toEqual({ usados: 5, total: 30 })
    expect(e.texto).toBe('')
    expect(e.elegida).toBe(7)
    expect(x.cliente.conversaciones).toHaveBeenCalledTimes(2)
  })

  it('doble envío imposible mientras responde', async () => {
    let cerrar!: (r: RespuestaMensaje) => void
    const x = armar({ enviar: vi.fn(() => new Promise<RespuestaMensaje>((r) => { cerrar = r })) })
    await x.a.iniciar()
    x.a.escribir('hola')
    const p = x.a.enviar()
    await x.a.enviar()
    expect(x.cliente.enviar).toHaveBeenCalledTimes(1)
    cerrar(await respuesta())
    await p
  })

  it('seguir una conversación elegida manda su id', async () => {
    const x = armar({ enviar: vi.fn(async () => respuesta()) })
    await x.a.iniciar()
    await x.a.elegir(7)
    x.a.escribir('otra')
    await x.a.enviar()
    expect(x.cliente.enviar).toHaveBeenCalledWith(7, 'otra')
  })

  it('estados que no son RESPONDIDO: pregunta, aviso con el texto del backend, pasos y la pregunta vuelve al campo', async () => {
    for (const estado of Object.keys(datos.porEstado) as Array<keyof typeof datos.porEstado>) {
      const x = armar({ enviar: vi.fn(async () => respuesta(datos.porEstado[estado])) })
      await x.a.iniciar()
      x.a.escribir('¿Qué fue lo más vendido esta semana?')
      await x.a.enviar()
      const e = x.estado()
      expect(e.fase).toBe('aviso')
      expect(e.aviso?.texto).toBe(datos.porEstado[estado].respuesta.texto)
      expect(e.texto).toBe('¿Qué fue lo más vendido esta semana?')
      expect(e.mensajes.map((m) => m.rol)).toEqual(['DUENO'])
      expect(e.cupo).toEqual({ usados: 5, total: 30 })
    }
  })

  it('un corte por pasos muestra los 6 pasos hechos', async () => {
    const x = armar({ enviar: vi.fn(async () => respuesta(datos.cortadoPasos)) })
    await x.a.iniciar()
    x.a.escribir('hola')
    await x.a.enviar()
    const p = x.estado().mensajes.find((m) => m.rol === 'PASOS')!
    expect(p.pasos).toHaveLength(6)
    expect(x.estado().aviso?.tono).toBe('ambar')
  })

  it('CANCELADO es una nota neutra', async () => {
    const x = armar({ enviar: vi.fn(async () => respuesta(datos.porEstado.CANCELADO)) })
    await x.a.iniciar()
    x.a.escribir('hola')
    await x.a.enviar()
    expect(x.estado().aviso).toEqual({ tono: 'neutro', texto: 'Cancelaste la consulta.' })
  })
})

describe('errores del POST', () => {
  async function fallar(e: unknown) {
    const x = armar({ enviar: vi.fn().mockRejectedValue(e) })
    await x.a.iniciar()
    x.a.escribir('mi pregunta')
    await x.a.enviar()
    return x
  }
  it('datos_invalidos: aviso rojo, borde rojo y la pregunta sigue en el campo', async () => {
    const x = await fallar(err('datos_invalidos', 'Escribí la consulta (hasta 1000 letras).', 400))
    expect(x.estado()).toMatchObject({ fase: 'aviso', bordeRojo: true, texto: 'mi pregunta', pendiente: null })
    expect(x.estado().aviso?.tono).toBe('rojo')
    x.a.escribir('mi pregunta 2')
    expect(x.estado().bordeRojo).toBe(false)
  })
  it('cupo_agotado: aviso ámbar, cupo cerrado y no se puede volver a enviar', async () => {
    const x = await fallar(err('cupo_agotado', 'Llegaste al tope de 30 consultas de hoy. Mañana se renueva.', 429))
    expect(x.estado()).toMatchObject({ cupoCerrado: true, texto: 'mi pregunta' })
    expect(x.estado().aviso?.tono).toBe('ambar')
    await x.a.enviar()
    expect(x.cliente.enviar).toHaveBeenCalledTimes(1)
  })
  it('asistente_ocupado: pasa a «respondiendo» y sondea', async () => {
    const x = await fallar(err('asistente_ocupado'))
    expect(x.estado().fase).toBe('respondiendo')
    expect(x.esperar).toHaveBeenCalled()
  })
  it('los 409 de disponibilidad pasan a «no se puede usar»', async () => {
    for (const [codigo, motivo] of [['asistente_desactivado', 'desactivado'], ['ia_desactivada', 'ia_desactivada'], ['ia_sin_clave', 'sin_clave']] as const) {
      const x = await fallar(err(codigo, 'texto'))
      expect(x.estado().fase).toBe('nodisponible')
      expect(x.estado().noDisponible?.motivo).toBe(motivo)
    }
  })
  it('sin conexión de red: aviso ámbar con el texto del contrato', async () => {
    const x = await fallar(new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0))
    expect(x.estado().aviso).toEqual({ tono: 'ambar', texto: 'No me pude conectar con la IA. Revisá internet; la caja sigue funcionando igual.' })
    expect(x.estado().texto).toBe('mi pregunta')
  })
  it('una respuesta fuera de contrato: «Algo falló»', async () => {
    const x = await fallar(new Error('rota'))
    expect(x.estado().aviso).toEqual({ tono: 'rojo', texto: 'Algo falló. Probá de nuevo.' })
  })
})

describe('cancelar y cerrar', () => {
  it('Cancelar llama a /cancelar; el resultado llega por el POST pendiente (CANCELADO)', async () => {
    let cerrar!: (r: RespuestaMensaje) => void
    const x = armar({ enviar: vi.fn(() => new Promise<RespuestaMensaje>((r) => { cerrar = r })) })
    await x.a.iniciar()
    x.a.escribir('hola')
    const p = x.a.enviar()
    await x.a.cancelar()
    expect(x.cliente.cancelar).toHaveBeenCalledTimes(1)
    expect(x.estado().fase).toBe('respondiendo')
    cerrar(await respuesta(datos.porEstado.CANCELADO))
    await p
    expect(x.estado().aviso?.tono).toBe('neutro')
  })
  it('sin_consulta_en_curso se ignora y se relee el estado', async () => {
    const x = armar({ cancelar: vi.fn().mockRejectedValue(err('sin_consulta_en_curso')), estado: vi.fn().mockResolvedValue(estadoOk({ ocupado: true })) })
    await x.a.iniciar() // ocupado → respondiendo
    await x.a.cancelar()
    expect(x.cliente.estado.mock.calls.length).toBeGreaterThanOrEqual(2)
    expect(x.estado().aviso).toBeNull()
  })
  it('cancelar mientras sube la foto corta el envío y deja la pregunta y la foto', async () => {
    let senal: AbortSignal | undefined
    const x = armar({
      cancelar: vi.fn().mockRejectedValue(err('sin_consulta_en_curso')),
      enviar: vi.fn((_c: unknown, _t: unknown, s: AbortSignal) => {
        senal = s
        return new Promise((_r, no) => s.addEventListener('abort', () => no(err('sin_conexion', 'x', 0))))
      }),
    })
    await x.a.iniciar()
    x.a.adjuntar(new File([new Uint8Array(10)], 'boleta.jpg', { type: 'image/jpeg' }))
    x.a.elegirProveedor(3)
    x.a.escribir('Cargala')
    const p = x.a.enviar()
    await x.a.cancelar()
    await p
    expect(senal?.aborted).toBe(true)
    expect(x.estado()).toMatchObject({ pendiente: null, aviso: null, texto: 'Cargala', adjunto: { proveedorId: 3 } })
    expect(x.estado().fase).not.toBe('respondiendo')
  })
  it('cancelar con la foto ya leída no descarta la respuesta que viene en camino', async () => {
    let cerrar!: (r: RespuestaMensaje) => void
    const x = armar({
      cancelar: vi.fn().mockRejectedValue(err('sin_consulta_en_curso')),
      estado: vi.fn().mockResolvedValueOnce(estadoOk()).mockResolvedValue(estadoOk({ usadosHoy: 5 })),
      enviar: vi.fn(() => new Promise<RespuestaMensaje>((r) => { cerrar = r })),
    })
    await x.a.iniciar()
    x.a.adjuntar(new File([new Uint8Array(10)], 'boleta.jpg', { type: 'image/jpeg' }))
    x.a.elegirProveedor(3)
    x.a.escribir('Cargala')
    const p = x.a.enviar()
    await x.a.cancelar()
    expect(x.estado().fase).toBe('respondiendo')
    cerrar(await respuesta())
    await p
    expect(x.estado().fase).toBe('respuesta')
  })
  it('cancelar fuera de «respondiendo» no hace nada', async () => {
    const x = armar()
    await x.a.iniciar()
    await x.a.cancelar()
    expect(x.cliente.cancelar).not.toHaveBeenCalled()
  })
  it('Cancelar dice «Cancelando…» y un segundo toque no vuelve a pedir', async () => {
    let cerrar!: (r: RespuestaMensaje) => void
    const x = armar({ enviar: vi.fn(() => new Promise<RespuestaMensaje>((r) => { cerrar = r })) })
    await x.a.iniciar()
    x.a.escribir('hola')
    const p = x.a.enviar()
    expect(x.estado().cancelando).toBe(false)
    await x.a.cancelar()
    expect(x.estado().cancelando).toBe(true)
    await x.a.cancelar()
    expect(x.cliente.cancelar).toHaveBeenCalledTimes(1)
    cerrar(await respuesta(datos.porEstado.CANCELADO))
    await p
    expect(x.estado().cancelando).toBe(false)
  })
  it('si /cancelar falla, vuelve «Cancelar» y avisa en rojo (no se traga el error)', async () => {
    let cerrar!: (r: RespuestaMensaje) => void
    const x = armar({
      enviar: vi.fn(() => new Promise<RespuestaMensaje>((r) => { cerrar = r })),
      cancelar: vi.fn().mockRejectedValue(new ErrorApi('error_interno', 'x', 500)),
    })
    await x.a.iniciar()
    x.a.escribir('hola')
    const p = x.a.enviar()
    await x.a.cancelar()
    expect(x.estado().cancelando).toBe(false)
    expect(x.estado().aviso).toEqual({ tono: 'rojo', texto: MENSAJE_NO_SE_PUDO_CANCELAR })
    cerrar(await respuesta())
    await p
    expect(x.estado().aviso).toBeNull()
  })
  it('cerrar durante el POST no cancela ni pisa el estado; la respuesta tardía se descarta', async () => {
    let cerrar!: (r: RespuestaMensaje) => void
    const x = armar({ enviar: vi.fn(() => new Promise<RespuestaMensaje>((r) => { cerrar = r })) })
    await x.a.iniciar()
    x.a.escribir('hola')
    const p = x.a.enviar()
    const n = x.historia.length
    x.a.destruir()
    cerrar(await respuesta())
    await p
    expect(x.cliente.cancelar).not.toHaveBeenCalled()
    expect(x.historia).toHaveLength(n)
  })
  it('cerrar corta el sondeo', async () => {
    const x = armar({ estado: vi.fn().mockResolvedValue(estadoOk({ ocupado: true })) })
    await x.a.iniciar()
    x.a.destruir()
    await asentar()
    expect(x.cliente.estado).toHaveBeenCalledTimes(1)
  })
})

describe('espera de la respuesta: conexión cortada', () => {
  it('tras 5 consultas de estado seguidas que fallan sale de «respondiendo» con un aviso', async () => {
    const estado = vi.fn().mockResolvedValueOnce(estadoOk({ ocupado: true })).mockRejectedValue(new ErrorApi('sin_conexion', 'x', 0))
    const x = armar({ estado })
    await x.a.iniciar() // ocupado: respondiendo y sondeando
    expect(x.estado().fase).toBe('respondiendo')
    for (let i = 0; i < MAX_FALLOS_SONDEO - 1; i++) {
      x.liberar()
      await asentar()
      expect(x.estado().fase).toBe('respondiendo')
    }
    x.liberar()
    await asentar()
    expect(x.estado().fase).toBe('aviso')
    expect(x.estado().aviso).toEqual({ tono: 'rojo', texto: MENSAJE_SE_CORTO })
    expect(x.estado().pendiente).toBeNull()
  })
  it('un acierto en el medio reinicia la cuenta', async () => {
    const estado = vi
      .fn()
      .mockResolvedValueOnce(estadoOk({ ocupado: true }))
      .mockRejectedValueOnce(new ErrorApi('sin_conexion', 'x', 0))
      .mockRejectedValueOnce(new ErrorApi('sin_conexion', 'x', 0))
      .mockResolvedValueOnce(estadoOk({ ocupado: true }))
      .mockRejectedValue(new ErrorApi('sin_conexion', 'x', 0))
    const x = armar({ estado })
    await x.a.iniciar()
    for (let i = 0; i < 6; i++) {
      x.liberar()
      await asentar()
    }
    expect(x.estado().fase).toBe('respondiendo') // 3 fallos desde el último acierto: todavía espera
  })
})

describe('historial y conversaciones', () => {
  it('«Cargar más» pide antes_de_id, agrega sin duplicar y borra el cursor al terminar', async () => {
    const sig = await pagina({ conversaciones: [datos.conversaciones.conversaciones[1], { id: 5, created_at: '2026-12-15T10:00:00.000Z', primera_pregunta: 'vieja', mensajes: 2, ultimo_estado: 'RESPONDIDO' }], siguiente_antes_de_id: null })
    const hist = vi.fn().mockResolvedValueOnce(await pagina()).mockResolvedValueOnce(sig)
    const x = armar({ conversaciones: hist })
    await x.a.iniciar()
    await x.a.cargarMas()
    expect(hist).toHaveBeenLastCalledWith(6)
    expect(x.estado().historial.map((c) => c.id)).toEqual([7, 6, 5])
    expect(x.estado().siguienteAntesDeId).toBeNull()
    await x.a.cargarMas()
    expect(hist).toHaveBeenCalledTimes(2)
  })
  it('elegir una fila pide la conversación y «Nueva consulta» la limpia', async () => {
    const x = armar()
    await x.a.iniciar()
    await x.a.elegir(7)
    expect(x.estado().elegida).toBe(7)
    expect(x.estado().mensajes).toHaveLength(2)
    expect(x.estado().fase).toBe('respuesta')
    x.a.nuevaConsulta()
    expect(x.estado()).toMatchObject({ elegida: null, mensajes: [], fase: 'vacio' })
  })
  it('RF-82: la API guarda los pasos en la pregunta y se ven con su respuesta', async () => {
    const [pregunta, contestada] = datos.conversacion.mensajes
    const x = armar({ conversacion: vi.fn(async () => conv({ ...datos.conversacion, mensajes: [{ ...pregunta, pasos: contestada.pasos }, { ...contestada, pasos: [] }] })) })
    await x.a.iniciar()
    await x.a.elegir(7)
    expect(x.estado().mensajes[1].pasos.map((p) => p.herramienta)).toEqual(['productos_mas_vendidos'])
  })
  it('si no se puede abrir otra conversación, la próxima pregunta sigue en la que se ve', async () => {
    const conversacion = vi.fn(async () => conv())
    const x = armar({ conversacion, enviar: vi.fn(async () => respuesta()) })
    await x.a.iniciar()
    await x.a.elegir(7)
    conversacion.mockRejectedValueOnce(err('sin_conexion', 'x', 0))
    await x.a.elegir(6)
    expect(x.estado().elegida).toBe(7)
    expect(x.estado().mensajes).toHaveLength(2)
    x.a.escribir('otra')
    await x.a.enviar()
    expect(x.cliente.enviar).toHaveBeenCalledWith(7, 'otra')
  })
  it('dos toques seguidos y falla el segundo: queda la que se estaba viendo', async () => {
    const conversacion = vi.fn(async () => conv())
    const x = armar({ conversacion })
    await x.a.iniciar()
    await x.a.elegir(7)
    conversacion.mockReturnValueOnce(new Promise(() => {})).mockRejectedValueOnce(err('sin_conexion', 'x', 0))
    void x.a.elegir(6)
    await x.a.elegir(5)
    expect(x.estado().elegida).toBe(7)
  })
  it('404 conversacion_no_existe: aviso rojo y se saca de la lista', async () => {
    const x = armar({ conversacion: vi.fn().mockRejectedValue(err('conversacion_no_existe', 'No encontré esa conversación.', 404)) })
    await x.a.iniciar()
    await x.a.elegir(7)
    expect(x.estado().aviso).toEqual({ tono: 'rojo', texto: 'No encontré esa conversación.' })
    expect(x.estado().historial.map((c) => c.id)).toEqual([6])
    expect(x.estado().elegida).toBeNull()
  })
  it('carrera: una respuesta vieja de conversacion/{id} no pisa a la última elegida', async () => {
    const lentas: Record<number, (c: Awaited<ReturnType<typeof conv>>) => void> = {}
    const x = armar({ conversacion: vi.fn((id: number) => new Promise((r) => { lentas[id] = r as never })) })
    await x.a.iniciar()
    const p1 = x.a.elegir(7)
    const p2 = x.a.elegir(6)
    const otra = await conv({ ...datos.conversacion, id: 6, mensajes: [datos.conversacion.mensajes[0]] })
    lentas[6]!(otra)
    await p2
    lentas[7]!(await conv())
    await p1
    expect(x.estado().elegida).toBe(6)
    expect(x.estado().mensajes).toHaveLength(1)
  })
  it('no se cambia de conversación mientras responde', async () => {
    const x = armar({ enviar: vi.fn(() => new Promise<RespuestaMensaje>(() => {})) })
    await x.a.iniciar()
    x.a.escribir('hola')
    void x.a.enviar()
    await x.a.elegir(7)
    x.a.nuevaConsulta()
    expect(x.cliente.conversacion).not.toHaveBeenCalled()
  })
})

// RF-83 (T-PC6-09, tanda 1): adjuntar la boleta, errores, borradores y estado de la compra a revisar.
describe('adjuntar una boleta (RF-83)', () => {
  const jpg = (nombre = 'boleta-sur.jpg', bytes = 2048) => new File([new Uint8Array(bytes)], nombre, { type: 'image/jpeg' })
  const conAdjunto = async (c: Partial<Record<keyof ClienteAsistente, unknown>> = {}) => {
    const x = armar(c)
    await x.a.iniciar()
    x.a.adjuntar(jpg())
    x.a.escribir('Cargala')
    return x
  }

  it('adjuntar deja la foto en la tira sin proveedor y sin error', async () => {
    const x = await conAdjunto()
    expect(x.estado().adjunto).toMatchObject({ nombre: 'boleta-sur.jpg', bytes: 2048, proveedorId: null, error: null })
  })

  it('una foto que no sirve queda en rojo con el texto del backend y no se envía', async () => {
    const x = armar()
    await x.a.iniciar()
    x.a.adjuntar(new File([new Uint8Array(10)], 'boleta.heic', { type: 'image/heic' }))
    x.a.escribir('Cargala')
    expect(x.estado().adjunto?.error).toBe('foto')
    expect(x.estado().aviso).toEqual({ tono: 'rojo', texto: 'Esa imagen no se puede leer. Subí una foto JPG o PNG.' })
    x.a.elegirProveedor(7)
    await x.a.enviar()
    expect(x.cliente.enviar).not.toHaveBeenCalled()
    x.a.adjuntar(jpg('otra.jpg'))
    expect(x.estado().adjunto).toMatchObject({ nombre: 'otra.jpg', error: null, proveedorId: 7 })
    expect(x.estado().aviso).toBeNull()
  })

  it('sin proveedor: «Elegí el proveedor.» con borde rojo y sin llamar a la API; elegirlo limpia el error', async () => {
    const x = await conAdjunto()
    await x.a.enviar()
    expect(x.cliente.enviar).not.toHaveBeenCalled()
    expect(x.estado().adjunto?.error).toBe('proveedor')
    expect(x.estado().aviso).toEqual({ tono: 'rojo', texto: 'Elegí el proveedor.' })
    x.a.elegirProveedor(7)
    expect(x.estado().adjunto).toMatchObject({ proveedorId: 7, error: null })
    expect(x.estado().aviso).toBeNull()
  })

  it('quitar descarta la foto y su aviso', async () => {
    const x = await conAdjunto()
    await x.a.enviar()
    x.a.quitarAdjunto()
    expect(x.estado().adjunto).toBeNull()
    expect(x.estado().aviso).toBeNull()
  })

  it('con proveedor, manda la foto y el proveedor; al responder se vacía la tira y el mensaje lleva adjunto y borradores', async () => {
    const x = await conAdjunto({ enviar: vi.fn(async () => respuesta(datos.borradores.compra)) })
    x.a.elegirProveedor(7)
    await x.a.enviar()
    const llamada = x.cliente.enviar.mock.calls[0]!
    expect(llamada[0]).toBeNull()
    expect(llamada[1]).toBe('Cargala')
    expect(llamada[3]).toMatchObject({ proveedorId: 7 })
    expect(llamada[3].foto).toBeInstanceOf(Blob)
    const e = x.estado()
    expect(e.adjunto).toBeNull()
    expect(e.texto).toBe('')
    expect(e.mensajes[0]).toMatchObject({ rol: 'DUENO', adjunto: { proveedorId: 7, bytes: 2516582 } })
    expect(e.mensajes[1]).toMatchObject({ rol: 'ASISTENTE', borradores: [{ tipo: 'COMPRA_A_REVISAR', lecturaId: 40 }] })
  })

  it('los 4 errores del contrato marcan la foto o el proveedor y conservan pregunta y foto', async () => {
    const casos: Array<[string, number, 'foto' | 'proveedor']> = [
      ['boleta_invalida', 400, 'foto'],
      ['boleta_muy_grande', 413, 'foto'],
      ['datos_invalidos', 400, 'proveedor'],
      ['padre_inactivo', 409, 'proveedor'],
    ]
    for (const [codigo, estado, marca] of casos) {
      const x = await conAdjunto({ enviar: vi.fn().mockRejectedValue(err(codigo, 'texto del backend', estado)) })
      x.a.elegirProveedor(7)
      await x.a.enviar()
      expect(x.estado().adjunto?.error, codigo).toBe(marca)
      expect(x.estado().aviso, codigo).toEqual({ tono: 'rojo', texto: 'texto del backend' })
      expect(x.estado().texto, codigo).toBe('Cargala')
      expect(x.estado().fase, codigo).toBe('aviso')
    }
  })

  it('sin conexión con adjunto: vuelven la pregunta y la foto', async () => {
    const x = await conAdjunto({ enviar: vi.fn().mockRejectedValue(err('sin_conexion', 'x', 0)) })
    x.a.elegirProveedor(7)
    await x.a.enviar()
    expect(x.estado().adjunto).toMatchObject({ nombre: 'boleta-sur.jpg', proveedorId: 7, error: null })
    expect(x.estado().texto).toBe('Cargala')
    expect(x.estado().aviso?.tono).toBe('ambar')
  })

  it('pedido cortado sin borradores: vuelven la pregunta y la foto', async () => {
    const x = await conAdjunto({ enviar: vi.fn(async () => respuesta(datos.borradores.cortadoSinBorrador)) })
    x.a.elegirProveedor(7)
    await x.a.enviar()
    expect(x.estado().texto).toBe('Cargala')
    expect(x.estado().adjunto).not.toBeNull()
    expect(x.estado().aviso?.tono).toBe('ambar')
  })

  it('pedido cortado con borrador: no vuelve nada y el borrador queda para abrir', async () => {
    const x = await conAdjunto({ enviar: vi.fn(async () => respuesta(datos.borradores.cortadoConBorrador)) })
    x.a.elegirProveedor(7)
    await x.a.enviar()
    const e = x.estado()
    expect(e.texto).toBe('')
    expect(e.adjunto).toBeNull()
    expect(e.aviso?.tono).toBe('ambar')
    expect(e.mensajes.at(-1)).toMatchObject({ rol: 'PASOS', borradores: [{ tipo: 'COMPRA_A_REVISAR' }] })
  })

  it('con el cupo agotado no se adjunta', async () => {
    const x = armar({ enviar: vi.fn().mockRejectedValue(err('cupo_agotado', 'tope', 429)) })
    await x.a.iniciar()
    x.a.escribir('hola')
    await x.a.enviar()
    x.a.adjuntar(jpg())
    expect(x.estado().adjunto).toBeNull()
  })

  it('reabrir la conversación trae adjunto y borradores por mensaje', async () => {
    const x = armar({ conversacion: vi.fn(async () => conv(datos.borradores.conversacionConAdjunto)) })
    await x.a.iniciar()
    await x.a.elegir(8)
    expect(x.estado().mensajes[0]).toMatchObject({ adjunto: { id: 3 }, borradores: [] })
    expect(x.estado().mensajes[1]!.borradores).toHaveLength(1)
  })
})

describe('compra a revisar (RF-83)', () => {
  const lectura = (venceEn = '2026-12-18T14:03:20.000Z') => ({ lecturaId: 40, venceEn })
  async function conBoleta(res: () => Promise<unknown>) {
    const lecturaFn = vi.fn(res)
    const cliente = {
      estado: vi.fn().mockResolvedValue(estadoOk()),
      enviar: vi.fn(),
      cancelar: vi.fn(),
      conversaciones: vi.fn(async () => pagina()),
      conversacion: vi.fn(async () => conv()),
    } as unknown as ClienteAsistente
    let ultimo!: EstadoVista
    const a = crearAsistente({ cliente, boleta: { lectura: lecturaFn } as never, alCambiar: (e) => (ultimo = e) })
    await a.iniciar()
    return { a, lecturaFn, estado: () => ultimo }
  }

  it('200: revisando con el vence_en del GET; una sola consulta por tarjeta', async () => {
    const x = await conBoleta(async () => lectura())
    await Promise.all([x.a.comprobarCompra(40), x.a.comprobarCompra(40)])
    await x.a.comprobarCompra(40)
    expect(x.lecturaFn).toHaveBeenCalledTimes(1)
    expect(x.estado().compras[40]).toEqual({ tipo: 'revisando', venceEn: '2026-12-18T14:03:20.000Z' })
  })
  it('410 vencida; 404 también', async () => {
    const x = await conBoleta(async () => { throw err('boleta_vencida', 'Pasaron 24 horas.', 410) })
    await x.a.comprobarCompra(40)
    expect(x.estado().compras[40]).toEqual({ tipo: 'vencida' })
    const y = await conBoleta(async () => { throw err('boleta_no_existe', 'No.', 404) })
    await y.a.comprobarCompra(40)
    expect(y.estado().compras[40]).toEqual({ tipo: 'vencida' })
  })
  it('409 cargada con el id de la compra', async () => {
    const x = await conBoleta(async () => { throw new ErrorApi('boleta_ya_cargada', 'Ya la cargaste.', 409, { compra_id: 33 }) })
    await x.a.comprobarCompra(40)
    expect(x.estado().compras[40]).toEqual({ tipo: 'cargada', compraId: 33 })
  })
  it('un fallo de red no marca nada (se reintenta al reabrir)', async () => {
    const x = await conBoleta(async () => { throw err('sin_conexion', 'x', 0) })
    await x.a.comprobarCompra(40)
    expect(x.estado().compras[40]).toBeUndefined()
  })
})
