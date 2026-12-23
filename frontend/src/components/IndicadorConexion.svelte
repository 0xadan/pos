<script lang="ts">
  // Indicador de conexión con el sistema (hueco 10). T-PC1-08 (a). T-DIS-02 (decisión 4): cuando
  // anda bien no dice nada; avisa solo cuando falla.
  import { onMount } from 'svelte'
  import { internet, observarInternet } from '../lib/enLinea.svelte'
  import type { EstadoConexion } from '../lib/ws'

  onMount(() => observarInternet())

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

{#if texto === '' && !internet.enLinea}
  <!-- Lienzo 64be (CajaSinConexion): sin internet, pastilla ámbar; el sistema sigue andando y se cobra en efectivo y fiado. -->
  <p
    role="status"
    aria-live="polite"
    title="Internet, impresora y Mercado Pago"
    class="mr-[0.4em] inline-flex h-[2em] min-h-[2em] items-center gap-[0.5em] rounded-full bg-aviso-fondo px-[0.8em] text-[0.8125em] font-bold text-aviso-texto"
    data-testid="indicador-conexion"
    data-estado="sin-internet"
  >
    <span aria-hidden="true" class="font-black">!</span>Sin internet
  </p>
{:else}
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
{/if}
