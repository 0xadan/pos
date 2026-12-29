// El código para vincular (RF-23): llega en el enlace del QR («/#vincular=123456») o se escribe.

const PREFIJO = '#vincular='

/** Lee el código del enlace y lo borra de la barra de direcciones antes de devolverlo. */
export function tomarCodigo(
  ubicacion: { hash: string; pathname: string; search: string },
  historial: { replaceState(datos: unknown, titulo: string, url: string): void },
): string | null {
  if (!ubicacion.hash.startsWith(PREFIJO)) return null
  const codigo = ubicacion.hash.slice(PREFIJO.length)
  historial.replaceState(null, '', ubicacion.pathname + ubicacion.search)
  return /^\d{6}$/.test(codigo) ? codigo : null
}

export function limpiarCodigo(texto: string): string {
  return texto.replace(/\D/g, '').slice(0, 6)
}

/** «482913» se muestra «482 913», como en la PC. */
export function codigoVisible(texto: string): string {
  const c = limpiarCodigo(texto)
  return c.length > 3 ? `${c.slice(0, 3)} ${c.slice(3)}` : c
}

export function puedeVincular(codigo: string, nombre: string): boolean {
  return limpiarCodigo(codigo).length === 6 && nombre.trim() !== ''
}
