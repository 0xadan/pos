// Conexión en vivo con el backend (/ws): S5 / 10.1, hueco 10, RNF-04.
// "Conectado" recién con el saludo hola. Al cortarse reintenta con espera
// creciente y, antes de reabrir, pide GET /api/sesion: si la pantalla dejó de
// estar emparejada (otra la reemplazó) no insiste más. Socket, espera y
// sesión inyectados para probar sin DOM. T-PC1-08 (a).

export type EstadoConexion = 'conectando' | 'conectado' | 'sin_conexion' | 'no_emparejado'

export interface SocketMinimo {
  onopen: ((ev: unknown) => void) | null
  onmessage: ((ev: { data: unknown }) => void) | null
  onclose: ((ev: { code: number }) => void) | null
  onerror: ((ev: unknown) => void) | null
  close(code?: number): void
}

export interface MensajeWS {
  tipo: string
  [k: string]: unknown
}

export interface OpcionesConexion {
  url: string
  crearSocket: (url: string) => SocketMinimo
  pedirSesion: () => Promise<{ emparejado: boolean }>
  espera: { siguiente(): number; reiniciar(): void }
  alEstado: (e: EstadoConexion) => void
  alMensaje?: (m: MensajeWS) => void
  /** El saludo «hola», con la versión del servidor (la usa la app del celular). */
  alSaludo?: (m: MensajeWS) => void
}

export interface Conexion {
  iniciar(): void
  detener(): void
  estado(): EstadoConexion
}

function leer(data: unknown): MensajeWS | null {
  if (typeof data !== 'string') return null
  try {
    const v: unknown = JSON.parse(data)
    if (typeof v === 'object' && v !== null && typeof (v as { tipo?: unknown }).tipo === 'string') return v as MensajeWS
  } catch {
    // no es JSON: se descarta
  }
  return null
}

export function crearConexion(op: OpcionesConexion): Conexion {
  let estado: EstadoConexion = 'conectando'
  let activo = false
  // Cada socket y cada reintento llevan su vuelta: los eventos de una vuelta
  // vieja (onclose tardío, sesión que llega tarde) se ignoran.
  let vuelta = 0
  let socket: SocketMinimo | null = null
  let temporizador: ReturnType<typeof setTimeout> | null = null

  function poner(e: EstadoConexion): void {
    if (e === estado) return
    estado = e
    op.alEstado(e)
  }

  function abrir(): void {
    const mia = ++vuelta
    const s = op.crearSocket(op.url)
    socket = s
    s.onmessage = (ev) => {
      if (mia !== vuelta) return
      const m = leer(ev.data)
      if (m === null) return
      if (m.tipo === 'hola') {
        op.espera.reiniciar()
        poner('conectado')
        op.alSaludo?.(m)
        return
      }
      op.alMensaje?.(m)
    }
    // Un error siempre viene seguido de close: el corte se cuenta una vez.
    s.onerror = () => {}
    s.onclose = () => {
      if (!activo || mia !== vuelta) return
      vuelta++
      socket = null
      poner('sin_conexion')
      programar()
    }
  }

  function programar(): void {
    const mia = vuelta
    temporizador = setTimeout(() => {
      temporizador = null
      op.pedirSesion().then(
        (s) => {
          if (!activo || mia !== vuelta) return
          if (!s.emparejado) {
            activo = false
            poner('no_emparejado')
            return
          }
          poner('conectando')
          abrir()
        },
        () => {
          if (!activo || mia !== vuelta) return
          programar()
        },
      )
    }, op.espera.siguiente())
  }

  return {
    iniciar() {
      if (activo) return
      activo = true
      poner('conectando')
      abrir()
    },
    detener() {
      activo = false
      vuelta++
      if (temporizador !== null) clearTimeout(temporizador)
      temporizador = null
      const s = socket
      socket = null
      s?.close()
    },
    estado: () => estado,
  }
}
