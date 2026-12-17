// Plantillas de la pieza según la cantidad de productos (RF-57, diseno.md decisión 4). Las que no aplican se ven
// deshabilitadas, no se ocultan.
export type Plantilla = 'unica' | 'combo' | 'grilla' | 'finde'

export interface OpcionPlantilla {
  id: Plantilla
  nombre: string
  habilitada: boolean
}

export function plantillasDisponibles(nItems: number): OpcionPlantilla[] {
  const uno = nItems <= 1
  return [
    { id: 'unica', nombre: 'Oferta única', habilitada: uno },
    { id: 'combo', nombre: 'Combo', habilitada: !uno },
    { id: 'grilla', nombre: 'Grilla', habilitada: !uno },
    { id: 'finde', nombre: 'Fin de semana', habilitada: true },
  ]
}

export function plantillaInicial(nItems: number): Plantilla {
  return nItems <= 1 ? 'unica' : 'combo'
}
