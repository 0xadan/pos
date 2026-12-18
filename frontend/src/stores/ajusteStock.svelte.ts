// Flujo del modal «Ajustar stock» (RF-19, RN-05, T-PC6-04), sin DOM para probarlo: valida, manda un solo pedido
// por vez (doble clic = un POST), ubica los errores bajo su campo o en el aviso rojo y, ante `stock_cambio`, relee
// el producto y usa una clave nueva en el próximo intento. Nunca reintenta solo.
import { errorAjuste, nuevaClaveSolicitud, type AjusteStock, type ClienteStock } from '../lib/stockApi'
import { validarAjuste } from '../lib/stock'

export interface EntradaAjuste {
  productoId: number
  pesable: boolean
  stockActualMilesimas: number
  cliente: Pick<ClienteStock, 'ajustar'>
  /** Stock vigente del producto (GET del producto); se llama ante `stock_cambio`. */
  releerStock: () => Promise<number>
  /** Clave nueva por intento (se inyecta en pruebas). */
  claveNueva?: () => string
}

export interface FlujoAjuste {
  readonly stockActual: number
  entrada: string
  motivo: string
  readonly errorStock: string | null
  readonly errorMotivo: string | null
  readonly aviso: string | null
  readonly enviando: boolean
  /** Devuelve el ajuste hecho, o null si falló o no se pudo enviar. */
  confirmar(): Promise<AjusteStock | null>
}

export function crearFlujoAjuste(e: EntradaAjuste): FlujoAjuste {
  const claveNueva = e.claveNueva ?? nuevaClaveSolicitud
  const s = $state({
    stockActual: e.stockActualMilesimas,
    entrada: '',
    motivo: '',
    errorStock: null as string | null,
    errorMotivo: null as string | null,
    aviso: null as string | null,
    enviando: false,
  })
  let clave = claveNueva()
  // Sin esperar a Svelte: dos clics seguidos no pueden pasar los dos.
  let enCurso = false

  async function confirmar(): Promise<AjusteStock | null> {
    if (enCurso) return null
    s.errorStock = s.errorMotivo = s.aviso = null
    const v = validarAjuste({ stockActualMilesimas: s.stockActual, entrada: s.entrada, pesable: e.pesable, motivo: s.motivo })
    if (!v.ok) {
      s.errorStock = v.errores.stock ?? null
      s.errorMotivo = v.errores.motivo ?? null
      return null
    }
    enCurso = true
    s.enviando = true
    try {
      return await e.cliente.ajustar(e.productoId, {
        claveSolicitud: clave,
        stockAnteriorMilesimas: s.stockActual,
        stockNuevoMilesimas: v.stockNuevoMilesimas,
        motivo: v.motivo,
      })
    } catch (err) {
      const r = errorAjuste(err)
      if (r.donde === 'stock') s.errorStock = r.texto
      else if (r.donde === 'motivo') s.errorMotivo = r.texto
      else s.aviso = r.texto
      if (r.releer) {
        clave = claveNueva()
        try {
          s.stockActual = await e.releerStock()
        } catch {
          // Sin el stock nuevo se conserva el aviso; el próximo intento volverá a fallar con `stock_cambio`.
        }
      }
      return null
    } finally {
      enCurso = false
      s.enviando = false
    }
  }

  return {
    get stockActual() {
      return s.stockActual
    },
    get entrada() {
      return s.entrada
    },
    set entrada(v: string) {
      s.entrada = v
      s.errorStock = null
    },
    get motivo() {
      return s.motivo
    },
    set motivo(v: string) {
      s.motivo = v
      s.errorMotivo = null
    },
    get errorStock() {
      return s.errorStock
    },
    get errorMotivo() {
      return s.errorMotivo
    },
    get aviso() {
      return s.aviso
    },
    get enviando() {
      return s.enviando
    },
    confirmar,
  }
}
