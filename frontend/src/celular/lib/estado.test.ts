// T-AND1-01 tanda 4. RF-23 RF-26 CP-103 CP-104: qué pantalla muestra la app del celular (láminas 04c). Lo guardado en el
// celular se borra solo con la baja; sin conexión no se borra nada.
//
// Contrato (frontend/src/celular/lib/estado.ts):
//   crearEstado({ almacen, instalada }) → { vista(), alSesion(s), alFallo(e: ErrorApi), alVincular(nombre),
//     alDejarInstalar(), alVincularDeNuevo(), alEntrar(operador), alSalir(), alVencer() }
//   vista() = { pantalla, franja: 'conectado' | 'sin_red', nombre, operador, persona }
//   pantalla: 'cargando' | 'vincular' | 'instalar' | 'quien_sos' | 'pin' | 'secciones' | 'sin_conexion' | 'dado_de_baja'
//   Del Dueño se recuerda solo quién es (para «Poné tu PIN de nuevo»), nunca su llave ni su PIN.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from '../../lib/api'
import { crearEstado } from './estado'

const SIN_CONEXION = new ErrorApi('sin_conexion', 'Sin conexión con el local.', 0)
const NO_VINCULADO = new ErrorApi('celular_no_vinculado', 'Este celular no está vinculado. Pedile un código al Dueño.', 401)
const DUENO = { usuarioId: 1, nombre: 'Adán', rol: 'DUENO' as const }
const CAJERA = { usuarioId: 2, nombre: 'Marta', rol: 'CAJERO' as const }

function almacenFalso() {
  const datos = new Map<string, string>()
  return {
    datos,
    getItem: (k: string) => datos.get(k) ?? null,
    setItem: (k: string, v: string) => void datos.set(k, v),
    removeItem: (k: string) => void datos.delete(k),
  }
}

const nuevo = (almacen = almacenFalso(), instalada = true) => ({ almacen, e: crearEstado({ almacen, instalada }) })
const sesion = (operador: typeof DUENO | typeof CAJERA | null) => ({ nombre: 'Celular de Marta', operador })

describe('al abrir', () => {
  it('arranca cargando', () => {
    expect(nuevo().e.vista().pantalla).toBe('cargando')
  })

  it('nunca vinculado: el 401 lleva a vincular, no a «dado de baja»', () => {
    const { e } = nuevo()
    e.alFallo(NO_VINCULADO)
    expect(e.vista().pantalla).toBe('vincular')
  })

  it('con la PC apagada: «sin conexión», y entra sola cuando vuelve', () => {
    const { e } = nuevo()
    e.alFallo(SIN_CONEXION)
    expect(e.vista().pantalla).toBe('sin_conexion')
    e.alSesion(sesion(CAJERA))
    expect(e.vista()).toMatchObject({ pantalla: 'secciones', franja: 'conectado', operador: CAJERA, nombre: 'Celular de Marta' })
  })

  it('vinculado y sin operador: «¿Quién sos?»', () => {
    const { e } = nuevo()
    e.alSesion(sesion(null))
    expect(e.vista().pantalla).toBe('quien_sos')
  })
})

describe('vincular e instalar', () => {
  it('después de vincular ofrece instalar, y «Ahora no» sigue a «¿Quién sos?»', () => {
    const { e } = nuevo(almacenFalso(), false)
    e.alFallo(NO_VINCULADO)
    e.alVincular('Celular de Marta')
    expect(e.vista()).toMatchObject({ pantalla: 'instalar', nombre: 'Celular de Marta' })
    e.alDejarInstalar()
    expect(e.vista().pantalla).toBe('quien_sos')
  })

  it('ya instalada: esa pantalla no aparece', () => {
    const { e } = nuevo()
    e.alVincular('Celular de Marta')
    expect(e.vista().pantalla).toBe('quien_sos')
  })
})

describe('ya adentro', () => {
  it('se corta la conexión: sigue en la sección, con la franja, y vuelve sola', () => {
    const { e, almacen } = nuevo()
    e.alSesion(sesion(CAJERA))
    const antes = [...almacen.datos]
    e.alFallo(SIN_CONEXION)
    expect(e.vista()).toMatchObject({ pantalla: 'secciones', franja: 'sin_red', operador: CAJERA })
    expect([...almacen.datos]).toEqual(antes)
    e.alSesion(sesion(CAJERA))
    expect(e.vista().franja).toBe('conectado')
  })

  it('un error que no es baja ni corte no borra ni cambia de pantalla', () => {
    const { e, almacen } = nuevo()
    e.alSesion(sesion(CAJERA))
    const antes = [...almacen.datos]
    e.alFallo(new ErrorApi('interno', 'x', 500))
    expect(e.vista().pantalla).toBe('secciones')
    expect([...almacen.datos]).toEqual(antes)
  })

  it('CP-104 baja: borra lo del celular y muestra «dado de baja», también si llegan dos 401', () => {
    const { e, almacen } = nuevo()
    e.alSesion(sesion(null))
    e.alEntrar(DUENO)
    e.alFallo(NO_VINCULADO)
    e.alFallo(NO_VINCULADO)
    expect(e.vista()).toMatchObject({ pantalla: 'dado_de_baja', operador: null, persona: null, nombre: null })
    expect(almacen.datos.size).toBe(0)
    e.alVincularDeNuevo()
    expect(e.vista().pantalla).toBe('vincular')
  })

  it('CP-104: dado de baja mientras la app estaba cerrada', () => {
    const almacen = almacenFalso()
    nuevo(almacen).e.alSesion(sesion(CAJERA))
    const { e } = nuevo(almacen)
    e.alFallo(NO_VINCULADO)
    expect(e.vista().pantalla).toBe('dado_de_baja')
  })
})

describe('el Dueño vuelve a poner el PIN (RF-26)', () => {
  it('a los 15 minutos sin uso: «Poné tu PIN de nuevo»; al Cajero no lo toca', () => {
    const d = nuevo().e
    d.alSesion(sesion(null))
    d.alEntrar(DUENO)
    d.alVencer()
    expect(d.vista()).toMatchObject({ pantalla: 'pin', operador: null, persona: { usuarioId: 1, nombre: 'Adán' } })
    const c = nuevo().e
    c.alSesion(sesion(null))
    c.alEntrar(CAJERA)
    c.alVencer()
    expect(c.vista()).toMatchObject({ pantalla: 'secciones', operador: CAJERA })
  })

  it('al cerrar la app y reabrir: pide su PIN, sin guardar llave ni PIN', () => {
    const almacen = almacenFalso()
    const antes = nuevo(almacen).e
    antes.alSesion(sesion(null))
    antes.alEntrar(DUENO)
    expect([...almacen.datos.values()].join()).not.toMatch(/llave|pin/i)
    const { e } = nuevo(almacen)
    e.alSesion(sesion(null))
    expect(e.vista()).toMatchObject({ pantalla: 'pin', persona: { usuarioId: 1, nombre: 'Adán' } })
  })

  it('«Cambiar de persona» lo olvida', () => {
    const almacen = almacenFalso()
    const antes = nuevo(almacen).e
    antes.alSesion(sesion(null))
    antes.alEntrar(DUENO)
    antes.alSalir()
    expect(antes.vista()).toMatchObject({ pantalla: 'quien_sos', operador: null, persona: null })
    const { e } = nuevo(almacen)
    e.alSesion(sesion(null))
    expect(e.vista().pantalla).toBe('quien_sos')
  })

  it('después entra un Cajero: ya no se pide el PIN del Dueño', () => {
    const almacen = almacenFalso()
    const antes = nuevo(almacen).e
    antes.alSesion(sesion(null))
    antes.alEntrar(DUENO)
    antes.alEntrar(CAJERA)
    const { e } = nuevo(almacen)
    e.alSesion(sesion(null))
    expect(e.vista().pantalla).toBe('quien_sos')
  })
})
