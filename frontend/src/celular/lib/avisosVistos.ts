// RF-75: los avisos ya abiertos pasan a «Vistos». No hay ruta para eso: queda en el celular, como una huella del texto
// (un aviso puede nombrar a alguien).
import type { Aviso } from '../../lib/saludApi'

export const CLAVE_AVISOS_VISTOS = 'pos.celular.avisos_vistos'

type Almacen = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>

function huella(a: Aviso): string {
  let h = 2166136261
  for (const c of a.texto) h = Math.imul(h ^ c.codePointAt(0)!, 16777619)
  return `${a.codigo}:${(h >>> 0).toString(36)}`
}

export function separarAvisos(avisos: Aviso[], almacen: Almacen): { sinVer: Aviso[]; vistos: Aviso[] } {
  let guardado: unknown = []
  try {
    guardado = JSON.parse(almacen.getItem(CLAVE_AVISOS_VISTOS) ?? '[]')
  } catch {
    // como si no hubiera ninguno visto
  }
  const ya = new Set(Array.isArray(guardado) ? guardado : [])
  return { sinVer: avisos.filter((a) => !ya.has(huella(a))), vistos: avisos.filter((a) => ya.has(huella(a))) }
}

export function marcarVistos(avisos: Aviso[], almacen: Almacen): void {
  almacen.setItem(CLAVE_AVISOS_VISTOS, JSON.stringify(avisos.map(huella)))
}
