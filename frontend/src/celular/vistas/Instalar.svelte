<script lang="ts">
  import Barra from '../componentes/Barra.svelte'
  import Icono from '../componentes/Icono.svelte'

  let {
    conBoton,
    reciente,
    instalar,
    seguir,
  }: { conBoton: boolean; reciente: boolean; instalar: () => void; seguir: () => void } = $props()
</script>

<Barra titulo="Instalar la app" />
<main class="cuerpo amplio">
  {#if reciente}<div class="caja-aviso listo" role="status"><b><Icono nombre="ok" />Listo, quedó vinculado</b></div>{/if}
  <p class="titular">Dejala a mano en este celular</p>
  {#if conBoton}
    <p class="nota">Queda con su ícono y se abre de un toque.</p>
  {:else}
    <p class="nota">Se instala en tres pasos:</p>
    <ol class="pasos">
      <li>Tocá los tres puntos de arriba a la derecha.</li>
      <li>Elegí «Agregar a la pantalla principal».</li>
      <li>Tocá «Instalar».</li>
    </ol>
    <p class="chica">Si no aparece esa opción, abrí esta dirección en Chrome.</p>
  {/if}
</main>
<div class="pie-fijo-app">
  {#if conBoton}
    <button type="button" class="btn texto" onclick={seguir}>Ahora no</button>
    <button type="button" class="btn lleno principal crece" onclick={instalar}><Icono nombre="celular" />Instalar la app</button>
  {:else}
    <button type="button" class="btn lleno principal crece" onclick={seguir}>Seguir sin instalar</button>
  {/if}
</div>
