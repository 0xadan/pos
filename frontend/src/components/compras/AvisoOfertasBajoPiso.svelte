<script lang="ts">
  // Aviso de ofertas bajo el piso de margen después de guardar una compra (CP-60, RN-25; dibujos Almacén BoletaGuardada
  // y CompraGuardadaAlertas). Al montar pide las alertas (`ofertasAlertas.cargar()`, que también refresca el contador
  // de la barra). Con alguna, avisa en ámbar con «Ver ofertas»; si el pedido falla no muestra nada y no bloquea.
  // Plan T-PC5-09, tanda 5.
  import { onMount } from 'svelte'
  import { textoOfertasBajoPiso } from '../../lib/boletaVista'
  import { hrefGestion } from '../../lib/gestion'
  import { ofertasAlertas } from '../../stores/ofertasAlertas.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'

  onMount(() => {
    void ofertasAlertas.cargar()
  })
</script>

{#if ofertasAlertas.cantidad > 0}
  <AvisoGestion tono="aviso" texto={textoOfertasBajoPiso(ofertasAlertas.cantidad)} testid="aviso-ofertas-bajo-piso">
    {#snippet accion()}
      <a class="boton-fila border-current bg-superficie font-bold text-current" data-testid="aviso-ofertas-ver" href={hrefGestion('ofertas')}>Ver ofertas</a>
    {/snippet}
  </AvisoGestion>
{/if}
