// Qué cobros recibidos se facturan si se cierra ahora (RF-81, ADR 0114): uno solo para la columna de la caja y la
// pantalla, así pasar de una a otra tampoco apila pedidos.
import { crearSeguidorAlCierre, idsQueSeFacturanAlCierre } from '../lib/cierreCobros'
import { api } from './sesion.svelte'

export const cobrosAlCierre = crearSeguidorAlCierre(() => idsQueSeFacturanAlCierre(api))
