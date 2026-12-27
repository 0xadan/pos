// T-DIS-01 Tanda 4a. F3. Módulo nuevo `teclado/despachoCaja.ts`: la tabla AccionCaja -> manejador
// que reemplaza la cadena de `if (accion === …)` de `alTeclear` (CajaPC.svelte L1772-1871).
// RN-15 RF-27. Cada acción de ACCIONES_IMPLEMENTADAS tiene manejador y se llama solo el suyo.
//
// Contrato fijado:
//   export const ACCIONES_DESPACHABLES: readonly AccionCaja[]   // todas las de `AccionCaja` menos 'ninguna'
//   export type Manejadores = Record<Exclude<AccionCaja, 'ninguna'>, (ev: KeyboardEvent) => unknown>
//   export function crearDespachoCaja(m: Manejadores): (accion: AccionCaja, ev: KeyboardEvent) => void
//     - llama a UN solo manejador, `m[accion](ev)`, con el evento (abrir_busqueda y cambiar_pestana lo usan);
//     - 'ninguna' no llama a ninguno;
//     - si falta un manejador, crearDespachoCaja lanza un Error cuyo mensaje contiene el nombre de la acción.
// El agrupamiento de billete_*/justo (un manejador por acción) y de proveedor_*/cierre_* (mismo efecto)
// queda adentro de la vista: cada acción tiene su propia entrada en la tabla.
import { readFileSync } from 'node:fs'
import { describe, expect, it, vi } from 'vitest'
import { ACCIONES_IMPLEMENTADAS } from './acciones'
import type { AccionCaja } from './caja'
import { ACCIONES_DESPACHABLES, crearDespachoCaja, type Manejadores } from './despachoCaja'

/** Acciones que `accionCaja` (teclado/caja.ts) devuelve para cada atajo implementado. */
const ACCION_POR_ATAJO: Record<string, AccionCaja[]> = {
  fondo_fijo: ['abrir_modal', 'reintentar'],
  buscar_articulo: ['abrir_busqueda'],
  buscar_nombre: ['abrir_busqueda'],
  buscar_referencia: ['abrir_busqueda'],
  ayuda: ['abrir_ayuda'],
  volver: ['cerrar_busqueda', 'cancelar'],
  borrar_item: ['suprimir'],
  sumar_uno: ['sumar_uno'],
  restar_uno: ['restar_uno'],
  linea_anterior: ['subir'],
  linea_siguiente: ['bajar'],
  panel_pestana_1: ['cambiar_pestana'],
  panel_pestana_2: ['cambiar_pestana'],
  panel_pestana_3: ['cambiar_pestana'],
  panel_pestana_4: ['cambiar_pestana'],
  panel_pestana_5: ['cambiar_pestana'],
  medio_efectivo: ['elegir_efectivo'],
  medio_transferencia: ['elegir_transferencia', 'sin_cuenta_transferencia'],
  medio_qr: ['elegir_qr', 'sin_cuenta_qr'],
  medio_tarjeta: ['elegir_tarjeta', 'sin_cuenta_tarjeta'],
  medio_fiado: ['elegir_fiado', 'fiado_apagado'],
  consultar_precio: ['abrir_consultor'],
  ver_espera: ['ver_espera'],
  enviar_espera: ['enviar_espera'],
  asignar_cliente: ['abrir_asignar_cliente', 'no_disponible'],
  cobro_cuenta_corriente: ['abrir_cobro_cc', 'no_disponible'],
  cobrar: ['abrir_cobro'],
  cancelar_ticket: ['cancelar_ticket'],
  billete_1000: ['billete_1000'],
  billete_2000: ['billete_2000'],
  billete_10000: ['billete_10000'],
  billete_20000: ['billete_20000'],
  justo: ['justo'],
  confirmar_imprimir: ['confirmar_imprimir'],
  reimprimir_ultimo: ['reimprimir_ultimo'],
  retiro: ['abrir_retiro'],
  ingreso_valores: ['abrir_ingreso'],
  pago_proveedores: ['abrir_pago_proveedor'],
  declaracion_caja: ['abrir_declaracion'],
  cierre_x: ['abrir_cierre_x'],
  cierre_z: ['abrir_cierre_z', 'avisar_ticket_en_curso'],
  reimprimir_cierres: ['abrir_reimprimir_cierre'],
  recargo: ['abrir_recargo'],
  descuento: ['abrir_descuento'],
  abrir_cajon: ['abrir_cajon'],
  consultar_ventas: ['abrir_consultar_ventas'],
  etiquetas: ['abrir_etiquetas'],
  reportes: ['abrir_informe_ventas'],
  alternar_factura: ['alternar_factura'],
  cambiar_usuario: ['abrir_operador'], // T-PC4-02: U (RF-32, HU-03)
  stock_articulo: ['ver_stock'], // T-PC6-04: Alt+S (RF-19)
}

const tabla = JSON.parse(readFileSync(new URL('../lib/testdata/despachoCaja.json', import.meta.url), 'utf8')) as Record<string, unknown>

function manejadoresEspia(): { m: Manejadores; espias: Record<string, ReturnType<typeof vi.fn>> } {
  const espias: Record<string, ReturnType<typeof vi.fn>> = {}
  for (const a of ACCIONES_DESPACHABLES) espias[a] = vi.fn()
  return { m: espias as unknown as Manejadores, espias }
}
const ev = { key: 'x' } as KeyboardEvent

describe('despachoCaja: cada atajo implementado llega a un manejador (T-DIS-01 F3)', () => {
  it('la tabla de atajos de la prueba cubre exactamente ACCIONES_IMPLEMENTADAS (y despachoCaja.json)', () => {
    expect(Object.keys(ACCION_POR_ATAJO).sort()).toEqual([...ACCIONES_IMPLEMENTADAS].sort())
    expect(Object.keys(tabla).sort()).toEqual([...ACCIONES_IMPLEMENTADAS].sort())
  })

  it('ACCIONES_DESPACHABLES no repite ni incluye ninguna', () => {
    expect(new Set(ACCIONES_DESPACHABLES).size).toBe(ACCIONES_DESPACHABLES.length)
    expect(ACCIONES_DESPACHABLES).not.toContain('ninguna')
  })

  it.each(Object.entries(ACCION_POR_ATAJO))('%s: sus acciones están en la tabla', (_atajo, acciones) => {
    for (const a of acciones) expect(ACCIONES_DESPACHABLES).toContain(a)
  })

  it.each([...ACCIONES_DESPACHABLES])('%s llama solo a su manejador, con el evento', (accion) => {
    const { m, espias } = manejadoresEspia()
    crearDespachoCaja(m)(accion, ev)
    for (const [nombre, e] of Object.entries(espias)) {
      if (nombre === accion) {
        expect(e).toHaveBeenCalledTimes(1)
        expect(e).toHaveBeenCalledWith(ev)
      } else {
        expect(e).not.toHaveBeenCalled()
      }
    }
  })

  it("'ninguna' no llama a ningún manejador", () => {
    const { m, espias } = manejadoresEspia()
    crearDespachoCaja(m)('ninguna', ev)
    for (const e of Object.values(espias)) expect(e).not.toHaveBeenCalled()
  })
})

describe('despachoCaja: acción sin manejador falla con su nombre (T-DIS-01 F3)', () => {
  it.each([...ACCIONES_DESPACHABLES])('falta %s', (accion) => {
    const { m } = manejadoresEspia()
    const incompleto: Record<string, unknown> = { ...m }
    delete incompleto[accion]
    expect(() => crearDespachoCaja(incompleto as unknown as Manejadores)).toThrow(accion)
  })
})

// N-24 (propuestas 0141 y 0142): J es «Agregar»; la tabla dice lo que hace hoy.
describe('despachoCaja.json: J', () => {
  it('anota la parte escrita', () => {
    expect((tabla.justo as { observable: string }).observable).toBe('agregar:1000')
  })
})
