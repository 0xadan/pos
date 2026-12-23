<script lang="ts">
  // PIN: un solo campo enmascarado de largo libre (4 a 8 números), no casilleros (SISTEMA «Después de la crítica»).
  // Se escribe con el teclado físico. Acá solo se filtran los dígitos; validar y enviar es del que lo usa. La guarda de
  // ráfaga del lector (RN-15) también: ver VentanaPin.
  import type { HTMLInputAttributes } from 'svelte/elements'
  import { pinDesdeTexto } from '../../lib/ventanaPin'

  type Props = Omit<HTMLInputAttributes, 'class' | 'value'> & {
    etiqueta?: string
    value?: string
    elemento?: HTMLInputElement
    class?: string
  }
  let { etiqueta = 'PIN del Dueño', value = $bindable(''), elemento = $bindable(), class: clase = '', oninput, ...resto }: Props = $props()
</script>

<input
  bind:this={elemento}
  {...resto}
  {value}
  type="password"
  inputmode="numeric"
  autocomplete="off"
  maxlength="8"
  aria-label={etiqueta}
  oninput={(ev) => {
    if (oninput) oninput(ev)
    else {
      value = pinDesdeTexto(ev.currentTarget.value)
      ev.currentTarget.value = value
    }
  }}
  class="sin-aro h-8.5 w-33 rounded-control border-2 border-azul bg-superficie px-2.5 text-pantalla tracking-[0.2em] outline-none disabled:border-borde-control disabled:bg-fondo {clase}"
/>
