// T-PC6-06 tanda 1: carga de la pantalla (filtros, «Ver más», vigencia y errores). RF-46, HU-15.
import { describe, expect, it } from 'vitest'
import { ErrorApi } from './api'
import type { ClienteAuditoria, ConsultaAuditoria, EntradaAuditoria, FiltrosAuditoria, PaginaAuditoria } from './auditoriaApi'
import { crearCargaAuditoria } from './auditoriaCarga.svelte'

function e(id: number): EntradaAuditoria {
  return {
    id,
    fechaHora: '2026-12-16T10:05:03-03:00',
    accion: 'RETIRO_CAJA',
    usuario: { id: 2, nombre: 'Ana' },
    autorizante: null,
    dispositivo: { id: 1, nombre: 'Caja PC' },
    entidad: '',
    entidadId: null,
    detalle: {},
  }
}
const pagina = (ids: number[], sig: number | null): PaginaAuditoria => ({ entradas: ids.map(e), siguienteAntesDe: sig })
const FILTROS: FiltrosAuditoria = { acciones: ['RETIRO_CAJA'], usuarios: [{ id: 2, nombre: 'Ana', rol: 'CAJERO', activo: true }] }
const AHORA = new Date('2026-12-16T15:00:00Z')

/** Cliente de pruebas: cada `listar` queda pendiente hasta que la prueba lo resuelve. */
function clienteManual() {
  const consultas: ConsultaAuditoria[] = []
  const pendientes: Array<{ ok: (p: PaginaAuditoria) => void; mal: (x: unknown) => void }> = []
  const cliente: ClienteAuditoria = {
    listar(c) {
      consultas.push(c)
      return new Promise((ok, mal) => pendientes.push({ ok, mal }))
    },
    async filtros() {
      return FILTROS
    },
  }
  return { cliente, consultas, pendientes }
}

const tick = () => new Promise((r) => setTimeout(r, 0))

describe('crearCargaAuditoria', () => {
  it('arranca en los últimos 7 días, pide la primera página con límite 100 y carga el catálogo', async () => {
    const m = clienteManual()
    const c = crearCargaAuditoria(m.cliente, { ahora: AHORA })
    const p = c.iniciar()
    await tick()
    expect(m.consultas).toEqual([{ desde: '2026-12-10', hasta: '2026-12-16', limite: 100 }])
    m.pendientes[0].ok(pagina([3, 2], 2))
    await p
    expect(c.vista.estado).toBe('listo')
    expect(c.vista.entradas.map((x) => x.id)).toEqual([3, 2])
    expect(c.vista.siguiente).toBe(2)
    expect(c.vista.catalogo).toEqual(FILTROS)
  })

  it('«Ver más» agrega sin repetir y pide con antesDe; en la última página no hay más', async () => {
    const m = clienteManual()
    const c = crearCargaAuditoria(m.cliente, { ahora: AHORA })
    const p = c.iniciar()
    await tick()
    m.pendientes[0].ok(pagina([3, 2], 2))
    await p
    const q = c.verMas()
    expect(m.consultas[1]).toEqual({ desde: '2026-12-10', hasta: '2026-12-16', limite: 100, antesDe: 2 })
    m.pendientes[1].ok(pagina([2, 1], null))
    await q
    expect(c.vista.entradas.map((x) => x.id)).toEqual([3, 2, 1])
    expect(c.vista.siguiente).toBeNull()
    await c.verMas()
    expect(m.consultas).toHaveLength(2)
  })

  it('un error de «Ver más» no borra lo ya cargado', async () => {
    const m = clienteManual()
    const c = crearCargaAuditoria(m.cliente, { ahora: AHORA })
    const p = c.iniciar()
    await tick()
    m.pendientes[0].ok(pagina([3, 2], 2))
    await p
    const q = c.verMas()
    m.pendientes[1].mal(new ErrorApi('error_interno', 'Algo falló. Probá de nuevo.', 500))
    await q
    expect(c.vista.estado).toBe('listo')
    expect(c.vista.entradas).toHaveLength(2)
    expect(c.vista.errorMas).toBe('Algo falló. Probá de nuevo.')
    expect(c.vista.masCargando).toBe(false)
    expect(c.vista.siguiente).toBe(2)
  })

  it('cambiar un filtro recarga desde la primera página con los parámetros nuevos', async () => {
    const m = clienteManual()
    const c = crearCargaAuditoria(m.cliente, { ahora: AHORA })
    const p = c.iniciar()
    await tick()
    m.pendientes[0].ok(pagina([3, 2], 2))
    await p
    c.filtros.accion = 'RETIRO_CAJA'
    c.filtros.usuarioId = '2'
    const r = c.recargar()
    expect(m.consultas[1]).toEqual({ desde: '2026-12-10', hasta: '2026-12-16', limite: 100, accion: 'RETIRO_CAJA', usuarioId: 2 })
    m.pendientes[1].ok(pagina([9], null))
    await r
    expect(c.vista.entradas.map((x) => x.id)).toEqual([9])
  })

  it('una respuesta vieja no pisa la nueva (filtro cambiado rápido)', async () => {
    const m = clienteManual()
    const c = crearCargaAuditoria(m.cliente, { ahora: AHORA })
    const a = c.recargar()
    c.filtros.accion = 'RETIRO_CAJA'
    const b = c.recargar()
    m.pendientes[1].ok(pagina([9], null))
    await b
    m.pendientes[0].ok(pagina([1, 2, 3], null))
    await a
    expect(c.vista.entradas.map((x) => x.id)).toEqual([9])
  })

  it('«Ver más» que vuelve después de una recarga se descarta', async () => {
    const m = clienteManual()
    const c = crearCargaAuditoria(m.cliente, { ahora: AHORA })
    const p = c.recargar()
    m.pendientes[0].ok(pagina([3, 2], 2))
    await p
    const mas = c.verMas()
    const rec = c.recargar()
    m.pendientes[2].ok(pagina([7], null))
    await rec
    m.pendientes[1].ok(pagina([1], null))
    await mas
    expect(c.vista.entradas.map((x) => x.id)).toEqual([7])
    expect(c.vista.siguiente).toBeNull()
  })

  it('403 sin_permiso: aviso con el texto del servidor y sin tabla', async () => {
    const m = clienteManual()
    const c = crearCargaAuditoria(m.cliente, { ahora: AHORA })
    const p = c.recargar()
    m.pendientes[0].mal(new ErrorApi('sin_permiso', 'Esto lo puede hacer solo el Dueño.', 403))
    await p
    expect(c.vista.estado).toBe('sinPermiso')
    expect(c.vista.mensaje).toBe('Esto lo puede hacer solo el Dueño.')
  })

  it('otro fallo: error con «Reintentar»; reintentar vuelve a pedir y se recupera', async () => {
    const m = clienteManual()
    const c = crearCargaAuditoria(m.cliente, { ahora: AHORA })
    const p = c.iniciar()
    await tick()
    m.pendientes[0].mal(new ErrorApi('sin_conexion', 'Sin conexión con el sistema.', 0))
    await p
    expect(c.vista.estado).toBe('error')
    expect(c.vista.mensaje).toBe('No se pudo cargar la auditoría.')
    const r = c.iniciar()
    await tick()
    expect(c.vista.estado).toBe('cargando')
    m.pendientes[1].ok(pagina([], null))
    await r
    expect(c.vista.estado).toBe('listo')
    expect(c.vista.entradas).toEqual([])
  })

  it('400 de fechas: el mensaje del servidor queda bajo los chips y la lista anterior sigue', async () => {
    const m = clienteManual()
    const c = crearCargaAuditoria(m.cliente, { ahora: AHORA })
    const p = c.recargar()
    m.pendientes[0].ok(pagina([3], null))
    await p
    c.filtros.desde = '2026-12-16'
    c.filtros.hasta = '2026-12-01'
    const r = c.recargar()
    m.pendientes[1].mal(new ErrorApi('datos_invalidos', 'La fecha desde no puede ser posterior a la fecha hasta.', 400))
    await r
    expect(c.vista.estado).toBe('listo')
    expect(c.vista.errorRango).toBe('La fecha desde no puede ser posterior a la fecha hasta.')
    expect(c.vista.entradas.map((x) => x.id)).toEqual([3])
  })

  it('una fecha a medio tipear (año < 2000) no pide nada', async () => {
    const m = clienteManual()
    const c = crearCargaAuditoria(m.cliente, { ahora: AHORA })
    c.filtros.desde = '0002-12-01'
    await c.recargar()
    expect(m.consultas).toHaveLength(0)
  })

  it('el catálogo que falla no tira la pantalla (los desplegables quedan en Todas / Todos)', async () => {
    const m = clienteManual()
    m.cliente.filtros = async () => {
      throw new ErrorApi('error_interno', 'Algo falló. Probá de nuevo.', 500)
    }
    const c = crearCargaAuditoria(m.cliente, { ahora: AHORA })
    const p = c.iniciar()
    await tick()
    m.pendientes[0].ok(pagina([1], null))
    await p
    expect(c.vista.estado).toBe('listo')
    expect(c.vista.catalogo).toBeNull()
  })
})
