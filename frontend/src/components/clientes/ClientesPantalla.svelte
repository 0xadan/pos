<script lang="ts">
  // Clientes y cuenta corriente (RF-21, RF-44, RF-71, RF-86, RN-22; L-Clientes, L-Deudores, L-Cliente-de-baja y
  // L-Vacio-y-fiado-apagado): pestañas Clientes · Deudores; en Clientes, las tarjetas del Dueño, la lista (buscador y
  // «Todos · Con deuda · De baja») y la ficha del cliente abierto (#/clientes/<id>).
  import { mensajeError } from '../../lib/api'
  import { onMount } from 'svelte'
  import type { Cliente, ClienteClientesApi, FiltroDeudores } from '../../lib/clientesApi'
  import { estadoFilaCliente, resumenClientes } from '../../lib/clientesVista'
  import { hrefGestion } from '../../lib/gestion'
  import { ordenarDeudoresPrimero, ordenarPorNombre } from '../../lib/iniciales'
  import { operador } from '../../stores/operador.svelte'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import EncabezadoPantalla from '../base/EncabezadoPantalla.svelte'
  import Estado from '../base/Estado.svelte'
  import EstadoVacio from '../base/EstadoVacio.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import ItemLista from '../base/ItemLista.svelte'
  import Lista from '../base/Lista.svelte'
  import Panel from '../base/Panel.svelte'
  import Pestanas from '../base/Pestanas.svelte'
  import CuentaClientePanel from './CuentaClientePanel.svelte'
  import DeudoresPanel from './DeudoresPanel.svelte'
  import ModalCliente from './ModalCliente.svelte'
  import ResumenClientesPanel from './ResumenClientesPanel.svelte'

  interface Props {
    clientesApi: ClienteClientesApi
    fiadoHabilitado: boolean
    /** El cliente abierto en la ficha (#/clientes/<id>) o null. */
    clienteId: number | null
    /** #/clientes/deudores. */
    enDeudores: boolean
    /** Nombre del comercio para el mensaje de WhatsApp. */
    comercio: string
  }
  let { clientesApi, fiadoHabilitado, clienteId, enDeudores, comercio }: Props = $props()

  type Filtro = 'todos' | 'deuda' | 'bajas'

  let filtro = $state<Filtro>('todos')
  let texto = $state('')
  let activos = $state<Cliente[]>([])
  let clientes = $state<Cliente[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  /** La lista no se pudo leer: se dice en su lugar, nunca «Todavía no cargaste clientes.». */
  let falloLista = $state(false)
  /** Hasta leerlos, las pestañas van sin número. */
  let resumenLeido = $state(false)
  let modal = $state(false)
  let filtroDeudores = $state<FiltroDeudores>('todos')
  let imprimiendo = $state(false)
  let impreso = $state(false)
  let consulta = 0
  let consultaResumen = 0

  const resumen = $derived(resumenClientes(activos))
  const esDueno = $derived(operador.estado.rol === 'DUENO')
  const sinClientes = $derived(!cargando && !falloLista && filtro === 'todos' && texto.trim() === '' && clientes.length === 0)
  const textoVacio = $derived(
    cargando
      ? 'Cargando…'
      : texto.trim()
        ? 'Ningún cliente coincide con la búsqueda.'
        : filtro === 'deuda'
          ? 'Nadie te debe nada.'
          : filtro === 'bajas'
            ? 'No hay clientes dados de baja.'
            : 'Todavía no cargaste clientes.',
  )

  async function cargarResumen(): Promise<void> {
    const mia = ++consultaResumen
    try {
      const r = await clientesApi.listar({})
      if (mia === consultaResumen) {
        activos = r
        resumenLeido = true
      }
    } catch {
      // Las pestañas quedan sin número; la lista dice qué pasó.
    }
  }

  async function cargar(): Promise<void> {
    const mia = ++consulta
    cargando = true
    try {
      const r = await clientesApi.listar({ q: texto.trim() || undefined, incluirBajas: filtro === 'bajas' })
      if (mia === consulta) {
        const propios = filtro === 'bajas' ? r.filter((c) => !c.activo) : filtro === 'deuda' ? r.filter((c) => c.saldoCentavos > 0) : r
        clientes = ordenarDeudoresPrimero(ordenarPorNombre(propios))
        falloLista = false
      }
    } catch {
      if (mia === consulta) {
        clientes = []
        falloLista = true
      }
    } finally {
      if (mia === consulta) cargando = false
    }
  }

  function elegirFiltro(f: Filtro): void {
    filtro = f
    // Sin la lista del filtro anterior: mientras llega la respuesta se ve «Cargando…», no filas ajenas.
    clientes = []
    void cargar()
  }

  async function imprimirLista(): Promise<void> {
    if (imprimiendo) return
    imprimiendo = true
    impreso = false
    try {
      await clientesApi.imprimirDeudores(filtroDeudores)
      impreso = true
      error = null
    } catch (e) {
      error = mensajeError(e)
    } finally {
      imprimiendo = false
    }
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

<EncabezadoPantalla titulo="Clientes" testid="cabecera-gestion" class="-mx-3 -mt-3">
  {#snippet pestanas()}
    <Pestanas
      etiqueta="Vista de clientes"
      elegida={enDeudores ? 'deudores' : 'clientes'}
      pestanas={[
        { id: 'clientes', nombre: resumenLeido ? `Clientes · ${resumen.clientes}` : 'Clientes', href: hrefGestion('clientes'), testid: 'pestana-clientes' },
        { id: 'deudores', nombre: resumenLeido ? `Deudores · ${resumen.conDeuda}` : 'Deudores', href: hrefGestion('clientes', 'deudores'), testid: 'pestana-deudores' },
      ]}
    />
  {/snippet}
  {#snippet acciones()}
    {#if enDeudores}
      <Boton tamano="encabezado" icono="impresora" disabled={imprimiendo} data-testid="imprimir-deudores" onclick={() => void imprimirLista()}>Imprimir la lista</Boton>
    {:else}
      <Boton variante="principal" tamano="encabezado" icono="mas" data-testid="nuevo-cliente" onclick={() => (modal = true)}>Cliente nuevo</Boton>
    {/if}
  {/snippet}
</EncabezadoPantalla>

{#if !fiadoHabilitado}
  <Aviso
    tipo="apagado"
    titulo="El fiado está apagado."
    texto="Los clientes se pueden cargar igual, para facturarles. Para fiar, prendelo en Configuración."
    accion={esDueno ? { texto: 'Ir a Configuración', href: hrefGestion('configuracion', 'fiado'), testid: 'ir-configuracion-fiado' } : undefined}
    testid="aviso-fiado-apagado"
    class="shrink-0"
  />
{/if}
{#if error}
  <Aviso tipo="error" titulo={error} rol="alert" onCerrar={() => (error = null)} class="shrink-0" />
{/if}

{#if impreso && enDeudores}
  <Aviso tipo="listo" titulo="Lista impresa." rol="status" onCerrar={() => (impreso = false)} class="shrink-0" testid="deudores-impresos" />
{/if}

{#if enDeudores}
  <DeudoresPanel {clientesApi} {comercio} bind:filtro={filtroDeudores} />
{:else}
  {#if esDueno && activos.length > 0}
    <ResumenClientesPanel {activos} />
  {/if}
  <div class="flex min-h-0 flex-1 gap-3" data-testid="clientes-panel">
    <Panel etiqueta="Lista de clientes" class="w-107.5 shrink-0 max-[1279px]:w-72" claseCuerpo="flex flex-col">
      <div class="flex shrink-0 flex-col gap-2 border-b border-linea p-2.5">
        <Buscador bind:value={texto} etiqueta="Buscar clientes" placeholder="Buscar por nombre, teléfono o documento" data-testid="buscar-clientes" oninput={(ev) => {
          texto = (ev.currentTarget as HTMLInputElement).value
          void cargar()
        }} />
        <FilaBotones
          variante="pildoras"
          etiqueta="Filtro"
          testid="filtro-clientes"
          elegido={filtro}
          onElegir={elegirFiltro}
          opciones={[
            { id: 'todos', nombre: 'Todos' },
            { id: 'deuda', nombre: 'Con deuda' },
            { id: 'bajas', nombre: 'De baja' },
          ]}
        />
      </div>
      <div class="min-h-0 flex-1 overflow-y-auto" data-testid="tabla-clientes">
        {#if clientes.length > 0}
          <Lista etiqueta="Clientes">
            {#each clientes as c (c.id)}
              {@const e = estadoFilaCliente(c)}
              <ItemLista
                titulo={c.nombre}
                detalle={c.telefono?.trim() || 'sin teléfono'}
                href={clienteId === c.id ? hrefGestion('clientes') : hrefGestion('clientes', c.id)}
                elegido={clienteId === c.id}
                testid={filtro === 'deuda' ? 'deudor-fila-lista' : 'cliente-fila'}
                class="min-h-12.5! px-3! max-[1279px]:flex-col! max-[1279px]:items-stretch! max-[1279px]:gap-0!"
              >
                {#snippet fin()}
                  <!-- Dos renglones, como el nombre y el teléfono; en angosto va debajo del nombre, a la izquierda. -->
                  <span class="flex max-w-[60%] shrink-0 flex-col items-end max-[1279px]:max-w-full max-[1279px]:items-start" data-testid="cliente-chip">
                    {#if e.sinIcono}
                      <span class="max-w-full truncate text-detalle font-semibold text-apagado">{e.texto}</span>
                    {:else}
                      <Estado tono={e.tono} texto={e.texto} class="max-w-full" />
                    {/if}
                    {#if e.detalle}<span class="text-minimo whitespace-nowrap {e.tono === 'error' ? 'text-error' : 'text-tinta-suave'}" data-testid="cliente-chip-detalle">{e.detalle}</span>{/if}
                  </span>
                {/snippet}
              </ItemLista>
            {/each}
          </Lista>
        {:else if falloLista && !cargando}
          <ErrorCarga class="m-2.5" mensaje="No se pudieron leer los clientes." testid="clientes-error-carga" onReintentar={recargar} />
        {:else}
          <EstadoVacio titulo={textoVacio} texto={sinClientes ? 'Los clientes sirven para anotar el fiado y para facturar con sus datos.' : undefined} icono={sinClientes ? 'usuario' : undefined} testid="clientes-vacio-lista" class="h-full justify-center [&>span]:max-w-95">
            {#snippet accion()}
              {#if sinClientes}
                <Boton variante="principal" icono="mas" onclick={() => (modal = true)}>Cliente nuevo</Boton>
              {/if}
            {/snippet}
          </EstadoVacio>
        {/if}
      </div>
    </Panel>

    {#if clienteId !== null}
      {#key clienteId}
        <CuentaClientePanel id={clienteId} {clientesApi} {comercio} {fiadoHabilitado} alCambiar={recargar} inicial={clientes.find((c) => c.id === clienteId) ?? activos.find((c) => c.id === clienteId) ?? null} />
      {/key}
    {:else}
      <Panel etiqueta="Ficha del cliente" class="flex-1" claseCuerpo="flex flex-col" testid="resumen-clientes-panel">
        <EstadoVacio titulo="Elegí un cliente de la lista" texto="Acá vas a ver cuánto debe, sus movimientos y el botón para cobrarle." icono="usuario" class="h-full justify-center [&>span]:max-w-95" />
      </Panel>
    {/if}
  </div>
{/if}

{#if modal}
  <ModalCliente
    cliente={null}
    {clientesApi}
    {fiadoHabilitado}
    alGuardar={() => {
      modal = false
      recargar()
    }}
    alCerrar={() => (modal = false)}
  />
{/if}
