<script lang="ts">
  // Tarjeta de la compra a revisar (RF-83, CP-54; dibujos AsistenteBorradorCompra*): «A revisar» con cuánto falta para que
  // venza, «! Vencida» (410, con «Leer de nuevo»; lienzo 00f4) o «✓ Cargada» (409). Revisar es leer; nada cambia hasta «Guardar compra» en la pantalla de compras.
  import { onMount } from 'svelte'
  import { textoVenceEn } from '../../lib/asistente'
  import type { Borrador } from '../../lib/asistenteApi'
  import type { EstadoCompra } from '../../lib/asistenteVista'
  import Insignia from '../gestion/Insignia.svelte'

  interface Props {
    borrador: Extract<Borrador, { tipo: 'COMPRA_A_REVISAR' }>
    /** Falta mientras se consulta. */
    estado?: EstadoCompra
    proveedor?: string
    onRevisarCompra: (lecturaId: number) => void
    onVerCompra: (compraId: number) => void
    onLeerBoleta: () => void
    /** Pide al controlador que consulte si la lectura sigue abierta. */
    onComprobar: (lecturaId: number) => void
  }
  let { borrador, estado, proveedor = '', onRevisarCompra, onVerCompra, onLeerBoleta, onComprobar }: Props = $props()

  onMount(() => onComprobar(borrador.lecturaId))

  // Sin respuesta de la consulta (red o error) la compra se puede abrir igual: la revisión maneja 404, 410 y 409 por su cuenta.
  const abierta = $derived(estado === undefined || estado.tipo === 'revisando')
  const vence = $derived(estado?.tipo === 'revisando' ? textoVenceEn(estado.venceEn) : estado === undefined ? textoVenceEn(borrador.venceEn) : '')
  const sub = $derived([proveedor, estado?.tipo === 'vencida' ? '' : vence].filter((x) => x !== '').join(' · '))
  const botonAviso = 'h-[2.75em] shrink-0 rounded-[0.5em] border border-error-borde bg-white px-[0.875em] text-[0.875em] font-semibold whitespace-nowrap text-error-texto hover:bg-error-fondo'
</script>

<div class="flex min-h-[5em] w-full max-w-[49.75em] shrink-0 items-center gap-[0.75em] self-start rounded-[0.75em] border border-borde bg-suave px-[1.125em] py-[0.875em]" data-testid="asistente-borrador" data-tipo="COMPRA_A_REVISAR">
  <div class="min-w-0 flex-1">
    <div class="text-[1.125em] font-bold">Compra a revisar</div>
    {#if sub}<div class="truncate text-tinta-2">{sub}</div>{/if}
  </div>
  {#if estado?.tipo === 'vencida'}
    <Insignia tono="aviso" texto="! Vencida" testid="asistente-compra-estado" />
  {:else if estado?.tipo === 'cargada'}
    <Insignia tono="exito" texto="✓ Cargada" testid="asistente-compra-estado" />
  {:else}
    <Insignia tono="info" texto="A revisar" testid="asistente-compra-estado" />
  {/if}
  {#if estado?.tipo === 'vencida'}
    <button type="button" class="h-[2.75em] shrink-0 rounded-[0.5em] border border-borde bg-white px-[0.875em] text-[0.875em] font-semibold whitespace-nowrap text-tinta hover:bg-suave" data-testid="asistente-leer-boleta" onclick={onLeerBoleta}>Leer de nuevo</button>
  {:else}
    <button type="button" disabled={!abierta} class="h-[2.75em] shrink-0 rounded-[0.5em] border border-borde bg-white px-[0.875em] text-[0.875em] font-semibold whitespace-nowrap text-tinta hover:bg-suave disabled:cursor-default disabled:border-transparent disabled:bg-superficie-2 disabled:text-tinta-suave" data-testid="asistente-revisar-compra" onclick={() => onRevisarCompra(borrador.lecturaId)}>Revisar compra</button>
  {/if}
</div>
{#if estado?.tipo === 'cargada'}
  {@const compraId = estado.compraId}
  <div role="status" class="flex min-h-[3.25em] w-full shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo py-[0.25em] pr-[0.5em] pl-[0.75em] text-error-texto" data-testid="asistente-aviso" data-tono="rojo">
    <span aria-hidden="true" class="flex h-[1.75em] w-[1.75em] shrink-0 items-center justify-center rounded-full bg-error font-black text-white">✕</span>
    <span class="flex-1 text-[0.9375em]">Esa boleta ya se cargó como compra.</span>
    <button type="button" class={botonAviso} data-testid="asistente-ver-compra" onclick={() => onVerCompra(compraId)}>Ver compra</button>
  </div>
{/if}
