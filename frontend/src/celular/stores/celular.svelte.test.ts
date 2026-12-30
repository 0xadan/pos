// T-AND1-01 F4 (hallazgo 26). RF-23 RF-26 CP-103 CP-104: el estado de la app del celular, con todo falso (fetch,
// socket, almacén, ubicación, historial, documento, ventana y reloj). Sin red ni DOM.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import type { SocketMinimo } from '../../lib/ws'
import type { Anotacion } from '../lib/anotaciones'
import { LIMITE_MS } from '../lib/inactividad'
import { crearCelular } from './celular.svelte'

const SESION = 'GET /api/celular/sesion'
const PERSONAS = 'GET /api/celular/personas'
const VINCULAR = 'POST /api/celular/vincular'
const ENTRAR = 'POST /api/celular/operador'
const SALIR = 'POST /api/celular/operador/salir'
const PENDIENTES = 'PUT /api/celular/ventas-sin-sistema/pendientes'
const LLAVE = 'llave-del-duenio'
const NOMBRE = 'Celular de Marta'
const DUENO = { usuario_id: 1, nombre: 'Adán', rol: 'DUENO' }
const CAJERO = { usuario_id: 2, nombre: 'Marta', rol: 'CAJERO' }

/** Sin Response de verdad: se resuelve solo con microtareas, igual con el reloj falso. */
const respuesta = (status: number, cuerpo?: unknown) =>
  ({
    status,
    ok: status < 300,
    headers: new Headers(),
    text: async () => (cuerpo === undefined ? '' : JSON.stringify(cuerpo)),
  }) as Response
const sesion = (operador: typeof DUENO | null) => respuesta(200, { nombre: NOMBRE, operador })
const baja = () => respuesta(401, { error: { codigo: 'celular_no_vinculado', mensaje: 'x' } })

/** Deja correr las promesas pendientes sin adelantar el reloj. */
const asentar = () => vi.advanceTimersByTimeAsync(0)

type Contesta = () => Response | Promise<Response>

function armar(op: { hash?: string; guardado?: boolean; anotado?: Anotacion[] } = {}) {
  /** Pedidos y sockets en orden. */
  const registro: string[] = []
  const pedidos: { ruta: string; llave: string | null }[] = []
  const sockets: SocketMinimo[] = []
  const rutas = new Map<string, Contesta>()
  const sueltas = new Map<string, Contesta[]>()

  rutas.set(SESION, () => sesion(null))
  rutas.set(PERSONAS, () => respuesta(200, { personas: [{ id: 1, nombre: 'Adán', rol: 'DUENO' }] }))
  rutas.set(VINCULAR, () => respuesta(201, { nombre: NOMBRE }))
  rutas.set(ENTRAR, () => respuesta(200, { operador: DUENO, llave: LLAVE }))
  rutas.set(SALIR, () => respuesta(204))
  rutas.set(PENDIENTES, () => respuesta(200, { ok: true }))

  const fetch = (async (url: RequestInfo | URL, init?: RequestInit) => {
    const ruta = `${init?.method ?? 'GET'} ${String(url)}`
    registro.push(ruta)
    pedidos.push({ ruta, llave: new Headers(init?.headers).get('X-Pos-Llave') })
    const contesta = sueltas.get(ruta)?.shift() ?? rutas.get(ruta)
    if (!contesta) throw new Error(`pedido no previsto: ${ruta}`)
    return contesta()
  }) as typeof globalThis.fetch

  /** El próximo pedido a la ruta queda esperando. */
  function retener(ruta: string) {
    let contestar!: (r: Response) => void
    let cortar!: (e: Error) => void
    const p = new Promise<Response>((si, no) => {
      contestar = si
      cortar = no
    })
    sueltas.set(ruta, [...(sueltas.get(ruta) ?? []), () => p])
    return { contestar, cortar }
  }

  let anotado: Anotacion[] = op.anotado ?? []
  const datos = new Map<string, string>()
  if (op.guardado !== false) datos.set('pos.celular', JSON.stringify({ nombre: NOMBRE }))
  const ubicacion = { hash: op.hash ?? '', pathname: '/', search: '' }
  const historial = { replaceState: vi.fn(), pushState: vi.fn(), back: vi.fn() }
  const documento = Object.assign(new EventTarget(), { visibilityState: 'visible' })
  const ventana = new EventTarget()

  const celular = crearCelular({
    fetch,
    almacen: {
      getItem: (k) => datos.get(k) ?? null,
      setItem: (k, v) => void datos.set(k, v),
      removeItem: (k) => void datos.delete(k),
    },
    instalada: true,
    ubicacion: ubicacion as unknown as Location,
    historial: historial as unknown as History,
    documento,
    ventana,
    urlWS: 'wss://pc.prueba.ts.net/ws',
    copia: { leer: async () => null, escribir: async () => {}, borrar: async () => {} },
    ventas: { leer: async () => [], guardar: async () => {}, sacar: async () => {}, borrador: async () => null, guardarBorrador: async () => {}, celular: async () => 'c-1' },
    anotaciones: { leer: async () => anotado, guardar: async (a) => void anotado.push(a), sacar: async (cs) => void (anotado = anotado.filter((a) => !cs.includes(a.clave))) },
    compras: { leer: async () => [], guardar: async () => {} },
    crearSocket: () => {
      registro.push('socket abre')
      const s: SocketMinimo = {
        onopen: null,
        onmessage: null,
        onclose: null,
        onerror: null,
        close: () => void registro.push('socket cierra'),
      }
      sockets.push(s)
      return s
    },
  })

  const avisar = async (tipo: string) => {
    ventana.dispatchEvent(new Event(tipo))
    await asentar()
  }

  return {
    celular,
    registro,
    pedidos,
    rutas,
    sockets,
    ubicacion,
    historial,
    retener,
    avisar,
    async abrir() {
      celular.abrir()
      await asentar()
    },
    async entrar(quien: typeof DUENO) {
      rutas.set(ENTRAR, () => respuesta(200, { operador: quien, ...(quien.rol === 'DUENO' ? { llave: LLAVE } : {}) }))
      rutas.set(SESION, () => sesion(quien))
      await celular.entrar(quien.usuario_id, '4321')
      await asentar()
    },
    saludar(version: string) {
      sockets.at(-1)?.onmessage?.({ data: JSON.stringify({ tipo: 'hola', version }) })
    },
    cuantos: (ruta: string) => registro.filter((r) => r === ruta).length,
    llaveDelUltimo: (ruta: string) => pedidos.filter((p) => p.ruta === ruta).at(-1)?.llave,
    desde: (n: number) => registro.slice(n),
  }
}

beforeEach(() => {
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
})

describe('al abrir', () => {
  it('primero la sesión y recién después el WebSocket (RF-23)', async () => {
    const t = armar()
    const s = t.retener(SESION)
    await t.abrir()
    expect(t.registro).toEqual([SESION])
    s.contestar(sesion(null))
    await asentar()
    expect(t.registro).toEqual([SESION, 'socket abre', PENDIENTES])
    expect(t.celular.vista.pantalla).toBe('quien_sos')
  })
})

describe('respuestas viejas', () => {
  it('la sesión pedida antes de cambiar de persona se descarta', async () => {
    const t = armar()
    await t.abrir()
    await t.entrar(CAJERO)
    const vieja = t.retener(SESION)
    await t.avisar('online')
    await t.celular.cambiarDePersona()
    vieja.contestar(sesion(CAJERO))
    await asentar()
    expect(t.celular.vista.pantalla).toBe('quien_sos')
    expect(t.celular.vista.operador).toBeNull()
  })

  it('el corte de un pedido viejo no pone la franja de sin red', async () => {
    const t = armar()
    await t.abrir()
    await t.entrar(CAJERO)
    const vieja = t.retener(SESION)
    await t.avisar('online')
    await t.celular.cambiarDePersona()
    vieja.cortar(new TypeError('sin red'))
    await asentar()
    expect(t.celular.vista.franja).toBe('conectado')
  })

  it('la sesión pedida antes de vencer no vuelve a meter al Dueño', async () => {
    const t = armar()
    await t.abrir()
    await t.entrar(DUENO)
    const vieja = t.retener(SESION)
    await t.avisar('online')
    await vi.advanceTimersByTimeAsync(LIMITE_MS)
    vieja.contestar(sesion(DUENO))
    await asentar()
    expect(t.celular.vista.pantalla).toBe('pin')
    expect(t.celular.vista.operador).toBeNull()
  })
})

describe('15 minutos sin uso (RF-26)', () => {
  it('al Dueño: manda salir, olvida la llave y pide el PIN', async () => {
    const t = armar()
    await t.abrir()
    await t.entrar(DUENO)
    await vi.advanceTimersByTimeAsync(LIMITE_MS - 1)
    expect(t.cuantos(SALIR)).toBe(0)
    expect(t.celular.vista.pantalla).toBe('secciones')
    t.rutas.set(SESION, () => sesion(null))
    await vi.advanceTimersByTimeAsync(1)
    expect(t.cuantos(SALIR)).toBe(1)
    expect(t.llaveDelUltimo(SALIR)).toBe(LLAVE)
    expect(t.celular.vista.pantalla).toBe('pin')
    expect(t.celular.vista.persona?.nombre).toBe('Adán')
    expect(t.celular.vencido).toBe(true)
    await t.avisar('online')
    expect(t.llaveDelUltimo(SESION)).toBeNull()
  })

  it('el Cajero no vence', async () => {
    const t = armar()
    await t.abrir()
    await t.entrar(CAJERO)
    await vi.advanceTimersByTimeAsync(4 * LIMITE_MS)
    expect(t.cuantos(SALIR)).toBe(0)
    expect(t.celular.vista.pantalla).toBe('secciones')
    expect(t.celular.vencido).toBe(false)
  })

  it('si lo venció el servidor: olvida la llave y dice que pasaron los 15 minutos', async () => {
    const t = armar()
    await t.abrir()
    await t.entrar(DUENO)
    await t.avisar('online')
    expect(t.llaveDelUltimo(SESION)).toBe(LLAVE)
    expect(t.celular.vencido).toBe(false)
    t.rutas.set(SESION, () => sesion(null))
    await t.avisar('online')
    expect(t.celular.vencido).toBe(true)
    expect(t.celular.vista.pantalla).toBe('pin')
    await t.avisar('online')
    expect(t.llaveDelUltimo(SESION)).toBeNull()
    expect(t.cuantos(SALIR)).toBe(0)
  })
})

describe('cambio de persona y WebSocket', () => {
  it('al entrar se cierra antes y se abre después', async () => {
    const t = armar()
    await t.abrir()
    const n = t.registro.length
    const pedido = t.retener(ENTRAR)
    const entrando = t.celular.entrar(2, '4321')
    await asentar()
    // Con el pedido en curso no se consulta la sesión ni se reabre.
    await t.avisar('online')
    expect(t.desde(n)).toEqual(['socket cierra', ENTRAR])
    pedido.contestar(respuesta(200, { operador: CAJERO }))
    await entrando
    expect(t.desde(n)).toEqual(['socket cierra', ENTRAR, 'socket abre'])
  })

  it('al salir se cierra antes y se abre después', async () => {
    const t = armar()
    await t.abrir()
    await t.entrar(CAJERO)
    const n = t.registro.length
    await t.celular.cambiarDePersona()
    expect(t.desde(n)).toEqual(['socket cierra', SALIR, 'socket abre'])
  })
})

describe('celular dado de baja (CP-104)', () => {
  it('corta el WebSocket y lleva a «dado de baja»', async () => {
    const t = armar()
    await t.abrir()
    const n = t.registro.length
    t.rutas.set(SESION, baja)
    await t.avisar('online')
    expect(t.desde(n)).toEqual([SESION, 'socket cierra'])
    expect(t.celular.vista.pantalla).toBe('dado_de_baja')
    await vi.advanceTimersByTimeAsync(10 * 60_000)
    expect(t.desde(n)).toEqual([SESION, 'socket cierra'])
  })

  it('con un código nuevo en el enlace va a vincular', async () => {
    const t = armar()
    await t.abrir()
    t.ubicacion.hash = '#vincular=123456'
    await t.avisar('hashchange')
    const n = t.registro.length
    t.rutas.set(SESION, baja)
    await t.avisar('online')
    expect(t.desde(n)).toEqual([SESION, 'socket cierra'])
    expect(t.celular.vista.pantalla).toBe('vincular')
    expect(t.celular.codigo).toBe('123456')
  })

  it('ya en «dado de baja», un código nuevo lleva a vincular', async () => {
    const t = armar()
    t.rutas.set(SESION, baja)
    await t.abrir()
    expect(t.celular.vista.pantalla).toBe('dado_de_baja')
    t.ubicacion.hash = '#vincular=654321'
    await t.avisar('hashchange')
    expect(t.celular.vista.pantalla).toBe('vincular')
  })

  it('el código se olvida después de vincular', async () => {
    const t = armar({ hash: '#vincular=123456', guardado: false })
    expect(t.celular.codigo).toBe('123456')
    await t.celular.vincular('123456', NOMBRE)
    await asentar()
    expect(t.celular.codigo).toBeNull()
    // Una baja posterior no manda a vincular con el código ya usado.
    t.rutas.set(SESION, baja)
    await t.avisar('online')
    expect(t.celular.vista.pantalla).toBe('dado_de_baja')
  })
})

describe('versión nueva (RF-23)', () => {
  const falsa = () => ({ alSaludo: vi.fn(), actualizar: vi.fn() })

  it('el saludo llega a la actualización ya conectada', async () => {
    const t = armar()
    await t.abrir()
    const a = falsa()
    t.celular.conectarActualizacion(a)
    expect(a.alSaludo).not.toHaveBeenCalled()
    t.saludar('2.0.0')
    expect(a.alSaludo.mock.calls).toEqual([['2.0.0']])
  })

  it('también si se conecta después del saludo', async () => {
    const t = armar()
    await t.abrir()
    t.saludar('2.0.0')
    const a = falsa()
    t.celular.conectarActualizacion(a)
    expect(a.alSaludo.mock.calls).toEqual([['2.0.0']])
  })
})

describe('lista de personas sin conexión', () => {
  const sinRed: Contesta = () => Promise.reject(new TypeError('sin red'))

  it('la que falló se vuelve a pedir sola al volver la conexión', async () => {
    const t = armar()
    await t.abrir()
    t.rutas.set(PERSONAS, sinRed)
    await t.celular.cargarPersonas()
    expect(t.celular.errorPersonas).toBe('Sin conexión con el local.')
    expect(t.celular.vista.franja).toBe('sin_red')
    t.rutas.set(PERSONAS, () => respuesta(200, { personas: [{ id: 1, nombre: 'Adán', rol: 'DUENO' }] }))
    await vi.advanceTimersByTimeAsync(1000)
    expect(t.cuantos(PERSONAS)).toBe(2)
    expect(t.celular.errorPersonas).toBeNull()
    expect(t.celular.personas).toHaveLength(1)
    expect(t.celular.vista.franja).toBe('conectado')
  })

  it('la franja se corrige apenas la lista contesta', async () => {
    const t = armar()
    await t.abrir()
    t.rutas.set(SESION, sinRed)
    await t.avisar('offline')
    expect(t.celular.vista.franja).toBe('sin_red')
    t.rutas.set(SESION, () => sesion(null))
    await t.celular.cargarPersonas()
    await asentar()
    expect(t.celular.vista.franja).toBe('conectado')
  })
})

describe('guía de instalación desde Más', () => {
  it('entra en el historial y Atrás la cierra', async () => {
    const t = armar()
    await t.abrir()
    await t.celular.instalar()
    expect(t.historial.pushState).toHaveBeenCalledTimes(1)
    expect(t.celular.verInstalar).toBe(true)
    await t.avisar('popstate')
    expect(t.celular.verInstalar).toBe(false)
  })

  it('cerrarla desde la pantalla vuelve atrás en el historial', async () => {
    const t = armar()
    await t.abrir()
    await t.celular.instalar()
    t.celular.dejarInstalar()
    expect(t.historial.back).toHaveBeenCalledTimes(1)
    expect(t.celular.verInstalar).toBe(false)
  })

  // Si no, el Atrás siguiente no hace nada.
  it('al vencer el Dueño o darse de baja también deja el historial como estaba', async () => {
    const t = armar()
    await t.abrir()
    await t.entrar(DUENO)
    await t.celular.instalar()
    await vi.advanceTimersByTimeAsync(LIMITE_MS)
    expect(t.celular.verInstalar).toBe(false)
    expect(t.historial.back).toHaveBeenCalledTimes(1)

    await t.celular.instalar()
    t.rutas.set(SESION, baja)
    await t.avisar('online')
    expect(t.celular.vista.pantalla).toBe('dado_de_baja')
    expect(t.celular.verInstalar).toBe(false)
    expect(t.historial.back).toHaveBeenCalledTimes(2)
    // Sin la guía abierta no se toca.
    await t.avisar('online')
    expect(t.historial.back).toHaveBeenCalledTimes(2)
  })
})

describe('lo anotado sin conexión (RN-29)', () => {
  const sinRed: Contesta = () => Promise.reject(new TypeError('sin red'))
  const ANOTACIONES = 'POST /api/celular/anotaciones'
  const una: Anotacion = { clave: 'a-1', tipo: 'ETIQUETA', hora: '2026-12-30T12:00:00.000Z', quien: null, nombre: 'Yerba', datos: { producto_id: 7 } }
  const entro = () => respuesta(200, { resultados: [{ clave: 'a-1', estado: 'APLICADA' }] })

  it('sin red no intenta mandar; al volver sube solo', async () => {
    const t = armar({ anotado: [] })
    await t.abrir()
    await t.entrar(CAJERO)
    t.rutas.set(ANOTACIONES, entro)
    t.rutas.set(SESION, sinRed)
    await t.avisar('offline')
    await t.celular.anotaciones.anotar(una)
    await t.celular.anotaciones.subir()
    await asentar()
    expect(t.cuantos(ANOTACIONES)).toBe(0)
    t.rutas.set(SESION, () => sesion(CAJERO))
    await t.avisar('online')
    expect(t.cuantos(ANOTACIONES)).toBe(1)
    expect(t.celular.anotaciones.porSubir).toHaveLength(0)
  })

  it('si la PC contesta pero el envío se corta, no insiste sin parar', async () => {
    const t = armar({ anotado: [una] })
    t.rutas.set(ANOTACIONES, sinRed)
    await t.abrir()
    await t.entrar(CAJERO)
    await vi.advanceTimersByTimeAsync(60_000)
    const n = t.cuantos(ANOTACIONES)
    expect(n).toBeGreaterThan(2)
    expect(n).toBeLessThan(15)
    t.rutas.set(ANOTACIONES, entro)
    await vi.advanceTimersByTimeAsync(31_000)
    expect(t.celular.anotaciones.porSubir).toHaveLength(0)
  })
})

describe('las compras de quien compra (RF-78)', () => {
  const COMPRAS = 'GET /api/celular/copia/compras'
  const COMPRADOR = { ...CAJERO, compras: true }
  const armada = async (quien: typeof CAJERO) => {
    const t = armar()
    t.rutas.set(COMPRAS, () => respuesta(200, { compras: [] }))
    await t.abrir()
    await t.entrar(quien)
    return t
  }

  it('se preguntan cada minuto con la app a la vista', async () => {
    const t = await armada(COMPRADOR)
    const n = t.cuantos(COMPRAS)
    await vi.advanceTimersByTimeAsync(60_000)
    expect(t.cuantos(COMPRAS)).toBe(n + 1)
    await vi.advanceTimersByTimeAsync(60_000)
    expect(t.cuantos(COMPRAS)).toBe(n + 2)
  })
  it('sin el permiso no se preguntan', async () => {
    const t = await armada(CAJERO)
    await vi.advanceTimersByTimeAsync(10 * 60_000)
    expect(t.cuantos(COMPRAS)).toBe(0)
  })
})
