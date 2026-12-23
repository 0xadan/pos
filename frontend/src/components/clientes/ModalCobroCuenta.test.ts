// RF-21, RF-44, RN-15, RN-21, RN-22, ADR 0062, T-DIS-12 (propuesta 0058): el cobro de cuenta de la ficha es el mismo modal
// que Alt+W. El repo no tiene librería de componentes: se vigila la fuente para que nadie arme un segundo flujo (que
// perdería la `clave_solicitud` o cobraría dos veces); el flujo en sí lo prueban stores/flujoCobroCC.svelte.test.ts y Playwright.
import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { MENSAJE_SIN_TURNO_COBRO } from '../../lib/cobroCuentaVista'

const leer = (ruta: string) => readFileSync(new URL(ruta, import.meta.url), 'utf8')
const ficha = leer('./ModalCobroCuenta.svelte')
const caja = leer('../ModalCobroCC.svelte')
const clienteFicha = leer('./CuentaClientePanel.svelte')

describe('ModalCobroCuenta (ficha) = ModalCobroCC con el cliente fijo', () => {
  it('abre el modal de la caja con el cliente de la ficha, sin «Cambiar», y le pasa las cuentas de cobro', () => {
    expect(ficha).toContain('<ModalCobroCC')
    expect(ficha).toContain('clientePreseleccionadoId={cliente.id}')
    expect(ficha).toContain('clienteFijo')
    expect(ficha).toContain('{cuentas}')
    expect(caja).toContain('onCambiar={clienteFijo ? undefined : abrirBuscador}')
  })

  it('no arma un segundo flujo ni manda el pago por su cuenta: solo ModalCobroCC cobra, y siempre por el flujo con clave', () => {
    expect(ficha).not.toContain('crearFlujoCobroCC')
    expect(ficha).not.toContain('registrarPago')
    expect(caja.match(/crearFlujoCobroCC\(/g)).toHaveLength(1)
    expect(caja).toContain('await flujo.cobrar(')
    expect(caja).not.toMatch(/await clientesApi\.registrarPago\(/)
  })

  it('el Cajero con medio digital pide el PIN del Dueño: la ficha monta la ventanita y le da Enter, Esc y Alt+V (RN-21)', () => {
    expect(caja).toContain("exigePin: (m) => m !== 'EFECTIVO' && operador.estado.rol === 'CAJERO'")
    expect(ficha).toContain('<VentanaPin')
    expect(ficha).toContain('ventanaPin.cancelar()')
    expect(ficha).toContain('ventanaPinRef?.confirmar()')
  })

  it('mientras se envía no se cierra (Esc, Alt+V ni ✕) y la ráfaga del lector no confirma (RN-15)', () => {
    expect(ficha).toContain('if (operando) return')
    expect(ficha).toContain('if (esDeRafaga(ev)) return')
  })

  it('«Ver cuenta» tras el 409 relee la ficha en vez de navegar', () => {
    expect(caja).toContain('if (onVerCuenta) onVerCuenta(id)')
    expect(ficha).toContain('onVerCuenta=')
  })
})

describe('CuentaClientePanel: «Cobrar» sin turno', () => {
  it('avisa «Abrí el turno para cobrar.» y no abre el modal', () => {
    expect(MENSAJE_SIN_TURNO_COBRO).toBe('Abrí el turno para cobrar.')
    expect(clienteFicha).toContain('onclick={() => void abrirCobro()}')
    expect(clienteFicha).toMatch(/if \(!turnoAbierto\) \{\s*avisoTurno = MENSAJE_SIN_TURNO_COBRO\s*return\s*\}/)
  })
})
