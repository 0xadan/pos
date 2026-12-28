// Cliente HTTP del operador y de los usuarios (RF-32, RN-21, HU-03; T-PC4-02 tanda 1). El backend es la fuente de
// verdad: acá solo se arman los pedidos y se pasa a camelCase.
import type { Api } from './api'
import type { Operador, RolOperador } from './operador'

export interface UsuarioLista {
  id: number
  nombre: string
  rol: RolOperador
  /** ISO UTC; null si no está bloqueado. */
  bloqueadoHasta: string | null
  /** Solo si el backend los manda (BACKEND-PENDIENTE, «Fidelidad al lienzo»): de baja e ingreso. */
  activo?: boolean
  ultimoIngreso?: string
}

export interface ClienteOperador {
  obtener(): Promise<Operador>
  cambiar(usuarioId: number, pin: string): Promise<Operador>
  salir(): Promise<Operador>
  /** `incluirBajas`: también los dados de baja (solo Configuración; la caja elige de los activos). */
  listarUsuarios(incluirBajas?: boolean): Promise<UsuarioLista[]>
  crear(nombre: string, pinCajero: string, pin: string): Promise<UsuarioLista>
  baja(id: number, pin: string): Promise<void>
  cambiarPin(id: number, pinNuevo: string, pin: string): Promise<void>
}

interface OperadorDto {
  usuario_id: number
  nombre: string
  rol: RolOperador
  dueno_verificado: boolean
}
interface UsuarioDto {
  id: number
  nombre: string
  rol: RolOperador
  bloqueado_hasta: string | null
  activo?: boolean
  ultimo_ingreso?: string | null
}

const aOperador = (d: { operador: OperadorDto }): Operador => ({
  usuarioId: d.operador.usuario_id,
  nombre: d.operador.nombre,
  rol: d.operador.rol,
  duenoVerificado: d.operador.dueno_verificado,
})
const aUsuario = (u: UsuarioDto): UsuarioLista => ({
  id: u.id,
  nombre: u.nombre,
  rol: u.rol,
  bloqueadoHasta: u.bloqueado_hasta ?? null,
  ...(u.activo === false ? { activo: false } : {}),
  ...(u.ultimo_ingreso ? { ultimoIngreso: u.ultimo_ingreso } : {}),
})

export function crearClienteOperador(api: Api): ClienteOperador {
  return {
    async obtener() {
      return aOperador(await api.pedir<{ operador: OperadorDto }>('GET', '/api/operador'))
    },
    async cambiar(usuarioId, pin) {
      return aOperador(await api.pedir<{ operador: OperadorDto }>('POST', '/api/operador', { usuario_id: usuarioId, pin }))
    },
    async salir() {
      return aOperador(await api.pedir<{ operador: OperadorDto }>('POST', '/api/operador/salir'))
    },
    async listarUsuarios(incluirBajas) {
      const r = await api.pedir<{ usuarios: UsuarioDto[] }>('GET', incluirBajas ? '/api/usuarios?incluir_bajas=1' : '/api/usuarios')
      return r.usuarios.map(aUsuario)
    },
    async crear(nombre, pinCajero, pin) {
      const r = await api.pedir<{ usuario: UsuarioDto }>('POST', '/api/usuarios', { nombre, pin_cajero: pinCajero, pin })
      return aUsuario(r.usuario)
    },
    async baja(id, pin) {
      await api.pedir<void>('POST', `/api/usuarios/${id}/baja`, { pin })
    },
    async cambiarPin(id, pinNuevo, pin) {
      await api.pedir<void>('POST', `/api/usuarios/${id}/pin`, { pin_nuevo: pinNuevo, pin })
    },
  }
}
