// Informe de control (RF-76, HU-19, T-PC4-05): lógica pura de la pantalla (filas, tarjetas, carga con un
// único error y la marca «✓ Descargado»). Los importes vienen del backend en centavos enteros; acá solo se les
// da formato con lib/dinero. Sin sonido de error (decisión 8 del diseño: el sonido queda para el lector, RN-15).
import { formatearPantalla } from './dinero'
import type { InformeControl, Periodo, TipoEventoControl } from './informesApi'
import { rangoInvertido } from './rangoFechas'

export type VistaControl = 'eventos' | 'usuarios'

export const VISTAS_CONTROL: ReadonlyArray<{ id: VistaControl; nombre: string }> = [
  { id: 'eventos', nombre: 'Eventos' },
  { id: 'usuarios', nombre: 'Por usuario' },
]

export const ROTULOS_TIPO: Record<TipoEventoControl, string> = {
  CAJON_SIN_VENTA: 'Cajón sin venta',
  ANULACION: 'Anulación',
  DESCUENTO: 'Descuento',
}

export const SIN_DATO = '—'
export const MENSAJE_ERROR_CONTROL = 'No se pudo cargar el informe.'
export const MENSAJE_VACIO_CONTROL = 'Sin eventos en el período.'
/** Cuánto dura «✓ Descargado» en el botón del CSV. */
export const MS_DESCARGADO = 2000

export type EstadoControl =
  | { tipo: 'cargando' }
  | { tipo: 'incompleto' }
  | { tipo: 'invertido' }
  | { tipo: 'error' }
  | { tipo: 'listo'; informe: InformeControl; periodo: Periodo }

/** `dd/mm HH:MM` del texto ISO del backend (ya en hora de Buenos Aires, -03:00): no se convierte la zona. */
export function fechaHoraCorta(iso: string): string {
  const m = /^\d{4}-(\d{2})-(\d{2})T(\d{2}):(\d{2})/.exec(iso)
  return m ? `${m[2]}/${m[1]} ${m[3]}:${m[4]}` : iso
}

function texto(s: string): string {
  return s.trim() === '' ? SIN_DATO : s
}

export interface FilaEventoControl {
  clave: number
  fecha: string
  tipo: string
  usuario: string
  autorizo: string
  motivo: string
  importe: string
}

/** Eventos del más nuevo al más viejo (la API los manda al revés; decisión 3 del Dueño). */
export function filasEventos(inf: InformeControl): FilaEventoControl[] {
  return [...inf.eventos].reverse().map((e) => ({
    clave: e.id,
    fecha: fechaHoraCorta(e.fechaHora),
    tipo: ROTULOS_TIPO[e.tipo] ?? e.tipo,
    usuario: texto(e.usuario),
    autorizo: texto(e.autorizante),
    motivo: texto(e.motivo),
    importe: e.tipo === 'CAJON_SIN_VENTA' ? SIN_DATO : formatearPantalla(e.montoCentavos),
  }))
}

export interface FilaUsuarioControl {
  usuario: string
  cajones: string
  anulaciones: string
  anulado: string
  descuentos: string
  descontado: string
}

export function filasUsuarios(inf: InformeControl): FilaUsuarioControl[] {
  return inf.usuarios.map((u) => ({
    usuario: texto(u.usuario),
    cajones: String(u.cajones),
    anulaciones: String(u.anulaciones),
    anulado: formatearPantalla(u.anuladoCentavos),
    descuentos: String(u.descuentos),
    descontado: formatearPantalla(u.descontadoCentavos),
  }))
}

export interface TarjetaControl {
  id: 'cajones' | 'anulaciones' | 'descuentos'
  rotulo: string
  cantidad: string
  /** null: sin importe («Cajón sin venta», o mientras carga o con error). */
  importe: string | null
}

/** Las tres tarjetas, neutras; «—» sin informe cargado. */
export function tarjetasControl(inf: InformeControl | null): TarjetaControl[] {
  return [
    { id: 'cajones', rotulo: 'Cajón sin venta', cantidad: inf ? String(inf.cajones) : SIN_DATO, importe: null },
    {
      id: 'anulaciones',
      rotulo: 'Anulaciones',
      cantidad: inf ? String(inf.anulaciones) : SIN_DATO,
      importe: inf ? formatearPantalla(inf.anuladoCentavos) : null,
    },
    {
      id: 'descuentos',
      rotulo: 'Descuentos',
      cantidad: inf ? String(inf.descuentos) : SIN_DATO,
      importe: inf ? formatearPantalla(inf.descontadoCentavos) : null,
    },
  ]
}

/** Sin eventos: CSV apagado y «Sin eventos en el período.». */
export function sinEventos(inf: InformeControl): boolean {
  return inf.eventos.length === 0
}

/** URL de «Descargar CSV» con el período en pantalla, o null (botón apagado) si carga, falta una fecha, hubo error o no hay eventos. */
export function urlCsvControl(estado: EstadoControl, urlDe: (p: Periodo) => string): string | null {
  return estado.tipo === 'listo' && !sinEventos(estado.informe) ? urlDe(estado.periodo) : null
}

/**
 * Carga del informe con un único error para todo (403 `sin_permiso`, 500, sin conexión…). Descarta respuestas
 * de un pedido viejo; `reintentar` repite el último período.
 */
export function crearCargaControl(opciones: {
  pedir: (p: Periodo) => Promise<InformeControl>
  alCambiar: (e: EstadoControl) => void
  completo: (p: Periodo) => boolean
}) {
  let pedido = 0
  let ultimo: Periodo | null = null

  async function cargar(p: Periodo): Promise<void> {
    const n = ++pedido
    ultimo = p
    if (!opciones.completo(p)) {
      opciones.alCambiar({ tipo: 'incompleto' })
      return
    }
    if (rangoInvertido(p.desde, p.hasta)) {
      opciones.alCambiar({ tipo: 'invertido' })
      return
    }
    opciones.alCambiar({ tipo: 'cargando' })
    try {
      const informe = await opciones.pedir(p)
      if (n === pedido) opciones.alCambiar({ tipo: 'listo', informe, periodo: p })
    } catch {
      if (n === pedido) opciones.alCambiar({ tipo: 'error' })
    }
  }

  return {
    cargar,
    async reintentar(): Promise<void> {
      if (ultimo !== null) await cargar(ultimo)
    },
  }
}

interface Reloj {
  setTimeout: (fn: () => void, ms: number) => unknown
  clearTimeout: (id: unknown) => void
}

/** «✓ Descargado» por `ms` y vuelta a «Descargar CSV», sin agregar avisos (decisión 9). */
export function crearMarcaDescarga(
  alCambiar: (descargado: boolean) => void,
  ms = MS_DESCARGADO,
  reloj: Reloj = {
    setTimeout: (fn, t) => globalThis.setTimeout(fn, t),
    clearTimeout: (id) => globalThis.clearTimeout(id as ReturnType<typeof setTimeout>),
  },
) {
  let temporizador: unknown = null
  function limpiar(): void {
    if (temporizador !== null) reloj.clearTimeout(temporizador)
    temporizador = null
  }
  return {
    marcar(): void {
      limpiar()
      alCambiar(true)
      temporizador = reloj.setTimeout(() => {
        temporizador = null
        alCambiar(false)
      }, ms)
    },
    /** Al cambiar de período o cerrar: vuelve al rótulo normal sin esperar. */
    limpiar(): void {
      limpiar()
      alCambiar(false)
    },
  }
}
