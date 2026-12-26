// IVA del costo y grupo de precio del alta rápida (lienzo C-Producto-nuevo-Dueno; ADR 0086). Los elige
// ModalProductoRapido y los lee entradaCaja al crear: viajan en el mismo pedido, sin pasar por CajaPC.
function crearProductoRapidoExtras() {
  let ivaPb = $state(0)
  let grupoId = $state<number | null>(null)
  let confirmarDiferencia = $state(false)
  return {
    get ivaPb(): number {
      return ivaPb
    },
    set ivaPb(v: number) {
      ivaPb = v
    },
    get grupoId(): number | null {
      return grupoId
    },
    set grupoId(v: number | null) {
      grupoId = v
      confirmarDiferencia = false
    },
    get confirmarDiferencia(): boolean {
      return confirmarDiferencia
    },
    set confirmarDiferencia(v: boolean) {
      confirmarDiferencia = v
    },
    /** Campos extra del pedido; sin costo escrito no viaja el IVA (el backend daría 400). */
    pedido(costoCentavos: number): { ivaPb?: number; grupoPrecioId?: number; confirmarDiferencia?: boolean } {
      return {
        ...(ivaPb > 0 && costoCentavos > 0 ? { ivaPb } : {}),
        ...(grupoId === null ? {} : { grupoPrecioId: grupoId, ...(confirmarDiferencia ? { confirmarDiferencia: true } : {}) }),
      }
    },
    limpiar(): void {
      ivaPb = 0
      grupoId = null
      confirmarDiferencia = false
    },
  }
}

export const productoRapidoExtras = crearProductoRapidoExtras()
