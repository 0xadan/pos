<script lang="ts">
  // Aviso de ofertas bajo el piso de margen después de guardar una compra (CP-60, RN-25). Al montar pide las alertas
  // (`ofertasAlertas.cargar()`, que también refresca el contador). Con alguna, avisa en ámbar con «Ver ofertas»; si el
  // pedido falla no muestra nada y no bloquea.
  import { onMount } from 'svelte'
  import { textoOfertasBajoPiso } from '../../lib/boletaVista'
  import { hrefGestion } from '../../lib/gestion'
  import { ofertasAlertas } from '../../stores/ofertasAlertas.svelte'
  import Aviso from '../base/Aviso.svelte'

  onMount(() => {
    void ofertasAlertas.cargar()
  })
</script>

{#if ofertasAlertas.cantidad > 0}
  <Aviso
    tipo="atencion"
    titulo={textoOfertasBajoPiso(ofertasAlertas.cantidad)}
    testid="aviso-ofertas-bajo-piso"
    accion={{ texto: 'Ver ofertas', href: hrefGestion('ofertas'), testid: 'aviso-ofertas-ver' }}
  />
{/if}
