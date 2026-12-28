/** Un buscador que pide recién cuando se deja de escribir. */
export function conDemora(f: () => void, ms: number): { pedir(): void; ya(): void; cancelar(): void } {
  let espera: ReturnType<typeof setTimeout> | undefined
  const cancelar = (): void => {
    clearTimeout(espera)
    espera = undefined
  }
  const correr = (): void => {
    cancelar()
    f()
  }
  return {
    pedir() {
      cancelar()
      espera = setTimeout(correr, ms)
    },
    /** Lo pendiente, ahora (Enter antes de que venza). */
    ya() {
      if (espera !== undefined) correr()
    },
    cancelar,
  }
}
