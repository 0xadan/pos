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
//     // T-PC1-12 (RF-28, RF-29, RF-59, RF-60, RF-63, RF-68, RN-06, RN-20, RN-21, HU-02, HU-18, CP-40):
//     consultarCodigo(entrada: string): Promise<ResultadoConsultaCodigo>
//     agregarPesable(p: PedidoAgregarPesable): Promise<boolean>
//     agregarProductoPanel(productoId: number): Promise<boolean>
//     // T-PC1-14 (RF-02, RF-05, RF-68):
//     establecerVenta(v: VentaTicket | null): void
//     // T-PC1-16 (RF-05, RF-06, RF-31, RF-47, RF-71, RN-21, CP-04, CP-31, CP-34, HU-17):
//     cobrar(p: PedidoCobrar): Promise<ResultadoCobroTicket | null>
//     cancelar(motivo?: string): Promise<VentaTicket | null>
//   }
//   export type ResultadoConsultaCodigo =
//     | { tipo: 'generico'; producto: ProductoCodigoCaja; multiplicador: number }
//     | { tipo: 'pesable'; producto: ProductoCodigoCaja }
//     | { tipo: 'aviso' }
//     | { tipo: 'error' }
//   export function crearEstadoTicket(
//     cliente: ClienteTicket,
//     audio: ReproductorAudio,
//     panel?: Pick<ClientePanel, 'consultarCodigo'>,
//   ): EstadoTicket
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import { crearAudioFalso } from '../lib/audio'
import type { ClientePanel, ProductoCodigoCaja } from '../lib/panel'
import type {
  CategoriaActiva,
  ClienteTicket,
  PedidoAgregarPesable,
  PedidoAgregarProducto,
  PedidoCobrar,
  PedidoEscanear,
  PedidoProductoRapido,
  ProductoRapidoCreado,
  ResultadoCobroTicket,
  VentaTicket,
} from '../lib/ticket'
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
  agregarPesable?: (p: PedidoAgregarPesable) => Promise<VentaTicket>
  agregarProducto?: (p: PedidoAgregarProducto) => Promise<VentaTicket>
  cobrar?: (p: PedidoCobrar) => Promise<ResultadoCobroTicket>
  cancelar?: (motivo?: string) => Promise<VentaTicket>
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
    sumarItem: vi.fn(async () => ventaCon([], null, 0, 0)),
    quitarItem: vi.fn(async () => ventaCon([], null, 0, 0)),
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
    agregarPesable: vi.fn(op.agregarPesable ?? (async () => ventaCon([], null, 0, 0))),
    agregarProducto: vi.fn(op.agregarProducto ?? (async () => ventaCon([], null, 0, 0))),
    cobrar: vi.fn(
      op.cobrar ??
        (async () => ({
          venta: ventaCon([], null, 0, 0),
          pagos: [],
          vueltoCentavos: 0,
          efectivoRecibidoCentavos: 0,
          imprimir: false,
        })),
    ),
    cancelar: vi.fn(op.cancelar ?? (async () => ventaCon([], null, 0, 0))),
  } satisfies ClienteTicket
}

function panelFalso(consultarCodigo?: (codigo: string) => Promise<ProductoCodigoCaja>) {
  return {
    consultarCodigo: vi.fn(
      consultarCodigo ??
        (async () => {
          throw new Error('consultarCodigo inesperado')
        }),
    ),
  } satisfies Pick<ClientePanel, 'consultarCodigo'>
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

describe('ticket store: producto vencido (RF-36, propuesta 0143)', () => {
  it('avisa y lo agrega igual; el aviso se va con el próximo código', async () => {
    const vencida = ventaCon([{ ...ITEM_COCA_3, venceEl: '2020-01-05' }], 1, 3, 450_000)
    const conPan = ventaCon([{ ...ITEM_COCA_3, venceEl: '2020-01-05' }, ITEM_PAN], 2, 4, 600_000)
    let n = 0
    const s = crearEstadoTicket(clienteFalso({ escanear: async () => (n++ === 0 ? vencida : conPan) }), crearAudioFalso())
    expect(await s.escanear('7790895000997', 'lector')).toBe('agregado')
    expect(s.estado.aviso).toBe(`${ITEM_COCA_3.descripcion}: venció el 05/01/2020. Quedó en el ticket.`)
    expect(s.estado.error).toBeNull()
    await s.escanear('7790895000998', 'lector')
    expect(s.estado.aviso).toBeNull()
  })
  it('lo que todavía no venció no avisa', async () => {
    const s = crearEstadoTicket(clienteFalso({ escanear: async () => ventaCon([{ ...ITEM_COCA_3, venceEl: '2099-01-05' }], 1, 3, 450_000) }), crearAudioFalso())
    await s.escanear('7790895000997', 'lector')
    expect(s.estado.aviso).toBeNull()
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

// AD-7, CP-59, RF-14: la selección va por id de ítem con el orden de ordenarTicket y nunca cae en el AJUSTE de oferta.
describe('ticket store: AD-7 selección por id con ajuste de oferta (CP-59)', () => {
  const YOGUR = { ...ITEM_PAN, id: 1, productoId: 5, descripcion: 'Yogur', cantidadMilesimas: 2000, precioUnitarioCentavos: 210_000, importeCentavos: 420_000 }
  const AJUSTE = {
    id: 9,
    productoId: null,
    tipo: 'AJUSTE' as const,
    descripcion: 'Oferta 2 yogures',
    cantidadMilesimas: 1000,
    unidadesPorPack: 1,
    precioUnitarioCentavos: -70_000,
    importeCentavos: -70_000,
    ofertaId: 3,
    itemAjustadoId: 1,
  }

  it('AD-7: el último agregado nunca es la fila AJUSTE (aunque ultimoItemId la apunte)', async () => {
    // Orden de dibujo: YOGUR, AJUSTE (pegado), PAN. ultimoItemId = AJUSTE (9) → no se elige; cae en la última visible (PAN, id 2).
    const v = ventaCon([YOGUR, ITEM_PAN, AJUSTE], 9, 3, 500_000)
    const s = crearEstadoTicket(clienteFalso({ obtener: [v] }), crearAudioFalso())
    await s.cargar()
    expect(s.estado.itemSeleccionadoId).toBe(2)
    // Con el AJUSTE como última fila del orden (venta solo YOGUR + AJUSTE) tampoco se elige el ajuste.
    const v2 = ventaCon([YOGUR, AJUSTE], 9, 2, 350_000)
    const s2 = crearEstadoTicket(clienteFalso({ obtener: [v2] }), crearAudioFalso())
    await s2.cargar()
    expect(s2.estado.itemSeleccionadoId).toBe(1)
  })

  it('AD-7 CP-59: con el ajuste reubicado y filas en el medio, Supr actúa sobre la fila resaltada por id', async () => {
    // El backend manda el AJUSTE al final, pero se dibuja pegado a YOGUR: orden YOGUR, AJUSTE, PAN, COCA.
    const COCA = { ...ITEM_COCA_3, id: 3 }
    const v = ventaCon([YOGUR, ITEM_PAN, COCA, AJUSTE], 3, 6, 1_000_000)
    const vSinPan = ventaCon([YOGUR, COCA, AJUSTE], 3, 5, 850_000)
    const c = clienteFalso({ obtener: [v], suprimirItem: async () => vSinPan })
    const s = crearEstadoTicket(c, crearAudioFalso())
    await s.cargar()
    s.seleccionarItem(2) // PAN, en el medio del orden dibujado
    await s.suprimirSeleccionado()
    expect(c.suprimirItem).toHaveBeenCalledTimes(1)
    expect(c.suprimirItem).toHaveBeenLastCalledWith(2)
    expect(s.estado.itemSeleccionadoId).toBe(3) // vecino en el mismo lugar del orden (COCA)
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

const PROD_PAN_CODIGO: ProductoCodigoCaja = {
  productoId: 2,
  nombre: 'Pan',
  tipo: 'PRECIO_LIBRE',
  codigoGenerico: '02',
  plu: null,
  precioVentaCentavos: null,
  precioKgCentavos: null,
  rubroId: 3,
  rubroNombre: 'Panadería',
  categoriaNombre: 'Panadería',
}

const PROD_JAMON_CODIGO: ProductoCodigoCaja = {
  productoId: 11,
  nombre: 'Jamón cocido',
  tipo: 'PESABLE',
  codigoGenerico: null,
  plu: 101,
  precioVentaCentavos: null,
  precioKgCentavos: 1_200_000,
  rubroId: 2,
  rubroNombre: 'Fiambrería',
  categoriaNombre: 'Fiambrería',
}

// RF-28, RF-31, RF-59, RF-63, RN-20, HU-02: consultarCodigo para 01–09 y PLU 100–399.
describe('ticket store: consultarCodigo (genéricos, PLU, sin cargar y 3*101)', () => {
  it('resuelve genérico 02 (con N*) y pesable PLU 101 con sus datos para el modal', async () => {
    const audio = crearAudioFalso()
    const p = panelFalso(async (cod) => {
      if (cod === '02') return PROD_PAN_CODIGO
      if (cod === '101') return PROD_JAMON_CODIGO
      throw new Error(`código inesperado: ${cod}`)
    })
    const s = crearEstadoTicket(clienteFalso(), audio, p)

    expect(await s.consultarCodigo('2*02')).toEqual({
      tipo: 'generico',
      producto: PROD_PAN_CODIGO,
      multiplicador: 2,
    })
    expect(p.consultarCodigo).toHaveBeenCalledWith('02')
    expect(s.estado.multiplicador).toBe(2)
    expect(audio.errores).toBe(0)

    s.limpiarEntrada()
    expect(await s.consultarCodigo('101')).toEqual({
      tipo: 'pesable',
      producto: PROD_JAMON_CODIGO,
    })
    expect(p.consultarCodigo).toHaveBeenCalledWith('101')
    expect(audio.errores).toBe(0)
  })

  it('07 y 199 sin cargar suenan audio.error() y muestran aviso sin alta rápida ni borrar ticket', async () => {
    const audio = crearAudioFalso()
    const vInicial = ventaCon([ITEM_COCA_3], 1, 3, 450_000)
    const p = panelFalso(async (cod) => {
      if (cod === '07') throw new ErrorApi('generico_no_cargado', 'No hay un genérico cargado con el código 07.', 404)
      if (cod === '199') throw new ErrorApi('plu_no_cargado', 'No hay un pesable cargado con el PLU 199.', 404)
      throw new ErrorApi('pesable_sin_precio', 'Ese pesable no tiene precio por kilo cargado.', 409)
    })
    const s = crearEstadoTicket(clienteFalso({ obtener: [vInicial] }), audio, p)
    await s.cargar()

    expect(await s.consultarCodigo('07')).toEqual({ tipo: 'aviso' })
    expect(audio.errores).toBe(1)
    expect(s.estado.aviso).toBe('No hay un genérico cargado con el código 07.')
    expect(s.estado.codigoInexistente).toBeNull()
    expect(s.estado.error).toBeNull()
    expect(s.estado.venta).toEqual(vInicial)

    expect(await s.consultarCodigo('199')).toEqual({ tipo: 'aviso' })
    expect(audio.errores).toBe(2)
    expect(s.estado.aviso).toBe('No hay un pesable cargado con el PLU 199.')
    expect(s.estado.codigoInexistente).toBeNull()
    expect(s.estado.venta).toEqual(vInicial)

    expect(await s.consultarCodigo('105')).toEqual({ tipo: 'aviso' })
    expect(audio.errores).toBe(3)
    expect(s.estado.aviso).toBe('Ese pesable no tiene precio por kilo cargado.')
    expect(s.estado.codigoInexistente).toBeNull()
  })

  it('rechaza 3*101 (y N* fijado + 101) con audio.error() sin llamar al backend', async () => {
    const audio = crearAudioFalso()
    const p = panelFalso()
    const s = crearEstadoTicket(clienteFalso(), audio, p)

    expect(await s.consultarCodigo('3*101')).toEqual({ tipo: 'error' })
    expect(audio.errores).toBe(1)
    expect(s.estado.error).toBe('El multiplicador no aplica a productos pesables.')
    expect(s.estado.codigoInexistente).toBeNull()
    expect(p.consultarCodigo).not.toHaveBeenCalled()

    s.fijarMultiplicador(3)
    expect(await s.consultarCodigo('101')).toEqual({ tipo: 'error' })
    expect(audio.errores).toBe(2)
    expect(s.estado.error).toBe('El multiplicador no aplica a productos pesables.')
    expect(p.consultarCodigo).not.toHaveBeenCalled()
  })
})

// RF-29, RF-60, RF-63, RF-68, RN-06, HU-02, HU-18, CP-40: agregarPesable y agregarProductoPanel.
describe('ticket store: agregarPesable y agregarProductoPanel', () => {
  const ITEM_JAMON_250G = {
    id: 3,
    productoId: 11,
    tipo: 'PESABLE' as const,
    descripcion: 'Jamón cocido',
    cantidadMilesimas: 250,
    unidadesPorPack: 1,
    precioUnitarioCentavos: 1_200_000,
    importeCentavos: 300_000,
  }

  const ITEM_JAMON_CP40 = {
    id: 4,
    productoId: 11,
    tipo: 'PESABLE' as const,
    descripcion: 'Jamón cocido',
    cantidadMilesimas: 83,
    unidadesPorPack: 1,
    precioUnitarioCentavos: 1_200_000,
    importeCentavos: 100_000,
  }

  it('agrega pesable por gramos y por importe CP-40 preservando $1.000 / 83 g', async () => {
    const audio = crearAudioFalso()
    const vGramos = ventaCon([ITEM_COCA_3, ITEM_JAMON_250G], 3, 4, 750_000)
    const vCP40 = ventaCon([ITEM_COCA_3, ITEM_JAMON_250G, ITEM_JAMON_CP40], 4, 5, 850_000)
    const c = clienteFalso({
      agregarPesable: async (p) => {
        if (p.productoId === 11 && p.gramosMilesimas === 250 && p.importeCentavos === undefined) return vGramos
        if (p.productoId === 11 && p.importeCentavos === 100_000 && p.gramosMilesimas === undefined) return vCP40
        throw new Error(`pedido inesperado: ${JSON.stringify(p)}`)
      },
    })
    const s = crearEstadoTicket(c, audio, panelFalso())

    expect(await s.agregarPesable({ productoId: 11, gramosMilesimas: 250 })).toBe(true)
    expect(s.estado.venta).toEqual(vGramos)
    expect(s.estado.venta?.unidades).toBe(4) // HU-18: Coca x3 + Jamón = 4
    expect(s.estado.itemSeleccionadoId).toBe(3)

    expect(await s.agregarPesable({ productoId: 11, importeCentavos: 100_000 })).toBe(true)
    expect(s.estado.venta).toEqual(vCP40)
    expect(s.estado.venta?.items[2].importeCentavos).toBe(100_000)
    expect(s.estado.venta?.items[2].cantidadMilesimas).toBe(83)
    expect(s.estado.itemSeleccionadoId).toBe(4)
    expect(audio.errores).toBe(0)
  })

  it('propaga error del backend en agregarPesable con audio.error()', async () => {
    const audio = crearAudioFalso()
    const c = clienteFalso({
      agregarPesable: async () => {
        throw new ErrorApi('datos_invalidos', 'Ese importe da menos de 1 gramo.', 400)
      },
    })
    const s = crearEstadoTicket(c, audio, panelFalso())

    expect(await s.agregarPesable({ productoId: 11, importeCentavos: 100 })).toBe(false)
    expect(audio.errores).toBe(1)
    expect(s.estado.error).toBe('Ese importe da menos de 1 gramo.')
  })

  it('agregarProductoPanel envía producto NORMAL con N* vigente y resetea el multiplicador', async () => {
    const audio = crearAudioFalso()
    const itemHielo = {
      id: 5,
      productoId: 25,
      tipo: 'PRODUCTO' as const,
      descripcion: 'Hielo 2 kg',
      cantidadMilesimas: 2000,
      unidadesPorPack: 1,
      precioUnitarioCentavos: 100_000,
      importeCentavos: 200_000,
    }
    const vConHielo = ventaCon([itemHielo], 5, 2, 200_000)
    const c = clienteFalso({
      agregarProducto: async () => vConHielo,
    })
    const s = crearEstadoTicket(c, audio, panelFalso())

    s.fijarMultiplicador(2)
    expect(await s.agregarProductoPanel(25)).toBe(true)
    expect(c.agregarProducto).toHaveBeenCalledWith({ productoId: 25, multiplicador: 2 })
    expect(s.estado.multiplicador).toBe(1)
    expect(s.estado.venta).toEqual(vConHielo)
    expect(s.estado.itemSeleccionadoId).toBe(5)
    expect(audio.errores).toBe(0)
  })
})

// RF-02 (I6): la X quita el renglón entero en un solo pedido, así «Deshacer» devuelve todas las unidades.
describe('ticket store: quitarSeleccionado quita el renglón entero', () => {
  it('con 4 unidades hace un solo pedido, sin Supr, y elige la vecina', async () => {
    const c = clienteFalso({ obtener: [ventaCon([ITEM_COCA_4, ITEM_PAN], 1, 5, 750_000)] })
    c.quitarItem.mockResolvedValueOnce(ventaCon([ITEM_PAN], 2, 1, 150_000))
    const s = crearEstadoTicket(c, crearAudioFalso())
    await s.cargar()

    s.seleccionarItem(1)
    await s.quitarSeleccionado()
    expect(c.quitarItem).toHaveBeenCalledTimes(1)
    expect(c.quitarItem).toHaveBeenCalledWith(1)
    expect(c.suprimirItem).not.toHaveBeenCalled()
    expect(s.estado.venta?.items).toEqual([ITEM_PAN])
    expect(s.estado.itemSeleccionadoId).toBe(2)
  })
})

// RN-21, RF-60, HU-02: Supr borra la línea PESABLE completa (aun > 1 kg).
describe('ticket store: suprimirSeleccionado borra PESABLE completo', () => {
  it('borra línea PESABLE de 1,500 kg completa en un solo Supr', async () => {
    const itemJamon1500 = {
      id: 7,
      productoId: 11,
      tipo: 'PESABLE' as const,
      descripcion: 'Jamón cocido',
      cantidadMilesimas: 1500,
      unidadesPorPack: 1,
      precioUnitarioCentavos: 1_200_000,
      importeCentavos: 1_800_000,
    }
    const vConPesable = ventaCon([ITEM_COCA_3, itemJamon1500], 7, 4, 2_250_000)
    const vSinPesable = ventaCon([ITEM_COCA_3], 1, 3, 450_000)
    const c = clienteFalso({
      obtener: [vConPesable],
      suprimirItem: async () => vSinPesable,
    })
    const s = crearEstadoTicket(c, crearAudioFalso(), panelFalso())
    await s.cargar()

    expect(s.estado.itemSeleccionadoId).toBe(7)
    await s.suprimirSeleccionado()
    expect(c.suprimirItem).toHaveBeenCalledWith(7)
    expect(s.estado.venta).toEqual(vSinPesable)
    expect(s.estado.itemSeleccionadoId).toBe(1)
  })
})

// RF-02, RF-05, RF-68 (T-PC1-14): establecerVenta asigna venta o null al
// pausar/retomar, selecciona ultimoItemId, limpia entrada/errores e incrementa
// la secuencia de lectura para descartar un cargar() en vuelo (ej. tras WS).
describe('ticket store: establecerVenta y limpiarEntrada (T-PC1-14)', () => {
  it('asigna venta o null, selecciona ultimoItemId y resetea multiplicador y errores', async () => {
    const c = clienteFalso({
      escanear: async () => {
        throw new ErrorApi('codigo_inexistente', 'Ese código no existe.', 404)
      },
    })
    const s = crearEstadoTicket(c, crearAudioFalso())

    s.fijarMultiplicador(3)
    expect(await s.escanear('7799999000011', 'lector')).toBe('inexistente')
    expect(s.estado.codigoInexistente).toBe('7799999000011')
    expect(s.estado.multiplicador).toBe(3)

    const retomada = ventaCon([ITEM_COCA_3, ITEM_PAN], 1, 4, 600_000)
    s.establecerVenta(retomada)
    expect(s.estado.venta).toEqual(retomada)
    expect(s.estado.itemSeleccionadoId).toBe(1) // ultimoItemId de retomada
    expect(s.estado.multiplicador).toBe(1)
    expect(s.estado.codigoInexistente).toBeNull()
    expect(s.estado.aviso).toBeNull()
    expect(s.estado.error).toBeNull()

    // Al pausar, establecerVenta(null) deja ticket vacío y mantiene limpiarEntrada operativa.
    s.fijarMultiplicador(2)
    s.establecerVenta(null)
    expect(s.estado.venta).toBeNull()
    expect(s.estado.itemSeleccionadoId).toBeNull()
    expect(s.estado.multiplicador).toBe(1)

    // limpiarEntrada resetea entrada sin borrar la venta vigente.
    s.establecerVenta(retomada)
    s.fijarMultiplicador(4)
    expect(await s.escanear('7799999000011', 'lector')).toBe('inexistente')
    s.limpiarEntrada()
    expect(s.estado.venta).toEqual(retomada)
    expect(s.estado.multiplicador).toBe(1)
    expect(s.estado.codigoInexistente).toBeNull()
    expect(s.estado.error).toBeNull()
  })

  it('descarta respuesta tardía de cargar() en vuelo tras establecerVenta', async () => {
    let resolverCarga!: (v: VentaTicket | null) => void
    const c = {
      ...clienteFalso(),
      obtener: vi.fn(
        () =>
          new Promise<VentaTicket | null>((r) => {
            resolverCarga = r
          }),
      ),
    } satisfies ClienteTicket
    const s = crearEstadoTicket(c, crearAudioFalso())

    // Simula reconexión WS con cargar() lento en vuelo.
    s.alCambiarConexion('sin_conexion', true)
    s.alCambiarConexion('conectado', true)
    expect(s.estado.cargando).toBe(true)

    const ventaNueva = ventaCon([ITEM_COCA_4, ITEM_PAN], 2, 5, 750_000)
    s.establecerVenta(ventaNueva)
    expect(s.estado.cargando).toBe(false)
    expect(s.estado.venta).toEqual(ventaNueva)

    // Llega la lectura vieja del servidor con una venta anterior: se descarta.
    resolverCarga(ventaCon([ITEM_COCA_3], 1, 3, 450_000))
    await Promise.resolve()
    await Promise.resolve()
    expect(s.estado.venta).toEqual(ventaNueva)
    expect(s.estado.itemSeleccionadoId).toBe(2)
    expect(s.estado.cargando).toBe(false)

    // También si se pausa (establecerVenta(null)) mientras cargar() está en vuelo.
    s.alCambiarConexion('sin_conexion', true)
    s.alCambiarConexion('conectado', true)
    s.establecerVenta(null)
    resolverCarga(ventaCon([ITEM_COCA_3], 1, 3, 450_000))
    await Promise.resolve()
    await Promise.resolve()
    expect(s.estado.venta).toBeNull()
    expect(s.estado.itemSeleccionadoId).toBeNull()
  })
})

// RNF-03 (auditoría 2026-12-26, F-021 / U-005): «Sin conexión con el sistema.» no queda en pantalla cuando la
// conexión ya volvió. Cualquier otro error sigue hasta que el cajero lo vea.
describe('ticket store: al volver la conexión se va el aviso de sin conexión (F-021)', () => {
  const PEDIDO = { pagos: [{ medio: 'EFECTIVO' as const, montoCentavos: 450_000, efectivoRecibidoCentavos: 500_000 }], imprimir: false }

  it('saca el error de sin conexión y su código, aunque no haya turno para releer el ticket', async () => {
    const v = ventaCon([ITEM_COCA_3], 1, 3, 450_000)
    const c = clienteFalso({ obtener: [v], cobrar: async () => { throw new ErrorApi('sin_conexion', 'x', 0) } })
    const s = crearEstadoTicket(c, crearAudioFalso())
    await s.cargar()
    expect(await s.cobrar(PEDIDO)).toBeNull()
    expect(s.estado.error).toBe('Sin conexión con el sistema.')
    expect(s.estado.codigoError).toBe('sin_conexion')

    s.alCambiarConexion('sin_conexion', false)
    expect(s.estado.error).toBe('Sin conexión con el sistema.')
    s.alCambiarConexion('conectado', false)
    expect(s.estado.error).toBeNull()
    expect(s.estado.codigoError).toBeNull()
    expect(s.estado.venta).toEqual(v)
  })

  it('otro error no se toca', async () => {
    const v = ventaCon([ITEM_COCA_3], 1, 3, 450_000)
    const c = clienteFalso({ obtener: [v], cobrar: async () => { throw new ErrorApi('monto_invalido', 'El monto no alcanza.', 400) } })
    const s = crearEstadoTicket(c, crearAudioFalso())
    await s.cargar()
    expect(await s.cobrar(PEDIDO)).toBeNull()

    s.alCambiarConexion('sin_conexion', false)
    s.alCambiarConexion('conectado', false)
    expect(s.estado.error).toBe('El monto no alcanza.')
    expect(s.estado.codigoError).toBe('monto_invalido')
  })
})

// RF-05, RF-06, RF-31, RF-47, RF-71, RN-21, CP-04, CP-31, CP-34, @PC-1 HU-17, RNF-03, RNF-12:
// cobrar y cancelar en el store de ticket, sonido ok/error, limpieza al confirmar
// y bloqueo contra doble envío.
describe('ticket store: cobrar y cancelar (T-PC1-16)', () => {
  it('cobrar exitoso suena audio.ok(), vacía el ticket y devuelve ResultadoCobroTicket', async () => {
    const audio = crearAudioFalso()
    const vInicial = ventaCon([ITEM_COCA_3], 1, 3, 450_000)
    const esperado: ResultadoCobroTicket = {
      venta: { ...vInicial, estado: 'Confirmada' },
      pagos: [
        {
          id: 1,
          ventaId: 1,
          turnoId: 1,
          medio: 'EFECTIVO',
          montoCentavos: 450_000,
          vueltoCentavos: 50_000,
          estado: 'APROBADO',
          autorizadoPor: null,
          createdAt: '2026-12-05T15:00:00.000Z',
        },
      ],
      vueltoCentavos: 50_000,
      efectivoRecibidoCentavos: 500_000,
      imprimir: false,
    }
    const c = clienteFalso({ obtener: [vInicial], cobrar: async () => esperado })
    const s = crearEstadoTicket(c, audio)
    await s.cargar()
    s.fijarMultiplicador(4)

    const res = await s.cobrar({
      pagos: [{ medio: 'EFECTIVO', montoCentavos: 450_000, efectivoRecibidoCentavos: 500_000 }],
      imprimir: false,
    })
    expect(res).toEqual(esperado)
    expect(audio.llamadas).toEqual(['ok'])
    expect(s.estado.venta).toBeNull()
    expect(s.estado.itemSeleccionadoId).toBeNull()
    expect(s.estado.multiplicador).toBe(1)
    expect(s.estado.error).toBeNull()
  })

  it('bloqueo enviando impide doble cobro consecutivo y error preserva el ticket con audio.error()', async () => {
    const audio = crearAudioFalso()
    const vInicial = ventaCon([ITEM_COCA_3], 1, 3, 450_000)
    let resolver!: (r: ResultadoCobroTicket) => void
    const c = clienteFalso({
      obtener: [vInicial],
      cobrar: () =>
        new Promise<ResultadoCobroTicket>((res, rej) => {
          resolver = () => rej(new ErrorApi('pin_incorrecto', 'El PIN del Dueño no es correcto.', 403))
          void res
        }),
    })
    const s = crearEstadoTicket(c, audio)
    await s.cargar()

    const p1 = s.cobrar({ pagos: [{ medio: 'FIADO', montoCentavos: 450_000 }], pin: '9999' })
    expect(s.estado.enviando).toBe(true)
    const p2 = await s.cobrar({ pagos: [{ medio: 'FIADO', montoCentavos: 450_000 }], pin: '7391' })
    expect(p2).toBeNull()
    expect(c.cobrar).toHaveBeenCalledTimes(1)

    resolver({} as ResultadoCobroTicket)
    const r1 = await p1
    expect(r1).toBeNull()
    expect(s.estado.enviando).toBe(false)
    expect(audio.llamadas).toEqual(['error'])
    expect(s.estado.error).toBe('El PIN del Dueño no es correcto.')
    expect(s.estado.venta).toEqual(vInicial)
    expect(s.estado.itemSeleccionadoId).toBe(1)
  })

  // Auditoría 2026-12-26, F-006 / U-060: si la respuesta del cobro no vuelve, la caja no queda trabada. El cajero
  // deja de esperarla (el pedido NO se corta: el backend puede estar terminando) y la respuesta, si llega, se respeta.
  describe('soltarCobro (F-006)', () => {
    const vInicial = ventaCon([ITEM_COCA_3], 1, 3, 450_000)
    const cobrada: ResultadoCobroTicket = { venta: { ...vInicial, estado: 'Confirmada' }, pagos: [], vueltoCentavos: 0, efectivoRecibidoCentavos: 450_000, imprimir: false }
    const pedido = { pagos: [{ medio: 'EFECTIVO' as const, montoCentavos: 450_000, efectivoRecibidoCentavos: 450_000 }] }

    function colgado() {
      let ok!: (r: ResultadoCobroTicket) => void
      let falla!: (e: unknown) => void
      const promesa = new Promise<ResultadoCobroTicket>((res, rej) => {
        ok = res
        falla = rej
      })
      return { promesa, ok, falla }
    }

    it('sin un cobro esperando no hace nada', async () => {
      const s = crearEstadoTicket(clienteFalso({ obtener: [vInicial] }), crearAudioFalso())
      await s.cargar()
      expect(s.soltarCobro()).toBe(false)
      expect(s.estado.enviando).toBe(false)
    })

    it('libera la caja sin cortar el pedido; si la respuesta llega bien, la venta quedó cobrada y se relee el ticket', async () => {
      const audio = crearAudioFalso()
      const h = colgado()
      const c = clienteFalso({ obtener: [vInicial, vInicial, null], cobrar: () => h.promesa })
      const s = crearEstadoTicket(c, audio)
      await s.cargar()
      const p = s.cobrar(pedido)
      expect(s.estado.enviando).toBe(true)

      expect(s.soltarCobro()).toBe(true)
      expect(s.estado.enviando).toBe(false)
      expect(s.soltarCobro()).toBe(false) // ya estaba suelto
      await s.cargar() // la caja relee: todavía figura el ticket
      expect(s.estado.venta).toEqual(vInicial)
      expect(c.cobrar).toHaveBeenCalledTimes(1)

      h.ok(cobrada)
      expect(await p).toEqual(cobrada)
      await vi.waitFor(() => expect(c.obtener).toHaveBeenCalledTimes(3)) // se relee: en pantalla podía haber otra cosa
      expect(s.estado.venta).toBeNull()
      expect(s.estado.enviando).toBe(false)
      expect(audio.llamadas).toEqual(['ok'])
    })

    it('si la respuesta tardía es un error, no suena ni pisa lo que hay en pantalla', async () => {
      const audio = crearAudioFalso()
      const h = colgado()
      const s = crearEstadoTicket(clienteFalso({ obtener: [vInicial], cobrar: () => h.promesa }), audio)
      await s.cargar()
      const p = s.cobrar(pedido)
      s.soltarCobro()

      h.falla(new ErrorApi('sin_conexion', 'x', 0))
      expect(await p).toBeNull()
      expect(audio.llamadas).toEqual([])
      expect(s.estado.error).toBeNull()
      expect(s.estado.venta).toEqual(vInicial)
    })

    it('la respuesta tardía no le saca el «enviando» a lo que se esté haciendo después', async () => {
      const h = colgado()
      const otro = colgado()
      let n = 0
      const c = clienteFalso({ obtener: [vInicial], cobrar: () => (n++ === 0 ? h.promesa : otro.promesa) })
      const s = crearEstadoTicket(c, crearAudioFalso())
      await s.cargar()
      const p1 = s.cobrar(pedido)
      s.soltarCobro()
      const p2 = s.cobrar(pedido) // el cajero, después de mirar, cobra de nuevo
      expect(s.estado.enviando).toBe(true)

      h.falla(new ErrorApi('sin_conexion', 'x', 0))
      expect(await p1).toBeNull()
      expect(s.estado.enviando).toBe(true) // sigue el segundo

      otro.ok(cobrada)
      expect(await p2).toEqual(cobrada)
      expect(s.estado.enviando).toBe(false)
    })
  })

  it('cancelar (F11) exitoso suena audio.ok(), vacía el ticket; error offline suena audio.error() y preserva', async () => {
    const audio = crearAudioFalso()
    const vInicial = ventaCon([ITEM_COCA_3], 1, 3, 450_000)
    const cancelada = { ...vInicial, estado: 'Cancelada' }
    const c = clienteFalso({
      obtener: [vInicial, vInicial],
      cancelar: vi
        .fn()
        .mockRejectedValueOnce(new ErrorApi('sin_conexion', 'Sin conexión', 0))
        .mockResolvedValueOnce(cancelada),
    })
    const s = crearEstadoTicket(c, audio)
    await s.cargar()

    expect(await s.cancelar('Cliente desistió')).toBeNull()
    expect(audio.errores).toBe(1)
    expect(s.estado.venta).toEqual(vInicial)

    const ok = await s.cancelar('Cliente desistió')
    expect(ok).toEqual(cancelada)
    expect(audio.llamadas).toEqual(['error', 'ok'])
    expect(s.estado.venta).toBeNull()
    expect(s.estado.itemSeleccionadoId).toBeNull()
    expect(s.estado.error).toBeNull()
  })
})

// T-PC3-04: establecerVenta limpia los CUIT de la factura del ticket anterior.
describe('ticket store: cuitsFactura (T-PC3-04)', () => {
  it('establecerVenta(null) limpia cuitsFactura', () => {
    const s = crearEstadoTicket(clienteFalso({}), crearAudioFalso())
    s.estado.cuitsFactura = [{ cuit: '20300000011', razonSocial: 'A' }]
    s.establecerVenta(null)
    expect(s.estado.cuitsFactura).toEqual([])
  })
})

// T-DIS-04 F4 (RN-21): el Ajuste distingue un error de PIN (queda en la ventanita) de otro (va al modal) por el código.
describe('ticket store: agregarAjuste guarda el código del error', () => {
  it('codigoError con el código del backend y limpio al reintentar bien', async () => {
    const agregarAjuste = vi
      .fn()
      .mockRejectedValueOnce(new ErrorApi('ajuste_invalido', 'El descuento no puede superar el total.', 400))
      .mockResolvedValueOnce(ventaCon([], null, 0, 0))
    const s = crearEstadoTicket({ ...clienteFalso(), agregarAjuste }, crearAudioFalso())
    const pedido = { tipo: 'DESCUENTO', alcance: 'TOTAL', modo: 'IMPORTE', valor: 100, pin: '1234' } as const
    expect(await s.agregarAjuste(pedido)).toBe(false)
    expect(s.estado.codigoError).toBe('ajuste_invalido')
    expect(await s.agregarAjuste(pedido)).toBe(true)
    expect(s.estado.codigoError).toBeNull()
  })
})
