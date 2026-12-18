<script lang="ts">
  // Lo que dejó el asistente en una respuesta (RF-83, guía 3.3): una tarjeta por borrador, entre la respuesta y «Usó N consultas».
  // Nada se activa, envía ni imprime desde acá: cada botón abre la pantalla donde el Dueño decide.
  import type { Borrador } from '../../lib/asistenteApi'
  import type { EstadoCompra } from '../../lib/asistenteVista'
  import TarjetaCompra from './TarjetaCompra.svelte'
  import TarjetaEtiquetas from './TarjetaEtiquetas.svelte'
  import TarjetaOferta from './TarjetaOferta.svelte'
  import TarjetaPedido from './TarjetaPedido.svelte'

  interface Props {
    borradores: Borrador[]
    compras: Record<number, EstadoCompra>
    /** Nombre del proveedor de la boleta de la pregunta, si la hubo. */
    proveedor?: string
    onVerEtiquetas: () => void
    onVerImagen: (ofertaId: number) => void
    onCartel: (ofertaId: number) => void
    onRevisarOferta: (ofertaId: number) => void
    onRevisarCompra: (lecturaId: number) => void
    onVerCompra: (compraId: number) => void
    onLeerBoleta: () => void
    onVerPedido: (pedidoId: number) => void
    onComprobarCompra: (lecturaId: number) => void
  }
  let { borradores, compras, proveedor = '', onVerEtiquetas, onVerImagen, onCartel, onRevisarOferta, onRevisarCompra, onVerCompra, onLeerBoleta, onVerPedido, onComprobarCompra }: Props = $props()
</script>

{#each borradores as b (b.pasoId)}
  {#if b.tipo === 'ETIQUETAS'}
    <TarjetaEtiquetas borrador={b} {onVerEtiquetas} />
  {:else if b.tipo === 'OFERTA'}
    <TarjetaOferta borrador={b} {onVerImagen} {onCartel} {onRevisarOferta} />
  {:else if b.tipo === 'COMPRA_A_REVISAR'}
    <TarjetaCompra borrador={b} estado={compras[b.lecturaId]} {proveedor} {onRevisarCompra} {onVerCompra} {onLeerBoleta} onComprobar={onComprobarCompra} />
  {:else}
    <TarjetaPedido borrador={b} {onVerPedido} />
  {/if}
{/each}
