// El cliente de lo recibido con el celular, en la PC (RF-98).
import { crearClienteRecepcion } from '../lib/recepcion'
import { api } from './sesion.svelte'

export const clienteRecepcion = crearClienteRecepcion(api)
