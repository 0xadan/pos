<script lang="ts">
  // Cómo van las facturas de la venta recién cobrada (RF-55; U-052): el renglón «Factura» de «Después de cobrar», uno por
  // cada parte digital si se pagó con varios medios. Si una no salió, «Ir a Facturas». No toma el foco (RN-15).
  import { onMount } from 'svelte'
  import { crearClienteComprobantes, type ComprobanteVenta } from '../../lib/comprobantesApi'
  import { hrefGestion } from '../../lib/gestion'
  import { seguirFactura, seguirFacturas } from '../../lib/seguirFactura'
  import { estadoFacturaDespues, filasFactura, type FilaFactura, type MedioDeLaVenta } from '../../lib/ultimaVenta'
  import { irA } from '../../stores/ruta.svelte'
  import { api } from '../../stores/sesion.svelte'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'

  let { ventaId, imprime = true, partes }: { ventaId: number; imprime?: boolean; partes?: MedioDeLaVenta[] } = $props()

  const cliente = crearClienteComprobantes(api)
  let vistas = $state.raw<FilaFactura<ComprobanteVenta>[] | null>(null)
  let terminado = $state(false)
  const filas = $derived(vistas ?? (partes ? filasFactura<ComprobanteVenta>([], partes) : [{ etiqueta: '', factura: null }]))
  const estados = $derived(filas.map((f) => ({ etiqueta: f.etiqueta, ...estadoFacturaDespues(f.factura, terminado, imprime) })))
  const irAFacturas = $derived(estados.some((e) => e.tono === 'error' || e.tono === 'atencion'))

  onMount(() => {
    const listar = (id: number) => cliente.listar(id)
    if (partes) {
      return seguirFacturas(listar, ventaId, partes, (f, fin) => {
        vistas = f
        terminado = fin
      })
    }
    return seguirFactura(listar, ventaId, (factura, fin) => {
      vistas = [{ etiqueta: '', factura }]
      terminado = fin
    })
  })
</script>

<div class="flex flex-col items-center gap-1" data-testid="ultima-venta-factura">
  {#each estados as e, i (i)}
    <span class="flex items-center gap-2 text-control">
      <span class="font-bold">{e.etiqueta || 'Factura'}</span>
      <Estado tono={e.tono} texto={e.texto} />
    </span>
  {/each}
  {#if irAFacturas}
    <Boton tamano="chico" sinFoco data-testid="ir-a-facturas" onclick={() => irA(hrefGestion('facturacion-pendiente'))}>Ir a Facturas</Boton>
  {/if}
</div>
