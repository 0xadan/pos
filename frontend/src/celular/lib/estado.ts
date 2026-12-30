// Qué pantalla muestra la app del celular (RF-23, RF-26, CP-104; láminas 04c).
// En el celular se guarda el nombre, cuándo se vinculó y, si entró el Dueño, quién es (para pedirle de nuevo el PIN).
// Nunca la llave ni el PIN. Se borra solo con la baja.
import type { ErrorApi } from '../../lib/api'
import type { Operador, Sesion } from './apiCelular'

export type Pantalla = 'cargando' | 'vincular' | 'instalar' | 'quien_sos' | 'pin' | 'secciones' | 'sin_conexion' | 'dado_de_baja'

export interface Vista {
  pantalla: Pantalla
  franja: 'conectado' | 'sin_red'
  nombre: string | null
  operador: Operador | null
  /** A quién se le pide el PIN de nuevo (pantalla 'pin'). */
  persona: Operador | null
  /** Fecha ISO en que se vinculó, si se vinculó desde esta app. */
  vinculado: string | null
}

export interface Almacen {
  getItem(clave: string): string | null
  setItem(clave: string, valor: string): void
  removeItem(clave: string): void
}

interface Guardado {
  nombre: string
  vinculado?: string
  dueno?: Operador
}

const CLAVE = 'pos.celular'

export function crearEstado(op: { almacen: Almacen; instalada: boolean }) {
  const leer = (): Guardado | null => {
    try {
      const t = op.almacen.getItem(CLAVE)
      return t === null ? null : (JSON.parse(t) as Guardado)
    } catch {
      return null
    }
  }
  const guardar = (g: Guardado) => {
    try {
      op.almacen.setItem(CLAVE, JSON.stringify(g))
    } catch {
      // sin almacenamiento: la app anda igual, pero no recuerda
    }
  }

  let guardado = leer()
  let v: Vista = {
    pantalla: 'cargando',
    franja: 'conectado',
    nombre: guardado?.nombre ?? null,
    operador: null,
    persona: null,
    vinculado: guardado?.vinculado ?? null,
  }

  const recordar = (nombre: string, dueno: Operador | null) => {
    guardado = { nombre }
    if (v.vinculado !== null) guardado.vinculado = v.vinculado
    if (dueno !== null) guardado.dueno = dueno
    guardar(guardado)
  }

  const entrar = (operador: Operador) => {
    v = { ...v, pantalla: 'secciones', operador, persona: null }
    recordar(v.nombre ?? '', operador.rol === 'DUENO' ? operador : null)
  }

  return {
    vista: (): Vista => v,
    /** El último que entró con PIN fue el Dueño y nadie eligió otro nombre después (RF-95). */
    esDelDueno: (): boolean => guardado?.dueno !== undefined,

    dueno: (): Operador | null => guardado?.dueno ?? null,

    alSesion(s: Sesion): void {
      v = { ...v, franja: 'conectado', nombre: s.nombre }
      if (s.operador !== null) return entrar(s.operador)
      recordar(s.nombre, guardado?.dueno ?? null)
      v = { ...v, operador: null }
      if (v.pantalla === 'instalar') return
      const dueno = guardado?.dueno
      if (dueno) v = { ...v, pantalla: 'pin', persona: dueno }
      else v = { ...v, pantalla: 'quien_sos', persona: null }
    },

    alFallo(e: ErrorApi): void {
      if (e.codigo === 'celular_no_vinculado') {
        if (v.pantalla === 'dado_de_baja') return
        const estaba = guardado !== null || v.nombre !== null
        guardado = null
        try {
          op.almacen.removeItem(CLAVE)
        } catch {
          // sin almacenamiento no hay nada que borrar
        }
        v = { pantalla: estaba ? 'dado_de_baja' : 'vincular', franja: 'conectado', nombre: null, operador: null, persona: null, vinculado: null }
        return
      }
      if (v.pantalla === 'cargando') v = { ...v, pantalla: 'sin_conexion', franja: 'sin_red' }
      else if (e.codigo === 'sin_conexion') v = { ...v, franja: 'sin_red' }
    },

    alVincular(nombre: string): void {
      v = { ...v, pantalla: op.instalada ? 'quien_sos' : 'instalar', franja: 'conectado', nombre, operador: null, persona: null, vinculado: new Date().toISOString() }
      recordar(nombre, null)
    },

    alDejarInstalar(): void {
      v = { ...v, pantalla: 'quien_sos' }
    },

    alVincularDeNuevo(): void {
      v = { ...v, pantalla: 'vincular' }
    },

    alEntrar: entrar,

    alSalir(): void {
      v = { ...v, pantalla: 'quien_sos', operador: null, persona: null }
      recordar(v.nombre ?? '', null)
    },

    /** 15 minutos sin uso: solo al Dueño. */
    alVencer(): void {
      if (v.operador?.rol !== 'DUENO') return
      v = { ...v, pantalla: 'pin', persona: v.operador, operador: null }
    },
  }
}
