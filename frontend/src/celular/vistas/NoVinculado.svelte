<script lang="ts">
  import Barra from '../componentes/Barra.svelte'
  import Icono from '../componentes/Icono.svelte'

  let { vincular, ventas = 0 }: { vincular: () => void; /** Hechas sin sistema y sin pasar (RN-28.10). */ ventas?: number } = $props()
</script>

<Barra titulo="Celular dado de baja" />
<main class="cuerpo">
  <div class="vacio">
    <Icono nombre="apagado" />
    {#if ventas > 0}
      <b>{ventas === 1 ? 'Hay 1 venta guardada sin pasar' : `Hay ${ventas} ventas guardadas sin pasar`}</b>
      <p>{ventas === 1 ? 'Sigue en este celular. Se pasa cuando lo vincules de nuevo.' : 'Siguen en este celular. Se pasan cuando lo vincules de nuevo.'}</p>
    {/if}
    <button type="button" class="btn lleno principal" onclick={vincular}>Vincular de nuevo</button>
  </div>
</main>
