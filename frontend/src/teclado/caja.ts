// Teclas de la vista de caja para apertura y operación de ticket (RF-20, RF-27,
// sección 5, CP-01, CP-02, CP-25, RN-15, RNF-12). Desde T-PC1-11 los comandos
// salen del mapa de atajos (config/atajos.json) y del modo (Escaneo,
// Búsqueda, Modal); las teclas fijas (dígitos, *, ',', '.', Enter, Esc) no
// dependen del mapa. Pura, sin DOM. T-PC1-09 / T-PC1-10 / T-PC1-11.
// T-PC1-13: en Búsqueda, Enter elige y ↑/↓ mueven la selección (teclas
// fijas); en Escaneo, consultar_precio (V) abre el consultor con o sin turno.
// T-PC1-17: reimprimir_ultimo (P) en Escaneo, con o sin turno.
// T-PC1-18: movimientos (R, Alt+I, Y), F2, X, Z y F6 (reimprimir cierre).
import { parsearMultiplicador } from '../lib/dinero'
import { ACCIONES_IMPLEMENTADAS } from './acciones'
import { accionPara, idDeEvento, type MapaTeclas } from './mapa'
import type { EventoTecla } from './teclasVerificar'

export type AccionCaja =
  | 'abrir_modal'
  | 'confirmar'
  | 'cancelar'
  | 'reintentar'
  | 'cerrar_aviso'
  | 'subir'
  | 'bajar'
  | 'suprimir'
  | 'sumar_uno'
  | 'restar_uno'
  | 'enviar_codigo'
  | 'crear_producto'
  | 'limpiar_entrada'
  | 'abrir_busqueda'
  | 'cerrar_busqueda'
  | 'abrir_ayuda'
  | 'cambiar_pestana'
  | 'abrir_consultor'
  | 'elegir_resultado'
  | 'resultado_anterior'
  | 'resultado_siguiente'
  | 'enviar_espera'
  | 'ver_espera'
  | 'espera_anterior'
  | 'espera_siguiente'
  | 'espera_numero'
  | 'espera_sena'
  | 'consultor_anterior'
  | 'consultor_siguiente'
  | 'abrir_asignar_cliente'
  | 'abrir_cobro_cc'
  | 'cliente_anterior'
  | 'cliente_siguiente'
  | 'abrir_cobro'
  | 'cancelar_ticket'
  | 'elegir_efectivo'
  | 'elegir_transferencia'
  | 'elegir_qr'
  | 'elegir_tarjeta'
  | 'elegir_fiado'
  | 'medio_anterior'
  | 'medio_siguiente'
  | 'rubro_anterior'
  | 'rubro_siguiente'
  | 'billete_1000'
  | 'billete_2000'
  | 'billete_10000'
  | 'billete_20000'
  | 'justo'
  | 'confirmar_imprimir'
  | 'reimprimir_ultimo'
  | 'abrir_retiro'
  | 'abrir_ingreso'
  | 'abrir_pago_proveedor'
  | 'abrir_declaracion'
  | 'abrir_cierre_x'
  | 'abrir_cierre_z'
  | 'avisar_ticket_en_curso'
  | 'abrir_reimprimir_cierre'
  | 'cierre_anterior'
  | 'cierre_siguiente'
  | 'proveedor_anterior'
  | 'proveedor_siguiente'
  | 'abrir_recargo'
  | 'abrir_descuento'
  | 'abrir_cajon'
  | 'abrir_consultar_ventas'
  | 'abrir_etiquetas'
  | 'alternar_factura'
  | 'abrir_operador'
  | 'ver_stock'
  | 'abrir_informe_ventas'
  | 'no_disponible'
  /** La tecla de un medio sin cuenta, o la de Fiado con el fiado apagado: el aviso dice qué falta (propuesta 0059). */
  | 'sin_cuenta_transferencia'
  | 'sin_cuenta_qr'
  | 'sin_cuenta_tarjeta'
  | 'fiado_apagado'
  | 'ninguna'

export interface TeclaCaja extends EventoTecla {
  repeat: boolean
}

export interface ContextoCaja {
  turno: 'cargando' | 'sin_turno' | 'abierto' | 'error'
  modalAbierto: boolean
  /** La operación espera respuesta del backend. */
  enviando: boolean
  /** Hay un aviso visible (p. ej. «La caja ya está abierta.» o «próxima versión»). */
  aviso?: boolean
  /** El campo de código tiene texto (T-PC1-10). */
  hayEntrada?: boolean
  /** Hay multiplicador N* pendiente (T-PC1-10). */
  tieneMultiplicador?: boolean
  /** Está visible la oferta de código inexistente (T-PC1-10). */
  hayInexistente?: boolean
  /** Se ve «No encontramos el código…»: con el campo vacío, Enter abre el alta (auditoría U-068). */
  codigoSinProducto?: boolean
  /** Mapa de atajos vigente; null = no cargó: solo andan las teclas fijas (T-PC1-11). */
  mapa: MapaTeclas | null
  /** Modo Búsqueda abierto (A/M/B) (T-PC1-11). */
  busqueda?: boolean
  /** El modal abierto es la ayuda H (va con modalAbierto: true) (T-PC1-11). */
  ayudaAbierta?: boolean
  /** El modal abierto es Tickets en espera Q (va con modalAbierto: true) (T-PC1-14). */
  esperaAbierta?: boolean
  /** En Q se está escribiendo una seña: los números, las flechas y Tab son del campo (RF-02, RN-15). */
  esperaSena?: boolean
  /** En Q está abierta la pregunta de «Descartar». */
  esperaPregunta?: boolean
  /** El modal abierto es el consultor V (va con modalAbierto: true): ↑/↓ marcan un producto de la lista (RF-30). */
  consultorAbierto?: boolean
  /** El modal abierto es Asignar cliente W (va con modalAbierto: true) (T-PC1-15). */
  clienteAbierto?: boolean
  /** El modal abierto es Cobro CC Alt+W (va con modalAbierto: true) (T-PC1-15). */
  cobroCCAbierto?: boolean
  /** El modal abierto es ModalCobro Espacio (va con modalAbierto: true) (T-PC1-16). */
  cobroAbierto?: boolean
  /** Espera del pago con QR (va con modalAbierto y cobroAbierto) (T-PC2-03). */
  esperandoQR?: boolean
  /** En esa espera se ofrece «Atender a otro mientras llega» (RF-08): la tecla de enviar a espera hace lo mismo. */
  puedeAtenderAOtro?: boolean
  /** Subestado de ModalCobro (T-PC1-16, T-PC1-23). */
  cobroPaso?: 'selector' | 'efectivo' | 'transferencia' | 'qr' | 'tarjeta' | 'fiado' | 'pin'
  /** Cuentas MANUAL habilitadas por medio digital (default true si se omite; T-PC1-23). */
  transferenciaHabilitada?: boolean
  qrHabilitado?: boolean
  tarjetaHabilitada?: boolean
  /** Cobro (ticket o deuda) sin cobro en curso: las flechas cambian de medio; en el ticket, también las teclas de los medios (T-DIS-05, decisión 13). */
  cobroMedioCambiable?: boolean
  /** La flecha es del elemento con foco (cursor de un texto, radios, cuenta, cuotas): `teclado/flechas.ts`. */
  flechaOcupada?: boolean
  /** Se ve «Elegí un cliente para fiar» con su botón: la tecla de asignar cliente hace lo mismo (T-NUE-108, M3). */
  cobroFaltaCliente?: boolean
  /** Se ve «Pedir factura» con su tecla: la tecla de la factura la marca también dentro del cobro (F-003). */
  cobroPuedeFacturar?: boolean
  /** Foco en campo de texto libre (marca/lote/cupón) en cobro: inhibe P/J (T-PC1-23). */
  enCampoTexto?: boolean
  /** El modal abierto es ModalCancelarTicket F11 (va con modalAbierto: true) (T-PC1-16). */
  cancelarAbierto?: boolean
  /** El ticket en curso tiene ítems activos (Z avisa en lugar de abrir; T-PC1-18). */
  ticketConItems?: boolean
  /** El modal abierto es Pago a proveedor Y (va con modalAbierto: true) (T-PC1-18). */
  pagoProveedorAbierto?: boolean
  /** El modal abierto es Reimprimir cierre F6 (va con modalAbierto: true) (T-PC1-18). */
  reimprimirCierreAbierto?: boolean
  /** Feature flag fiado_enabled (default true si se omite; T-PC1-15). */
  fiadoHabilitado?: boolean
  /** El detector del lector marcó la tecla como parte de una ráfaga (T-PC1-11). */
  enRafaga?: boolean
  /**
   * La ventanita del PIN del Dueño está abierta (va con modalAbierto: true; T-DIS-04 tanda 0). Tapa al modal que
   * la pidió: solo Esc / volver (la cierran) y Enter (Aceptar); las flechas y atajos del modal de abajo no actúan.
   */
  pinAbierto?: boolean
  /** «¿Es la misma transferencia?» está encima del cobro: solo Esc / volver; Enter acciona el botón enfocado, si hay. */
  repetidaAbierta?: boolean
}

export interface EntradaCodigo {
  multiplicador: number
  codigo: string
  esGenerico: boolean
  esPLU: boolean
}

const CARACTER_CODIGO = /^[0-9*,.]$/
const CODIGO_DIGITOS = /^[0-9]{1,20}$/
const CODIGO_GENERICO = /^0[1-9]$/
const CODIGO_PLU = /^[1-3][0-9]{2}$/

const PESTANA_POR_ACCION: Readonly<Record<string, number>> = {
  panel_pestana_1: 0,
  panel_pestana_2: 1,
  panel_pestana_3: 2,
  panel_pestana_4: 3,
  panel_pestana_5: 4,
}

export function pestanaDeAccion(accion: string): number | null {
  return PESTANA_POR_ACCION[accion] ?? null
}

export function esCodigoPLU(codigo: string): boolean {
  return CODIGO_PLU.test(codigo)
}

export function esCaracterCodigoValido(tecla: string): boolean {
  return CARACTER_CODIGO.test(tecla)
}

export function filtrarEntradaCodigo(texto: string): string {
  let out = ''
  for (const ch of texto) {
    if (CARACTER_CODIGO.test(ch)) out += ch
  }
  return out
}

export function parsearEntradaCodigo(texto: string): EntradaCodigo | null {
  const limpio = texto.trim()
  if (limpio === '') return null
  const partes = limpio.split('*')
  if (partes.length > 2) return null

  let multiplicador = 1
  let codigo = limpio
  if (partes.length === 2) {
    const m = parsearMultiplicador(partes[0])
    if (m === null) return null
    multiplicador = m
    codigo = partes[1].trim()
  }
  if (!CODIGO_DIGITOS.test(codigo)) return null
  return {
    multiplicador,
    codigo,
    esGenerico: CODIGO_GENERICO.test(codigo),
    esPLU: esCodigoPLU(codigo),
  }
}

/** Acciones de caja que abren su modal con turno abierto (T-PC1-18). */
const ABRE_CON_TURNO: Readonly<Record<string, AccionCaja>> = {
  retiro: 'abrir_retiro',
  ingreso_valores: 'abrir_ingreso',
  pago_proveedores: 'abrir_pago_proveedor',
  declaracion_caja: 'abrir_declaracion',
  cierre_x: 'abrir_cierre_x',
  recargo: 'abrir_recargo',
  descuento: 'abrir_descuento',
}

const BUSCAR: ReadonlySet<string> = new Set(['buscar_articulo', 'buscar_nombre', 'buscar_referencia'])
const ACCIONES_COBRO: ReadonlySet<string> = new Set([
  'billete_1000',
  'billete_2000',
  'billete_10000',
  'billete_20000',
  'justo',
  'confirmar_imprimir',
])

/** Volver: la tecla del mapa; sin mapa, Alt+V (para no dejar un modal sin salida). */
function esVolver(id: string | null, mapa: MapaTeclas | null): boolean {
  if (mapa === null) return id === 'Alt+V'
  return accionPara(mapa, id, 'escaneo') === 'volver'
}

/** Teclas de fábrica de los medios: solo si el mapa no cargó. */
const MEDIO_SIN_MAPA: Readonly<Record<string, string>> = {
  'Alt+1': 'medio_efectivo',
  'Alt+2': 'medio_transferencia',
  'Alt+3': 'medio_qr',
  'Alt+4': 'medio_tarjeta',
  'Alt+5': 'medio_fiado',
}

/**
 * La tecla de cada medio (Alt+1…Alt+5 de fábrica; se cambian en Configuración) lo elige en el cobro (T-DIS-05,
 * decisión 13). Con el cobro abierto la rama del modal resuelve antes, así que nunca llegan a cambiar la pestaña del
 * panel. En la marca, el lote o el cupón una letra sola escribe.
 */
function medioPorTecla(t: TeclaCaja, id: string | null, ctx: ContextoCaja): AccionCaja | null {
  if (t.repeat || ctx.enRafaga || id === null) return null
  if (ctx.enCampoTexto && t.key.length === 1 && !t.altKey) return null
  switch (ctx.mapa === null ? MEDIO_SIN_MAPA[id] : accionPara(ctx.mapa, id, 'cobro')) {
    case 'medio_efectivo':
      return 'elegir_efectivo'
    case 'medio_transferencia':
      return ctx.transferenciaHabilitada !== false ? 'elegir_transferencia' : 'sin_cuenta_transferencia'
    case 'medio_qr':
      return ctx.qrHabilitado !== false ? 'elegir_qr' : 'sin_cuenta_qr'
    case 'medio_tarjeta':
      return ctx.tarjetaHabilitada !== false ? 'elegir_tarjeta' : 'sin_cuenta_tarjeta'
    case 'medio_fiado':
      return ctx.fiadoHabilitado !== false ? 'elegir_fiado' : 'fiado_apagado'
    default:
      return null
  }
}

/** ↑/← van al medio anterior y ↓/→ al siguiente. */
function medioPorFlecha(t: TeclaCaja, ctx: ContextoCaja): AccionCaja | null {
  if (t.repeat || ctx.enRafaga || t.altKey || t.ctrlKey || t.metaKey || ctx.flechaOcupada) return null
  if (t.key === 'ArrowUp' || t.key === 'ArrowLeft') return 'medio_anterior'
  if (t.key === 'ArrowDown' || t.key === 'ArrowRight') return 'medio_siguiente'
  return null
}

export function accionCaja(t: TeclaCaja, ctx: ContextoCaja): AccionCaja {
  const sinMods = !t.altKey && !t.ctrlKey && !t.metaKey
  const id = idDeEvento(t)
  const mapa = ctx.mapa

  if (ctx.modalAbierto) {
    if (ctx.enviando) return 'ninguna'
    if (ctx.repetidaAbierta && (t.repeat || (t.key !== 'Escape' && !esVolver(id, mapa)))) return 'ninguna'
    // En la espera de un cobro una tecla mantenida no repite: Esc apretado no es un segundo Esc (U-063, D10).
    if (ctx.esperandoQR && t.repeat) return 'ninguna'
    if (t.key === 'Escape') return 'cancelar'
    if (esVolver(id, mapa)) return 'cancelar'
    // RN-15: el Enter de una ráfaga del lector nunca envía el PIN (la lectura se ignora con error).
    if (ctx.pinAbierto) return t.key === 'Enter' && !t.repeat && !ctx.enRafaga && sinMods ? 'confirmar' : 'ninguna'
    // RN-15: con la orden abierta solo se puede cancelar o volver; esperando una transferencia, también atender a otro.
    if (ctx.esperandoQR) {
      const atender = ctx.puedeAtenderAOtro === true && !t.repeat && !ctx.enRafaga && mapa !== null
      return atender && accionPara(mapa, id, 'escaneo') === 'enviar_espera' ? 'enviar_espera' : 'ninguna'
    }
    if (ctx.ayudaAbierta && !t.repeat && !ctx.enRafaga && mapa !== null && accionPara(mapa, id, 'escaneo') === 'ayuda') return 'cancelar'
    if (ctx.esperaAbierta && !ctx.esperaSena && sinMods) {
      if (t.key === 'ArrowUp') return 'espera_anterior'
      if (t.key === 'ArrowDown') return 'espera_siguiente'
      if (!ctx.esperaPregunta && !t.repeat && !ctx.enRafaga) {
        if (/^[1-9]$/.test(t.key)) return 'espera_numero'
        if (t.key === 'Tab') return 'espera_sena'
      }
    }
    if (ctx.consultorAbierto && sinMods) {
      if (t.key === 'ArrowUp') return 'consultor_anterior'
      if (t.key === 'ArrowDown') return 'consultor_siguiente'
    }
    if (ctx.clienteAbierto && sinMods) {
      if (t.key === 'ArrowUp') return 'cliente_anterior'
      if (t.key === 'ArrowDown') return 'cliente_siguiente'
    }
    // El cobro de deuda (Alt+W) responde a las flechas como el del ticket.
    if (ctx.cobroCCAbierto && ctx.cobroMedioCambiable === true) {
      const flecha = medioPorFlecha(t, ctx)
      if (flecha !== null) return flecha
    }
    if (ctx.pagoProveedorAbierto && sinMods) {
      if (t.key === 'ArrowUp') return 'proveedor_anterior'
      if (t.key === 'ArrowDown') return 'proveedor_siguiente'
    }
    if (ctx.reimprimirCierreAbierto && sinMods) {
      if (t.key === 'ArrowUp') return 'cierre_anterior'
      if (t.key === 'ArrowDown') return 'cierre_siguiente'
    }
    if (ctx.cobroAbierto) {
      if (ctx.cobroPaso === 'selector') {
        const medio = medioPorTecla(t, id, ctx)
        if (medio !== null) return medio
        if (t.key === 'Enter' && !t.repeat && sinMods) return 'confirmar'
        return 'ninguna'
      }
      if (
        ctx.cobroPaso === 'efectivo' ||
        ctx.cobroPaso === 'transferencia' ||
        ctx.cobroPaso === 'qr' ||
        ctx.cobroPaso === 'tarjeta' ||
        ctx.cobroPaso === 'fiado'
      ) {
        if (ctx.cobroMedioCambiable === true) {
          const flecha = medioPorFlecha(t, ctx)
          if (flecha !== null) return flecha
          const medio = medioPorTecla(t, id, ctx)
          if (medio !== null) return medio
        }
        if (!t.repeat && !ctx.enRafaga && mapa !== null) {
          const acc = accionPara(mapa, id, 'cobro')
          if (acc !== null && acc !== 'volver' && ACCIONES_IMPLEMENTADAS.has(acc) && ACCIONES_COBRO.has(acc)) {
            if (ctx.enCampoTexto && t.key.length === 1 && sinMods) return 'ninguna'
            return acc as AccionCaja
          }
          if (ctx.cobroFaltaCliente === true && ctx.enCampoTexto !== true && accionPara(mapa, id, 'escaneo') === 'asignar_cliente') {
            return 'abrir_asignar_cliente'
          }
          if (ctx.cobroPuedeFacturar === true && ctx.enCampoTexto !== true && accionPara(mapa, id, 'escaneo') === 'alternar_factura') {
            return 'alternar_factura'
          }
        }
        if (t.key === 'Enter' && !t.repeat && sinMods) return 'confirmar'
        return 'ninguna'
      }
      if (ctx.cobroPaso === 'pin') {
        if (t.key === 'Enter' && !t.repeat && sinMods) return 'confirmar'
        return 'ninguna'
      }
    }
    if (t.key === 'Enter' && !t.repeat && !ctx.enRafaga && sinMods) return 'confirmar'
    return 'ninguna'
  }

  if (ctx.busqueda) {
    // ↑/↓ mueven la selección de resultados (se puede mantener apretada).
    if (t.key === 'ArrowUp') return sinMods ? 'resultado_anterior' : 'ninguna'
    if (t.key === 'ArrowDown') return sinMods ? 'resultado_siguiente' : 'ninguna'
    if (t.repeat) return 'ninguna'
    if (t.key === 'Enter') return sinMods && !ctx.enviando ? 'elegir_resultado' : 'ninguna'
    if (t.key === 'Escape' && sinMods) return 'cerrar_busqueda'
    if (esVolver(id, mapa)) return 'cerrar_busqueda'
    if (mapa === null) return 'ninguna'
    const acc = accionPara(mapa, id, 'busqueda')
    if (acc === null || acc === 'volver') return 'ninguna'
    // RF-19, RN-15: Alt+S (stock del elegido) es solo de Búsqueda. T-PC6-04.
    if (acc === 'stock_articulo') return 'ver_stock'
    return ACCIONES_IMPLEMENTADAS.has(acc) ? 'ninguna' : 'no_disponible'
  }

  if (t.key === 'Escape' && !t.repeat && sinMods) {
    if (ctx.aviso) return 'cerrar_aviso'
    if (ctx.turno === 'abierto' && (ctx.hayEntrada || ctx.tieneMultiplicador || ctx.hayInexistente)) {
      return 'limpiar_entrada'
    }
    return 'ninguna'
  }
  if (t.repeat) return 'ninguna'
  if (t.key === 'Enter') {
    if (!sinMods) return 'ninguna'
    if (ctx.turno === 'error') return 'reintentar'
    if (ctx.turno === 'abierto' && ctx.hayEntrada) return 'enviar_codigo'
    // El Enter de una lectura del lector no abre nada (RN-15).
    if (ctx.turno === 'abierto' && ctx.codigoSinProducto && !ctx.enRafaga && !ctx.enviando) return 'crear_producto'
    return 'ninguna'
  }
  // Protección para códigos con letras: un carácter dentro de una ráfaga del
  // lector nunca es comando.
  if (ctx.enRafaga && t.key.length === 1) return 'ninguna'
  // ← → eligen el rubro de los productos rápidos (↑ ↓ son del ticket).
  if ((t.key === 'ArrowLeft' || t.key === 'ArrowRight') && sinMods && ctx.turno === 'abierto' && !ctx.enRafaga && !ctx.flechaOcupada) {
    return t.key === 'ArrowLeft' ? 'rubro_anterior' : 'rubro_siguiente'
  }
  if (mapa === null) return 'ninguna'

  // FIX-20261231: «P» sola también reimprime el último ticket, salvo que el mapa la use en Escaneo para otra cosa.
  const acc = accionPara(mapa, id, 'escaneo') ?? (id === 'P' ? 'reimprimir_ultimo' : null)
  if (acc === null || acc === 'volver') return 'ninguna'
  if (acc === 'fondo_fijo') {
    if (ctx.turno === 'sin_turno') return 'abrir_modal'
    if (ctx.turno === 'error') return 'reintentar'
    return 'ninguna'
  }
  if (acc === 'ayuda') return 'abrir_ayuda'
  // RF-30: el consultor no toca el ticket; anda sin turno y con un aviso visible.
  if (acc === 'consultar_precio') return 'abrir_consultor'
  // RF-47: reimprime la última venta Confirmada del dispositivo (de cualquier
  // turno) sin tocar el ticket en curso. T-PC1-17.
  if (acc === 'reimprimir_ultimo') {
    return ctx.turno === 'abierto' || ctx.turno === 'sin_turno' ? 'reimprimir_ultimo' : 'ninguna'
  }
  // Supuesto 6: reimprime un Z ya cerrado; anda con o sin turno. T-PC1-18.
  if (acc === 'reimprimir_cierres') {
    return ctx.turno === 'abierto' || ctx.turno === 'sin_turno' ? 'abrir_reimprimir_cierre' : 'ninguna'
  }
  // RF-39: abrir cajón sin venta (G) anda con o sin turno. T-PC1-19.
  if (acc === 'abrir_cajon') {
    return ctx.turno === 'abierto' || ctx.turno === 'sin_turno' ? 'abrir_cajon' : 'ninguna'
  }
  // RF-33: consultar ventas y registrar devoluciones (Alt+T) anda con o sin turno. T-PC1-19.
  if (acc === 'consultar_ventas') {
    return ctx.turno === 'abierto' || ctx.turno === 'sin_turno' ? 'abrir_consultar_ventas' : 'ninguna'
  }
  // RF-13, RF-15: la cola de etiquetas (Alt+E) no toca el ticket; anda con o
  // sin turno. Solo desde Escaneo (en Búsqueda y en el cobro no es acción). T-PC1-20.
  if (acc === 'etiquetas') {
    return ctx.turno === 'abierto' || ctx.turno === 'sin_turno' ? 'abrir_etiquetas' : 'ninguna'
  }
  // RF-32, HU-03: U abre «Cambiar operador»; no toca el ticket y anda con o sin turno. T-PC4-02.
  if (acc === 'cambiar_usuario') {
    return ctx.turno === 'abierto' || ctx.turno === 'sin_turno' ? 'abrir_operador' : 'ninguna'
  }
  // RF-64: el informe (Alt+Z) no toca el ticket; anda con o sin turno. T-PC1-22.
  if (acc === 'reportes') {
    return ctx.turno === 'abierto' || ctx.turno === 'sin_turno' ? 'abrir_informe_ventas' : 'ninguna'
  }
  // RF-20: sin turno se puede buscar (solo lectura); agregar al ticket sigue exigiendo turno.
  if (ctx.turno === 'sin_turno' && BUSCAR.has(acc)) return 'abrir_busqueda'
  if (ctx.turno !== 'abierto') return 'ninguna'
  // Supuestos 2 y 12: los movimientos, F2 y X no tocan el ticket en curso; Z
  // con ítems en el ticket avisa (el backend también lo rechaza).
  const abre = ABRE_CON_TURNO[acc]
  if (abre !== undefined) return abre
  if (acc === 'cierre_z') return ctx.ticketConItems ? 'avisar_ticket_en_curso' : 'abrir_cierre_z'
  if (BUSCAR.has(acc)) return 'abrir_busqueda'
  if (acc === 'linea_anterior') return 'subir'
  if (acc === 'linea_siguiente') return 'bajar'
  if (acc === 'borrar_item') return 'suprimir'
  if (acc === 'sumar_uno' || acc === 'restar_uno') return acc
  if (acc === 'enviar_espera') return 'enviar_espera'
  if (acc === 'ver_espera') return 'ver_espera'
  if (acc === 'cobrar') return 'abrir_cobro'
  if (acc === 'cancelar_ticket') return 'cancelar_ticket'
  if (acc === 'alternar_factura') return 'alternar_factura'
  const fiadoHabilitado = ctx.fiadoHabilitado !== false
  if (acc === 'asignar_cliente') return fiadoHabilitado ? 'abrir_asignar_cliente' : 'no_disponible'
  if (acc === 'cobro_cuenta_corriente') return fiadoHabilitado ? 'abrir_cobro_cc' : 'no_disponible'
  if (pestanaDeAccion(acc) !== null) return 'cambiar_pestana'
  return ACCIONES_IMPLEMENTADAS.has(acc) ? 'ninguna' : 'no_disponible'
}
