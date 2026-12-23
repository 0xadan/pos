// Funciones que el lienzo dibuja y el backend todavía no tiene (docs/tareas/BACKEND-PENDIENTE.md). Cada control se dibuja
// solo si su bandera es true: al llegar el backend se pasa a true y se vuelve a ver. Los componentes y los stubs de lib
// siguen escritos; acá solo se decide si se muestran.
export const PENDIENTE = {
  /** Etiquetas: modelos de fábrica (elegir, «Probar» e imprimir). */
  etiquetasModelosFabrica: false,
  /** Cartel «Fiestas»: «Probar». */
  cartelFiestasProbar: false,
  /** Configuración › Usuarios: «Permisos». */
  usuariosPermisos: true,
} as const
