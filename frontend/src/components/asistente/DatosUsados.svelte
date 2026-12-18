<script lang="ts">
  // «Usó N consultas» y la tabla de pasos (dibujos AsistenteRespuesta, AsistenteDatos, AsistenteDatosFilas,
  // AsistenteCortadoPasosDatos): línea fantasma cerrada por defecto; abierta, una fila por paso con el nombre corto
  // (y el real debajo), el pedido, el estado en píldora, las filas y «Ver datos» solo con el paso bien y filas.
  import { estadoDelPaso, motivoDelPaso, etiquetaUso, formatearPedido, nombreCorto, puedeVerDatos, tablaDeResultado, type PasoAsistente } from '../../lib/asistente'
  import TablaResultado from './TablaResultado.svelte'

  interface Props {
    pasos: PasoAsistente[]
    /** Abierta desde el principio (los cortes con datos). */
    abierto?: boolean
  }
  let { pasos, abierto = false }: Props = $props()

  // svelte-ignore state_referenced_locally
  let desplegado = $state(abierto)
  let verDatos = $state<number | null>(null)

  const COLUMNAS = 'grid-template-columns: 1.5em minmax(0, 1.1fr) minmax(0, 1fr) 7.75em 3.5em 7em'
  const TONOS = {
    exito: 'bg-exito-fondo text-exito-texto',
    error: 'bg-error-fondo text-error-texto',
    aviso: 'bg-aviso-fondo text-aviso-texto',
  } as const
</script>

{#if pasos.length > 0}
  <button
    type="button"
    aria-expanded={desplegado}
    class="-mt-[0.625em] flex h-[2.75em] shrink-0 items-center gap-[0.375em] self-start border-0 bg-transparent px-[0.375em] text-[0.875em] font-semibold text-tinta-2"
    data-testid="asistente-uso"
    onclick={() => (desplegado = !desplegado)}
  >
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <path d={desplegado ? 'm6 9 6 6 6-6' : 'm9 6 6 6-6 6'} />
    </svg>
    <span class="underline underline-offset-4">{etiquetaUso(pasos.length)}</span>
  </button>
  {#if desplegado}
    <div role="table" aria-label="Datos usados" class="shrink-0 overflow-hidden rounded-[0.75em] border border-borde bg-white" data-testid="asistente-pasos">
      <div role="row" class="grid gap-[0.75em] border-b border-borde bg-suave px-[0.875em] py-[0.625em] text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase" style={COLUMNAS}>
        <span role="columnheader">N.º</span><span role="columnheader">Datos usados</span><span role="columnheader">Pedido</span>
        <span role="columnheader">Estado</span><span role="columnheader" class="text-right">Filas</span><span role="columnheader"></span>
      </div>
      {#each pasos as p (p.id)}
        {@const est = estadoDelPaso(p.estado)}
        {@const corto = nombreCorto(p.herramienta)}
        {@const ver = puedeVerDatos(p)}
        {@const motivo = motivoDelPaso(p)}
        <div role="row" class="grid min-h-[3.5em] items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em] last:border-b-0" style={COLUMNAS} data-testid="asistente-paso">
          <span role="cell" class="tabular-nums text-tinta-2">{p.numero}</span>
          <span role="cell" class="min-w-0">
            {#if corto}
              <span class="block truncate font-semibold">{corto}</span>
              <span class="block truncate text-[0.8125em] text-tinta-2">{p.herramienta}</span>
            {:else}
              <span class="block truncate font-semibold">{p.herramienta}</span>
            {/if}
          </span>
          <span role="cell" class="truncate text-[0.9375em] tabular-nums">{formatearPedido(p.argumentos)}</span>
          <span role="cell"><span class="rounded-[0.5em] px-[0.625em] py-[0.25em] text-[0.875em] font-bold whitespace-nowrap {TONOS[est.tono]}" data-testid="asistente-paso-estado">{est.texto}</span></span>
          <span role="cell" class="text-right tabular-nums">{ver || p.estado === 'OK' ? p.filas : '—'}</span>
          <span role="cell" class="flex justify-end">
            {#if ver}
              <button
                type="button"
                aria-expanded={verDatos === p.id}
                class="h-[2.75em] rounded-[0.5em] border border-borde bg-white px-[0.875em] text-[0.875em] font-semibold whitespace-nowrap text-tinta hover:bg-suave"
                data-testid="asistente-ver-datos"
                onclick={() => (verDatos = verDatos === p.id ? null : p.id)}>{verDatos === p.id ? 'Ocultar' : 'Ver datos'}</button
              >
            {/if}
          </span>
          {#if motivo}
            <span role="cell" class="-mt-[0.5em] pb-[0.625em] text-[0.9375em] font-bold text-error-texto" style="grid-column: 2 / -1" data-testid="asistente-paso-motivo">{motivo}</span>
          {/if}
        </div>
        {#if verDatos === p.id}
          {@const tabla = tablaDeResultado(p.resultado)}
          <div class="border-b border-superficie-2 bg-fondo p-[0.75em]">
            {#if tabla}<TablaResultado {tabla} etiqueta={corto ?? p.herramienta} />{/if}
          </div>
        {/if}
      {/each}
    </div>
  {/if}
{/if}
