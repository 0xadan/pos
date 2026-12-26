<script lang="ts">
  // Las tres tarjetas de arriba de Clientes (L-Clientes; solo el Dueño): «Te deben en total», «Pasaron su límite» y
  // «Para hacer hoy» (a quién avisarle que está vencido). Se suman en pantalla sobre lo que trae la API (RF-86).
  import type { Cliente } from '../../lib/clientesApi'
  import { resumenDeuda } from '../../lib/clientesVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import TarjetaNumero from '../base/TarjetaNumero.svelte'

  let { activos }: { activos: readonly Cliente[] } = $props()

  const deuda = $derived(resumenDeuda(activos))
  const vencidos = $derived(activos.filter((c) => c.activo && (c.antiguedad?.vencidoCentavos ?? 0) > 0).length)
  const plural = (n: number): string => (n === 1 ? '1 cliente' : `${n} clientes`)
</script>

<div class="grid shrink-0 grid-cols-3 gap-3" data-testid="resumen-clientes-tarjetas">
  <TarjetaNumero rotulo="Te deben en total" valor={formatearPantalla(deuda.deudaCentavos)} testid="resumen-deuda">
    <Estado tono="info" texto={plural(deuda.conDeuda)} testid="resumen-con-deuda" />
  </TarjetaNumero>
  <TarjetaNumero rotulo="Pasaron su límite" valor={String(deuda.pasaron)} testid="resumen-pasaron" />
  <TarjetaNumero rotulo="Para hacer hoy" valor={String(vencidos)} testid="resumen-hoy">
    {#if vencidos > 0}
      <Estado tono="atencion" texto={vencidos === 1 ? 'avisarle que está vencido' : 'avisarles que están vencidos'} />
    {:else}
      <Estado tono="listo" texto="nada vencido" />
    {/if}
    {#snippet accion()}
      <Boton tamano="chico" href={hrefGestion('clientes', 'deudores')} data-testid="ver-deudores">Ver deudores</Boton>
    {/snippet}
  </TarjetaNumero>
</div>
