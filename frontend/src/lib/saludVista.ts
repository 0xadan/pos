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
  BACKUP_NO_SUBIDO: 'No llegó a Google Drive. Revisalo en Copias de seguridad.',
  BACKUP_NO_CREADO: 'No se pudo armar la copia. Revisalo en Copias de seguridad.',
  RESTAURACION_SIN_PROBAR: 'Es una vez por mes, en otra computadora y con la contraseña de las copias.',
  TURNO_SIN_CERRAR: 'Hasta el cierre no hay copia de seguridad ni facturas automáticas.',
  RELOJ_SIN_CONFIRMAR: 'Si está mal, corregila antes de vender: sale en los tickets y en los informes.',
  HORA_POSTERIOR_EN_TURNO: 'El Cierre Z las cuenta igual. Fijate que la hora de la PC esté bien.',
  PENDIENTE_CAE: 'Se destraban en Facturas.',
  CERTIFICADO_VENCIDO: 'Renovalo en Configuración › Facturación y tope.',
  CERTIFICADO_POR_VENCER: 'Renovalo en Configuración › Facturación y tope.',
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
  const faltaContrasena = a.codigo === 'BACKUP_NO_CREADO' && texto.includes('contraseña')
  const unaTrabada = a.codigo === 'PENDIENTE_CAE' && a.datos.cantidad === 1
  const detalle = faltaContrasena ? 'Cargala en Copias de seguridad.' : unaTrabada ? 'Se destraba en Facturas.' : (DETALLE_POR_CODIGO[a.codigo] ?? '')
  return { aviso: a, titulo, detalle, grupo }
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
