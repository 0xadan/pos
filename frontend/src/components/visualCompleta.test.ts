// Revisión visual completa del 2026-12-28 (FIX-20261228-visual-completa): lo que cambia en Conciliación, Informes,
// Deudores y Auditoría. Puntos 62, 71, 76 y 99 del informe.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { render } from 'svelte/server'
import PanelCuit from './conciliacion/PanelCuit.svelte'
import { estadoDeudor } from '../lib/clientesVista'
import type { Cliente } from '../lib/clientesApi'
import type { TotalesCuit } from '../lib/conciliacionApi'

const fuente = (ruta: string) => readFileSync(new URL(ruta, import.meta.url), 'utf8')

const totales = (topeAnualCentavos: number | null): TotalesCuit =>
  ({
    cuit: '20123456786',
    razonSocial: 'Almacén',
    facturasCentavos: 0,
    notasCreditoCentavos: 0,
    facturadoCentavos: 0,
    facturadoPorCCentavos: 0,
    cobradoDigitalCentavos: 0,
    tope: { topeAnualCentavos, facturado12MesesCentavos: 960_000_000, enTramiteCentavos: 0, nivel: 'amarilla', porcentajePb: topeAnualCentavos === null ? null : 9_600 },
  }) as unknown as TotalesCuit

describe('Conciliación: el tope se lee sin pasar el mouse', () => {
  // RN-02, RF-89
  it('con tope cargado, los montos están a la vista', () => {
    const h = render(PanelCuit, { props: { totales: totales(1_000_000_000), mes: '2026-12' } }).body
    expect(h).toMatch(/data-testid="cuit-tope-montos"[^>]*>\$9\.600\.000 de \$10\.000\.000</)
  })
  // RN-02
  it('sin tope, un botón lleva a cargarlo', () => {
    const h = render(PanelCuit, { props: { totales: totales(null), mes: '2026-12' } }).body
    expect(h).toContain('Falta cargar el tope')
    expect(h).toContain('href="#/configuracion/facturacion"')
    expect(h).toContain('Cargar el tope')
  })
})

describe('Informe de ventas', () => {
  // RF-64: el número de arriba no cierra con «Por medio» si no dice lo devuelto.
  it('las dos caras dicen lo devuelto al lado de lo vendido', () => {
    const s = fuente('./ModalInformeVentas.svelte')
    expect(s.match(/\{@render devuelto\(\)\}/g)).toHaveLength(2)
    expect(s).toContain('informe.devolucionesCentavos > 0')
  })
  // RF-64: «Ver este mes» no se ofrece cuando ya se está viendo este mes.
  it('«Ver este mes» solo con otro período elegido', () => {
    expect(fuente('./ModalInformeVentas.svelte')).toContain('{#if desde !== mes.desde || hasta !== mes.hasta}<Boton tamano="encabezado" onclick={verEsteMes}>')
  })
})

describe('Deudores y Auditoría', () => {
  // RF-37: deber dentro del plazo no es «Al día» con tilde verde.
  it('quien debe sin vencer figura «Dentro del plazo», en gris y sin ícono', () => {
    const c = (saldoCentavos: number) => ({ activo: true, saldoCentavos, estadoDeuda: 'ok', antiguedad: null, plazoEfectivoDias: null }) as unknown as Cliente
    expect(estadoDeudor(c(1_960_000))).toEqual({ tono: 'apagado', texto: 'Dentro del plazo', sinIcono: true })
    expect(estadoDeudor(c(0))).toEqual({ tono: 'listo', texto: 'Al día' })
  })
  // RF-46
  it('el filtro de autorización dice de qué son «todas»', () => {
    expect(fuente('./auditoria/PanelAuditoria.svelte')).toContain("{ id: 'todos', nombre: 'Todas las autorizaciones' }")
  })
})
