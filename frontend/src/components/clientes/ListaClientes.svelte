<script lang="ts">
  // Lista de clientes (T-DIS-06 carril B; lienzo Clientes y boceto ClientesDeudores). RF-21, RF-44, RN-22, Sección 11.
  // Tarjetas de resumen sumadas en pantalla sobre GET /api/clientes (solo activos, 3.2). Chips Todos / Con deuda /
  // Dados de baja: «Con deuda» reemplaza la pestaña de deudores (GET /api/clientes/deudores) y suma «Solo 7 días o
  // más». La fila abre la cuenta del cliente (#/clientes/<id>); el alta y la edición van en un modal.
  import { onMount } from 'svelte'
  import type { Cliente, ClienteClientesApi, Deudor } from '../../lib/clientesApi'
  import { fechaHoraCorta, filtrarDeudores, insigniaSaldo, resumenClientes, textoDiasDeuda, textoLimite } from '../../lib/clientesVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { ordenarDeudoresPrimero } from '../../lib/iniciales'
  import { hrefGestion } from '../../lib/gestion'
  import { urlWhatsAppSaldo } from '../../lib/whatsapp'
  import { irA } from '../../stores/ruta.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Buscador from '../gestion/Buscador.svelte'
  import CabeceraGestion from '../gestion/CabeceraGestion.svelte'
  import Chips from '../gestion/Chips.svelte'
  import EstadoVacio from '../gestion/EstadoVacio.svelte'
  import FilaGestion from '../gestion/FilaGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import TablaGestion from '../gestion/TablaGestion.svelte'
  import TarjetaResumen from '../gestion/TarjetaResumen.svelte'
  import ModalCliente from './ModalCliente.svelte'
  import { mensajeError } from './errores'

  interface Props {
    clientesApi: ClienteClientesApi
    fiadoHabilitado: boolean
  }
  let { clientesApi, fiadoHabilitado }: Props = $props()

  type Filtro = 'todos' | 'deuda' | 'bajas'
  const FILTROS: readonly { id: Filtro; texto: string }[] = [
    { id: 'todos', texto: 'Todos' },
    { id: 'deuda', texto: 'Con deuda' },
    { id: 'bajas', texto: 'Dados de baja' },
  ]

  // Lienzo Clientes: 1fr/150/150/170/150. Boceto ClientesDeudores: 1fr/150/110/150/300.
  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_9.375em_9.375em_10.625em_9.375em]'
  const COLUMNAS_DEUDA = 'grid-cols-[minmax(0,1fr)_9.375em_6.875em_9.375em_18.75em]'
  const CHIP = 'h-[3.2em] rounded-full px-[1.0667em] text-[0.9375em] leading-[normal] font-semibold whitespace-nowrap transition-colors duration-[120ms]'

  let filtro = $state<Filtro>('todos')
  let solo7 = $state(false)
  let texto = $state('')
  let activos = $state<Cliente[]>([])
  let clientes = $state<Cliente[]>([])
  let deudores = $state<Deudor[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let modal = $state<{ cliente: Cliente | null } | null>(null)
  let consulta = 0

  const resumen = $derived(resumenClientes(activos))
  const deudoresVisibles = $derived(filtrarDeudores(deudores, texto))
  const vacia = $derived(filtro === 'deuda' ? deudoresVisibles.length === 0 : clientes.length === 0)

  async function cargarResumen(): Promise<void> {
    try {
      activos = await clientesApi.listar({})
    } catch (e) {
      error = mensajeError(e)
    }
  }

  async function cargar(): Promise<void> {
    const mia = ++consulta
    try {
      if (filtro === 'deuda') {
        const r = await clientesApi.listarDeudores(solo7 ? 7 : 0)
        if (mia === consulta) deudores = r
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
    void cargar()
  }

  function alBuscar(): void {
    if (filtro !== 'deuda') void cargar()
  }

  function abrir(id: number): void {
    irA(hrefGestion('clientes', id))
  }

  async function reactivar(c: Cliente): Promise<void> {
    try {
      await clientesApi.reactivar(c.id)
      await Promise.all([cargar(), cargarResumen()])
    } catch (e) {
      error = mensajeError(e)
    }
  }

  function alGuardar(): void {
    modal = null
    void cargar()
    void cargarResumen()
  }

  const textoVacio = $derived.by(() => {
    if (filtro === 'deuda') return solo7 ? 'Nadie debe hace 7 días o más.' : texto.trim() ? 'Ningún deudor coincide con la búsqueda.' : 'Nadie debe nada.'
    if (filtro === 'bajas') return 'No hay clientes dados de baja.'
    return texto.trim() ? 'Ningún cliente coincide con la búsqueda.' : 'Todavía no hay clientes.'
  })

  onMount(() => {
    void cargarResumen()
    void cargar()
  })
</script>

<CabeceraGestion titulo="Clientes">
  {#snippet acciones()}
    <button type="button" class="boton-gestion-primario" onclick={() => (modal = { cliente: null })}>+ Nuevo cliente</button>
  {/snippet}
</CabeceraGestion>

{#if !fiadoHabilitado}
  <AvisoGestion tono="aviso" texto="La cuenta corriente está deshabilitada en la configuración." />
{/if}
{#if error}
  <AvisoGestion tono="error" texto={error} onCerrar={() => (error = null)} />
{/if}

<div class="grid shrink-0 grid-cols-3 gap-[0.75em]">
  <TarjetaResumen rotulo="Te deben en total" cifra={formatearPantalla(resumen.deudaCentavos)} tono={resumen.deudaCentavos > 0 ? 'aviso' : 'neutro'} testid="resumen-deuda" />
  <TarjetaResumen rotulo="Clientes con deuda" cifra={String(resumen.conDeuda)} testid="resumen-con-deuda" />
  <TarjetaResumen rotulo="Clientes" cifra={String(resumen.clientes)} testid="resumen-clientes" />
</div>

<div class="flex shrink-0 items-center gap-[0.75em]">
  <Buscador bind:valor={texto} indicacion="Nombre, teléfono o DNI" etiqueta="Buscar clientes" testid="buscar-clientes" oninput={alBuscar} />
  <Chips opciones={FILTROS} elegido={filtro} onElegir={elegirFiltro} etiqueta="Mostrar" testid="filtro-clientes" />
  {#if filtro === 'deuda'}
    <button
      type="button"
      aria-pressed={solo7}
      data-testid="filtro-siete-dias"
      class="{CHIP} {solo7 ? 'border-2 border-foco bg-seleccion text-info-texto' : 'border border-borde bg-superficie text-tinta hover:bg-fondo'}"
      onclick={() => {
        solo7 = !solo7
        void cargar()
      }}>Solo 7 días o más</button
    >
  {/if}
</div>

{#if filtro === 'deuda'}
  <TablaGestion
    columnas={COLUMNAS_DEUDA}
    encabezados={[{ texto: 'Cliente' }, { texto: 'Saldo' }, { texto: 'Antigüedad' }, { texto: 'Último movimiento' }, { texto: '', alinear: 'derecha' }]}
    etiqueta="Clientes con deuda"
    testid="tabla-deudores"
    vacia={!cargando && vacia}
  >
    {#each deudoresVisibles as d (d.cliente.id)}
      {@const ins = insigniaSaldo(d.cliente)}
      {@const wa = urlWhatsAppSaldo(d.cliente.telefono, d.cliente.nombre, d.cliente.saldoCentavos)}
      <FilaGestion columnas={COLUMNAS_DEUDA} testid="deudor-fila">
        <!-- Boceto ClientesDeudores: nombre + teléfono con interlineado 1,3 en una fila de 64. -->
        <span role="cell" class="celda-gestion flex min-h-[4em] flex-col justify-center leading-[1.3]">
          <span class="block truncate font-semibold">{d.cliente.nombre}</span>
          {#if d.cliente.telefono}<span class="block truncate text-[0.875em] text-tinta-2">{d.cliente.telefono}</span>{/if}
        </span>
        <span role="cell" class="celda-gestion"><Insignia tono={ins.tono} texto={ins.texto} /></span>
        <span role="cell" class="celda-gestion">{textoDiasDeuda(d.diasDeuda)}</span>
        <span role="cell" class="celda-gestion">{fechaHoraCorta(d.ultimoMovimiento)}</span>
        <span role="cell" class="flex justify-end gap-[0.5em]">
          <button type="button" class="boton-fila" onclick={() => abrir(d.cliente.id)}>Ver movimientos</button>
          {#if wa !== null}
            <a class="boton-fila" href={wa} target="_blank" rel="noopener noreferrer">Enviar WhatsApp</a>
          {:else}
            <button type="button" class="boton-fila" disabled>Sin teléfono</button>
          {/if}
        </span>
      </FilaGestion>
    {/each}
    {#snippet vacio()}<EstadoVacio texto={textoVacio} icono="check" testid="clientes-vacio" />{/snippet}
  </TablaGestion>
{:else}
  <TablaGestion
    columnas={COLUMNAS}
    encabezados={[{ texto: 'Cliente' }, { texto: 'Teléfono' }, { texto: 'Límite de fiado', alinear: 'derecha' }, { texto: 'Saldo' }, { texto: '', alinear: 'derecha' }]}
    etiqueta="Clientes"
    testid="tabla-clientes"
    vacia={!cargando && vacia}
  >
    {#each clientes as c (c.id)}
      {@const ins = insigniaSaldo(c)}
      {@const wa = c.saldoCentavos > 0 ? urlWhatsAppSaldo(c.telefono, c.nombre, c.saldoCentavos) : null}
      <FilaGestion columnas={COLUMNAS} testid="cliente-fila" etiqueta={c.nombre} onElegir={() => abrir(c.id)}>
        <span role="cell" class="celda-gestion">{c.nombre}</span>
        <span role="cell" class="celda-gestion">{c.telefono ?? '—'}</span>
        <span role="cell" class="celda-gestion text-right">{textoLimite(c.limiteCentavos)}</span>
        <!-- «Debe $… · pasó el límite» no entra en 170: baja a dos renglones en vez de cortarse. -->
        <span role="cell" class="celda-gestion py-[0.375em] whitespace-normal [&_.insignia]:whitespace-normal [&_.insignia]:leading-[1.3]"
          ><Insignia tono={ins.tono} texto={ins.texto} /></span
        >
        <span role="cell" class="flex justify-end">
          {#if !c.activo}
            <button
              type="button"
              class="boton-fila"
              onclick={(ev) => {
                ev.stopPropagation()
                void reactivar(c)
              }}>Reactivar</button
            >
          {:else if wa !== null}
            <a class="boton-fila" href={wa} target="_blank" rel="noopener noreferrer" onclick={(ev) => ev.stopPropagation()}>Enviar saldo</a>
          {/if}
        </span>
      </FilaGestion>
    {/each}
    {#snippet vacio()}
      <EstadoVacio texto={textoVacio} testid="clientes-vacio">
        {#if filtro === 'todos' && !texto.trim()}
          <button type="button" class="boton-agregar" onclick={() => (modal = { cliente: null })}>+ Nuevo cliente</button>
        {/if}
      </EstadoVacio>
    {/snippet}
  </TablaGestion>
{/if}

{#if modal}
  <ModalCliente cliente={modal.cliente} {clientesApi} {alGuardar} alCerrar={() => (modal = null)} />
{/if}
