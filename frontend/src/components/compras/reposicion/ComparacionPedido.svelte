<script lang="ts">
  // Pedido contra lo recibido (RF-43, HU-14, CP-71; T-PC6-03, dibujos PedidoEnviadoConCompras y PedidoRecibido).
  // Tabla «Producto · Pedido · Recibido · Diferencia»: las cantidades y la situación las calcula el backend.
  import type { ComparacionPedido, RenglonComparacion } from '../../../lib/agendaApi'
  import { insigniaComparacion } from '../../../lib/agendaVista'
  import type { TipoReposicion } from '../../../lib/reposicionApi'
  import { textoCantidad } from '../../../lib/reposicionVista'
  import FilaGestion from '../../gestion/FilaGestion.svelte'
  import Insignia from '../../gestion/Insignia.svelte'
  import TablaGestion from '../../gestion/TablaGestion.svelte'

  interface Props {
    comparacion: ComparacionPedido
    /** Tipo por producto (pesable en kg); lo que no está se muestra como unidades. */
    tipos?: ReadonlyMap<number, TipoReposicion>
  }
  let { comparacion, tipos = new Map() }: Props = $props()

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_6.875em_6.875em_10.625em]'

  function tipoDe(r: RenglonComparacion): TipoReposicion {
    return tipos.get(r.productoId) ?? 'NORMAL'
  }
</script>

<TablaGestion
  columnas={COLUMNAS}
  encabezados={[{ texto: 'Producto' }, { texto: 'Pedido', alinear: 'derecha' }, { texto: 'Recibido', alinear: 'derecha' }, { texto: 'Diferencia' }]}
  etiqueta="Pedido contra lo recibido"
  testid="pedido-comparacion"
>
  {#each comparacion.renglones as r (r.productoId)}
    {@const ins = insigniaComparacion(r, tipoDe(r))}
    <FilaGestion columnas={COLUMNAS} testid="comparacion-renglon">
      <span role="cell" class="celda-gestion truncate">{r.descripcion}</span>
      <span role="cell" class="celda-gestion text-right tabular-nums">{r.situacion === 'NO_PEDIDO' ? '—' : textoCantidad(r.pedidoMilesimas, tipoDe(r))}</span>
      <span role="cell" class="celda-gestion text-right font-bold tabular-nums">{textoCantidad(r.recibidoMilesimas, tipoDe(r))}</span>
      <span role="cell" class="celda-gestion"><Insignia tono={ins.tono} texto={ins.texto} /></span>
    </FilaGestion>
  {/each}
</TablaGestion>
