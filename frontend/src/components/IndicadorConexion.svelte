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
  // Diseño: aviso rojo sólido con ícono de wifi tachado; «Conectando…» en ámbar.
  const fondo = $derived(estado === 'conectando' ? 'bg-aviso' : 'bg-error')
  const dataEstado = $derived(
    estado === 'conectado' ? 'conectado' : estado === 'conectando' ? 'conectando' : estado === 'no_emparejado' ? 'sin-emparejar' : 'sin-conexion',
  )
</script>

<p
  role="status"
  aria-live="polite"
  class={texto ? `flex h-[3.15em] min-h-[44px] items-center gap-[0.45em] rounded-[8px] px-[0.8em] text-[0.875em] font-bold text-white ${fondo}` : 'contents'}
  data-testid="indicador-conexion"
  data-estado={dataEstado}
>
  {#if texto}
    <span class="contents">
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" aria-hidden="true"><path d="M2 8.5a15 15 0 0 1 20 0M5 12a10 10 0 0 1 14 0M8.5 15.5a5 5 0 0 1 7 0M12 19h.01M3 3l18 18"></path></svg>
      <span>{texto}</span>
    </span>
  {/if}
</p>
