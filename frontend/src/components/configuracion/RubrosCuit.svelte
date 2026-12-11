<script lang="ts">
  // Rubros que puede facturar cada CUIT (RF-54, RN-21: con PIN del Dueño). Sin ninguno cargado el CUIT factura todos;
  // una vez configurado no se puede dejar vacío. T-PC3-05. Controles táctiles (ADR 0028).
  import { onMount } from 'svelte'
  import type { crearClienteFiscal } from '../../lib/fiscalApi'
  import type { Rubro } from '../../lib/productosApi'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, GUARDADO, mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'

  let {
    fiscal,
    cuit,
    rubros,
    pedirPin,
    onCerrar,
    aviso = '',
  }: {
    fiscal: ReturnType<typeof crearClienteFiscal>
    cuit: string
    rubros: () => Promise<Rubro[]>
    pedirPin: PedirPin
    onCerrar: () => void
    aviso?: string
  } = $props()

  const TACTIL = 'min-h-12 disabled:cursor-not-allowed disabled:opacity-50!'
  let dialogo: HTMLElement | undefined = $state()
  let lista = $state<Rubro[]>([])
  let guardados = $state<number[]>([])
  let marcados = $state<number[]>([])
  let cargado = $state(false)
  let estado = $state('')
  let error = $state('')
  let ocupado = $state(false)

  const sinRubros = $derived(cargado && guardados.length === 0)
  const igual = $derived(marcados.length === guardados.length && marcados.every((id) => guardados.includes(id)))

  onMount(() => {
    dialogo?.focus()
    void (async () => {
      try {
        const [rs, ids] = await Promise.all([rubros(), fiscal.leerRubros(cuit)])
        lista = rs.filter((r) => r.activo || ids.includes(r.id))
        guardados = ids
        marcados = [...ids]
        cargado = true
      } catch (e) {
        error = mensajeDe(e)
      }
    })()
  })

  function alternar(id: number, on: boolean): void {
    marcados = on ? [...marcados, id] : marcados.filter((x) => x !== id)
    estado = ''
  }

  async function guardar(): Promise<void> {
    if (ocupado || marcados.length === 0) return
    ocupado = true
    estado = ''
    error = ''
    const ids = [...marcados]
    try {
      if (!(await pedirPin((pin) => fiscal.guardarRubros(cuit, ids, pin)))) return
      guardados = ids
      estado = GUARDADO
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Tab' && dialogo !== undefined) {
      // Trampa de foco: Tab no sale del diálogo.
      const foco = [...dialogo.querySelectorAll<HTMLElement>('button, input, select, [tabindex]:not([tabindex="-1"])')].filter(
        (e) => !(e as HTMLButtonElement).disabled,
      )
      if (foco.length > 0) {
        const primero = foco[0]
        const ultimo = foco[foco.length - 1]
        const actual = document.activeElement
        if (ev.shiftKey && (actual === primero || actual === dialogo)) {
          ev.preventDefault()
          ultimo.focus()
        } else if (!ev.shiftKey && actual === ultimo) {
          ev.preventDefault()
          primero.focus()
        }
      }
    }
    if (ev.key === 'Escape' && !ocupado) {
      ev.preventDefault()
      onCerrar()
    }
  }
</script>

<div class="fixed inset-0 z-10 flex items-center justify-center overflow-y-auto bg-slate-900/50 p-4" role="presentation">
  <div
    bind:this={dialogo}
    class="max-h-full w-full max-w-lg overflow-y-auto rounded-xl bg-white p-6 shadow-xl"
    role="dialog"
    aria-modal="true"
    aria-labelledby="titulo-rubros-cuit"
    tabindex="-1"
    onkeydown={alTeclear}
  >
    <h2 id="titulo-rubros-cuit" class="text-2xl font-bold text-slate-900">Rubros habilitados: {cuit}</h2>
    {#if sinRubros}
      <p class="mt-2 rounded-lg bg-amber-100 px-3 py-2 font-medium text-amber-900" data-testid="aviso-sin-rubros">
        Sin rubros cargados: se pueden facturar todos los rubros.
      </p>
    {/if}
    <ul class="mt-3 grid grid-cols-1 gap-2 sm:grid-cols-2">
      {#each lista as r (r.id)}
        <li>
          <label class="flex min-h-12 items-center gap-3 rounded-lg border border-slate-300 px-3 text-base font-medium text-slate-800">
            <input
              type="checkbox"
              name={r.nombre}
              class="size-6"
              checked={marcados.includes(r.id)}
              disabled={ocupado}
              onchange={(ev) => alternar(r.id, ev.currentTarget.checked)}
            />
            {r.nombre}
          </label>
        </li>
      {/each}
    </ul>
    {#if cargado && marcados.length === 0}
      <p class="mt-3 rounded-lg bg-red-50 px-4 py-2 font-medium text-red-700" role="alert">Marcá al menos un rubro.</p>
    {/if}
    <div class="mt-4 flex flex-wrap gap-3">
      <button type="button" class="{CLASE_BOTON} {TACTIL}" disabled={ocupado || marcados.length === 0 || igual} onclick={() => void guardar()}>
        Guardar rubros
      </button>
      <button type="button" class="{CLASE_BOTON_SUAVE} {TACTIL}" disabled={ocupado} onclick={onCerrar}>Cerrar</button>
    </div>
    <Resultado {estado} error={error || aviso} />
  </div>
</div>
