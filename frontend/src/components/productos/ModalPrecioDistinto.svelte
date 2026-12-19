<script lang="ts">
  // «El precio es distinto» (RF-93, CP-79, boceto 08): el producto que se suma tiene otro precio (o costo) que el grupo.
  // Muestra los dos importes y avisa que al sumarlo toma los del grupo y se manda su etiqueta a imprimir. Los importes
  // son los que ya trae la pantalla; lo que vale lo decide el servidor al confirmar.
  import { formatearPantalla } from '../../lib/dinero'
  import { diferenciaConGrupo, type PrecioYCosto } from '../../lib/grupoPrecio'
  import { teclaModal } from '../configuracion/foco'
  import MarcoModal from '../marco/MarcoModal.svelte'

  interface Props {
    nombreGrupo: string
    productoPrecioCentavos: number | null
    productoCostoCentavos: number | null
    grupoPrecioCentavos: number | null
    grupoCostoCentavos: number | null
    alConfirmar: () => void
    alCancelar: () => void
    ocupado?: boolean
    error?: string | null
  }
  let { nombreGrupo, productoPrecioCentavos, productoCostoCentavos, grupoPrecioCentavos, grupoCostoCentavos, alConfirmar, alCancelar, ocupado = false, error = null }: Props = $props()

  const producto = $derived<PrecioYCosto>({ precioCentavos: productoPrecioCentavos, costoCentavos: productoCostoCentavos })
  const grupo = $derived<PrecioYCosto>({ precioCentavos: grupoPrecioCentavos, costoCentavos: grupoCostoCentavos })

  const d = $derived(diferenciaConGrupo(producto, grupo))
  const importe = (c: number | null): string => (c === null ? '—' : formatearPantalla(c))
  // Cuando el precio es el mismo y solo cambia el costo, las dos tarjetas muestran el costo.
  const soloCosto = $derived(!d.precioDistinto)
  const aqui = $derived(soloCosto ? producto.costoCentavos : producto.precioCentavos)
  const alla = $derived(soloCosto ? grupo.costoCentavos : grupo.precioCentavos)

  let dialogo = $state<HTMLDivElement>()
  let botonCancelar = $state<HTMLButtonElement>()
  // El foco empieza en «Cancelar»: Enter no cambia precios sin querer.
  $effect(() => {
    if (botonCancelar) botonCancelar.focus()
    else dialogo?.focus()
  })
</script>

<MarcoModal
  titulo={soloCosto ? 'El costo es distinto' : 'El precio es distinto'}
  onCerrar={alCancelar}
  ariaCerrar="Cerrar"
  tamano="max-w-[40em]"
  testid="modal-precio-distinto"
  claseCuerpo="flex flex-col gap-[0.875em] overflow-y-auto px-[1.5em] py-[1.25em]"
  bind:dialogo
  onkeydown={(ev) => teclaModal(ev, dialogo, alCancelar, ocupado)}
>
  <div class="grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-center gap-[0.625em]">
    <div class="rounded-[0.75em] border border-borde bg-suave px-[1em] py-[0.75em]">
      <span class="etiqueta-campo m-0">Este producto</span>
      <strong class="num block text-[2em] leading-[normal] font-extrabold" data-testid="precio-producto">{importe(aqui)}</strong>
    </div>
    <svg aria-hidden="true" class="size-[1.5em] text-tinta-2" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="M4 12h16M14 6l6 6-6 6" /></svg>
    <div class="rounded-[0.75em] border-2 border-marca bg-superficie px-[1em] py-[0.75em]">
      <span class="etiqueta-campo m-0">Grupo {nombreGrupo}</span>
      <strong class="num block text-[2em] leading-[normal] font-extrabold" data-testid="precio-grupo">{importe(alla)}</strong>
    </div>
  </div>
  {#if d.precioDistinto}
    <p class="m-0 text-[1.125em] leading-[1.4444]">
      Este producto está a <b>{importe(producto.precioCentavos)}</b> y el grupo a <b>{importe(grupo.precioCentavos)}</b>. Al sumarlo pasa a
      <b>{importe(grupo.precioCentavos)}</b> y se manda su etiqueta a imprimir.
    </p>
    {#if d.costoDistinto}
      <p class="m-0 text-[0.9375em] leading-[1.3333] text-tinta-2">También toma el costo del grupo: {importe(grupo.costoCentavos)} (hoy tiene {importe(producto.costoCentavos)}).</p>
    {/if}
  {:else}
    <p class="m-0 text-[1.125em] leading-[1.4444]">
      Este producto tiene el costo en <b>{importe(producto.costoCentavos)}</b> y el grupo en <b>{importe(grupo.costoCentavos)}</b>. Al sumarlo toma el costo del grupo.
    </p>
  {/if}
  {#if error}<p class="m-0 text-[0.875em] font-semibold text-error" role="alert">✕ {error}</p>{/if}
  {#snippet pie()}
    <button type="button" class="boton-secundario boton-18" bind:this={botonCancelar} onclick={alCancelar}>Cancelar</button>
    <button type="button" class="boton-primario boton-18" data-testid="sumar-al-grupo" disabled={ocupado} onclick={alConfirmar}>Sumar al grupo</button>
  {/snippet}
</MarcoModal>
