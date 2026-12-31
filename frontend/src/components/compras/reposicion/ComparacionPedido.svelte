<script lang="ts">
  // Pedido contra lo recibido (RF-43, HU-14, CP-71; T-PC6-03, dibujos PedidoEnviadoConCompras y PedidoRecibido).
  // Tabla «Producto · Pedido · Recibido · Diferencia»: las cantidades y la situación las calcula el backend.
  import type { ComparacionPedido, RenglonComparacion } from '../../../lib/agendaApi'
  import { insigniaComparacion } from '../../../lib/agendaVista'
  import type { TipoReposicion } from '../../../lib/reposicionApi'
  import { textoCantidad } from '../../../lib/reposicionVista'
  import Estado, { type TonoEstado } from '../../base/Estado.svelte'
  import type { RenglonRecibido } from '../../../lib/recepcion'
  import { textoLlego } from './packs'
  import Tabla from '../../base/Tabla.svelte'
  import type { ColumnaTabla } from '../../base/tabla'

  interface Props {
    comparacion: ComparacionPedido
    /** Tipo por producto (pesable en kg); lo que no está se muestra como unidades. */
    tipos?: ReadonlyMap<number, TipoReposicion>
    /** Por producto, la entrega recibida con el celular que no se cargó (RF-98). */
    llegado?: ReadonlyMap<number, RenglonRecibido>
  }
  let { comparacion, tipos = new Map(), llegado = new Map() }: Props = $props()

  const columnas = $derived<ColumnaTabla[]>([
    { id: 'producto', titulo: 'Producto' },
    { id: 'pedido', titulo: 'Pedido', ancho: 90, derecha: true },
    { id: 'recibido', titulo: 'Recibido', ancho: 90, derecha: true },
    { id: 'diferencia', titulo: 'Diferencia', ancho: 140 },
    ...(llegado.size === 0 ? [] : [{ id: 'llego', titulo: 'Con el celular', ancho: 160 }]),
  ])
  const TONOS: Record<string, TonoEstado> = { exito: 'listo', info: 'info', aviso: 'atencion', error: 'error', neutra: 'apagado' }
  // El signo que trae el texto («✓», «✕», «!») lo reemplaza el ícono.
  const sinSigno = (t: string): string => t.replace(/^[✓✕!] /, '')

  function tipoDe(r: RenglonComparacion): TipoReposicion {
    return tipos.get(r.productoId) ?? 'NORMAL'
  }
</script>

<Tabla {columnas} filas={comparacion.renglones} clave={(r) => r.productoId} etiqueta="Pedido contra lo recibido" testid="pedido-comparacion" testidFila={() => 'comparacion-renglon'} class="shrink-0">
  {#snippet celda(r, c)}
    {#if c.id === 'producto'}{r.descripcion}
    {:else if c.id === 'pedido'}{r.situacion === 'NO_PEDIDO' ? '—' : textoCantidad(r.pedidoMilesimas, tipoDe(r))}
    {:else if c.id === 'recibido'}<b>{textoCantidad(r.recibidoMilesimas, tipoDe(r))}</b>
    {:else if c.id === 'llego'}{@const x = llegado.get(r.productoId)}{#if x}<Estado {...textoLlego(x, tipoDe(r))} testid="comparacion-llego" />{:else}—{/if}
    {:else}
      {@const ins = insigniaComparacion(r, tipoDe(r))}
      <Estado tono={TONOS[ins.tono]} texto={sinSigno(ins.texto)} />
    {/if}
  {/snippet}
</Tabla>
