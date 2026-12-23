<script lang="ts">
  // Clientes y cuenta corriente (RF-21, RF-44, RF-71, RN-22; lienzo 00f4: CobroClientes, CobroClientesDeuda, CobroClienteFicha y
  // CobroClienteCobrado): a la izquierda la lista (buscador, chips «Todos · Con deuda · Dados de baja» y una fila por cliente con su
  // avatar, su detalle y lo que debe) y a la derecha la cuenta del cliente abierto (#/clientes/<id>) o, sin ninguno, el resumen. «Con
  // deuda» trae GET /api/clientes/deudores (con los tramos de antigüedad, RF-86, CP-62); el resto, GET /api/clientes. El alta y la
  // edición van en un modal.
  import { onMount } from 'svelte'
  import type { Cliente, ClienteClientesApi, Deudor } from '../../lib/clientesApi'
  import { chipCliente, filtrarDeudores, resumenClientes, subCliente, textoVacioDeudores } from '../../lib/clientesVista'
  import { hrefGestion } from '../../lib/gestion'
  import { iniciales, ordenarDeudoresPrimero } from '../../lib/iniciales'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import Chips from '../gestion/Chips.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaPanel from '../gestion/FilaPanel.svelte'
  import ListaConPanel from '../gestion/ListaConPanel.svelte'
  import CuentaClientePanel from './CuentaClientePanel.svelte'
  import ModalCliente from './ModalCliente.svelte'
  import ResumenClientesPanel from './ResumenClientesPanel.svelte'
  import { mensajeError } from './errores'

  interface Props {
    clientesApi: ClienteClientesApi
    fiadoHabilitado: boolean
    /** El cliente abierto en el panel (#/clientes/<id>) o null. */
    clienteId: number | null
  }
  let { clientesApi, fiadoHabilitado, clienteId }: Props = $props()

  type Filtro = 'todos' | 'deuda' | 'bajas'
  const FILTROS: readonly { id: Filtro; texto: string }[] = [
    { id: 'todos', texto: 'Todos' },
    { id: 'deuda', texto: 'Con deuda' },
    { id: 'bajas', texto: 'Dados de baja' },
  ]

  let filtro = $state<Filtro>('todos')
  let errorDeudores = $state(false)
  let texto = $state('')
  let activos = $state<Cliente[]>([])
  let clientes = $state<Cliente[]>([])
  let deudores = $state<Deudor[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let modal = $state(false)
  let consulta = 0
  let consultaResumen = 0

  const resumen = $derived(resumenClientes(activos))
  const deudoresVisibles = $derived(filtrarDeudores(deudores, texto))
  const filas = $derived<Cliente[]>(filtro === 'deuda' ? deudoresVisibles.map((d) => d.cliente) : clientes)
  const textoVacio = $derived.by(() => {
    if (filtro === 'deuda') return textoVacioDeudores(0, texto)
    if (filtro === 'bajas') return 'No hay clientes dados de baja.'
    return texto.trim() ? 'Ningún cliente coincide con la búsqueda.' : 'Todavía no hay clientes.'
  })

  async function cargarResumen(): Promise<void> {
    const mia = ++consultaResumen
    try {
      const r = await clientesApi.listar({})
      if (mia === consultaResumen) activos = r
    } catch (e) {
      if (mia === consultaResumen) error = mensajeError(e)
    }
  }

  async function cargar(): Promise<void> {
    const mia = ++consulta
    cargando = true
    try {
      if (filtro === 'deuda') {
        try {
          const r = await clientesApi.listarDeudores(0, 'antiguedad')
          if (mia === consulta) {
            deudores = r
            errorDeudores = false
          }
        } catch {
          if (mia === consulta) errorDeudores = true
        }
      } else {
        const r = await clientesApi.listar({ q: texto.trim() || undefined, incluirBajas: filtro === 'bajas' })
        // Deudores primero, como el lienzo (decisión 9 de T-DIS-04).
        if (mia === consulta) clientes = ordenarDeudoresPrimero(filtro === 'bajas' ? r.filter((c) => !c.activo) : r)
      }
      if (mia === consulta) error = null
    } catch (e) {
      if (mia === consulta) error = mensajeError(e)
    } finally {
      if (mia === consulta) cargando = false
    }
  }

  function elegirFiltro(f: Filtro): void {
    filtro = f
    errorDeudores = false
    // Sin la lista del chip anterior: mientras llega la respuesta se ve «Cargando…», no un vacío o filas ajenas.
    clientes = []
    deudores = []
    void cargar()
  }

  function alBuscar(): void {
    if (filtro !== 'deuda') void cargar()
  }

  function recargar(): void {
    void cargar()
    void cargarResumen()
  }

  onMount(() => {
    void cargarResumen()
    void cargar()
  })
</script>

<CabeceraGestion grande titulo="Clientes">
  {#snippet insignia()}
    <span class="num text-[1em] text-tinta-2" data-testid="cantidad-clientes">{resumen.clientes}</span>
  {/snippet}
  {#snippet acciones()}
    <button type="button" class="boton-gestion-primario" data-testid="nuevo-cliente" onclick={() => (modal = true)}>+ Nuevo cliente</button>
  {/snippet}
</CabeceraGestion>

{#if !fiadoHabilitado}
  <AvisoGestion tono="aviso" texto="La cuenta corriente está deshabilitada en la configuración." />
{/if}
{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
{/if}

<ListaConPanel testid="clientes-panel">
  {#snippet lista()}
    <Buscador fijo bind:valor={texto} indicacion="Nombre, teléfono o DNI" etiqueta="Buscar clientes" testid="buscar-clientes" oninput={alBuscar} />
    <div class="shrink-0">
      <Chips opciones={FILTROS} elegido={filtro} onElegir={elegirFiltro} etiqueta="Mostrar" testid="filtro-clientes" cuentas={{ deuda: resumen.conDeuda }} />
    </div>
    <nav aria-label="Clientes" class="min-h-0 flex-1 overflow-y-auto rounded-[1em] border border-borde bg-superficie" data-testid="tabla-clientes">
      {#each filas as c (c.id)}
        {@const chip = chipCliente(c)}
        {@const sub = subCliente(c, filtro === 'deuda')}
        <FilaPanel href={clienteId === c.id ? hrefGestion('clientes') : hrefGestion('clientes', c.id)} actual={clienteId === c.id} etiqueta={c.nombre} testid={filtro === 'deuda' ? 'deudor-fila-lista' : 'cliente-fila'} datos={{ 'data-id': String(c.id) }}>
          {#snippet icono()}
            <span
              aria-hidden="true"
              class="flex size-[2.75em] flex-none items-center justify-center rounded-full text-[0.9375em] font-bold {chip.debe ? 'bg-aviso-fondo text-aviso-texto' : 'bg-superficie-2 text-tinta-suave'}"
              >{iniciales(c.nombre)}</span
            >
          {/snippet}
          <b class="truncate text-[1em] leading-tight font-bold {c.activo ? '' : 'text-tinta-2'}">{c.nombre}</b>
          <span class="num truncate text-[0.8125em] leading-[1.3846] {sub.aviso ? 'font-bold text-aviso-texto' : 'text-tinta-2'}">{sub.texto}</span>
          {#snippet derecha()}
            {#if !c.activo}
              <span class="insignia insignia-neutra flex-none">De baja</span>
            {:else}
              <span
                class="num inline-flex h-[1.8571em] flex-none items-center gap-[0.3125em] rounded-full border px-[0.625em] text-[0.875em] font-bold whitespace-nowrap {chip.debe
                  ? 'border-aviso-borde-suave bg-aviso-fondo text-aviso-texto'
                  : 'border-exito-borde bg-marca-tinte text-exito-texto'}"
                data-testid="cliente-chip">{chip.texto}</span
              >
            {/if}
          {/snippet}
        </FilaPanel>
      {:else}
        {#if !(filtro === 'deuda' && errorDeudores)}
          <EstadoVacio texto={cargando ? 'Cargando…' : textoVacio} icono={filtro === 'deuda' ? 'check' : 'lista'} testid="clientes-vacio-lista" />
        {/if}
      {/each}
    </nav>
  {/snippet}
  {#snippet panel()}
    {#if clienteId !== null}
      {#key clienteId}
        <CuentaClientePanel id={clienteId} {clientesApi} alCambiar={recargar} inicial={clientes.find((c) => c.id === clienteId) ?? activos.find((c) => c.id === clienteId) ?? null} />
      {/key}
    {:else}
      <ResumenClientesPanel modo={filtro === 'deuda' ? 'deuda' : 'resumen'} {activos} {deudores} {errorDeudores} {cargando} />
    {/if}
  {/snippet}
</ListaConPanel>

{#if modal}
  <ModalCliente
    cliente={null}
    {clientesApi}
    alGuardar={() => {
      modal = false
      recargar()
    }}
    alCerrar={() => (modal = false)}
  />
{/if}
