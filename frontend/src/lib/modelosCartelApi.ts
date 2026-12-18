// Cliente de los modelos de cartel del Dueño (RF-16, T-DIS-14, ADR 0078). Igual que los de etiqueta
// (modelosEtiquetaApi.ts): tipos exactos al JSON (snake_case), errores del backend tal cual y sin reintentos.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { pngABase64, type ResultadoPrueba } from './modelosEtiquetaApi'

export interface ModeloCartel {
  id: number
  nombre: string
  alto_px: number
  activo: boolean
  marcas: string[]
  tiene_codigo_barras: boolean
}

export interface ModeloCartelConSvg extends ModeloCartel {
  svg: string
}

export interface AnalisisModeloCartel {
  alto_px: number
  marcas: string[]
  tiene_codigo_barras: boolean
  avisos: string[]
}

export interface ClienteModelosCartel {
  listar(): Promise<ModeloCartel[]>
  ver(id: number): Promise<ModeloCartelConSvg>
  validar(svg: string): Promise<AnalisisModeloCartel>
  subir(nombre: string, svg: string): Promise<{ modelo: ModeloCartel; avisos: string[] }>
  baja(id: number): Promise<ModeloCartel>
  probar(id: number, png: Uint8Array): Promise<ResultadoPrueba>
  probarSinGuardar(svg: string, png: Uint8Array): Promise<ResultadoPrueba>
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

function textos(v: unknown): string[] {
  return Array.isArray(v) ? v.filter((x): x is string => typeof x === 'string') : []
}

function modelo(v: unknown): ModeloCartel {
  const o = objeto(v)
  if (typeof o.id !== 'number' || typeof o.nombre !== 'string' || typeof o.alto_px !== 'number' || !Array.isArray(o.marcas)) throw invalido()
  return { id: o.id, nombre: o.nombre, alto_px: o.alto_px, activo: o.activo !== false, marcas: textos(o.marcas), tiene_codigo_barras: o.tiene_codigo_barras === true }
}

function prueba(v: unknown): ResultadoPrueba {
  const o = objeto(v)
  if (typeof o.impresa !== 'boolean') throw invalido()
  return {
    impresa: o.impresa,
    ...(typeof o.repetida === 'boolean' ? { repetida: o.repetida } : {}),
    ...(typeof o.mensaje === 'string' ? { mensaje: o.mensaje } : {}),
  }
}

export function crearClienteModelosCartel(api: Api): ClienteModelosCartel {
  return {
    async listar() {
      const o = objeto(await api.pedir<unknown>('GET', '/api/carteles/modelos'))
      if (!Array.isArray(o.modelos)) throw invalido()
      return o.modelos.map(modelo)
    },
    async ver(id) {
      exigirId(id)
      const r = objeto(await api.pedir<unknown>('GET', `/api/carteles/modelos/${id}`))
      if (typeof r.svg !== 'string') throw invalido()
      return { ...modelo(r), svg: r.svg }
    },
    async validar(svg) {
      const o = objeto(await api.pedir<unknown>('POST', '/api/carteles/modelos/validar', { svg }))
      if (typeof o.alto_px !== 'number' || !Array.isArray(o.marcas)) throw invalido()
      return { alto_px: o.alto_px, marcas: textos(o.marcas), tiene_codigo_barras: o.tiene_codigo_barras === true, avisos: textos(o.avisos) }
    },
    async subir(nombre, svg) {
      const o = objeto(await api.pedir<unknown>('POST', '/api/carteles/modelos', { nombre, svg }))
      return { modelo: modelo(o.modelo), avisos: textos(o.avisos) }
    },
    async baja(id) {
      exigirId(id)
      return modelo(await api.pedir<unknown>('POST', `/api/carteles/modelos/${id}/baja`))
    },
    async probar(id, png) {
      exigirId(id)
      return prueba(await api.pedir<unknown>('POST', `/api/carteles/modelos/${id}/prueba`, { png: pngABase64(png) }))
    },
    async probarSinGuardar(svg, png) {
      return prueba(await api.pedir<unknown>('POST', '/api/carteles/modelos/prueba', { svg, png: pngABase64(png) }))
    },
  }
}
