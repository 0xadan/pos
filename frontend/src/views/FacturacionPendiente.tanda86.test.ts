// Propuesta 0151 (A) y 0161 punto 28: el panel de arriba de Facturas cuenta lo que espera y no repite la pestaña.
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'

const estado = vi.hoisted(() => ({ datos: null as unknown }))
const red = vi.hoisted(() => ({ enLinea: true }))
vi.mock('../lib/enLinea.svelte', () => ({ internet: red, observarInternet: vi.fn(() => () => {}) }))
vi.mock('../stores/facturacionPendiente.svelte', () => ({
  clientePendientes: {},
  facturacionPendiente: {
    get estado() {
      return { datos: estado.datos, cargando: false, error: null }
    },
    cargar: vi.fn(),
    observar: vi.fn(),
  },
}))

const vacio = { comprobantes: [], eventos: [], omitidos: [], descartados: [] }
const venta = (id: number) => ({ eventoId: id, ventaId: id, creado: '2026-12-20T12:00:00Z' })
const comprobante = (id: number) => ({
  id,
  tipoCbte: 11,
  cuit: '20123456786',
  puntoVenta: 3,
  numero: null,
  ventaId: id,
  montoCentavos: 500_000,
  creado: '2026-12-12T12:00:00Z',
  intentos: 1,
  motivo: 'RECHAZADO',
  estado: 'RechazadaARCA',
  rechazo: [],
  receptor: { docTipo: 99, docNroEnmascarado: '0', condicionIva: 5 },
  acciones: ['reenviar', 'descartar'],
})

async function html(datos: unknown): Promise<string> {
  estado.datos = datos
  const { default: Vista } = await import('./FacturacionPendiente.svelte')
  return render(Vista).body
}

describe('Facturas sin comprobantes trabados', () => {
  it('con ventas esperando lo dice y no dice que salieron todas', async () => {
    const h = await html({ ...vacio, omitidos: [venta(1)] })
    expect(h).toContain('Hay 1 venta que todavía espera su factura.')
    // Un botón a la pestaña, sin repetir la lista abajo.
    expect(h).toContain('data-testid="ver-sin-factura"')
    expect(h).toContain('Ver la venta')
    expect(h).not.toContain('data-testid="lista-omitidos"')
    expect(h).not.toContain('Todas las facturas salieron.')
  })
  it('las descartadas no cuentan', async () => {
    const h = await html({ ...vacio, descartados: [{ comprobanteId: 4, ventaId: 4, creado: '2026-12-20T12:00:00Z', descartado: '2026-12-21T12:00:00Z', motivo: 'x' }] })
    expect(h).toContain('Todas las facturas salieron.')
  })
})

describe('Facturas pendientes', () => {
  // Reloj fijo: la fecha lleva el año cuando no es la del año en curso.
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['Date'] })
    vi.setSystemTime(new Date('2026-12-14T15:00:00Z'))
  })
  afterEach(() => {
    vi.useRealTimers()
  })
  it('«Corregir y reenviar» está solo en el detalle y el cartel dice solo la fecha', async () => {
    const h = await html({ ...vacio, comprobantes: [comprobante(1), comprobante(2)] })
    expect(h).toContain('El más viejo es del 12/12.')
    expect(h).not.toContain('comprobantes sin salir')
    expect(h).not.toContain('data-testid="reenviar-1"')
    expect(h).toContain('data-testid="detalle-reenviar-1"')
  })
  // RF-09, ADR 0045: sin número no se escribe «número reservado —», y el plazo se sigue diciendo.
  it('sin número todavía lo dice, y avisa el plazo de 5 días', async () => {
    const h = await html({ ...vacio, comprobantes: [comprobante(1)] })
    expect(h).toContain('todavía sin número')
    expect(h).not.toContain('número reservado')
    expect(h).toContain('A los 5 días sin salir se vence y traba la serie.')
  })
  // RF-09: el aviso de sin internet no promete nada para las rechazadas.
  it('sin internet, solo promete las que esperan a ARCA', async () => {
    const espera = { ...comprobante(2), estado: 'PendienteCAE', motivo: 'EN_TRAMITE', acciones: ['reintentar'], reintentable: true }
    red.enLinea = false
    const solas = await html({ ...vacio, comprobantes: [espera] })
    const mezcla = await html({ ...vacio, comprobantes: [comprobante(1), espera] })
    const rechazada = await html({ ...vacio, comprobantes: [comprobante(1)] })
    red.enLinea = true
    expect(solas).toContain('Sin internet: las facturas salen solas cuando vuelva.')
    expect(mezcla).toContain('las que esperan a ARCA salen solas cuando vuelva. Las rechazadas o trabadas, no.')
    expect(rechazada).not.toContain('Sin internet')
    expect(await html({ ...vacio, comprobantes: [espera] })).not.toContain('Sin internet')
  })
})
