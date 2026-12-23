<script lang="ts">
  // CUITs monotributistas (RF-07), con PIN (RN-21). T-PC1-24.
  // T-DIS-06: boceto ConfigFacturacion (una tarjeta por CUIT con su insignia y tarjeta «Nuevo CUIT» debajo).
  import type { crearAdminCuentas, CuitMonotributo } from '../../lib/cuentasApi'
  import type { CuitFiscal } from '../../lib/fiscalApi'
  import { insigniaCertificado } from '../../lib/configuracionVista'
  import CampoGestion from '../gestion/CampoGestion.svelte'
  import FilaPanel from '../gestion/FilaPanel.svelte'
  import { cuitConGuiones } from '../../lib/conciliacionVista'
  import { crearClienteFiscal } from '../../lib/fiscalApi'
  import { crearClienteTope, type ResumenTope } from '../../lib/topeApi'
  import { api } from '../../stores/sesion.svelte'
  import CuitFicha from './CuitFicha.svelte'
  import PanelFicha from '../gestion/PanelFicha.svelte'
  import TopesCategoria from './TopesCategoria.svelte'
  import { onMount } from 'svelte'
  import { textoPorcentajePB } from '../../lib/topeVista'
  import Candado from './Candado.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import { CLASE_BOTON, GUARDADO, SIN_CAMBIOS, mensajeDe, type ConfirmarAccion, type PedirPin } from './comun'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'

  let {
    admin,
    cuits,
    recargar,
    pedirPin,
    fiscal = [],
    abrirRubros,
    abrirCertificado,
    modoTopes = false,
    entorno = '',
  }: {
    admin: ReturnType<typeof crearAdminCuentas>
    cuits: CuitMonotributo[]
    recargar: () => Promise<void>
    pedirPin: PedirPin
    fiscal?: CuitFiscal[]
    abrirRubros?: (cuit: string, origen: HTMLElement) => void
    abrirCertificado?: (cuit: string, origen: HTMLElement) => void
    /** Pantalla «Tope anual»: la misma lista y ficha, con los topes por categoría dentro de la ficha. */
    modoTopes?: boolean
    entorno?: string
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

  async function conPin(accion: (pin: string) => Promise<unknown>, confirmar?: ConfirmarAccion): Promise<boolean> {
    estado = ''
    error = ''
    try {
      if (!(await pedirPin(accion, undefined, confirmar))) return false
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
    if (await conPin((pin) => (nuevo ? admin.crearCuit(numero, razon, pin) : admin.modificarCuit(numero, razon, pin)))) {
      limpiarForm()
      elegido = numero
    }
  }

  // Lista de 270 a la izquierda y ficha del CUIT elegido a la derecha (lienzo 00f4: CuitListaPanel y CuitFichaPanel).
  let elegido = $state<string | 'nuevo' | null>(null)
  const actual = $derived(elegido === 'nuevo' ? null : (cuits.find((c) => c.cuit === elegido) ?? cuits[0] ?? null))
  const modoNuevo = $derived(elegido === 'nuevo' || cuits.length === 0)

  // Tope anual de cada CUIT: lo calcula el backend (`/api/fiscal/tope`), la ficha solo lo muestra.
  const clienteTope = crearClienteTope(api)
  const fiscalApi = crearClienteFiscal(api)
  let resumen = $state<ResumenTope | null>(null)
  async function cargarResumen(): Promise<void> {
    try {
      resumen = await clienteTope.resumen()
    } catch {
      resumen = null
    }
  }
  const topeActual = $derived(actual ? (resumen?.cuits.find((t) => t.cuit === actual.cuit) ?? null) : null)

  // Una sola marca en la fila, la más urgente: baja, certificado o tope.
  function chip(c: CuitMonotributo): { tono: 'neutra' | 'aviso' | 'error'; texto: string; testid?: string } | null {
    if (!c.activo) return { tono: 'neutra', texto: 'Dada de baja' }
    const f = fiscalDe(c.cuit)
    const cert = f ? insigniaCertificado(f.certificado) : null
    if (cert && cert.tono !== 'exito') return { tono: cert.tono === 'error' ? 'error' : cert.tono === 'aviso' ? 'aviso' : 'neutra', texto: cert.texto, testid: 'alerta-certificado' }
    const t = resumen?.cuits.find((x) => x.cuit === c.cuit)
    if (t && (t.nivel === 'amarilla' || t.nivel === 'roja' || t.nivel === 'superado') && t.porcentajePB !== null) return { tono: t.nivel === 'amarilla' ? 'aviso' : 'error', texto: `! Tope al ${textoPorcentajePB(t.porcentajePB).replace('%', ' %')}` }
    return null
  }

  onMount(() => {
    if (cuits.length === 0) elegido = 'nuevo'
    void cargarResumen()
  })

  function nuevo(): void {
    limpiarForm()
    estado = ''
    error = ''
    elegido = 'nuevo'
  }
  function elegir(c: CuitMonotributo): void {
    limpiarForm()
    estado = ''
    error = ''
    elegido = c.cuit
  }
</script>

<SeccionConfig
  titulo="Facturación y tope"
  region={modoTopes ? 'Tope anual' : 'CUITs'}
  descripcion="Los CUIT que facturan. Cada cuenta de cobro factura con el suyo. Los cambios piden el PIN del Dueño."
>
  {#snippet accion()}
    {#if modoTopes}
      <a class="boton-gestion no-underline" href="#/configuracion/facturacion" data-testid="volver-facturacion">← Facturación y tope</a>
    {:else}
      <a class="boton-gestion no-underline" href="#/configuracion/tope-anual" data-testid="ir-tope-anual">Topes por categoría</a>
    {/if}
  {/snippet}
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}
  <div class="grid min-h-0 flex-1 grid-cols-[16.875em_minmax(0,1fr)] gap-[1em]" data-testid="cuits-con-panel">
    <div class="flex min-h-0 flex-col gap-[0.625em]">
      <nav class="min-h-0 flex-1 overflow-y-auto rounded-[1em] border border-borde bg-superficie" aria-label="Quién factura">
        <ul class="m-0 list-none p-0" data-testid="cuits-lista">
          {#each cuits as c (c.cuit)}
            {@const m = chip(c)}
            <li>
              <FilaPanel actual={!modoNuevo && actual?.cuit === c.cuit} onElegir={() => elegir(c)} testid="cuit-fila-{c.cuit}">
                <span class="block truncate text-[1.0625em] font-bold {c.activo ? '' : 'text-tinta-2'}" title={c.razonSocial}>{c.razonSocial}</span>
                <span class="block text-[0.875em] text-tinta-2 tabular-nums">CUIT {cuitConGuiones(c.cuit)}{fiscalDe(c.cuit)?.categoria ? ` · Cat. ${fiscalDe(c.cuit)?.categoria}` : ''}</span>
                {#if m}<span class="mt-[0.25em] block"><Insignia tono={m.tono} texto={m.texto} testid={m.testid} /></span>{/if}
              </FilaPanel>
            </li>
          {/each}
        </ul>
      </nav>
      <button type="button" class="boton-gestion" onclick={nuevo} data-testid="cuit-agregar">+ Agregar CUIT</button>
    </div>

    {#if modoNuevo || editando !== null}
      <PanelFicha etiqueta="Datos del CUIT" titulo={editando === null ? 'Nuevo CUIT' : `Editar CUIT ${editando.cuit}`} idTitulo="titulo-form-cuit">
        <form class="flex flex-col gap-[0.75em] p-[1.125em]" aria-labelledby="titulo-form-cuit" onsubmit={enviar}>
          <CampoGestion etiqueta="CUIT" para="cuit-numero">
            <input id="cuit-numero" class="campo-gestion h-[2.8235em]" inputmode="numeric" placeholder="Solo números" bind:value={cuit} disabled={editando !== null} />
          </CampoGestion>
          <CampoGestion etiqueta="Razón social" para="cuit-razon">
            <input id="cuit-razon" class="campo-gestion h-[2.8235em]" bind:value={razonSocial} />
          </CampoGestion>
          <div class="flex gap-[0.75em]">
            {#if editando !== null || cuits.length > 0}
              <button type="button" class="boton-gestion" onclick={() => {
                  // limpiarForm() deja `editando` en null: el CUIT al que se vuelve se anota antes.
                  const vuelta = editando?.cuit ?? cuits[0]?.cuit ?? null
                  limpiarForm()
                  elegido = vuelta
                }}>Cancelar</button>
            {/if}
            <button type="submit" class={CLASE_BOTON} aria-label="{editando === null ? 'Agregar' : 'Guardar'} · PIN"><Candado />{editando === null ? 'Agregar' : 'Guardar'}</button>
          </div>
        </form>
      </PanelFicha>
    {:else if actual}
      {#key actual.cuit}
        <CuitFicha
          c={actual}
          f={fiscalDe(actual.cuit)}
          tope={topeActual}
          aclaracion={resumen?.aclaracion ?? ''}
          {entorno}
          fiscal={fiscalApi}
          {pedirPin}
          {recargar}
          abrirCertificado={abrirCertificado ? (o) => abrirCertificado(actual.cuit, o) : undefined}
          items={[
            ...(abrirRubros ? [{ id: 'rubros', texto: 'Rubros habilitados', testid: 'cuit-rubros', onElegir: () => abrirRubros(actual.cuit, document.querySelector<HTMLElement>('[data-testid="cuit-menu"]') ?? document.body) }] : []),
            { id: 'editar', texto: 'Editar el nombre', testid: 'cuit-editar', onElegir: () => editar(actual) },
            { id: 'baja', texto: actual.activo ? 'Dar de baja' : 'Reactivar', peligro: actual.activo, testid: 'cuit-baja', onElegir: () => void conPin((pin) => admin.activarCuit(actual.cuit, !actual.activo, pin), actual.activo ? { titulo: `¿Dar de baja el CUIT ${actual.cuit}?`, texto: 'Sus cuentas dejan de facturar con este CUIT. Lo ya facturado queda guardado, y lo podés reactivar.', boton: 'Dar de baja', peligro: true } : undefined) },
          ]}
        >
          {#snippet topes()}
            {#if modoTopes}<TopesCategoria {pedirPin} alGuardar={() => void cargarResumen()} />{/if}
          {/snippet}
        </CuitFicha>
      {/key}
    {/if}
  </div>
</SeccionConfig>
