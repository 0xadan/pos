<script module lang="ts">
  export const TEXTO_CUIT = 'Escribí los 11 números del CUIT.'

  /** Lo que se puede ver sin preguntarle al backend: que haya 11 números (con o sin guiones). */
  export function errorDeCuit(numero: string): string {
    return /^\d{11}$/.test(numero.replace(/[\s-]/g, '')) ? '' : TEXTO_CUIT
  }
</script>

<script lang="ts">
  // «Nuevo CUIT» (RF-07, RN-21: con PIN del Dueño). La abren «Facturación y tope» y el alta de una cuenta de cobro
  // cuando todavía no hay ningún CUIT que facture (M103).
  import { tick } from 'svelte'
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
  let errorCuit = $state('')
  let campoCuit: HTMLInputElement | undefined = $state()
  let ocupado = $state(false)

  // El cursor queda en el CUIT: se corrige sin mouse y Esc sigue cerrando la ventana.
  async function alCampo(): Promise<void> {
    await tick()
    campoCuit?.focus()
  }

  async function agregar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (ocupado) return
    const numero = cuit.trim()
    error = ''
    errorCuit = errorDeCuit(numero)
    if (errorCuit) return alCampo()
    ocupado = true
    try {
      if (!(await pedirPin((pin) => admin.crearCuit(numero, razon.trim(), pin)))) return
      await recargar()
      await alCrear(numero)
    } catch (e) {
      const mensaje = mensajeDe(e)
      if (mensaje.includes('CUIT válido')) errorCuit = TEXTO_CUIT
      else error = mensaje
      ocupado = false
      await alCampo()
    } finally {
      ocupado = false
    }
  }
</script>

<Ventana titulo="Nuevo CUIT" {onCerrar}>
  <form id="form-cuit" class="flex flex-col gap-2.5" onsubmit={agregar}>
    <Campo
      rotulo="CUIT"
      id="cuit-numero"
      inputmode="numeric"
      placeholder="Solo números"
      value={cuit}
      oninput={(ev) => ((cuit = ev.currentTarget.value), (errorCuit = ''))}
      error={errorCuit || null}
      bind:elemento={campoCuit}
      data-foco-inicial
    />
    <Campo rotulo="Razón social" id="cuit-razon" bind:value={razon} />
  </form>
  {#if error || aviso}<Aviso tipo="error" titulo={error || aviso} rol="alert" />{/if}
  {#snippet pie()}
    <Boton onclick={onCerrar}>Volver</Boton>
    <Boton type="submit" form="form-cuit" variante="principal" icono="listo" aria-label="Agregar · PIN" {ocupado}>{ocupado ? 'Agregando…' : 'Agregar'}</Boton>
  {/snippet}
</Ventana>
