// Auditoría 2026-12-26, U-059 con F-009: Configuración perdía lo cargado sin avisar al cambiar de sección o de
// pantalla. Acá va la lógica de «Guardar y salir»; la ventana y el hash van en e2e/configuracion.spec.ts.
import { describe, expect, it, vi } from 'vitest'
import { alIntentarSalir, sinGuardar } from '../../stores/sinGuardar.svelte'
import { detalleDeSalida, GuardadoSeccion, type PanelGuardable } from './guardado.svelte'

function panel(quedaGuardado: boolean): PanelGuardable {
  let inactivo = false
  let estado = ''
  return {
    get inactivo() {
      return inactivo
    },
    deshabilitado: false,
    get estado() {
      return estado
    },
    error: '',
    guardar: () => {
      if (!quedaGuardado) return
      inactivo = true
      estado = 'Guardado.'
    },
  }
}

describe('Configuración: salir con cambios sin guardar', () => {
  it('guardarTodo dice si quedó todo guardado', async () => {
    const bien = new GuardadoSeccion()
    bien.anotar(panel(true))
    expect(await bien.guardarTodo()).toBe(true)
    // PIN cancelado o error en un campo: el panel sigue con cambios.
    const mal = new GuardadoSeccion()
    mal.anotar(panel(false))
    expect(await mal.guardarTodo()).toBe(false)
  })

  it('«Guardar y salir» saca la pregunta antes de guardar (la ventana del PIN va encima) y después sale', async () => {
    sinGuardar.destino = '#/hoy'
    const ir = vi.fn()
    const d = detalleDeSalida(
      'Local y equipos',
      async () => {
        expect(sinGuardar.destino).toBeNull()
        return true
      },
      ir,
    )
    await d.guardar()
    expect(ir).toHaveBeenCalledWith('#/hoy')
    expect(alIntentarSalir('#/configuracion/comercio', '#/hoy')).toBe(true)
  })

  it('si no se pudo guardar, se queda donde estaba', async () => {
    sinGuardar.destino = '#/hoy'
    const ir = vi.fn()
    await detalleDeSalida('Local y equipos', async () => false, ir).guardar()
    expect(ir).not.toHaveBeenCalled()
    expect(sinGuardar.destino).toBeNull()
  })
})
