// Costo con impuestos (RF-92, CP-75; T-PC6-20, tanda 4a). El Dueño carga el precio del proveedor y elige «Ya es el
// precio final» o «Falta sumar impuestos» (IVA 21 %, 10,5 % o sin IVA, más un % de otros impuestos sobre el precio
// sin IVA). El cálculo SIEMPRE lo hace el backend (POST /api/catalogo/costo-con-impuestos, `shared/dinero`): acá no
// se suma ni se redondea ningún impuesto, solo se arma el pedido y se muestra lo que vuelve. Se guarda siempre el
// costo final. Sin DOM ni red propia: se prueba con fetch falso.
import { type Api, mensajeError } from './api'
import { formatearPantalla } from './dinero'
import { centavosDeCampo, parsearMargenPb, pbAEntrada } from './formProducto'
import { validadores } from './respuesta'

const { invalido, entero } = validadores({ estado: 0 })

/** Cómo pasa los precios un proveedor (la misma forma que guarda `PUT /api/proveedores/{id}/impuestos`). */
export interface PreferenciaImpuestos {
  costoSinImpuestos: boolean
  ivaPb: number
  otrosImpuestosPb: number
}

export const IVA_PB_DEFECTO = 2100

/** IVA admitido por el backend: 21 %, 10,5 % y sin IVA (en ese orden, como las píldoras del diseño). */
export const OPCIONES_IVA: ReadonlyArray<{ pb: 0 | 1050 | 2100; etiqueta: string }> = [
  { pb: 2100, etiqueta: '21 %' },
  { pb: 1050, etiqueta: '10,5 %' },
  { pb: 0, etiqueta: 'Sin IVA' },
]

/** «Ya es el precio final» / «Falta sumar impuestos». */
export type ModoCosto = 'FINAL' | 'SUMAR'

export interface EstadoCosto {
  modo: ModoCosto
  ivaPb: number
  /** % de otros impuestos tal como se tipea: «3», «10,5». */
  otros: string
  /** Precio del proveedor tipeado; vacío al inicio. Nunca se precarga con un costo ya guardado (hueco 11). */
  neto: string
}

/**
 * Estado con el que abre el selector (huecos 1, 2 y 11): sin proveedor, «Ya es el precio final»; con la preferencia
 * del proveedor, lo que él pasa; un producto existente (su costo ya es el final) siempre arranca en precio final.
 * El precio del proveedor arranca vacío siempre.
 */
export function estadoInicial(o: { preferencia: PreferenciaImpuestos | null; productoExistente: boolean }): EstadoCosto {
  const p = o.preferencia
  if (p === null) return { modo: 'FINAL', ivaPb: IVA_PB_DEFECTO, otros: '0', neto: '' }
  return {
    modo: p.costoSinImpuestos && !o.productoExistente ? 'SUMAR' : 'FINAL',
    ivaPb: p.ivaPb,
    otros: pbAEntrada(p.otrosImpuestosPb),
    neto: '',
  }
}

export interface LineaCosto {
  netoCentavos: number
  ivaPb: number
  otrosImpuestosPb: number
}

/** «Otros impuestos» tipeado → pb enteros; vacío = 0; null si no se entiende. */
export function otrosPbDeTexto(texto: string): number | null {
  const t = texto.trim()
  return t === '' ? 0 : parsearMargenPb(t)
}

export interface ResultadoCosto {
  netoCentavos: number
  ivaCentavos: number
  otrosImpuestosCentavos: number
  finalCentavos: number
}

export interface ClienteCostoImpuestos {
  calcular(lineas: LineaCosto[]): Promise<ResultadoCosto[]>
}

function mapearResultado(v: unknown): ResultadoCosto {
  if (typeof v !== 'object' || v === null) throw invalido()
  const o = v as Record<string, unknown>
  return {
    netoCentavos: entero(o.neto_centavos),
    ivaCentavos: entero(o.iva_centavos),
    otrosImpuestosCentavos: entero(o.otros_impuestos_centavos),
    finalCentavos: entero(o.final_centavos),
  }
}

export function crearClienteCostoImpuestos(api: Api): ClienteCostoImpuestos {
  return {
    async calcular(lineas) {
      const r = await api.pedir<unknown>('POST', '/api/catalogo/costo-con-impuestos', {
        lineas: lineas.map((l) => ({ neto_centavos: l.netoCentavos, iva_pb: l.ivaPb, otros_impuestos_pb: l.otrosImpuestosPb })),
      })
      const filas = typeof r === 'object' && r !== null ? (r as Record<string, unknown>).lineas : undefined
      if (!Array.isArray(filas) || filas.length !== lineas.length) throw invalido()
      return filas.map(mapearResultado)
    },
  }
}

export type EstadoCalculo =
  | { fase: 'inactivo' }
  | { fase: 'calculando' }
  | { fase: 'listo'; resultado: ResultadoCosto }
  | { fase: 'error'; mensaje: string }

export interface Calculo {
  readonly estado: EstadoCalculo
  pedir(linea: LineaCosto): Promise<void>
  limpiar(): void
}

/**
 * Un cálculo a la vez que vale: cada `pedir` lleva un número y la respuesta (o el error) de un número viejo se
 * descarta, así una respuesta tardía nunca pisa lo último que se pidió. `alCambiar` avisa cada cambio de estado
 * (la pantalla lo copia a su estado reactivo).
 */
export function crearCalculo(cliente: ClienteCostoImpuestos, alCambiar?: (e: EstadoCalculo) => void): Calculo {
  let numero = 0
  let estado: EstadoCalculo = { fase: 'inactivo' }
  const poner = (e: EstadoCalculo): void => {
    estado = e
    alCambiar?.(e)
  }
  return {
    get estado() {
      return estado
    },
    async pedir(linea) {
      const mio = ++numero
      poner({ fase: 'calculando' })
      try {
        const r = await cliente.calcular([linea])
        if (mio !== numero) return
        poner({ fase: 'listo', resultado: r[0] })
      } catch (e) {
        if (mio !== numero) return
        const mensaje = mensajeError(e)
        poner({ fase: 'error', mensaje })
      }
    },
    limpiar() {
      numero++
      poner({ fase: 'inactivo' })
    },
  }
}

/** Costo final en centavos: el campo tal cual («precio final») o el que calculó la API; null si no hay. */
export function costoFinalCentavos(e: EstadoCosto, costoCampo: string, c: EstadoCalculo): number | null {
  if (e.modo === 'FINAL') return centavosDeCampo(costoCampo)
  return c.fase === 'listo' ? c.resultado.finalCentavos : null
}

/** Mensaje de la API de una línea («Línea 1: los otros impuestos…») → el de una sola línea, con mayúscula. */
export function mensajeSinLinea(mensaje: string): string {
  const m = mensaje.replace(/^Línea \d+:\s*/, '')
  return m === '' ? m : m.charAt(0).toUpperCase() + m.slice(1)
}

/** «21 %», «10,5 %», «Sin IVA» para un IVA en pb. */
export function etiquetaIva(ivaPb: number): string {
  return OPCIONES_IVA.find((o) => o.pb === ivaPb)?.etiqueta ?? `${pbAEntrada(ivaPb)} %`
}

/** «3 %», «10,5 %» para otros impuestos en pb. */
export function etiquetaOtros(pb: number): string {
  return `${pbAEntrada(pb)} %`
}

/**
 * Renglón de la ficha después de «Usar» (hasta guardar): «Costo final: $1.200 + IVA 21 % ($252) + otros impuestos
 * 3 % ($36).» Solo arma el texto con lo que devolvió la API.
 */
export function partesDesglose(l: LineaCosto, r: ResultadoCosto): string[] {
  const partes = [formatearPantalla(r.netoCentavos)]
  if (l.ivaPb > 0) partes.push(`IVA ${etiquetaIva(l.ivaPb)} (${formatearPantalla(r.ivaCentavos)})`)
  if (l.otrosImpuestosPb > 0) partes.push(`otros impuestos ${etiquetaOtros(l.otrosImpuestosPb)} (${formatearPantalla(r.otrosImpuestosCentavos)})`)
  return partes
}
