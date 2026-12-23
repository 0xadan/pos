<script lang="ts">
  // Borrador «compra a revisar» (RF-83, CP-54; H-Boleta): sin leer, vencida (410, «Leer de nuevo») o ya cargada (409).
  // Revisar es leer; nada cambia hasta «Guardar compra» en Compras. El total todavía no viaja en el borrador («—»).
  import { onMount } from 'svelte'
  import type { Borrador as BorradorApi } from '../../lib/asistenteApi'
  import type { EstadoCompra } from '../../lib/asistenteVista'
  import { formatearPantalla } from '../../lib/dinero'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import Borrador from './Borrador.svelte'

  interface Props {
    borrador: Extract<BorradorApi, { tipo: 'COMPRA_A_REVISAR' }> & { totalCentavos?: number }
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

  // Sin respuesta de la consulta (red o error) la compra se abre igual: la revisión maneja 404, 410 y 409.
  const titulo = $derived(['Compra a revisar', proveedor, borrador.totalCentavos === undefined ? '—' : formatearPantalla(borrador.totalCentavos)].filter((x) => x !== '').join(' · '))
  const rotulo = $derived(estado?.tipo === 'cargada' ? 'YA SE CARGÓ' : estado?.tipo === 'vencida' ? 'BORRADOR VENCIDO · no se guardó nada' : undefined)
  const detalle = $derived(
    estado?.tipo === 'cargada'
      ? 'Esa boleta ya se cargó como compra.'
      : estado?.tipo === 'vencida'
        ? 'Hay que leer la boleta otra vez.'
        : 'Se abre en Compras › Leer boleta con lo leído y lo dudoso marcado.',
  )
</script>

<Borrador tipo="COMPRA_A_REVISAR" {titulo} {detalle} {rotulo}>
  {#snippet boton()}
    {#if estado?.tipo === 'vencida'}
      <Estado tono="atencion" texto="Vencida" testid="asistente-compra-estado" />
      <Boton tamano="encabezado" data-testid="asistente-leer-boleta" onclick={onLeerBoleta}>Leer de nuevo</Boton>
    {:else if estado?.tipo === 'cargada'}
      {@const compraId = estado.compraId}
      <Estado tono="listo" texto="Cargada" testid="asistente-compra-estado" />
      <Boton tamano="encabezado" data-testid="asistente-ver-compra" onclick={() => onVerCompra(compraId)}>Ver la compra</Boton>
    {:else}
      <Boton tamano="encabezado" data-testid="asistente-revisar-compra" onclick={() => onRevisarCompra(borrador.lecturaId)}>Revisar la compra</Boton>
    {/if}
  {/snippet}
</Borrador>
