// RF-01 (búsqueda mientras se escribe), RF-27 (modo Búsqueda con ↑/↓ y
// Enter), RNF-01 (debounce ~80 ms y descarte de respuestas viejas en la PC
// del local, HDD y CPU de entrada), RNF-03 (sin conexión): store de la
// búsqueda A/M/B con runas y cliente falso. Importar el store no dispara
// pedidos HTTP. Plan T-PC1-13 ("Archivos": stores/busqueda.svelte.ts;
// huecos 3, 7 y 9). Relojes falsos de Vitest, sin esperas reales. T-PC1-13.
//
// Contrato que asumen estas pruebas (frontend/src/stores/busqueda.svelte.ts):
//
//   export const ESPERA_BUSQUEDA_MS = 80
//   export interface EstadoBusquedaDatos {
//     tipo: TipoBusqueda | null     // null = búsqueda cerrada
//     texto: string
//     resultados: FilaBusqueda[]
//     seleccion: number             // índice resaltado; -1 si no hay resultados
//     hayMas: boolean
//     cargando: boolean             // hay una búsqueda pendiente (debounce) o en vuelo
//     buscado: boolean              // llegó la respuesta del texto actual (para «No hay resultados»)
//     error: string | null          // mensaje para el cajero (sin_conexion → MENSAJE_SIN_CONEXION)
//   }
//   export interface EstadoBusqueda {
//     readonly estado: EstadoBusquedaDatos
//     abrir(tipo: TipoBusqueda): void      // limpia texto y resultados
//     cerrar(): void                       // limpia todo y descarta lo que esté en vuelo
//     escribir(texto: string): void        // programa la búsqueda a ESPERA_BUSQUEDA_MS;
//                                          // texto vacío (recortado): limpia sin pedir
//     anterior(): void                     // ↑ (se queda en 0)
//     siguiente(): void                    // ↓ (se queda en el último)
//     seleccionar(indice: number): void    // clic/toque; fuera de rango se ignora
//     // Enter: si hay una búsqueda pendiente la hace ya (sin esperar el
//     // debounce, sin pedir dos veces) o espera la que está en vuelo, y
//     // devuelve la fila resaltada; null si no hay resultados o falló.
//     elegir(): Promise<FilaBusqueda | null>
//   }
//   export function crearEstadoBusqueda(cliente: Pick<ClienteBusqueda, 'buscar'>): EstadoBusqueda
//   export const clienteBusqueda: ClienteBusqueda
//   export const busqueda: EstadoBusqueda
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ErrorApi, MENSAJE_SIN_CONEXION } from '../lib/api'
import type { ClienteBusqueda, FilaBusqueda, ResultadoBusqueda, TipoBusqueda } from '../lib/busqueda'
import { ESPERA_BUSQUEDA_MS, crearEstadoBusqueda } from './busqueda.svelte'

function fila(productoId: number, nombre: string, parcial: Partial<FilaBusqueda> = {}): FilaBusqueda {
  return {
    productoId,
    nombre,
    marca: null,
    tipo: 'NORMAL',
    precioVentaCentavos: 100_000,
    precioKgCentavos: null,
    codigoGenerico: null,
    plu: null,
    referencia: null,
    codigo: null,
    codigoExacto: false,
    unidadesPorPack: 1,
    precioPackCentavos: null,
    rubroNombre: 'Almacén',
    categoriaNombre: 'General',
    controlaStockEfectivo: false,
    stockMilesimas: null,
    ...parcial,
  }
}

const YERBAS: ResultadoBusqueda = {
  resultados: [fila(5, 'Yerba Mañanita 500 g'), fila(3, 'Yerba Mate 1 kg'), fila(9, 'Yerba Rosamonte 500 g')],
  hayMas: false,
}

interface Pendiente {
  tipo: TipoBusqueda
  texto: string
  resolver: (r: ResultadoBusqueda) => void
  rechazar: (e: unknown) => void
}

/** Cliente falso que deja cada pedido pendiente hasta resolverlo a mano. */
function clienteManual() {
  const pendientes: Pendiente[] = []
  const buscar = vi.fn(
    (tipo: TipoBusqueda, texto: string) =>
      new Promise<ResultadoBusqueda>((resolver, rechazar) => {
        pendientes.push({ tipo, texto, resolver, rechazar })
      }),
  )
  return { cliente: { buscar } satisfies Pick<ClienteBusqueda, 'buscar'>, buscar, pendientes }
}

/** Cliente falso que responde enseguida según el texto. */
function clienteInmediato(respuestas: Record<string, ResultadoBusqueda | Error>) {
  const buscar = vi.fn(async (_tipo: TipoBusqueda, texto: string): Promise<ResultadoBusqueda> => {
    const r = respuestas[texto]
    if (r === undefined) return { resultados: [], hayMas: false }
    if (r instanceof Error) throw r
    return r
  })
  return { cliente: { buscar } satisfies Pick<ClienteBusqueda, 'buscar'>, buscar }
}

beforeEach(() => {
  vi.useFakeTimers()
})
afterEach(() => {
  vi.useRealTimers()
})

// RNF-01 hueco 3: busca mientras se escribe, con espera corta.
describe('busqueda store: debounce', () => {
  it('ESPERA_BUSQUEDA_MS es 80 y no pide antes', async () => {
    expect(ESPERA_BUSQUEDA_MS).toBe(80)
    const { cliente, buscar } = clienteInmediato({ yerba: YERBAS })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('y')
    s.escribir('ye')
    s.escribir('yerba')
    expect(s.estado.texto).toBe('yerba')
    expect(s.estado.cargando).toBe(true)
    await vi.advanceTimersByTimeAsync(ESPERA_BUSQUEDA_MS - 1)
    expect(buscar).not.toHaveBeenCalled()
    await vi.advanceTimersByTimeAsync(1)
    expect(buscar).toHaveBeenCalledTimes(1)
    expect(buscar).toHaveBeenCalledWith('nombre', 'yerba')
    await vi.runAllTimersAsync()
    expect(s.estado.resultados.map((f) => f.productoId)).toEqual([5, 3, 9])
    expect(s.estado.seleccion).toBe(0)
    expect(s.estado.cargando).toBe(false)
    expect(s.estado.buscado).toBe(true)
    expect(s.estado.hayMas).toBe(false)
  })

  it('texto vacío limpia sin pedir y cancela lo pendiente', async () => {
    const { cliente, buscar } = clienteInmediato({ yerba: YERBAS })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('articulo')
    s.escribir('yerba')
    await vi.runAllTimersAsync()
    expect(s.estado.resultados).toHaveLength(3)
    s.escribir('yer')
    s.escribir('   ')
    await vi.runAllTimersAsync()
    expect(buscar).toHaveBeenCalledTimes(1)
    expect(s.estado.resultados).toEqual([])
    expect(s.estado.seleccion).toBe(-1)
    expect(s.estado.buscado).toBe(false)
    expect(s.estado.cargando).toBe(false)
  })

  it('usa el tipo abierto (A, M o B)', async () => {
    const { cliente, buscar } = clienteInmediato({})
    const s = crearEstadoBusqueda(cliente)
    for (const tipo of ['articulo', 'nombre', 'referencia'] as const) {
      s.abrir(tipo)
      s.escribir('91')
      await vi.runAllTimersAsync()
      expect(buscar).toHaveBeenLastCalledWith(tipo, '91')
    }
  })
})

// RNF-01: una respuesta vieja que llega tarde no pisa la nueva.
describe('busqueda store: respuestas viejas', () => {
  it('descarta la respuesta de "yer" si llega después de la de "yerba"', async () => {
    const { cliente, pendientes } = clienteManual()
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('yer')
    await vi.advanceTimersByTimeAsync(ESPERA_BUSQUEDA_MS)
    s.escribir('yerba')
    await vi.advanceTimersByTimeAsync(ESPERA_BUSQUEDA_MS)
    expect(pendientes.map((p) => p.texto)).toEqual(['yer', 'yerba'])

    pendientes[1].resolver(YERBAS)
    await vi.runAllTimersAsync()
    expect(s.estado.resultados.map((f) => f.productoId)).toEqual([5, 3, 9])

    pendientes[0].resolver({ resultados: [fila(77, 'Yerbera')], hayMas: true })
    await vi.runAllTimersAsync()
    expect(s.estado.resultados.map((f) => f.productoId)).toEqual([5, 3, 9])
    expect(s.estado.hayMas).toBe(false)
  })

  it('cerrar() descarta lo que estaba en vuelo', async () => {
    const { cliente, pendientes } = clienteManual()
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('yerba')
    await vi.advanceTimersByTimeAsync(ESPERA_BUSQUEDA_MS)
    s.cerrar()
    pendientes[0].resolver(YERBAS)
    await vi.runAllTimersAsync()
    expect(s.estado.tipo).toBeNull()
    expect(s.estado.texto).toBe('')
    expect(s.estado.resultados).toEqual([])
    expect(s.estado.cargando).toBe(false)
  })

  it('abrir() de nuevo empieza limpio', async () => {
    const { cliente } = clienteInmediato({ yerba: YERBAS })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('yerba')
    await vi.runAllTimersAsync()
    s.cerrar()
    s.abrir('articulo')
    expect(s.estado.tipo).toBe('articulo')
    expect(s.estado.texto).toBe('')
    expect(s.estado.resultados).toEqual([])
    expect(s.estado.seleccion).toBe(-1)
    expect(s.estado.buscado).toBe(false)
  })
})

// RF-27 hueco 9: primera fila resaltada; ↑/↓ con límites; clic.
describe('busqueda store: selección', () => {
  it('↑ y ↓ se quedan en los extremos; seleccionar ignora fuera de rango', async () => {
    const { cliente } = clienteInmediato({ yerba: YERBAS })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.anterior()
    s.siguiente()
    expect(s.estado.seleccion).toBe(-1)

    s.escribir('yerba')
    await vi.runAllTimersAsync()
    expect(s.estado.seleccion).toBe(0)
    s.anterior()
    expect(s.estado.seleccion).toBe(0)
    s.siguiente()
    s.siguiente()
    expect(s.estado.seleccion).toBe(2)
    s.siguiente()
    expect(s.estado.seleccion).toBe(2)
    s.anterior()
    expect(s.estado.seleccion).toBe(1)

    s.seleccionar(0)
    expect(s.estado.seleccion).toBe(0)
    for (const malo of [-1, 3, 1.5, Number.NaN]) {
      s.seleccionar(malo)
      expect(s.estado.seleccion, String(malo)).toBe(0)
    }
  })

  it('resultados nuevos vuelven a resaltar la primera fila', async () => {
    const { cliente } = clienteInmediato({
      yerba: YERBAS,
      'yerba m': { resultados: [fila(5, 'Yerba Mañanita 500 g'), fila(3, 'Yerba Mate 1 kg')], hayMas: false },
    })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('yerba')
    await vi.runAllTimersAsync()
    s.siguiente()
    s.siguiente()
    s.escribir('yerba m')
    await vi.runAllTimersAsync()
    expect(s.estado.seleccion).toBe(0)
    expect(s.estado.resultados).toHaveLength(2)
  })

  it('hayMas llega del backend (tope 50)', async () => {
    const muchas = Array.from({ length: 50 }, (_, i) => fila(i + 1, `Galletita ${String(i + 1).padStart(3, '0')}`))
    const { cliente } = clienteInmediato({ galletita: { resultados: muchas, hayMas: true } })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('galletita')
    await vi.runAllTimersAsync()
    expect(s.estado.resultados).toHaveLength(50)
    expect(s.estado.hayMas).toBe(true)
  })
})

// RF-01 RF-27 huecos 1, 3 y 9: Enter elige la fila resaltada aunque la
// búsqueda todavía esté esperando el debounce o en vuelo.
describe('busqueda store: elegir (Enter)', () => {
  it('con resultados devuelve la resaltada', async () => {
    const { cliente } = clienteInmediato({ yerba: YERBAS })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('yerba')
    await vi.runAllTimersAsync()
    s.siguiente()
    expect((await s.elegir())?.productoId).toBe(3)
  })

  it('con el debounce pendiente busca ya, una sola vez', async () => {
    const { cliente, buscar } = clienteInmediato({ yerba: YERBAS })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('articulo')
    s.escribir('yerba')
    const elegida = await s.elegir()
    expect(elegida?.productoId).toBe(5)
    await vi.runAllTimersAsync()
    expect(buscar).toHaveBeenCalledTimes(1)
  })

  it('con la búsqueda en vuelo espera esa respuesta', async () => {
    const { cliente, buscar, pendientes } = clienteManual()
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('yerba')
    await vi.advanceTimersByTimeAsync(ESPERA_BUSQUEDA_MS)
    const p = s.elegir()
    pendientes[0].resolver(YERBAS)
    expect((await p)?.productoId).toBe(5)
    expect(buscar).toHaveBeenCalledTimes(1)
  })

  it('sin resultados, sin texto o con error devuelve null', async () => {
    const { cliente } = clienteInmediato({ falla: new ErrorApi('sin_conexion', MENSAJE_SIN_CONEXION, 0) })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    expect(await s.elegir()).toBeNull()
    s.escribir('zzz')
    expect(await s.elegir()).toBeNull()
    expect(s.estado.buscado).toBe(true)
    expect(s.estado.resultados).toEqual([])
    s.escribir('falla')
    expect(await s.elegir()).toBeNull()
  })
})

// RNF-03: sin conexión o error del backend se ve el mensaje y no quedan
// resultados viejos.
describe('busqueda store: errores', () => {
  it('sin conexión muestra «Sin conexión con el sistema.»; otro error, su mensaje', async () => {
    const { cliente } = clienteInmediato({
      yerba: YERBAS,
      falla: new ErrorApi('sin_conexion', 'x', 0),
      turno: new ErrorApi('sin_turno', 'Abrí la caja con F antes de vender.', 409),
    })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('yerba')
    await vi.runAllTimersAsync()
    s.escribir('falla')
    await vi.runAllTimersAsync()
    expect(s.estado.error).toBe(MENSAJE_SIN_CONEXION)
    expect(s.estado.resultados).toEqual([])
    expect(s.estado.seleccion).toBe(-1)
    expect(s.estado.cargando).toBe(false)

    s.escribir('turno')
    await vi.runAllTimersAsync()
    expect(s.estado.error).toBe('Abrí la caja con F antes de vender.')

    s.escribir('yerba')
    await vi.runAllTimersAsync()
    expect(s.estado.error).toBeNull()
    expect(s.estado.resultados).toHaveLength(3)
  })
})

// Revisión F4 de T-PC1-13 (RF-01, RF-27, RNF-01): selección sobre filas
// viejas, campo restaurado por el lector y Enter con la búsqueda en error.
describe('busqueda store: revisión F4', () => {
  it('↓ con la búsqueda pendiente (debounce): elegir() no agrega otra fila', async () => {
    const { cliente } = clienteInmediato({ yerba: YERBAS, 'yerba r': { resultados: [fila(9, 'Yerba Rosamonte 500 g'), fila(4, 'Yerba Ruda')], hayMas: false } })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('yerba')
    await vi.runAllTimersAsync()
    s.escribir('yerba r')
    s.siguiente()
    expect(s.estado.seleccion).toBe(1)
    expect(await s.elegir()).toBeNull()
    // Llegaron las filas nuevas con la primera resaltada; ahora sí elige.
    expect(s.estado.resultados.map((f) => f.productoId)).toEqual([9, 4])
    expect(s.estado.seleccion).toBe(0)
    expect((await s.elegir())?.productoId).toBe(9)
  })

  it('↓ con la búsqueda en vuelo: elegir() no agrega otra fila', async () => {
    const { cliente, pendientes } = clienteManual()
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('yer')
    await vi.advanceTimersByTimeAsync(ESPERA_BUSQUEDA_MS)
    pendientes[0].resolver(YERBAS)
    await vi.runAllTimersAsync()
    s.escribir('yerba')
    await vi.advanceTimersByTimeAsync(ESPERA_BUSQUEDA_MS)
    s.seleccionar(2)
    const p = s.elegir()
    pendientes[1].resolver({ resultados: [fila(3, 'Yerba Mate 1 kg')], hayMas: false })
    expect(await p).toBeNull()
  })

  it('↓ con las filas al día sí elige la movida', async () => {
    const { cliente } = clienteInmediato({ yerba: YERBAS })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('yerba')
    await vi.runAllTimersAsync()
    s.siguiente()
    s.siguiente()
    expect((await s.elegir())?.productoId).toBe(9)
  })

  it('el campo vuelve al texto de las filas vigentes: conserva filas y selección sin pedir', async () => {
    const { cliente, buscar } = clienteInmediato({ yerba: YERBAS })
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('yerba')
    await vi.runAllTimersAsync()
    s.siguiente()
    // Ráfaga del lector que escribe en el campo y después lo restaura.
    s.escribir('yerba7790895000997')
    s.escribir('yerba')
    await vi.runAllTimersAsync()
    expect(buscar).toHaveBeenCalledTimes(1)
    expect(s.estado.seleccion).toBe(1)
    expect(s.estado.cargando).toBe(false)
    expect(s.estado.buscado).toBe(true)
    expect((await s.elegir())?.productoId).toBe(3)
  })

  it('Enter con la búsqueda en error la relanza y no agrega', async () => {
    let falla = true
    const buscar = vi.fn(async (): Promise<ResultadoBusqueda> => {
      if (falla) throw new ErrorApi('sin_conexion', 'x', 0)
      return YERBAS
    })
    const s = crearEstadoBusqueda({ buscar })
    s.abrir('nombre')
    s.escribir('yerba')
    await vi.runAllTimersAsync()
    expect(s.estado.error).toBe(MENSAJE_SIN_CONEXION)
    falla = false
    expect(await s.elegir()).toBeNull()
    expect(buscar).toHaveBeenCalledTimes(2)
    expect(s.estado.error).toBeNull()
    expect(s.estado.resultados).toHaveLength(3)
    expect(s.estado.seleccion).toBe(0)
    // Con las filas a la vista, el próximo Enter agrega.
    expect((await s.elegir())?.productoId).toBe(5)
  })

  it('cerrar con Enter en vuelo: elegir() devuelve null y la búsqueda queda cerrada', async () => {
    const { cliente, pendientes } = clienteManual()
    const s = crearEstadoBusqueda(cliente)
    s.abrir('nombre')
    s.escribir('yerba')
    await vi.advanceTimersByTimeAsync(ESPERA_BUSQUEDA_MS)
    const p = s.elegir()
    s.cerrar()
    pendientes[0].resolver(YERBAS)
    expect(await p).toBeNull()
    expect(s.estado.tipo).toBeNull()
  })
})
