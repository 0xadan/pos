<script lang="ts">
  // Pestañas «Para revisar» y «Monto distinto» (I-Conciliacion; RF-89, CP-68, HU-12): una fila por lo que no cierra y un
  // botón que dice a dónde se resuelve. Solo navega.
  import type { Inconsistencia } from '../../lib/conciliacionApi'
  import { destinoAccion, diaCorto, fechaHoraBA, queFalta, textoDestino, textoInconsistencia, type DestinoAccion } from '../../lib/conciliacionVista'
  import { formatearPantalla } from '../../lib/dinero'
  import type { CobroRecibido } from '../../lib/cobrosRecibidos'
  import { detalleCobro } from '../../lib/cobrosRecibidosVista'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import Rejilla from './Rejilla.svelte'

  interface Props {
    filas: readonly Inconsistencia[]
    negocio: (cuit: string) => string
    /** Sin filas en ninguna pestaña de diferencias: el mes cierra. */
    sinFilas: string
    etiqueta?: string
    alIr: (destino: DestinoAccion) => void
    cobroDe: (id: number | null) => CobroRecibido | null
  }
  let { filas, negocio, sinFilas, etiqueta = 'Para revisar', alIr, cobroDe }: Props = $props()

  const MEDIOS: Record<string, string> = { TRANSFERENCIA: 'transferencia', QR: 'QR', TARJETA: 'tarjeta', OTRO: 'otro cobro' }

  const COLUMNAS = 'grid-cols-[5.625rem_minmax(0,1fr)_11rem_6.25rem_17rem_9.375rem] max-[1279px]:grid-cols-[4.5rem_minmax(0,1fr)_minmax(0,6rem)_5.5rem_minmax(0,9rem)_7.5rem]'
</script>

<Rejilla
  {etiqueta}
  columnas={COLUMNAS}
  encabezados={[{ texto: 'Fecha' }, { texto: 'Qué es' }, { texto: 'Negocio' }, { texto: 'Importe', derecha: true }, { texto: 'Qué falta' }, { texto: '' }]}
  vacia={filas.length === 0}
  testid="tabla-revisar"
>
  {#snippet vacio()}
    <div class="flex justify-center py-3" data-testid="revisar-vacio"><Estado tono="listo" texto={sinFilas} /></div>
  {/snippet}
  {#each filas as i, n (n)}
    {@const x = textoInconsistencia(i)}
    {@const destino = destinoAccion(i)}
    {@const esCobro = i.tipo === 'cobro_sin_factura'}
    {@const cobro = esCobro ? cobroDe(i.cobroRecibidoId) : null}
    {@const medio = i.nombrePagador
      ? `${MEDIOS[i.medio ?? ''] ?? i.medio ?? 'cobro'} de ${i.nombrePagador}`
      : cobro
        ? detalleCobro(cobro)
        : (MEDIOS[i.medio ?? ''] ?? i.medio ?? '—')}
    {@const fechaHora = i.fechaHora || (i.fecha.includes('T') ? i.fecha : (cobro?.fechaPago ?? ''))}
    <div role="row" class="grid min-h-10 items-center gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0 {COLUMNAS}" data-testid="fila-inconsistencia" data-tipo={i.tipo} data-cobro={String(i.cobroRecibidoId ?? '')}>
      <span role="cell">{fechaHora ? fechaHoraBA(fechaHora) : `${diaCorto(i.fecha)} —`}</span>
      <span role="cell" class="min-w-0">
        {#if esCobro}
          <span data-testid="inconsistencia-titulo">Cobro en {i.cuentaNombre || cobro?.cuentaNombre || '—'} · {medio === 'Transferencia' || medio.startsWith('Transferencia ') ? `t${medio.slice(1)}` : medio.replace(/^Pago con /, '')}</span>
        {:else}
          <span data-testid="inconsistencia-titulo">{x.titulo}</span>{#if x.detalle}<span class="text-tinta-suave" data-testid="inconsistencia-detalle">{` · ${x.detalle}`}</span>{/if}
        {/if}
      </span>
      <span role="cell" class="min-w-0 truncate" title={negocio(i.cuit)}>{negocio(i.cuit)}</span>
      <span role="cell" class="pr-0.5 text-right font-bold">{formatearPantalla(i.montoCentavos)}</span>
      <span role="cell" class="min-w-0"><Estado tono="error" texto={queFalta(i)} /></span>
      <span role="cell" class="flex justify-start max-[1279px]:justify-end">
        <Boton tamano="renglon" data-testid="accion-{i.acciones[0] ?? 'revisar'}" onclick={() => alIr(destino)}>{textoDestino(destino)}</Boton>
      </span>
    </div>
  {/each}
</Rejilla>
