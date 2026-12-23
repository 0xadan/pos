<script lang="ts">
  // VIEJO: se borra en T-CERO-10. Envoltorio de base/VentanaPin (misma API).
  import type { ComponentProps } from 'svelte'
  import BaseVentanaPin from '../base/VentanaPin.svelte'

  let props: ComponentProps<typeof BaseVentanaPin> = $props()
  let base: BaseVentanaPin | undefined = $state()

  /** Aceptar / Enter. */
  export async function confirmar(): Promise<void> {
    await base?.confirmar()
  }
</script>

<BaseVentanaPin bind:this={base} {...props} />
