// Los cobros de la app: uno solo mientras viva, así un cobro sin respuesta no se olvida al cambiar de pantalla.
// Los dos usan el almacén que falla si no puede guardar: sin anotar el cobro en el teléfono, no se cobra.
import { crearAlmacenes } from '../lib/almacenCelular'
import type { ApiCelular } from '../lib/apiCelular'
import { crearVentaPendiente } from '../lib/ventaPendiente'
import { crearDeuda } from './deuda.svelte'
import { crearVenta } from './venta.svelte'

export function crearCobrosApp(api: Pick<ApiCelular, 'pedir'>, donde?: Parameters<typeof crearAlmacenes>[0]) {
  const { almacen, almacenDeCobro } = crearAlmacenes(donde)
  return {
    almacen,
    venta: crearVenta({ api, pendiente: crearVentaPendiente({ api, almacen: almacenDeCobro }) }),
    deuda: crearDeuda({ api, almacen: almacenDeCobro, nuevaClave: () => crypto.randomUUID() }),
  }
}
