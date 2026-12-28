// Operador de esta caja (RF-32, RN-21, HU-03; T-PC4-02 tanda 1). El backend es la fuente de verdad: se pide al
// quedar emparejada y en cada reconexión del WS (un reinicio borra el «verificado»); cambiar y salir se
// refrescan con la respuesta. Operando el Dueño, el primer PIN bien puesto lo deja verificado (propuesta 0142):
// después de una acción con PIN se relee. Con un Cajero, ese PIN autoriza solo esa acción. Importar este módulo no hace pedidos.
import { crearClienteConfiguracionPaneles, type PermisosCajero } from '../lib/configuracionPanelesApi'
import type { Operador, RolOperador } from '../lib/operador'
import { crearClienteOperador, type ClienteOperador } from '../lib/operadorApi'
import type { EstadoConexion } from '../lib/ws'
import { api, enganches } from './sesion.svelte'

export type CargaOperador = 'cargando' | 'listo' | 'error'

export interface DatosOperador {
  usuarioId: number | null
  nombre: string
  rol: RolOperador | null
  duenoVerificado: boolean
  /** Lo que el Cajero que opera puede hacer sin el PIN del Dueño (ADR 0087); null con el Dueño o sin saberlo. */
  permisos: PermisosCajero | null
  carga: CargaOperador
  bloqueoPinHasta: Date | null
  /** 403 `sin_permiso` reciente: la caja muestra el aviso rojo (RN-21). */
  sinPermiso: boolean
}

export interface EstadoOperador {
  readonly estado: DatosOperador
  /** null mientras no cargó. */
  readonly operador: Operador | null
  /** rol DUENO y verificado. */
  readonly duenoVerificado: boolean
  cargar(): Promise<void>
  alCambiarConexion(e: EstadoConexion): void
  cambiar(usuarioId: number, pin: string): Promise<void>
  salir(): Promise<void>
  alPinRequerido(): Promise<void>
  /** El backend aceptó un pedido que llevaba el PIN: el Dueño queda verificado ya, y se confirma releyendo (ADR 0133). */
  alPinAceptado(): void
  /**
   * Un pedido con PIN falló por otra cosa: el PIN pudo ser bueno; se relee el operador sin darlo por hecho. Quien abre
   * enseguida otra ventana con PIN espera la promesa, para no volver a pedirlo.
   */
  alErrorConPin(): Promise<void>
  fijarBloqueo(hastaMs: number): void
  avisarSinPermiso(): void
  cerrarSinPermiso(): void
}

export function crearEstadoOperador(
  cliente: ClienteOperador,
  leerPermisos: (usuarioId: number) => Promise<PermisosCajero | null> = async () => null,
): EstadoOperador {
  const estado = $state<DatosOperador>({ usuarioId: null, nombre: '', rol: null, duenoVerificado: false, permisos: null, carga: 'cargando', bloqueoPinHasta: null, sinPermiso: false })
  // Solo la última lectura pedida se aplica.
  let lectura = 0
  let lecturaPermisos = 0
  let conexionPrevia: EstadoConexion | null = null
  // Con un cambio de operador o un «Salir» en curso, el PIN que viaja no es una verificación del Dueño.
  let cambiando = 0

  const operador = $derived<Operador | null>(
    estado.usuarioId !== null && estado.rol !== null
      ? { usuarioId: estado.usuarioId, nombre: estado.nombre, rol: estado.rol, duenoVerificado: estado.duenoVerificado }
      : null,
  )
  const duenoVerificado = $derived(estado.rol === 'DUENO' && estado.duenoVerificado)

  async function leerPermisosDe(usuarioId: number): Promise<void> {
    const mia = ++lecturaPermisos
    let permisos: PermisosCajero | null
    try {
      permisos = await leerPermisos(usuarioId)
    } catch {
      permisos = null
    }
    if (mia === lecturaPermisos) estado.permisos = permisos
  }

  function aplicar(o: Operador): void {
    if (o.rol !== 'CAJERO' || o.usuarioId !== estado.usuarioId) {
      lecturaPermisos++
      estado.permisos = null
    }
    if (o.rol === 'CAJERO') void leerPermisosDe(o.usuarioId)
    estado.usuarioId = o.usuarioId
    estado.nombre = o.nombre
    estado.rol = o.rol
    estado.duenoVerificado = o.duenoVerificado
    estado.carga = 'listo'
  }

  async function cargar(): Promise<void> {
    const mia = ++lectura
    try {
      const o = await cliente.obtener()
      if (mia === lectura) aplicar(o)
    } catch {
      if (mia === lectura) {
        estado.carga = 'error'
        // Sin poder confirmarlo no se sigue creyendo verificado (RN-21).
        estado.duenoVerificado = false
      }
    }
  }

  return {
    get estado() {
      return estado
    },
    get operador() {
      return operador
    },
    get duenoVerificado() {
      return duenoVerificado
    },
    cargar,
    alCambiarConexion(e) {
      const previa = conexionPrevia
      conexionPrevia = e
      if (e !== 'conectado') estado.duenoVerificado = false
      else if (previa !== 'conectado') void cargar()
    },
    async cambiar(usuarioId, pin) {
      cambiando++
      try {
        const o = await cliente.cambiar(usuarioId, pin)
        lectura++
        aplicar(o)
        estado.sinPermiso = false
      } finally {
        cambiando--
      }
    },
    async salir() {
      cambiando++
      try {
        const o = await cliente.salir()
        lectura++
        aplicar(o)
      } finally {
        cambiando--
      }
    },
    async alPinRequerido() {
      if (duenoVerificado) await cargar()
      else if (estado.rol === 'CAJERO' && estado.usuarioId !== null) {
        // El Dueño pudo sacarle el permiso con la caja abierta: hasta releerlo, se pide el PIN.
        estado.permisos = null
        await leerPermisosDe(estado.usuarioId)
      }
    },
    alPinAceptado() {
      // Al pasar a un Cajero viaja el PIN del Cajero, y la respuesta trae al operador nuevo: ahí no se marca nada.
      if (cambiando > 0 || estado.rol !== 'DUENO' || estado.duenoVerificado) return
      // Se marca en el momento: el guardado que sigue (otro panel de la misma sección) no tiene que volver a mostrar la
      // ventana del PIN mientras llega la relectura. Si el backend dijera otra cosa, la relectura lo corrige, y un
      // pedido sin PIN que lo necesite vuelve con `pin_requerido` y abre la ventana.
      estado.duenoVerificado = true
      void cargar()
    },
    async alErrorConPin() {
      if (estado.rol === 'DUENO' && !estado.duenoVerificado) await cargar()
    },
    avisarSinPermiso() {
      estado.sinPermiso = true
    },
    cerrarSinPermiso() {
      estado.sinPermiso = false
    },
    fijarBloqueo(hastaMs) {
      // eslint-disable-next-line svelte/prefer-svelte-reactivity -- valor guardado, no se muta
      estado.bloqueoPinHasta = new Date(hastaMs)
    },
  }
}

/** Instancia de la app, con la api de la sesión. */
export const operador = crearEstadoOperador(crearClienteOperador(api), crearClienteConfiguracionPaneles(api).permisosCajero)
enganches.alBloqueoPin = (seg) => operador.fijarBloqueo(Date.now() + seg * 1000)
enganches.alSinPermiso = () => operador.avisarSinPermiso()
enganches.alPinAceptado = () => operador.alPinAceptado()
enganches.alErrorConPin = () => void operador.alErrorConPin()
