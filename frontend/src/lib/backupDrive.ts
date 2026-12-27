// Sección Backup de Configuración (T-PC4-03 parte b; RF-25, RN-07, CP-19): lógica pura, sin DOM.
// Textos de docs/tareas/T-PC4-03/diseno.md (decisiones 5 a 7 y del Dueño). Fechas en Buenos Aires.
import { ErrorApi, MENSAJE_GENERICO } from './api'
import type { EstadoFrase, Backup, ConexionDrive, EstadoDrive } from './backupsApi'

export type TonoBackup = 'exito' | 'info' | 'aviso' | 'error' | 'neutra'
export interface InsigniaBackup {
  tono: TonoBackup
  texto: string
}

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

export function insigniaBackup(b: Backup): InsigniaBackup {
  if (b.estado !== 'CREADO') return { tono: 'error', texto: '✕ Sin backup' }
  switch (b.subida?.estado) {
    case undefined:
      return { tono: 'neutra', texto: 'Solo en esta PC' }
    case 'SUBIENDO':
      return { tono: 'info', texto: '… Subiendo' }
    case 'PENDIENTE':
      return { tono: 'aviso', texto: '! Pendiente' }
    case 'ERROR':
      return { tono: 'error', texto: '✕ No se guardó' }
    case 'SUBIDO':
      return { tono: 'exito', texto: '✓ Subido' }
  }
}

const ZONA = 'America/Argentina/Buenos_Aires'
const formatoHora = new Intl.DateTimeFormat('es-AR', { timeZone: ZONA, hour: '2-digit', minute: '2-digit', hour12: false })
const formatoDia = new Intl.DateTimeFormat('es-AR', { timeZone: ZONA, day: '2-digit', month: '2-digit' })

/** HH:MM en Buenos Aires. */
export function horaAR(iso: string): string {
  return formatoHora.format(new Date(iso))
}

/** Título de la fila: «14/12 21:40». */
export function fechaHoraFila(iso: string): string {
  return `${formatoDia.format(new Date(iso))} ${horaAR(iso)}`
}

/** «3,2 MB» (MiB, una decimal, aritmética entera; nunca menos de 0,1). */
export function tamanoMB(bytes: number): string {
  const decimas = Math.max(1, Math.round((bytes * 10) / 1_048_576))
  return `${Math.floor(decimas / 10)},${decimas % 10} MB`
}

/**
 * Segunda línea de la fila: «Turno 214 · 3,2 MB» y un dato solo si lo hay. Pendiente: «vuelve a probar 21:52» si el
 * próximo intento es a futuro. Falló: el motivo va aparte (rojo oscuro). FALLIDO: «No se pudo crear». SIN_FRASE: solo el turno.
 */
export function segundaLinea(b: Backup, ahora: Date): { texto: string; motivo: string } {
  const turno = `Turno ${b.turnoId}`
  if (b.estado === 'FALLIDO') return { texto: `${turno} · No se pudo crear`, motivo: '' }
  if (b.estado === 'SIN_FRASE') return { texto: turno, motivo: '' }
  const base = `${turno} · ${tamanoMB(b.tamanoBytes)}`
  const s = b.subida
  if (s?.estado === 'PENDIENTE' && s.proximoIntento !== null && Date.parse(s.proximoIntento) > ahora.getTime()) {
    return { texto: `${base} · vuelve a probar ${horaAR(s.proximoIntento)}`, motivo: '' }
  }
  if (s?.estado === 'ERROR') return { texto: base, motivo: motivoSubida(s.ultimoError) }
  return { texto: base, motivo: '' }
}

/** «google.com/device» (sin protocolo, sin www. y sin la barra final). */
export function urlSinWww(url: string): string {
  return url.replace(/^https?:\/\//, '').replace(/^www\./, '').replace(/\/+$/, '')
}

export function venceTexto(c: ConexionDrive): string {
  return `Vence ${horaAR(c.venceEn)}`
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

export function tarjetaDrive(estado: EstadoDrive): { insignia: InsigniaBackup; subtitulo: string } {
  switch (estado) {
    case 'CONECTADA':
      return { insignia: { tono: 'exito', texto: '✓ Conectada' }, subtitulo: 'Carpeta POS Backups' }
    case 'REAUTORIZAR':
      return { insignia: { tono: 'aviso', texto: '! Hay que volver a conectar' }, subtitulo: '' }
    default:
      return { insignia: { tono: 'neutra', texto: 'Desconectada' }, subtitulo: '' }
  }
}

export const TEXTO_VENCIDO = 'El código venció. Probá de nuevo.'
export const TEXTO_NO_CARGA = 'No se pudo cargar el backup.'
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

export function esErrorDeDisco(error: string): boolean {
  return /disco|space|ENOSPC/i.test(error)
}

/** «Conectar con Google Drive» deja el azul para «Cargar contraseña» mientras falte. */
export function varianteConectar(frase: EstadoFrase | null | undefined): 'principal' | 'secundario' {
  return frase?.cargada === false ? 'secundario' : 'principal'
}
