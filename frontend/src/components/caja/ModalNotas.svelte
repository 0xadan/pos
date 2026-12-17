<script lang="ts">
  // «Notas» (T-PC4-08; RF-91, CP-72; dibujos Notas, NotasHechas, NotasVacia y NotasError): 760×620 con los chips
  // «Pendientes · N» y «Hechas», tarjetas con el texto entero y quién y cuándo, «Hecha» en las pendientes y la insignia
  // «✓ Ana · hoy 8:12» en las hechas; la lista se desplaza adentro y el pie dice «+ Nueva nota», que abre «Nueva nota»
  // encima. Para la caja es un solo modal (bandera `notas`): la lectura se ignora con error (RN-15); Esc cierra primero
  // «Nueva nota» (`volver`) y después la lista. La lista se pide al abrir y al cambiar de chip; no hay sondeo.
  import { onMount, tick } from 'svelte'
  import { pieNota } from '../../lib/notasTurno'
  import type { EstadoNotas } from '../../lib/notasTurnoApi'
  import { MENSAJE_ERROR_CARGAR, notasTurno } from '../../stores/notasTurno.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import ModalNotaNueva from './ModalNotaNueva.svelte'

  let { onCerrar }: { onCerrar: () => void } = $props()

  let dialogo: HTMLDivElement | undefined = $state()
  let chip = $state<EstadoNotas>('pendientes')
  let nueva = $state(false)
  let nuevaRef: { confirmar(): Promise<void>; ocupado(): boolean } | undefined = $state()

  const e = $derived(notasTurno.estado)
  const lista = $derived(chip === 'pendientes' ? e.pendientes : e.hechas)
  const conError = $derived(e.carga === 'error')
  const cantidadPendientes = $derived(chip === 'pendientes' && conError ? 0 : e.pendientes.length)

  onMount(() => {
    void notasTurno.cargar('pendientes')
    void tick().then(() => dialogo?.focus())
  })

  function elegirChip(c: EstadoNotas): void {
    if (nueva) return
    chip = c
    void notasTurno.cargar(c)
  }

  async function cerrarNueva(): Promise<void> {
    nueva = false
    await tick()
    dialogo?.focus()
  }

  async function alGuardar(): Promise<void> {
    chip = 'pendientes'
    await cerrarNueva()
  }

  /** Esc: con «Nueva nota» abierta la cierra (o espera si guarda) y devuelve true; si no, la caja cierra la lista. */
  export function volver(): boolean {
    if (!nueva) return false
    if (nuevaRef?.ocupado()) return true
    void cerrarNueva()
    return true
  }

  /** Enter: en «Nueva nota» la deja; en la lista con error, reintenta. */
  export async function confirmar(): Promise<void> {
    if (nueva) return await nuevaRef?.confirmar()
    if (conError) await notasTurno.cargar(chip)
  }

  const sinFoco = (ev: Event): void => ev.preventDefault()
</script>

<MarcoModal
  titulo="Notas"
  idTitulo="titulo-notas"
  testid="modal-notas"
  tamano="h-[38.75em] max-w-[47.5em]"
  claseCuerpo="flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
  bind:dialogo
  {onCerrar}
>
  <div class="flex flex-none gap-[0.5em]" role="tablist" aria-label="Notas">
    {#each [{ id: 'pendientes', texto: cantidadPendientes > 0 ? `Pendientes · ${cantidadPendientes}` : 'Pendientes' }, { id: 'hechas', texto: 'Hechas' }] as c (c.id)}
      {@const activo = chip === c.id}
      <button
        type="button"
        role="tab"
        tabindex="-1"
        aria-selected={activo}
        class="h-[3.2em] rounded-full px-[1.0667em] text-[0.9375em] font-semibold tabular-nums {activo
          ? 'border-2 border-foco bg-seleccion text-info-texto'
          : 'border border-borde bg-white text-tinta hover:bg-fondo'}"
        onmousedown={sinFoco}
        onclick={() => elegirChip(c.id as EstadoNotas)}>{c.texto}</button
      >
    {/each}
  </div>

  {#if chip === 'pendientes' && e.errorMarcar}
    <div
      class="flex h-[3.5em] flex-none items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo pr-[0.5em] pl-[0.75em] text-error-texto"
      role="alert"
    >
      <span class="flex size-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
      <span class="min-w-0 flex-1 text-[0.9375em] font-bold">{e.errorMarcar}</span>
      <button
        type="button"
        tabindex="-1"
        aria-label="Cerrar aviso"
        class="flex size-[2.75em] min-h-[44px] min-w-[44px] flex-none items-center justify-center rounded-[8px] text-[1.1em] text-inherit"
        onmousedown={sinFoco}
        onclick={() => notasTurno.limpiarErrorMarcar()}>✕</button
      >
    </div>
  {/if}

  {#if conError}
    <div
      class="flex h-[3.5em] flex-none items-center gap-[0.75em] rounded-[0.75em] border border-error-borde bg-error-fondo pr-[0.5em] pl-[0.75em] text-error-texto"
      role="alert"
    >
      <span class="flex size-[1.75em] flex-none items-center justify-center rounded-full bg-error font-black text-white" aria-hidden="true">✕</span>
      <span class="min-w-0 flex-1 text-[0.9375em] font-bold">{MENSAJE_ERROR_CARGAR}</span>
      <button
        type="button"
        tabindex="-1"
        class="min-h-[44px] flex-none rounded-[8px] border border-current bg-white px-[1em] text-[0.875em] font-bold text-inherit"
        onmousedown={sinFoco}
        onclick={() => void notasTurno.cargar(chip)}>Reintentar</button
      >
    </div>
  {:else if lista.length === 0}
    {#if e.carga === 'listo'}
      <div class="flex min-h-0 flex-1 flex-col items-center justify-center gap-[0.75em] text-tinta-3">
        <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M5 4h14v10l-5 6H5z"></path><path d="M14 20v-6h5"></path></svg>
        <p class="text-[1.125em] text-tinta-2">{chip === 'pendientes' ? 'No hay notas pendientes.' : 'No hay notas hechas.'}</p>
      </div>
    {/if}
  {:else}
    <ul class="flex min-h-0 flex-1 flex-col gap-[0.5em] overflow-y-auto" aria-label={chip === 'pendientes' ? 'Notas pendientes' : 'Notas hechas'}>
      {#each lista as n (n.id)}
        <li
          class="flex min-h-[5em] flex-none items-center gap-[1em] rounded-[0.75em] border border-borde bg-suave py-[0.75em] pr-[0.75em] pl-[1.25em]"
          data-testid="nota-tarjeta"
        >
          <div class="min-w-0 flex-1">
            <p class="text-[1.0625em] leading-[1.3] font-semibold wrap-anywhere">{n.texto}</p>
            <p class="mt-[0.1429em] text-[0.875em] text-tinta-2 tabular-nums">{pieNota({ ...n, hecha: false }, new Date())}</p>
          </div>
          {#if n.hecha}
            <span class="mr-[0.5714em] inline-flex h-6 flex-none items-center rounded-[8px] bg-exito-fondo px-[10px] text-[14px] leading-none font-bold whitespace-nowrap text-exito-texto tabular-nums">{pieNota(n, new Date())}</span>
          {:else}
            <button type="button" tabindex="-1" class="boton-secundario flex-none" onmousedown={sinFoco} onclick={() => void notasTurno.marcar(n.id)}>Hecha</button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}

  {#snippet pie()}
    <button type="button" tabindex="-1" class="boton-primario" onmousedown={sinFoco} onclick={() => (nueva = true)}>+ Nueva nota</button>
  {/snippet}
</MarcoModal>

{#if nueva}
  <ModalNotaNueva bind:this={nuevaRef} onListo={() => void alGuardar()} onCerrar={() => volver()} />
{/if}
