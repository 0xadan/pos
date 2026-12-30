// RF-32, RN-21, HU-03 (@PC-4): estado del operador de esta caja (T-PC4-02, tanda 1). El backend es la fuente
// de verdad: se pide al quedar emparejada y en cada reconexión del WS (un reinicio borra el «verificado»);
// cambiar y salir se refrescan con la respuesta. Cliente falso, sin red ni DOM.
//
// Contrato que asumen estas pruebas (frontend/src/stores/operador.svelte.ts):
//   export type CargaOperador = 'cargando' | 'listo' | 'error'
//   export interface EstadoOperador {
//     readonly estado: { usuarioId: number | null; nombre: string; rol: RolOperador | null; duenoVerificado: boolean
//                        carga: CargaOperador; bloqueoPinHasta: Date | null }   // $state
//     readonly operador: Operador | null          // null mientras no cargó
//     readonly duenoVerificado: boolean           // rol === 'DUENO' && duenoVerificado
//     cargar(): Promise<void>                     // GET; sin conexión → carga 'error' (no tira)
//     alCambiarConexion(e: EstadoConexion): void  // al pasar a 'conectado' (desde otro estado) → cargar()
//     cambiar(usuarioId: number, pin: string): Promise<void>  // POST; éxito → aplica la respuesta; errores se tiran sin tocar el estado
//     salir(): Promise<void>                      // POST /salir; aplica la respuesta
//     alPinRequerido(): Promise<void>             // llegó un 409 pin_requerido: si ya figuraba verificado, recarga
//     fijarBloqueo(hastaMs: number): void         // epoch ms → estado.bloqueoPinHasta = new Date(hastaMs)
//   }
//   export function crearEstadoOperador(cliente: ClienteOperador): EstadoOperador
//   // y la instancia de la app (`operador`) con el cliente real de la api de sesion.svelte.ts.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { PermisosCajero } from '../lib/configuracionPanelesApi'
import type { Operador } from '../lib/operador'
import type { ClienteOperador } from '../lib/operadorApi'
import { crearEstadoOperador } from './operador.svelte'

const DUENO: Operador = { usuarioId: 1, nombre: 'Dueño', rol: 'DUENO', duenoVerificado: false }
const DUENO_OK: Operador = { ...DUENO, duenoVerificado: true }
const ANA: Operador = { usuarioId: 2, nombre: 'Ana', rol: 'CAJERO', duenoVerificado: false }

function clienteFalso(op: { obtener?: Array<Operador | Error>; cambiar?: () => Promise<Operador>; salir?: () => Promise<Operador> } = {}) {
  const respuestas = [...(op.obtener ?? [DUENO])]
  return {
    obtener: vi.fn(async (): Promise<Operador> => {
      const r = respuestas.length > 1 ? respuestas.shift() : respuestas[0]
      if (r instanceof Error) throw r
      return r!
    }),
    cambiar: vi.fn(op.cambiar ?? (async () => ANA)),
    salir: vi.fn(op.salir ?? (async () => DUENO)),
    listarUsuarios: vi.fn(),
    crear: vi.fn(),
    baja: vi.fn(),
    cambiarPin: vi.fn(),
    fijarVistaSimple: vi.fn(),
  } satisfies ClienteOperador
}

describe('operador store: permisos del Cajero (RN-21, ADR 0087)', () => {
  const DESCUENTOS: PermisosCajero = { descuentos: true, abrirCajon: false, devoluciones: false, compras: false }
  const NINGUNO: PermisosCajero = { descuentos: false, abrirCajon: false, devoluciones: false, compras: false }
  it('al cargar un Cajero lee los suyos; con el Dueño no pregunta', async () => {
    const leer = vi.fn(async () => DESCUENTOS)
    const e = crearEstadoOperador(clienteFalso({ obtener: [ANA] }), leer)
    await e.cargar()
    await vi.waitFor(() => expect(e.estado.permisos).toEqual(DESCUENTOS))
    expect(leer).toHaveBeenCalledExactlyOnceWith(2)

    const nunca = vi.fn(async () => DESCUENTOS)
    const d = crearEstadoOperador(clienteFalso({ obtener: [DUENO_OK] }), nunca)
    await d.cargar()
    expect(nunca).not.toHaveBeenCalled()
    expect(d.estado.permisos).toBeNull()
  })
  it('al cambiar de Cajero no arrastra los del anterior, ni una respuesta que llega tarde', async () => {
    let soltarAna: (p: PermisosCajero) => void = () => undefined
    const leer = vi.fn((id: number) => (id === 2 ? new Promise<PermisosCajero>((r) => (soltarAna = r)) : Promise.resolve(NINGUNO)))
    const e = crearEstadoOperador(clienteFalso({ obtener: [ANA], cambiar: async () => ({ ...ANA, usuarioId: 3, nombre: 'Beto' }) }), leer)
    await e.cargar()
    await e.cambiar(3, '4321')
    await vi.waitFor(() => expect(e.estado.permisos).toEqual(NINGUNO))
    soltarAna(DESCUENTOS)
    await Promise.resolve()
    expect(e.estado.permisos).toEqual(NINGUNO)
  })
  it('al salir (vuelve el Dueño) se olvidan', async () => {
    const e = crearEstadoOperador(clienteFalso({ obtener: [ANA] }), async () => DESCUENTOS)
    await e.cargar()
    await vi.waitFor(() => expect(e.estado.permisos).toEqual(DESCUENTOS))
    await e.salir()
    expect(e.estado.permisos).toBeNull()
  })
  it('pin_requerido con un Cajero: los olvida en el momento y los relee', async () => {
    const respuestas = [DESCUENTOS, NINGUNO]
    const e = crearEstadoOperador(clienteFalso({ obtener: [ANA] }), async () => respuestas.shift()!)
    await e.cargar()
    await vi.waitFor(() => expect(e.estado.permisos).toEqual(DESCUENTOS))
    const relectura = e.alPinRequerido()
    expect(e.estado.permisos).toBeNull()
    await relectura
    expect(e.estado.permisos).toEqual(NINGUNO)
  })
  it('si no se pueden leer, se pide el PIN como siempre', async () => {
    const respuestas: Array<() => Promise<PermisosCajero>> = [async () => DESCUENTOS, async () => Promise.reject(new Error('sin conexión'))]
    const e = crearEstadoOperador(clienteFalso({ obtener: [ANA] }), () => respuestas.shift()!())
    await e.cargar()
    await vi.waitFor(() => expect(e.estado.permisos).toEqual(DESCUENTOS))
    await e.cargar()
    await vi.waitFor(() => expect(e.estado.permisos).toBeNull())
  })
})

describe('operador store: carga (RF-32)', () => {
  it('arranca cargando y sin operador', () => {
    const e = crearEstadoOperador(clienteFalso())
    expect(e.estado.carga).toBe('cargando')
    expect(e.operador).toBeNull()
    expect(e.duenoVerificado).toBe(false)
  })
  it('cargar: guarda el operador de la caja', async () => {
    const e = crearEstadoOperador(clienteFalso({ obtener: [ANA] }))
    await e.cargar()
    expect(e.estado).toMatchObject({ carga: 'listo', usuarioId: 2, nombre: 'Ana', rol: 'CAJERO', duenoVerificado: false })
    expect(e.operador).toEqual(ANA)
  })
  it('«Dueño verificado» = rol DUENO y verificado', async () => {
    const e = crearEstadoOperador(clienteFalso({ obtener: [DUENO_OK] }))
    await e.cargar()
    expect(e.duenoVerificado).toBe(true)
  })
  it('sin conexión: carga «error» y no tira', async () => {
    const e = crearEstadoOperador(clienteFalso({ obtener: [new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0)] }))
    await expect(e.cargar()).resolves.toBeUndefined()
    expect(e.estado.carga).toBe('error')
  })
  it('al reconectar el WS (de otro estado a conectado) vuelve a pedir: un reinicio borra el «verificado»', async () => {
    const c = clienteFalso({ obtener: [DUENO_OK, DUENO] })
    const e = crearEstadoOperador(c)
    await e.cargar()
    expect(e.duenoVerificado).toBe(true)
    e.alCambiarConexion('conectado')
    e.alCambiarConexion('sin_conexion')
    e.alCambiarConexion('conectado')
    await vi.waitFor(() => expect(e.duenoVerificado).toBe(false))
    expect(c.obtener.mock.calls.length).toBeGreaterThanOrEqual(2)
  })
})

describe('operador store: cambiar y salir (HU-03, RN-21)', () => {
  it('cambiar manda usuario y PIN y aplica el operador que devuelve el backend', async () => {
    const c = clienteFalso()
    const e = crearEstadoOperador(c)
    await e.cargar()
    await e.cambiar(2, '4321')
    expect(c.cambiar).toHaveBeenCalledWith(2, '4321')
    expect(e.operador).toEqual(ANA)
  })
  it('cambiar con PIN malo: tira el ErrorApi y el operador no cambia', async () => {
    const c = clienteFalso({ cambiar: async () => { throw new ErrorApi('pin_incorrecto', 'PIN incorrecto.', 403) } })
    const e = crearEstadoOperador(c)
    await e.cargar()
    await expect(e.cambiar(2, '0000')).rejects.toMatchObject({ codigo: 'pin_incorrecto' })
    expect(e.operador).toEqual(DUENO)
  })
  it('salir: baja el «verificado» con la respuesta del backend', async () => {
    const c = clienteFalso({ obtener: [DUENO_OK], salir: async () => DUENO })
    const e = crearEstadoOperador(c)
    await e.cargar()
    await e.salir()
    expect(c.salir).toHaveBeenCalledTimes(1)
    expect(e.duenoVerificado).toBe(false)
    expect(e.operador).toEqual(DUENO)
  })
  it('salir con un Cajero operando no cambia nada', async () => {
    const e = crearEstadoOperador(clienteFalso({ obtener: [ANA], salir: async () => ANA }))
    await e.cargar()
    await e.salir()
    expect(e.operador).toEqual(ANA)
  })
})

describe('operador store: pin_requerido (plan, «Cuándo se carga»)', () => {
  it('con el Dueño figurando verificado, un 409 pin_requerido recarga (el backend lo perdió)', async () => {
    const c = clienteFalso({ obtener: [DUENO_OK, DUENO] })
    const e = crearEstadoOperador(c)
    await e.cargar()
    await e.alPinRequerido()
    expect(e.duenoVerificado).toBe(false)
    expect(c.obtener).toHaveBeenCalledTimes(2)
  })
  it('sin verificar no recarga: es el caso normal de la ventana del PIN', async () => {
    const c = clienteFalso({ obtener: [DUENO] })
    const e = crearEstadoOperador(c)
    await e.cargar()
    await e.alPinRequerido()
    expect(c.obtener).toHaveBeenCalledTimes(1)
  })
})

describe('operador store: bloqueo de PIN con la hora (RN-21, supuesto 3)', () => {
  it('arranca sin bloqueo', () => {
    expect(crearEstadoOperador(clienteFalso()).estado.bloqueoPinHasta).toBeNull()
  })
  it('fijarBloqueo guarda la hora absoluta', () => {
    const e = crearEstadoOperador(clienteFalso())
    const hasta = Date.parse('2026-12-14T15:05:00.000Z')
    e.fijarBloqueo(hasta)
    expect(e.estado.bloqueoPinHasta).toEqual(new Date(hasta))
  })
})

// Revisión F4 ronda 1: si no se puede confirmar el «verificado», se apaga (Usuarios y el modo directo, hasta recargar).
describe('operador store: «verificado» no sobrevive a un fallo (RN-21)', () => {
  it('cargar() que falla apaga duenoVerificado', async () => {
    const e = crearEstadoOperador(clienteFalso({ obtener: [DUENO_OK, new ErrorApi('sin_conexion', 'Sin conexión', 0)] }))
    await e.cargar()
    expect(e.duenoVerificado).toBe(true)
    await e.cargar()
    expect(e.estado.carga).toBe('error')
    expect(e.duenoVerificado).toBe(false)
  })
  it('pasar a sin_conexion apaga duenoVerificado; al reconectar se vuelve a pedir', async () => {
    const e = crearEstadoOperador(clienteFalso({ obtener: [DUENO_OK] }))
    e.alCambiarConexion('conectado')
    await vi.waitFor(() => expect(e.duenoVerificado).toBe(true))
    e.alCambiarConexion('sin_conexion')
    expect(e.duenoVerificado).toBe(false)
    e.alCambiarConexion('conectado')
    await vi.waitFor(() => expect(e.duenoVerificado).toBe(true))
  })
})

// ADR 0133, auditoría 2026-12-26 (E-3, N-20, N-25): el PIN del Dueño se escribe una sola vez. Cuando el backend acepta
// un pedido que llevaba el PIN, la pantalla lo sabe en el momento, sin esperar a releer el operador: si no, el guardado
// que sigue (otro panel de la misma sección) vuelve a mostrar la ventana del PIN.
describe('operador store: el PIN aceptado deja verificado en el momento (ADR 0133, RN-21)', () => {
  it('alPinAceptado: el Dueño queda verificado sin esperar la relectura, que después lo confirma', async () => {
    const c = clienteFalso({ obtener: [DUENO, DUENO_OK] })
    const e = crearEstadoOperador(c)
    await e.cargar()
    expect(e.duenoVerificado).toBe(false)
    e.alPinAceptado()
    expect(e.duenoVerificado).toBe(true)
    await vi.waitFor(() => expect(c.obtener).toHaveBeenCalledTimes(2))
    expect(e.duenoVerificado).toBe(true)
  })
  it('alPinAceptado: si la relectura dice que no quedó verificado, vale lo que dice el backend', async () => {
    const c = clienteFalso({ obtener: [DUENO] })
    const e = crearEstadoOperador(c)
    await e.cargar()
    e.alPinAceptado()
    expect(e.duenoVerificado).toBe(true)
    await vi.waitFor(() => expect(c.obtener).toHaveBeenCalledTimes(2))
    await vi.waitFor(() => expect(e.duenoVerificado).toBe(false))
  })
  it('alPinAceptado: con un Cajero operando o con el Dueño ya verificado no hace nada', async () => {
    const cajero = clienteFalso({ obtener: [ANA] })
    const e = crearEstadoOperador(cajero)
    await e.cargar()
    e.alPinAceptado()
    expect(e.duenoVerificado).toBe(false)
    expect(e.estado.duenoVerificado).toBe(false)
    expect(cajero.obtener).toHaveBeenCalledTimes(1)

    const dueno = clienteFalso({ obtener: [DUENO_OK] })
    const v = crearEstadoOperador(dueno)
    await v.cargar()
    v.alPinAceptado()
    expect(dueno.obtener).toHaveBeenCalledTimes(1)
  })
  it('alErrorConPin: el pedido falló por otra cosa, pero el PIN pudo haber sido bueno: se relee y no se da por hecho', async () => {
    const c = clienteFalso({ obtener: [DUENO, DUENO_OK] })
    const e = crearEstadoOperador(c)
    await e.cargar()
    e.alErrorConPin()
    expect(e.duenoVerificado).toBe(false)
    await vi.waitFor(() => expect(e.duenoVerificado).toBe(true))
    expect(c.obtener).toHaveBeenCalledTimes(2)
  })
  it('pasar a un Cajero con su PIN no deja «Dueño verificado» ni por un instante (revisión de seguridad)', async () => {
    // El pedido de cambio lleva `pin` (el del Cajero): la API avisa «PIN aceptado» antes de que llegue el operador nuevo.
    const vistos: boolean[] = []
    // eslint-disable-next-line prefer-const -- se usa dentro del cliente falso, que se arma antes
    let e: ReturnType<typeof crearEstadoOperador>
    const c = clienteFalso({
      obtener: [DUENO],
      cambiar: async () => {
        e.alPinAceptado()
        vistos.push(e.duenoVerificado)
        return ANA
      },
    })
    e = crearEstadoOperador(c)
    await e.cargar()
    await e.cambiar(2, '4321')
    expect(vistos).toEqual([false])
    expect(e.estado).toMatchObject({ rol: 'CAJERO', duenoVerificado: false })
    expect(c.obtener).toHaveBeenCalledTimes(1)
    // Terminado el cambio, el aviso vuelve a valer (acá no hace nada: opera un Cajero).
    e.alPinAceptado()
    expect(e.duenoVerificado).toBe(false)
  })
  it('alErrorConPin: con un Cajero operando no relee', async () => {
    const c = clienteFalso({ obtener: [ANA] })
    const e = crearEstadoOperador(c)
    await e.cargar()
    e.alErrorConPin()
    expect(c.obtener).toHaveBeenCalledTimes(1)
  })
})
