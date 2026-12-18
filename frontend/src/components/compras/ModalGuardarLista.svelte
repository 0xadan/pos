<script lang="ts">
  // «Guardar lista» (RF-17, CU-03, RN-17; dibujos Almacén ListaGuardar y ListaGuardarErrorFecha, 640×460): proveedor,
  // «Vigente desde» (hoy por defecto, no futura) y la frase de la cotización. Guardar una lista no cambia costos ni
  // precios. El error de fecha (local o 400 de la API) se ve acá adentro. Plan T-PC6-01, tanda 4.
  import { onMount } from 'svelte'
  import { textoGuardarCotizaciones } from '../../lib/listaVista'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    proveedor: string
    vigencia: string
    cantidad: number
    error: string | null
    guardando: boolean
    alCambiarVigencia: (fecha: string) => void
    alVolver: () => void
    alGuardar: () => void
  }
  let { proveedor, vigencia, cantidad, error, guardando, alCambiarVigencia, alVolver, alGuardar }: Props = $props()

  let campo = $state<HTMLInputElement>()

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      alVolver()
    }
  }

  onMount(() => campo?.focus())
</script>

<svelte:window onkeydown={alTeclear} />

<MarcoModal titulo="Guardar lista" onCerrar={alVolver} tamano="h-[28.75em] max-w-[40em]" ariaCerrar="Volver a la lista" testid="modal-guardar-lista">
  <form
    class="contents"
    id="form-guardar-lista"
    onsubmit={(ev) => {
      ev.preventDefault()
      if (!guardando) alGuardar()
    }}
  >
    <div class="flex shrink-0 items-baseline gap-[0.75em] rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]">
      <span class="text-tinta-2">Proveedor</span>
      <span class="text-[1.25em] font-bold" data-testid="guardar-proveedor">{proveedor}</span>
    </div>
    <div class="flex shrink-0 flex-col">
      <label class="etiqueta-campo" for="guardar-vigencia">Vigente desde</label>
      <input
        id="guardar-vigencia"
        bind:this={campo}
        class="campo-gestion w-[16.25em] [&::-webkit-calendar-picker-indicator]:hidden"
        type="date"
        value={vigencia}
        data-testid="guardar-vigencia"
        oninput={(ev) => alCambiarVigencia(ev.currentTarget.value)}
        onclick={(ev) => {
          try {
            ev.currentTarget.showPicker()
          } catch {
            // Sin calendario (navegador viejo o sin gesto): se escribe la fecha igual.
          }
        }}
      />
      {#if error !== null}
        <p class="m-0 mt-[0.5em] flex items-center gap-[0.5em] text-[0.9375em] font-bold text-error" role="alert" data-testid="guardar-error"><span aria-hidden="true">✕</span>{error}</p>
      {/if}
    </div>
    <p class="m-0 shrink-0 rounded-[0.75em] bg-fondo px-[1em] py-[0.75em]" data-testid="guardar-frase">Es una cotización. No cambia costos ni precios.</p>
  </form>

  {#snippet pie()}
    <button type="button" class="boton-secundario boton-60" data-testid="guardar-volver" onclick={alVolver}>Volver</button>
    <button type="submit" form="form-guardar-lista" class="boton-primario" data-testid="guardar-confirmar" disabled={guardando || cantidad === 0}>{guardando ? 'Guardando…' : textoGuardarCotizaciones(cantidad)}</button>
  {/snippet}
</MarcoModal>
