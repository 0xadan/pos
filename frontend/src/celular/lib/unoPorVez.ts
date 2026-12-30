// Un pedido por vez: el segundo toque no hace nada y la respuesta que llega después de anular se descarta.
export function crearUnoPorVez() {
  let turno = 0
  let ocupado = false
  return {
    async correr<T>(pedir: () => Promise<T>, aplicar: (r: T) => void, fallar: (e: unknown) => void): Promise<void> {
      if (ocupado) return
      ocupado = true
      const mio = ++turno
      try {
        const r = await pedir()
        if (mio === turno) aplicar(r)
      } catch (e) {
        if (mio === turno) fallar(e)
      } finally {
        if (mio === turno) ocupado = false
      }
    },
    anular(): void {
      turno++
      ocupado = false
    },
  }
}
