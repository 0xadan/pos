// Cliente de /api/backups (T-PC4-03 parte b; RF-25, RN-07; contrato en backend/internal/backups/adaptadores/http/rutas.go).
// Solo mapea. El PIN y el secreto de cliente viajan solo en el cuerpo del pedido: no se guardan acá ni en localStorage.
import type { Api } from './api'

export type EstadoDrive = 'DESCONECTADA' | 'CONECTADA' | 'REAUTORIZAR'
export type EstadoBackup = 'CREADO' | 'FALLIDO' | 'SIN_FRASE'
export type EstadoSubida = 'PENDIENTE' | 'SUBIENDO' | 'SUBIDO' | 'ERROR'

// --- JSON del backend (exportados para tipar las respuestas simuladas de e2e) ---

export interface ConexionDriveJSON {
  codigo_usuario: string
  url_verificacion: string
  vence_en: string
}
export type OrigenBackup = 'CIERRE_Z' | 'MANUAL' | 'ACTUALIZACION'
export interface EstadoDriveJSON {
  estado: EstadoDrive
  tiene_cliente: boolean
  conexion: ConexionDriveJSON | null
  /** Todavía no lo manda el backend (BACKEND-PENDIENTE, «Fidelidad al lienzo»). */
  espacio_usado_bytes?: number | null
}
export interface SubidaJSON {
  estado: EstadoSubida
  ultimo_error: string
  intentos: number
  proximo_intento: string | null
  subido_en: string | null
  /** Todavía no lo manda el backend. */
  progreso_pb?: number | null
}
export interface BackupJSON {
  id: number
  /** null en una copia a mano (ADR 0087). */
  turno_id: number | null
  origen?: OrigenBackup
  /** Todavía no lo manda el backend (BACKEND-PENDIENTE, «Fidelidad al lienzo»). */
  cajero_nombre?: string | null
  estado: EstadoBackup
  archivo: string
  /** false si el archivo ya no está en la PC, o si la copia no se hizo. */
  en_disco: boolean
  tamano_bytes: number
  error: string
  creado_en: string
  subida: SubidaJSON | null
}
export interface EstadoFraseJSON {
  cargada: boolean
  cargada_en: string | null
}
export interface ListaBackupsJSON {
  backups: BackupJSON[] | null
}

// --- Vista ---

export interface ConexionDrive {
  codigoUsuario: string
  urlVerificacion: string
  /** UTC, RFC 3339. */
  venceEn: string
}
export interface EstadoBackupDrive {
  estado: EstadoDrive
  tieneCliente: boolean
  conexion: ConexionDrive | null
  espacioUsadoBytes?: number | null
}
export interface SubidaBackup {
  estado: EstadoSubida
  /** Código corto de la lista cerrada del backend ('' si no hay). */
  ultimoError: string
  intentos: number
  proximoIntento: string | null
  subidoEn: string | null
  progresoPb?: number | null
}
export interface Backup {
  id: number
  turnoId: number
  origen?: OrigenBackup
  cajeroNombre?: string | null
  estado: EstadoBackup
  archivo: string
  enDisco: boolean
  tamanoBytes: number
  error: string
  creadoEn: string
  subida: SubidaBackup | null
}
export interface ClienteOAuth {
  clientId: string
  clientSecret: string
}

export interface EstadoFrase {
  cargada: boolean
  /** UTC, RFC 3339; nulo si no está cargada. */
  cargadaEn: string | null
}
export interface PedidoFrase {
  pin: string
  frase: string
  confirmacion: string
}

export interface PerdidasRestauracion {
  ventas: number
  facturas: number
  movimientosCuenta: number
}
export interface PreparacionRestauracion {
  restauracionId: string
  /** UTC, RFC 3339. */
  copiaDe: string
  perdidas: PerdidasRestauracion
  avisos: string[]
}
export interface PreparacionJSON {
  restauracion_id: string
  copia_de: string
  perdidas: { ventas: number; facturas: number; movimientos_cuenta: number }
  avisos?: string[] | null
  vence_en: string
}

export interface ClienteBackups {
  /** «Hacer una copia ahora» (ADR 0087). */
  copiarAhora(pin: string): Promise<void>
  /** «Recuperar una copia», paso 1: PIN y contraseña; dice qué se pierde. */
  prepararRestauracion(id: number, pin: string, frase: string): Promise<PreparacionRestauracion>
  /** Paso 2: el servidor se reinicia. */
  confirmarRestauracion(pin: string, restauracionId: string): Promise<void>
  /** «Ya lo probé»: apaga el aviso por 30 días. */
  registrarPrueba(pin: string): Promise<void>
  estadoDrive(): Promise<EstadoBackupDrive>
  /** Sin `cliente`, usa el ID y el secreto guardados. */
  conectar(pin: string, cliente?: ClienteOAuth): Promise<ConexionDrive>
  /** Con un Cajero operando pide el PIN del Dueño (F-036). */
  cancelarConexion(pin?: string): Promise<void>
  desconectar(pin: string): Promise<void>
  listar(limite?: number): Promise<Backup[]>
  reintentar(id: number): Promise<void>
  /** Frase del backup (T-PC6-14, RNF-04): solo el Dueño. */
  estadoFrase(): Promise<EstadoFrase>
  /** Carga o cambia la frase; pide siempre el PIN del Dueño (204). */
  cargarFrase(pedido: PedidoFrase): Promise<void>
}

export const LIMITE_BACKUPS = 10

function conexion(c: ConexionDriveJSON): ConexionDrive {
  return { codigoUsuario: c.codigo_usuario, urlVerificacion: c.url_verificacion, venceEn: c.vence_en }
}

function backup(b: BackupJSON): Backup {
  return {
    id: b.id,
    turnoId: b.turno_id as number,
    origen: b.origen,
    cajeroNombre: b.cajero_nombre,
    estado: b.estado,
    archivo: b.archivo,
    enDisco: b.en_disco,
    tamanoBytes: b.tamano_bytes,
    error: b.error,
    creadoEn: b.creado_en,
    subida:
      b.subida === null
        ? null
        : {
            estado: b.subida.estado,
            ultimoError: b.subida.ultimo_error,
            intentos: b.subida.intentos,
            proximoIntento: b.subida.proximo_intento,
            subidoEn: b.subida.subido_en,
            progresoPb: b.subida.progreso_pb,
          },
  }
}

export function crearClienteBackups(api: Api): ClienteBackups {
  return {
    async copiarAhora(pin) {
      await api.pedir('POST', '/api/backups', { pin })
    },
    async prepararRestauracion(id, pin, frase) {
      const r = await api.pedir<PreparacionJSON>('POST', `/api/backups/${id}/restaurar/preparar`, { pin, frase })
      return {
        restauracionId: r.restauracion_id,
        copiaDe: r.copia_de,
        perdidas: { ventas: r.perdidas.ventas, facturas: r.perdidas.facturas, movimientosCuenta: r.perdidas.movimientos_cuenta },
        avisos: r.avisos ?? [],
      }
    },
    async confirmarRestauracion(pin, restauracionId) {
      await api.pedir('POST', '/api/backups/restaurar/confirmar', { pin, restauracion_id: restauracionId, confirmacion: 'RECUPERAR' })
    },
    async registrarPrueba(pin) {
      await api.pedir('POST', '/api/backups/prueba-restauracion', { pin })
    },
    async estadoDrive() {
      const r = await api.pedir<EstadoDriveJSON>('GET', '/api/backups/drive')
      return { estado: r.estado, tieneCliente: r.tiene_cliente, conexion: r.conexion ? conexion(r.conexion) : null, espacioUsadoBytes: r.espacio_usado_bytes }
    },
    async conectar(pin, cliente) {
      const cuerpo = cliente === undefined ? { pin } : { pin, client_id: cliente.clientId, client_secret: cliente.clientSecret }
      return conexion(await api.pedir<ConexionDriveJSON>('POST', '/api/backups/drive/conectar', cuerpo))
    },
    async cancelarConexion(pin) {
      await api.pedir<void>('POST', '/api/backups/drive/conectar/cancelar', pin === undefined ? undefined : { pin })
    },
    async desconectar(pin) {
      await api.pedir<void>('POST', '/api/backups/drive/desconectar', { pin })
    },
    async listar(limite = LIMITE_BACKUPS) {
      const r = await api.pedir<ListaBackupsJSON>('GET', `/api/backups?limite=${limite}`)
      return (r.backups ?? []).map(backup)
    },
    async reintentar(id) {
      await api.pedir<void>('POST', `/api/backups/${id}/reintentar`)
    },
    async estadoFrase() {
      const r = await api.pedir<EstadoFraseJSON>('GET', '/api/backups/frase')
      return { cargada: r.cargada, cargadaEn: r.cargada_en }
    },
    async cargarFrase({ pin, frase, confirmacion }) {
      await api.pedir<void>('POST', '/api/backups/frase', { pin, frase, confirmacion })
    },
  }
}
