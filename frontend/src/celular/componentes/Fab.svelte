<script lang="ts">
  import Icono from './Icono.svelte'

  let { ruta = '#/escanear' }: { ruta?: string } = $props()
</script>

<button type="button" class="fab" onclick={() => (location.hash = ruta)}><Icono nombre="escanear" />Escanear</button>
