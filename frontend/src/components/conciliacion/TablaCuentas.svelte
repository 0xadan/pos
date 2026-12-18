<script lang="ts">
  // Pestaña «Última consulta» (dibujo Almacén ConciliacionCuentas): cuándo miró Mercado Pago cada cuenta con
  // «ver cobros». Los textos de estado son los aprobados por el Dueño.
  import type { ConsultaCuenta } from '../../lib/conciliacionApi'
  import { cuitConGuiones, estadoConsulta } from '../../lib/conciliacionVista'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'

  let { filas }: { filas: readonly ConsultaCuenta[] } = $props()

  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_7.75em_9.375em_15.625em]'
  const ENCABEZADOS = [{ texto: 'Cuenta' }, { texto: 'CUIT' }, { texto: 'Última consulta' }, { texto: '' }]
</script>

<TablaGestion columnas={COLUMNAS} encabezados={ENCABEZADOS} etiqueta="Última consulta" vacia={filas.length === 0} testid="tabla-cuentas">
  {#snippet vacio()}
    <EstadoVacio texto="Ninguna cuenta mira los cobros recibidos." icono="ninguno" testid="cuentas-vacio" />
  {/snippet}
  {#each filas as c (c.cuentaId)}
    {@const e = estadoConsulta(c)}
    <FilaGestion columnas={COLUMNAS} testid="fila-cuenta">
      <span role="cell" class="celda-gestion">{c.nombre}</span>
      <span role="cell" class="celda-gestion text-[0.90625em] tabular-nums">{cuitConGuiones(c.cuit)}</span>
      <span role="cell" class="celda-gestion tabular-nums">{e.fecha}</span>
      <span role="cell" class="flex min-w-0"><Insignia tono={e.tono} texto={e.texto} testid="cuenta-estado" /></span>
    </FilaGestion>
  {/each}
</TablaGestion>
