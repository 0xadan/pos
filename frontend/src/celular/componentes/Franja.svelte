<script lang="ts">
  import Icono from './Icono.svelte'

  let { estado }: { estado: 'conectado' | 'sin_red' } = $props()
</script>

<div class="franja" class:sin-red={estado === 'sin_red'} role="status">
  <Icono nombre={estado === 'sin_red' ? 'sinred' : 'aldia'} />
  <span class="t">{estado === 'sin_red' ? 'Sin conexión con el local' : 'Conectado con el local'}</span>
</div>
