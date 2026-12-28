// RF-02, CP-98 (propuesta 0138, láminas 0138-1 a -3): el botón azul dice lo que hace Enter.
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { VentaTicket } from '../lib/ticket'
import ModalEspera from './ModalEspera.svelte'

// El día de Buenos Aires: con el de UTC, después de las 21 los tickets serían «de mañana».
const HOY = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires' }).format(new Date())

const venta = (id: number, hora: string, extra: Partial<VentaTicket> = {}): VentaTicket => ({
  id, numeroTicket: id, turnoId: 1, estado: 'Pausada', fechaHora: new Date(`${HOY}T${hora}:00.000Z`).toISOString(),
  totalBrutoCentavos: 100, ajustesCentavos: 0, totalFinalCentavos: 584_000, unidades: 1, ultimoItemId: 1,
  items: [{ id: 1, productoId: 1, tipo: 'PRODUCTO', descripcion: 'Yerba', cantidadMilesimas: 1000, unidadesPorPack: 1, precioUnitarioCentavos: 100, importeCentavos: 100 }],
  ...extra,
})
const NADA = {
  tickets: [] as VentaTicket[], actual: null as VentaTicket | null, enActual: false, seleccion: -1, editando: null as 'actual' | number | null, senaActual: '', textoFila: '',
  listaCargada: true, cargando: false, enviando: false, error: null as string | null,
  onReintentar: () => {}, onSeleccionar: () => {}, onSeleccionarActual: () => {}, onEditarSena: () => {}, onEscribirSena: () => {}, onRetomar: () => {}, onConfirmar: () => {}, onCerrar: () => {},
}
const texto = (p: Partial<typeof NADA>): string =>
  render(ModalEspera, { props: { ...NADA, ...p } }).body.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ')

const GUARDADOS = [venta(1, '15:12', { sena: 'fue a buscar pan' }), venta(2, '15:27')]

describe('ModalEspera', () => {
  it('con productos: «Este ticket» primero y el botón lo guarda', () => {
    const h = texto({ tickets: GUARDADOS, seleccion: 1, actual: venta(9, '16:00'), enActual: true })
    expect(h.indexOf('Este ticket')).toBeLessThan(h.indexOf('fue a buscar pan'))
    expect(h).toContain('Guardar este ticket en espera')
  })
  it('con el ticket vacío: sin «Este ticket» y el botón retoma el marcado', () => {
    const h = texto({ tickets: GUARDADOS, seleccion: 1 })
    expect(h).not.toContain('Este ticket')
    // Con dos del mismo minuto la hora no alcanza: se nombra por el número de la fila (U-111).
    expect(h).toMatch(/Retomar el 2, de las \d\d:27/)
    expect(h).toContain('Cambiar la seña')
    expect(h).toContain('Poner una seña')
    expect(h).toContain('Sin cliente')
  })
  it('escribiendo la seña de uno guardado: el botón la guarda', () => {
    const h = texto({ tickets: GUARDADOS, seleccion: 1, editando: 2, textoFila: 'remera azul' })
    expect(h).toContain('dejarla como estaba')
    expect(h).not.toContain('Retomar el 2,')
    expect(h.match(/Guardar la seña/g)).toHaveLength(1)
  })
  it('un error al guardar con la lista vacía no se toma por falla de carga', () => {
    const h = texto({ actual: venta(9, '16:00'), enActual: true, error: 'Hay un cobro en curso.' })
    expect(h).toContain('Hay un cobro en curso.')
    expect(h).toContain('No hay tickets en espera.')
    expect(h).not.toContain('Reintentar')
  })
  it('las teclas dicen solo lo que no tiene botón', () => {
    const h = texto({ tickets: GUARDADOS, seleccion: 1 })
    expect(h).toContain('retomar ese ticket')
    expect(h).toContain('escribir la seña')
    expect(h).not.toContain('retomar el marcado')
    expect(h).not.toContain('elegir')
  })
})
