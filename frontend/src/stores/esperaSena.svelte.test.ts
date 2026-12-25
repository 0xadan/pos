// RF-02, RN-15, CP-98 (propuesta 0138): fila «Este ticket», qué hace Enter, números y seña en la lista de espera.
import { describe, expect, it, vi } from 'vitest'
import { ErrorApi } from '../lib/api'
import { crearAudioFalso } from '../lib/audio'
import type { ClienteEspera, ResultadoListarEspera } from '../lib/espera'
import type { VentaTicket } from '../lib/ticket'
import { crearEstadoEspera } from './espera.svelte'

function venta(id: number, hora: string, sena?: string): VentaTicket {
  return {
    id, numeroTicket: id, turnoId: 1, estado: 'Pausada', fechaHora: `2026-12-25T${hora}:00.000Z`, totalBrutoCentavos: 100, ajustesCentavos: 0,
    totalFinalCentavos: 100, unidades: 1, ultimoItemId: id * 10,
    items: [{ id: id * 10, productoId: 1, tipo: 'PRODUCTO', descripcion: 'Yerba', cantidadMilesimas: 1000, unidadesPorPack: 1, precioUnitarioCentavos: 100, importeCentavos: 100 }],
    ...(sena === undefined ? {} : { sena }),
  }
}
const VIEJO = venta(1, '13:12', 'fue a buscar pan')
const NUEVO = venta(2, '13:27')

function armar(op: { abierto?: VentaTicket | null; listar?: () => Promise<ResultadoListarEspera>; guardar?: (id: number, s: string) => Promise<VentaTicket> } = {}) {
  let abierto = op.abierto ?? null
  const establecerVenta = vi.fn((v: VentaTicket | null) => void (abierto = v))
  const cliente = {
    listar: vi.fn(op.listar ?? (async () => ({ tickets: [NUEVO, VIEJO], cantidad: 2 }))),
    pausar: vi.fn(async () => ({ pausada: NUEVO, enEspera: 3 })),
    retomar: vi.fn(async (id: number) => ({ venta: venta(id, '13:00'), autoPausada: null, enEspera: 1 })),
  } satisfies ClienteEspera
  const guardarSena = vi.fn(op.guardar ?? (async (id: number, s: string) => venta(id, '13:27', s || undefined)))
  const audio = crearAudioFalso()
  const s = crearEstadoEspera(cliente, { establecerVenta }, audio, { actual: () => abierto, guardarSena })
  return { s, cliente, guardarSena, establecerVenta, audio, ponerAbierto: (v: VentaTicket | null) => void (abierto = v) }
}

describe('espera: qué hace Enter (CP-98)', () => {
  it('con productos queda marcado «Este ticket», también antes de que cargue la lista', async () => {
    const { s } = armar({ abierto: venta(9, '14:00') })
    const p = s.abrir()
    expect(s.objetivo()).toEqual({ tipo: 'actual', id: 9 })
    await p
    expect(s.enActual).toBe(true)
    expect(s.objetivo()).toEqual({ tipo: 'actual', id: 9 })
  })

  it('con el ticket vacío queda marcado el último guardado; antes de cargar, Enter no apunta a ninguno', async () => {
    const { s } = armar()
    const p = s.abrir()
    expect(s.objetivo()).toBeNull()
    await p
    expect(s.objetivo()).toEqual({ tipo: 'ticket', id: 2 })
  })

  it('al reabrir no queda a mano la lista vieja', async () => {
    let resolver: ((r: ResultadoListarEspera) => void) | undefined
    let vez = 0
    const { s } = armar({
      listar: () => (vez++ === 0 ? Promise.resolve({ tickets: [NUEVO, VIEJO], cantidad: 2 }) : new Promise((r) => (resolver = r))),
    })
    await s.abrir()
    s.cerrar()
    const p = s.abrir()
    expect(s.estado.tickets).toEqual([])
    expect(s.objetivo()).toBeNull()
    expect(s.ticketNumero(1)).toBeNull()
    resolver!({ tickets: [VIEJO], cantidad: 1 })
    await p
    expect(s.objetivo()).toEqual({ tipo: 'ticket', id: 1 })
  })

  it('las flechas dan la vuelta: ↑ desde «Este ticket» va al último y ↓ vuelve', async () => {
    const { s } = armar({ abierto: venta(9, '14:00') })
    await s.abrir()
    s.moverSeleccion(1)
    expect(s.objetivo()).toEqual({ tipo: 'ticket', id: 1 })
    s.moverSeleccion(-1)
    expect(s.enActual).toBe(true)
    s.moverSeleccion(-1)
    expect(s.objetivo()).toEqual({ tipo: 'ticket', id: 2 })
    s.moverSeleccion(1)
    expect(s.objetivo()).toEqual({ tipo: 'actual', id: 9 })
  })

  it('con un solo guardado, ↑ y ↓ dejan marcado «Este ticket»', async () => {
    const { s } = armar({ abierto: venta(9, '14:00'), listar: async () => ({ tickets: [VIEJO], cantidad: 1 }) })
    await s.abrir()
    s.moverSeleccion(-1)
    expect(s.objetivo()).toEqual({ tipo: 'ticket', id: 1 })
    s.moverSeleccion(1)
    expect(s.objetivo()).toEqual({ tipo: 'actual', id: 9 })
  })

  it('1 a 9 son las filas de arriba abajo; uno que no existe no da nada', async () => {
    const { s } = armar({ abierto: venta(9, '14:00') })
    await s.abrir()
    expect(s.ticketNumero(1)).toBe(1)
    expect(s.ticketNumero(2)).toBe(2)
    expect(s.ticketNumero(3)).toBeNull()
  })

  it('al recargar la lista el marcado sigue siendo el mismo ticket', async () => {
    const listas = [[NUEVO, VIEJO], [NUEVO, VIEJO, venta(3, '13:00')]]
    const { s } = armar({ listar: async () => ({ tickets: listas.length > 1 ? listas.shift()! : listas[0], cantidad: 2 }) })
    await s.abrir()
    s.seleccionar(0)
    expect(s.objetivo()).toEqual({ tipo: 'ticket', id: 1 })
    await s.cargar()
    expect(s.objetivo()).toEqual({ tipo: 'ticket', id: 1 })
  })
})

describe('espera: seña (RF-02, CP-98)', () => {
  it('la de un ticket guardado se guarda y la ventana queda abierta con ese ticket marcado', async () => {
    const { s, guardarSena, establecerVenta } = armar()
    await s.abrir()
    s.editarSena()
    expect(s.estado.editando).toBe(2)
    s.escribirSena('  campera   roja ')
    expect(await s.guardarSena()).toBe(true)
    expect(guardarSena).toHaveBeenCalledWith(2, 'campera roja')
    expect(s.estado.tickets[1].sena).toBe('campera roja')
    expect(s.estado).toMatchObject({ abierto: true, editando: null, seleccion: 1 })
    expect(establecerVenta).not.toHaveBeenCalled()
  })

  it('sin cambios no pide nada; vacía la quita; Esc la deja como estaba', async () => {
    const { s, guardarSena } = armar()
    await s.abrir()
    s.editarSena(1)
    expect(s.estado.textoFila).toBe('fue a buscar pan')
    expect(await s.guardarSena()).toBe(true)
    expect(guardarSena).not.toHaveBeenCalled()
    s.editarSena(1)
    s.escribirSena('otra')
    s.dejarSena()
    expect(s.estado.editando).toBeNull()
    expect(s.estado.tickets[0].sena).toBe('fue a buscar pan')
    s.editarSena(1)
    s.escribirSena('')
    await s.guardarSena()
    expect(guardarSena).toHaveBeenCalledWith(1, '')
    expect(s.estado.tickets[0].sena).toBeUndefined()
  })

  it('si el servidor la rechaza avisa, suena y deja seguir escribiendo', async () => {
    const { s, audio } = armar({ guardar: async () => { throw new ErrorApi('datos_invalidos', 'La seña puede tener hasta 30 letras.', 400) } })
    await s.abrir()
    s.editarSena()
    s.escribirSena('x'.repeat(31))
    expect(await s.guardarSena()).toBe(false)
    expect(s.estado.error).toBe('La seña puede tener hasta 30 letras.')
    expect(s.estado).toMatchObject({ editando: 2, enviando: false })
    expect(audio.errores).toBe(1)
    // El error no es de la carga: la lista sigue ahí.
    expect(s.estado.listaCargada).toBe(true)
  })

  it('la de «Este ticket» se guarda en el ticket abierto solo si cambió', async () => {
    const { s, guardarSena, establecerVenta } = armar({ abierto: venta(9, '14:00', 'gorra') })
    await s.abrir()
    s.editarSena()
    expect(s.estado.editando).toBe('actual')
    expect(s.senaActual).toBe('gorra')
    expect(await s.guardarSenaActual()).toBe(true)
    expect(guardarSena).not.toHaveBeenCalled()
    s.escribirSena('gorra azul')
    expect(await s.guardarSenaActual()).toBe(true)
    expect(guardarSena).toHaveBeenCalledWith(9, 'gorra azul')
    expect(establecerVenta).toHaveBeenCalledWith(expect.objectContaining({ id: 9, sena: 'gorra azul' }))
  })

  it('pasar a otra fila no pierde lo escrito en «Este ticket»; Esc sí lo deja como estaba', async () => {
    const { s } = armar({ abierto: venta(9, '14:00') })
    await s.abrir()
    s.editarSena()
    s.escribirSena('gorra')
    s.seleccionar(0)
    expect(s.estado.editando).toBeNull()
    expect(s.senaActual).toBe('gorra')
    s.editarSena('actual')
    s.dejarSena()
    expect(s.senaActual).toBe('')
  })
})
