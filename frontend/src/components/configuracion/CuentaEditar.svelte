<script lang="ts">
  // «Cuenta nueva» (RF-07, RN-21: con PIN del Dueño). La edición de una cuenta vive en la ficha de «Cuentas de cobro»
  // (CuentaFicha); acá queda el alta, con los mismos datos que la ficha. La usa también el primer arranque.
  import type { ClienteCobrosFacturacion } from '../../lib/cobrosFacturacion'
  import type { ClienteCobrosRecibidos } from '../../lib/cobrosRecibidos'
  import { cuitConGuiones } from '../../lib/conciliacionVista'
  import type { crearAdminCuentas, CuentaCobro, CuitMonotributo, DatosCuenta } from '../../lib/cuentasApi'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Casilla from '../base/Casilla.svelte'
  import ListaElegir from '../base/ListaElegir.svelte'
  import Ventana from '../base/Ventana.svelte'
  import { mensajeDe, type PedirPin } from './comun'

  let {
    cuits,
    admin,
    recargar,
    pedirPin,
    onCerrar,
    aviso = '',
  }: {
    /** Siempre null: es el alta. */
    cuenta?: CuentaCobro | null
    cuits: CuitMonotributo[]
    admin: ReturnType<typeof crearAdminCuentas>
    recargar: () => Promise<void>
    pedirPin: PedirPin
    abrirMP?: (id: number) => void
    cobrosApi?: ClienteCobrosRecibidos
    facturacionApi?: ClienteCobrosFacturacion
    rubros?: () => Promise<Array<{ id: number; nombre: string }>>
    onCerrar: () => void
    aviso?: string
  } = $props()

  let nombre = $state('')
  let cuit = $state('')
  let alias = $state('')
  let cvu = $state('')
  let transferencia = $state(false)
  let qr = $state(false)
  let tarjeta = $state(false)
  let ocupado = $state(false)
  let error = $state('')

  async function agregar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (ocupado) return
    error = ''
    ocupado = true
    const d: DatosCuenta = {
      cuit,
      tipo: 'MANUAL',
      nombre: nombre.trim(),
      alias: alias.trim() || null,
      cvu: cvu.trim() || null,
      terminalId: null,
      admiteTransferencia: transferencia,
      admiteQr: qr,
      admiteTarjeta: tarjeta,
    }
    try {
      if (!(await pedirPin((pin) => admin.crearCuenta(d, pin)))) return
      await recargar()
      onCerrar()
    } catch (e) {
      error = mensajeDe(e)
    } finally {
      ocupado = false
    }
  }
</script>

<Ventana titulo="Nueva cuenta de cobro" tamano="max-w-168.5" cerrarDeshabilitado={ocupado} onCerrar={onCerrar}>
  <form id="form-cuenta-alta" class="flex flex-col gap-2.5" onsubmit={agregar}>
    <div class="grid grid-cols-[1fr_1.4fr] items-end gap-2">
      <Campo rotulo="Nombre" bind:value={nombre} data-foco-inicial />
      <ListaElegir rotulo="Negocio que factura" bind:value={cuit}>
        <option value="">Elegí…</option>
        {#each cuits.filter((c) => c.activo) as c (c.cuit)}
          <option value={c.cuit}>{c.razonSocial} · {cuitConGuiones(c.cuit)}</option>
        {/each}
      </ListaElegir>
    </div>
    <fieldset class="m-0 border-0 p-0">
      <legend class="p-0 text-minimo font-semibold text-tinta-suave">Con qué se cobra en esta cuenta</legend>
      <div class="flex flex-wrap gap-x-4.5">
        <Casilla class="min-h-7" texto="Transferencia" bind:checked={transferencia} />
        <Casilla class="min-h-7" texto="QR" bind:checked={qr} />
        <Casilla class="min-h-7" texto="Tarjeta" bind:checked={tarjeta} />
      </div>
    </fieldset>
    <div class="grid grid-cols-2 gap-2">
      <Campo rotulo="Alias" bind:value={alias} />
      <Campo rotulo="CVU" bind:value={cvu} inputmode="numeric" />
    </div>
    <p class="m-0 text-detalle text-tinta-suave">Después de agregarla, elegila en la lista para conectarla con Mercado Pago.</p>
  </form>
  {#if error || aviso}<Aviso tipo="error" titulo={error || aviso} rol="alert" />{/if}
  {#snippet pie()}
    <Boton disabled={ocupado} onclick={onCerrar}>Volver</Boton>
    <Boton type="submit" form="form-cuenta-alta" variante="principal" icono="listo" disabled={ocupado} aria-label="Agregar · PIN">Agregar</Boton>
  {/snippet}
</Ventana>
