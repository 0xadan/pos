// Cambios sin guardar en Gestión (auditoría 2026-12-20, guía §9). Una ficha con cambios se anota acá con una función
// que dice si los tiene; cambiar de pantalla, de fila o volver con Esc pregunta antes de perderlos. El enrutado es por
// hash: cuando el hash cambia con cambios pendientes, se vuelve al anterior y se guarda adónde se quería ir hasta que
// el Dueño decide («Seguir editando» o «Salir sin guardar»). La caja no usa esto.

type Consulta = () => boolean

let consultas: Consulta[] = []

export const sinGuardar = $state<{ destino: string | null }>({ destino: null })

/** Anota una ficha; devuelve la función que la saca (al desmontarse). */
export function anotarSinGuardar(consulta: Consulta): () => void {
  consultas.push(consulta)
  return () => {
    consultas = consultas.filter((c) => c !== consulta)
  }
}

export function hayCambiosSinGuardar(): boolean {
  for (const c of consultas) if (c()) return true
  return false
}

let permitido: string | null = null

/**
 * El hash cambió de `anterior` a `nuevo`. true = seguir con la navegación; false = se frenó (hay cambios sin guardar):
 * el que llama repone `anterior` y se muestra la pregunta.
 */
export function alIntentarSalir(anterior: string, nuevo: string): boolean {
  if (nuevo === anterior) return true
  if (permitido === nuevo) {
    permitido = null
    return true
  }
  // Volviendo al hash anterior tras frenar: no es una navegación nueva.
  if (sinGuardar.destino !== null) return true
  if (!hayCambiosSinGuardar()) return true
  sinGuardar.destino = nuevo
  return false
}

/** «Seguir editando». */
export function quedarse(): void {
  sinGuardar.destino = null
}

/** «Salir sin guardar»: devuelve adónde ir. */
export function salirSinGuardar(): string | null {
  const destino = sinGuardar.destino
  sinGuardar.destino = null
  permitido = destino
  return destino
}

/** Tras guardar, la pantalla navega por su cuenta: ese destino no se frena. */
export function permitirSalida(destino: string): void {
  permitido = destino
}
