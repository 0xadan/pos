// Cliente HTTP de salud del sistema y resumen diario (RF-75, RF-58, CP-09, CP-19; T-PC4-04). Solo lectura: no hay
// PIN ni reintentos que cuidar. Importes en centavos enteros; respuestas en camelCase. La lista de avisos y el texto
// del resumen los arma el backend: acá solo se leen. Un aviso con un nivel que no conocemos se descarta.
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'

export type NivelAviso = 'advertencia' | 'grave'

export interface Aviso {
  codigo: string
  nivel: NivelAviso
  texto: string
  datos: Record<string, unknown>
}

export interface VentaMedioResumen {
  medio: string
  montoCentavos: number
}

export interface TopeResumen {
  cuit: string
  razonSocial: string
  /** Puntos básicos; null = sin tope cargado. */
  porcentajePb: number | null
}

export interface ResumenDiario {
  turnoId: number
  cierre: string
  ventasPorMedio: VentaMedioResumen[]
  diferenciaCentavos: number
  topes: TopeResumen[]
  backup: { estado: string; texto: string }
  texto: string
  urlWhatsapp: string
}

export interface ClienteSalud {
  avisos(): Promise<Aviso[]>
  resumenDiario(turnoId: number): Promise<ResumenDiario>
}

type Obj = Record<string, unknown>

function invalido(): ErrorApi {
  return new ErrorApi('error_interno', MENSAJE_GENERICO, 0)
}

function objeto(v: unknown): Obj {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) throw invalido()
  return v as Obj
}

function entero(v: unknown, minimo = Number.MIN_SAFE_INTEGER): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v) || v < minimo) throw invalido()
  return v
}

function texto(v: unknown): string {
  if (typeof v !== 'string' || v === '') throw invalido()
  return v
}

function lista(v: unknown): unknown[] {
  if (!Array.isArray(v)) throw invalido()
  return v
}

function aviso(v: unknown): Aviso | null {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) return null
  const o = v as Obj
  if (o.nivel !== 'advertencia' && o.nivel !== 'grave') return null
  if (typeof o.codigo !== 'string' || o.codigo === '' || typeof o.texto !== 'string' || o.texto === '') return null
  const datos = typeof o.datos === 'object' && o.datos !== null && !Array.isArray(o.datos) ? (o.datos as Obj) : {}
  return { codigo: o.codigo, nivel: o.nivel, texto: o.texto, datos }
}

export function crearClienteSalud(api: Api): ClienteSalud {
  return {
    async avisos() {
      const r = objeto(await api.pedir<unknown>('GET', '/api/salud/avisos'))
      const out: Aviso[] = []
      for (const x of lista(r.avisos)) {
        const a = aviso(x)
        if (a !== null) out.push(a)
      }
      return out
    },

    async resumenDiario(turnoId) {
      if (!Number.isSafeInteger(turnoId) || turnoId <= 0) {
        throw new ErrorApi('datos_invalidos', 'Ese cierre no es válido.', 0)
      }
      const r = objeto(await api.pedir<unknown>('GET', `/api/caja/cierres/${turnoId}/resumen-diario`))
      const backup = objeto(r.backup)
      return {
        turnoId: entero(r.turno_id, 1),
        cierre: texto(r.cierre),
        ventasPorMedio: lista(r.ventas_por_medio).map((x) => {
          const m = objeto(x)
          return { medio: texto(m.medio), montoCentavos: entero(m.monto_centavos) }
        }),
        diferenciaCentavos: entero(r.diferencia_centavos),
        topes: lista(r.topes ?? []).map((x) => {
          const t = objeto(x)
          return {
            cuit: texto(t.cuit),
            razonSocial: typeof t.razon_social === 'string' ? t.razon_social : '',
            porcentajePb: t.porcentaje_pb === null || t.porcentaje_pb === undefined ? null : entero(t.porcentaje_pb, 0),
          }
        }),
        backup: { estado: texto(backup.estado), texto: texto(backup.texto) },
        texto: texto(r.texto),
        urlWhatsapp: texto(r.url_whatsapp),
      }
    },
  }
}
