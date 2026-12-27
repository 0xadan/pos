// Lo que se sube desde la pantalla de mercadería se controla antes de leerlo, con los mismos topes y textos del
// backend (como la boleta y la lista de corredor). null = sirve.

type Archivo = { name: string; type: string; size: number }

const FOTO_INVALIDA = 'La imagen no se pudo leer. Usá una foto JPG o PNG.'
const FOTO_PESADA = 'La foto pesa más de 5 MB. Elegí una más liviana.'
const MODELO_INVALIDO = 'Este archivo no es un modelo. Tiene que ser un archivo SVG.'
const MODELO_PESADO = 'El archivo es muy pesado. Puede pesar hasta 256 KB.'

export function validarFotoProducto(f: { type: string; size: number }): string | null {
  if ((f.type !== 'image/jpeg' && f.type !== 'image/png') || f.size === 0) return FOTO_INVALIDA
  return f.size > 5 * 1024 * 1024 ? FOTO_PESADA : null
}

export function validarModeloSVG(f: Archivo): string | null {
  if (f.type !== 'image/svg+xml' && !/\.svg$/i.test(f.name)) return MODELO_INVALIDO
  return f.size > 256 * 1024 ? MODELO_PESADO : null
}

/** `maxBytes`: el tope configurado en el servidor; null si no se pudo saber (decide él). */
export function validarCsvImportar(f: Archivo, maxBytes: number | null): string | null {
  if (!/\.(csv|txt)$/i.test(f.name) && !f.type.startsWith('text/')) return 'Ese archivo no es un CSV. Exportalo como CSV y volvé a elegirlo.'
  if (maxBytes === null || f.size <= maxBytes) return null
  return `El archivo supera el tamaño máximo permitido (${Math.round(maxBytes / (1024 * 1024))} MiB).`
}
