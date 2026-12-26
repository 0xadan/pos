// Cliente de las acciones de los paneles de Configuración (permisos, cajón, impresora, balanza, fiado).
import { crearApi, type Api } from './api'

export { MENSAJE_NO_DISPONIBLE, mensajePendiente } from './gestionPanelesApi'

/** Quién es el usuario de la lista (ConfUsuarios): lo que el Cajero puede hacer sin pedir el PIN del Dueño. */
export interface PermisosCajero {
  descuentos: boolean
  abrirCajon: boolean
  devoluciones: boolean
}

/** Estado del archivo de la balanza (GET /api/balanza/plu/estado). `actualizada` null: todavía no hay archivo. */
export interface EstadoBalanza {
  archivo: string
  actualizada: string | null
  productos: number
  formato: string
}

/** Un cajero bloqueado por equivocarse de PIN (ConfUsuarios): hasta qué hora. */
export interface BloqueoCajero {
  /** «18:42». */
  hasta: string
  intentos: number
}

export interface ClienteConfiguracionPaneles {
  /** ConfFiado «Límite de deuda por cliente»: el tope que se propone a un cliente nuevo; null = sin límite. */
  limiteFiado(): Promise<number | null>
  /** ConfFiado: guarda el límite por defecto (centavos) con el PIN del Dueño. */
  fijarLimiteFiado(centavos: number | null, pin: string): Promise<void>
  /** ConfUsuarios «Permisos»: qué puede hacer el cajero sin el PIN del Dueño. */
  permisosCajero(usuarioId: number): Promise<PermisosCajero>
  /** ConfUsuarios «Permisos»: guarda los permisos del cajero. */
  fijarPermisosCajero(usuarioId: number, permisos: PermisosCajero, pin: string): Promise<void>
  /** ConfUsuarios «Desbloquear»: levanta el bloqueo de un cajero que se equivocó de PIN. */
  desbloquearCajero(usuarioId: number, pin: string): Promise<void>
  /** Vuelve a dar de alta a un cajero dado de baja, con el PIN del Dueño . Vuelve sin permisos. */
  reactivarUsuario(usuarioId: number, pin: string): Promise<void>
  /** ConfComercio «Imprimir prueba»: saca un ticket de prueba por la impresora (sin abrir el cajón). */
  imprimirPrueba(): Promise<void>
  /** ConfComercio «Abrir cajón»: abre el cajón con el PIN del Dueño y queda auditado (RN-21). `cajonPin` (2 o 5) no se guarda. */
  abrirCajon(pin: string, cajonPin?: number): Promise<void>
  /** Balanza: qué archivo hay, con cuántos productos y desde cuándo. */
  estadoBalanza(): Promise<EstadoBalanza>
  /** Balanza «Actualizar el archivo»: vuelve a escribir la lista de productos. */
  probarBalanza(): Promise<void>
}

export function crearClienteConfiguracionPaneles(api: Api = crearApi({ fetch: (...a) => fetch(...a) })): ClienteConfiguracionPaneles {
  return {
    async limiteFiado() {
      return (await api.pedir<{ limite_centavos: number | null }>('GET', '/api/configuracion/fiado/limite')).limite_centavos
    },
    async fijarLimiteFiado(centavos, pin) {
      await api.pedir<unknown>('PUT', '/api/configuracion/fiado/limite', { limite_centavos: centavos, pin })
    },
    async permisosCajero(usuarioId) {
      const r = await api.pedir<{ descuentos: boolean; abrir_cajon: boolean; devoluciones: boolean }>('GET', `/api/usuarios/${usuarioId}/permisos`)
      return { descuentos: r.descuentos, abrirCajon: r.abrir_cajon, devoluciones: r.devoluciones }
    },
    async fijarPermisosCajero(usuarioId, p, pin) {
      await api.pedir<unknown>('PUT', `/api/usuarios/${usuarioId}/permisos`, { descuentos: p.descuentos, abrir_cajon: p.abrirCajon, devoluciones: p.devoluciones, pin })
    },
    async desbloquearCajero(usuarioId, pin) {
      await api.pedir<unknown>('POST', `/api/usuarios/${usuarioId}/desbloquear`, { pin })
    },
    async reactivarUsuario(usuarioId, pin) {
      await api.pedir<unknown>('POST', `/api/usuarios/${usuarioId}/reactivar`, { pin })
    },
    async imprimirPrueba() {
      await api.pedir<unknown>('POST', '/api/impresora/prueba')
    },
    async abrirCajon(pin, cajonPin) {
      await api.pedir<unknown>('POST', '/api/impresora/cajon', { pin, cajon_pin: cajonPin })
    },
    async estadoBalanza() {
      return api.pedir<EstadoBalanza>('GET', '/api/balanza/plu/estado')
    },
    async probarBalanza() {
      await api.pedir<unknown>('POST', '/api/balanza/plu/exportar')
    },
  }
}
