// T-PC6-06 tanda 1: HTML inicial de las piezas de Auditoría con `render` de svelte/server (como gestion.test.ts);
// el comportamiento (abrir, elegir, recargar) está en lib/auditoriaCarga.test.ts, y
// el recorrido con clics en la e2e de la tanda 2 (HU-15).
import { render } from 'svelte/server'
import { describe, expect, it } from 'vitest'
import type { FilaAuditoria } from '../../lib/auditoriaVista'
import { itemsDetalle } from '../../lib/auditoriaVista'
import TablaAuditoria from './TablaAuditoria.svelte'

const texto = (h: string) => h.replace(/<!--[^>]*-->/g, '').replace(/<[^>]+>/g, ' ').replace(/\s+/g, ' ').trim()
const noop = () => {}

function fila(id: number, detalle: Record<string, unknown> = {}, extra: Partial<FilaAuditoria> = {}): FilaAuditoria {
  return { id, fecha: '16/12 10:05', accion: 'Devolución', usuario: 'Ana', autorizo: 'Dueño', dispositivo: 'Caja PC', detalle: itemsDetalle(detalle), ...extra }
}

describe('TablaAuditoria', () => {
  const base = { hayMas: false, onVerMas: noop }
  it('cabecera, filas y el detalle cerrado (aria-expanded=false)', () => {
    const h = render(TablaAuditoria, { props: { ...base, filas: [fila(1, { motivo: 'x' }), fila(2, {}, { autorizo: '—', accion: 'Retiro' })] } }).body
    expect(texto(h)).toContain('Cuándo Qué se hizo Quién Autorizó Dónde Detalle')
    expect(texto(h)).toContain('16/12 10:05 Devolución Ana Dueño Caja PC Motivo: x')
    expect(texto(h)).toContain('Retiro Ana — Caja PC —')
    expect(h.match(/aria-expanded="false"/g)).toHaveLength(1)
    expect(h).not.toContain('data-testid="auditoria-detalle-1"')
  })
  it('sin detalle no hay botón; con detalle, sí', () => {
    const h = render(TablaAuditoria, { props: { ...base, filas: [fila(1, { motivo: 'x' }), fila(2, {})] } }).body
    expect(h).toContain('data-testid="auditoria-detalle-boton-1"')
    expect(h).not.toContain('data-testid="auditoria-detalle-boton-2"')
  })
  it('fila abierta: aria-expanded=true, renglón resaltado y los pares debajo', () => {
    const f = fila(1, { devolucion_id: 312, total: false, monto_centavos: 120000, motivo: 'Vencido' })
    const h = render(TablaAuditoria, { props: { ...base, filas: [f, fila(2, { a: 1 })], abiertasInicial: [1] } }).body
    expect(h.match(/aria-expanded="true"/g)).toHaveLength(1)
    expect(h).toContain('bg-azul-claro')
    expect(h).toContain('data-testid="auditoria-detalle-1"')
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
    expect(texto(h)).toContain('Cuándo Qué se hizo Quién Autorizó Dónde Detalle')
    expect(texto(h)).toContain('No hay acciones en ese período.')
    expect(h).toContain('aria-live="polite"')
  })
  it('vacía con un filtro elegido: «No hay registros con esos filtros», no «No hay acciones»', () => {
    const h = render(TablaAuditoria, { props: { ...base, filas: [], conFiltro: true } }).body
    expect(texto(h)).toContain('No hay registros con esos filtros.')
    expect(texto(h)).not.toContain('No hay acciones en ese período.')
  })
  it('«Ver más» solo si hay otra página; con error de «Ver más» lo avisa sin borrar filas', () => {
    expect(render(TablaAuditoria, { props: { ...base, filas: [fila(1)] } }).body).not.toContain('auditoria-ver-mas')
    const h = render(TablaAuditoria, { props: { ...base, hayMas: true, errorMas: 'Algo falló. Probá de nuevo.', filas: [fila(1)] } }).body
    expect(texto(h)).toContain('Ver más registros Algo falló. Probá de nuevo. Mostrando 1 de —.')
    expect(texto(h)).toContain('Devolución')
  })
})
