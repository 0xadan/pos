<script lang="ts">
  // No se pudo (lámina 04f §9).
  import type { FalloSimple } from '../lib/falloSimple'
  import Icono from './Icono.svelte'
  import PantallaSimple from './PantallaSimple.svelte'

  let {
    titulo,
    franja,
    fallo,
    probar,
    volver = undefined,
  }: { titulo: string; franja: 'conectado' | 'sin_red'; fallo: FalloSimple; probar: () => void; volver?: () => void } = $props()
</script>

{#snippet boton()}
  <button type="button" class="btn lleno principal ancho" onclick={probar}><Icono nombre="subir" />Probar de nuevo</button>
{/snippet}

<PantallaSimple {titulo} {franja} {volver} accion={fallo.probar ? boton : undefined}>
  <div class="vacio" role="alert">
    <span class="hecho mal"><Icono nombre={fallo.icono} /></span>
    <b>{fallo.titulo}</b>
    {#if fallo.texto}<p>{fallo.texto}</p>{/if}
  </div>
</PantallaSimple>
