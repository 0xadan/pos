// T-PC6-06 tanda 1: HTML inicial de las piezas de Auditoría con `render` de svelte/server (como gestion.test.ts);
// el comportamiento (abrir, elegir, recargar) está en lib/auditoriaCarga.test.ts y lib/listaDesplegable.test.ts, y
// el recorrido con clics en la e2e de la tanda 2 (HU-15).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { FilaAuditoria } from '../../lib/auditoriaVista'
import { itemsDetalle } from '../../lib/auditoriaVista'
import FiltrosAuditoria from './FiltrosAuditoria.svelte'
import ListaDesplegable from './ListaDesplegable.svelte'
import TablaAuditoria from './TablaAuditoria.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const noop = () => {}

const OPCIONES = [
  { valor: '', nombre: 'Todos' },
  { valor: '2', nombre: 'Ana' },
  { valor: '4', nombre: 'Lucas', baja: true },
]

function fila(id: number, detalle: Record<string, unknown> = {}, extra: Partial<FilaAuditoria> = {}): FilaAuditoria {
  return { id, fecha: '16/12 10:05', accion: 'Devolución', usuario: 'Ana', autorizo: 'Dueño', dispositivo: 'Caja PC', detalle: itemsDetalle(detalle), ...extra }
}

describe('ListaDesplegable', () => {
  const props = { id: 'u', etiqueta: 'Usuario', opciones: OPCIONES, valor: '', onElegir: noop, ancho: 'w-[9.375em]', anchoLista: 'w-[13.75em]' }
  it('cerrada: etiqueta, valor elegido, combobox con aria y sin lista', () => {
    const h = render(ListaDesplegable, { props }).body
    expect(texto(h)).toBe('Usuario Todos')
    expect(h).toContain('role="combobox"')
    expect(h).toContain('aria-haspopup="listbox"')
    expect(h).toContain('aria-expanded="false"')
    expect(h).not.toContain('role="listbox"')
  })
  it('abierta: listbox con una opción por valor, la elegida con «✓» y aria-selected, y «De baja» en el inactivo', () => {
    const h = render(ListaDesplegable, { props: { ...props, valor: '2', abiertaInicial: true } }).body
    expect(h).toContain('aria-expanded="true"')
    expect(h).toContain('role="listbox"')
    expect(h.match(/role="option"/g)).toHaveLength(3)
    expect(h.match(/aria-selected="true"/g)).toHaveLength(1)
    expect(h.match(/✓/g)).toHaveLength(1)
    expect(h).toContain('shadow-desplegable')
    expect(texto(h)).toContain('Lucas De baja')
    expect(texto(h)).toContain('Ana ✓')
  })
  it('una opción vacía elegida muestra Todos', () => {
    expect(texto(render(ListaDesplegable, { props: { ...props, valor: 'no-existe' } }).body)).toBe('Usuario Todos')
  })
})

describe('FiltrosAuditoria', () => {
  const catalogo = { acciones: ['RETIRO_CAJA', 'CIERRE_Z'], usuarios: [{ id: 2, nombre: 'Ana', rol: 'CAJERO', activo: true }] }
  it('chips de período, «Otro rango» y los dos desplegables con etiqueta', () => {
    const h = render(FiltrosAuditoria, { props: { desde: '2026-12-17', hasta: '2026-12-17', accion: '', usuarioId: '', catalogo, onCambio: noop, hoy: '2026-12-17' } }).body
    expect(texto(h)).toBe('Hoy Ayer Esta semana Otro rango Acción Todas Usuario Todos')
    expect(h).toMatch(/aria-checked="true"[^>]*data-testid="auditoria-periodo-pildora-hoy"|data-testid="auditoria-periodo-pildora-hoy"[^>]*aria-checked="true"/)
  })
  it('con filtros elegidos muestra los rótulos', () => {
    const h = render(FiltrosAuditoria, { props: { desde: '2026-12-14', hasta: '2026-12-17', accion: 'CIERRE_Z', usuarioId: '2', catalogo, onCambio: noop, hoy: '2026-12-17' } }).body
    expect(texto(h)).toContain('Acción Cierre Z')
    expect(texto(h)).toContain('Usuario Ana')
  })
  it('error de fechas: «✕ …» bajo los campos', () => {
    const h = render(FiltrosAuditoria, {
      props: { desde: '2026-12-16', hasta: '2026-12-01', accion: '', usuarioId: '', catalogo: null, errorRango: 'La fecha desde no puede ser posterior a la fecha hasta.', onCambio: noop, hoy: '2026-12-17' },
    }).body
    expect(texto(h)).toContain('✕ La fecha desde no puede ser posterior a la fecha hasta.')
  })
})

describe('TablaAuditoria', () => {
  const base = { hayMas: false, onVerMas: noop }
  it('cabecera, filas y «Detalle» cerrado (aria-expanded=false)', () => {
    const h = render(TablaAuditoria, { props: { ...base, filas: [fila(1, { motivo: 'x' }), fila(2, {}, { autorizo: '—', accion: 'Retiro' })] } }).body
    expect(texto(h)).toContain('Fecha Acción Usuario Autorizó Dónde')
    expect(texto(h)).toContain('16/12 10:05 Devolución Ana Dueño Caja PC Detalle')
    expect(texto(h)).toContain('Retiro Ana — Caja PC Detalle')
    expect(h.match(/aria-expanded="false"/g)).toHaveLength(2)
    expect(h).not.toContain('data-testid="auditoria-detalle-1"')
  })
  it('sin detalle el botón queda apagado; con detalle, no', () => {
    const h = render(TablaAuditoria, { props: { ...base, filas: [fila(1, { motivo: 'x' }), fila(2, {})] } }).body
    expect(h).toMatch(/<button[^>]*disabled[^>]*data-testid="auditoria-detalle-boton-2"|<button[^>]*data-testid="auditoria-detalle-boton-2"[^>]*disabled/)
    expect(h).not.toMatch(/<button[^>]*disabled[^>]*data-testid="auditoria-detalle-boton-1"|<button[^>]*data-testid="auditoria-detalle-boton-1"[^>]*disabled/)
  })
  it('fila abierta: aria-expanded=true, fila en seleccion y bloque en suave con los pares', () => {
    const f = fila(1, { devolucion_id: 312, total: false, monto_centavos: 120000, motivo: 'Vencido' })
    const h = render(TablaAuditoria, { props: { ...base, filas: [f, fila(2, { a: 1 })], abiertasInicial: [1] } }).body
    expect(h.match(/aria-expanded="true"/g)).toHaveLength(1)
    expect(h).toContain('bg-seleccion')
    expect(h).toContain('bg-suave')
    expect(texto(h)).toContain('Devolución 312 Total No Monto $1.200 Motivo Vencido')
  })
  it('varias abiertas a la vez', () => {
    const h = render(TablaAuditoria, { props: { ...base, filas: [fila(1, { a: 1 }), fila(2, { b: 2 })], abiertasInicial: [1, 2] } }).body
    expect(h.match(/aria-expanded="true"/g)).toHaveLength(2)
  })
  it('el detalle hostil sale escapado, nunca como HTML', () => {
    const h = render(TablaAuditoria, { props: { ...base, filas: [fila(1, { motivo: '<img src=x onerror=alert(1)>' })], abiertasInicial: [1] } }).body
    expect(h).not.toContain('<img')
    expect(h).toContain('&lt;img src=x onerror=alert(1)>')
  })
  it('lista: un renglón por elemento', () => {
    const h = render(TablaAuditoria, { props: { ...base, filas: [fila(1, { items: ['Arroz', 'Fideos'] })], abiertasInicial: [1] } }).body
    expect(texto(h)).toContain('Items Arroz Fideos')
  })
  it('vacía: cabecera y «No hay acciones en ese período.»', () => {
    const h = render(TablaAuditoria, { props: { ...base, filas: [] } }).body
    expect(texto(h)).toContain('Fecha Acción Usuario Autorizó Dónde')
    expect(texto(h)).toContain('No hay acciones en ese período.')
    expect(h).toContain('aria-live="polite"')
  })
  it('vacía con un filtro elegido: «Ninguna acción coincide», no «No hay acciones»', () => {
    const h = render(TablaAuditoria, { props: { ...base, filas: [], conFiltro: true } }).body
    expect(texto(h)).toContain('Ninguna acción coincide con el filtro.')
    expect(texto(h)).not.toContain('No hay acciones en ese período.')
  })
  it('«Ver más» solo si hay otra página; con error de «Ver más» lo avisa sin borrar filas', () => {
    expect(render(TablaAuditoria, { props: { ...base, filas: [fila(1)] } }).body).not.toContain('Ver más')
    const h = render(TablaAuditoria, { props: { ...base, hayMas: true, errorMas: 'Algo falló. Probá de nuevo.', filas: [fila(1)] } }).body
    expect(texto(h)).toContain('✕ Algo falló. Probá de nuevo. Ver más')
    expect(texto(h)).toContain('Devolución')
  })
})
