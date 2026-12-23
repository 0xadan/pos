<script lang="ts">
  // Resultado de guardar una sección (guía §3.9; boceto ConfigComercio): aviso verde «Guardado.», azul «No hay cambios
  // para guardar.» (role="status") o rojo con el error (role="alert"). Vacío no ocupa lugar. T-PC1-24, T-DIS-06.
  // Todos se cierran con la ✕; el de éxito y el de «sin cambios» además se van solos (guía §9): no quedan clavados
  // mientras se sigue editando. Un resultado nuevo vuelve a mostrarse.
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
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
  <AvisoGestion tono="error" texto={error} onCerrar={() => (cerrado = true)} />
{:else if estado}
  <AvisoGestion tono={estado === SIN_CAMBIOS ? 'info' : 'exito'} texto={estado} duraMs={0} onCerrar={() => (cerrado = true)} />
{/if}
