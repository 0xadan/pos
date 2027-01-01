// Qué cartel sale desde el celular (RF-16, HU-09). Solo la impresora de la caja: la hoja A4 es un PDF y queda en la PC.
import { ErrorApi } from '../../lib/api'
import type { Cartel, ClienteCarteles, Partes } from '../../lib/cartelesApi'
import { admiteSubidos, esEpson, galeria, mediosDisponibles, modeloInicial, modelosDe, type Almacen, type Medio, type OpcionModelo } from '../../lib/cartelesModelos'
import { idSubido, subidoDe } from '../../lib/cartelModelo'
import { diaMesDeFecha } from '../../lib/fechaAR'
import { fechaEnAR } from '../../lib/periodo'

export const SOLO_A4 = 'Solo en hoja A4: se imprime desde la PC.'

/** Mostrador si sirve; si no, el primero de la impresora. null: la oferta solo sale en A4. */
export function medioDe(p: Partes): Medio | null {
  const epson = mediosDisponibles(p).filter(esEpson)
  return epson.includes('mostrador') ? 'mostrador' : (epson[0] ?? null)
}

export function opcionesDe(p: Partes, subidos: ReadonlyArray<{ id: number; nombre: string }>): OpcionModelo[] {
  const medio = medioDe(p)
  if (medio === null) return []
  return [...galeria(p, medio), ...(admiteSubidos(p) ? subidos.map((m) => ({ id: idSubido(m.id), nombre: m.nombre })) : [])]
}

/** El elegido si le sirve a esa oferta; si no, el que le toca siempre (como en la PC). */
export function modeloPara(p: Partes, elegido: string | null, subidos: readonly number[], almacen?: Almacen | null): string | null {
  const medio = medioDe(p)
  if (medio === null) return null
  if (elegido !== null) {
    const n = subidoDe(elegido)
    if (n !== null ? admiteSubidos(p) && subidos.includes(n) :modelosDe(p, medio).includes(elegido)) return elegido
  }
  return modeloInicial(p, medio, almacen, subidos)
}

export function vigenciaDe(p: Partes): string {
  return p.vigencia.solo_hoy ? 'Solo hoy' : `Hasta el ${diaMesDeFecha(fechaEnAR(new Date(p.vigencia.hasta)))}`
}

export const textoImprimir = (n: number): string => (n === 1 ? 'Imprimir 1 cartel' : `Imprimir ${n} carteles`)

/** Lo que se cortó (oferta y versión → último impreso de antes). Vive fuera de la pantalla de Carteles. */
const CORTADOS = new Map<string, number>()

/** Tras un corte se consulta antes de repetir (ajuste 11): el cartel pudo haber salido o quedado en la cola. */
export function crearImpresionCarteles(carteles: Pick<ClienteCarteles, 'imprimir' | 'cola' | 'reintentar'>, cortados = CORTADOS) {
  /** El último impreso que se conoce: uno posterior de la misma oferta es el que se había cortado. */
  let ultimo: number | null = null
  const ver = (id: number) => (ultimo = Math.max(ultimo ?? 0, id))

  async function impresas(): Promise<Cartel[]> {
    const lista = await carteles.cola('IMPRESA')
    if (ultimo === null) ultimo = Math.max(0, ...lista.map((c) => c.id))
    return lista
  }

  return {
    async imprimir(...[png, o]: Parameters<ClienteCarteles['imprimir']>): Promise<Cartel> {
      const clave = `${o.ofertaId}:${o.version}`
      // Antes del primero hay que saber hasta dónde se imprimió; sin respuesta no se manda nada.
      if (ultimo === null) await impresas()
      const desde = cortados.get(clave)
      if (desde !== undefined) {
        const delCartel = (c: Cartel) => c.oferta_id === o.ofertaId && c.version === o.version
        // Primero la cola: el que se imprima entre las dos consultas aparece en la segunda.
        const enCola = (await carteles.cola()).find(delCartel)
        if (enCola) return enCola
        const ya = (await impresas()).find((c) => c.id > desde && delCartel(c))
        if (ya) {
          cortados.delete(clave)
          ver(ya.id)
          return ya
        }
      }
      try {
        const c = await carteles.imprimir(png, o)
        cortados.delete(clave)
        ver(c.id)
        return c
      } catch (e) {
        if (!(e instanceof ErrorApi) || e.codigo === 'sin_conexion') cortados.set(clave, desde ?? ultimo!)
        throw e
      }
    },
    /** null: ya no está en la cola (salió o lo descartaron): no se manda. */
    async reintentar(id: number): Promise<Cartel | null> {
      if (!(await carteles.cola()).some((c) => c.id === id)) return null
      return carteles.reintentar(id)
    },
  }
}
