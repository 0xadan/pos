// La clave_solicitud es la misma mientras no se sepa si el pedido entró (RF-23).
export function crearSolicitud(nuevaClave: () => string) {
  let actual: { huella: string; clave: string } | null = null
  return {
    clave(datos: object): string {
      const huella = JSON.stringify(datos)
      if (actual === null || actual.huella !== huella) actual = { huella, clave: nuevaClave() }
      return actual.clave
    },
    cerrar(): void {
      actual = null
    },
  }
}
