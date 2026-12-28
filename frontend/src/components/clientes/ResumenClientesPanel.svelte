<script lang="ts">
  // Las tres tarjetas de arriba de Clientes (L-Clientes; solo el Dueño): «Te deben en total», «Pasaron su límite» y
  // «Vencidos hoy» (a quién avisarle que está vencido). Se suman en pantalla sobre lo que trae la API (RF-86).
  import type { Cliente } from '../../lib/clientesApi'
  import { resumenDeuda } from '../../lib/clientesVista'
  import { formatearPantalla } from '../../lib/dinero'
  import Estado from '../base/Estado.svelte'
  import TarjetaNumero from '../base/TarjetaNumero.svelte'

  let { activos }: { activos: readonly Cliente[] } = $props()

  const deuda = $derived(resumenDeuda(activos))
  const vencidos = $derived(activos.filter((c) => c.activo && (c.antiguedad?.vencidoCentavos ?? 0) > 0).length)
  const plural = (n: number): string => (n === 1 ? '1 cliente' : `${n} clientes`)
</script>

<div class="grid shrink-0 grid-cols-3 gap-3" data-testid="resumen-clientes-tarjetas">
  <TarjetaNumero rotulo="Te deben en total" valor={formatearPantalla(deuda.deudaCentavos)} testid="resumen-deuda">
    <span class="text-detalle font-semibold text-tinta-suave" data-testid="resumen-con-deuda">{plural(deuda.conDeuda)}</span>
  </TarjetaNumero>
  <TarjetaNumero rotulo="Pasaron el límite" valor={String(deuda.pasaron)} testid="resumen-pasaron" />
  <TarjetaNumero rotulo="Vencidos hoy" valor={String(vencidos)} testid="resumen-hoy">
    {#if vencidos > 0}
      <Estado tono="atencion" texto={vencidos === 1 ? 'avisarle' : 'avisarles'} />
    {/if}
  </TarjetaNumero>
</div>
