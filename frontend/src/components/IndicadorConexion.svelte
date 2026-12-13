<script lang="ts">
  // Indicador de conexión con el sistema (hueco 10). T-PC1-08 (a). T-DIS-02 (decisión 4): cuando
  // anda bien no dice nada; avisa solo cuando falla.
  import type { EstadoConexion } from '../lib/ws'

  let { estado }: { estado: EstadoConexion } = $props()

  const texto = $derived(
    estado === 'conectado'
      ? ''
      : estado === 'conectando'
        ? 'Conectando…'
        : estado === 'no_emparejado'
          ? 'Pantalla sin emparejar'
          : 'Sin conexión con el sistema',
  )
  const color = $derived(estado === 'conectando' ? 'bg-aviso' : 'bg-error')
</script>

<p role="status" aria-live="polite" class={texto ? 'flex items-center gap-2 text-cuerpo font-semibold text-error-texto' : 'contents'}>
  {#if texto}
    <span class="inline-block size-3 rounded-full {color}" aria-hidden="true"></span>
    <span>{texto}</span>
  {/if}
</p>
