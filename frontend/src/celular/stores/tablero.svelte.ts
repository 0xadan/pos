// Lo último que vio el Dueño (RF-79). Vive en memoria: las ventas y la ganancia no quedan guardadas en el teléfono.
import { ErrorApi, type Api } from '../../lib/api'
import { textoFallo } from '../lib/avisos'
import { contestoTodo, horaDelCelular, pedirGanancia, pedirResolver, pedirTablero, type Resolver, type Tablero } from '../lib/tableroCelular'

export function crearTablero(api: Api, ahora: () => Date = horaDelCelular) {
  let dia = $state.raw<Tablero | null>(null)
  let visto = $state.raw<Date | null>(null)
  // Cuándo se miró por última vez, haya contestado o no: dice si lo visto es de hoy.
  let mirado = $state.raw<Date>(ahora())
  let ganancia = $state.raw<{ centavos: number; sinCosto: number } | null>(null)
  let resolver = $state.raw<Partial<Resolver> | null>(null)
  let error = $state<string | null>(null)
  let sinRed = $state(false)
  let cargando = $state(false)
  // Lo que contesta tarde, después de que entró otra persona o de pedir de nuevo, no se usa.
  let vuelta = 0

  /** Si se leyó un día nuevo. */
  async function cargarDia(v: number): Promise<boolean> {
    mirado = ahora()
    try {
      const t = await pedirTablero(api)
      if (v !== vuelta) return false
      dia = t
      visto = ahora()
      error = null
      sinRed = false
      return true
    } catch (e) {
      if (v !== vuelta) return false
      error = textoFallo(e)
      sinRed = e instanceof ErrorApi && e.codigo === 'sin_conexion'
      return false
    }
  }

  return {
    get dia() {
      return dia
    },
    get visto() {
      return visto
    },
    get mirado() {
      return mirado
    },
    get ganancia() {
      return ganancia
    },
    get resolver() {
      return resolver
    },
    get error() {
      return error
    },
    /** Falló porque no hay conexión: ya lo dice la franja. */
    get sinRed() {
      return sinRed
    },
    get cargando() {
      return cargando
    },
    /** El Inicio: el día y lo que hay para resolver. */
    async cargarInicio(): Promise<void> {
      const v = ++vuelta
      cargando = true
      const r = pedirResolver(api).then((n) => {
        // Si no contestó nada, queda lo último que se vio.
        if (v === vuelta && (contestoTodo(n) || Object.values(n).some((x) => x !== undefined) || resolver === null)) resolver = n
      })
      const [nuevo] = await Promise.all([cargarDia(v), r])
      if (v !== vuelta) return
      // La ganancia es del día que se leyó con ella.
      if (nuevo) ganancia = null
      cargando = false
    },
    /** La pantalla del día, con la ganancia. */
    async cargarDia(): Promise<void> {
      const v = ++vuelta
      cargando = true
      const [nuevo, g] = await Promise.all([cargarDia(v), pedirGanancia(api, ahora()).catch(() => null)])
      if (v !== vuelta) return
      // Sin un día nuevo queda la que se vio con el anterior.
      if (nuevo) ganancia = g
      cargando = false
    },
    /** Entró otra persona. */
    olvidar(): void {
      vuelta++
      dia = visto = ganancia = resolver = error = null
      sinRed = cargando = false
    },
  }
}

export type TableroCelular = ReturnType<typeof crearTablero>
