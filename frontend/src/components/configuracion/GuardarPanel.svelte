<script lang="ts">
  // Lo que un panel de Configuración le pasa al «Guardar» único de su sección (propuesta 0149). No dibuja ningún botón:
  // eso lo hace SeccionConfig. `children` son los demás botones del panel.
  import { onDestroy, untrack, type Snippet } from 'svelte'
  import { usarGuardado } from './guardado.svelte'

  interface Props {
    inactivo?: boolean
    deshabilitado?: boolean
    estado?: string
    error?: string
    guardar: () => Promise<void> | void
    children?: Snippet
  }
  let { inactivo = false, deshabilitado = false, estado = '', error = '', guardar, children }: Props = $props()

  const quitar = untrack(() =>
    usarGuardado()?.anotar({
      get inactivo() {
        return inactivo
      },
      get deshabilitado() {
        return deshabilitado
      },
      get estado() {
        return estado
      },
      get error() {
        return error
      },
      guardar: () => guardar(),
    }),
  )
  onDestroy(() => quitar?.())
</script>

{#if children}<div class="mt-auto flex shrink-0 flex-wrap items-center gap-2">{@render children()}</div>{/if}
