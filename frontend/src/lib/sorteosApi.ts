// Cliente HTTP del sorteo con cupones (RF-100, RN-32, CP-141). Contrato en la cabecera de lib/fixtures/sorteo.ts:
// importes en centavos, cantidades en milésimas, días «AAAA-MM-DD» y momentos en UTC. Un importe que no es entero se
// rechaza, no se redondea (RNF-12). Sin reintentos: lo repite la persona, con la misma clave.
import type { Api } from './api'
import { validadores } from './respuesta'

const { invalido, objeto: obj, entero, enteroONulo, texto, textoONulo, booleano, lista, opcional } = validadores({ ausenteEsNulo: true })

export type Situacion = 'BORRADOR' | 'PROGRAMADO' | 'EN_MARCHA' | 'LISTO_PARA_SORTEAR' | 'SUSPENDIDO' | 'SORTEADO' | 'RETIRADO'
const SITUACIONES: readonly Situacion[] = ['BORRADOR', 'PROGRAMADO', 'EN_MARCHA', 'LISTO_PARA_SORTEAR', 'SUSPENDIDO', 'SORTEADO', 'RETIRADO']

export interface FilaSorteo {
  id: number
  nombre: string
  situacion: Situacion
  desde: string | null
  hasta: string | null
  fechaSorteo: string | null
  enJuego: number
  premioCentavos: number
  ganador: number | null
}

export interface ProductoPremio {
  nombre: string
  cantidadMilesimas: number
}
export interface ProductoPremioConCosto extends ProductoPremio {
  productoId: number
  costoCentavos: number | null
}

export interface Resultado {
  id: number
  numero: number
  /** null: el cupón ganador fue gratis. */
  numeroTicket: number | null
  ventaEn: string | null
  ventaTotalCentavos: number | null
  elegidoEn: string
  usuario: string
  retiraHasta: string
  anuladoEn: string | null
}

export interface Retiro {
  entregadoEn: string
  usuario: string
}

export interface Anterior {
  numero: number
  numeroTicket: number | null
  ventaEn: string | null
  elegidoEn: string
  motivo: 'NO_RETIRADO' | 'ANULADO'
}

export interface Conteos {
  enJuego: number
  anulados: number
  ventas: number
  gratis: number
}

export interface FichaSorteo extends Conteos {
  id: number
  nombre: string
  situacion: Situacion
  desde: string | null
  hasta: string | null
  fechaSorteo: string | null
  retiraHasta: string | null
  plazoDias: number | null
  montoPorNumeroCentavos: number | null
  tope: number | null
  enlace: string | null
  premio: ProductoPremioConCosto[]
  costoCentavos: number
  margenPb: number | null
  ventasDeMasCentavos: number | null
  suspendidoEl: string | null
  motivoSuspension: string | null
  resultado: Resultado | null
  retiro: Retiro | null
  anteriores: Anterior[]
  otroDesde: string | null
}

export interface SorteoEnMarcha extends Conteos {
  id: number
  nombre: string
  situacion: Situacion
  premio: ProductoPremio[]
  desde: string
  hasta: string
  fechaSorteo: string
  retiraHasta: string
  montoPorNumeroCentavos: number
  tope: number
}

export interface EnMarcha {
  sorteo: SorteoEnMarcha | null
  gratisHoy: number
  gratisTope: number
}

export interface Cupon {
  id: number
  cuando: string
  numeroTicket: number | null
  gratis: boolean
  totalCentavos: number | null
  topeAplicado: boolean
  sinImprimir: boolean
  ventaAnulada: boolean
  fiadoCentavos: number | null
  devueltoCentavos: number | null
  numeros: { numero: number; anulado: boolean }[]
}

export interface PaginaCupones {
  cupones: Cupon[]
  /** null: al Cajero no le llega. */
  total: number | null
}

export interface CostoSorteo {
  costoCentavos: number
  margenPb: number | null
  ventasDeMasCentavos: number | null
  ejemplos: { compraCentavos: number; numeros: number }[]
}

function situacion(v: unknown): Situacion {
  const s = SITUACIONES.find((x) => x === v)
  if (s === undefined) throw invalido()
  return s
}

function conteos(o: Record<string, unknown>): Conteos {
  return { enJuego: entero(o.en_juego), anulados: entero(o.anulados), ventas: entero(o.ventas), gratis: entero(o.gratis) }
}

function productoPremio(v: unknown): ProductoPremio {
  const o = obj(v)
  return { nombre: texto(o.nombre), cantidadMilesimas: entero(o.cantidad_milesimas) }
}

const resultado = opcional((v): Resultado => {
  const o = obj(v)
  return {
    id: entero(o.id),
    numero: entero(o.numero),
    numeroTicket: enteroONulo(o.numero_ticket),
    ventaEn: textoONulo(o.venta_en),
    ventaTotalCentavos: enteroONulo(o.venta_total_centavos),
    elegidoEn: texto(o.elegido_en),
    usuario: texto(o.usuario),
    retiraHasta: texto(o.retira_hasta),
    anuladoEn: textoONulo(o.anulado_en),
  }
})

const retiro = opcional((v): Retiro => {
  const o = obj(v)
  return { entregadoEn: texto(o.entregado_en), usuario: texto(o.usuario) }
})

function anterior(v: unknown): Anterior {
  const o = obj(v)
  if (o.motivo !== 'NO_RETIRADO' && o.motivo !== 'ANULADO') throw invalido()
  return {
    numero: entero(o.numero),
    numeroTicket: enteroONulo(o.numero_ticket),
    ventaEn: textoONulo(o.venta_en),
    elegidoEn: texto(o.elegido_en),
    motivo: o.motivo,
  }
}

export function mapearFicha(v: unknown): FichaSorteo {
  const o = obj(v)
  return {
    ...conteos(o),
    id: entero(o.id),
    nombre: texto(o.nombre),
    situacion: situacion(o.situacion),
    desde: textoONulo(o.desde),
    hasta: textoONulo(o.hasta),
    fechaSorteo: textoONulo(o.fecha_sorteo),
    retiraHasta: textoONulo(o.retira_hasta),
    plazoDias: enteroONulo(o.plazo_dias),
    montoPorNumeroCentavos: enteroONulo(o.monto_por_numero_centavos),
    tope: enteroONulo(o.tope),
    enlace: textoONulo(o.enlace),
    premio: lista(o.premio).map((p) => {
      const x = obj(p)
      return { ...productoPremio(x), productoId: entero(x.producto_id), costoCentavos: enteroONulo(x.costo_centavos) }
    }),
    costoCentavos: entero(o.costo_centavos),
    margenPb: enteroONulo(o.margen_pb),
    ventasDeMasCentavos: enteroONulo(o.ventas_de_mas_centavos),
    suspendidoEl: textoONulo(o.suspendido_el),
    motivoSuspension: textoONulo(o.motivo_suspension),
    resultado: resultado(o.resultado),
    retiro: retiro(o.retiro),
    anteriores: o.anteriores === null || o.anteriores === undefined ? [] : lista(o.anteriores).map(anterior),
    otroDesde: textoONulo(o.otro_desde),
  }
}

export function mapearFilas(v: unknown): FilaSorteo[] {
  return lista(obj(v).sorteos).map((s) => {
    const o = obj(s)
    return {
      id: entero(o.id),
      nombre: texto(o.nombre),
      situacion: situacion(o.situacion),
      desde: textoONulo(o.desde),
      hasta: textoONulo(o.hasta),
      fechaSorteo: textoONulo(o.fecha_sorteo),
      enJuego: entero(o.en_juego),
      premioCentavos: entero(o.premio_centavos),
      ganador: enteroONulo(o.ganador),
    }
  })
}

export function mapearEnMarcha(v: unknown): EnMarcha {
  const o = obj(v)
  let sorteo: SorteoEnMarcha | null = null
  if (o.sorteo !== null) {
    const s = obj(o.sorteo)
    sorteo = {
      ...conteos(s),
      id: entero(s.id),
      nombre: texto(s.nombre),
      situacion: situacion(s.situacion),
      premio: lista(s.premio).map(productoPremio),
      desde: texto(s.desde),
      hasta: texto(s.hasta),
      fechaSorteo: texto(s.fecha_sorteo),
      retiraHasta: texto(s.retira_hasta),
      montoPorNumeroCentavos: entero(s.monto_por_numero_centavos),
      tope: entero(s.tope),
    }
  }
  return { sorteo, gratisHoy: entero(o.gratis_hoy), gratisTope: entero(o.gratis_tope) }
}

function mapearCupon(v: unknown): Cupon {
  const o = obj(v)
  return {
    id: entero(o.id),
    cuando: texto(o.cuando),
    numeroTicket: enteroONulo(o.numero_ticket),
    gratis: booleano(o.gratis),
    totalCentavos: enteroONulo(o.total_centavos),
    topeAplicado: booleano(o.tope_aplicado),
    sinImprimir: booleano(o.sin_imprimir),
    ventaAnulada: booleano(o.venta_anulada),
    fiadoCentavos: enteroONulo(o.fiado_centavos),
    devueltoCentavos: enteroONulo(o.devuelto_centavos),
    numeros: lista(o.numeros).map((n) => {
      const x = obj(n)
      return { numero: entero(x.numero), anulado: booleano(x.anulado) }
    }),
  }
}

export function mapearCupones(v: unknown): PaginaCupones {
  const o = obj(v)
  return { cupones: lista(o.cupones).map(mapearCupon), total: enteroONulo(o.total) }
}

function mapearCosto(v: unknown): CostoSorteo {
  const o = obj(v)
  return {
    costoCentavos: entero(o.costo_centavos),
    margenPb: enteroONulo(o.margen_pb),
    ventasDeMasCentavos: enteroONulo(o.ventas_de_mas_centavos),
    ejemplos: lista(o.ejemplos).map((e) => {
      const x = obj(e)
      return { compraCentavos: entero(x.compra_centavos), numeros: entero(x.numeros) }
    }),
  }
}

export interface ClienteSorteosApi {
  listar(): Promise<FilaSorteo[]>
  enMarcha(): Promise<EnMarcha>
  obtener(id: number): Promise<FichaSorteo>
  cupones(id: number, antesDe?: number): Promise<PaginaCupones>
  simular(cuerpo: Record<string, unknown>): Promise<CostoSorteo>
  crear(cuerpo: Record<string, unknown>): Promise<FichaSorteo>
  modificar(id: number, cuerpo: Record<string, unknown>): Promise<FichaSorteo>
  suspender(id: number, d: { motivo: string; pin: string }): Promise<FichaSorteo>
  reanudar(id: number, d: { pin: string }): Promise<FichaSorteo>
  cuponGratis(id: number, d: { claveSolicitud: string; pin?: string }): Promise<{ cupon: Cupon; gratisHoy: number }>
  reimprimir(cuponId: number, d: { claveSolicitud: string; pin?: string }): Promise<Cupon>
  elegirGanador(id: number, d: { claveSolicitud: string; pin: string; reemplazaA?: number }): Promise<void>
  retirar(id: number, d: { claveSolicitud: string; resultadoId: number }): Promise<void>
}

const conPin = (d: { claveSolicitud: string; pin?: string }) => ({
  clave_solicitud: d.claveSolicitud,
  ...(d.pin === undefined ? {} : { pin: d.pin }),
})

export function crearClienteSorteosApi(api: Api): ClienteSorteosApi {
  const base = '/api/sorteos'
  const ficha = async (metodo: string, ruta: string, cuerpo: unknown) => mapearFicha(obj(await api.pedir(metodo, ruta, cuerpo)).sorteo)
  return {
    listar: async () => mapearFilas(await api.pedir('GET', base)),
    enMarcha: async () => mapearEnMarcha(await api.pedir('GET', `${base}/en-marcha`)),
    obtener: async (id) => mapearFicha(await api.pedir('GET', `${base}/${id}`)),
    cupones: async (id, antesDe) =>
      mapearCupones(await api.pedir('GET', `${base}/${id}/cupones${antesDe === undefined ? '' : `?antes_de=${antesDe}`}`)),
    simular: async (cuerpo) => mapearCosto(await api.pedir('POST', `${base}/simular`, cuerpo)),
    crear: (cuerpo) => ficha('POST', base, cuerpo),
    modificar: (id, cuerpo) => ficha('PUT', `${base}/${id}`, cuerpo),
    suspender: (id, d) => ficha('POST', `${base}/${id}/suspender`, { motivo: d.motivo, pin: d.pin }),
    reanudar: (id, d) => ficha('POST', `${base}/${id}/reanudar`, { pin: d.pin }),
    cuponGratis: async (id, d) => {
      const o = obj(await api.pedir('POST', `${base}/${id}/cupones-gratis`, conPin(d)))
      return { cupon: mapearCupon(o.cupon), gratisHoy: entero(o.gratis_hoy) }
    },
    reimprimir: async (cuponId, d) => mapearCupon(obj(await api.pedir('POST', `${base}/cupones/${cuponId}/reimprimir`, conPin(d))).cupon),
    elegirGanador: async (id, d) => {
      await api.pedir('POST', `${base}/${id}/ganador`, {
        clave_solicitud: d.claveSolicitud,
        pin: d.pin,
        ...(d.reemplazaA === undefined ? {} : { reemplaza_a: d.reemplazaA }),
      })
    },
    retirar: async (id, d) => {
      await api.pedir('POST', `${base}/${id}/retiro`, { clave_solicitud: d.claveSolicitud, resultado_id: d.resultadoId })
    },
  }
}
