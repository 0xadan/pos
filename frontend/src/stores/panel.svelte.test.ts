// RF-28 (genéricos), RF-63 (panel lateral con Más usados y pestañas dinámicas),
// RF-27 (Alt+1..Alt+5), RNF-03 (recarga completa al reconectar WebSocket),
// HU-02: pruebas Vitest del store de panel lateral con runas y cliente falso.
// Importar el store no dispara pedidos HTTP. Plan T-PC1-12.
//
// Contrato que asumen estas pruebas (frontend/src/stores/panel.svelte.ts):
//
//   export interface EstadoPanelDatos {
//     panel: PanelLateral | null
//     cargando: boolean
//     pestanaActiva: number
//     error: string | null
//   }
//   export interface EstadoPanel {
//     readonly estado: EstadoPanelDatos
//     cargar(): Promise<void>
//     limpiar(): void
//     alCambiarEstadoTurno(carga: CargaTurno): void
//     alCambiarConexion(e: EstadoConexion, turnoAbierto: boolean): void
//     seleccionarPestana(indice: number): void
//   }
//   export function crearEstadoPanel(cliente: ClientePanel): EstadoPanel
//   export const clientePanel: ClientePanel
//   export const panel: EstadoPanel
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import type { CategoriaPanel, ClientePanel, PanelLateral, ProductoCodigoCaja, ProductoPanel } from '../lib/panel'
import { crearEstadoPanel } from './panel.svelte'

function producto(parcial: Partial<ProductoPanel> & { productoId: number; nombre: string }): ProductoPanel {
  return {
    posicion: null,
    tipo: 'PESABLE',
    codigoGenerico: null,
    plu: 101,
    precioVentaCentavos: null,
    precioKgCentavos: 1_200_000,
    categoriaId: 3,
    categoriaNombre: 'Fiambrería',
    rubroId: 2,
    rubroNombre: 'Fiambrería',
    activo: true,
    fotoUrl: null,
    ...parcial,
  }
}

function categoria(id: number, nombre: string, atajo: string | null, productos: ProductoPanel[]): CategoriaPanel {
  return {
    categoriaId: id,
    categoriaNombre: nombre,
    // T-DIS-07 D1: el store agrupa por rubro; acá cada categoría es su propio rubro (mismo id y nombre),
    // así la forma cargada es igual a la recibida.
    rubroId: id,
    rubroNombre: nombre,
    atajo,
    productos,
  }
}

const PANEL_CON_6_CATEGORIAS: PanelLateral = {
  turnoId: 1,
  masUsados: [
    producto({ posicion: 1, productoId: 1, nombre: 'Fiambres', tipo: 'PRECIO_LIBRE', codigoGenerico: '01', plu: null, precioKgCentavos: null }),
    producto({ posicion: 2, productoId: 11, nombre: 'Jamón cocido', plu: 101, precioKgCentavos: 1_200_000 }),
  ],
  categorias: [
    categoria(3, 'Fiambrería', 'Alt+2', [producto({ productoId: 11, nombre: 'Jamón cocido', plu: 101 })]),
    categoria(4, 'Panadería', 'Alt+3', [
      producto({ productoId: 2, nombre: 'Pan', tipo: 'PRECIO_LIBRE', codigoGenerico: '02', plu: null, precioKgCentavos: null, categoriaId: 4, categoriaNombre: 'Panadería' }),
    ]),
    categoria(5, 'Verdulería', 'Alt+4', [
      producto({ productoId: 4, nombre: 'Verdulería', tipo: 'PRECIO_LIBRE', codigoGenerico: '04', plu: null, precioKgCentavos: null, categoriaId: 5, categoriaNombre: 'Verdulería' }),
    ]),
    categoria(2, 'Almacén', 'Alt+5', [
      producto({ productoId: 5, nombre: 'Huevos', tipo: 'PRECIO_LIBRE', codigoGenerico: '05', plu: null, precioKgCentavos: null, categoriaId: 2, categoriaNombre: 'Almacén' }),
    ]),
    categoria(6, 'Bebidas y Copetín', null, [producto({ productoId: 30, nombre: 'Aceitunas', plu: 310, precioKgCentavos: 650_000, categoriaId: 6, categoriaNombre: 'Bebidas y Copetín' })]),
    categoria(7, 'Rotisería', null, [producto({ productoId: 31, nombre: 'Pollo arrollado', plu: 350, precioKgCentavos: 900_000, categoriaId: 7, categoriaNombre: 'Rotisería' })]),
  ],
}

const PANEL_REDUCIDO: PanelLateral = {
  turnoId: 1,
  masUsados: PANEL_CON_6_CATEGORIAS.masUsados,
  categorias: PANEL_CON_6_CATEGORIAS.categorias.slice(0, 2),
}

function clienteFalso(op: {
  obtener?: Array<PanelLateral | Error>
  consultarCodigo?: (codigo: string) => Promise<ProductoCodigoCaja>
} = {}) {
  const respuestas = [...(op.obtener ?? [PANEL_CON_6_CATEGORIAS])]
  return {
    obtener: vi.fn(async (): Promise<PanelLateral> => {
      const r = respuestas.length > 1 ? respuestas.shift() : respuestas[0]
      if (r === undefined) throw new Error('cliente falso sin respuesta')
      if (r instanceof Error) throw r
      return r
    }),
    consultarCodigo: vi.fn(
      op.consultarCodigo ??
        (async () => {
          throw new Error('consultarCodigo inesperado')
        }),
    ),
  } satisfies ClientePanel
}

// RF-20, RF-63, RNF-03: ciclo de turno y recarga al reconectar WS.
describe('panel store: ciclo de turno y recarga al reconectar WS', () => {
  it('pide el panel sin turno (C-Sin-turno); carga al abrir, limpia al cerrar y recarga al reconectar', async () => {
    const c = clienteFalso({ obtener: [PANEL_REDUCIDO, PANEL_CON_6_CATEGORIAS, PANEL_REDUCIDO] })
    const s = crearEstadoPanel(c)

    expect(s.estado.panel).toBeNull()
    expect(s.estado.pestanaActiva).toBe(0)
    expect(s.estado.cargando).toBe(false)

    s.alCambiarEstadoTurno('cargando')
    s.alCambiarEstadoTurno('sin_turno')
    s.alCambiarEstadoTurno('error')
    s.alCambiarConexion('conectado', false)
    expect(c.obtener).toHaveBeenCalledTimes(1)

    // Abrir turno carga el panel.
    s.alCambiarEstadoTurno('abierto')
    await vi.waitFor(() => expect(s.estado.panel).toEqual(PANEL_CON_6_CATEGORIAS))
    expect(c.obtener).toHaveBeenCalledTimes(2)

    // Repetir abierto o conectado no vuelve a pedir.
    s.alCambiarEstadoTurno('abierto')
    s.alCambiarConexion('conectado', true)
    expect(c.obtener).toHaveBeenCalledTimes(2)

    // Seleccionar pestaña 4 (Alt+5) y reconectar WS → recarga panel actualizado (RNF-03).
    s.seleccionarPestana(4)
    expect(s.estado.pestanaActiva).toBe(4)

    s.alCambiarConexion('sin_conexion', true)
    s.alCambiarConexion('conectado', true)
    await vi.waitFor(() => expect(s.estado.panel).toEqual(PANEL_REDUCIDO))
    expect(c.obtener).toHaveBeenCalledTimes(3)
    // Como ahora hay solo 2 categorías (índices 0..2), pestanaActiva 4 vuelve a 0.
    expect(s.estado.pestanaActiva).toBe(0)

    // Al volver a sin_turno limpia pestaña y vuelve a pedir el panel (se ve apagado).
    s.seleccionarPestana(1)
    expect(s.estado.pestanaActiva).toBe(1)
    s.alCambiarEstadoTurno('sin_turno')
    expect(s.estado.panel).toBeNull()
    expect(c.obtener).toHaveBeenCalledTimes(4)
    expect(s.estado.pestanaActiva).toBe(0)
    expect(s.estado.error).toBeNull()
  })

  it('sin_turno limpia sin error; otros errores quedan en estado.error; respuestas viejas no pisan', async () => {
    const cErr = clienteFalso({
      obtener: [
        new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0),
        new ErrorApi('sin_turno', 'Abrí la caja con F antes de vender.', 409),
      ],
    })
    const sErr = crearEstadoPanel(cErr)
    await sErr.cargar()
    expect(sErr.estado.error).toBe('Sin conexión con el sistema.')
    expect(sErr.estado.cargando).toBe(false)

    await sErr.cargar()
    expect(sErr.estado.panel).toBeNull()
    expect(sErr.estado.error).toBeNull()

    // Lectura vieja que llega después de limpiar() se descarta.
    let resolver!: (p: PanelLateral) => void
    const cLento = {
      obtener: vi.fn(
        () =>
          new Promise<PanelLateral>((r) => {
            resolver = r
          }),
      ),
      consultarCodigo: vi.fn(async () => {
        throw new Error('no usado')
      }),
    } satisfies ClientePanel
    const sLento = crearEstadoPanel(cLento)
    const carga = sLento.cargar()
    expect(sLento.estado.cargando).toBe(true)
    sLento.limpiar()
    resolver(PANEL_CON_6_CATEGORIAS)
    await carga
    expect(sLento.estado.panel).toBeNull()
    expect(sLento.estado.cargando).toBe(false)
  })
})

// RF-27, RF-63, HU-02: seleccionarPestana para Alt+1..Alt+5, adicionales (> 5) y fuera de rango.
describe('panel store: seleccionarPestana', () => {
  it('cambia entre Más usados (0), Alt+2..Alt+5 (1..4) y pestañas adicionales (5, 6)', async () => {
    const s = crearEstadoPanel(clienteFalso({ obtener: [PANEL_CON_6_CATEGORIAS] }))
    await s.cargar()
    expect(s.estado.pestanaActiva).toBe(0)

    for (const idx of [0, 1, 2, 3, 4, 5, 6]) {
      s.seleccionarPestana(idx)
      expect(s.estado.pestanaActiva).toBe(idx)
    }
  })

  it('ignora índices fuera de rango, no enteros o sin panel cargado', async () => {
    const sSinPanel = crearEstadoPanel(clienteFalso())
    sSinPanel.seleccionarPestana(0)
    sSinPanel.seleccionarPestana(1)
    expect(sSinPanel.estado.pestanaActiva).toBe(0)

    const s = crearEstadoPanel(clienteFalso({ obtener: [PANEL_REDUCIDO] }))
    await s.cargar()
    s.seleccionarPestana(2) // válida (2da categoría)
    expect(s.estado.pestanaActiva).toBe(2)

    for (const invalido of [-1, 3, 4, 99, 1.5, Number.NaN]) {
      s.seleccionarPestana(invalido)
      expect(s.estado.pestanaActiva).toBe(2)
    }
  })
})

// T-DIS-07 tanda 1, D1: al cargar, las píldoras son rubros (agruparPorRubro) y pestanaActiva se acota a ellas.
describe('panel store: píldoras por rubro (T-DIS-07 D1)', () => {
  const dosDelMismoRubro: PanelLateral = {
    turnoId: 1,
    masUsados: [],
    categorias: [
      { ...categoria(3, 'Fiambrería', 'Alt+2', []), rubroId: 2, rubroNombre: 'Fiambrería' },
      { ...categoria(2, 'Almacén', 'Alt+3', []), rubroId: 1, rubroNombre: 'Almacén' },
      { ...categoria(6, 'Bebidas y Copetín', null, []), rubroId: 1, rubroNombre: 'Almacén' },
    ],
  }

  it('dos categorías del mismo rubro quedan en una píldora', async () => {
    const s = crearEstadoPanel(clienteFalso({ obtener: [dosDelMismoRubro] }))
    await s.cargar()
    expect(s.estado.panel?.categorias.map((c) => c.categoriaNombre)).toEqual(['Fiambrería', 'Almacén'])
  })

  it('pestanaActiva fuera de rango tras agrupar vuelve a Más usados', async () => {
    const s = crearEstadoPanel(clienteFalso({ obtener: [PANEL_CON_6_CATEGORIAS, dosDelMismoRubro] }))
    await s.cargar()
    s.seleccionarPestana(5)
    await s.cargar()
    expect(s.estado.pestanaActiva).toBe(0)
  })
})
