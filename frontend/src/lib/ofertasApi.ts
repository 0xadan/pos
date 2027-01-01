// Cliente HTTP de ofertas del Dueño (RF-14, RF-85, RN-25, CP-58, CP-60). Importes en centavos, cantidades en
// milésimas y porcentajes en puntos básicos, todo entero seguro (RNF-12): un valor que no lo es se rechaza, no se
// redondea. Sin reintentos: lo repite la persona. Plan T-PC5-01, tanda 1.
import { type Api } from './api'
import { validadores } from './respuesta'

const { invalido, objeto: obj, entero, enteroONulo, texto, booleano, lista } = validadores({ ausenteEsNulo: true })

export type TipoOferta = 'PRECIO' | 'CANTIDAD' | 'ESCALERA' | 'COMBO' | 'CRUZADA' | 'CATEGORIA' | 'MONTO'
export type EstadoOferta = 'BORRADOR' | 'ACTIVA' | 'FINALIZADA'
export type RolItemOferta = 'ITEM' | 'DISPARADOR' | 'COMPLEMENTO'

/** RN-25: la oferta que se apagó sola bajo el costo. `productoNombre` null = el costo del conjunto. */
export interface Apagada {
  motivo: 'SUBIO_COSTO' | 'BAJO_COSTO'
  desde: string
  productoNombre: string | null
  grupo: boolean
  costoCentavos: number
  precioCentavos: number
  porKilo: boolean
  cartelSacado: boolean
}

/** RF-14: un escalón de la escalera; desde esa cantidad, cada unidad vale `precioCentavos`. */
export interface Escalon {
  cantidadDesde: number
  precioCentavos: number
}

/** RN-31: lo que deja cada escalón, por unidad. `vecesDecimas` 43 = «4,3 veces más»; null si no deja ganancia. */
export interface EscalonEvaluado extends Escalon {
  margenCentavos: number
  margenPb: number | null
  cumplePiso: boolean
  precioMinimoCentavos: number
  vecesDecimas: number | null
}

export interface EvaluacionOferta {
  precioNormalCentavos: number
  precioOfertaCentavos: number
  descuentoCentavos: number
  costoTotalCentavos: number
  costoEstimado: boolean
  /** AAAA-MM-DD de la compra de la que sale el costo; sin la clave, no hay. */
  costoCompraFecha?: string
  margenCentavos: number
  margenPb: number | null
  margenSinOfertaCentavos: number
  margenRequeridoCentavos: number
  cumplePiso: boolean
  descuentoMaximoSeguroCentavos: number
  ventasExtraCada100: number | null
  noAlcanza: boolean
  /** Ausente en una respuesta que no lo manda. */
  bajoCosto?: boolean
  /** Solo en una escalera. */
  escalones?: EscalonEvaluado[]
}

export interface CategoriaOferta {
  id: number
  nombre: string
}

/** RN-31: un producto de la categoría con la cuenta que hizo el backend (por unidad o por kilo). */
export interface ProductoParticipante {
  productoId: number
  nombre: string
  porKilo: boolean
  precioCentavos: number
  precioOfertaCentavos: number
  costoCentavos: number | null
  margenCentavos: number | null
  margenPb: number | null
  conComisionCentavos: number | null
}

export interface ProductoAfuera extends ProductoParticipante {
  costoEstimado: boolean
  situacion: 'NO_CUMPLE' | 'NUEVO' | 'VUELVE_A_CUMPLIR'
  /** null en un nuevo y en el que vuelve a cumplir. */
  motivo: string | null
  salioEn: string | null
  subioCosto: boolean
}

export interface Participantes {
  total: number
  participan: number
  ultimaSalidaId: number
  /** La comisión más alta cargada; `medio` null si no hay ninguna. */
  comision: { pb: number; medio: 'TRANSFERENCIA' | 'QR' | 'TARJETA' | null; cuotasPb: number }
  menosDejan: ProductoParticipante[]
  masDeja: ProductoParticipante | null
  afuera: ProductoAfuera[]
  /** Por monto: cuántos hay afuera por cada motivo (sin ceros) y cuántos se pueden sumar. */
  porMotivo?: Record<string, number>
  paraSumar?: number
}

/** Un renglón del ticket de ejemplo (por monto): el descuento llega positivo y `motivo` null es el que lo recibe. */
export interface LineaEjemplo {
  descripcion: string
  cantidadMilesimas: number
  pesable: boolean
  importeCentavos: number
  descuentoCentavos: number
  motivo: string | null
  ganaCentavos: number
}

/** RF-14: el último ticket que llegó al importe, con lo que dejaría. Los totales del descuento llegan positivos. */
export interface EjemploMonto {
  lineas: LineaEjemplo[]
  totalCentavos: number
  baseCentavos: number
  descuentoCentavos: number
  pagaCentavos: number
  ganaCentavos: number
  ganaPb: number | null
  sinDescuentoGanaCentavos: number
  conComisionGanaCentavos: number | null
}

/** Los productos que salieron solos de una oferta por categoría y todavía no se vieron. */
export interface SalidaOferta {
  ofertaId: number
  titulo: string
  porCosto: boolean
  productos: string[]
}

export interface ItemOferta {
  productoId: number
  nombre: string
  tipoProducto: 'NORMAL' | 'PESABLE'
  cantidadMilesimas: number
  rol: RolItemOferta
}

/** El grupo de precio de una oferta que vale para todo el grupo (propuesta 0144); sin nombre si el grupo ya no existe. */
export interface GrupoOferta {
  id: number
  nombre: string
  cantidadProductos: number
}

export interface Oferta {
  id: number
  titulo: string
  tipo: TipoOferta
  estado: EstadoOferta
  origen: string
  /** RF-83: el paso del asistente que la armó; null si no fue el asistente. */
  asistentePasoId?: number | null
  /** RF-99: nombre de quien la armó; ausente en las viejas. */
  armadaPor?: string
  precioCentavos: number | null
  cantidadMinima: number | null
  /** De menor a mayor cantidad; vacío en los demás tipos (así llega de la API). */
  escalones?: Escalon[]
  descuentoCentavos: number | null
  descuentoPb: number | null
  margenMinimoPb: number
  vigenciaDesde: string
  vigenciaHasta: string
  vigente: boolean
  /** Apagada sola bajo el costo: la caja cobra el precio normal hasta que se la guarde. */
  apagada?: Apagada | null
  items: ItemOferta[]
  /** Solo en una oferta por categoría (RF-14); null en las demás. */
  categoria?: CategoriaOferta | null
  /** Solo en una oferta por monto: desde qué importe vale; null en las demás. */
  montoMinimoCentavos?: number | null
  /** Solo en el detalle de una oferta por monto; null si ningún ticket llegó. */
  ejemplo?: EjemploMonto | null
  /** Solo en el detalle de una oferta por categoría o por monto. */
  participantes?: Participantes | null
  /** Solo en la lista de esas dos: cuántos participan y cuántos salieron sin sumar. */
  participan?: number
  salidos?: number
  /** Vale para todo el grupo: `items` son sus productos. */
  grupo?: GrupoOferta
  evaluacion: EvaluacionOferta
  createdAt: string
  updatedAt: string
  /** Días que rige (1 = lunes); vacío = todos. */
  diasSemana?: number[]
  /** Solo en la lista: unidades (milésimas) o gramos vendidos con la oferta. */
  vendidoMilesimas?: number
  /** Ofertas activas con algún producto en común en esas fechas. */
  sePisaCon?: SePisa[]
  /** Solo en el detalle. */
  ritmo?: Ritmo
  /** Hay un cartel impreso que no se marcó como sacado, termine o no la oferta (RF-16). */
  cartelColgado?: boolean
}

export interface SePisa {
  ofertaId: number
  titulo: string
  vigenciaDesde: string
  vigenciaHasta: string
}

/** Milésimas por día del producto principal; `necesitaPorDia` es null si no venía vendiendo o la oferta no deja margen. */
export interface Ritmo {
  vendiaPorDia: number
  necesitaPorDia: number | null
}

export interface Simulacion {
  evaluacion: EvaluacionOferta
  ritmo: Ritmo | null
  sePisaCon: SePisa[]
  /** Solo al simular una oferta por categoría o por monto. */
  participantes?: Participantes | null
  /** Solo al simular una oferta por monto. */
  ejemplo?: EjemploMonto | null
}

export interface ListaConGanancia {
  ofertas: Oferta[]
  /** Del mes en curso; null si el backend no lo manda. */
  gananciaMesCentavos: number | null
  gananciaMesEstimada: boolean
}

export interface AlertaOferta {
  ofertaId: number
  titulo: string
  apagada: boolean
  evaluacion: EvaluacionOferta
}

/** Cuerpo del contrato (snake_case; lo arma `cuerpoOferta` de ofertasVista). */
export type CuerpoOferta = Record<string, unknown>

export interface ClienteOfertasApi {
  listar(estado?: string): Promise<Oferta[]>
  listarConGanancia(): Promise<ListaConGanancia>
  obtener(id: number): Promise<Oferta>
  /** Repetir la misma clave devuelve la oferta ya creada; con otros datos, 409 `clave_repetida`. */
  crear(cuerpo: CuerpoOferta, claveSolicitud: string): Promise<Oferta>
  modificar(id: number, cuerpo: CuerpoOferta): Promise<Oferta>
  /** Con `forzar` manda `forzar_bajo_piso` y el PIN; el PIN nunca se guarda. */
  activar(id: number, forzar?: { pin: string }): Promise<Oferta>
  finalizar(id: number): Promise<Oferta>
  simular(cuerpo: CuerpoOferta): Promise<EvaluacionOferta>
  /** Como `simular`, con el ritmo de venta y con qué ofertas se pisa. */
  simularCompleto(cuerpo: CuerpoOferta): Promise<Simulacion>
  alertas(): Promise<AlertaOferta[]>
  /** H2: ventas que usaron la oferta (GET /api/ofertas/{id}/resultado). */
  ventasAsociadas(id: number): Promise<number>
  salidas(): Promise<SalidaOferta[]>
  /** Marca como vistas las salidas hasta `hastaId` (al abrir la ficha). */
  salidasVistas(ofertaId: number, hastaId: number): Promise<void>
  /** «Sumarlo»: devuelve cómo quedaron los participantes. */
  aceptarParticipante(ofertaId: number, productoId: number): Promise<Participantes>
}

export function mapearEvaluacion(v: unknown): EvaluacionOferta {
  const o = obj(v)
  return {
    precioNormalCentavos: entero(o.precio_normal_centavos),
    precioOfertaCentavos: entero(o.precio_oferta_centavos),
    descuentoCentavos: entero(o.descuento_centavos),
    costoTotalCentavos: entero(o.costo_total_centavos),
    costoEstimado: booleano(o.costo_estimado),
    ...(typeof o.costo_compra_fecha === 'string' ? { costoCompraFecha: o.costo_compra_fecha } : {}),
    margenCentavos: entero(o.margen_centavos),
    margenPb: enteroONulo(o.margen_pb),
    margenSinOfertaCentavos: entero(o.margen_sin_oferta_centavos),
    margenRequeridoCentavos: entero(o.margen_requerido_centavos),
    cumplePiso: booleano(o.cumple_piso),
    descuentoMaximoSeguroCentavos: entero(o.descuento_maximo_seguro_centavos),
    ventasExtraCada100: enteroONulo(o.ventas_extra_cada_100),
    noAlcanza: booleano(o.no_alcanza),
    ...(o.bajo_costo === undefined ? {} : { bajoCosto: booleano(o.bajo_costo) }),
    ...(Array.isArray(o.escalones) && o.escalones.length > 0 ? { escalones: o.escalones.map(mapearEscalonEvaluado) } : {}),
  }
}

export function mapearEscalon(v: unknown): Escalon {
  const o = obj(v)
  return { cantidadDesde: entero(o.cantidad_desde), precioCentavos: entero(o.precio_centavos) }
}

function mapearEscalonEvaluado(v: unknown): EscalonEvaluado {
  const o = obj(v)
  return {
    ...mapearEscalon(v),
    margenCentavos: entero(o.margen_centavos),
    margenPb: enteroONulo(o.margen_pb),
    cumplePiso: booleano(o.cumple_piso),
    precioMinimoCentavos: entero(o.precio_minimo_centavos),
    vecesDecimas: enteroONulo(o.veces_decimas),
  }
}

export function mapearApagada(v: unknown): Apagada {
  const o = obj(v)
  const motivo = texto(o.motivo)
  if (motivo !== 'SUBIO_COSTO' && motivo !== 'BAJO_COSTO') throw invalido()
  return {
    motivo,
    desde: texto(o.desde),
    productoNombre: o.producto_nombre === null || o.producto_nombre === undefined ? null : texto(o.producto_nombre),
    grupo: booleano(o.grupo),
    costoCentavos: entero(o.costo_centavos),
    precioCentavos: entero(o.precio_centavos),
    porKilo: booleano(o.por_kilo),
    cartelSacado: booleano(o.cartel_sacado),
  }
}

function mapearItem(v: unknown): ItemOferta {
  const o = obj(v)
  const tipo = texto(o.tipo_producto)
  const rol = texto(o.rol)
  if (tipo !== 'NORMAL' && tipo !== 'PESABLE') throw invalido()
  if (rol !== 'ITEM' && rol !== 'DISPARADOR' && rol !== 'COMPLEMENTO') throw invalido()
  return { productoId: entero(o.producto_id), nombre: texto(o.nombre), tipoProducto: tipo, cantidadMilesimas: entero(o.cantidad_milesimas), rol }
}

function mapearGrupo(v: unknown): GrupoOferta {
  const o = obj(v)
  return { id: entero(o.id), nombre: texto(o.nombre), cantidadProductos: entero(o.cantidad_productos) }
}

function mapearSePisa(v: unknown): SePisa {
  const o = obj(v)
  return { ofertaId: entero(o.oferta_id), titulo: texto(o.titulo), vigenciaDesde: texto(o.vigencia_desde), vigenciaHasta: texto(o.vigencia_hasta) }
}

function mapearRitmo(v: unknown): Ritmo | null {
  if (v === null || v === undefined) return null
  const o = obj(v)
  return { vendiaPorDia: entero(o.vendia_por_dia_milesimas), necesitaPorDia: enteroONulo(o.necesita_por_dia_milesimas) }
}

function mapearCategoriaOferta(v: unknown): CategoriaOferta {
  const o = obj(v)
  return { id: entero(o.id), nombre: texto(o.nombre) }
}

function mapearParticipante(v: unknown): ProductoParticipante {
  const o = obj(v)
  return {
    productoId: entero(o.producto_id),
    nombre: texto(o.nombre),
    porKilo: booleano(o.por_kilo),
    precioCentavos: entero(o.precio_centavos),
    precioOfertaCentavos: entero(o.precio_oferta_centavos),
    costoCentavos: enteroONulo(o.costo_centavos),
    margenCentavos: enteroONulo(o.margen_centavos),
    margenPb: enteroONulo(o.margen_pb),
    conComisionCentavos: enteroONulo(o.con_comision_centavos),
  }
}

function mapearAfuera(v: unknown): ProductoAfuera {
  const o = obj(v)
  const situacion = texto(o.situacion)
  if (situacion !== 'NO_CUMPLE' && situacion !== 'NUEVO' && situacion !== 'VUELVE_A_CUMPLIR') throw invalido()
  return {
    ...mapearParticipante(v),
    costoEstimado: booleano(o.costo_estimado),
    situacion,
    motivo: o.motivo === null || o.motivo === undefined ? null : texto(o.motivo),
    salioEn: o.salio_en === null || o.salio_en === undefined ? null : texto(o.salio_en),
    subioCosto: booleano(o.subio_costo),
  }
}

export function mapearParticipantes(v: unknown): Participantes {
  const o = obj(v)
  const c = obj(o.comision)
  const medio = c.medio === null || c.medio === undefined ? null : texto(c.medio)
  if (medio !== null && medio !== 'TRANSFERENCIA' && medio !== 'QR' && medio !== 'TARJETA') throw invalido()
  return {
    total: entero(o.total),
    participan: entero(o.participan),
    ultimaSalidaId: enteroONulo(o.ultima_salida_id) ?? 0,
    comision: { pb: entero(c.pb), medio, cuotasPb: entero(c.cuotas_pb) },
    menosDejan: lista(o.menos_dejan ?? []).map(mapearParticipante),
    masDeja: o.mas_deja === null || o.mas_deja === undefined ? null : mapearParticipante(o.mas_deja),
    afuera: lista(o.afuera ?? []).map(mapearAfuera),
    ...(o.por_motivo === undefined || o.por_motivo === null
      ? {}
      : { porMotivo: Object.fromEntries(Object.entries(obj(o.por_motivo)).map(([k, n]) => [k, entero(n)])) }),
    ...(o.para_sumar === undefined || o.para_sumar === null ? {} : { paraSumar: entero(o.para_sumar) }),
  }
}

function mapearLineaEjemplo(v: unknown): LineaEjemplo {
  const o = obj(v)
  return {
    descripcion: texto(o.descripcion),
    cantidadMilesimas: entero(o.cantidad_milesimas),
    pesable: booleano(o.pesable),
    importeCentavos: entero(o.importe_centavos),
    descuentoCentavos: entero(o.descuento_centavos),
    motivo: o.motivo === null || o.motivo === undefined || o.motivo === '' ? null : texto(o.motivo),
    ganaCentavos: entero(o.gana_centavos),
  }
}

export function mapearEjemplo(v: unknown): EjemploMonto | null {
  if (v === null || v === undefined) return null
  const o = obj(v)
  return {
    lineas: lista(o.lineas ?? []).map(mapearLineaEjemplo),
    totalCentavos: entero(o.total_centavos),
    baseCentavos: entero(o.base_centavos),
    descuentoCentavos: entero(o.descuento_centavos),
    pagaCentavos: entero(o.paga_centavos),
    ganaCentavos: entero(o.gana_centavos),
    ganaPb: enteroONulo(o.gana_pb),
    sinDescuentoGanaCentavos: entero(o.sin_descuento_gana_centavos),
    conComisionGanaCentavos: enteroONulo(o.con_comision_gana_centavos),
  }
}

export function mapearOferta(v: unknown): Oferta {
  const o = obj(v)
  const tipo = texto(o.tipo)
  const estado = texto(o.estado)
  if (tipo !== 'PRECIO' && tipo !== 'CANTIDAD' && tipo !== 'ESCALERA' && tipo !== 'COMBO' && tipo !== 'CRUZADA' && tipo !== 'CATEGORIA' && tipo !== 'MONTO') throw invalido()
  if (estado !== 'BORRADOR' && estado !== 'ACTIVA' && estado !== 'FINALIZADA') throw invalido()
  return {
    id: entero(o.id),
    titulo: texto(o.titulo),
    tipo,
    estado,
    origen: texto(o.origen),
    ...(typeof o.armada_por === 'string' && o.armada_por !== '' ? { armadaPor: o.armada_por } : {}),
    asistentePasoId: enteroONulo(o.asistente_paso_id ?? null),
    precioCentavos: enteroONulo(o.precio_centavos),
    cantidadMinima: enteroONulo(o.cantidad_minima),
    escalones: lista(o.escalones ?? []).map(mapearEscalon),
    descuentoCentavos: enteroONulo(o.descuento_centavos),
    descuentoPb: enteroONulo(o.descuento_pb),
    margenMinimoPb: entero(o.margen_minimo_pb),
    vigenciaDesde: texto(o.vigencia_desde),
    vigenciaHasta: texto(o.vigencia_hasta),
    vigente: booleano(o.vigente),
    apagada: o.apagada === undefined || o.apagada === null ? null : mapearApagada(o.apagada),
    items: lista(o.items ?? []).map(mapearItem),
    categoria: o.categoria === undefined || o.categoria === null ? null : mapearCategoriaOferta(o.categoria),
    montoMinimoCentavos: enteroONulo(o.monto_minimo_centavos ?? null),
    ...(o.ejemplo === undefined ? {} : { ejemplo: mapearEjemplo(o.ejemplo) }),
    participantes: o.participantes === undefined || o.participantes === null ? null : mapearParticipantes(o.participantes),
    ...(o.participan === undefined || o.participan === null ? {} : { participan: entero(o.participan) }),
    ...(o.salidos === undefined || o.salidos === null ? {} : { salidos: entero(o.salidos) }),
    ...(o.grupo === undefined || o.grupo === null ? {} : { grupo: mapearGrupo(o.grupo) }),
    evaluacion: mapearEvaluacion(o.evaluacion),
    createdAt: texto(o.created_at),
    updatedAt: texto(o.updated_at),
    ...(Array.isArray(o.dias_semana) && o.dias_semana.length > 0 ? { diasSemana: o.dias_semana.map(entero) } : {}),
    ...(o.vendido_milesimas === undefined ? {} : { vendidoMilesimas: entero(o.vendido_milesimas) }),
    ...(Array.isArray(o.se_pisa_con) && o.se_pisa_con.length > 0 ? { sePisaCon: o.se_pisa_con.map(mapearSePisa) } : {}),
    ...(o.ritmo === undefined || o.ritmo === null ? {} : { ritmo: mapearRitmo(o.ritmo)! }),
    ...(o.cartel_colgado === undefined ? {} : { cartelColgado: booleano(o.cartel_colgado) }),
  }
}

export function crearClienteOfertasApi(api: Api): ClienteOfertasApi {
  async function simularCompleto(cuerpo: CuerpoOferta): Promise<Simulacion> {
    const r = obj(await api.pedir<unknown>('POST', '/api/ofertas/simular', cuerpo))
    return {
      evaluacion: mapearEvaluacion(r.evaluacion),
      ritmo: mapearRitmo(r.ritmo),
      sePisaCon: lista(r.se_pisa_con ?? []).map(mapearSePisa),
      ...(r.participantes === undefined || r.participantes === null ? {} : { participantes: mapearParticipantes(r.participantes) }),
      ...(r.ejemplo === undefined ? {} : { ejemplo: mapearEjemplo(r.ejemplo) }),
    }
  }
  return {
    simularCompleto,
    async salidas() {
      const r = obj(await api.pedir<unknown>('GET', '/api/ofertas/salidas'))
      return lista(r.salidas ?? []).map((v) => {
        const o = obj(v)
        return { ofertaId: entero(o.oferta_id), titulo: texto(o.titulo), porCosto: booleano(o.por_costo), productos: lista(o.productos ?? []).map(texto) }
      })
    },
    async salidasVistas(ofertaId, hastaId) {
      await api.pedir<unknown>('POST', `/api/ofertas/${ofertaId}/salidas/vistas`, { hasta_id: hastaId })
    },
    async aceptarParticipante(ofertaId, productoId) {
      return mapearParticipantes(obj(await api.pedir<unknown>('POST', `/api/ofertas/${ofertaId}/participantes/${productoId}/aceptar`, {})).participantes)
    },
    async listarConGanancia() {
      const r = obj(await api.pedir<unknown>('GET', '/api/ofertas'))
      return {
        ofertas: lista(r.ofertas ?? []).map(mapearOferta),
        gananciaMesCentavos: enteroONulo(r.ganancia_mes_centavos),
        gananciaMesEstimada: r.ganancia_mes_tipo === 'estimada',
      }
    },
    async listar(estado) {
      const q = estado === undefined ? '' : `?estado=${encodeURIComponent(estado)}`
      const r = obj(await api.pedir<unknown>('GET', `/api/ofertas${q}`))
      return lista(r.ofertas ?? []).map(mapearOferta)
    },
    async obtener(id) {
      return mapearOferta(await api.pedir<unknown>('GET', `/api/ofertas/${id}`))
    },
    async crear(cuerpo, claveSolicitud) {
      return mapearOferta(obj(await api.pedir<unknown>('POST', '/api/ofertas', { ...cuerpo, clave_solicitud: claveSolicitud })).oferta)
    },
    async modificar(id, cuerpo) {
      return mapearOferta(obj(await api.pedir<unknown>('PUT', `/api/ofertas/${id}`, cuerpo)).oferta)
    },
    async activar(id, forzar) {
      const cuerpo = forzar === undefined ? {} : { forzar_bajo_piso: true, pin: forzar.pin }
      return mapearOferta(obj(await api.pedir<unknown>('POST', `/api/ofertas/${id}/activar`, cuerpo)).oferta)
    },
    async finalizar(id) {
      return mapearOferta(obj(await api.pedir<unknown>('POST', `/api/ofertas/${id}/finalizar`, {})).oferta)
    },
    async simular(cuerpo) {
      return (await simularCompleto(cuerpo)).evaluacion
    },
    async alertas() {
      const r = obj(await api.pedir<unknown>('GET', '/api/ofertas/alertas'))
      return lista(r.alertas ?? []).map((a) => {
        const o = obj(a)
        return { ofertaId: entero(o.oferta_id), titulo: texto(o.titulo), apagada: o.apagada === undefined ? false : booleano(o.apagada), evaluacion: mapearEvaluacion(o.evaluacion) }
      })
    },
    async ventasAsociadas(id) {
      return entero(obj(await api.pedir<unknown>('GET', `/api/ofertas/${id}/resultado`)).ventas_asociadas)
    },
  }
}
