// Precio del producto con el cálculo «desde el costo» (T-DIS-21; RF-40, RF-92). El Dueño puede escribir el precio
// final directo, o calcularlo: Costo → Impuestos (ya incluidos / + IVA 21 % / + IVA 10,5 %) + Otros % → Margen %.
// El backend calcula todo (POST /api/catalogo/costo-con-impuestos y /precio-sugerido, redondeo al múltiplo más
// cercano): acá solo se encadenan los dos pedidos con espera corta y sin carreras. Sin DOM; todo en enteros.
import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from './api'
import type { ClienteCostoImpuestos, ModoCosto, ResultadoCosto } from './costoImpuestos'
import { mensajeSinLinea, otrosPbDeTexto } from './costoImpuestos'
import { centavosDeCampo, pbAEntrada, pedidoSugerencia, MARGEN_SUGERIDO_MAX_PB } from './formProducto'
import type { ClienteProductos, PrecioSugerido, TipoProducto } from './productosApi'

/** Espera corta antes de pedir el cálculo al tipear. */
export const ESPERA_CALCULO_MS = 250

export const MENSAJE_OTROS_INVALIDO = 'Los otros impuestos van de 0 a 100 %.'

/**
 * Margen implícito de un precio escrito a mano, en puntos básicos enteros: (precio − costo final) × 10.000 / costo
 * final, redondeado al entero MITAD LEJOS DE CERO (como shared/dinero). Es el margen sobre el costo, el mismo con el
 * que el backend arma el precio sugerido. Informativo: no se usa para pisar el precio (RF-40). null sin costo final
 * positivo o sin precio. Aritmética con BigInt: nada de float.
 */
export function margenImplicitoPb(costoFinalCentavos: number | null, precioCentavos: number | null): number | null {
  if (costoFinalCentavos === null || precioCentavos === null || costoFinalCentavos <= 0) return null
  const costo = BigInt(costoFinalCentavos)
  const num = (BigInt(precioCentavos) - costo) * 10_000n
  const absNum = num < 0n ? -num : num
  // mitad lejos de cero: (|num| * 2 + costo) / (costo * 2), con el signo de num
  const q = (absNum * 2n + costo) / (costo * 2n)
  return Number(num < 0n ? -q : q)
}

/** Texto del recuadro «Margen %» para un margen implícito; vacío si es negativo o pasa el tope (no se puede escribir). */
export function textoMargenImplicito(pb: number | null): string {
  return pb === null || pb < 0 || pb > MARGEN_SUGERIDO_MAX_PB ? '' : pbAEntrada(pb)
}

/** Ganancia por unidad o kg en centavos (precio − costo final); null si falta alguno de los dos. */
export function gananciaCentavos(costoFinalCentavos: number | null, precioCentavos: number | null): number | null {
  if (costoFinalCentavos === null || precioCentavos === null || costoFinalCentavos <= 0) return null
  return precioCentavos - costoFinalCentavos
}

/**
 * ¿El redondeo al más cercano dejaba el precio bajo el costo y actuó el piso (ADR 0110)? El precio final queda por
 * encima del múltiplo más cercano al precio sin redondear, y ese múltiplo estaba bajo el costo.
 */
export function actuaPisoDeCosto(sinRedondearCentavos: number, precioCentavos: number, multiploCentavos: number, costoCentavos: number): boolean {
  if (multiploCentavos <= 0 || sinRedondearCentavos <= 0) return false
  const cercano = Math.max(multiploCentavos, Math.floor((sinRedondearCentavos * 2 + multiploCentavos) / (multiploCentavos * 2)) * multiploCentavos)
  return cercano < costoCentavos && precioCentavos > cercano
}

export interface EntradaPrecio {
  tipo: TipoProducto
  /** Costo tal como se tipeó (el precio del proveedor si falta sumar impuestos; el final si ya está incluido). */
  costo: string
  modo: ModoCosto
  ivaPb: number
  otros: string
  margen: string
  categoriaId: number | null
}

export type EstadoPrecio =
  | { fase: 'inactivo' }
  | { fase: 'calculando' }
  | { fase: 'listo'; costoFinalCentavos: number | null; precioCentavos: number | null; desglose: ResultadoCosto | null; sugerido?: PrecioSugerido }
  | { fase: 'error'; mensaje: string; costoFinalCentavos: number | null }

export interface CalculoPrecio {
  /**
   * Pide el cálculo con espera corta; reemplaza al pedido anterior, aunque ya esté en vuelo. Con `soloCosto` calcula únicamente el costo final y
   * nunca pide ni escribe el precio (guardar con el precio escrito a mano, RF-40).
   */
  programar(entrada: EntradaPrecio, opciones?: { soloCosto?: boolean }): void
  /** El Dueño escribió el precio a mano: el cálculo en curso o pendiente no lo pisa (sí deja el costo final). */
  precioAMano(): void
  /** Dispara ya lo pendiente y espera a que termine; devuelve el estado final. */
  terminar(): Promise<EstadoPrecio>
  cancelar(): void
}

function mensajeDe(e: unknown): string {
  if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : mensajeSinLinea(e.message)
  return MENSAJE_GENERICO
}

/**
 * Encadena costo-con-impuestos y precio-sugerido. Cada pedido lleva un número: la respuesta (o el error) de uno viejo
 * se descarta, así una respuesta tardía nunca pisa lo último que se pidió. `alCambiar` avisa cada estado.
 */
export function crearCalculoPrecio(
  deps: { costoApi: ClienteCostoImpuestos; productosApi: Pick<ClienteProductos, 'precioSugerido'> },
  alCambiar: (e: EstadoPrecio) => void,
  esperaMs: number = ESPERA_CALCULO_MS,
): CalculoPrecio {
  let numero = 0
  let manual = 0
  let temporizador: ReturnType<typeof setTimeout> | undefined
  let pendiente: EntradaPrecio | null = null
  let sinPrecio = false
  let enCurso: Promise<void> = Promise.resolve()
  let ultimo: EstadoPrecio = { fase: 'inactivo' }

  const poner = (e: EstadoPrecio): void => {
    ultimo = e
    alCambiar(e)
  }

  async function ejecutar(e: EntradaPrecio, soloCosto: boolean): Promise<void> {
    const mio = ++numero
    const manualAlIniciar = manual
    const vigente = (): boolean => mio === numero
    const costoTexto = e.costo.trim()
    if (costoTexto === '') {
      poner({ fase: 'listo', costoFinalCentavos: null, precioCentavos: null, desglose: null })
      return
    }
    const costo = centavosDeCampo(costoTexto)
    if (costo === null) {
      poner({ fase: 'inactivo' })
      return
    }
    poner({ fase: 'calculando' })
    let finalCentavos = costo
    let desglose: ResultadoCosto | null = null
    try {
      if (e.modo === 'SUMAR') {
        const otros = otrosPbDeTexto(e.otros)
        if (otros === null) {
          poner({ fase: 'error', mensaje: MENSAJE_OTROS_INVALIDO, costoFinalCentavos: null })
          return
        }
        const r = await deps.costoApi.calcular([{ netoCentavos: costo, ivaPb: e.ivaPb, otrosImpuestosPb: otros }])
        if (!vigente()) return
        desglose = r[0]
        finalCentavos = r[0].finalCentavos
      }
      const pedido = pedidoSugerencia({ tipo: e.tipo, costoCentavos: finalCentavos, categoriaId: e.categoriaId, margen: e.margen })
      if (pedido !== null && !pedido.ok) {
        poner({ fase: 'error', mensaje: pedido.error, costoFinalCentavos: finalCentavos })
        return
      }
      if (pedido === null || soloCosto || manual !== manualAlIniciar) {
        poner({ fase: 'listo', costoFinalCentavos: finalCentavos, precioCentavos: null, desglose })
        return
      }
      const s = await deps.productosApi.precioSugerido(pedido.costoCentavos, pedido.categoriaId, pedido.margenPb)
      if (!vigente()) return
      const conPrecio = manual === manualAlIniciar
      poner({ fase: 'listo', costoFinalCentavos: finalCentavos, precioCentavos: conPrecio ? s.precioCentavos : null, desglose, ...(conPrecio ? { sugerido: s } : {}) })
    } catch (err) {
      if (!vigente()) return
      poner({ fase: 'error', mensaje: mensajeDe(err), costoFinalCentavos: null })
    }
  }

  function disparar(): void {
    clearTimeout(temporizador)
    temporizador = undefined
    const e = pendiente
    pendiente = null
    if (e === null) return
    enCurso = ejecutar(e, sinPrecio)
  }

  return {
    programar(entrada, opciones) {
      clearTimeout(temporizador)
      numero++ // lo que está en vuelo ya es de una entrada vieja: su respuesta no se entrega
      pendiente = entrada
      sinPrecio = opciones?.soloCosto === true
      temporizador = setTimeout(disparar, esperaMs)
    },
    precioAMano() {
      manual++
      if (pendiente !== null) sinPrecio = true
    },
    async terminar() {
      disparar()
      await enCurso
      return ultimo
    },
    cancelar() {
      clearTimeout(temporizador)
      temporizador = undefined
      pendiente = null
      numero++
    },
  }
}
