// Auditoría (RF-46, HU-15, T-PC6-06): lógica pura de la pantalla — rótulos de acción, opciones de los
// desplegables, detalle clave/valor, fecha en hora argentina y paginación sin repetidos. Sin DOM ni red.
// El detalle es dato libre que escribió cada acción: todo sale como texto (nunca HTML ni instrucción).
import type { EntradaAuditoria, FiltrosAuditoria } from './auditoriaApi'
import { etiquetaMotivoARevisar } from './cobrosFacturacion'
import { formatearPantalla } from './dinero'
import { hoyLocal } from './fecha'
import { restarDias } from './periodo'
import { cuandoVisible, fechaCorta as fechaDMA } from './fechaAR'

export const SIN_DATO = '—'
export const MENSAJE_ERROR_AUDITORIA = 'No se pudo cargar la auditoría.'
export const MENSAJE_VACIO_AUDITORIA = 'No hay acciones en ese período.'
/** Con una acción o un usuario elegidos: «todavía no hay» (período) se distingue de «no coincide» (filtro). */
export const MENSAJE_SIN_COINCIDENCIAS_AUDITORIA = 'No hay registros con esos filtros.'
export const LIMITE_PAGINA = 100

/** Rótulos de acción: los 21 aprobados por el Dueño (diseno.md) y el resto del catálogo, en rioplatense. */
export const ROTULOS_ACCION: Readonly<Record<string, string>> = {
  // Aprobados (2026-12-16).
  DEVOLUCION_REGISTRADA: 'Devolución',
  DESCUENTO_MANUAL: 'Descuento con autorización',
  RECARGO_MANUAL: 'Recargo',
  CAJON_ABIERTO: 'Cajón abierto sin venta',
  FIADO_SOBRE_LIMITE: 'Fiado sobre el límite',
  COBRO_DIGITAL_MANUAL: 'Cobro a mano',
  TICKET_CANCELADO: 'Ticket cancelado',
  ITEM_BORRADO: 'Ítem borrado',
  ITEM_RESTAURADO: 'Ítem restaurado',
  PAGO_PENDIENTE_REABIERTO: 'Pago a proveedor deshecho',
  RETIRO_CAJA: 'Retiro',
  INGRESO_CAJA: 'Ingreso',
  PAGO_PROVEEDOR: 'Pago a proveedor',
  TURNO_ABIERTO: 'Apertura de turno',
  CIERRE_X: 'Cierre X',
  CIERRE_Z: 'Cierre de turno',
  LOTE_CONTROLADO: 'Lote de tarjeta controlado',
  PRECIO_CAMBIADO: 'Cambio de precios',
  COSTO_CAMBIADO: 'Cambio de costo',
  TICKET_REIMPRESO: 'Reimpresión de ticket',
  CIERRE_REIMPRESO: 'Reimpresión de cierre',
  CONFIGURACION_CAMBIADA: 'Cambio de configuración',
  USUARIO_CREADO: 'Usuario nuevo',
  PIN_RECHAZADO: 'PIN incorrecto',
  // Completados con el catálogo real (accionesAuditoria()).
  PRECIO_PACK_CAMBIADO: 'Cambio de precio del pack',
  PRECIO_BAJO_RECHAZADO: 'Precio bajo el costo, no se guardó',
  COMPRA_ANULADA: 'Compra anulada',
  COMPRA_CARGADA: 'Compra cargada',
  COMPRA_PEDIDO_CAMBIADO: 'Pedido de la compra cambiado',
  PRODUCTO_DADO_DE_BAJA: 'Producto dado de baja',
  AJUSTE_STOCK: 'Stock ajustado',
  CONTEO_STOCK_APLICADO: 'Conteo de stock aplicado',
  CUENTA_COBRO_CONECTADA: 'Cuenta de cobro conectada',
  BACKUP_SUBIDO: 'Copia de seguridad',
  LIMITE_FIADO_CAMBIADO: 'Límite de fiado cambiado',
  DEUDA_INICIAL_CORREGIDA: 'Deuda inicial corregida',
  OFERTA_BAJO_PISO: 'Oferta bajo el piso',
  OFERTA_PRODUCTO_ACEPTADO: 'Producto sumado a una oferta',
  // Sorteo con cupones (RF-100).
  SORTEO_CAMBIADO: 'Sorteo cambiado',
  SORTEO_CUPON_GRATIS: 'Cupón gratis de sorteo',
  SORTEO_CUPON_REIMPRESO: 'Cupón de sorteo reimpreso',
  SORTEO_GANADOR: 'Ganador de un sorteo',
  SORTEO_PREMIO_RETIRADO: 'Premio de sorteo retirado',
  PIN_DUENO_CONFIGURADO: 'PIN del Dueño creado',
  PIN_DUENO_CAMBIADO: 'Cambio de PIN del Dueño',
  PIN_DUENO_RESTABLECIDO: 'PIN del Dueño restablecido con la contraseña de las copias',
  USUARIO_PIN_CAMBIADO: 'Cambio de PIN de usuario',
  USUARIO_BLOQUEADO: 'Usuario bloqueado',
  USUARIO_DESACTIVADO: 'Usuario dado de baja',
  // Encargado y vista simple (T-AND1-04).
  USUARIO_VISTA_SIMPLE: 'Vista simple cambiada',
  OFERTA_BORRADOR: 'Oferta en borrador',
  PEDIDO_BORRADOR: 'Pedido en borrador',
  COBRO_POINT_MANUAL: 'Cobro con tarjeta a mano',
  CUOTAS_DISTINTAS: 'Cuotas distintas a las elegidas',
  DISPOSITIVO_VINCULADO: 'Celular vinculado',
  DISPOSITIVO_REVOCADO: 'Celular dado de baja',
  COBRO_QR_SIN_CONFIRMAR: 'Cobro QR sin confirmar',
  COBRO_FACTURADO_MANUAL: 'Cobro facturado a mano',
  COBRO_NO_ES_VENTA: 'Cobro que no es una venta',
  PAGO_QR_NO_COINCIDE: 'Pago QR que no coincide',
  PAGO_QR_SIN_VENTA: 'Pago QR sin venta',
  VINCULO_COBRO_FALLIDO: 'Vínculo de cobro fallido',
  NOTA_CREDITO_COBRO: 'Nota de crédito de un cobro',
  NOTA_CREDITO_VENTA: 'Nota de crédito de una venta',
  COBRO_CC_TRANSFERENCIA: 'Cobro de cuenta por transferencia',
  COBRO_CC_INTEGRADO: 'Cobro de cuenta con QR o Point',
  COBRO_CC_PASADO_MANUAL: 'Cobro de cuenta pasado a mano',
  PAGO_CC_TARDIO_RESUELTO: 'Pago de cuenta que llegó tarde',
  COBRO_CC_ANULADO: 'Cobro de cuenta anulado',
  COBRO_CC_REIMPRESO: 'Reimpresión de comprobante de cobro',
  COBRO_QR_PASADO_MANUAL: 'Cobro QR pasado a mano',
  PARTE_COBRO_DEVOLUCION_NO_SALIO: 'Devolución que no salió',
  NOTA_CREDITO_COBRO_CUENTA: 'Nota de crédito de un cobro de cuenta',
  FACTURA_C_DE_NUEVO: 'Factura hecha de nuevo',
  FACTURACION_COBROS_CAMBIADA: 'Cambio en la facturación de cobros',
  COMPROBANTE_DESCARTADO: 'Comprobante descartado',
  COMPROBANTE_REENVIADO: 'Factura corregida y reenviada',
  SERIE_DESTRABADA: 'Serie destrabada',
  RUBRO_CONFIRMADO: 'Rubro confirmado',
  COBRO_OTRA_TRANSFERENCIA: 'Transferencia igual a otra',
  RUBRO_BORRADO: 'Rubro borrado',
  VENTAS_CONTINGENCIA_PASADAS: 'Ventas sin sistema pasadas a la caja',
  RESTAURAR_BACKUP: 'Copia de seguridad restaurada',
  BACKUP_CREADO: 'Copia de seguridad creada',
  ACTUALIZACION_SISTEMA: 'Actualización del sistema',
  VOLVER_ATRAS: 'Vuelta a la versión anterior',
  // Grupos de precio (RF-93, T-DIS-23).
  GRUPO_PRECIO_CREADO: 'Grupo de precio nuevo',
  GRUPO_PRECIO_RENOMBRADO: 'Grupo de precio renombrado',
  GRUPO_PRECIO_BORRADO: 'Grupo de precio borrado',
  GRUPO_PRECIO_PRODUCTO_SUMADO: 'Producto sumado a un grupo',
  GRUPO_PRECIO_PRODUCTO_SACADO: 'Producto sacado de un grupo',
}

function sinGuiones(s: string): string {
  const t = s.replace(/_/g, ' ').trim().toLowerCase()
  return t === '' ? s : t.charAt(0).toUpperCase() + t.slice(1)
}

/** «DEVOLUCION_REGISTRADA» → «Devolución»; un código sin rótulo sale con guiones a espacios y mayúscula inicial. */
export function rotuloAccion(codigo: string): string {
  return ROTULOS_ACCION[codigo] ?? sinGuiones(codigo)
}

export interface OpcionLista {
  /** '' = Todas / Todos. */
  valor: string
  nombre: string
  /** Usuario dado de baja: insignia neutra «De baja». */
  baja?: boolean
}

const COLACION = new Intl.Collator('es', { sensitivity: 'base' })

export function opcionesAccion(f: FiltrosAuditoria): OpcionLista[] {
  const ac = f.acciones.map((c) => ({ valor: c, nombre: rotuloAccion(c) })).sort((a, b) => COLACION.compare(a.nombre, b.nombre))
  return [{ valor: '', nombre: 'Todas' }, ...ac]
}

/** El grupo de cada acción en el desplegable, por cómo empieza su código; el primero que coincide gana. */
const GRUPOS_ACCION: readonly (readonly [string, RegExp])[] = [
  ['Facturas', /^(NOTA_CREDITO|FACTURA|COMPROBANTE|SERIE_|RUBRO_CONFIRMADO)/],
  ['Cobros y clientes', /^(COBRO|PAGO_QR|PAGO_CC|VINCULO|CUENTA_COBRO|CUOTAS|LOTE_|FIADO|LIMITE_FIADO|DEUDA|PARTE_COBRO|FACTURACION_COBROS)/],
  ['Ventas', /^(DEVOLUCION|DESCUENTO|RECARGO|TICKET|ITEM_|VENTAS_)/],
  ['Caja y turno', /^(CAJON|RETIRO|INGRESO|PAGO_PROVEEDOR|PAGO_PENDIENTE|TURNO|CIERRE)/],
  ['Productos, compras y precios', /^(PRECIO|COSTO|GRUPO_PRECIO|PRODUCTO|COMPRA|AJUSTE_STOCK|CONTEO_STOCK|OFERTA|SORTEO|PEDIDO|RUBRO)/],
  ['Usuarios y PIN', /^(USUARIO|PIN_|DISPOSITIVO)/],
  ['Sistema y copias', /^(CONFIGURACION|BACKUP|RESTAURAR|ACTUALIZACION|VOLVER)/],
]

export interface GrupoAcciones {
  nombre: string
  opciones: OpcionLista[]
}

/** Las acciones sin «Todas», agrupadas; dentro de cada grupo quedan en el orden en que llegan. */
export function gruposAccion(opciones: readonly OpcionLista[]): GrupoAcciones[] {
  const grupos = [...GRUPOS_ACCION.map(([nombre]) => ({ nombre, opciones: [] as OpcionLista[] })), { nombre: 'Otras', opciones: [] as OpcionLista[] }]
  for (const o of opciones) {
    if (o.valor === '') continue
    const i = GRUPOS_ACCION.findIndex(([, patron]) => patron.test(o.valor))
    grupos[i === -1 ? grupos.length - 1 : i].opciones.push(o)
  }
  return grupos.filter((g) => g.opciones.length > 0)
}

export function opcionesUsuario(f: FiltrosAuditoria): OpcionLista[] {
  const us = f.usuarios
    .map((u) => ({ valor: String(u.id), nombre: u.nombre, ...(u.activo ? {} : { baja: true }) }))
    .sort((a, b) => COLACION.compare(a.nombre, b.nombre))
  return [{ valor: '', nombre: 'Todos' }, ...us]
}

/** «Hoy 10:05» o «16/12 10:05» en hora argentina, del RFC 3339 del backend (con cualquier desfase). Ilegible: tal cual. */
export function fechaCorta(iso: string, ahora: Date = new Date()): string {
  const t = Date.parse(iso)
  if (Number.isNaN(t)) return iso
  return cuandoVisible(new Date(t), ahora)
}

/** Período por defecto: «Hoy» en hora argentina. */
export function periodoInicial(ahora: Date = new Date()): { desde: string; hasta: string } {
  const hoy = hoyLocal(ahora)
  return { desde: restarDias(hoy, 6), hasta: hoy }
}

/** Autorizante o dispositivo vacío → «—». */
export function nombreOGuion(nombre: string | null | undefined): string {
  return nombre === null || nombre === undefined || nombre.trim() === '' ? SIN_DATO : nombre
}

// --- Detalle -----------------------------------------------------------------------------------------------

const ACENTOS: Readonly<Record<string, string>> = {
  devolucion: 'Devolución',
  sin_nota_credito: 'Factura sin anular',
  descripcion: 'Descripción',
  configuracion: 'Configuración',
  cotizacion: 'Cotización',
  razon: 'Razón',
  numero: 'Número',
  codigo: 'Código',
  autorizacion: 'Autorización',
  clave: 'Clave',
  decision: 'Decisión',
  despues: 'Después',
  accion: 'Acción',
  titulo: 'Título',
  operacion: 'Operación',
  cuenta_cobro: 'Cuenta de cobro',
  cobro_recibido: 'Cobro recibido n.º',
  ver_cobros: 'Ver los cobros',
  sonido_cobros: 'Sonido al cobrar',
}

// Códigos internos que el detalle guarda como valor. Van por clave: el mismo texto en un motivo o un nombre no se toca.
const ESTADO_COBRO: Readonly<Record<string, string>> = {
  Recibido: 'Recibido',
  ARevisar: 'Para revisar',
  AFacturar: 'Para facturar',
  NoEsVenta: 'No es venta',
}
const VALORES: Readonly<Record<string, Readonly<Record<string, string>>>> = {
  ajuste: { dispositivo_emparejado: 'Caja emparejada', ia_clave: 'Clave de la IA' },
  operacion: { emparejado: 'Primera vez', reemparejado: 'Emparejada de nuevo', cargada: 'Cargada', reemplazada: 'Cambiada', borrada: 'Borrada' },
  origen: { pantalla: 'La pantalla', terminal: 'La terminal' },
  accion: {
    no_es_venta: 'No es venta',
    volver_a_revisar: 'Volver a revisar',
    cobros_recibidos: 'Cobros recibidos',
    datos_fiscales: 'Datos fiscales',
    certificado_cargado: 'Certificado cargado',
    rubros_cuit: 'Rubros del CUIT',
    facturado_externo_alta: 'Facturado afuera cargado',
    facturado_externo_borrado: 'Facturado afuera borrado',
    facturado_externo_nada: 'No facturó nada afuera',
    comision: 'Comisión',
    alta: 'Alta',
    modificacion: 'Cambio',
    edicion: 'Cambio',
    descarte: 'Descarte',
  },
  rol: { CAJERO: 'Cajero', ENCARGADO: 'Encargado' },
  // Lo que cambió en los datos fiscales, con el nombre que tiene en pantalla.
  campos: {
    domicilio: 'Domicilio',
    inicio_actividades: 'Inicio de actividades',
    iibb: 'Ingresos Brutos',
    punto_venta: 'Punto de venta',
    categoria: 'Categoría',
  },
  estado: ESTADO_COBRO,
  desde: ESTADO_COBRO,
  hacia: ESTADO_COBRO,
}
/** En un cambio de estado de un cobro, «desde» y «hacia» se leen «Antes» y «Ahora». */
const ROTULO_ESTADO: Readonly<Record<string, string>> = { desde: 'Antes', hacia: 'Ahora' }

/** Rótulo de una clave: sin `_id` ni `_centavos`; guiones a espacios y mayúscula inicial (tabla chica de acentos). */
export function rotuloClave(clave: string): string {
  const base = clave.replace(/_(centavos|id)$/, '')
  return ACENTOS[base] ?? sinGuiones(base)
}

export interface ItemDetalle {
  clave: string
  rotulo: string
  /** Un renglón por elemento (una lista tiene varios); un valor simple, uno solo. */
  lineas: string[]
  /** Listas y objetos ocupan el ancho completo. */
  ancho: boolean
}

function esObjeto(v: unknown): v is Record<string, unknown> {
  return typeof v === 'object' && v !== null && !Array.isArray(v)
}

function vacio(v: unknown): boolean {
  return v === null || v === undefined || (typeof v === 'string' && v.trim() === '') || (Array.isArray(v) && v.length === 0)
}

/** Un valor suelto, como texto. La clave decide si es un importe. */
function textoValor(clave: string, v: unknown): string {
  if (typeof v === 'boolean') return v ? 'Sí' : 'No'
  if (typeof v === 'number') return clave.endsWith('_centavos') && Number.isSafeInteger(v) ? formatearPantalla(v) : String(v)
  // Las fechas guardadas en formato de máquina se muestran como las de la columna «Cuándo».
  if (typeof v === 'string' && /^\d{4}-\d{2}-\d{2}T\d{2}:/.test(v)) return fechaCorta(v)
  if (typeof v === 'string' && /^\d{4}-\d{2}-\d{2}$/.test(v)) return fechaDMA(v)
  if (typeof v === 'string') return clave === 'motivos' ? etiquetaMotivoARevisar(v) : (VALORES[clave]?.[v] ?? v)
  if (Array.isArray(v)) return v.filter((x) => !vacio(x)).map((x) => textoValor(clave, x)).join(', ')
  if (esObjeto(v)) return paresEnLinea(v)
  return String(v)
}

/** «Clave: valor · Clave: valor» (objeto anidado en un renglón). */
function paresEnLinea(o: Record<string, unknown>): string {
  return Object.entries(o)
    .filter(([, v]) => !vacio(v))
    .map(([k, v]) => `${rotuloClave(k)}: ${textoValor(k, v)}`)
    .join(' · ')
}

const MEDIO_EN_CLARO: Readonly<Record<string, string>> = {
  EFECTIVO: 'en efectivo',
  TRANSFERENCIA: 'por transferencia',
  QR: 'con QR',
  TARJETA: 'a la tarjeta',
  FIADO: 'en la cuenta del cliente',
}

/**
 * Detalle de una devolución «en claro» (lienzo 64be, GestControlAuditoria): sin claves técnicas. Devuelve null si el detalle
 * no es de una devolución (sin `devolucion_id` y `tramos`), y entonces rige la regla general.
 */
function detalleDevolucion(d: Record<string, unknown>): ItemDetalle[] | null {
  if (typeof d.devolucion_id !== 'number' || !Array.isArray(d.tramos)) return null
  const tramos = d.tramos.filter(esObjeto)
  const item = (clave: string, rotulo: string, lineas: string[], ancho = false): ItemDetalle => ({ clave, rotulo, lineas, ancho })
  const items: ItemDetalle[] = [item('devolucion_id', 'Devolución n.º', [String(d.devolucion_id)])]
  if (typeof d.venta_id === 'number') items.push(item('venta_id', 'De la venta n.º', [String(d.venta_id)]))
  if (typeof d.total === 'boolean') items.push(item('total', 'Qué se devolvió', [d.total ? 'Todo' : 'Una parte']))
  if (tramos.some((t) => t.sin_nota_credito === true)) items.push(item('sin_nota_credito', 'Factura', ['No se anuló']))
  if (typeof d.monto_centavos === 'number' && Number.isSafeInteger(d.monto_centavos)) items.push(item('monto_centavos', 'Monto', [formatearPantalla(d.monto_centavos)]))
  if (!vacio(d.motivo)) items.push(item('motivo', 'Motivo', [String(d.motivo)]))
  const lineas = tramos.map((t) => {
    const monto = typeof t.monto_centavos === 'number' && Number.isSafeInteger(t.monto_centavos) ? formatearPantalla(t.monto_centavos) : ''
    const medio = typeof t.medio === 'string' ? (MEDIO_EN_CLARO[t.medio] ?? t.medio) : ''
    return [monto, medio].filter((x) => x !== '').join(' ')
  })
  if (lineas.some((l) => l !== '')) items.push(item('tramos', 'Cómo se devolvió la plata', lineas.filter((l) => l !== ''), true))
  return items
}

/** Detalle de una entrada: un par por clave, en el orden en que llega; nulos y listas vacías no se muestran. */
export function itemsDetalle(detalle: Record<string, unknown> | null | undefined): ItemDetalle[] {
  if (!esObjeto(detalle)) return []
  const enClaro = detalleDevolucion(detalle)
  if (enClaro !== null) return enClaro
  const items: ItemDetalle[] = []
  for (const [clave, v] of Object.entries(detalle)) {
    if (vacio(v)) continue
    const lista = Array.isArray(v)
    const lineas = lista ? v.filter((x) => !vacio(x)).map((x) => textoValor(clave, x)) : [textoValor(clave, v)]
    if (lineas.length === 0 || lineas.every((l) => l === '')) continue
    const rotulo = typeof v === 'string' && v in ESTADO_COBRO ? (ROTULO_ESTADO[clave] ?? rotuloClave(clave)) : rotuloClave(clave)
    items.push({ clave, rotulo, lineas, ancho: lista || esObjeto(v) })
  }
  return items
}

// --- Filas y paginación -------------------------------------------------------------------------------------

export interface FilaAuditoria {
  id: number
  fecha: string
  accion: string
  usuario: string
  autorizo: string
  dispositivo: string
  detalle: ItemDetalle[]
  resumen?: string
}

/** La frase del backend trae los códigos internos en el emparejado y en la clave de la IA: se escribe acá. */
function resumenDe(e: EntradaAuditoria): string | undefined {
  const d = esObjeto(e.detalle) ? e.detalle : {}
  if (d.ajuste === 'dispositivo_emparejado') return d.operacion === 'reemparejado' ? 'Caja emparejada de nuevo' : 'Caja emparejada'
  if (d.ajuste === 'ia_clave' && typeof d.operacion === 'string') return `Clave de la IA ${(VALORES.operacion[d.operacion] ?? d.operacion).toLowerCase()}`
  return e.resumen
}

export function filaDe(e: EntradaAuditoria): FilaAuditoria {
  const resumen = resumenDe(e)
  return {
    id: e.id,
    fecha: fechaCorta(e.fechaHora),
    // Un ticket en espera que se descartó sin retomarlo se llama distinto del que se cancela en la caja.
    accion: e.accion === 'TICKET_CANCELADO' && esObjeto(e.detalle) && e.detalle.en_espera === true ? 'Ticket en espera cancelado' : rotuloAccion(e.accion),
    usuario: nombreOGuion(e.usuario.nombre),
    autorizo: nombreOGuion(e.autorizante?.nombre),
    dispositivo: nombreOGuion(e.dispositivo.nombre),
    detalle: itemsDetalle(e.detalle),
    ...(resumen === undefined ? {} : { resumen }),
  }
}

/** El detalle en un renglón, para la columna «Detalle»; sin detalle, «—». */
export function resumenDetalle(items: readonly ItemDetalle[]): string {
  return items.length === 0 ? SIN_DATO : items.map((i) => `${i.rotulo}: ${i.lineas.join(', ')}`).join(' · ')
}

/** Lo que filtra la pantalla sobre lo ya cargado: texto buscado en la fila y «solo con PIN» (alguien autorizó). */
export function filtrarFilas(filas: readonly FilaAuditoria[], texto: string, soloPin: boolean): FilaAuditoria[] {
  const t = texto.trim().toLocaleLowerCase('es')
  return filas.filter((f) => (!soloPin || f.autorizo !== SIN_DATO) && (t === '' || `${f.accion} ${f.resumen ?? ''} ${resumenDetalle(f.detalle)}`.toLocaleLowerCase('es').includes(t)))
}

/** Agrega una página al final sin repetir ids ya cargados. */
export function agregarPagina(actuales: readonly EntradaAuditoria[], nueva: readonly EntradaAuditoria[]): EntradaAuditoria[] {
  const vistos = new Set(actuales.map((e) => e.id))
  return [...actuales, ...nueva.filter((e) => !vistos.has(e.id))]
}
