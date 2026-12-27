// Vista de la pantalla Cobros recibidos (T-DIS-06 carril D).
// Lógica pura: filtros, búsqueda y textos. RF-80, RF-81, RN-23. RNF-03, RNF-04, CP-51: nunca el nombre de quien
// paga; el detalle es el tipo de cobro y el número de operación. El backend decide y valida todo.
import { estadoFacturacionCuenta, type CuentaFacturacion, type DudaFacturar, type PagoPosible } from './cobrosFacturacion'
import type { CobroRecibido } from './cobrosRecibidos'
import { formatearPantalla } from './dinero'
import { hrefCuentaCobro } from './gestion'

export type CategoriaCobro = 'revisar' | 'facturados' | 'no_venta' | 'en_tramite'
export type FiltroEstadoVista = 'todos' | 'revisar' | 'facturados' | 'no_venta'
/** «Hoy y ayer» no esconde lo que espera una decisión. */
export type PeriodoVista = 'recientes' | 'semana' | 'todo'

/** Chips del filtro de estado (I-Cobros-recibidos). */
export function opcionesFiltroEstado(): { id: FiltroEstadoVista; nombre: string }[] {
  return [
    { id: 'todos', nombre: 'Todos' },
    { id: 'revisar', nombre: 'Para revisar' },
    { id: 'facturados', nombre: 'Facturados' },
    { id: 'no_venta', nombre: 'No es venta' },
  ]
}

/**
 * En qué chip cae un cobro. «Para revisar» es lo mismo que cuenta el menú (`contarCobrosPendientes`): «A revisar» y lo
 * recibido sin venta. Con factura autorizada o atado a una venta es «Facturados»; con la factura pedida, rechazada o
 * descartada se ve solo en «Todos» (se resuelve en Facturas).
 */
export function categoriaCobro(c: Pick<CobroRecibido, 'estado' | 'pagoId' | 'comprobante'>): CategoriaCobro {
  if (c.estado === 'NoEsVenta') return 'no_venta'
  if (c.estado === 'ARevisar' || c.estado === 'Recibido') return c.pagoId !== null ? 'facturados' : 'revisar'
  const e = c.comprobante?.estado
  return e === 'FacturadaCAE' || e === 'ConNCParcial' || e === 'AnuladaConNC' ? 'facturados' : 'en_tramite'
}

/** «Qué es» de la fila: el tipo de cobro en llano. */
export function queEsCobro(tipo: CobroRecibido['tipo']): string {
  return tipo === 'TRANSFERENCIA_CVU' ? 'Transferencia' : tipo === 'ENVIO_MP' ? 'Envío de dinero' : 'Otro ingreso'
}

/** «Qué es» de I-Cobros-recibidos: el medio y, cuando Mercado Pago informa el nombre, de quién. */
export function detalleCobro(c: Pick<CobroRecibido, 'tipo' | 'medio' | 'nombrePagador'>): string {
  const medio = c.medio === 'qr' ? 'Pago con QR' : c.medio === 'point' ? 'Pago con Point' : queEsCobro(c.tipo)
  return c.nombrePagador ? `${medio} de ${c.nombrePagador}` : medio
}

/** Número de venta como lo escribe el lienzo: «1.284». */
export function numeroLienzo(n: number): string {
  return String(n).replace(/\B(?=(\d{3})+(?!\d))/g, '.')
}

/** «C 0003-00001902»; sin punto de venta (el backend todavía no lo manda), «C N° 1902». */
export function numeroFactura(c: { numero: number | null; puntoVenta?: number } | null | undefined): string {
  if (!c || c.numero === null) return 'C —'
  return c.puntoVenta === undefined ? `C N° ${c.numero}` : `C ${String(c.puntoVenta).padStart(4, '0')}-${String(c.numero).padStart(8, '0')}`
}

export interface FiltroVista {
  /** Cuentas que se consultan (ver_cobros). */
  cuentas: readonly number[]
  /** Cuenta elegida en el desplegable; null = todas. */
  cuenta: number | null
  estado: FiltroEstadoVista
  busqueda?: string
  periodo?: PeriodoVista
  ahora?: Date
}

export function deLaCuenta(c: CobroRecibido, f: Pick<FiltroVista, 'cuentas' | 'cuenta'>): boolean {
  if (!f.cuentas.includes(c.cuentaCobroId)) return false
  return f.cuenta === null || c.cuentaCobroId === f.cuenta
}

/** Por importe («12500», «$12.500», «632,50») o por número de operación. Nunca por quien paga (RNF-03). */
export function coincideBusqueda(c: Pick<CobroRecibido, 'montoCentavos' | 'operacionId' | 'nombrePagador'>, busqueda: string): boolean {
  const nombre = busqueda.trim().toLowerCase()
  if (nombre !== '' && (c.nombrePagador ?? '').toLowerCase().includes(nombre)) return true
  const q = busqueda.replace(/[$.\s#]/g, '')
  if (q === '') return true
  return formatearPantalla(c.montoCentavos).replace(/[$.\s]/g, '').includes(q) || c.operacionId.includes(q)
}

export function filtrarCobrosVista(cobros: readonly CobroRecibido[], f: FiltroVista): CobroRecibido[] {
  const ahora = f.ahora ?? new Date()
  const dias = f.periodo === 'recientes' ? 1 : f.periodo === 'semana' ? 6 : null
  const desde = dias === null ? '' : diaBA(new Date(ahora.getTime() - dias * 86_400_000).toISOString())
  return cobros.filter(
    (c) =>
      deLaCuenta(c, f) &&
      (f.estado === 'todos' || categoriaCobro(c) === f.estado) &&
      coincideBusqueda(c, f.busqueda ?? '') &&
      (dias === null || diaBA(c.fechaPago) >= desde || categoriaCobro(c) === 'revisar'),
  )
}

export function contarARevisar(cobros: readonly CobroRecibido[], f: Pick<FiltroVista, 'cuentas' | 'cuenta'>): number {
  return cobros.filter((c) => deLaCuenta(c, f) && categoriaCobro(c) === 'revisar').length
}

/** Suma en centavos enteros. */
export function sumarMontos(cobros: readonly Pick<CobroRecibido, 'montoCentavos'>[]): number {
  return cobros.reduce((n, c) => n + c.montoCentavos, 0)
}

const ZONA = 'America/Argentina/Buenos_Aires'
const formatoPartes = new Intl.DateTimeFormat('es-AR', {
  timeZone: ZONA,
  day: '2-digit',
  month: '2-digit',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

function partes(d: Date): Record<string, string> {
  const r: Record<string, string> = {}
  for (const p of formatoPartes.formatToParts(d)) r[p.type] = p.value
  return r
}

/** Día de Buenos Aires como AAAA-MM-DD (comparable); una fecha rota queda vacía. */
export function diaBA(iso: string): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return ''
  const p = partes(d)
  return `${p.year}-${p.month}-${p.day}`
}

/** «Hoy 18:10», «Ayer 19:40», «14/12 13:52»; de otro año, «31/12/25 12:00». Hora de Buenos Aires. */
export function cuandoCobro(iso: string, ahora: Date): string {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const p = partes(d)
  const hora = `${p.hour}:${p.minute}`
  const dia = diaBA(iso)
  if (dia === diaBA(ahora.toISOString())) return `Hoy ${hora}`
  if (dia === diaBA(new Date(ahora.getTime() - 86_400_000).toISOString())) return `Ayer ${hora}`
  return `${p.day}/${p.month}${p.year === partes(ahora).year ? '' : `/${p.year.slice(-2)}`} ${hora}`
}

export interface CuentaParaPausar extends CuentaFacturacion {
  id: number
  activo: boolean
  verCobros?: boolean
  /** Para el aviso de un cambio a medias. */
  nombre?: string
}

export interface AccionFacturacionGlobal {
  accion: 'pausar' | 'reanudar'
  cuentas: { id: number; rubroId: number; nombre?: string }[]
}

function listaY(nombres: readonly string[]): string {
  return nombres.length <= 1 ? (nombres[0] ?? '') : `${nombres.slice(0, -1).join(', ')} y ${nombres[nombres.length - 1]}`
}

/** Aviso cuando el PUT de una cuenta falla después de cambiar otras (revisión F4): cuántas quedaron y cuáles no. */
export function textoCambioParcial(accion: 'pausar' | 'reanudar', hechas: readonly string[], faltan: readonly string[], motivo: string): string {
  const total = hechas.length + faltan.length
  const verbo = accion === 'pausar' ? 'pausó' : 'reanudó'
  const sin = accion === 'pausar' ? 'sin pausar' : 'sin reanudar'
  const quedo = faltan.length === 1 ? 'Quedó' : 'Quedaron'
  return `Se ${verbo} la facturación de ${hechas.length} de ${total} cuentas (${listaY(hechas)}). ${quedo} ${sin}: ${listaY(faltan)}. ${motivo}`
}

/**
 * «Pausar la facturación» de la cabecera (relevamiento 8.3): las cuentas activas que se consultan y facturan solas.
 * Si ninguna factura y alguna está pausada, «Reanudar». Mismo PUT por cuenta que Configuración (PIN, auditoría).
 */
export function accionFacturacionGlobal(cuentas: readonly CuentaParaPausar[]): AccionFacturacionGlobal | null {
  const vistas = cuentas.filter((c) => c.activo && c.verCobros === true && c.rubroId !== null)
  const con = (estado: 'ACTIVA' | 'PAUSADA') =>
    vistas
      .filter((c) => estadoFacturacionCuenta(c) === estado)
      .map((c) => ({ id: c.id, rubroId: c.rubroId as number, ...(c.nombre === undefined ? {} : { nombre: c.nombre }) }))
  const activas = con('ACTIVA')
  if (activas.length > 0) return { accion: 'pausar', cuentas: activas }
  const pausadas = con('PAUSADA')
  if (pausadas.length > 0) return { accion: 'reanudar', cuentas: pausadas }
  return null
}

/** Cobro que pide la ruta `#/cobros-recibidos/<id>` (T-PC5-08, HU-12): el id entero positivo o null. */
export function cobroPedido(partes: readonly string[]): number | null {
  const p = partes[0]
  if (p === undefined || !/^[1-9][0-9]{0,14}$/.test(p)) return null
  return Number(p)
}

/** «hoy 18:10», «ayer 9:00», «20/12 18:10»: la fecha dentro de una frase. */
export function cuandoEnFrase(iso: string, ahora: Date): string {
  return cuandoCobro(iso, ahora).replace(/^(Hoy|Ayer)/, (x) => x.toLowerCase())
}

export interface AvisoFacturar {
  titulo: string
  texto: string
}

/** Un aviso por cada motivo del 409 de «Facturar» (ADR 0114); «pago anotado» sale de `avisoPagoAnotado`. */
export function avisoDeDuda(d: DudaFacturar, ahora: Date): AvisoFacturar {
  switch (d.motivo) {
    case 'devuelto':
      return {
        titulo: d.devueltoCentavos > 0 ? `Mercado Pago devolvió ${formatearPantalla(d.devueltoCentavos)} de este cobro.` : 'Mercado Pago devolvió parte de este cobro.',
        texto: 'Si lo facturás, sale por el total.',
      }
    case 'no_figura':
      return { titulo: 'Mercado Pago no muestra este cobro.', texto: 'Revisalo en la app antes de facturarlo.' }
    case 'sin_comprobar':
      return { titulo: 'No se pudo preguntar a Mercado Pago si este cobro se devolvió.', texto: 'Revisalo en la app antes de facturarlo.' }
    case 'ticket_en_espera': {
      const tickets = d.tickets.map(
        (t) => `Ticket ${numeroLienzo(t.numeroTicket)} de ${cuandoEnFrase(t.hora, ahora)} · ${formatearPantalla(t.totalCentavos)}${t.enEspera ? ' · en espera' : ' · abierto en la caja'}.`,
      )
      return {
        titulo: 'Hay un ticket sin cobrar por ese monto.',
        texto: [...tickets, 'Si es de esa venta, cobrala en la caja: facturando acá puede quedar con dos facturas.'].join(' '),
      }
    }
    case 'cobro_abierto':
      return { titulo: 'Hay un cobro abierto en la caja por ese monto.', texto: 'Si es el mismo, terminá ese cobro en vez de facturarlo acá.' }
    case 'fiado_facturado': {
      const [f] = d.fiados
      const queda = 'anotalo en su cuenta: facturando acá queda con dos facturas.'
      if (f === undefined) return { titulo: 'Puede ser el pago de un fiado ya facturado.', texto: `Si es ese pago, ${queda}` }
      const monto = formatearPantalla(f.montoCentavos)
      if (d.fiados.length > 1) {
        return {
          titulo: `${listaY(d.fiados.map((x) => x.cliente))} deben ${monto} cada uno, con un fiado que ya tiene factura.`,
          texto: `Si es el pago de uno de ellos, ${queda}`,
        }
      }
      return {
        titulo: `${f.cliente} debe ${monto} ${f.saldoCompleto ? 'en total, con' : 'de'} un fiado que ya tiene factura.`,
        texto: `Si es ese pago, ${queda}`,
      }
    }
    case 'monto_distinto_venta':
      return {
        titulo: d.ventaNumeroTicket === null ? 'Hay ventas anotadas a esa hora por otro monto.' : `A esa hora está la venta ${numeroLienzo(d.ventaNumeroTicket)}, por otro monto.`,
        texto: 'Puede ser esa plata: revisalo antes de facturarlo.',
      }
    case 'restaurado':
      return { titulo: 'Puede haberse facturado antes de recuperar la copia.', texto: 'Fijate en ARCA antes de facturarlo.' }
    default:
      return { titulo: d.mensaje || 'Hay que revisarlo antes de facturar.', texto: '' }
  }
}

/** El estado de la factura de un pago anotado, para meterlo en una frase. */
export function textoFacturaAnotada(f: PagoPosible['factura']): string {
  if (f === null) return 'sin factura'
  const numero = f.numero === null ? '' : ` ${numeroFactura({ numero: f.numero, puntoVenta: f.puntoVenta })}`
  switch (f.estado) {
    case 'PendienteCAE':
      return 'factura en trámite'
    case 'RechazadaARCA':
      return 'factura rechazada por ARCA'
    case 'Descartado':
      return 'factura descartada'
    case 'AnuladaConNC':
      return `factura${numero} anulada con nota de crédito`
    case 'ConNCParcial':
      return `factura${numero} con nota de crédito parcial`
    default:
      return `factura${numero}`
  }
}

/** El aviso de la segunda ventana de «Facturar» (I-Facturar-o-no-es-venta); con varios pagos, el detalle va en la lista. */
export function avisoPagoAnotado(candidatos: readonly PagoPosible[], ahora: Date): AvisoFacturar {
  const [p] = candidatos
  if (candidatos.length !== 1 || p === undefined) {
    return {
      titulo: candidatos.length === 0 ? 'Puede ser un pago que ya anotaste.' : `Hay ${candidatos.length} pagos anotados que pueden ser este.`,
      texto: 'Si es el mismo, facturarlo acá lo facturaría dos veces.',
    }
  }
  const cuando = cuandoCobro(p.fechaHora, ahora)
  const donde = p.cobroDeCuenta ? (p.cliente ? 'su cuenta' : 'la cuenta de un cliente') : p.ventaNumeroTicket === null ? 'una venta' : `la venta ${numeroLienzo(p.ventaNumeroTicket)}`
  const factura = p.factura === null ? '' : ` (${textoFacturaAnotada(p.factura)})`
  return {
    titulo: `${/^\d/.test(cuando) ? 'El ' : ''}${cuando} anotaste un pago${p.cliente ? ` de ${p.cliente}` : ''} por ${formatearPantalla(p.montoCentavos)}.`,
    texto: `Si es el mismo, ya está contado en ${donde}${factura}: facturarlo acá lo facturaría dos veces.`,
  }
}

/** Antes de anular la factura de un cobro que ya es de un pago: si es de una venta se rehace desde ahí (ADR 0124); si es de una cuenta, no. */
export function avisoNcCobro(c: Pick<CobroRecibido, 'pagoId' | 'ventaNumeroTicket'>): (AvisoFacturar & { tipo: 'info' | 'atencion' }) | null {
  if (c.pagoId === null) return null
  const titulo = 'Este cobro ya está unido a un pago anotado.'
  if (c.ventaNumeroTicket !== null) {
    return {
      tipo: 'info',
      titulo,
      texto: `Cuando ARCA la autorice, vas a poder hacer la factura de nuevo desde la venta ${numeroLienzo(c.ventaNumeroTicket)}, si no tiene devoluciones.`,
    }
  }
  return { tipo: 'atencion', titulo, texto: 'Lo que anules no se va a poder volver a facturar desde el sistema.' }
}

/** El cartel de las cuentas sin rubro: las nombra y abre la primera que nombra. */
export function avisoSinRubro(frenadas: readonly { id: number; nombre: string }[]): { titulo: string; href: string } | null {
  const cuentas = [...new Map(frenadas.map((c) => [c.id, c])).values()]
  if (cuentas.length === 0) return null
  const nombres = cuentas.map((c) => c.nombre)
  const lista = nombres.length === 1 ? nombres[0] : `${nombres.slice(0, -1).join(', ')} y ${nombres.at(-1)}`
  return { titulo: `Falta elegir el rubro de ${lista}.`, href: hrefCuentaCobro(cuentas[0].id) }
}
