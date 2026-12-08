<script lang="ts">
  // CUITs monotributistas (RF-07), con PIN (RN-21). T-PC1-24.
  import type { crearAdminCuentas, CuitMonotributo } from '../../lib/cuentasApi'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, CLASE_CAMPO, CLASE_SECCION, CLASE_TITULO, GUARDADO, SIN_CAMBIOS, mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'

  let {
    admin,
    cuits,
    recargar,
    pedirPin,
  }: {
    admin: ReturnType<typeof crearAdminCuentas>
    cuits: CuitMonotributo[]
    recargar: () => Promise<void>
    pedirPin: PedirPin
  } = $props()

  let editando = $state<CuitMonotributo | null>(null)
  let cuit = $state('')
  let razonSocial = $state('')
  let estado = $state('')
  let error = $state('')

  function limpiarForm(): void {
    editando = null
    cuit = ''
    razonSocial = ''
  }

  function editar(c: CuitMonotributo): void {
    editando = c
    cuit = c.cuit
    razonSocial = c.razonSocial
    estado = ''
    error = ''
  }

  async function conPin(accion: (pin: string) => Promise<unknown>): Promise<boolean> {
    estado = ''
    error = ''
    try {
      if (!(await pedirPin(accion))) return false
      await recargar()
      estado = GUARDADO
      return true
    } catch (e) {
      error = mensajeDe(e)
      return false
    }
  }

  async function enviar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    const numero = cuit.trim()
    const razon = razonSocial.trim()
    if (editando !== null && razon === editando.razonSocial) {
      estado = SIN_CAMBIOS
      return
    }
    const nuevo = editando === null
    if (await conPin((pin) => (nuevo ? admin.crearCuit(numero, razon, pin) : admin.modificarCuit(numero, razon, pin)))) limpiarForm()
  }
</script>

<section class={CLASE_SECCION} aria-label="CUITs">
  <h2 class={CLASE_TITULO}>CUITs</h2>
  <ul class="mt-3 divide-y divide-slate-200">
    {#each cuits as c (c.cuit)}
      <li class="flex items-center gap-3 py-2">
        <span class="font-mono">{c.cuit}</span>
        <span class="flex-1">{c.razonSocial}</span>
        {#if !c.activo}<span class="text-sm text-slate-500">dado de baja</span>{/if}
        <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => editar(c)}>Editar</button>
        <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => void conPin((pin) => admin.activarCuit(c.cuit, !c.activo, pin))}>
          {c.activo ? 'Dar de baja' : 'Reactivar'}
        </button>
      </li>
    {/each}
  </ul>
  <form class="mt-3 flex items-end gap-3" onsubmit={enviar}>
    <label class="block flex-1 font-medium text-slate-700">
      CUIT
      <input class={CLASE_CAMPO} inputmode="numeric" bind:value={cuit} disabled={editando !== null} />
    </label>
    <label class="block flex-2 font-medium text-slate-700">
      Razón social
      <input class={CLASE_CAMPO} bind:value={razonSocial} />
    </label>
    <button type="submit" class={CLASE_BOTON}>{editando === null ? 'Agregar' : 'Guardar'}</button>
    {#if editando !== null}
      <button type="button" class={CLASE_BOTON_SUAVE} onclick={limpiarForm}>Cancelar</button>
    {/if}
  </form>
  <Resultado {estado} {error} />
</section>
