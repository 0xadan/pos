<script lang="ts">
  // Vista simple (RF-99): «Volver» e «Inicio», siempre en el mismo lugar.
  import Icono from './Icono.svelte'

  let { volver = () => history.back() }: { volver?: () => void } = $props()
</script>

<nav class="pie-simple" aria-label="Volver e Inicio">
  <button type="button" class="btn borde" onclick={volver}><Icono nombre="atras" />Volver</button>
  <button type="button" class="btn borde" onclick={() => (location.hash = '#/inicio')}><Icono nombre="inicio" />Inicio</button>
</nav>
