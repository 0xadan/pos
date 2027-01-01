// Sección Backup de Configuración (T-PC4-03 parte b; RF-25, RN-07, CP-19): lógica pura, sin DOM.
// Textos de docs/tareas/T-PC4-03/diseno.md (decisiones 5 a 7 y del Dueño). Fechas en Buenos Aires.
import { ErrorApi, MENSAJE_GENERICO } from './api'
import type { EstadoFrase, Backup, ConexionDrive } from './backupsApi'
import { fechaDM, horaAR as hora } from './fechaAR'

/** Motivos de `ultimo_error` (lista cerrada del backend: dominio.ErroresCortos). */
export const MOTIVOS_SUBIDA: Readonly<Record<string, string>> = {
  sin_red: 'Sin internet',
  limite: 'Google pide esperar',
  servidor: 'Google no responde',
  drive_lleno: 'Drive lleno',
  archivo_faltante: 'Falta el archivo en esta PC',
  archivo_alterado: 'El archivo cambió',
  rechazado: 'Google lo rechazó',
}

/** '' sin error; un código que no está en la lista se muestra como rechazo (nunca el texto crudo). */
export function motivoSubida(codigo: string): string {
  if (codigo === '') return ''
  return MOTIVOS_SUBIDA[codigo] ?? MOTIVOS_SUBIDA.rechazado
}


/** HH:MM en Buenos Aires. */
export function horaAR(iso: string): string {
  return hora(new Date(iso))
}

/** Título de la fila: «14/12 21:40». */
export function fechaHoraFila(iso: string): string {
  return `${fechaDM(new Date(iso))} ${horaAR(iso)}`
}

/** «google.com/device» (sin protocolo, sin www. y sin la barra final). */
export function urlSinWww(url: string): string {
  return url.replace(/^https?:\/\//, '').replace(/^www\./, '').replace(/\/+$/, '')
}

export function vencido(c: ConexionDrive, ahora: Date): boolean {
  return ahora.getTime() >= Date.parse(c.venceEn)
}

/** Sondear `GET /api/backups/drive` solo con un código vigente. */
export function debeSondearDrive(c: ConexionDrive | null, ahora: Date): boolean {
  return c !== null && !vencido(c, ahora)
}

/** Sondear la lista solo mientras alguna fila está por subir o subiendo. */
export function debeSondearLista(backups: readonly Backup[]): boolean {
  return backups.some((b) => b.subida?.estado === 'PENDIENTE' || b.subida?.estado === 'SUBIENDO')
}

export const TEXTO_NO_CARGA = 'No se pudieron cargar las copias.'
export const MOTIVO_PIN_CONECTAR = { para: '', que: 'Conectar Google Drive' } as const
export const MOTIVO_PIN_DESCONECTAR = { para: '', que: 'Desconectar Google Drive' } as const
/** Sondeos a la API local (127.0.0.1). */
export const SONDEO_DRIVE_MS = 3000
export const SONDEO_LISTA_MS = 5000

/** Aviso de una línea al conectar: «<b>No hay internet.</b> Probá de nuevo.». */
export function partirAviso(mensaje: string): { negrita: string; resto: string } {
  const i = mensaje.indexOf('. ')
  return i < 0 ? { negrita: mensaje, resto: '' } : { negrita: mensaje.slice(0, i + 1), resto: mensaje.slice(i + 2) }
}

export const TEXTO_FALTAN_DATOS = 'Pegá el ID y el secreto de cliente de Google.'

/** Códigos de conectar que van debajo de los campos de Google (si están a la vista). */
/** La copia no se hizo porque falta la contraseña de las copias (o no se puede leer). */
export function faltaContrasena(e: unknown): boolean {
  return e instanceof ErrorApi && e.codigo === 'falta_frase'
}

export function esErrorDeDatos(e: unknown): boolean {
  return e instanceof ErrorApi && (e.codigo === 'cliente_rechazado' || e.codigo === 'datos_invalidos')
}

/**
 * Texto de un error al conectar: el del contrato, salvo `datos_invalidos`, que trae «client_id» y «client_secret»
 * (jerga) y se dice con los nombres de la pantalla.
 */
export function textoErrorConectar(e: unknown): string {
  if (!(e instanceof ErrorApi)) return MENSAJE_GENERICO
  return e.codigo === 'datos_invalidos' ? TEXTO_FALTAN_DATOS : e.message
}

/** El «Estado» de una copia que no llegó a guardarse; la falta de contraseña ya se dice arriba (propuesta 0160). */
export function textoCopiaNoHecha(estado: 'SIN_FRASE' | 'FALLIDO', error: string): string {
  if (estado === 'SIN_FRASE') return 'No se armó'
  return esErrorDeDisco(error) ? 'No se guardó: disco lleno' : 'No se guardó'
}

/**
 * El «Estado» de una copia que se hizo pero cuyo archivo ya no está en la PC; null si no es el caso. Sin el archivo no se
 * puede recuperar desde la pantalla ni reintentar la subida; si llegó a Drive, sigue ahí.
 */
export function textoYaNoEsta(b: Backup): string | null {
  if (b.estado !== 'CREADO' || b.enDisco || b.subida?.estado === 'SUBIENDO') return null
  return b.subida?.estado === 'SUBIDO' ? 'Ya no está en la PC. Subida a Google Drive' : 'Ya no está en la PC'
}

export function esErrorDeDisco(error: string): boolean {
  return /disco|space|ENOSPC/i.test(error)
}

/** «Conectar con Google Drive» deja el azul para «Cargar contraseña» mientras falte. */
export function varianteConectar(frase: EstadoFrase | null | undefined): 'principal' | 'secundario' {
  return frase?.cargada === false ? 'secundario' : 'principal'
}

/** El código que se muestra al entrar a la sección con un «conectar» a medio autorizar: solo si opera el Dueño (F-036). */
export function ventanaDeEspera(c: ConexionDrive | null, esDueno: boolean): ConexionDrive | null {
  return esDueno && c?.codigoUsuario ? c : null
}

/**
 * Qué código queda en pantalla después de un sondeo; null = venció. A un Cajero el backend le repite la conexión sin el
 * código (F-036): se sigue esperando con el que ya está.
 */
export function conexionTrasSondeo(actual: ConexionDrive, recibida: ConexionDrive | null): ConexionDrive | null {
  return recibida?.codigoUsuario === '' ? actual : recibida
}

export interface CancelarEspera {
  esDueno: boolean
  /** Sin código vigente no hay nada que cancelar. */
  caducado: boolean
  cancelar: (pin?: string) => Promise<void>
  pedirPin: (accion: (pin: string) => Promise<unknown>, motivo: { para: string; que: string }) => Promise<boolean>
}

export const MOTIVO_PIN_CANCELAR = { para: '', que: 'Cancelar la conexión con Google Drive' } as const

/** «Cancelar» y Esc (F-036): con un Cajero piden el PIN del Dueño, y si no se cancela la ventana sigue abierta. */
export async function cancelarEspera(d: CancelarEspera): Promise<{ cerrar: boolean; error: string }> {
  if (d.esDueno) {
    try {
      await d.cancelar()
    } catch {
      // El backend descarta solo el código vencido; cerrar igual.
    }
    return { cerrar: true, error: '' }
  }
  if (d.caducado) return { cerrar: true, error: '' }
  try {
    return { cerrar: await d.pedirPin((pin) => d.cancelar(pin), MOTIVO_PIN_CANCELAR), error: '' }
  } catch (e) {
    return { cerrar: false, error: e instanceof ErrorApi ? e.message : MENSAJE_GENERICO }
  }
}
