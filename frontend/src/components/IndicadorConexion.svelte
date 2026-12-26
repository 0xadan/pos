<script lang="ts">
  // Indicador de conexión con el sistema (hueco 10). T-PC1-08 (a). T-DIS-02 (decisión 4): cuando
  // anda bien no dice nada; avisa solo cuando falla.
  import { onMount } from 'svelte'
  import { internet, observarInternet } from '../lib/enLinea.svelte'
  import type { EstadoConexion } from '../lib/ws'
  import Icono from './base/Icono.svelte'

  onMount(() => observarInternet())

  /** `sinInternetAparte`: la pantalla ya dice «Sin internet» por su cuenta (la caja): acá no se repite; queda `data-estado`. */
  let { estado, sinInternetAparte = false }: { estado: EstadoConexion; sinInternetAparte?: boolean } = $props()

  const texto = $derived(
    estado === 'conectado'
      ? ''
      : estado === 'conectando'
        ? 'Conectando…'
        : estado === 'no_emparejado'
          ? 'Pantalla sin emparejar'
          : 'Sin conexión con el sistema',
  )
  const color = $derived(estado === 'conectando' ? 'bg-atencion-fondo text-atencion' : 'bg-error-fondo text-error')
  const dataEstado = $derived(
    estado === 'conectado' ? 'conectado' : estado === 'conectando' ? 'conectando' : estado === 'no_emparejado' ? 'sin-emparejar' : 'sin-conexion',
  )
</script>

{#if texto === '' && !internet.enLinea && sinInternetAparte}
  <span class="hidden" data-testid="indicador-conexion" data-estado="sin-internet"></span>
{:else if texto === '' && !internet.enLinea}
  <p
    role="status"
    aria-live="polite"
    title="Internet, impresora y Mercado Pago"
    class="m-0 inline-flex h-7 items-center gap-1.5 rounded-full bg-apagado-fondo px-2.5 text-detalle font-bold whitespace-nowrap text-apagado"
    data-testid="indicador-conexion"
    data-estado="sin-internet"
  >
    <Icono nombre="sin-internet" tamano={14} />Sin internet
  </p>
{:else}
  <p
    role="status"
    aria-live="polite"
    class={texto ? `m-0 inline-flex min-h-7 items-center gap-1.5 rounded-full px-2.5 text-detalle font-bold ${color}` : 'contents'}
    data-testid="indicador-conexion"
    data-estado={dataEstado}
  >
    {#if texto}
      <Icono nombre={estado === 'conectando' ? 'reloj' : 'atencion'} tamano={14} />
      <span>{texto}</span>
    {/if}
  </p>
{/if}
