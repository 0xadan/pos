// Auditoría 2026-12-26, U-143: «Opciones y cuotas» es un botón con recuadro, no un texto que parece un enlace.
import { describe, expect, it, vi } from 'vitest'
import { render } from 'svelte/server'
import { createRawSnippet } from 'svelte'
import CuentasCobro from './CuentasCobro.svelte'

describe('CuentasCobro', () => {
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
