// RN-21, RF-32, T-PC4-02 tanda 3: la barra y el menú «Gestión» del Cajero no traen «Compras» (las rutas de
// compras y proveedores están vedadas, 403 sin_permiso). El Dueño (verificado o no) y el estado sin cargar ven todo.
//
// Contrato (frontend/src/lib/gestion.ts):
//   export type RolGestion = 'DUENO' | 'CAJERO' | null          // null = el operador todavía no cargó
//   export function navGestionPara(rol: RolGestion): readonly ItemNavGestion[]   // NAV_GESTION sin 'compras' para CAJERO
//   export function pantallaPermitida(pantalla: string, rol: RolGestion): boolean // 'compras' con Cajero → false
import { describe, expect, it } from 'vitest'
import { NAV_GESTION, navGestionPara, pantallaPermitida } from './gestion'

describe('navGestionPara', () => {
  // T-NUE-161 (fila 65): el Cajero suma «Ofertas», donde solo ve Sorteos.
  it('Cajero: sin Hoy, Compras, Asistente ni Configuración (vedadas, RN-21), y el resto en el mismo orden', () => {
    expect(navGestionPara('CAJERO').map((i) => i.id)).toEqual(['productos', 'ofertas', 'etiquetas', 'clientes', 'cobros-recibidos', 'facturacion-pendiente', 'informes'])
  })
  it('Dueño y sin cargar: la barra completa', () => {
    expect(navGestionPara('DUENO')).toEqual(NAV_GESTION)
    expect(navGestionPara(null)).toEqual(NAV_GESTION)
  })
})

describe('pantallaPermitida', () => {
  it('el Cajero no entra al asistente y sí a informes (solo Ventas)', () => {
    expect(pantallaPermitida('asistente', 'CAJERO')).toBe(false)
    expect(pantallaPermitida('asistente', 'DUENO')).toBe(true)
    expect(pantallaPermitida('informes', 'CAJERO')).toBe(true)
  })

  // T-NUE-161, RN-21: el Cajero entra a «Ofertas» por Sorteos; las ofertas siguen vedadas en la vista (Ofertas.svelte
  // devuelve sus subrutas a la caja sin pedir /api/ofertas; lo cubren las e2e).
  it('el Cajero entra a ofertas por Sorteos; el Dueño y el estado sin cargar también', () => {
    expect(pantallaPermitida('ofertas', 'CAJERO')).toBe(true)
    expect(pantallaPermitida('ofertas', 'DUENO')).toBe(true)
    expect(pantallaPermitida('ofertas', null)).toBe(true)
  })

  it('el Cajero no entra a compras (ni a #/compras/…) y sí al resto', () => {
    expect(pantallaPermitida('compras', 'CAJERO')).toBe(false)
    expect(pantallaPermitida('conciliacion', 'CAJERO')).toBe(false)
    expect(pantallaPermitida('conciliacion', 'DUENO')).toBe(true)
    expect(pantallaPermitida('configuracion', 'CAJERO')).toBe(false)
    expect(pantallaPermitida('configuracion', 'DUENO')).toBe(true)
    expect(pantallaPermitida('control', 'DUENO')).toBe(true)
    for (const p of ['productos', 'clientes', 'etiquetas', 'cobros-recibidos', 'facturacion-pendiente', 'informes']) {
      expect(pantallaPermitida(p, 'CAJERO')).toBe(true)
    }
  })
  it('el Dueño entra a todo', () => {
    for (const i of NAV_GESTION) expect(pantallaPermitida(i.id, 'DUENO')).toBe(true)
  })
})
