// Enrutado por hash sin librería: '#/' (inicio), '#/prueba-ram' y
// '#/prueba-teclas' (pantallas de prueba de T-PC1-08; T-PC1-26 decide si se
// ocultan). Cambiar el hash no recarga la página. T-PC1-08 (b).

export type Ruta = 'inicio' | 'clientes' | 'productos' | 'compras' | 'configuracion' | 'cobros-recibidos' | 'facturacion-pendiente' | 'prueba-ram' | 'prueba-teclas'

export function rutaDe(hash: string): Ruta {
  switch (hash) {
    case '#/clientes':
      return 'clientes'
    case '#/productos':
      return 'productos'
    case '#/compras':
      return 'compras'
    case '#/configuracion':
      return 'configuracion'
    case '#/cobros-recibidos':
      return 'cobros-recibidos'
    case '#/facturacion-pendiente':
      return 'facturacion-pendiente'
    case '#/prueba-ram':
      return 'prueba-ram'
    case '#/prueba-teclas':
      return 'prueba-teclas'
    default:
      return 'inicio'
  }
}

export const ruta = $state<{ actual: Ruta }>({ actual: rutaDe(location.hash) })

/** Sigue los cambios del hash; devuelve la función que deja de seguirlos. */
export function seguirRuta(): () => void {
  const alCambiar = () => {
    ruta.actual = rutaDe(location.hash)
  }
  alCambiar()
  window.addEventListener('hashchange', alCambiar)
  return () => window.removeEventListener('hashchange', alCambiar)
}
