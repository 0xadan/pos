/** La foto como `data:`, para mostrarla sin volver a pedirla. */
export function vistaDeFoto(foto: Blob): Promise<string> {
  return new Promise((listo, falla) => {
    const lector = new FileReader()
    lector.onload = () => (typeof lector.result === 'string' ? listo(lector.result) : falla(new Error('foto ilegible')))
    lector.onerror = () => falla(lector.error ?? new Error('foto ilegible'))
    lector.readAsDataURL(foto)
  })
}
