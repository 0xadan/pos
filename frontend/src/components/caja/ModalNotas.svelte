<script lang="ts">
  // «Notas del turno» (T-PC4-08; RF-91, CP-72), lienzo C-Notas: «Nota nueva (hasta 200 letras)» arriba y una sola lista,
  // primero las pendientes (casilla para marcarlas «Hecha») y después las hechas, con quién y cuándo. Para la caja es un
  // solo modal (bandera `notas`): la lectura se ignora con error (RN-15). Las listas se piden al abrir; no hay sondeo.
  // El texto se cuenta en caracteres (code points, como el backend) y un salto de línea pegado pasa a espacio.
  import { onMount, tick } from 'svelte'
  import { largoNota, pieNota, puedeDejar, recortarAlTope, TOPE_NOTA, unaLinea } from '../../lib/notasTurno'
  import { MENSAJE_ERROR_CARGAR, notasTurno } from '../../stores/notasTurno.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Casilla from '../base/Casilla.svelte'
  import Ventana from '../base/Ventana.svelte'

  let { onCerrar }: { onCerrar: () => void } = $props()

  let texto = $state('')
  let campo: HTMLTextAreaElement | undefined = $state()

  const e = $derived(notasTurno.estado)
  const lista = $derived([...e.pendientes, ...e.hechas])
  const conError = $derived(e.carga === 'error')
  const habilitado = $derived(puedeDejar(texto) && !e.guardando)

  async function cargar(): Promise<void> {
    await notasTurno.cargar('hechas')
    // Las pendientes van últimas: el estado de carga que queda es el de lo que más importa.
    await notasTurno.cargar('pendientes')
  }

  onMount(() => {
    notasTurno.limpiarErrorCrear()
    void cargar()
  })

  function alEscribir(ev: Event): void {
    const el = ev.currentTarget as HTMLTextAreaElement
    const nuevo = recortarAlTope(unaLinea(el.value))
    if (el.value !== nuevo) {
      const pos = Math.min(el.selectionStart ?? nuevo.length, nuevo.length)
      el.value = nuevo
      el.setSelectionRange(pos, pos)
    }
    texto = nuevo
  }

  async function agregar(): Promise<void> {
    if (!habilitado) return
    if (await notasTurno.crear(texto.trim())) texto = ''
    await tick()
    campo?.focus()
  }

  /** Esc: mientras guarda no cierra (true); si no, la caja cierra la ventana. */
  export function volver(): boolean {
    return e.guardando
  }

  /** Enter: deja la nota escrita; con la lista en error y el campo vacío, reintenta. */
  export async function confirmar(): Promise<void> {
    if (puedeDejar(texto)) return await agregar()
    if (conError) await cargar()
  }

  const sinFoco = (ev: Event): void => ev.preventDefault()
</script>

<Ventana
  titulo="Notas del turno"
  tituloSufijo={conError ? '' : `${e.pendientes.length} ${e.pendientes.length === 1 ? 'pendiente' : 'pendientes'}`}
  idTitulo="titulo-notas"
  testid="modal-notas"
  tamano="max-w-130"
  cerrarDeshabilitado={e.guardando}
  {onCerrar}
>
  <div class="flex items-end gap-2.5">
    <Campo id="campo-nota" rotulo="Nota nueva (hasta {TOPE_NOTA} letras)" class="flex-1" value={texto}>
      <!-- Un renglón, pero `textarea`: un `input` se comería los saltos de línea pegados en vez de pasarlos a espacio. -->
      {#snippet children({ id })}
        <textarea
          bind:this={campo}
          {id}
          rows="1"
          value={texto}
          oninput={alEscribir}
          onkeydown={(ev) => ev.key === 'Enter' && ev.preventDefault()}
          spellcheck="false"
          autocomplete="off"
          class="sin-aro w-full min-w-0 resize-none overflow-hidden border-0 bg-transparent p-0 text-texto font-medium whitespace-nowrap outline-none"
        ></textarea>
      {/snippet}
    </Campo>
    <Boton variante="principal" tamano="encabezado" sinFoco icono="mas" ocupado={e.guardando} disabled={!habilitado} onclick={() => void agregar()}>{e.guardando ? 'Guardando…' : 'Agregar'}</Boton>
  </div>
  <!-- El lienzo no dibuja el contador: aparece recién al escribir. -->
  <p class="{texto === '' ? 'sr-only' : '-mt-2 m-0 text-right text-minimo text-tinta-suave tabular-nums'}" data-testid="nota-contador">{largoNota(texto)} / {TOPE_NOTA}</p>

  {#if e.errorCrear}
    <Aviso tipo="error" titulo={e.errorCrear} rol="alert" />
  {/if}
  {#if e.errorMarcar}
    <Aviso tipo="error" titulo={e.errorMarcar} rol="alert" accion={{ texto: 'Cerrar aviso', onclick: () => notasTurno.limpiarErrorMarcar() }} />
  {/if}

  {#if conError}
    <Aviso tipo="error" titulo={MENSAJE_ERROR_CARGAR} rol="alert" accion={{ texto: 'Reintentar', onclick: () => void cargar() }} />
  {:else if lista.length === 0}
    {#if e.carga === 'listo'}
      <p class="m-0 py-4 text-center text-control text-tinta-suave">No hay notas pendientes.</p>
    {/if}
  {:else}
    <ul class="m-0 max-h-80 list-none overflow-y-auto rounded-control border border-linea p-0" aria-label="Notas">
      {#each lista as n (n.id)}
        <li class="flex items-center min-h-11 gap-2.5 border-b border-linea-renglon px-3 py-1 last:border-b-0" data-testid="nota-tarjeta">
          <!-- svelte-ignore a11y_no_static_element_interactions -->
          <span class="flex shrink-0" onmousedown={sinFoco}>
            <Casilla etiqueta={n.hecha ? 'Hecha' : 'Marcar como hecha'} tabindex={-1} checked={n.hecha} disabled={n.hecha} onchange={() => void notasTurno.marcar(n.id)} />
          </span>
          <div class="min-w-0 flex-1">
            <p class="m-0 text-control wrap-anywhere {n.hecha ? 'text-tinta-suave line-through' : 'font-semibold'}">{n.texto}</p>
            <p class="m-0 text-minimo text-tinta-suave tabular-nums">{pieNota(n, new Date())}</p>
          </div>
        </li>
      {/each}
    </ul>
  {/if}

  {#snippet pie()}
    <Boton sinFoco disabled={e.guardando} onclick={onCerrar}>Cerrar</Boton>
  {/snippet}
</Ventana>
