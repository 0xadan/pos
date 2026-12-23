// Descarga de un archivo del backend (paquete del contador, planillas CSV): se baja con `fetch` para saber si
// funcionó y recién después se guarda con un `<a download>` temporal. Un enlace con `download` no avisa si falla,
// por eso «✓ Descargado» solo se muestra con esto. El nombre lo pone el backend (Content-Disposition).
import { ErrorApi, MENSAJE_GENERICO } from './api'

/** «attachment; filename="paquete-contador-2026-11.zip"» → el nombre; sin encabezado, `porDefecto`. */
function nombreDe(res: Response, porDefecto: string): string {
  const cd = res.headers.get('Content-Disposition') ?? ''
  const m = /filename\*?=(?:UTF-8'')?"?([^";]+)"?/i.exec(cd)
  if (!m) return porDefecto
  try {
    return decodeURIComponent(m[1].trim())
  } catch {
    return m[1].trim()
  }
}

/** Baja el archivo. Sin red o con una respuesta que no es 2xx tira `ErrorApi`. */
export async function descargarArchivo(f: typeof fetch, url: string, nombrePorDefecto: string): Promise<{ blob: Blob; nombre: string }> {
  let res: Response
  try {
    res = await f(url, { method: 'GET', credentials: 'same-origin' })
  } catch {
    throw new ErrorApi('sin_conexion', MENSAJE_GENERICO, 0)
  }
  if (!res.ok) {
    let codigo = 'error'
    let mensaje = MENSAJE_GENERICO
    try {
      const cuerpo = (await res.json()) as { error?: { codigo?: unknown; mensaje?: unknown } }
      if (typeof cuerpo?.error?.codigo === 'string' && cuerpo.error.codigo) codigo = cuerpo.error.codigo
      if (typeof cuerpo?.error?.mensaje === 'string' && cuerpo.error.mensaje) mensaje = cuerpo.error.mensaje
    } catch {
      // cuerpo que no es JSON: queda el genérico
    }
    throw new ErrorApi(codigo, mensaje, res.status)
  }
  const blob = await res.blob()
  return { blob, nombre: nombreDe(res, nombrePorDefecto) }
}

/** Guarda el archivo ya bajado con el nombre dado (enlace temporal con `download`). */
export function guardarArchivo(blob: Blob, nombre: string): void {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = nombre
  document.body.appendChild(a)
  a.click()
  a.remove()
  URL.revokeObjectURL(url)
}
