// Funciones que el lienzo 00f4 dibuja en Configuración y que el backend todavía no tiene (decisión del Dueño, 2026-12-20): el
// frontend está completo y cada llamada devuelve el error «Todavía no está disponible.» sin tocar la red.
// Cada una está explicada (artboard, endpoint propuesto) en docs/tareas/BACKEND-PENDIENTE.md.
import { ErrorApi } from './api'
import { MENSAJE_NO_DISPONIBLE } from './gestionPanelesApi'

export { MENSAJE_NO_DISPONIBLE, mensajePendiente } from './gestionPanelesApi'

function noDisponible(): never {
  throw new ErrorApi('no_disponible', MENSAJE_NO_DISPONIBLE, 501)
}

/** Quién es el usuario de la lista (ConfUsuarios): lo que el Cajero puede hacer sin pedir el PIN del Dueño. */
export interface PermisosCajero {
  descuentos: boolean
  abrirCajon: boolean
  devoluciones: boolean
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
  /** ConfComercio «Imprimir prueba»: saca un ticket de prueba por la impresora (sin abrir el cajón). */
  imprimirPrueba(): Promise<void>
  /** ConfComercio «Abrir cajón»: abre el cajón con el PIN del Dueño y queda auditado (RN-21). */
  abrirCajon(pin: string): Promise<void>
  /** ConfComercio «Probar balanza»: exporta la lista de productos y avisa si el archivo se escribió. */
  probarBalanza(): Promise<void>
  /** ConfComercio balanza «Cambiar» (tipo de balanza): elige el formato de la lista de productos. */
  cambiarTipoBalanza(): Promise<void>
  /** ConfAsistRespuesta «Armar oferta con estos»: arma un borrador de oferta con los productos de la respuesta. */
  armarOfertaConEstos(): Promise<void>
  /** ConfBackupConectada «Hacer copia ahora»: arma y sube una copia sin esperar al cierre del turno. */
  hacerCopiaAhora(): Promise<void>
  /** ConfBackupConectada «Recuperar una copia»: elige una copia de la lista y la restaura (con la contraseña de las copias). */
  recuperarCopia(): Promise<void>
}

// PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)
export function crearClienteConfiguracionPaneles(): ClienteConfiguracionPaneles {
  return {
    limiteFiado: async () => noDisponible(),
    fijarLimiteFiado: async () => noDisponible(),
    permisosCajero: async () => noDisponible(),
    fijarPermisosCajero: async () => noDisponible(),
    desbloquearCajero: async () => noDisponible(),
    imprimirPrueba: async () => noDisponible(),
    abrirCajon: async () => noDisponible(),
    probarBalanza: async () => noDisponible(),
    cambiarTipoBalanza: async () => noDisponible(),
    armarOfertaConEstos: async () => noDisponible(),
    hacerCopiaAhora: async () => noDisponible(),
    recuperarCopia: async () => noDisponible(),
  }
}
