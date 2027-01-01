// Cliente HTTP de combos sugeridos y resultado de ofertas (RF-85, RN-25, RN-17, RN-26; T-PC5-12 tanda 1). Solo Dueño.
// Contrato: backend/internal/ofertas/adaptadores/http/combos.go. Todo importe llega en centavos enteros seguros
// (RNF-12): uno que no lo es tira el pedido. Al aceptar, el cliente NUNCA manda montos: solo los ids que vinieron en
// la sugerencia (el servidor recalcula). Sin reintentos: lo repite la persona.
import { type Api } from './api'
import { mapearOferta, type Oferta } from './ofertasApi'
import { validadores } from './respuesta'

const { invalido, objeto: obj, entero, enteroONulo, texto, textoONulo, booleano, lista } = validadores({ ausenteEsNulo: true, listaNulaVacia: true })

export type TipoImporteResultado = 'real' | 'estimada'
export type TipoComisionResultado = 'ninguna' | 'estimada' | 'real'

export interface ProductoCombo {
  productoId: number
  nombre: string
  tickets: number
}

export interface Sugerencia {
  titulo: string
  /** Texto para mostrar bajo los nombres («A + B: llevá los dos y ahorrá»). */
  frase?: string
  disparadores: ProductoCombo[]
  complemento: ProductoCombo
  ticketsGrupo: number
  ticketsDisparadores: number
  frecuenciaPb: number
  precioNormalCentavos: number
  costoTotalCentavos: number
  costoEstimado: boolean
  descuentoMaximoSeguroCentavos: number
  descuentoPropuestoCentavos: number
  /** Frase del servidor: no se muestra (decisión 2 del Dueño); queda por si hace falta. */
  aviso: string | null
  aceptable: boolean
  ofertaExistenteId: number | null
  solapaConOfertaId: number | null
}

export interface Sugerencias {
  dias: number
  desde: string
  hasta: string
  ticketsPeriodo: number
  minimoTickets: number
  margenMinimoPb: number
  sugerencias: Sugerencia[]
}

export interface TotalesResultado {
  montoCentavos: number
  costoCentavos: number
  gananciaCentavos: number
  comisionCentavos: number
  netaCentavos: number
  gananciaTipo: TipoImporteResultado
  comisionTipo: TipoComisionResultado
}

export interface TotalesConjunto extends TotalesResultado {
  margenRequeridoCentavos: number
  cumplePiso: boolean
}

export interface AvisoComisionResultado {
  cuentaCobroId: number
  mensaje: string
}

export interface ResultadoOferta {
  ofertaId: number
  titulo: string
  tipo: 'PRECIO' | 'CANTIDAD' | 'ESCALERA' | 'COMBO' | 'CRUZADA' | 'CATEGORIA' | 'MONTO'
  /** Solo por monto: tickets que llegaron al importe, los de antes y lo descontado. */
  monto?: { tickets: number; dias: number; antesTickets: number; antesDias: number; conDescuento: number; descontadoCentavos: number } | null
  /** Solo por categoría: lo vendido de los productos por peso, que va aparte de las unidades. */
  vendidasGramos?: number
  antesGramos?: number
  /** RF-85: en una escalera, cuántos tickets llevaron cada cantidad (también la de 1). */
  ticketsPorEscalon?: { cantidadDesde: number; tickets: number }[]
  estado: 'BORRADOR' | 'ACTIVA' | 'FINALIZADA'
  vigenciaDesde: string
  vigenciaHasta: string
  final: boolean
  avisosMostrados: number
  avisosAceptados: number
  ventasAsociadas: number
  margenMinimoPb: number
  vendidasMilesimas?: number
  dias?: number
  vendidasPorDia?: number
  antesPorDia?: number
  /** Lo que se habría ganado sin la oferta en esos días; sin la clave, no venía vendiendo. */
  sinOfertaCentavos?: number
  oferta: TotalesResultado
  conjunto: TotalesConjunto
  avisosComision: AvisoComisionResultado[]
}

export interface ClienteCombosApi {
  /** `dias`: período a mirar (7 a 365); sin él, el de la configuración. */
  sugerencias(dias?: number): Promise<Sugerencias>
  /** Solo ids: `{"disparadores":[…],"complemento_id":n}`. Devuelve el borrador creado. */
  aceptar(a: { disparadores: readonly number[]; complementoId: number; tipo?: 'COMBO' | 'CRUZADA'; dias?: number }, opciones?: { signal?: AbortSignal }): Promise<Oferta>
  resultado(id: number): Promise<ResultadoOferta>
}

function mapearProducto(v: unknown): ProductoCombo {
  const o = obj(v)
  return { productoId: entero(o.producto_id), nombre: texto(o.nombre), tickets: entero(o.tickets) }
}

function mapearSugerencia(v: unknown): Sugerencia {
  const o = obj(v)
  return {
    titulo: texto(o.titulo),
    ...(typeof o.frase === 'string' && o.frase !== '' ? { frase: o.frase } : {}),
    disparadores: lista(o.disparadores).map(mapearProducto),
    complemento: mapearProducto(o.complemento),
    ticketsGrupo: entero(o.tickets_grupo),
    ticketsDisparadores: entero(o.tickets_disparadores),
    frecuenciaPb: entero(o.frecuencia_pb),
    precioNormalCentavos: entero(o.precio_normal_centavos),
    costoTotalCentavos: entero(o.costo_total_centavos),
    costoEstimado: booleano(o.costo_estimado),
    descuentoMaximoSeguroCentavos: entero(o.descuento_maximo_seguro_centavos),
    descuentoPropuestoCentavos: entero(o.descuento_propuesto_centavos),
    aviso: textoONulo(o.aviso),
    aceptable: booleano(o.aceptable),
    ofertaExistenteId: enteroONulo(o.oferta_existente_id),
    solapaConOfertaId: enteroONulo(o.solapa_con_oferta_id),
  }
}

export function mapearSugerencias(v: unknown): Sugerencias {
  const o = obj(v)
  return {
    dias: entero(o.dias),
    desde: texto(o.desde),
    hasta: texto(o.hasta),
    ticketsPeriodo: entero(o.tickets_periodo),
    minimoTickets: entero(o.minimo_tickets),
    margenMinimoPb: entero(o.margen_minimo_pb),
    sugerencias: lista(o.sugerencias).map(mapearSugerencia),
  }
}

function tipoGanancia(v: unknown): TipoImporteResultado {
  const t = texto(v)
  if (t !== 'real' && t !== 'estimada') throw invalido()
  return t
}
function tipoComision(v: unknown): TipoComisionResultado {
  const t = texto(v)
  if (t !== 'ninguna' && t !== 'estimada' && t !== 'real') throw invalido()
  return t
}

function mapearTotales(v: unknown): TotalesResultado {
  const o = obj(v)
  return {
    montoCentavos: entero(o.monto_centavos),
    costoCentavos: entero(o.costo_centavos),
    gananciaCentavos: entero(o.ganancia_centavos),
    comisionCentavos: entero(o.comision_centavos),
    netaCentavos: entero(o.neta_centavos),
    gananciaTipo: tipoGanancia(o.ganancia_tipo),
    comisionTipo: tipoComision(o.comision_tipo),
  }
}

function mapearResultadoMonto(v: unknown): NonNullable<ResultadoOferta['monto']> {
  const o = obj(v)
  return {
    tickets: entero(o.tickets),
    dias: entero(o.dias),
    antesTickets: entero(o.antes_tickets),
    antesDias: entero(o.antes_dias),
    conDescuento: entero(o.con_descuento),
    descontadoCentavos: entero(o.descontado_centavos),
  }
}

export function mapearResultado(v: unknown): ResultadoOferta {
  const o = obj(v)
  const tipo = texto(o.tipo)
  const estado = texto(o.estado)
  if (tipo !== 'PRECIO' && tipo !== 'CANTIDAD' && tipo !== 'ESCALERA' && tipo !== 'COMBO' && tipo !== 'CRUZADA' && tipo !== 'CATEGORIA' && tipo !== 'MONTO') throw invalido()
  if (estado !== 'BORRADOR' && estado !== 'ACTIVA' && estado !== 'FINALIZADA') throw invalido()
  const c = obj(o.conjunto)
  return {
    ofertaId: entero(o.oferta_id),
    titulo: texto(o.titulo),
    tipo,
    estado,
    vigenciaDesde: texto(o.vigencia_desde),
    vigenciaHasta: texto(o.vigencia_hasta),
    final: booleano(o.final),
    ...(o.monto === undefined || o.monto === null ? {} : { monto: mapearResultadoMonto(o.monto) }),
    ...(Array.isArray(o.tickets_por_escalon) && o.tickets_por_escalon.length > 0
      ? {
          ticketsPorEscalon: o.tickets_por_escalon.map((t) => {
            const x = obj(t)
            return { cantidadDesde: entero(x.cantidad_desde), tickets: entero(x.tickets) }
          }),
        }
      : {}),
    avisosMostrados: entero(o.avisos_mostrados),
    avisosAceptados: entero(o.avisos_aceptados),
    ventasAsociadas: entero(o.ventas_asociadas),
    margenMinimoPb: entero(o.margen_minimo_pb),
    ...(o.vendidas_milesimas === undefined
      ? {}
      : { vendidasMilesimas: entero(o.vendidas_milesimas), dias: entero(o.dias), vendidasPorDia: entero(o.vendidas_por_dia_milesimas), antesPorDia: entero(o.antes_por_dia_milesimas) }),
    ...(typeof o.vendidas_gramos === 'number' ? { vendidasGramos: entero(o.vendidas_gramos) } : {}),
    ...(typeof o.antes_gramos === 'number' ? { antesGramos: entero(o.antes_gramos) } : {}),
    ...(typeof o.sin_oferta_centavos === 'number' ? { sinOfertaCentavos: entero(o.sin_oferta_centavos) } : {}),
    oferta: mapearTotales(o.oferta),
    conjunto: { ...mapearTotales(c), margenRequeridoCentavos: entero(c.margen_requerido_centavos), cumplePiso: booleano(c.cumple_piso) },
    avisosComision: lista(o.avisos_comision).map((a) => {
      const x = obj(a)
      return { cuentaCobroId: entero(x.cuenta_cobro_id), mensaje: texto(x.mensaje) }
    }),
  }
}

export function crearClienteCombosApi(api: Api): ClienteCombosApi {
  return {
    async sugerencias(dias) {
      return mapearSugerencias(await api.pedir<unknown>('GET', `/api/ofertas/sugerencias${dias === undefined ? '' : `?dias=${dias}`}`))
    },
    async aceptar(a, opciones) {
      const cuerpo = { disparadores: [...a.disparadores], complemento_id: a.complementoId, ...(a.tipo ? { tipo: a.tipo } : {}), ...(a.dias ? { dias: a.dias } : {}) }
      const r = await api.pedir<unknown>('POST', '/api/ofertas/sugerencias/aceptar', cuerpo, opciones)
      return mapearOferta(obj(r).oferta)
    },
    async resultado(id) {
      return mapearResultado(await api.pedir<unknown>('GET', `/api/ofertas/${id}/resultado`))
    },
  }
}
