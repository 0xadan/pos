// Modelos de cartel que trae el sistema (RF-16, ADR 0082): eliminarlos, volver a ponerlos, elegir el que se usa siempre e
// imprimir uno de prueba. Los dibuja la pantalla (moldes); el backend dice cuáles están y cuáles se pueden sacar.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import type { ModelosCartel, Partes, TipoOfertaCartel } from './cartelesApi'
import { MEDIOS, type Medio } from './cartelesModelos'
import { pngABase64, type ResultadoPrueba } from './modelosEtiquetaApi'

export interface ModeloFijo {
  clave: string
  activo: boolean
  se_puede_eliminar: boolean
}

export interface EstadoModelosFijos {
  modelos: ModeloFijo[]
  /** Clave de uno fijo, `subido:<id>` o null (se usa el último). */
  predeterminado: string | null
}

export interface ClienteModelosFijos {
  listar(): Promise<EstadoModelosFijos>
  baja(clave: string): Promise<EstadoModelosFijos>
  restaurar(clave: string): Promise<EstadoModelosFijos>
  predeterminado(clave: string | null): Promise<EstadoModelosFijos>
  probar(png: Uint8Array): Promise<ResultadoPrueba>
}

function leer(v: unknown): EstadoModelosFijos {
  const o = (v ?? {}) as Partial<EstadoModelosFijos>
  if (!Array.isArray(o.modelos)) throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
  return { modelos: o.modelos, predeterminado: typeof o.predeterminado === 'string' ? o.predeterminado : null }
}

export function crearClienteModelosFijos(api: Api): ClienteModelosFijos {
  const ruta = '/api/carteles/modelos-fijos'
  return {
    listar: async () => leer(await api.pedir<unknown>('GET', ruta)),
    baja: async (c) => leer(await api.pedir<unknown>('POST', `${ruta}/${encodeURIComponent(c)}/baja`)),
    restaurar: async (c) => leer(await api.pedir<unknown>('POST', `${ruta}/${encodeURIComponent(c)}/restaurar`)),
    predeterminado: async (clave) => leer(await api.pedir<unknown>('POST', '/api/carteles/modelo-predeterminado', { clave })),
    probar: (png) => api.pedir<ResultadoPrueba>('POST', `${ruta}/prueba`, { png: pngABase64(png) }),
  }
}

// --- Muestra: con qué datos se ve cada modelo cuando no hay una oferta a mano. Textos fijos: no se calcula plata. ---

const EN: Record<string, Medio[]> = {
  precio_gigante: ['gondola', 'mostrador'],
  semana: ['gondola', 'mostrador'],
  estrella: ['gondola', 'mostrador'],
  antes_ahora: ['gondola', 'mostrador'],
  cinta: ['gondola', 'mostrador'],
  estante: ['estante'],
  verduleria: ['estante'],
  dos_por_uno: ['estante', 'vidriera'],
  combo: ['estante'],
}

/** Lugares donde aparece el modelo, en el orden de «Dónde va». Los demás son de la Vidriera. */
export function lugaresDe(clave: string): Medio[] {
  return EN[clave] ?? ['vidriera']
}

/** «Góndola y Mostrador». */
export function textoLugares(clave: string): string {
  return lugaresDe(clave)
    .map((m) => MEDIOS.find((x) => x.id === m)?.nombre ?? m)
    .join(' y ')
}

const TIPO: Record<string, TipoOfertaCartel> = { dos_por_uno: 'CANTIDAD', segunda_al_50: 'CANTIDAD', combo: 'COMBO', fiambreria: 'COMBO', condicion: 'CRUZADA' }

/** Las partes de una oferta inventada que le sirve al modelo. */
export function partesDeMuestra(clave: string): Partes {
  const tipo = TIPO[clave] ?? 'PRECIO'
  const modelos: ModelosCartel = { vertical: [], horizontal: [], tira: [], a4: [] }
  const prod = (id: number, nombre: string, precio: number, codigo: string | null, pesable = false, presentacion: string | null = null): Partes['productos'][number] => ({
    producto_id: id, nombre, cantidad_milesimas: 1000, pesable, presentacion, codigo_barras: codigo, precio_normal_centavos: precio, importe_centavos: precio,
  })
  const base: Partes = {
    oferta_id: 0, version: '', tipo, estado: 'ACTIVA', vigente_ahora: true, titulo: 'Oferta de muestra', banda: 'OFERTA', comercio: 'Tu almacén',
    productos: [prod(1, 'Fideos Matarazzo 500 g', 130000, '7790580000332')],
    precio_centavos: 109000, antes_centavos: 130000, ahorro_centavos: 21000, porcentaje: 16, cada_una_centavos: null, condicion: null,
    descuento_centavos: null, descuento_pb: null, precio_unidad: null,
    vigencia: { desde: '2026-12-21T03:00:00Z', hasta: '2026-12-28T03:00:00Z', dias: 7, dias_semana: [], solo_hoy: clave === 'solo_hoy', texto: 'Del 21/12 al 27/12' },
    modelos,
  }
  switch (clave) {
    case 'verduleria':
    case 'pesable':
      return { ...base, productos: [prod(1, clave === 'pesable' ? 'Jamón cocido' : 'Tomate redondo', 180000, null, true)], precio_centavos: 150000, antes_centavos: 180000, ahorro_centavos: 30000, precio_unidad: { unidad: 'KG', por_unidad_centavos: 150000, por_100_centavos: 15000, llevando: null, destacar: clave === 'pesable' ? '100' : 'KG', antes_por_100_centavos: 18000, ahorro_por_100_centavos: 3000 } }
    case 'dos_por_uno':
      return { ...base, banda: 'LLEVANDO 2', precio_centavos: 130000, antes_centavos: 260000, ahorro_centavos: 130000, porcentaje: 50, cada_una_centavos: 65000 }
    case 'segunda_al_50':
      return { ...base, banda: 'LLEVANDO 2', precio_centavos: 195000, antes_centavos: 260000, ahorro_centavos: 65000, porcentaje: 25, cada_una_centavos: 97500 }
    case 'combo':
    case 'fiambreria':
      return {
        ...base, banda: 'COMBO',
        productos: clave === 'combo' ? [prod(1, 'Fideos Matarazzo 500 g', 130000, null), prod(2, 'Salsa de tomate 340 g', 90000, null)] : [prod(1, 'Jamón cocido', 300000, null, true), prod(2, 'Queso cremoso', 250000, null, true)],
        precio_centavos: clave === 'combo' ? 190000 : 480000, antes_centavos: clave === 'combo' ? 220000 : 550000, ahorro_centavos: clave === 'combo' ? 30000 : 70000, porcentaje: clave === 'combo' ? 13 : 12,
      }
    case 'condicion':
      return { ...base, precio_centavos: null, antes_centavos: null, ahorro_centavos: null, porcentaje: null, condicion: 'Llevando fideos, 20 % en la salsa', descuento_pb: 2000, productos: [prod(1, 'Fideos Matarazzo 500 g', 130000, null), prod(2, 'Salsa de tomate 340 g', 90000, null)] }
    default:
      return base
  }
}
