// Lo anotado para el pedido (RF-18, CP-87): se anota y se quita en Reposición (propuesta 0147).
import { crearClienteFaltantes } from '../lib/faltantesApi'
import { api } from './sesion.svelte'

export const clienteFaltantes = crearClienteFaltantes(api)
