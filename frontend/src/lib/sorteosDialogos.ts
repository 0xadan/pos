// Las ventanas del sorteo y su PIN (RF-100, RN-21, RN-32, CP-141, CP-142, CP-149). Láminas P-Sorteo-{elegir-*,
// suspender,reanudar,retirar,reimprimir-pin,cajero-cupon-gratis-pin}. Puro, sin DOM.
import { ErrorApi, mensajeError } from './api'
import { conIntentos } from './dispositivosApi'
import { diaMesDeFecha, fechaEnAR } from './fechaAR'
import type { Cupon, FichaSorteo } from './sorteosApi'
import { numeroCupon, numeroDeTicket, textoTicket, type Renglon } from './sorteosVista'
import { errorPinDe, esErrorDePin } from './ventanaPin'

export type AccionSorteo = 'guardar' | 'suspender' | 'reanudar' | 'elegir' | 'elegirOtro' | 'retirar' | 'reimprimir' | 'cuponGratis'

/** ¿Se ve el campo del PIN? Elegir el ganador lo pide siempre, también con el Dueño verificado. */
export function pidePinSorteo(
  accion: AccionSorteo,
  { directo, hayGanador = false, gratisHoy = 0, gratisTope = 0 }: { directo: boolean; hayGanador?: boolean; gratisHoy?: number; gratisTope?: number },
): boolean {
  if (accion === 'elegir' || accion === 'elegirOtro') return true
  if (accion === 'retirar' || directo) return false
  if (accion === 'reimprimir') return hayGanador
  if (accion === 'cuponGratis') return gratisHoy >= gratisTope
  return true
}

export interface Dialogo {
  titulo: string
  filas: Renglon[]
  texto: string
  /** El tramo de `texto` que va en negrita. */
  resaltar?: string
  /** null: esa ventana no pide PIN. */
  lineaPin: string | null
  boton: string
  volver: 'Volver'
}

const LINEA_PIN = 'Pide el PIN del Dueño y queda registrado.'
const NO_SE_REPITE = 'no se puede volver a sortear'

function ventana(d: Pick<Dialogo, 'titulo' | 'boton'> & Partial<Dialogo>): Dialogo {
  return { filas: [], texto: '', lineaPin: LINEA_PIN, volver: 'Volver', ...d }
}

const entregados = (f: FichaSorteo): number => f.enJuego + f.anulados

function filasConteo(f: FichaSorteo): Renglon[] {
  return [
    { rotulo: 'Números entregados', valor: String(entregados(f)) },
    { rotulo: 'De cupones gratis', valor: String(f.gratis) },
    { rotulo: 'Anulados', valor: String(f.anulados) },
  ]
}

export function dialogoElegir(f: FichaSorteo): Dialogo {
  return ventana({
    titulo: `Elegir el ganador de «${f.nombre}»`,
    filas: [...filasConteo(f), { rotulo: 'Entran al sorteo', valor: String(f.enJuego) }],
    texto: `El ganador queda guardado y ${NO_SE_REPITE}.`,
    resaltar: NO_SE_REPITE,
    boton: 'Elegir el ganador',
  })
}

/** Día «AAAA-MM-DD» más tantos días. */
export function sumarDias(fecha: string, dias: number): string {
  const d = new Date(Date.UTC(Number(fecha.slice(0, 4)), Number(fecha.slice(5, 7)) - 1, Number(fecha.slice(8, 10)) + dias))
  return d.toISOString().slice(0, 10)
}

export function dialogoElegirOtro(f: FichaSorteo, hoy: string = fechaEnAR(new Date())): Dialogo {
  const ganaron = [
    ...(f.resultado === null ? [] : [{ numero: f.resultado.numero, anulado: f.resultado.anuladoEn !== null }]),
    ...f.anteriores.map((a) => ({ numero: a.numero, anulado: a.motivo === 'ANULADO' })),
  ]
  const vigente = ganaron.slice(0, f.resultado === null ? 0 : 1)
  // Los anulados ya no están en juego: solo se restan los que ganaron y siguen válidos.
  const entran = f.enJuego - ganaron.filter((g) => !g.anulado).length
  const hasta = diaMesDeFecha(sumarDias(hoy, f.plazoDias ?? 0))
  return ventana({
    titulo: `Elegir otro ganador de «${f.nombre}»`,
    filas: [
      ...filasConteo(f),
      ...vigente.map((g) => ({ rotulo: g.anulado ? 'Ya ganó y quedó anulado' : 'Ya ganó y no lo retiró', valor: numeroCupon(g.numero) })),
      { rotulo: 'Entran al sorteo', valor: String(entran) },
    ],
    texto: `El nuevo ganador tiene hasta el ${hasta} para retirar. Queda guardado y ${NO_SE_REPITE}.`,
    resaltar: NO_SE_REPITE,
    boton: 'Elegir otro ganador',
  })
}

export function dialogoSuspender(f: FichaSorteo): Dialogo {
  const n = entregados(f)
  const resaltar = n === 0 ? undefined : n === 1 ? '1 entregado se conserva' : `${n} entregados se conservan`
  const quedan = n === 0 ? '' : n === 1 ? ` El ${resaltar}.` : ` Los ${resaltar}.`
  const dia = f.hasta === null ? '' : diaMesDeFecha(f.hasta)
  const hasta = dia === '' ? '' : n === 0 ? ` Lo podés reanudar hasta el ${dia}.` : ` Lo podés reanudar; después del ${dia}, solo para sortear.`
  return ventana({
    titulo: `Suspender «${f.nombre}»`,
    texto: `Deja de entregar números.${quedan}${hasta}`,
    resaltar,
    boton: 'Suspender el sorteo',
  })
}

export function errorMotivo(motivo: string): string | null {
  return motivo.trim() === '' ? 'Escribí el motivo.' : null
}

export function dialogoReanudar(f: FichaSorteo, hoy: string): Dialogo {
  if (f.hasta !== null && hoy > f.hasta) {
    const sinNuevos = 'No entrega números nuevos'
    return ventana({
      titulo: `Reanudar «${f.nombre}»`,
      texto: `Vas a poder elegir el ganador. ${sinNuevos}: las compras terminaron el ${diaMesDeFecha(f.hasta)}.`,
      resaltar: sinNuevos,
      boton: 'Reanudar el sorteo',
    })
  }
  const resaltar = f.hasta === null ? undefined : `hasta el ${diaMesDeFecha(f.hasta)}`
  return ventana({
    titulo: `Reanudar «${f.nombre}»`,
    texto: `Vuelve a entregar números ${resaltar ?? ''}. Las ventas de estos días no suman.`,
    resaltar,
    boton: 'Reanudar el sorteo',
  })
}

export function dialogoRetirar(f: FichaSorteo): Dialogo {
  const r = f.resultado
  const n = f.premio.length
  const salen = n === 1 ? 'El producto del premio sale' : `Los ${n} productos del premio salen`
  return ventana({
    titulo: 'Marcar el premio como retirado',
    filas:
      r === null
        ? []
        : [
            { rotulo: 'Número ganador', valor: numeroCupon(r.numero) },
            { rotulo: 'Ticket', valor: textoTicket(r.numeroTicket, r.ventaEn, r.ventaTotalCentavos) },
          ],
    texto: `Mirá que el cupón tenga ese número. ${salen} del stock y no se puede deshacer.`,
    resaltar: 'no se puede deshacer',
    lineaPin: null,
    boton: 'Marcar como retirado',
  })
}

/** «0205», «0203 y 0204», «0212, 0213 y 0214». */
function enLista(numeros: readonly string[]): string {
  return numeros.length < 2 ? (numeros[0] ?? '') : `${numeros.slice(0, -1).join(', ')} y ${numeros[numeros.length - 1]}`
}

export function dialogoReimprimir(c: Cupon, { hayGanador }: { hayGanador: boolean }): Dialogo {
  const validos = c.numeros.filter((n) => !n.anulado).map((n) => numeroCupon(n.numero))
  const resaltar = enLista(validos)
  const deQue = c.numeroTicket === null ? 'cupón gratis' : `cupón del ticket ${numeroDeTicket(c.numeroTicket)}`
  return ventana({
    titulo: `Reimprimir el ${deQue}`,
    texto: `Sale con «REIMPRESIÓN» y ${validos.length === 1 ? 'el número' : 'los números'} ${resaltar}.`,
    resaltar,
    lineaPin: hayGanador ? 'Después del sorteo pide el PIN del Dueño y queda registrado.' : null,
    boton: 'Reimprimir',
  })
}

export function dialogoCuponGratis({ gratisHoy }: { gratisHoy: number; gratisTope: number }): Dialogo {
  return ventana({
    titulo: 'Imprimir un cupón gratis',
    lineaPin: `Hoy ya salieron ${gratisHoy} cupones gratis: ingresá el PIN del Dueño.`,
    boton: 'Imprimir el cupón',
  })
}

export type ResultadoDialogo = { tipo: 'pin'; mensaje: string; bloqueado?: boolean } | { tipo: 'cerrar'; mensaje: string } | { tipo: 'error'; mensaje: string }

export function resultadoDialogo(original: unknown): ResultadoDialogo {
  // El servidor dice «PIN incorrecto.» y cuántos intentos quedan: la frase es la de las otras ventanas.
  const e = conIntentos(original)
  if (e instanceof ErrorApi) {
    if (esErrorDePin(e.codigo)) {
      const p = errorPinDe(e.codigo, e.message)
      return { tipo: 'pin', mensaje: p.errorPin, ...(p.bloqueado ? { bloqueado: true } : {}) }
    }
    if (e.codigo === 'ya_hay_ganador') return { tipo: 'cerrar', mensaje: e.message }
  }
  return { tipo: 'error', mensaje: mensajeError(e) }
}

/** No se sabe si el pedido llegó: se repite con la misma clave, nunca con otra. */
export function respuestaPerdida(e: unknown): boolean {
  return !(e instanceof ErrorApi) || e.codigo === 'sin_conexion' || e.estado >= 500 || e.codigo === 'error_interno'
}
