<script lang="ts">
  // Cierres anteriores (F6; supuesto 6; lámina Z-Cierres-anteriores): los últimos 10 Cierres Z, el más reciente primero.
  // ↑/↓ eligen, Enter reimprime (sale con «REIMPRESIÓN»), Esc / Alt+V cierran. «Mandar resumen» (RF-58) abre el resumen
  // del turno encima; con él abierto, Esc lo cierra a él primero y Enter no reimprime. Anda sin turno abierto. Modo
  // MODAL (el lector se ignora).
  import ErrorCarga from './caja/ErrorCarga.svelte'
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO, MENSAJE_SIN_CONEXION } from '../lib/api'
  import { crearAudioWeb } from '../lib/audio'
  import { crearClienteCaja, type CierreListado } from '../lib/cajaApi'
  import { tipoDiferencia } from '../lib/cierre'
  import { formatearPantalla } from '../lib/dinero'
  import { operador } from '../stores/operador.svelte'
  import { api } from '../stores/sesion.svelte'
  import Aviso from './base/Aviso.svelte'
  import Boton from './base/Boton.svelte'
  import Ventana from './base/Ventana.svelte'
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
  // El resumen del día es solo del Dueño (T-NUE-23).
  const esDueno = $derived(operador.estado.rol === 'DUENO')

  const hora = new Intl.DateTimeFormat('es-AR', { timeZone: 'America/Argentina/Buenos_Aires', hour: '2-digit', minute: '2-digit', hour12: false })
  const fecha = new Intl.DateTimeFormat('en-CA', { timeZone: 'America/Argentina/Buenos_Aires', year: 'numeric', month: '2-digit', day: '2-digit' })

  /** «Hoy», «Ayer» o «20/12» (con el año si no es este). */
  function dia(iso: string): string {
    const f = fecha.format(new Date(iso))
    const hoy = fecha.format(new Date())
    if (f === hoy) return 'Hoy'
    if (f === fecha.format(new Date(Date.now() - 86_400_000))) return 'Ayer'
    const [a, m, d] = f.split('-')
    return a === hoy.slice(0, 4) ? `${d}/${m}` : `${d}/${m}/${a}`
  }

  function efectivo(diferencia: number): { texto: string; clase: string } {
    const tipo = tipoDiferencia(diferencia)
    if (tipo === 'sin_diferencia') return { texto: 'Sin diferencia', clase: 'text-tinta-suave' }
    const importe = formatearPantalla(Math.abs(diferencia))
    return tipo === 'faltante' ? { texto: `Faltaron ${importe}`, clase: 'text-error' } : { texto: `Sobraron ${importe}`, clase: 'text-atencion' }
  }

  let dialogo: HTMLDivElement | undefined = $state()
  let lista: HTMLDivElement | undefined = $state()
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

<Ventana
  titulo="Cierres anteriores"
  idTitulo="titulo-reimprimir-cierre"
  tamano="max-w-210"
  bind:dialogo
  {onCerrar}
  cerrarDeshabilitado={enviando}
>
  {#if error && !(fallaCarga && cierres.length === 0)}
    <Aviso tipo="error" texto={error} rol="alert" class="shrink-0" />
  {/if}
  {#if cargando}
    <p class="m-0 py-6 text-center text-panel text-tinta-suave" role="status">Cargando cierres…</p>
  {:else if fallaCarga && cierres.length === 0}
    <ErrorCarga mensaje={error ?? MENSAJE_GENERICO} testid="cierres-error-carga" onReintentar={() => void cargar()} />
  {:else if cierres.length === 0}
    <p class="m-0 py-6 text-center text-panel text-tinta-suave">Todavía no hay cierres.</p>
  {:else}
    <div class="shrink-0 overflow-x-auto rounded-control border border-linea text-control">
      <div class="min-w-170">
        <div class="sobre-azul flex h-6.5 items-center gap-2.5 bg-azul px-3 text-minimo font-bold text-white" aria-hidden="true">
          <span class="w-14">Día</span><span class="w-27.5">Horario</span><span class="w-15">Quién</span><span class="w-22.5 text-right">Vendido</span><span class="flex-1">Efectivo</span>
        </div>
        <div bind:this={lista} role="listbox" aria-label="Cierres Z">
          {#each cierres as c, i (c.turnoId)}
            {@const elegida = i === seleccion}
            {@const e = efectivo(c.diferenciaCentavos)}
            <div
              data-testid="cierre-fila"
              data-turno={c.turnoId}
              role="option"
              aria-selected={elegida}
              tabindex="-1"
              class="flex h-10 cursor-pointer items-center gap-2.5 border-b border-linea-renglon px-3 last:border-b-0 {elegida ? 'bg-azul-claro font-bold shadow-[inset_4px_0_0_var(--color-azul)]' : 'hover:bg-azul-muy-claro'}"
              onclick={() => (seleccion = i)}
              onkeydown={() => {}}
            >
              <span class="w-14 shrink-0">{dia(c.cierre)}</span>
              <span class="w-27.5 shrink-0 font-normal text-tinta-suave">{hora.format(new Date(c.apertura))} a {hora.format(new Date(c.cierre))}</span>
              <span class="w-15 shrink-0 truncate font-normal">{c.cerradoPor ?? '—'}</span>
              <b class="w-22.5 shrink-0 text-right">{c.vendidoCentavos === undefined ? '—' : formatearPantalla(c.vendidoCentavos)}</b>
              <span class="flex-1 font-semibold whitespace-nowrap {e.clase}" data-testid="cierre-efectivo">{e.texto}</span>
              <Boton
                tamano="chico"
                icono="impresora"
                sinFoco
                disabled={enviando}
                onclick={(ev: MouseEvent) => {
                  ev.stopPropagation()
                  seleccion = i
                  void confirmar()
                }}>Reimprimir</Boton
              >
              {#if esDueno}
                <Boton
                  tamano="chico"
                  sinFoco
                  data-testid="cierre-enviar-resumen"
                  onclick={(ev: MouseEvent) => {
                    ev.stopPropagation()
                    seleccion = i
                    resumenDe = c.turnoId
                  }}>Mandar resumen</Boton
                >
              {/if}
            </div>
          {/each}
        </div>
      </div>
    </div>
  {/if}
  {#snippet pie()}
    <Boton variante="principal" sinFoco disabled={enviando} onclick={onCerrar}>Cerrar</Boton>
  {/snippet}
</Ventana>

{#if resumenDe !== null}
  <ModalResumen turnoId={resumenDe} onCerrar={() => (resumenDe = null)} />
{/if}
