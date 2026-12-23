// Mermas y consumo interno (RF-51, CP-15, T-PC5-07): lógica pura de las dos pantallas (listado y «Dar de baja»).
// Los importes vienen del backend en centavos enteros y solo se les da formato con lib/dinero; las cantidades, en
// milésimas (por unidad: unidades × 1000; pesables: gramos). Sin sonido propio: el error de lectura lo suena la caja.
import { ErrorApi } from './api'
import { entradaGramosDesdeTexto, formatearGramosEntrada } from './atajosValores'
import type { FilaBusqueda } from './busqueda'
import { formatearKg, formatearPantalla, parsearGramosEnteros } from './dinero'
import { fechaHoraCorta } from './clientesVista'
import { periodoCompleto } from './fecha'
import { rangoInvertido } from './rangoFechas'
import type { BajaMerma, MermaProducto, ResumenMermas, TipoMerma } from './mermasApi'
import { pasoBarra } from './barras'
import type { TeclaNumerica } from './tecladoNumerico'

export type VistaMermas = 'bajas' | 'producto'

export const VISTAS_MERMAS: ReadonlyArray<{ id: VistaMermas; nombre: string }> = [
  { id: 'bajas', nombre: 'Bajas' },
  { id: 'producto', nombre: 'Por producto' },
]

export const TIPOS_BAJA: ReadonlyArray<{ id: TipoMerma; nombre: string }> = [
  { id: 'MERMA', nombre: 'Merma' },
  { id: 'CONSUMO_INTERNO', nombre: 'Consumo interno' },
]

export const SIN_DATO = '—'
export const MENSAJE_ERROR_MERMAS = 'No se pudo cargar el listado.'
export const MENSAJE_VACIO_MERMAS = 'Sin bajas en el período.'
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
  if (pesable || cantidadMilesimas % 1000 !== 0) return formatearKg(cantidadMilesimas)
  return String(cantidadMilesimas / 1000)
}

export interface TarjetaMermas {
  id: 'total' | 'merma' | 'consumo'
  rotulo: string
  importe: string
  /** Solo el total: la insignia neutra «Costo estimado» (RN-17). */
  estimado: boolean
}

/** Las tres tarjetas; «—» mientras carga, con error o sin período válido (`r` nulo). */
export function tarjetasMermas(r: ResumenMermas | null): TarjetaMermas[] {
  // Lienzo 00f4 (ProdMermas): las tres tarjetas van en pesos enteros, redondeados al peso (mitad lejos de cero); el detalle sigue con centavos.
  const aPesos = (c: number): number => Math.sign(c) * Math.floor((Math.abs(c) + 50) / 100) * 100
  const imp = (c: number | undefined) => (r ? formatearPantalla(aPesos(c ?? 0)) : SIN_DATO)
  return [
    { id: 'total', rotulo: 'Costo total', importe: imp(r?.costoTotalCentavos), estimado: r?.costoEstimado === true },
    { id: 'merma', rotulo: 'Mermas', importe: imp(r?.costoMermaCentavos), estimado: false },
    { id: 'consumo', rotulo: 'Consumo interno', importe: imp(r?.costoConsumoCentavos), estimado: false },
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

function mayorCosto(costos: readonly number[]): number {
  return costos.reduce((m, c) => (c > m ? c : m), 0)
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
    costo: formatearPantalla(b.costoCentavos),
    estimado: !b.costoReal,
    motivo: textoNoVacio(b.motivo),
    usuario: textoNoVacio(b.usuario),
    destacado: destacadoId !== null && b.id === destacadoId,
    paso: pasoBarra(b.costoCentavos, tope),
  }))
}

export interface FilaPorProducto {
  clave: string
  producto: string
  tipo: string
  cantidad: string
  costo: string
  paso: number
}

/** Filas de «Por producto» en el orden de la API (costo descendente). */
export function filasPorProducto(r: ResumenMermas): FilaPorProducto[] {
  const tope = mayorCosto(r.porProducto.map((p: MermaProducto) => p.costoCentavos))
  return r.porProducto.map((p) => ({
    clave: `${p.productoId}-${p.tipo}`,
    producto: p.producto,
    tipo: textoTipo(p.tipo),
    cantidad: textoCantidad(p.cantidadMilesimas, p.pesable),
    costo: formatearPantalla(p.costoCentavos),
    paso: pasoBarra(p.costoCentavos, tope),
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

/** Texto del motivo que viaja: el del chip, o lo escrito en «Otro». Vacío si no hay ninguno. */
export function motivoElegido(id: IdMotivo | null, otro: string): string {
  if (id === null) return ''
  if (id === 'otro') return otro.trim()
  return MOTIVOS_RAPIDOS.find((m) => m.id === id)?.nombre ?? ''
}

/** Dígitos de unidades que entran (999.999 unidades). */
const MAX_DIGITOS_UNIDADES = 6

/** Texto tecleado o pegado → entrada: solo dígitos, sin ceros a la izquierda; gramos hasta 1.000.000, unidades hasta 999.999. */
export function entradaCantidad(texto: string, pesable: boolean): string {
  if (pesable) return entradaGramosDesdeTexto(texto)
  let digitos = ''
  for (const c of texto) if (c >= '0' && c <= '9') digitos += c
  return digitos.replace(/^0+(?=\d)/, '').slice(0, MAX_DIGITOS_UNIDADES)
}

/** Lo que se ve en el campo: gramos con puntos de miles («1.250»), unidades tal cual. */
export function formatearCantidadEntrada(entrada: string, pesable: boolean): string {
  return pesable ? formatearGramosEntrada(entrada) : entradaCantidad(entrada, false)
}

/** Tecla del teclado en pantalla (sin coma; «⌫» borra el último dígito). */
export function aplicarTeclaCantidad(entrada: string, tecla: TeclaNumerica, pesable: boolean): string {
  if (tecla === '⌫') return entradaCantidad(entrada.slice(0, -1), pesable)
  return entradaCantidad(entrada + tecla, pesable)
}

/** Cantidad para la API (milésimas) o null si no sirve: gramos enteros ≥ 1 en pesables; unidades enteras ≥ 1 × 1000. */
export function cantidadMilesimas(texto: string, pesable: boolean): number | null {
  const e = entradaCantidad(texto, pesable)
  if (pesable) return parsearGramosEnteros(e)
  if (!/^[1-9]\d*$/.test(e)) return null
  return Number(e) * 1000
}

/** «Dar de baja», «Dar de baja 1 unidad», «Dar de baja 3 unidades», «Dar de baja 1,250 kg». */
export function textoBotonBaja(milesimas: number | null, pesable: boolean): string {
  if (milesimas === null) return 'Dar de baja'
  if (pesable) return `Dar de baja ${formatearKg(milesimas)}`
  const u = milesimas / 1000
  return u === 1 ? 'Dar de baja 1 unidad' : `Dar de baja ${u} unidades`
}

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
