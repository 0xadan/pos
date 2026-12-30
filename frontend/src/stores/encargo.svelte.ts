// El cliente de la compra encargada en la PC (RF-78): uno solo, para no perder la clave de un envío sin respuesta.
import { crearClienteEncargo } from '../lib/encargo'
import { api } from './sesion.svelte'

export const clienteEncargo = crearClienteEncargo(api)
