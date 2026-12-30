<script lang="ts">
  import Icono from './Icono.svelte'
</script>

<button type="button" class="fab" onclick={() => (location.hash = '#/escanear')}><Icono nombre="escanear" />Escanear</button>
