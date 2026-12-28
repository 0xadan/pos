// Auditoría 2026-12-26, U-143: «Opciones y cuotas» es un botón con recuadro, no un texto que parece un enlace.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import { createRawSnippet } from 'svelte'
import CuentasCobro from './CuentasCobro.svelte'

const CUENTA = { id: 3, cuit: '20300000011', nombre: 'MP del local', tipo: 'MERCADOPAGO', activo: true, tieneToken: true, admiteTransferencia: true, admiteQr: true, admiteTarjeta: false }

const lista = (cambio: Record<string, unknown>): string =>
  render(CuentasCobro, {
    props: {
      cuentas: [{ ...CUENTA, ...cambio }],
      llaves: {},
      admin: {}, mp: {}, cobrosApi: {}, facturacionApi: {}, comisionesApi: {},
      guardarLlaves: vi.fn(), rubros: vi.fn(), pedirPin: vi.fn(), recargar: vi.fn(), abrirCuenta: vi.fn(), abrirComisiones: vi.fn(),
    } as never,
  }).body

const insignia = (html: string): string => /data-testid="insignia-cuenta"[\s\S]*?<\/span>/.exec(html)?.[0] ?? ''

describe('CuentasCobro', () => {
  // RF-53, visual completa punto 92: recién conectada no hay nada roto, falta elegir la caja.
  it('conectada sin caja del QR dice qué falta, en amarillo', () => {
    const h = lista({ mpExternalPosId: null })
    expect(h).toContain('Falta la caja del QR')
    expect(h).not.toContain('Revisar')
  })

  it('con la clave rechazada sigue diciendo «Revisar»', () => {
    expect(lista({ mpEstado: 'rechazada', mpExternalPosId: null })).toContain('Revisar')
    expect(insignia(lista({ mpExternalPosId: 'CAJA1' }))).not.toContain('Falta la caja')
  })

  it('«Opciones y cuotas» se ve como botón', () => {
    const html = render(CuentasCobro, {
      props: {
        cuentas: [],
        llaves: {},
        opciones: createRawSnippet(() => ({ render: () => '<div></div>' })),
        // Los clientes no se usan en el HTML inicial.
        admin: {}, mp: {}, cobrosApi: {}, facturacionApi: {}, comisionesApi: {},
        guardarLlaves: vi.fn(), rubros: vi.fn(), pedirPin: vi.fn(), recargar: vi.fn(), abrirCuenta: vi.fn(), abrirComisiones: vi.fn(),
      } as never,
    }).body
    const boton = /<button[^>]*data-testid="ir-cobros-recibidos"[^>]*>/.exec(html)?.[0] ?? ''
    expect(boton).toContain('border-borde-control')
    expect(boton).not.toContain('border-transparent')
  })
})
