<script lang="ts">
  // Conflicto al destrabar: ARCA tiene otro comprobante con ese número. Muestra lo de ARCA y lo propio lado a lado
  // y deja liberar el número con motivo y PIN (decisión 11). Documentos enmascarados. T-PC3-08.
  // T-DIS-06 carril D: boceto ModalConflicto (760×560, MarcoModal): tabla de modal y la fila distinta en negrita
  // con la insignia «≠ Distinto» (nunca solo el color). «Liberar el número» rojo lleno en el pie.
  import { onMount } from 'svelte'
  import { filasConflicto } from '../../lib/pendientes'
  import type { ConflictoArca } from '../../lib/pendientesApi'
  import { esTeclaVolver } from '../../lib/volver'
  import Insignia from '../gestion/Insignia.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'

  let {
    conflicto,
    alLiberar,
    alCancelar,
  }: {
    conflicto: ConflictoArca
    alLiberar: () => void
    alCancelar: () => void
  } = $props()

  // Foco inicial en el texto del cuerpo (sin aro), no en «Liberar el número» (peligro): un Enter al abrir no libera nada.
  let inicio: HTMLParagraphElement | undefined = $state()
  const filas = $derived(filasConflicto(conflicto.arca, conflicto.propio))
  const COLUMNAS = 'grid grid-cols-[10em_minmax(0,1fr)_minmax(0,1fr)_7.5em] items-center gap-[0.75em] px-[0.875em]'

  onMount(() => inicio?.focus())

  function alTeclear(ev: KeyboardEvent): void {
    if (esTeclaVolver(ev)) {
      ev.preventDefault()
      alCancelar()
    }
  }
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal
  titulo="ARCA tiene otro comprobante con ese número"
  onCerrar={alCancelar}
  tamano="h-[35em] max-w-[47.5em]"
  ariaCerrar="Cerrar"
  idTitulo="titulo-conflicto-arca"
>
  <p bind:this={inicio} tabindex="-1" class="sin-aro m-0 text-tinta-suave outline-none" data-testid="conflicto-inicio">Compará los datos. Si no es el mismo, podés liberar el número para poder reenviar o descartar.</p>
  <div class="shrink-0 overflow-hidden rounded-[0.75em] border border-borde bg-superficie" role="table" aria-label="ARCA y nuestro" data-testid="comparacion-conflicto">
    <div role="row" class="{COLUMNAS} border-b border-borde bg-suave py-[0.75em]">
      <span role="columnheader"><span class="sr-only">Dato</span></span>
      {#each ['ARCA', 'Nuestro'] as t (t)}
        <span role="columnheader" class="text-[0.8125em] font-bold tracking-[0.04em] text-tinta-2 uppercase">{t}</span>
      {/each}
      <span role="columnheader"><span class="sr-only">Diferencia</span></span>
    </div>
    {#each filas as f, i (f.etiqueta)}
      <div role="row" class="{COLUMNAS} {i < filas.length - 1 ? 'min-h-[3.3125em] border-b border-superficie-2' : 'min-h-[3.25em]'}" data-difiere={f.difiere ? 'si' : 'no'}>
        <span role="rowheader" class="text-tinta-2">{f.etiqueta}</span>
        <span role="cell" class="min-w-0 tabular-nums {f.difiere ? 'font-bold' : ''}">{f.arca}</span>
        <span role="cell" class="min-w-0 tabular-nums {f.difiere ? 'font-bold' : ''}">{f.propio}</span>
        <span role="cell">{#if f.difiere}<Insignia tono="error" texto="≠ Distinto" />{/if}</span>
      </div>
    {/each}
  </div>
  <p class="m-0 mt-auto rounded-[0.8em] bg-fondo px-[1.0667em] py-[0.8em] text-[0.9375em] text-tinta-suave">Liberar el número pide el motivo y el PIN del Dueño.</p>
  {#snippet pie()}
    <button type="button" class="boton-peligro" data-testid="liberar-numero" onclick={alLiberar}>Liberar el número</button>
  {/snippet}
</MarcoModal>
