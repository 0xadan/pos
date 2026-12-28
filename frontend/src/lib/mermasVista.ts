// Mermas y consumo interno (RF-51, CP-15, T-PC5-07): lógica pura de las dos pantallas (listado y «Dar de baja»).
// Los importes vienen del backend en centavos enteros y solo se les da formato con lib/dinero; las cantidades, en
// milésimas (por unidad: unidades × 1000; pesables: gramos). Sin sonido propio: el error de lectura lo suena la caja.
import { ErrorApi } from './api'
import type { FilaBusqueda } from './busqueda'
import { formatearPantalla, formatearKgCorto } from './dinero'
import { fechaHoraCorta } from './clientesVista'
import { periodoCompleto } from './fecha'
import { rangoInvertido } from './rangoFechas'
import type { BajaMerma, ClienteMermas, PedidoBaja, ResumenMermas, TipoMerma } from './mermasApi'
import { hoyBA } from './ofertasVista'
import { pasoBarra } from './barras'
import { milesimasDeTexto } from './reposicionVista'

export const SIN_DATO = '—'
export const MENSAJE_ERROR_MERMAS = 'No se pudo cargar el listado.'
export const MENSAJE_VACIO_MERMAS = 'No se dio de baja mercadería en este período.'
export const MENSAJE_BAJA_REGISTRADA = '✓ Baja registrada'
export const MENSAJE_BAJA_FALLIDA = 'No se pudo dar de baja.'
export const MENSAJE_MOTIVO_VACIO = 'Escribí el motivo.'
/** Cuánto dura «✓ Baja registrada» en el pie del listado. */
export const MS_BAJA_REGISTRADA = 3000
/** Largo máximo del motivo (el backend rechaza más). */
export const MAX_MOTIVO = 120
/** Demora del buscador de «Dar de baja». */
export const MS_BUSQUEDA_BAJA = 250

export function textoTipo(t: TipoMerma): string {
  return t === 'CONSUMO_INTERNO' ? 'Consumo interno' : 'Merma'
}

/** «3» por unidad (la API manda unidades × 1000); «0,350 kg» en pesables. */
export function textoCantidad(cantidadMilesimas: number, pesable: boolean): string {
  // Como en la lámina, sin ceros de más: «3,2 kg», «2 kg».
  if (pesable || cantidadMilesimas % 1000 !== 0) return formatearKgCorto(cantidadMilesimas)
  return `${cantidadMilesimas / 1000} u.`
}

export interface TarjetaMermas {
  id: 'total' | 'consumo'
  rotulo: string
  importe: string
  /** Solo el total: «Costo estimado» (RN-17). */
  estimado: boolean
}

/** Las dos tarjetas; «—» mientras carga, con error o sin período válido (`r` nulo). `mes`: nombre si el período es un mes. */
export function tarjetasMermas(r: ResumenMermas | null, mes: string | null = null): TarjetaMermas[] {
  // Sin importes (Cajero) no hay tarjetas.
  if (r && r.costoTotalCentavos === null) return []
  const imp = (c: number | null | undefined) => (r ? formatearPantalla(c ?? 0) : SIN_DATO)
  const rotulo = mes === null ? 'Perdido en el período, al costo' : `Perdido en ${mes}, al costo`
  return [
    { id: 'total', rotulo, importe: imp(r?.costoTotalCentavos), estimado: r?.costoEstimado === true },
    { id: 'consumo', rotulo: 'De eso, uso del local', importe: imp(r?.costoConsumoCentavos), estimado: false },
  ]
}

export interface FilaBaja {
  clave: number
  fecha: string
  producto: string
  tipo: string
  cantidad: string
  costo: string
  /** «Estimado» bajo el costo cuando `costo_real` es false. */
  estimado: boolean
  motivo: string
  usuario: string
  destacado: boolean
  /** Paso de la barra del costo, de 0 a 20 (parte del costo más alto del listado). */
  paso: number
}

function textoNoVacio(s: string): string {
  return s.trim() === '' ? SIN_DATO : s
}

function mayorCosto(costos: readonly (number | null)[]): number {
  return costos.reduce<number>((m, c) => (c !== null && c > m ? c : m), 0)
}

/** Filas de «Bajas» en el orden de la API (la más nueva primero); la de `destacadoId` va marcada. */
export function filasBajas(r: ResumenMermas, destacadoId: number | null = null): FilaBaja[] {
  const tope = mayorCosto(r.mermas.map((b: BajaMerma) => b.costoCentavos))
  return r.mermas.map((b) => ({
    clave: b.id,
    fecha: fechaHoraCorta(b.fechaHora),
    producto: b.producto,
    tipo: textoTipo(b.tipo),
    cantidad: textoCantidad(b.cantidadMilesimas, b.pesable),
    costo: b.costoCentavos === null ? SIN_DATO : formatearPantalla(b.costoCentavos),
    estimado: !b.costoReal,
    motivo: textoNoVacio(b.motivo),
    usuario: textoNoVacio(b.usuario),
    destacado: destacadoId !== null && b.id === destacadoId,
    paso: pasoBarra(b.costoCentavos ?? 0, tope),
  }))
}

export function sinBajas(r: ResumenMermas): boolean {
  return r.mermas.length === 0
}

// --- Carga del listado ------------------------------------------------------------------------------------------

export type EstadoMermas =
  | { tipo: 'cargando' }
  | { tipo: 'incompleto' }
  | { tipo: 'invertido' }
  | { tipo: 'error' }
  | { tipo: 'listo'; resumen: ResumenMermas; periodo: { desde: string; hasta: string } }

/**
 * Carga con un único error (403, 500, sin conexión…). Descarta respuestas de un pedido viejo; no pide con una
 * fecha a medio escribir ni con el período invertido (la API los rechazaría con un 400 que no se muestra).
 */
export function crearCargaMermas(opciones: {
  pedir: (p: { desde: string; hasta: string }) => Promise<ResumenMermas>
  alCambiar: (e: EstadoMermas) => void
}) {
  let pedido = 0
  let ultimo: { desde: string; hasta: string } | null = null

  async function cargar(p: { desde: string; hasta: string }): Promise<void> {
    const n = ++pedido
    ultimo = p
    if (!periodoCompleto(p.desde, p.hasta)) {
      opciones.alCambiar({ tipo: 'incompleto' })
      return
    }
    if (rangoInvertido(p.desde, p.hasta)) {
      opciones.alCambiar({ tipo: 'invertido' })
      return
    }
    opciones.alCambiar({ tipo: 'cargando' })
    try {
      const resumen = await opciones.pedir(p)
      if (n === pedido) opciones.alCambiar({ tipo: 'listo', resumen, periodo: p })
    } catch {
      if (n === pedido) opciones.alCambiar({ tipo: 'error' })
    }
  }

  return {
    cargar,
    /** Repite el último período (un solo pedido). */
    async reintentar(): Promise<void> {
      if (ultimo) await cargar(ultimo)
    },
  }
}

// --- «Dar de baja» -----------------------------------------------------------------------------------------------

export type IdMotivo = 'vencido' | 'roto' | 'mal_estado' | 'uso_local' | 'otro'

/** Los cinco motivos rápidos, fijos (decisión 1 del Dueño): el chip manda su texto como `motivo`. */
export const MOTIVOS_RAPIDOS: ReadonlyArray<{ id: IdMotivo; nombre: string }> = [
  { id: 'vencido', nombre: 'Vencido' },
  { id: 'roto', nombre: 'Roto' },
  { id: 'mal_estado', nombre: 'En mal estado' },
  { id: 'uso_local', nombre: 'Uso del local' },
  { id: 'otro', nombre: 'Otro' },
]

/** Lo que aclara el círculo «Otro». */
export const DETALLE_OTRO = 'se escribe el motivo'

/** «Uso del local» es consumo interno (RF-51); los demás motivos, merma. */
export function tipoDeMotivo(id: IdMotivo | null): TipoMerma {
  return id === 'uso_local' ? 'CONSUMO_INTERNO' : 'MERMA'
}

/** Texto del motivo que viaja: el del chip, o lo escrito en «Otro». Vacío si no hay ninguno. */
export function motivoElegido(id: IdMotivo | null, otro: string): string {
  if (id === null) return ''
  if (id === 'otro') return otro.trim()
  return MOTIVOS_RAPIDOS.find((m) => m.id === id)?.nombre ?? ''
}

/** Dígitos de unidades que entran (999.999 unidades). */
const MAX_DIGITOS_UNIDADES = 6
const TOPE_MILESIMAS_PESABLE = 1_000_000

/** Texto tecleado o pegado → entrada: unidades enteras (hasta 999.999) o kilos con coma y hasta tres decimales. */
export function entradaCantidad(texto: string, pesable: boolean): string {
  // En los pesables el punto vale como coma (teclado numérico).
  const limpio = (pesable ? texto.replace(/\./g, ',') : texto).replace(pesable ? /[^0-9,]/g : /[^0-9]/g, '')
  const [entero, ...resto] = limpio.split(',')
  const base = entero.replace(/^0+(?=\d)/, '').slice(0, MAX_DIGITOS_UNIDADES)
  if (!pesable || resto.length === 0) return base
  return `${base === '' ? '0' : base},${resto.join('').slice(0, 3)}`
}

/** Las milésimas de una etiqueta de balanza como kilos del campo («0,350»). */
export function kilosDeEtiqueta(milesimas: number): string {
  return `${Math.floor(milesimas / 1000)},${String(milesimas % 1000).padStart(3, '0')}`
}

/** Cantidad para la API (milésimas) o null si no sirve: hasta 1.000 kg en pesables; unidades enteras ≥ 1 × 1000. */
export function cantidadMilesimas(texto: string, pesable: boolean): number | null {
  const e = entradaCantidad(texto, pesable)
  if (!pesable) return /^[1-9]\d*$/.test(e) ? Number(e) * 1000 : null
  const mil = milesimasDeTexto(e.replace(/,$/, ''), 'PESABLE')
  return mil === null || mil > TOPE_MILESIMAS_PESABLE ? null : mil
}

export const TEXTO_BOTON_BAJA = 'Anotar la merma'

/**
 * El botón se enciende con producto, cantidad válida y un motivo elegido. «Otro» sin texto cuenta como elegido: al
 * apretar, el formulario dice «✕ Escribí el motivo.» sin pedir (dibujo MermaBajaErrorMotivo).
 */
export function puedeDarDeBaja(p: { productoId: number | null; milesimas: number | null; motivoId: IdMotivo | null }): boolean {
  return p.productoId !== null && p.milesimas !== null && p.motivoId !== null
}

/** Resultados del buscador: sin los de precio libre ni los marcados como dados de baja (si la respuesta lo dice). */
export function resultadosBaja<T extends Pick<FilaBusqueda, 'tipo'> & { activo?: boolean; inactivo?: boolean }>(filas: readonly T[]): T[] {
  return filas.filter((f) => f.tipo !== 'PRECIO_LIBRE' && f.activo !== false && f.inactivo !== true)
}

export type CampoError = 'producto' | 'cantidad' | 'motivo' | 'general'

/** Dónde se muestra un error del POST: producto (aviso rojo arriba), cantidad o motivo (bajo su campo), o general. */
export function ubicarError(e: unknown): { campo: CampoError; mensaje: string } {
  if (e instanceof ErrorApi) {
    if (e.codigo === 'no_existe' || e.codigo === 'producto_inactivo' || e.codigo === 'producto_no_aplica') {
      return { campo: 'producto', mensaje: e.message }
    }
    if (e.codigo === 'datos_invalidos') {
      const m = e.message
      if (m.startsWith('Elegí un producto')) return { campo: 'producto', mensaje: m }
      if (m.startsWith('La cantidad') || m.startsWith('Este producto se cuenta por unidad')) return { campo: 'cantidad', mensaje: m }
      if (m.includes('motivo')) return { campo: 'motivo', mensaje: m }
      if (m.startsWith('El tipo')) return { campo: 'general', mensaje: m }
    }
  }
  return { campo: 'general', mensaje: MENSAJE_BAJA_FALLIDA }
}

/**
 * Buscador del formulario: espera `esperaMs` desde la última tecla, descarta respuestas de pedidos viejos y no
 * pide con el texto vacío. Los errores no se muestran: la lista queda vacía.
 */
export function crearBusquedaBaja<T>(opciones: {
  buscar: (texto: string) => Promise<T[]>
  alCambiar: (resultados: T[]) => void
  esperaMs?: number
}) {
  let pedido = 0
  let timer: ReturnType<typeof setTimeout> | null = null
  const espera = opciones.esperaMs ?? MS_BUSQUEDA_BAJA

  function cancelar(): void {
    if (timer !== null) clearTimeout(timer)
    timer = null
    pedido++
  }

  return {
    escribir(texto: string): void {
      cancelar()
      const limpio = texto.trim()
      if (limpio === '') {
        opciones.alCambiar([])
        return
      }
      const n = pedido
      timer = setTimeout(() => {
        timer = null
        opciones.buscar(limpio).then(
          (r) => {
            if (n === pedido) opciones.alCambiar(r)
          },
          () => {
            if (n === pedido) opciones.alCambiar([])
          },
        )
      }, espera)
    },
    cancelar,
  }
}

/** Margen por el redondeo de las fechas del servidor. */
const MARGEN_BAJA_MS = 2000

/**
 * F-044: la ruta de mermas no acepta clave de solicitud. Si se perdió la respuesta, antes de reintentar la misma baja se
 * mira si quedó anotada desde ese intento; si está, se devuelve esa y no se anota otra.
 */
export function crearBajaSinRepetir(cliente: Pick<ClienteMermas, 'darDeBaja' | 'listar'>): (p: PedidoBaja) => Promise<BajaMerma> {
  let perdida: { clave: string; desde: number } | null = null
  return async (p) => {
    const clave = JSON.stringify([p.productoId, p.tipo, p.cantidadMilesimas, p.motivo])
    if (perdida?.clave === clave) {
      const ahora = new Date()
      const { mermas } = await cliente.listar({ desde: hoyBA(new Date(perdida.desde)), hasta: hoyBA(ahora) })
      const desde = perdida.desde
      const hallada = mermas.find(
        (m) => m.productoId === p.productoId && m.tipo === p.tipo && m.cantidadMilesimas === p.cantidadMilesimas && m.motivo === p.motivo && Date.parse(m.fechaHora) >= desde - MARGEN_BAJA_MS,
      )
      if (hallada !== undefined) {
        perdida = null
        return hallada
      }
    }
    const desde = perdida?.clave === clave ? perdida.desde : Date.now()
    try {
      const baja = await cliente.darDeBaja(p)
      perdida = null
      return baja
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'sin_conexion') perdida = { clave, desde }
      throw e
    }
  }
}
