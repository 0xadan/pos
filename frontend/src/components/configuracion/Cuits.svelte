<script lang="ts">
  // «Facturación y tope» (RF-07, RF-09, RF-11, RF-70; láminas H-Facturacion-y-tope y H-Certificado-estados): a la
  // izquierda los negocios que facturan y los topes del monotributo; a la derecha la ficha del elegido. «Guardar» del
  // encabezado guarda lo cambiado con un PIN (RN-21). El alta de un CUIT va en su ventana.
  import { onMount, tick } from 'svelte'
  import { leerTopeConsumidorFinal } from '../../lib/cobrosFacturacion'
  import { cuitConGuiones } from '../../lib/conciliacionVista'
  import type { crearAdminCuentas, CuitMonotributo } from '../../lib/cuentasApi'
  import { formatearPantalla } from '../../lib/dinero'
  import { crearClienteFiscal, type CuitFiscal } from '../../lib/fiscalApi'
  import { alertaCertificado } from '../../lib/fiscalVista'
  import { crearClienteProductos } from '../../lib/productosApi'
  import { crearClienteTope, type ResumenTope } from '../../lib/topeApi'
  import { textoPorcentajePB, textoRecordatorio } from '../../lib/topeVista'
  import { api } from '../../stores/sesion.svelte'
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import Estado, { type TonoEstado } from '../base/Estado.svelte'
  import Panel from '../base/Panel.svelte'
  import Ventana from '../base/Ventana.svelte'
  import BotonGuardar from './BotonGuardar.svelte'
  import { mensajeDe, type ConfirmarAccion, type PedirPin } from './comun'
  import CuitFicha from './CuitFicha.svelte'
  import Resultado from './Resultado.svelte'
  import SeccionConfig from './SeccionConfig.svelte'
  import TopesCategoria from './TopesCategoria.svelte'

  let {
    admin,
    cuits,
    recargar,
    pedirPin,
    fiscal = [],
    abrirCertificado,
    entorno = '',
  }: {
    admin: ReturnType<typeof crearAdminCuentas>
    cuits: CuitMonotributo[]
    recargar: () => Promise<void>
    pedirPin: PedirPin
    fiscal?: CuitFiscal[]
    abrirCertificado?: (cuit: string, origen: HTMLElement) => void
    entorno?: string
  } = $props()

  const fiscalDe = (cuit: string): CuitFiscal | undefined => fiscal.find((f) => f.cuit === cuit)
  const clienteTope = crearClienteTope(api)
  const fiscalApi = crearClienteFiscal(api)
  const productos = crearClienteProductos(api)

  let estado = $state('')
  let error = $state('')
  let elegido = $state<string | null>(null)
  const actual = $derived(cuits.find((c) => c.cuit === elegido) ?? cuits[0] ?? null)
  let resumen = $state<ResumenTope | null>(null)
  let topeDni = $state<number | null>(null)
  let cambios = $state(false)
  let ficha = $state<ReturnType<typeof CuitFicha>>()
  let pendiente = $state<{ cuit: string } | null>(null)
  let alta = $state<{ cuit: string; razon: string; error: string } | null>(null)

  const topeActual = $derived(actual ? (resumen?.cuits.find((t) => t.cuit === actual.cuit) ?? null) : null)

  async function cargarResumen(): Promise<void> {
    try {
      resumen = await clienteTope.resumen()
    } catch {
      resumen = null
    }
  }

  onMount(() => {
    void cargarResumen()
    void leerTopeConsumidorFinal(api).then((t) => (topeDni = t))
    return anotarSinGuardar(() => cambios)
  })

  // Una sola marca en la fila, la más urgente: baja, certificado o tope.
  function marca(c: CuitMonotributo): { tono: TonoEstado; texto: string; testid?: string } | null {
    if (!c.activo) return { tono: 'apagado', texto: 'Dada de baja' }
    const f = fiscalDe(c.cuit)
    if (f) {
      const a = alertaCertificado(f.certificado)
      if (a.nivel === 'rojo') return { tono: 'error', texto: a.texto, testid: 'alerta-certificado' }
      if (a.nivel === 'ambar') return { tono: 'atencion', texto: `El certificado ${a.texto.charAt(0).toLowerCase()}${a.texto.slice(1)}`, testid: 'alerta-certificado' }
      if (a.nivel === 'gris') return { tono: 'error', texto: a.texto, testid: 'alerta-certificado' }
    }
    const t = resumen?.cuits.find((x) => x.cuit === c.cuit)
    if (t && t.porcentajePB !== null && (t.nivel === 'amarilla' || t.nivel === 'roja' || t.nivel === 'superado'))
      return { tono: t.nivel === 'amarilla' ? 'atencion' : 'error', texto: `${textoPorcentajePB(t.porcentajePB).replace('%', ' %')} del tope` }
    return null
  }

  function elegir(cuit: string): void {
    if (cuit === actual?.cuit) return
    if (cambios) {
      pendiente = { cuit }
      return
    }
    mostrar(cuit)
  }

  function mostrar(cuit: string): void {
    estado = ''
    error = ''
    cambios = false
    elegido = cuit
  }

  async function conPin(accion: (pin: string) => Promise<unknown>, mensaje: string, confirmar?: ConfirmarAccion): Promise<boolean> {
    estado = ''
    error = ''
    try {
      if (!(await pedirPin(accion, undefined, confirmar))) return false
      await recargar()
      estado = mensaje
      return true
    } catch (e) {
      error = mensajeDe(e)
      return false
    }
  }

  async function agregar(ev: SubmitEvent): Promise<void> {
    ev.preventDefault()
    if (!alta) return
    const numero = alta.cuit.trim()
    const razon = alta.razon.trim()
    try {
      if (!(await pedirPin((pin) => admin.crearCuit(numero, razon, pin)))) return
      await recargar()
      alta = null
      await tick()
      mostrar(numero)
      estado = 'Guardado.'
    } catch (e) {
      if (alta) alta.error = mensajeDe(e)
    }
  }

  function darBaja(c: CuitMonotributo): void {
    void conPin(
      (pin) => admin.activarCuit(c.cuit, !c.activo, pin),
      c.activo ? 'CUIT dado de baja.' : 'CUIT reactivado.',
      c.activo ? { titulo: `¿Dar de baja el CUIT ${c.cuit}?`, texto: 'Sus cuentas dejan de facturar con este CUIT. Lo ya facturado queda guardado, y lo podés reactivar.', boton: 'Dar de baja', peligro: true } : undefined,
    )
  }

  // La recategorización vence el 5 de febrero o de agosto: el mes anterior toca revisar.
  const recordatorio = $derived.by(() => {
    const vence = resumen?.recordatorio?.vence
    if (!vence) return null
    const mes = Number(vence.split('-')[1])
    const anterior = new Intl.DateTimeFormat('es-AR', { month: 'long', timeZone: 'UTC' }).format(new Date(Date.UTC(2026, (mes + 10) % 12, 1)))
    const facturado = actual ? resumen?.cuits.find((t) => t.cuit === actual.cuit) : undefined
    return {
      titulo: `En ${anterior} toca revisar la categoría.`,
      texto: `${textoRecordatorio(vence).replace('Recategorización hasta el', 'La recategorización vence el')}.${facturado ? ` Llevale al contador lo facturado en 12 meses: ${formatearPantalla(facturado.facturadoCentavos)}.` : ''}`,
    }
  })
</script>

<SeccionConfig titulo="Facturación y tope" claseCuerpo="flex gap-3">
  {#snippet accion()}
    {#if actual}
      {#if cambios}
        <span class="flex items-center gap-1.5 text-control font-semibold text-atencion" role="status"><span aria-hidden="true" class="size-2 rounded-full bg-atencion"></span>Cambios sin guardar</span>
      {/if}
      <BotonGuardar inactivo={!cambios} onclick={() => void ficha?.guardar()} etiqueta="Guardar datos · PIN" testid="cuit-guardar" />
    {/if}
  {/snippet}
  {#snippet avisos()}<Resultado {estado} {error} />{/snippet}

  <div class="flex min-h-0 w-82.5 shrink-0 flex-col gap-3 overflow-y-auto max-xl:w-72" data-testid="cuits-con-panel">
    <Panel titulo="Negocios · {cuits.length}" class="shrink-0" claseCuerpo="flex flex-col">
      <ul class="m-0 list-none p-0" data-testid="cuits-lista">
        {#each cuits as c (c.cuit)}
          {@const m = marca(c)}
          {@const sel = actual?.cuit === c.cuit}
          <li class="flex">
            <button
              type="button"
              class="w-full cursor-pointer border-0 border-b border-solid border-linea-renglon px-2.5 py-2 text-left text-texto text-tinta {sel ? 'bg-azul-claro shadow-[inset_4px_0_0_var(--color-azul)]' : 'bg-transparent hover:bg-azul-muy-claro'}"
              aria-current={sel ? 'true' : undefined}
              data-testid="cuit-fila-{c.cuit}"
              onclick={() => elegir(c.cuit)}
            >
              <span class="block truncate font-bold">{c.razonSocial}</span>
              <span class="block text-minimo text-tinta-suave">CUIT {cuitConGuiones(c.cuit)}</span>
              {#if m}<Estado tono={m.tono} texto={m.texto} testid={m.testid} />{/if}
            </button>
          </li>
        {/each}
      </ul>
      <div class="p-3">
        <Boton tamano="encabezado" icono="mas" data-testid="cuit-agregar" onclick={() => (alta = { cuit: '', razon: '', error: '' })}>Agregar un CUIT</Boton>
      </div>
    </Panel>
    <Panel titulo="Topes del monotributo" class="shrink-0 grow">
      <TopesCategoria {pedirPin} categoria={actual ? (fiscalDe(actual.cuit)?.categoria ?? '') : ''} alGuardar={() => void cargarResumen()} />
      {#if recordatorio}<Aviso tipo="atencion" titulo={recordatorio.titulo} texto={recordatorio.texto} />{/if}
    </Panel>
  </div>

  {#if actual}
    {#key actual.cuit}
      <CuitFicha
        bind:this={ficha}
        bind:cambios
        c={actual}
        f={fiscalDe(actual.cuit)}
        tope={topeActual}
        {entorno}
        fiscal={fiscalApi}
        {admin}
        {pedirPin}
        {recargar}
        {topeDni}
        rubros={() => productos.listarRubros(false)}
        onTopeCambiado={() => void cargarResumen()}
        abrirCertificado={abrirCertificado ? (o) => abrirCertificado(actual.cuit, o) : undefined}
        onResultado={(r) => {
          estado = r.estado ?? ''
          error = r.error ?? ''
        }}
      >
        {#snippet pie()}
          <div class="flex shrink-0 items-center gap-2">
            {#if actual.activo}
              <!-- No está en la lámina: al pie y discreto, es la única forma de dar de baja un CUIT. -->
              <Boton variante="fantasma" tamano="chico" data-testid="cuit-baja" onclick={() => darBaja(actual)}>Dar de baja este CUIT</Boton>
            {:else}
              <Boton data-testid="cuit-baja" onclick={() => darBaja(actual)}>Reactivar</Boton>
              <p class="m-0 text-detalle text-tinta-suave">Dado de baja: no factura.</p>
            {/if}
          </div>
        {/snippet}
      </CuitFicha>
    {/key}
  {:else}
    <p class="m-0 flex-1 text-control text-tinta-suave">Todavía no hay negocios que facturen. Agregá un CUIT.</p>
  {/if}
</SeccionConfig>

{#if alta}
  <Ventana titulo="Nuevo CUIT" onCerrar={() => (alta = null)}>
    <form id="form-cuit" class="flex flex-col gap-2.5" onsubmit={agregar}>
      <Campo rotulo="CUIT" id="cuit-numero" inputmode="numeric" placeholder="Solo números" bind:value={alta.cuit} data-foco-inicial />
      <Campo rotulo="Razón social" id="cuit-razon" bind:value={alta.razon} />
    </form>
    {#if alta.error}<Aviso tipo="error" titulo={alta.error} rol="alert" />{/if}
    {#snippet pie()}
      <Boton onclick={() => (alta = null)}>Volver</Boton>
      <Boton type="submit" form="form-cuit" variante="principal" icono="listo" aria-label="Agregar · PIN">Agregar</Boton>
    {/snippet}
  </Ventana>
{/if}

{#if pendiente}
  <Ventana titulo="Hay cambios sin guardar" onCerrar={() => (pendiente = null)}>
    <p class="m-0">Si seguís, se pierde lo que cambiaste en este negocio.</p>
    {#snippet pie()}
      <Boton data-foco-inicial onclick={() => (pendiente = null)}>Seguir editando</Boton>
      <Boton
        variante="peligro"
        onclick={() => {
          const cuit = pendiente!.cuit
          pendiente = null
          mostrar(cuit)
        }}>Salir sin guardar</Boton
      >
    {/snippet}
  </Ventana>
{/if}
