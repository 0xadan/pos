/** Al volver a la app se lee de nuevo. Devuelve cómo dejar de hacerlo. */
export function alVolver(documento: Document, leer: () => void): () => void {
  const f = (): void => {
    if (documento.visibilityState === 'visible') leer()
  }
  documento.addEventListener('visibilitychange', f)
  return () => documento.removeEventListener('visibilitychange', f)
}
