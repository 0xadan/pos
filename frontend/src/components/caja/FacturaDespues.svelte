<script lang="ts">
  // Cómo va la factura de la venta recién cobrada en efectivo o fiado con la factura pedida (RF-55; U-052): el mismo
  // renglón «Factura C» de «Después de cobrar» con un pago digital. No toma el foco (RN-15).
  import { onMount } from 'svelte'
  import { crearClienteComprobantes, type ComprobanteVenta } from '../../lib/comprobantesApi'
  import { seguirFactura } from '../../lib/seguirFactura'
  import { estadoFacturaDespues } from '../../lib/ultimaVenta'
  import { api } from '../../stores/sesion.svelte'
  import Estado from '../base/Estado.svelte'

  let { ventaId, imprime = true }: { ventaId: number; imprime?: boolean } = $props()

  const cliente = crearClienteComprobantes(api)
  let factura = $state<ComprobanteVenta | null>(null)
  let terminado = $state(false)
  const estado = $derived(estadoFacturaDespues(factura, terminado, imprime))

  onMount(() =>
    seguirFactura((id) => cliente.listar(id), ventaId, (f, fin) => {
      factura = f
      terminado = fin
    }),
  )
</script>

<span class="flex items-center gap-2 text-control" data-testid="ultima-venta-factura">
  <span class="font-bold">Factura C</span>
  <Estado tono={estado.tono} texto={estado.texto} />
</span>
