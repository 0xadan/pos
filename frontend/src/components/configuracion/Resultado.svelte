<script lang="ts">
  // Resultado de guardar una sección: «Guardado.» (listo), «No hay cambios para guardar.» (info), o el error. El éxito
  // y el «sin cambios» se van solos; todos se pueden cerrar. Un resultado nuevo vuelve a mostrarse.
  import Aviso from '../base/Aviso.svelte'
  import { SIN_CAMBIOS } from './comun'

  let { estado = '', error = '' }: { estado?: string; error?: string } = $props()

  let cerrado = $state(false)
  let reloj: ReturnType<typeof setTimeout> | undefined
  $effect(() => {
    void estado
    void error
    cerrado = false
    clearTimeout(reloj)
    if (error === '' && estado !== '') reloj = setTimeout(() => (cerrado = true), 6000)
    return () => clearTimeout(reloj)
  })
</script>

{#if cerrado}
  <!-- cerrado -->
{:else if error}
  <Aviso tipo="error" titulo={error} rol="alert" class="shrink-0" onCerrar={() => (cerrado = true)} />
{:else if estado}
  <Aviso tipo={estado === SIN_CAMBIOS ? 'info' : 'listo'} titulo={estado} class="shrink-0" onCerrar={() => (cerrado = true)} />
{/if}
