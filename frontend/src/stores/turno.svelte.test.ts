// RF-20 (la caja sabe si hay turno abierto) y RNF-03 (offline primero: al
// volver la conexión en vivo se pide el estado completo, no se asume nada;
// skill frontend-svelte, "al reconectar, pedir el estado completo"). Plan
// T-PC1-09, "Frontend": ante 409 turno_abierto recarga el turno; la
// confirmación no se manda dos veces mientras espera. Cliente falso, sin red
// ni DOM. T-PC1-09.
//
// Contrato que asumen estas pruebas (frontend/src/stores/turno.svelte.ts):
//
//   export type CargaTurno = 'cargando' | 'sin_turno' | 'abierto' | 'error'
//   export interface EstadoTurno {
//     readonly estado: { carga: CargaTurno; turno: Turno | null; enviando: boolean }  // $state
//     cargar(): Promise<void>                 // GET; sin conexión → carga 'error' (no tira)
//     alCambiarConexion(e: EstadoConexion): void  // al pasar a 'conectado' (desde otro estado) → cargar()
//     abrir(fondoFijoCentavos: number): Promise<NotaTurno[]>  // T-PC4-08: devuelve las notasPendientes de la apertura (RF-91)
//       // éxito → carga 'abierto' con el turno; ErrorApi turno_abierto → cargar() y
//       // vuelve a tirar el error (para mostrar «La caja ya está abierta.»);
//       // otros errores se tiran sin recargar. Mientras espera, enviando = true
//       // y un segundo abrir() no hace otro POST.
//   }
//   export function crearEstadoTurno(cliente: ClienteTurno): EstadoTurno
//   // y la instancia de la app (cliente real con la api de sesion.svelte.ts).
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { AperturaTurno, ClienteTurno, Turno } from '../lib/turno'
import { crearEstadoTurno } from './turno.svelte'

const TURNO: Turno = {
  id: 1,
  estado: 'ABIERTO',
  fondoFijoCentavos: 2_000_000,
  apertura: '2026-12-02T00:30:00.000Z',
  usuario: { id: 1, nombre: 'Dueño' },
  dispositivo: { id: 1, nombre: 'Caja PC' },
}

function clienteFalso(op: { obtener?: Array<Turno | null | Error>; abrir?: () => Promise<AperturaTurno> } = {}) {
  const respuestas = [...(op.obtener ?? [])]
  return {
    obtener: vi.fn(async (): Promise<Turno | null> => {
      const r = respuestas.length > 1 ? respuestas.shift() : respuestas[0]
      if (r === undefined) return null
      if (r instanceof Error) throw r
      return r
    }),
    abrir: vi.fn(op.abrir ?? (async () => ({ turno: TURNO, notasPendientes: [] }))),
  } satisfies ClienteTurno
}

describe('turno store: carga', () => {
  it('arranca cargando; sin turno y con turno', async () => {
    const c = clienteFalso({ obtener: [null, TURNO] })
    const s = crearEstadoTurno(c)
    expect(s.estado.carga).toBe('cargando')
    expect(s.estado.turno).toBeNull()
    await s.cargar()
    expect(s.estado.carga).toBe('sin_turno')
    await s.cargar()
    expect(s.estado.carga).toBe('abierto')
    expect(s.estado.turno).toEqual(TURNO)
  })

  it('sin conexión queda en error sin tirar', async () => {
    const c = clienteFalso({ obtener: [new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0)] })
    const s = crearEstadoTurno(c)
    await expect(s.cargar()).resolves.toBeUndefined()
    expect(s.estado.carga).toBe('error')
  })
})

describe('turno store: recarga al reconectar', () => {
  it('al pasar a conectado vuelve a pedir GET; repetir conectado no', async () => {
    const c = clienteFalso({ obtener: [null] })
    const s = crearEstadoTurno(c)
    s.alCambiarConexion('conectando')
    expect(c.obtener).toHaveBeenCalledTimes(0)
    s.alCambiarConexion('conectado')
    expect(c.obtener).toHaveBeenCalledTimes(1)
    s.alCambiarConexion('conectado')
    expect(c.obtener).toHaveBeenCalledTimes(1)
    s.alCambiarConexion('sin_conexion')
    s.alCambiarConexion('conectando')
    s.alCambiarConexion('conectado')
    expect(c.obtener).toHaveBeenCalledTimes(2)
    await vi.waitFor(() => expect(s.estado.carga).toBe('sin_turno'))
  })

  it('si otra pantalla abrió mientras estaba sin conexión, al reconectar lo ve', async () => {
    const c = clienteFalso({ obtener: [null, TURNO] })
    const s = crearEstadoTurno(c)
    s.alCambiarConexion('conectado')
    await vi.waitFor(() => expect(s.estado.carga).toBe('sin_turno'))
    s.alCambiarConexion('sin_conexion')
    s.alCambiarConexion('conectado')
    await vi.waitFor(() => expect(s.estado.carga).toBe('abierto'))
    expect(s.estado.turno).toEqual(TURNO)
  })
})

describe('turno store: abrir', () => {
  it('éxito: queda abierto con el turno devuelto', async () => {
    const c = clienteFalso({ obtener: [null] })
    const s = crearEstadoTurno(c)
    await s.cargar()
    expect(await s.abrir(2_000_000)).toEqual([])
    expect(c.abrir).toHaveBeenCalledWith(2_000_000)
    expect(s.estado.carga).toBe('abierto')
    expect(s.estado.turno).toEqual(TURNO)
    expect(s.estado.enviando).toBe(false)
  })

  it('409 turno_abierto: recarga el turno y tira el error con el mensaje', async () => {
    const yaAbierta = new ErrorApi('turno_abierto', 'La caja ya está abierta.', 409)
    const c = clienteFalso({
      obtener: [null, TURNO],
      abrir: async () => {
        throw yaAbierta
      },
    })
    const s = crearEstadoTurno(c)
    await s.cargar()
    await expect(s.abrir(2_000_000)).rejects.toBe(yaAbierta)
    expect(c.obtener).toHaveBeenCalledTimes(2)
    expect(s.estado.carga).toBe('abierto')
    expect(s.estado.turno).toEqual(TURNO)
    expect(s.estado.enviando).toBe(false)
  })

  it('otros errores no recargan', async () => {
    const falta = new ErrorApi('falta_dueno', 'Primero configurá el PIN del Dueño.', 409)
    const c = clienteFalso({
      obtener: [null],
      abrir: async () => {
        throw falta
      },
    })
    const s = crearEstadoTurno(c)
    await s.cargar()
    await expect(s.abrir(2_000_000)).rejects.toBe(falta)
    expect(c.obtener).toHaveBeenCalledTimes(1)
    expect(s.estado.carga).toBe('sin_turno')
    expect(s.estado.enviando).toBe(false)
  })

  it('mientras espera, enviando y un segundo abrir no manda otro POST', async () => {
    let soltar: (t: AperturaTurno) => void = () => {}
    const c = clienteFalso({
      obtener: [null],
      abrir: () =>
        new Promise<AperturaTurno>((r) => {
          soltar = r
        }),
    })
    const s = crearEstadoTurno(c)
    await s.cargar()
    const p1 = s.abrir(2_000_000)
    expect(s.estado.enviando).toBe(true)
    const p2 = s.abrir(2_000_000)
    expect(c.abrir).toHaveBeenCalledTimes(1)
    soltar({ turno: TURNO, notasPendientes: [] })
    await Promise.all([p1, p2])
    expect(c.abrir).toHaveBeenCalledTimes(1)
    expect(s.estado.enviando).toBe(false)
    expect(s.estado.carga).toBe('abierto')
  })
})

describe('turno store: abrir devuelve las notas pendientes (RF-91 CP-72, T-PC4-08)', () => {
  it('las notas de la apertura salen de abrir() y el turno queda abierto', async () => {
    const n = { id: 7, texto: 'x', creadaPor: 'Dueño', creadaEn: '2026-12-17T00:05:00Z', hecha: false, hechaPor: null, hechaEn: null }
    const c = clienteFalso({ obtener: [null], abrir: async () => ({ turno: TURNO, notasPendientes: [n] }) })
    const s = crearEstadoTurno(c)
    await s.cargar()
    expect(await s.abrir(2_000_000)).toEqual([n])
    expect(s.estado.turno).toEqual(TURNO)
  })
})
