// Lista de avisos como el lienzo 00f4 (GestAvisosSalud): dos grupos, «Hay que resolver» y «Para tener en cuenta», y cada aviso con
// un título y un renglón de detalle. El backend manda una sola frase (RF-75): acá se parte y se le suma el detalle de siempre.
import type { Aviso } from './saludApi'

export type GrupoAviso = 'resolver' | 'tener-en-cuenta'

export interface AvisoPartido {
  aviso: Aviso
  titulo: string
  detalle: string
  grupo: GrupoAviso
}

const EN_CUENTA = new Set(['DISCO_CASI_LLENO', 'CERTIFICADO_POR_VENCER', 'RESTAURACION_SIN_PROBAR'])

const DETALLE_POR_CODIGO: Record<string, string> = {
  BACKUP_NO_SUBIDO: 'No llegó a Google Drive. Lo arregla el Dueño en Configuración.',
  BACKUP_NO_CREADO: 'No se pudo armar la copia. Lo arregla el Dueño en Configuración.',
  RESTAURACION_SIN_PROBAR: 'Es una vez por mes, en otra computadora y con la contraseña de las copias.',
  TURNO_SIN_CERRAR: 'Hasta el cierre no hay copia de seguridad ni facturas automáticas.',
  RELOJ_SIN_CONFIRMAR: 'Si está mal, corregila antes de vender: sale en los tickets y en los informes.',
  PENDIENTE_CAE: 'Las destraba el Dueño en Facturas pendientes.',
  CERTIFICADO_VENCIDO: 'Lo renueva el Dueño en Configuración › Facturación.',
  CERTIFICADO_POR_VENCER: 'Lo renueva el Dueño en Configuración › Facturación.',
}

/** Parte el texto del backend en título y detalle. Los avisos de pagos a proveedores traen «(Factura …)» entre paréntesis. */
export function partirAviso(a: Aviso): AvisoPartido {
  const grupo: GrupoAviso = EN_CUENTA.has(a.codigo) ? 'tener-en-cuenta' : 'resolver'
  const texto = a.texto.trim()
  if (a.codigo === 'DISCO_CASI_LLENO') {
    const libre = /\(([^)]*?)\s+libre\)/.exec(texto)?.[1]
    return { aviso: a, titulo: 'Queda poco espacio en el disco.', detalle: `${libre ? `Libre: ${libre}. ` : ''}Conviene borrar archivos viejos de la computadora.`, grupo }
  }
  const paren = /^(.*?)\s*\(([^)]*)\)\.?$/.exec(texto)
  if (paren) {
    const titulo = paren[1].endsWith('.') ? paren[1] : `${paren[1]}.`
    return { aviso: a, titulo, detalle: `${paren[2]}. Está en la agenda de pagos.`, grupo }
  }
  const titulo = texto.endsWith('.') ? texto : `${texto}.`
  return { aviso: a, titulo, detalle: DETALLE_POR_CODIGO[a.codigo] ?? '', grupo }
}

/** Los dos grupos, en orden, sin los vacíos. */
export function agruparAvisos(avisos: readonly Aviso[]): { grupo: GrupoAviso; titulo: string; avisos: AvisoPartido[] }[] {
  // En «Cómo está el sistema» (Z-Salud) lo grave se resuelve y lo demás se tiene en cuenta.
  const partidos = avisos.map((a): AvisoPartido => ({ ...partirAviso(a), grupo: a.nivel === 'grave' ? 'resolver' : 'tener-en-cuenta' }))
  return [
    { grupo: 'resolver' as const, titulo: 'Hay que resolver', avisos: partidos.filter((p) => p.grupo === 'resolver') },
    { grupo: 'tener-en-cuenta' as const, titulo: 'Para tener en cuenta', avisos: partidos.filter((p) => p.grupo === 'tener-en-cuenta') },
  ].filter((g) => g.avisos.length > 0)
}
