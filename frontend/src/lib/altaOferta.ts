// El alta de una oferta que no se repite si se perdió la respuesta (F-045, RF-14, RNF-08). Sin DOM.
import { ErrorApi } from './api'
import type { ClienteOfertasApi, CuerpoOferta, Oferta } from './ofertasApi'

export interface AltaOfertaPendiente {
  /** La clave de solicitud del alta y cada cuerpo que se mandó con ella sin saber si entró (sin el PIN). */
  valor: { clave: string; enviados: CuerpoOferta[] } | null
}

type Creador = Pick<ClienteOfertasApi, 'crear'>

const esRepetida = (x: unknown): boolean => x instanceof ErrorApi && x.codigo === 'clave_repetida'
/** El servidor contestó que no: seguro que no se guardó. Cualquier otra falla deja la duda. */
const esRechazo = (x: unknown): boolean => x instanceof ErrorApi && x.estado >= 400 && x.estado < 500

/** El PIN no queda guardado. El servidor tampoco lo mira para saber si es el mismo pedido. */
function sinPin(cuerpo: CuerpoOferta): CuerpoOferta {
  const copia = { ...cuerpo }
  delete copia.pin
  delete copia.forzar_bajo_piso
  return copia
}

/** La oferta que ya se creó con esa clave: repetir lo mismo que se mandó la devuelve, sin crear otra. */
async function recuperarCreada(api: Creador, previo: NonNullable<AltaOfertaPendiente['valor']>): Promise<Oferta | null> {
  for (const cuerpo of previo.enviados) {
    try {
      return await api.crear(cuerpo, previo.clave)
    } catch (x) {
      if (!esRepetida(x)) throw x
    }
  }
  return null
}

/**
 * Crea la oferta; el reintento de un alta sin respuesta lleva la misma clave. `conOtrosDatos`: ya había entrado, pero
 * con lo que decía antes el formulario, y falta corregirla.
 */
export async function crearOfertaSinRepetir(api: Creador, cuerpo: CuerpoOferta, pendiente: AltaOfertaPendiente): Promise<{ oferta: Oferta; conOtrosDatos: boolean }> {
  const previo = pendiente.valor ?? { clave: crypto.randomUUID(), enviados: [] }
  let oferta: Oferta
  let conOtrosDatos = false
  try {
    oferta = await api.crear(cuerpo, previo.clave)
  } catch (x) {
    if (!esRepetida(x)) {
      if (!esRechazo(x)) pendiente.valor = { ...previo, enviados: [...previo.enviados, sinPin(cuerpo)] }
      throw x
    }
    const creada = await recuperarCreada(api, previo)
    if (creada === null) throw x
    oferta = creada
    conOtrosDatos = true
  }
  pendiente.valor = null
  return { oferta, conOtrosDatos }
}
