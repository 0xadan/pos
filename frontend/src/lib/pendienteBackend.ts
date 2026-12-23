// Funciones que el lienzo 00f4 muestra y el backend todavía no tiene (decisión del Dueño, 2026-12-20).
// Cada llamada pendiente se marca `// PENDIENTE-BACKEND (ver docs/tareas/BACKEND-PENDIENTE.md)`, no sale a la red
// y devuelve este error; la pantalla lo muestra como un aviso en ámbar.
export const MENSAJE_PENDIENTE_BACKEND = 'Todavía no está disponible.'

export class ErrorPendienteBackend extends Error {
  constructor() {
    super(MENSAJE_PENDIENTE_BACKEND)
    this.name = 'ErrorPendienteBackend'
  }
}
