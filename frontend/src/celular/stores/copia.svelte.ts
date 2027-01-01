// La copia de datos del celular (RF-24): bajarla, guardarla y contestar sin conexión. Las reglas:
// 1. Queda entera o queda la anterior.
// 2. Lo que se pidió con una persona no se guarda si ya entró otra.
// 3. Al entrar otra persona o salir el Dueño, los costos se borran del celular en ese momento (RF-95, CP-105).
// 4. Solo la borran la baja y una vinculación nueva (RN-28, punto 10).
import type { ApiCelular, Persona, Rol } from '../lib/apiCelular'
import {
  ENTERA_CADA_MS,
  aplicar,
  buscar,
  controlDa,
  cuandoDe,
  fichaDe,
  horaDelCelular,
  paraRol,
  porCodigo,
  sugeridoDe,
  type AlmacenCopia,
  type CatalogoBajado,
  type ClienteCopia,
  type Copia,
  type ComoVende,
  type CuentaCopia,
  type FormatoBalanza,
  type OfertaCopia,
  type OfertaNoAplica,
  type VendedorCopia,
} from '../lib/copia'

/** Miles de productos por una conexión lenta. */
export const ESPERA_COPIA_MS = 60_000

const CATALOGO = '/api/celular/copia/catalogo'

interface CajaJSON {
  fiado_habilitado: boolean
  controlar_lotes: boolean
  agrupar_escaneos: boolean
  balanza: FormatoBalanza | null
}

const comoVendeDe = (c: CajaJSON): ComoVende => ({
  fiado: c.fiado_habilitado,
  controlarLotes: c.controlar_lotes,
  agrupar: c.agrupar_escaneos,
  balanza: c.balanza,
})

const vendedoresDe = (l: Persona[]): VendedorCopia[] => l.flatMap(({ id, nombre, rol }) => (rol === 'ENCARGADO' ? [] : [{ id, nombre, rol }]))

export function crearCopia(op: { api: Pick<ApiCelular, 'pedir'>; almacen: AlmacenCopia; ahora?: () => Date }) {
  const ahora = op.ahora ?? horaDelCelular
  let copia: Copia | null = null
  let cuando = $state.raw<Date | null>(null)
  let productos = $state(0)
  let actualizando = $state(false)
  let fallo = $state<'error' | 'sin_lugar' | null>(null)

  // Quién la usa: el que está adentro o, sin conexión, el Dueño si fue el último que entró con PIN.
  let persona: Rol | null = null
  let generacion = 0
  let cola: Promise<unknown> = Promise.resolve()
  let enVuelo: { generacion: number; fin: Promise<void> } | null = null

  /** De a una operación por vez, en orden. */
  function enCola<T>(hacer: () => Promise<T>): Promise<T> {
    const r = cola.then(hacer)
    cola = r.catch(() => {})
    return r
  }

  function fijar(c: Copia | null): void {
    copia = c
    cuando = c === null ? null : cuandoDe(c)
    productos = c?.productos.size ?? 0
  }

  async function limpiar(rol: Rol | null): Promise<void> {
    if (copia === null) return
    const limpia = paraRol(copia, rol)
    if (limpia === copia) return
    fijar(limpia)
    try {
      await op.almacen.escribir({ vaciar: true, poner: [...limpia.productos.values()], sacar: [], meta: limpia.meta, partes: limpia.partes })
    } catch {
      // Antes que dejar un costo guardado, sin copia.
      await op.almacen.borrar().catch(() => {})
      fallo = 'sin_lugar'
    }
  }

  const pedir = <T>(ruta: string): Promise<T> => op.api.pedir<T>('GET', ruta, undefined, { esperaMs: ESPERA_COPIA_MS })

  async function bajar(mia: number, rol: Rol): Promise<void> {
    await cola
    const vale = () => mia === generacion
    if (!vale()) return
    const reciente = copia !== null && Math.abs(ahora().getTime() - copia.meta.entera) < ENTERA_CADA_MS
    const cursor = reciente && copia?.meta.rol === rol ? copia.meta.cursor : null
    const conVenta = rol !== 'ENCARGADO'
    const [bajado, ofertas, cuentas, clientes, personas, caja] = await Promise.all([
      pedir<CatalogoBajado>(cursor === null ? CATALOGO : `${CATALOGO}?desde=${encodeURIComponent(cursor)}`),
      pedir<{ ofertas: OfertaCopia[]; no_aplican?: OfertaNoAplica[] }>('/api/celular/copia/ofertas'),
      conVenta ? pedir<{ cuentas: CuentaCopia[] }>('/api/celular/copia/cuentas') : { cuentas: [] },
      conVenta ? pedir<{ clientes: ClienteCopia[] }>('/api/celular/copia/clientes') : { clientes: [] },
      conVenta ? pedir<{ personas: Persona[] }>('/api/celular/personas') : { personas: [] },
      conVenta ? pedir<CajaJSON>('/api/celular/caja') : null,
    ])
    if (!vale()) return
    const otras = { ofertas: ofertas.ofertas, no_aplican: ofertas.no_aplican, cuentas: cuentas.cuentas, clientes: clientes.clientes, vendedores: vendedoresDe(personas.personas), comoVende: caja && comoVendeDe(caja) }
    let catalogo = bajado
    let nueva = aplicar(copia, catalogo, otras, rol, ahora().getTime())
    if (!catalogo.completa && !controlDa(nueva, catalogo.control)) {
      catalogo = await pedir<CatalogoBajado>(CATALOGO)
      nueva = aplicar(null, catalogo, otras, rol, ahora().getTime())
    }
    await enCola(async () => {
      if (!vale()) return
      fijar(nueva)
      fallo = null
      try {
        await op.almacen.escribir({
          vaciar: catalogo.completa,
          poner: catalogo.productos,
          sacar: catalogo.borrados,
          meta: nueva.meta,
          partes: nueva.partes,
        })
      } catch {
        // Sirve hasta que se cierre la app. Lo que hubiera guardado antes no cambió: la próxima baja todo.
        if (copia === nueva) copia = { ...nueva, meta: { ...nueva.meta, cursor: null } }
        fallo = 'sin_lugar'
      }
    })
  }

  return {
    get cuando() {
      return cuando
    },
    get hay() {
      return cuando !== null
    },
    get productos() {
      return productos
    },
    get actualizando() {
      return actualizando
    },
    /** Qué salió mal la última vez. */
    get fallo() {
      return fallo
    },

    /** Al abrir la app. `esDelDueno`: el último que entró con PIN fue el Dueño y nadie eligió otro nombre. */
    abrir(esDelDueno: boolean): Promise<void> {
      persona = esDelDueno ? 'DUENO' : null
      return enCola(async () => {
        try {
          fijar(await op.almacen.leer())
        } catch {
          return // sin almacenamiento: anda igual, solo con conexión
        }
        // La app se pudo cerrar antes de terminar de limpiar.
        if (!esDelDueno) await limpiar(null)
      })
    },
    entro(rol: Rol): void {
      if (persona !== rol) generacion++
      persona = rol
      void enCola(() => limpiar(rol))
    },
    salio(): void {
      generacion++
      persona = null
      void enCola(() => limpiar(null))
    },
    borrar(): Promise<void> {
      generacion++
      persona = null
      return enCola(async () => {
        fijar(null)
        fallo = null
        await op.almacen.borrar().catch(() => {})
      })
    },

    /** Trae lo que cambió. No tira: si no se puede, queda la que había. Solo con alguien adentro. */
    actualizar(): Promise<void> {
      if (persona === null) return Promise.resolve()
      const mia = generacion
      if (enVuelo?.generacion === mia) return enVuelo.fin
      actualizando = true
      const fin = bajar(mia, persona)
        .catch(() => {
          if (mia === generacion) fallo = 'error'
        })
        .finally(() => {
          if (enVuelo?.fin !== fin) return
          enVuelo = null
          actualizando = false
        })
      enVuelo = { generacion: mia, fin }
      return fin
    },

    /** Lo guardado, para vender sin conexión (RF-95). */
    get datos(): Copia | null {
      void cuando // avisa a la pantalla cuando cambia
      return copia
    },

    /** Tiene los costos: la bajó el Dueño y sigue siendo de él. */
    get conCostos(): boolean {
      void cuando
      return persona === 'DUENO' && copia?.meta.rol === 'DUENO'
    },
    /** Para decir dónde se vio un costo sin conexión: solo el Dueño. */
    get proveedores(): { id: number; nombre: string }[] {
      return copia !== null && this.conCostos ? copia.partes.proveedores.map(({ id, nombre }) => ({ id, nombre })) : []
    },
    sugerido: (costoCentavos: number, categoriaId: number) => (copia === null ? null : sugeridoDe(copia, costoCentavos, categoriaId)),

    listar: (texto: string) => (copia === null ? [] : buscar(copia, texto)),
    ficha: (id: number) => (copia === null ? null : fichaDe(copia, id, persona === 'DUENO', ahora())),
    porCodigo: (codigos: string[], origen: 'lector' | 'teclado') => (copia === null ? null : porCodigo(copia, codigos, origen)),
  }
}

export type CopiaCelular = ReturnType<typeof crearCopia>
