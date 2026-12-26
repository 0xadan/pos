// Cliente HTTP de «Leer boleta» (RF-72, RF-41, CU-03). Importes enteros en centavos (RNF-12). La lectura de la IA
// es dato hostil (RN-24): mapeo estricto, y un tipo inválido da un ErrorApi genérico. Leer cuenta para el tope de
// lecturas: no hay reintentos (ni acá ni en api.ts); lo repite la persona. Confirmar se repite con la misma
// clave_solicitud. Plan T-PC5-09, tanda 1.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { mapearAlertas, mapearCompra, type CompraGuardada, type RevisionCosto, mapearRevision } from './comprasApi'

export type ModoLinea = 'UNIDAD' | 'PACK'

export interface ProductoLeido {
  id: number
  nombre: string
  tipo: 'NORMAL' | 'PESABLE' | 'PRECIO_LIBRE'
  categoriaId: number
}

export interface CandidatoLeido {
  id: number
  nombre: string
}

/** Lo que el backend propone cargar en la línea (ya con la aritmética entera del backend). */
export interface PropuestaLinea {
  modo: ModoLinea
  cantidadMilesimas: number
  costoUnitarioCentavos: number
  packs: number
  unidadesPorPack: number
  costoPackCentavos: number
}

export interface LineaLeida {
  indice: number
  descripcion: string
  codigo: string | null
  precioTexto: string | null
  cantidadTexto: string | null
  packTexto: string | null
  unidadPack: number | null
  precioCostoCentavos: number | null
  cantidadMilesimas: number | null
  confianza: number | null
  dudosa: boolean
  tildable: boolean
  motivos: string[]
  producto: ProductoLeido | null
  candidatos: CandidatoLeido[]
  propuesta: PropuestaLinea | null
  revision: RevisionCosto | null
  /** Bonificación de la boleta (no es un producto): se toma como descuento. */
  descuentoCentavos?: number
}

export interface Lectura {
  boletaToken: string
  proveedorId: number
  lineas: LineaLeida[]
  descartadas: number
  yaCargada: { compraId: number } | null
  lecturasRestantesHoy: number
  /** Total impreso en la boleta, si se vio. */
  totalLeidoCentavos?: number
}

export interface LecturaAnotada {
  lecturaId: number
  proveedorId: number
  leidaEn: string
}

export interface EstadoBoletas {
  lecturasHoy: number
  tope: number
  ultima: LecturaAnotada | null
  /** La misma foto leída hace menos de 24 h y sin compra. */
  lecturaPrevia: LecturaAnotada | null
}

/** Una compra a revisar que dejó el asistente (GET /lecturas/{id}, RF-83): la lectura más sus fechas. */
export interface LecturaPendiente extends Lectura {
  lecturaId: number
  leidaEn: string
  venceEn: string
}

export type BoletaConfirmada = CompraGuardada & { avisoFoto: string | null }

export interface ClienteBoleta {
  /** Un solo pedido: nunca se repite solo. La foto va cruda, con su Content-Type. */
  leer(proveedorId: number, foto: Blob): Promise<Lectura>
  confirmar(pedido: Record<string, unknown>): Promise<BoletaConfirmada>
  /** Reabre la lectura de un borrador del asistente. 404, 410 `boleta_vencida` o 409 `boleta_ya_cargada` (con `compraId`). */
  lectura(id: number): Promise<LecturaPendiente>
  /** Cuántas lecturas van hoy, la última y, con el `sha256` de la foto, si ya se había leído. */
  estado?(sha256?: string): Promise<EstadoBoletas>
}

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function obj(v: unknown): Record<string, unknown> {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) throw invalido()
  return v as Record<string, unknown>
}

function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) throw invalido()
  return v
}

function enteroONulo(v: unknown): number | null {
  return v === null ? null : entero(v)
}

function texto(v: unknown): string {
  if (typeof v !== 'string') throw invalido()
  return v
}

function textoONulo(v: unknown): string | null {
  return v === null ? null : texto(v)
}

function logico(v: unknown): boolean {
  if (typeof v !== 'boolean') throw invalido()
  return v
}

function lista(v: unknown): unknown[] {
  if (!Array.isArray(v)) throw invalido()
  return v
}

function mapearProducto(v: unknown): ProductoLeido {
  const o = obj(v)
  const tipo = texto(o.tipo)
  if (tipo !== 'NORMAL' && tipo !== 'PESABLE' && tipo !== 'PRECIO_LIBRE') throw invalido()
  return { id: entero(o.id), nombre: texto(o.nombre), tipo, categoriaId: entero(o.categoria_id) }
}

function mapearCandidato(v: unknown): CandidatoLeido {
  const o = obj(v)
  return { id: entero(o.id), nombre: texto(o.nombre) }
}

function mapearPropuesta(v: unknown): PropuestaLinea {
  const o = obj(v)
  const modo = texto(o.modo)
  if (modo !== 'UNIDAD' && modo !== 'PACK') throw invalido()
  return {
    modo,
    cantidadMilesimas: entero(o.cantidad_milesimas),
    costoUnitarioCentavos: entero(o.costo_unitario_centavos),
    packs: entero(o.packs),
    unidadesPorPack: entero(o.unidades_por_pack),
    costoPackCentavos: entero(o.costo_pack_centavos),
  }
}

function mapearLinea(v: unknown): LineaLeida {
  const o = obj(v)
  return {
    indice: entero(o.indice),
    descripcion: texto(o.descripcion),
    codigo: textoONulo(o.codigo),
    precioTexto: textoONulo(o.precio_texto),
    cantidadTexto: textoONulo(o.cantidad_texto),
    packTexto: textoONulo(o.pack_texto),
    unidadPack: enteroONulo(o.unidad_pack),
    precioCostoCentavos: enteroONulo(o.precio_costo_centavos),
    cantidadMilesimas: enteroONulo(o.cantidad_milesimas),
    confianza: enteroONulo(o.confianza),
    dudosa: logico(o.dudosa),
    tildable: logico(o.tildable),
    motivos: lista(o.motivos).map(texto),
    producto: o.producto === null ? null : mapearProducto(o.producto),
    candidatos: lista(o.candidatos).map(mapearCandidato),
    propuesta: o.propuesta === null ? null : mapearPropuesta(o.propuesta),
    revision: o.revision === null ? null : mapearRevision(o.revision),
    ...(typeof o.descuento_centavos === 'number' && o.descuento_centavos > 0 ? { descuentoCentavos: entero(o.descuento_centavos) } : {}),
  }
}

export function mapearLectura(v: unknown): Lectura {
  const o = obj(v)
  const ya = o.ya_cargada === null ? null : { compraId: entero(obj(o.ya_cargada).compra_id) }
  return {
    boletaToken: texto(o.boleta_token),
    proveedorId: entero(o.proveedor_id),
    lineas: lista(o.lineas).map(mapearLinea),
    descartadas: entero(o.descartadas),
    yaCargada: ya,
    lecturasRestantesHoy: entero(o.lecturas_restantes_hoy),
    ...(typeof o.total_leido_centavos === 'number' ? { totalLeidoCentavos: entero(o.total_leido_centavos) } : {}),
  }
}

function mapearAnotada(v: unknown): LecturaAnotada | null {
  if (v === null || v === undefined) return null
  const o = obj(v)
  return { lecturaId: entero(o.lectura_id), proveedorId: entero(o.proveedor_id), leidaEn: texto(o.leida_en) }
}

function mapearPendiente(v: unknown): LecturaPendiente {
  const o = obj(v)
  return { ...mapearLectura(v), lecturaId: entero(o.lectura_id), leidaEn: texto(o.leida_en), venceEn: texto(o.vence_en) }
}

export function crearClienteBoleta(api: Api): ClienteBoleta {
  return {
    async leer(proveedorId, foto) {
      return mapearLectura(await api.pedir<unknown>('POST', `/api/compras/boleta/leer?proveedor_id=${proveedorId}`, foto))
    },
    async estado(sha256) {
      const o = obj(await api.pedir<unknown>('GET', sha256 ? `/api/compras/boleta/estado?sha256=${sha256}` : '/api/compras/boleta/estado'))
      return { lecturasHoy: entero(o.lecturas_hoy), tope: entero(o.tope), ultima: mapearAnotada(o.ultima), lecturaPrevia: mapearAnotada(o.lectura_previa) }
    },
    async lectura(id) {
      if (!Number.isSafeInteger(id) || id < 1) throw invalido()
      return mapearPendiente(await api.pedir<unknown>('GET', `/api/compras/boleta/lecturas/${id}`))
    },
    async confirmar(pedido) {
      const r = await api.pedir<unknown>('POST', '/api/compras/boleta/confirmar', pedido)
      return { ...mapearCompra(r), alertasCosto: mapearAlertas(obj(r).alertas_costo), avisoFoto: textoONulo(obj(r).aviso_foto) }
    },
  }
}
