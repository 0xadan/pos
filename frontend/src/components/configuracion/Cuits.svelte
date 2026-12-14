<script lang="ts">
  // CUITs monotributistas (RF-07), con PIN (RN-21). T-PC1-24.
  // T-DIS-06: boceto ConfigFacturacion (una tarjeta por CUIT con su insignia y tarjeta «Nuevo CUIT» debajo).
  import type { crearAdminCuentas, CuitMonotributo } from '../../lib/cuentasApi'
  import type { CuitFiscal } from '../../lib/fiscalApi'
  import { insigniaCertificado } from '../../lib/configuracionVista'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import { CLASE_BOTON, CLASE_BOTON_SUAVE, CLASE_SECCION, GUARDADO, SIN_CAMBIOS, mensajeDe, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let {
    admin,
    cuits,
    recargar,
    pedirPin,
    fiscal = [],
    abrirFiscal,
    abrirRubros,
  }: {
    admin: ReturnType<typeof crearAdminCuentas>
    cuits: CuitMonotributo[]
    recargar: () => Promise<void>
    pedirPin: PedirPin
    fiscal?: CuitFiscal[]
    abrirFiscal?: (cuit: string, origen: HTMLElement) => void
    abrirRubros?: (cuit: string, origen: HTMLElement) => void
  } = $props()

  const fiscalDe = (cuit: string): CuitFiscal | undefined => fiscal.find((f) => f.cuit === cuit)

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

<SeccionConfig titulo="Facturación" region="CUITs" descripcion="Los CUIT que facturan. Cada cuenta de cobro factura con el suyo. Los cambios piden el PIN del Dueño.">
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}
  <ul class="m-0 flex shrink-0 list-none flex-col gap-[0.75em] p-0">
    {#each cuits as c (c.cuit)}
      {@const f = fiscalDe(c.cuit)}
      {@const insignia = f ? insigniaCertificado(f.certificado) : null}
      <li class="flex items-center gap-[1em] rounded-[0.75em] border border-borde px-[1.125em] py-[1em] leading-[normal] {c.activo ? 'bg-superficie' : 'bg-suave'}">
        <div class="min-w-0 flex-1">
          <div class="truncate text-[1.125em] font-bold {c.activo ? '' : 'text-tinta-2'}" title={c.razonSocial}>{c.razonSocial}</div>
          <div class="mt-[0.25em] flex flex-wrap items-center gap-[0.5em] text-[0.875em] text-tinta-2">
            <span class="tabular-nums">CUIT {c.cuit}</span>
            {#if insignia}<span class="text-[1.1429em]"><Insignia tono={insignia.tono} texto={insignia.texto} testid="alerta-certificado" /></span>{/if}
            {#if !c.activo}<span class="text-[1.1429em]"><Insignia tono="neutra" texto="Dado de baja" /></span>{/if}
          </div>
        </div>
        <div class="flex shrink-0 flex-wrap items-center justify-end gap-[1em]">
          {#if f}
            <button type="button" class={CLASE_BOTON_SUAVE} onclick={(ev) => abrirFiscal?.(c.cuit, ev.currentTarget)}>Datos fiscales</button>
          {/if}
          {#if abrirRubros}
            <button type="button" class={CLASE_BOTON_SUAVE} onclick={(ev) => abrirRubros(c.cuit, ev.currentTarget)}>Rubros habilitados</button>
          {/if}
          <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => editar(c)}>Editar</button>
          <button type="button" class={CLASE_BOTON_SUAVE} onclick={() => void conPin((pin) => admin.activarCuit(c.cuit, !c.activo, pin))}>
            {c.activo ? 'Dar de baja' : 'Reactivar'}
          </button>
        </div>
      </li>
    {/each}
  </ul>
  <form class="{CLASE_SECCION} shrink-0 gap-[0.625em] px-[1.125em] py-[1em]" aria-labelledby="titulo-form-cuit" onsubmit={enviar}>
    <h3 id="titulo-form-cuit" class="etiqueta-campo m-0">{editando === null ? 'Nuevo CUIT' : `Editar CUIT ${editando.cuit}`}</h3>
    <div class="grid grid-cols-[15em_minmax(0,1fr)_auto] items-end gap-[0.75em]">
      <CampoGestion etiqueta="CUIT" para="cuit-numero">
        <input id="cuit-numero" class="campo-gestion h-[2.8235em]" inputmode="numeric" placeholder="Solo números" bind:value={cuit} disabled={editando !== null} />
      </CampoGestion>
      <CampoGestion etiqueta="Razón social" para="cuit-razon">
        <input id="cuit-razon" class="campo-gestion h-[2.8235em]" bind:value={razonSocial} />
      </CampoGestion>
      <div class="flex gap-[0.75em]">
        {#if editando !== null}
          <button type="button" class="boton-gestion" onclick={limpiarForm}>Cancelar</button>
        {/if}
        <button type="submit" class={CLASE_BOTON}>{editando === null ? 'Agregar' : 'Guardar'}</button>
      </div>
    </div>
  </form>
</SeccionConfig>
