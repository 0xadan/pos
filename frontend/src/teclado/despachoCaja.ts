// Despacho de las acciones de teclado de la caja (T-DIS-01 Tanda 4a, F3; RN-15,
// RF-27): la tabla AccionCaja -> manejador que reemplaza la cadena de `if` de
// `alTeclear` en CajaPC.svelte. Pura, sin runas. Cada acción tiene su manejador
// (el agrupamiento de billetes o de proveedor/cierre queda en la vista).
import type { AccionCaja } from './caja'

type AccionDespachable = Exclude<AccionCaja, 'ninguna'>

export const ACCIONES_DESPACHABLES: readonly AccionDespachable[] = [
  'abrir_modal', 'confirmar', 'cancelar', 'reintentar', 'cerrar_aviso', 'subir', 'bajar', 'suprimir', 'sumar_uno', 'restar_uno',
  'enviar_codigo', 'crear_producto', 'limpiar_entrada', 'abrir_busqueda', 'cerrar_busqueda', 'abrir_ayuda', 'cambiar_pestana',
  'abrir_consultor', 'elegir_resultado', 'resultado_anterior', 'resultado_siguiente', 'enviar_espera',
  'ver_espera', 'espera_anterior', 'espera_siguiente', 'espera_numero', 'espera_sena', 'consultor_anterior', 'consultor_siguiente', 'abrir_asignar_cliente', 'abrir_cobro_cc',
  'cliente_anterior', 'cliente_siguiente', 'abrir_cobro', 'cancelar_ticket', 'elegir_efectivo',
  'elegir_transferencia', 'elegir_qr', 'elegir_tarjeta', 'elegir_fiado', 'medio_anterior', 'medio_siguiente', 'rubro_anterior', 'rubro_siguiente', 'billete_1000', 'billete_2000',
  'billete_10000', 'billete_20000', 'justo', 'confirmar_imprimir', 'reimprimir_ultimo', 'abrir_retiro',
  'abrir_ingreso', 'abrir_pago_proveedor', 'abrir_declaracion', 'abrir_cierre_x', 'abrir_cierre_z',
  'avisar_ticket_en_curso', 'abrir_reimprimir_cierre', 'cierre_anterior', 'cierre_siguiente',
  'proveedor_anterior', 'proveedor_siguiente', 'abrir_recargo', 'abrir_descuento', 'abrir_cajon',
  'abrir_consultar_ventas', 'abrir_etiquetas', 'alternar_factura', 'abrir_operador', 'ver_stock', 'abrir_informe_ventas',
  'no_disponible', 'sin_cuenta_transferencia', 'sin_cuenta_qr', 'sin_cuenta_tarjeta', 'fiado_apagado',
]

export type Manejadores = Record<AccionDespachable, (ev: KeyboardEvent) => unknown>

/** Devuelve el despachador; falla al crearlo, con el nombre de la acción, si falta un manejador. */
export function crearDespachoCaja(m: Manejadores): (accion: AccionCaja, ev: KeyboardEvent) => void {
  for (const a of ACCIONES_DESPACHABLES) {
    if (typeof m[a] !== 'function') throw new Error(`Falta el manejador de la acción de caja «${a}»`)
  }
  return (accion, ev) => {
    if (accion === 'ninguna') return
    m[accion](ev)
  }
}
