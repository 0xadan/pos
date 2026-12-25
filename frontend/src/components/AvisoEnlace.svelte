<script lang="ts">
  // La ventana de la caja no pudo abrir un enlace (WhatsApp, ficha de una foto): lo dice por encima de todo.
  import { EVENTO_ENLACE, enlaceAbierto } from '../lib/enlaceExterno'
  import Aviso from './base/Aviso.svelte'

  let visible = $state(false)

  $effect(() => {
    const alContestar = (e: Event): void => {
      visible = !enlaceAbierto(e)
    }
    window.addEventListener(EVENTO_ENLACE, alContestar)
    return () => window.removeEventListener(EVENTO_ENLACE, alContestar)
  })
</script>

{#if visible}
  <div class="fixed inset-x-0 top-4 z-50 mx-auto max-w-130 px-4">
    <Aviso tipo="error" titulo="No se pudo abrir el enlace." texto="Fijate que la PC tenga un navegador." rol="alert" testid="aviso-enlace" onCerrar={() => (visible = false)} />
  </div>
{/if}
