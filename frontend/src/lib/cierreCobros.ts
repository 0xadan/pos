// Facturas de cobros recibidos que salen con el Cierre Z (RF-20, RF-81, RN-23, RN-02, ADR 0114).
// Cliente de la vista previa y textos del bloque del cierre. El backend decide qué entra; acá solo se muestra.
// Nunca lee quién pagó (RNF-03): solo cantidades, montos, cuentas y motivos (con el cliente que debe, si es un fiado ya facturado).
import { ErrorApi, MENSAJE_GENERICO, type Api } from './api'
import { etiquetaMotivoARevisar, fiadosDeJSON, motivoARevisarDeJSON, type FiadoPosible, type MotivoARevisar } from './cobrosFacturacion'
import { formatearPantalla } from './dinero'

export interface CobroDelCierre {
  id: number
  montoCentavos: number
  motivo: MotivoARevisar | null
  devueltoCentavos: number
  fiados: FiadoPosible[]
}

export interface CuentaDelCierre {
  cuentaNombre: string
  /** Solo en «sin facturar». */
  motivo: string
  cantidad: number
  montoCentavos: number
  cobros: CobroDelCierre[]
}

export interface GrupoCierre {
  /** Todos los cobros del grupo (la lista de `cobros` corta en 200). */
  ids: number[]
  cantidad: number
  montoCentavos: number
  cuentas: CuentaDelCierre[]
}

export interface VistaCierreCobros {
  seFacturan: GrupoCierre
  aRevisar: GrupoCierre
  sinFacturar: GrupoCierre
  tope: { razonSocial: string; nivelDespues: string }[]
}

type Objeto = Record<string, unknown>

function invalido(): never {
  throw new ErrorApi('error_interno', MENSAJE_GENERICO, 200)
}
function objeto(v: unknown): Objeto {
  if (typeof v !== 'object' || v === null || Array.isArray(v)) invalido()
  return v as Objeto
}
function entero(v: unknown): number {
  if (typeof v !== 'number' || !Number.isSafeInteger(v)) invalido()
  return v
}
function lista(v: unknown): unknown[] {
  if (v === undefined || v === null) return []
  if (!Array.isArray(v)) invalido()
  return v
}

function grupoDeJSON(v: unknown): GrupoCierre {
  const g = objeto(v)
  return {
    ids: lista(g.ids).map(entero),
    cantidad: entero(g.cantidad),
    montoCentavos: entero(g.monto_centavos),
    cuentas: lista(g.cuentas).map((x) => {
      const c = objeto(x)
      return {
        cuentaNombre: String(c.cuenta_nombre ?? ''),
        motivo: String(c.motivo ?? ''),
        cantidad: entero(c.cantidad),
        montoCentavos: entero(c.monto_centavos),
        cobros: lista(c.cobros).map((y) => {
          const k = objeto(y)
          return {
            id: entero(k.id),
            montoCentavos: entero(k.monto_centavos),
            motivo: motivoARevisarDeJSON(k.motivo_a_revisar),
            devueltoCentavos: k.monto_devuelto_centavos === undefined ? 0 : entero(k.monto_devuelto_centavos),
            fiados: fiadosDeJSON(k.fiados),
          }
        }),
      }
    }),
  }
}

export async function vistaCierreCobros(api: Api): Promise<VistaCierreCobros> {
  const r = objeto(await api.pedir<unknown>('GET', '/api/cobros-recibidos/cierre-z'))
  return {
    seFacturan: grupoDeJSON(r.se_facturan),
    aRevisar: grupoDeJSON(r.a_revisar),
    sinFacturar: grupoDeJSON(r.sin_facturar),
    tope: lista(r.tope).map((x) => {
      const t = objeto(x)
      return { razonSocial: String(t.razon_social ?? ''), nivelDespues: String(t.nivel_despues ?? '') }
    }),
  }
}

/** Ids que se facturan si se cierra ahora. Sin respuesta, ninguno: no se promete lo que no se sabe. */
export async function idsQueSeFacturanAlCierre(api: Api): Promise<number[]> {
  try {
    return (await vistaCierreCobros(api)).seFacturan.ids
  } catch {
    return []
  }
}

const PAUSA_AL_CIERRE_MS = 300

/**
 * Pide esos ids sin apilar: la vista previa es pesada y ocupa las lecturas que usa la búsqueda. Hay un solo pedido
 * en vuelo y, como mucho, uno esperando; cada uno sale tras una pausa corta y solo si alguien lo está mirando.
 */
export function crearSeguidorAlCierre(consultar: () => Promise<number[]>, pausaMs = PAUSA_AL_CIERRE_MS) {
  const oyentes = new Set<(ids: number[]) => void>()
  let enVuelo = false
  let pendiente = false
  let timer: ReturnType<typeof setTimeout> | null = null

  function programar(): void {
    if (enVuelo || !pendiente || timer !== null) return
    timer = setTimeout(() => {
      timer = null
      void consultarAhora()
    }, pausaMs)
  }

  async function consultarAhora(): Promise<void> {
    pendiente = false
    if (oyentes.size === 0) return
    enVuelo = true
    try {
      const ids = await consultar()
      for (const avisar of oyentes) avisar(ids)
    } finally {
      enVuelo = false
      programar()
    }
  }

  return {
    /** Recibe los ids cada vez que llegan; devuelve cómo dejar de recibirlos. */
    seguir(avisar: (ids: number[]) => void): () => void {
      oyentes.add(avisar)
      return () => void oyentes.delete(avisar)
    },
    pedir(): void {
      pendiente = true
      programar()
    },
  }
}

export const TEXTO_SE_FACTURA_AL_CIERRE = 'Se factura con el cierre de caja'

export function textoCobros(n: number): string {
  return n === 1 ? '1 cobro' : `${n} cobros`
}

const conMayuscula = (t: string) => t.charAt(0).toUpperCase() + t.slice(1)

export interface RenglonCierre {
  texto: string
  cantidad: number
  montoCentavos: number
}

/** «Para revisar» agrupado por motivo, en palabras. Lo que el backend no lista (tope de 200) queda como «Otros». */
export function motivosARevisar(g: GrupoCierre): RenglonCierre[] {
  const r = new Map<string, RenglonCierre>()
  let cantidad = 0
  let monto = 0
  for (const cuenta of g.cuentas) {
    for (const c of cuenta.cobros) {
      const texto =
        c.motivo === 'devuelto' ? 'Tiene plata devuelta' : c.motivo === null ? 'Hay que revisarlo a mano' : conMayuscula(etiquetaMotivoARevisar(c.motivo, 0, c.fiados))
      const previo = r.get(texto) ?? { texto, cantidad: 0, montoCentavos: 0 }
      r.set(texto, { texto, cantidad: previo.cantidad + 1, montoCentavos: previo.montoCentavos + c.montoCentavos })
      cantidad++
      monto += c.montoCentavos
    }
  }
  const renglones = [...r.values()]
  if (g.cantidad > cantidad) renglones.push({ texto: 'Otros', cantidad: g.cantidad - cantidad, montoCentavos: g.montoCentavos - monto })
  return renglones
}

export function textoSinFacturar(c: Pick<CuentaDelCierre, 'cuentaNombre' | 'motivo'>): string {
  return c.motivo === 'antes_de_activar'
    ? `${c.cuentaNombre}: entraron antes de prender «Facturarlos solos»`
    : `${c.cuentaNombre}: tiene «Facturarlos solos» apagada`
}

/** Aviso del tope del Monotributo; no frena el cierre. */
export function avisosTope(v: Pick<VistaCierreCobros, 'tope'>): string[] {
  return v.tope.flatMap((t) => {
    if (t.nivelDespues === 'superado') return [`Con estas facturas, ${t.razonSocial} pasa el tope del Monotributo.`]
    if (t.nivelDespues === 'roja' || t.nivelDespues === 'amarilla') return [`Con estas facturas, ${t.razonSocial} queda cerca del tope del Monotributo.`]
    return []
  })
}

export function hayQueInformar(v: VistaCierreCobros): boolean {
  return v.seFacturan.cantidad > 0 || v.aRevisar.cantidad > 0 || v.sinFacturar.cantidad > 0 || avisosTope(v).length > 0
}

/** Resumen del turno ya cerrado; null si no hubo nada que pedir ni apartar. */
export function textoFacturasPedidas(f: { pedidas: number; montoCentavos: number; aRevisar: number } | undefined): string | null {
  if (!f || (f.pedidas === 0 && f.aRevisar === 0)) return null
  const pedidas =
    f.pedidas === 0
      ? 'No se pidió ninguna factura.'
      : `Se ${f.pedidas === 1 ? 'pidió 1 factura' : `pidieron ${f.pedidas} facturas`} por ${formatearPantalla(f.montoCentavos)}.`
  const revisar = f.aRevisar === 0 ? '' : ` ${f.aRevisar === 1 ? 'Quedó 1' : `Quedaron ${f.aRevisar}`} para revisar.`
  return pedidas + revisar
}
