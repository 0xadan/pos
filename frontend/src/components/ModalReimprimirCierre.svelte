<script lang="ts">
  // Cierres (F6; supuesto 6; antes «Reimprimir cierre»): los últimos 10 Cierres Z, el más
  // reciente primero. ↑/↓ eligen, Enter reimprime (sale con «REIMPRESIÓN»),
  // Esc / Alt+V cierran. T-PC4-04: «Enviar resumen» en cada fila (RF-58) abre el resumen del turno encima; con él
  // abierto, Esc lo cierra a él primero y Enter no reimprime. Anda sin turno abierto. Modo MODAL (el lector se
  // ignora). Plan T-PC1-18, tanda 3. T-DIS-04 (relevamiento §20.2): marco tipo
  // Espera (780 de ancho, sin pie) con filas de 80 px y «Reimprimir» por fila.
  import ErrorCarga from './caja/ErrorCarga.svelte'
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type CierreListado } from '../lib/cajaApi'
  import { textoDiferenciaLienzo, tipoDiferencia } from '../lib/cierre'
  import { api } from '../stores/sesion.svelte'
  import MarcoModal from './marco/MarcoModal.svelte'
  import ModalResumen from './salud/ModalResumen.svelte'

  let {
    onReimpreso,
    onEnviandoChange,
    onCerrar,
  }: {
    onReimpreso: (turnoId: number) => void
    onEnviandoChange?: (enviando: boolean) => void
    onCerrar: () => void
  } = $props()

  const caja = crearClienteCaja(api)
  const audio = crearAudioWeb()

  const fechaHora = new Intl.DateTimeFormat('es-AR', {
    timeZone: 'America/Argentina/Buenos_Aires',
    day: '2-digit',
    month: '2-digit',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
    hour12: false,
  })

  let dialogo: HTMLDivElement | undefined = $state()
  let lista: HTMLUListElement | undefined = $state()
  let cierres = $state<CierreListado[]>([])
  let seleccion = $state(0)
  let cargando = $state(true)
  let enviando = $state(false)
  let error = $state<string | null>(null)
  /** La lista no se pudo traer: se dice y se ofrece reintentar, no se muestra como vacía. */
  let fallaCarga = $state(false)
  /** Turno cuyo resumen está abierto encima, o null. */
  let resumenDe = $state<number | null>(null)

  function mensajeError(e: unknown): string {
    if (e instanceof ErrorApi) return e.codigo === 'sin_conexion' ? MENSAJE_SIN_CONEXION : e.message
    return MENSAJE_GENERICO
  }

  async function cargar(): Promise<void> {
    cargando = true
    error = null
    fallaCarga = false
    try {
      cierres = await caja.listarCierres()
      seleccion = 0
    } catch (e) {
      audio.error()
      error = mensajeError(e)
      fallaCarga = true
    } finally {
      cargando = false
    }
  }

  onMount(() => {
    const previo = document.activeElement instanceof HTMLElement ? document.activeElement : null
    dialogo?.focus()
    void cargar()
    return () => {
      onEnviandoChange?.(false)
      if (previo?.isConnected && document.activeElement === document.body) previo.focus()
    }
  })

  $effect(() => {
    if (seleccion < 0 || !lista) return
    const el = lista.children[seleccion] as HTMLElement | undefined
    el?.scrollIntoView?.({ block: 'nearest' })
  })

  /** Esc / Alt+V: con el resumen abierto, cierra solo ese. */
  export function volver(): boolean {
    if (resumenDe === null) return false
    resumenDe = null
    return true
  }

  export function moverSeleccion(delta: -1 | 1): void {
    if (cierres.length === 0 || resumenDe !== null) return
    seleccion = Math.max(0, Math.min(cierres.length - 1, seleccion + delta))
  }

  export async function confirmar(): Promise<void> {
    if (enviando || cargando || resumenDe !== null) return
    const c = cierres[seleccion]
    if (c === undefined) {
      audio.error()
      error = 'Todavía no hay cierres para reimprimir.'
      return
    }
    enviando = true
    onEnviandoChange?.(true)
    error = null
    try {
      await caja.reimprimirCierre(c.turnoId)
      onReimpreso(c.turnoId)
    } catch (e) {
      audio.error()
      error = mensajeError(e)
    } finally {
      enviando = false
      onEnviandoChange?.(false)
    }
  }
</script>

<MarcoModal
  titulo="Cierres"
  idTitulo="titulo-reimprimir-cierre"
  tamano="h-[27em] max-w-[48.75em]"
  bind:dialogo
  {onCerrar}
  cerrarDeshabilitado={enviando}
>
  {#if error && !(fallaCarga && cierres.length === 0)}
    <p class="shrink-0 rounded-[0.75em] bg-error-fondo px-[1em] py-[0.75em] font-semibold text-error-texto" role="alert">{error}</p>
  {/if}
  {#if cargando}
    <p class="py-[1.5em] text-center text-tinta-2">Cargando cierres…</p>
  {:else if fallaCarga && cierres.length === 0}
    <ErrorCarga mensaje={error ?? MENSAJE_GENERICO} testid="cierres-error-carga" onReintentar={() => void cargar()} />
  {:else if cierres.length === 0}
    <p class="flex flex-1 items-center justify-center rounded-[0.75em] bg-fondo text-[1.125em] text-tinta-2">Todavía no hay cierres.</p>
  {:else}
    <ul bind:this={lista} role="listbox" aria-label="Cierres Z" class="flex flex-col gap-[0.5em]">
      {#each cierres as c, i (c.turnoId)}
        {@const resaltada = i === seleccion}
        {@const tipo = tipoDiferencia(c.diferenciaCentavos)}
        <li
          data-testid="cierre-fila"
          role="option"
          aria-selected={resaltada}
          tabindex="-1"
          class="flex h-[5em] shrink-0 cursor-pointer items-center gap-[0.75em] rounded-[0.75em] border pl-[1.25em] pr-[0.75em] {resaltada
            ? 'border-2 border-foco bg-seleccion pl-[calc(1.25em-1px)] pr-[calc(0.75em-1px)]'
            : 'border-borde bg-suave'}"
          onclick={() => (seleccion = i)}
          onkeydown={() => {}}
        >
          <div class="min-w-0 flex-1">
            <p class="truncate text-[1.125em] font-bold tabular-nums">Cierre Nº {c.turnoId} · {fechaHora.format(new Date(c.cierre))}</p>
            <p class="flex items-center gap-[0.5em] text-[0.875em] tabular-nums text-tinta-2">
              <span>Abrió {fechaHora.format(new Date(c.apertura))}</span>
              <span>·</span>
              <span
                class="rounded-full px-[0.5em] py-[0.2857em] font-semibold {tipo === 'sin_diferencia'
                  ? 'bg-exito-fondo text-exito-texto'
                  : 'bg-aviso-fondo text-aviso-texto'}">{textoDiferenciaLienzo(c.diferenciaCentavos)}</span
              >
            </p>
          </div>
          <button
            type="button"
            tabindex="-1"
            class="boton-secundario shrink-0"
            data-testid="cierre-enviar-resumen"
            onmousedown={(ev) => ev.preventDefault()}
            onclick={(ev) => {
              ev.stopPropagation()
              seleccion = i
              resumenDe = c.turnoId
            }}>Enviar resumen</button
          >
          <button
            type="button"
            tabindex="-1"
            class="h-[3.5em] shrink-0 rounded-[0.625em] bg-marca px-[1.25em] font-bold text-white hover:bg-marca-oscuro disabled:opacity-60"
            disabled={enviando}
            onmousedown={(ev) => ev.preventDefault()}
            onclick={(ev) => {
              ev.stopPropagation()
              seleccion = i
              void confirmar()
            }}>Reimprimir</button
          >
        </li>
      {/each}
    </ul>
  {/if}
</MarcoModal>

{#if resumenDe !== null}
  <ModalResumen turnoId={resumenDe} onCerrar={() => (resumenDe = null)} />
{/if}
