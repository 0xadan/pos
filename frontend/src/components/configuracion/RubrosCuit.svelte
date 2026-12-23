<script lang="ts">
  // Rubros que puede facturar cada CUIT (RF-54, RN-21: con PIN del Dueño). Sin ninguno cargado el CUIT factura todos;
  // una vez configurado no se puede dejar vacío. T-PC3-05. Controles táctiles (ADR 0028).
  // T-DIS-06: boceto ModalRubros (MarcoModal 640×460, ✕ en lugar de «Cerrar», una sola acción en el pie).
  import Candado from './Candado.svelte'
  import { onMount } from 'svelte'
  import type { crearClienteFiscal } from '../../lib/fiscalApi'
  import type { Rubro } from '../../lib/productosApi'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import { GUARDADO, mensajeDe, type PedirPin } from './comun'
  import { BOTON_PIE, recuperarFoco, teclaModal } from './foco'
  import Resultado from './Resultado.svelte'

  let {
    fiscal,
    cuit,
    nombre = '',
    rubros,
    pedirPin,
    onCerrar,
    aviso = '',
  }: {
    fiscal: ReturnType<typeof crearClienteFiscal>
    cuit: string
    /** Razón social: el lienzo 00f4 titula «Rubros que factura <nombre>». */
    nombre?: string
    rubros: () => Promise<Rubro[]>
    pedirPin: PedirPin
    onCerrar: () => void
    aviso?: string
  } = $props()

  let dialogo: HTMLDivElement | undefined = $state()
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
      void recuperarFoco(dialogo)
    }
  }

</script>

<MarcoModal
  titulo={nombre ? `Rubros que factura ${nombre}` : `Rubros habilitados: ${cuit}`}
  onCerrar={() => (ocupado ? undefined : onCerrar())}
  bind:dialogo
  tamano="h-[28.75em] max-w-[40em]"
  ariaCerrar="Cerrar"
  cerrarDeshabilitado={ocupado}
  onkeydown={(ev) => teclaModal(ev, dialogo, onCerrar, ocupado)}
>
  {#if sinRubros}
    <div class="flex shrink-0 items-center gap-[0.75em] rounded-[0.75em] border border-info-borde bg-info-fondo px-[0.75em] py-[0.625em] text-info-texto" data-testid="aviso-sin-rubros">
      <span aria-hidden="true" class="flex size-[1.75em] shrink-0 items-center justify-center rounded-full bg-foco font-black text-white">i</span>
      <span class="text-[0.9375em]"><strong>Sin rubros cargados:</strong> se pueden facturar todos los rubros.</span>
    </div>
  {/if}
  <!-- La lista se desplaza sola y el aviso queda fijo sobre el pie aunque haya muchos rubros (relevamiento completo 98). -->
  <ul class="m-0 grid min-h-0 list-none content-start grid-cols-2 gap-[0.625em] overflow-y-auto p-0" data-testid="lista-rubros">
    {#each lista as r (r.id)}
      <li>
        <label class="flex min-h-[3.5em] items-center gap-[0.75em] rounded-[0.75em] border px-[1em] font-semibold {marcados.includes(r.id) ? 'border-2 border-foco bg-seleccion' : 'border-borde bg-superficie'}">
          <input
            type="checkbox"
            name={r.nombre}
            class="m-0 size-[1.5em] flex-none accent-tinta"
            checked={marcados.includes(r.id)}
            disabled={ocupado}
            onchange={(ev) => alternar(r.id, ev.currentTarget.checked)}
          />
          {r.nombre}
        </label>
      </li>
    {/each}
  </ul>
  <div class="mt-auto flex shrink-0 flex-col gap-[0.5em]">
    {#if cargado && marcados.length === 0}
      <p class="m-0 text-[0.875em] font-semibold text-error" role="alert">✕ Marcá al menos un rubro.</p>
    {/if}
    <Resultado {estado} error={error || aviso} />
  </div>
  {#snippet pie()}
    <button type="button" class={BOTON_PIE} disabled={ocupado || marcados.length === 0 || igual} onclick={() => void guardar()} aria-label="Guardar rubros · PIN">
      <Candado />Guardar rubros
    </button>
  {/snippet}
</MarcoModal>
