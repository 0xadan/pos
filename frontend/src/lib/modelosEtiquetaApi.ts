// Cliente de los modelos de etiqueta del Dueño (RF-15, T-PC6-21; contrato en docs/tareas/T-PC6-21/02-plan.md).
// Los tipos son exactos al JSON del backend (snake_case). Los textos de error son los del backend (uno por
// código). La pantalla no calcula plata: los textos y el precio vienen de `datos`. Sin reintentos.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export type MarcaEtiqueta = 'nombre' | 'precio' | 'precio_kilo' | 'precio_100g' | 'antes' | 'fecha'

export interface ModeloEtiqueta {
  id: number
  nombre: string
  clasica: boolean
  /** null en la clásica (no tiene alto fijo). */
  alto_px: number | null
  para_pesables: boolean
  predeterminado: boolean
  marcas: MarcaEtiqueta[]
  tiene_codigo_barras: boolean
  /** Clave del modelo que trae el sistema (eliminado se puede volver a poner); ausente en la clásica y en los subidos. */
  fabrica?: string
}

/** «Fiambre» sirve solo para pesables. */
export function soloPesables(m: Pick<ModeloEtiqueta, 'fabrica'>): boolean {
  return m.fabrica === 'fiambre'
}

/** El modelo sirve para un producto por kilo o para uno común. */
export function sirvePara(m: Pick<ModeloEtiqueta, 'fabrica' | 'clasica' | 'para_pesables'>, pesable: boolean): boolean {
  return pesable ? m.clasica || m.para_pesables : !soloPesables(m)
}

/** El modelo con su SVG (null en la clásica). */
export interface ModeloConSvg extends ModeloEtiqueta {
  svg: string | null
}

export interface AnalisisModelo {
  alto_px: number
  para_pesables: boolean
  marcas: MarcaEtiqueta[]
  tiene_codigo_barras: boolean
  avisos: string[]
}

export interface TextosEtiqueta {
  nombre: string
  precio: string
  precio_kilo: string
  precio_100g: string
  antes: string
  fecha: string
  /** «$1.755,56 por litro» (solo la clásica); ausente sin contenido neto. */
  por_medida?: string
}

export interface DatosEtiqueta {
  /** Solo en `GET /api/etiquetas/datos` (la de un producto suelto no la lleva). */
  etiqueta_id?: number
  producto_id: number
  pesable: boolean
  codigo_barras: string | null
  textos: TextosEtiqueta
  precio_centavos: number
  version: string
}

export interface EtiquetaConImagen {
  id: number
  version: string
  /** PNG en base64 estándar. */
  png: string
}

export interface ResultadoImpresionModelo {
  impresas: number[]
  fallida_id: number | null
  mensaje: string
}

export interface ResultadoPrueba {
  impresa: boolean
  repetida?: boolean
  mensaje?: string
}

export interface PruebaModelo {
  producto_id: number
  version: string
  png: string
}

export interface ClienteModelosEtiqueta {
  listar(): Promise<ModeloEtiqueta[]>
  /** Los del sistema que se eliminaron: se pueden volver a poner (ADR 0082). */
  eliminados(): Promise<ModeloEtiqueta[]>
  restaurar(id: number): Promise<ModeloEtiqueta>
  ver(id: number): Promise<ModeloConSvg>
  validar(svg: string): Promise<AnalisisModelo>
  subir(nombre: string, svg: string): Promise<{ modelo: ModeloEtiqueta; avisos: string[] }>
  predeterminado(id: number): Promise<ModeloEtiqueta>
  baja(id: number): Promise<ModeloEtiqueta>
  datos(ids: number[]): Promise<DatosEtiqueta[]>
  datosProducto(productoId: number): Promise<DatosEtiqueta>
  imprimirModelo(modeloId: number, etiquetas: EtiquetaConImagen[]): Promise<ResultadoImpresionModelo>
  probar(modeloId: number, prueba: PruebaModelo): Promise<ResultadoPrueba>
  probarSinGuardar(svg: string, prueba: PruebaModelo): Promise<ResultadoPrueba>
}

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}

function objeto(v: unknown): Record<string, unknown> {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) throw invalido()
  return v as Record<string, unknown>
}

function exigirId(n: number): void {
  if (!Number.isSafeInteger(n) || n <= 0) throw new ErrorApi('datos_invalidos', 'Ese número no es válido.', 0)
}

function modelo(v: unknown): ModeloEtiqueta {
  const o = objeto(v)
  if (
    typeof o.id !== 'number' ||
    typeof o.nombre !== 'string' ||
    typeof o.clasica !== 'boolean' ||
    typeof o.para_pesables !== 'boolean' ||
    typeof o.predeterminado !== 'boolean' ||
    !Array.isArray(o.marcas)
  )
    throw invalido()
  return {
    id: o.id,
    nombre: o.nombre,
    clasica: o.clasica,
    alto_px: typeof o.alto_px === 'number' ? o.alto_px : null,
    para_pesables: o.para_pesables,
    predeterminado: o.predeterminado,
    marcas: o.marcas as MarcaEtiqueta[],
    tiene_codigo_barras: o.tiene_codigo_barras === true,
    ...(typeof o.fabrica === 'string' && o.fabrica !== '' ? { fabrica: o.fabrica } : {}),
  }
}

function dato(v: unknown): DatosEtiqueta {
  const o = objeto(v)
  const t = objeto(o.textos)
  if (typeof o.producto_id !== 'number' || typeof o.version !== 'string' || typeof o.precio_centavos !== 'number') throw invalido()
  const textos = {} as TextosEtiqueta
  for (const k of ['nombre', 'precio', 'precio_kilo', 'precio_100g', 'antes', 'fecha'] as const) {
    const x = t[k]
    if (x !== undefined && typeof x !== 'string') throw invalido()
    textos[k] = x ?? ''
  }
  if (typeof t.por_medida === 'string' && t.por_medida !== '') textos.por_medida = t.por_medida
  return {
    ...(typeof o.etiqueta_id === 'number' ? { etiqueta_id: o.etiqueta_id } : {}),
    producto_id: o.producto_id,
    pesable: o.pesable === true,
    codigo_barras: typeof o.codigo_barras === 'string' && o.codigo_barras !== '' ? o.codigo_barras : null,
    textos,
    precio_centavos: o.precio_centavos,
    version: o.version,
  }
}

export function crearClienteModelosEtiqueta(api: Api): ClienteModelosEtiqueta {
  return {
    async listar() {
      const o = objeto(await api.pedir<unknown>('GET', '/api/etiquetas/modelos'))
      if (!Array.isArray(o.modelos)) throw invalido()
      return o.modelos.map(modelo)
    },
    async eliminados() {
      const o = objeto(await api.pedir<unknown>('GET', '/api/etiquetas/modelos'))
      return Array.isArray(o.eliminados) ? o.eliminados.map(modelo) : []
    },
    async restaurar(id) {
      exigirId(id)
      return modelo(await api.pedir<unknown>('POST', `/api/etiquetas/modelos/${id}/restaurar`))
    },
    async ver(id) {
      exigirId(id)
      const r = await api.pedir<unknown>('GET', `/api/etiquetas/modelos/${id}`)
      return { ...modelo(r), svg: typeof objeto(r).svg === 'string' ? (objeto(r).svg as string) : null }
    },
    async validar(svg) {
      const o = objeto(await api.pedir<unknown>('POST', '/api/etiquetas/modelos/validar', { svg }))
      if (typeof o.alto_px !== 'number' || !Array.isArray(o.marcas)) throw invalido()
      return {
        alto_px: o.alto_px,
        para_pesables: o.para_pesables === true,
        marcas: o.marcas as MarcaEtiqueta[],
        tiene_codigo_barras: o.tiene_codigo_barras === true,
        avisos: Array.isArray(o.avisos) ? (o.avisos as string[]) : [],
      }
    },
    async subir(nombre, svg) {
      const o = objeto(await api.pedir<unknown>('POST', '/api/etiquetas/modelos', { nombre, svg }))
      return { modelo: modelo(o.modelo), avisos: Array.isArray(o.avisos) ? (o.avisos as string[]) : [] }
    },
    async predeterminado(id) {
      exigirId(id)
      return modelo(await api.pedir<unknown>('POST', `/api/etiquetas/modelos/${id}/predeterminado`))
    },
    async baja(id) {
      exigirId(id)
      return modelo(await api.pedir<unknown>('POST', `/api/etiquetas/modelos/${id}/baja`))
    },
    async datos(ids) {
      if (ids.length < 1 || ids.length > 20) throw new ErrorApi('datos_invalidos', 'Elegí de 1 a 20 etiquetas.', 0)
      ids.forEach(exigirId)
      const o = objeto(await api.pedir<unknown>('GET', `/api/etiquetas/datos?ids=${ids.join(',')}`))
      if (!Array.isArray(o.etiquetas)) throw invalido()
      return o.etiquetas.map(dato)
    },
    async datosProducto(productoId) {
      exigirId(productoId)
      return dato(await api.pedir<unknown>('GET', `/api/productos/${productoId}/etiqueta`))
    },
    async imprimirModelo(modeloId, etiquetas) {
      exigirId(modeloId)
      if (etiquetas.length < 1 || etiquetas.length > 20) throw new ErrorApi('datos_invalidos', 'Elegí de 1 a 20 etiquetas.', 0)
      const o = objeto(await api.pedir<unknown>('POST', '/api/etiquetas/imprimir-modelo', { modelo_id: modeloId, etiquetas }))
      if (!Array.isArray(o.impresas)) throw invalido()
      return {
        impresas: o.impresas as number[],
        fallida_id: typeof o.fallida_id === 'number' ? o.fallida_id : null,
        mensaje: typeof o.mensaje === 'string' ? o.mensaje : '',
      }
    },
    async probar(modeloId, prueba) {
      exigirId(modeloId)
      return resultadoPrueba(await api.pedir<unknown>('POST', `/api/etiquetas/modelos/${modeloId}/prueba`, prueba))
    },
    async probarSinGuardar(svg, prueba) {
      return resultadoPrueba(await api.pedir<unknown>('POST', '/api/etiquetas/modelos/prueba', { svg, ...prueba }))
    },
  }
}

function resultadoPrueba(v: unknown): ResultadoPrueba {
  const o = objeto(v)
  if (typeof o.impresa !== 'boolean') throw invalido()
  return {
    impresa: o.impresa,
    ...(typeof o.repetida === 'boolean' ? { repetida: o.repetida } : {}),
    ...(typeof o.mensaje === 'string' ? { mensaje: o.mensaje } : {}),
  }
}

/** PNG como base64 estándar, sin saltos. */
export function pngABase64(bytes: Uint8Array): string {
  let s = ''
  for (let i = 0; i < bytes.length; i += 0x8000) s += String.fromCharCode(...bytes.subarray(i, i + 0x8000))
  return btoa(s)
}
