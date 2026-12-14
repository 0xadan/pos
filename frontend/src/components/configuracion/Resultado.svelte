<script lang="ts">
  // Resultado de guardar una sección (guía §3.9; boceto ConfigComercio): aviso verde «Guardado.», azul «No hay cambios
  // para guardar.» (role="status") o rojo con el error (role="alert"). Vacío no ocupa lugar. T-PC1-24, T-DIS-06.
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import { SIN_CAMBIOS } from './comun'

  let { estado = '', error = '' }: { estado?: string; error?: string } = $props()
</script>

{#if error}
  <AvisoGestion tono="error" texto={error} />
{:else if estado}
  <AvisoGestion tono={estado === SIN_CAMBIOS ? 'info' : 'exito'} texto={estado} />
{/if}
