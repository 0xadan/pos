// F-105: una sola lista de pantallas. Toda pantalla de Gestión tiene vista y permiso, y el hash lleva a la de siempre.
import { describe, expect, it } from 'vitest'
import app from '../App.svelte?raw'
import vistaOfertas from '../views/Ofertas.svelte?raw'
import { NAV_GESTION, esPantallaGestion, hashControlRedirigido, pantallaPermitida } from '../lib/gestion'
import { rutaDe } from './ruta.svelte'

const GESTION = ['hoy', 'clientes', 'productos', 'ofertas', 'etiquetas', 'compras', 'configuracion', 'cobros-recibidos', 'facturacion-pendiente', 'conciliacion', 'lotes-tarjeta', 'informes', 'asistente']
const OTRAS = ['primer-uso', 'prueba-ram', 'prueba-teclas', 'visor-cliente']
// T-NUE-161, RF-100 (fila 65): «ofertas» deja de estar vedada, por Sorteos. Sus subrutas de ofertas las devuelve a la caja la vista.
const VEDADAS = ['hoy', 'compras', 'conciliacion', 'lotes-tarjeta', 'asistente', 'configuracion']

describe('rutaDe', () => {
  it.each([...GESTION, ...OTRAS])('#/%s es su pantalla, también con subruta', (p) => {
    expect(rutaDe(`#/${p}`)).toBe(p)
    expect(rutaDe(`#/${p}/12`)).toBe(p)
  })
  it.each(['', '#/', '#/inicio', '#/no-existe', '#/control', '#/muestra-base', '#/Productos'])('«%s» es el inicio', (hash) => {
    expect(rutaDe(hash)).toBe('inicio')
  })
  it('#/control se redirige antes a la pestaña de Informes', () => {
    expect(hashControlRedirigido('#/control/x')).toBe('#/informes/control/x')
  })
})

describe('pantallas de Gestión', () => {
  it('son esas y ninguna más; el menú solo nombra pantallas que existen', () => {
    for (const p of GESTION) expect(esPantallaGestion(p), p).toBe(true)
    for (const p of [...OTRAS, 'inicio', 'control']) expect(esPantallaGestion(p), p).toBe(false)
    for (const i of NAV_GESTION) expect(GESTION).toContain(i.id)
  })
  it.each(GESTION)('«%s» tiene vista propia', (p) => {
    const mapa = app.slice(app.indexOf('const VISTAS_GESTION'), app.indexOf('const vistaMuestra'))
    const clave = p.includes('-') ? `'${p}':` : `${p}:`
    expect(mapa).toContain(`${clave} () => import('./views/`)
    if (p === 'facturacion-pendiente') expect(mapa).toContain("import('./views/FacturacionPendiente.svelte')")
  })
  it('las vedadas al Cajero existen; el resto las ve cualquiera', () => {
    for (const p of VEDADAS) expect(GESTION).toContain(p)
    for (const p of GESTION) {
      expect(pantallaPermitida(p, 'CAJERO'), p).toBe(!VEDADAS.includes(p))
      expect(pantallaPermitida(p, 'DUENO'), p).toBe(true)
      expect(pantallaPermitida(p, null), p).toBe(true)
    }
  })
  // La subruta no la decide pantallaPermitida: la veda está en la vista (y la cubren las e2e).
  it('#/ofertas/nueva y #/ofertas/<id> siguen vedadas al Cajero: la vista lo devuelve a la caja (RN-21)', () => {
    expect(vistaOfertas).toMatch(/esCajero && ruta\.partes\[0\] !== undefined && ruta\.partes\[0\] !== 'sorteos'\) location\.replace\('#\/'\)/)
  })
})
