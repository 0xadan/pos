<script lang="ts">
  import Barra from '../componentes/Barra.svelte'
  import Icono from '../componentes/Icono.svelte'

  let { probando, probar }: { probando: boolean; probar: () => void } = $props()
</script>

<Barra titulo="Sin conexión con el local" />
<main class="cuerpo amplio">
  <div class="caja-aviso apagado" role="status"><b><Icono nombre="sinred" />La app entra sola cuando vuelva la conexión</b></div>
  <h2 class="rotulo primero">Qué revisar</h2>
  <div class="panel">
    <div class="renglon"><Icono nombre="pc" /><span class="t"><b>Que la PC del local esté prendida</b></span></div>
    <div class="renglon"><Icono nombre="sinred" /><span class="t"><b>Que este celular tenga internet</b></span></div>
    <div class="renglon">
      <Icono nombre="celular" /><span class="t"><b>Que Tailscale esté conectado</b><small>Es la app que une este celular con el local</small></span>
    </div>
  </div>
</main>
<div class="pie-fijo-app">
  <button type="button" class="btn lleno principal crece" disabled={probando} onclick={probar}>
    {#if probando}<span class="gira" aria-hidden="true"></span>Probando…{:else}<Icono nombre="subir" />Probar de nuevo{/if}
  </button>
</div>
