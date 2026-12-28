<script lang="ts">
  // Pestaña «Cobros anulados» (RF-89, ADR 0126): cobros de cuenta anulados en el mes cuya plata Mercado Pago había
  // confirmado. Se muestran aparte para revisar que se hayan cargado de nuevo; no piden factura.
  import type { CobroAnulado } from '../../lib/conciliacionApi'
  import { fechaHoraBA, nombreMedio } from '../../lib/conciliacionVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import Rejilla from './Rejilla.svelte'

  let { filas, negocio }: { filas: readonly CobroAnulado[]; negocio: (cuit: string) => string } = $props()

  const COLUMNAS = 'grid-cols-[6rem_minmax(0,1fr)_minmax(0,1fr)_minmax(0,1fr)_6.5rem_minmax(0,15rem)_7rem]'
</script>

<Rejilla
  etiqueta="Cobros anulados"
  columnas={COLUMNAS}
  encabezados={[{ texto: 'Anulado el' }, { texto: 'Cliente' }, { texto: 'Cómo pagó' }, { texto: 'Negocio' }, { texto: 'Importe', derecha: true }, { texto: 'Qué revisar' }, { texto: '' }]}
  testid="tabla-cobros-anulados"
>
  {#each filas as f (f.pagoId)}
    <div role="row" class="grid min-h-10 items-center gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0 {COLUMNAS}" data-testid="fila-cobro-anulado">
      <span role="cell">{fechaHoraBA(f.anuladoFechaHora)}</span>
      <span role="cell" class="truncate">{f.clienteNombre}</span>
      <span role="cell" class="truncate">{nombreMedio(f.medio)} · {f.cuentaNombre}</span>
      <span role="cell" class="truncate">{negocio(f.cuit)}</span>
      <span role="cell" class="pr-0.5 text-right font-bold">{formatearPantalla(f.montoCentavos)}</span>
      <span role="cell" class="min-w-0"><Estado tono="atencion" texto="Cobro anulado: la plata entró" /></span>
      <span role="cell" class="text-right"><Boton tamano="chico" href={hrefGestion('clientes', f.clienteId)}>Ver la cuenta</Boton></span>
    </div>
  {/each}
</Rejilla>
