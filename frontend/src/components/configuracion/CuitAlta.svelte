<script lang="ts">
  // «Nuevo CUIT» (RF-07, RN-21: con PIN del Dueño). La abren «Facturación y tope» y el alta de una cuenta de cobro
  // cuando todavía no hay ningún CUIT que facture (M103).
  import type { crearAdminCuentas } from '../../lib/cuentasApi'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { mensajeDe, type PedirPin } from './comun'

  let {
    admin,
    recargar,
    pedirPin,
    alCrear,
    onCerrar,
    aviso = '',
  }: {
    admin: ReturnType<typeof crearAdminCuentas>
    recargar: () => Promise<void>
    pedirPin: PedirPin
    /** Ya guardado y con la lista recargada; recibe el CUIT como se escribió. */
    alCrear: (cuit: string) => void | Promise<void>
    onCerrar: () => void
    aviso?: string
  } = $props()

  let cuit = $state('')
  let razon = $state('')
  let error = $state('')

  async function agregar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    const numero = cuit.trim()
    try {
      if (!(await pedirPin((pin) => admin.crearCuit(numero, razon.trim(), pin)))) return
      await recargar()
      await alCrear(numero)
    } catch (e) {
      error = mensajeDe(e)
    }
  }
</script>

<Ventana titulo="Nuevo CUIT" {onCerrar}>
  <form id="form-cuit" class="flex flex-col gap-2.5" onsubmit={agregar}>
    <Campo rotulo="CUIT" id="cuit-numero" inputmode="numeric" placeholder="Solo números" bind:value={cuit} data-foco-inicial />
    <Campo rotulo="Razón social" id="cuit-razon" bind:value={razon} />
  </form>
  {#if error || aviso}<Aviso tipo="error" titulo={error || aviso} rol="alert" />{/if}
  {#snippet pie()}
    <Boton onclick={onCerrar}>Volver</Boton>
    <Boton type="submit" form="form-cuit" variante="principal" icono="listo" aria-label="Agregar · PIN">Agregar</Boton>
  {/snippet}
</Ventana>
