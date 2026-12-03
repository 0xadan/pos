// RF-01 (ticket y alta rápida), RF-05 (ticket en curso y recarga tras WS),
// RF-20 (cargar solo con turno abierto), RF-28 (genéricos 01–09), RF-31 (audio
// de error en código inexistente), RF-60 (agrupación), RF-68 (unidades y último
// ítem destacado), RN-20 (códigos), RN-21 (Supr), CP-01, CP-02 y RNF-03
// (offline): pruebas Vitest del store de ticket con runas y cliente/audio
// falsos. Plan T-PC1-10.
//
// Contrato que asumen estas pruebas (frontend/src/stores/ticket.svelte.ts):
//
//   export interface EstadoTicket {
//     readonly estado: {
//       venta: VentaTicket | null
//       cargando: boolean
//       enviando: boolean
//       itemSeleccionadoId: number | null
//       multiplicador: number
//       codigoInexistente: string | null
//       aviso: string | null
//       error: string | null
//     }
//     cargar(): Promise<void>
//     limpiar(): void
//     alCambiarEstadoTurno(carga: CargaTurno): void
//     alCambiarConexion(e: EstadoConexion, turnoAbierto: boolean): void
//     fijarMultiplicador(n: number): void
//     limpiarEntrada(): void
//     cerrarAviso(): void
//     moverSeleccion(delta: -1 | 1): void
//     seleccionarItem(itemId: number): void
//     escanear(entrada: string, origen: OrigenCodigo, importeCentavos?: number | null): Promise<'agregado' | 'pedir_importe' | 'inexistente' | 'aviso' | 'error'>
//     suprimirSeleccionado(): Promise<void>
//     crearProductoRapido(p: Omit<PedidoProductoRapido, 'multiplicador'>): Promise<boolean>
//   }
//   export function crearEstadoTicket(cliente: ClienteTicket, audio: ReproductorAudio): EstadoTicket
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import { crearAudioFalso } from '../lib/audio'
import type { CategoriaActiva, ClienteTicket, PedidoEscanear, PedidoProductoRapido, ProductoRapidoCreado, VentaTicket } from '../lib/ticket'
import { crearEstadoTicket } from './ticket.svelte'

function ventaCon(items: VentaTicket['items'], ultimoItemId: number | null, unidades: number, total: number): VentaTicket {
  return {
    id: 1,
    numeroTicket: 1,
    turnoId: 1,
    estado: 'EnCurso',
    fechaHora: '2026-12-02T00:30:00.000Z',
    totalBrutoCentavos: total,
    ajustesCentavos: 0,
    totalFinalCentavos: total,
    unidades,
    ultimoItemId,
    items,
  }
}

const ITEM_COCA_3 = {
  id: 1,
  productoId: 10,
  tipo: 'PRODUCTO' as const,
  descripcion: 'Coca-Cola 2.25L',
  cantidadMilesimas: 3000,
  unidadesPorPack: 1,
  precioUnitarioCentavos: 150_000,
  importeCentavos: 450_000,
}

const ITEM_PAN = {
  id: 2,
  productoId: 2,
  tipo: 'GENERICO' as const,
  descripcion: 'Pan',
  cantidadMilesimas: 1000,
  unidadesPorPack: 1,
  precioUnitarioCentavos: 150_000,
  importeCentavos: 150_000,
}

const ITEM_COCA_4 = {
  ...ITEM_COCA_3,
  cantidadMilesimas: 4000,
  importeCentavos: 600_000,
}

function clienteFalso(op: {
  obtener?: Array<VentaTicket | null | Error>
  escanear?: (p: PedidoEscanear) => Promise<VentaTicket>
  suprimirItem?: (id: number) => Promise<VentaTicket>
  crearProductoRapido?: (p: PedidoProductoRapido) => Promise<{ venta: VentaTicket; producto: ProductoRapidoCreado }>
  categorias?: CategoriaActiva[]
} = {}) {
  const obtenerResp = [...(op.obtener ?? [null])]
  return {
    obtener: vi.fn(async (): Promise<VentaTicket | null> => {
      const r = obtenerResp.length > 1 ? obtenerResp.shift() : obtenerResp[0]
      if (r instanceof Error) throw r
      return r ?? null
    }),
    escanear: vi.fn(op.escanear ?? (async () => ventaCon([], null, 0, 0))),
    suprimirItem: vi.fn(op.suprimirItem ?? (async () => ventaCon([], null, 0, 0))),
    crearProductoRapido: vi.fn(
      op.crearProductoRapido ??
        (async (p) => ({
          venta: ventaCon([], null, 0, 0),
          producto: {
            id: 99,
            nombre: p.nombre,
            marca: p.marca ?? null,
            categoriaId: p.categoriaId,
            precioVentaCentavos: p.precioVentaCentavos,
            costoCentavos: p.costoCentavos ?? 0,
            costoReal: (p.costoCentavos ?? 0) > 0,
            codigo: p.codigo,
          },
        })),
    ),
    listarCategoriasActivas: vi.fn(async () => op.categorias ?? [{ id: 1, rubroId: 1, nombre: 'General', margenObjetivoPb: 3000 }]),
  } satisfies ClienteTicket
}

describe('ticket store: carga solo con turno abierto y recarga al reconectar WS', () => {
  it('no pide GET /api/caja/ticket con turno sin_turno/cargando/error; sí al abrir y al reconectar WS', async () => {
    const v = ventaCon([ITEM_COCA_3], 1, 3, 450_000)
    const c = clienteFalso({ obtener: [v, v] })
    const s = crearEstadoTicket(c, crearAudioFalso())

    s.alCambiarEstadoTurno('cargando')
    s.alCambiarEstadoTurno('sin_turno')
    s.alCambiarEstadoTurno('error')
    s.alCambiarConexion('conectado', false)
    expect(c.obtener).not.toHaveBeenCalled()

    s.alCambiarEstadoTurno('abierto')
    await vi.waitFor(() => expect(s.estado.venta).toEqual(v))
    expect(c.obtener).toHaveBeenCalledTimes(1)

    // Repetir conectado no vuelve a pedir; tras corte y reconexión con turno abierto sí.
    s.alCambiarConexion('conectado', true)
    expect(c.obtener).toHaveBeenCalledTimes(1)

    s.alCambiarConexion('sin_conexion', true)
    s.alCambiarConexion('conectado', true)
    await vi.waitFor(() => expect(c.obtener).toHaveBeenCalledTimes(2))
  })
})

describe('ticket store: flujo CP-01, destacado, unidades y ↑/↓', () => {
  it('3* + EAN + 02 ($1.500) + EAN → x4, contador 5, destacado y ↑/↓', async () => {
    const v1 = ventaCon([ITEM_COCA_3], 1, 3, 450_000)
    const v2 = ventaCon([ITEM_COCA_3, ITEM_PAN], 2, 4, 600_000)
    const v3 = ventaCon([ITEM_COCA_4, ITEM_PAN], 1, 5, 750_000)
    const c = clienteFalso({
      escanear: async (p) => {
        if (p.codigo === '7790895000997' && p.multiplicador === 3) return v1
        if (p.codigo === '02' && p.importeCentavos === 150_000) return v2
        if (p.codigo === '7790895000997' && (p.multiplicador ?? 1) === 1) return v3
        throw new Error(`pedido inesperado: ${JSON.stringify(p)}`)
      },
    })
    const s = crearEstadoTicket(c, crearAudioFalso())

    expect(await s.escanear('3*7790895000997', 'teclado')).toBe('agregado')
    expect(s.estado.venta).toEqual(v1)
    expect(s.estado.itemSeleccionadoId).toBe(1)

    // 02 por teclado pide importe sin llamar al backend todavía.
    expect(await s.escanear('02', 'teclado')).toBe('pedir_importe')
    expect(c.escanear).toHaveBeenCalledTimes(1)

    // Confirma importe $1.500 (150.000 centavos).
    expect(await s.escanear('02', 'teclado', 150_000)).toBe('agregado')
    expect(s.estado.itemSeleccionadoId).toBe(2)

    expect(await s.escanear('7790895000997', 'lector')).toBe('agregado')
    expect(s.estado.venta?.unidades).toBe(5)
    expect(s.estado.venta?.totalFinalCentavos).toBe(750_000)
    expect(s.estado.venta?.ultimoItemId).toBe(1)
    expect(s.estado.itemSeleccionadoId).toBe(1)

    // Navegación ↑ / ↓ con topes.
    s.moverSeleccion(-1)
    expect(s.estado.itemSeleccionadoId).toBe(1)
    s.moverSeleccion(1)
    expect(s.estado.itemSeleccionadoId).toBe(2)
    s.moverSeleccion(1)
    expect(s.estado.itemSeleccionadoId).toBe(2)
    s.moverSeleccion(-1)
    expect(s.estado.itemSeleccionadoId).toBe(1)
  })
})

describe('ticket store: CP-02 código inexistente dispara audio error, conserva ticket y abre alta rápida', () => {
  it('404 codigo_inexistente suena, conserva ticket, recuerda N* y lo aplica al guardar', async () => {
    const audio = crearAudioFalso()
    const vInicial = ventaCon([ITEM_COCA_3], 1, 3, 450_000)
    const itemNuevo = {
      id: 3,
      productoId: 99,
      tipo: 'PRODUCTO' as const,
      descripcion: 'Alfajor Jorgito',
      cantidadMilesimas: 2000,
      unidadesPorPack: 1,
      precioUnitarioCentavos: 80_000,
      importeCentavos: 160_000,
    }
    const vFinal = ventaCon([ITEM_COCA_3, itemNuevo], 3, 5, 610_000)

    const c = clienteFalso({
      obtener: [vInicial],
      escanear: async () => {
        throw new ErrorApi('codigo_inexistente', 'Ese código no existe.', 404)
      },
      crearProductoRapido: async (p) => ({
        venta: vFinal,
        producto: {
          id: 99,
          nombre: p.nombre,
          marca: p.marca ?? null,
          categoriaId: p.categoriaId,
          precioVentaCentavos: p.precioVentaCentavos,
          costoCentavos: p.costoCentavos ?? 0,
          costoReal: (p.costoCentavos ?? 0) > 0,
          codigo: p.codigo,
        },
      }),
    })
    const s = crearEstadoTicket(c, audio)
    await s.cargar()

    expect(await s.escanear('2*7799999000011', 'teclado')).toBe('inexistente')
    expect(audio.errores).toBe(1)
    expect(s.estado.venta).toEqual(vInicial)
    expect(s.estado.codigoInexistente).toBe('7799999000011')
    expect(s.estado.multiplicador).toBe(2)

    const ok = await s.crearProductoRapido({
      codigo: '7799999000011',
      nombre: 'Alfajor Jorgito',
      precioVentaCentavos: 80_000,
      categoriaId: 1,
    })
    expect(ok).toBe(true)
    expect(c.crearProductoRapido).toHaveBeenCalledWith({
      codigo: '7799999000011',
      nombre: 'Alfajor Jorgito',
      precioVentaCentavos: 80_000,
      categoriaId: 1,
      multiplicador: 2,
    })
    expect(s.estado.venta).toEqual(vFinal)
    expect(s.estado.codigoInexistente).toBeNull()
    expect(s.estado.multiplicador).toBe(1)
  })
})

describe('ticket store: Supr actualiza ticket, reajusta selección y limpia al quedar vacío', () => {
  it('decrementa x4 -> x3 conservando selección; al borrar línea pasa a vecina y luego null', async () => {
    const vInicial = ventaCon([ITEM_COCA_4, ITEM_PAN], 2, 5, 750_000)
    const vSinPan = ventaCon([ITEM_COCA_4], 1, 4, 600_000)
    const vCoca3 = ventaCon([ITEM_COCA_3], 1, 3, 450_000)
    const vVacia = ventaCon([], null, 0, 0)

    const respuestas = [vSinPan, vCoca3, vVacia]
    const c = clienteFalso({
      obtener: [vInicial],
      suprimirItem: async () => respuestas.shift() ?? vVacia,
    })
    const s = crearEstadoTicket(c, crearAudioFalso())
    await s.cargar()

    expect(s.estado.itemSeleccionadoId).toBe(2) // Pan
    await s.suprimirSeleccionado()
    expect(c.suprimirItem).toHaveBeenLastCalledWith(2)
    expect(s.estado.venta).toEqual(vSinPan)
    expect(s.estado.itemSeleccionadoId).toBe(1) // Reajustado a Coca-Cola

    await s.suprimirSeleccionado()
    expect(c.suprimirItem).toHaveBeenLastCalledWith(1)
    expect(s.estado.venta).toEqual(vCoca3)
    expect(s.estado.itemSeleccionadoId).toBe(1) // Sigue en Coca-Cola

    await s.suprimirSeleccionado()
    expect(s.estado.venta).toEqual(vVacia)
    expect(s.estado.itemSeleccionadoId).toBeNull()
  })
})

// Revisión ronda 1, hallazgo 9 (RN-15, CP-01): la caja toma el multiplicador
// al leer (viaja con la lectura) y el ticket vuelve a 1.
describe('ticket store: tomarMultiplicador (hallazgo 9)', () => {
  it('devuelve el multiplicador vigente y lo deja en 1', () => {
    const s = crearEstadoTicket(clienteFalso(), crearAudioFalso())
    s.fijarMultiplicador(3)
    expect(s.tomarMultiplicador()).toBe(3)
    expect(s.estado.multiplicador).toBe(1)
    expect(s.tomarMultiplicador()).toBe(1)
  })
})
