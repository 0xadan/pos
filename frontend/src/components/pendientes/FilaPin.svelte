<script lang="ts">
  // Recuadro del PIN al pie de la ventana: candado, para qué es y el campo (lámina I-Conflicto-de-numero).
  import { pinDesdeTexto } from '../../lib/ventanaPin'
  import CampoPin from '../base/CampoPin.svelte'
  import Icono from '../base/Icono.svelte'
  import type { PinInline } from './pinInline.svelte'

  let { estado, texto }: { estado: PinInline; texto: string } = $props()
</script>

{#if !estado.oculto}
  <div class="flex flex-col gap-1">
    <div class="flex items-center gap-2.5 rounded-control border border-linea bg-fondo px-2.5 py-2">
      <Icono nombre="candado" tamano={17} class="text-tinta-suave" />
      <span class="min-w-0 flex-1 text-detalle text-tinta-suave">{texto}</span>
      <CampoPin
        value={estado.pin}
        disabled={estado.bloqueado || estado.enviando}
        oninput={(ev) => {
          estado.pin = pinDesdeTexto(ev.currentTarget.value)
          ev.currentTarget.value = estado.pin
        }}
      />
    </div>
    {#if estado.error}<p class="m-0 flex items-center gap-1 text-minimo font-semibold text-error" role="alert"><Icono nombre="atencion" tamano={13} />{estado.error}</p>{/if}
  </div>
{/if}
