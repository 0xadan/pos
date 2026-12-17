<script lang="ts">
  // Lista de clientes (T-DIS-06 carril B; lienzo Clientes y boceto ClientesDeudores). RF-21, RF-44, RN-22, Sección 11.
  // Tarjetas de resumen sumadas en pantalla sobre GET /api/clientes (solo activos, 3.2). Chips Todos / Con deuda /
  // Dados de baja: «Con deuda» reemplaza la pestaña de deudores (GET /api/clientes/deudores) con tramos de antigüedad,
  // «Vencido» (RF-86, CP-62), filtros «Más de 30/60 días» y orden; las tarjetas salen siempre de GET /api/clientes. La fila abre la cuenta del cliente (#/clientes/<id>); el alta y la edición van en un modal.
  import { onMount } from 'svelte'
  import type { Cliente, ClienteClientesApi, Deudor } from '../../lib/clientesApi'
  import { celdaTramo, filtrarDeudores, insigniaSaldo, insigniaVencidoFila, resumenClientes, textoLimite, textoVacioDeudores } from '../../lib/clientesVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { ordenarDeudoresPrimero } from '../../lib/iniciales'
  import { hrefGestion } from '../../lib/gestion'
  import { urlWhatsAppRecordatorio } from '../../lib/whatsapp'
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

  // Lienzo Clientes: 1fr/150/150/170/150. Dibujo Deudores (Almacén): 1fr/110/100/100/100/130/150.
  const COLUMNAS = 'grid-cols-[minmax(0,1fr)_9.375em_9.375em_10.625em_9.375em]'
  const COLUMNAS_DEUDA = 'grid-cols-[minmax(0,1fr)_6.875em_6.25em_6.25em_6.25em_8.125em_9.375em]'
  const ORDENES = [
    { id: 'antiguedad', texto: 'Más vieja primero' },
    { id: 'saldo', texto: 'Mayor saldo primero' },
  ] as const
  const MENSAJE_ERROR_DEUDORES = 'No se pudieron cargar los deudores.'
  const CHIP = 'h-[3.2em] rounded-full px-[1.0667em] text-[0.9375em] leading-[normal] font-semibold whitespace-nowrap transition-colors duration-[120ms]'

  let filtro = $state<Filtro>('todos')
  let minDias = $state<0 | 31 | 61>(0)
  let orden = $state<'antiguedad' | 'saldo'>('antiguedad')
  let errorDeudores = $state(false)
  let texto = $state('')
  let activos = $state<Cliente[]>([])
  let clientes = $state<Cliente[]>([])
  let deudores = $state<Deudor[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let modal = $state<{ cliente: Cliente | null } | null>(null)
  let consulta = 0

  const resumen = $derived(resumenClientes(activos))
  const cifra = (v: string): string => (errorDeudores && filtro === 'deuda' ? '—' : v)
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
        try {
          const r = await clientesApi.listarDeudores(minDias, orden)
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
    void cargar()
  }

  function elegirMinDias(n: 31 | 61): void {
    minDias = minDias === n ? 0 : n
    void cargar()
  }

  function elegirOrden(o: 'antiguedad' | 'saldo'): void {
    orden = o
    void cargar()
  }

  function abrirWhatsApp(ev: MouseEvent): void {
    ev.stopPropagation()
    // El enlace abre otra pestaña: que no conserve el foco (lector y atajos de la caja).
    ;(ev.currentTarget as HTMLElement).blur()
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
    if (filtro === 'deuda') return textoVacioDeudores(minDias, texto)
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
  <TarjetaResumen rotulo="Te deben en total" cifra={cifra(formatearPantalla(resumen.deudaCentavos))} tono={resumen.deudaCentavos > 0 ? 'aviso' : 'neutro'} testid="resumen-deuda" />
  <TarjetaResumen rotulo="Clientes con deuda" cifra={cifra(String(resumen.conDeuda))} testid="resumen-con-deuda" />
  <TarjetaResumen rotulo="Clientes" cifra={cifra(String(resumen.clientes))} testid="resumen-clientes" />
</div>

<div class="flex shrink-0 items-center gap-[0.75em]">
  <Buscador bind:valor={texto} indicacion="Nombre, teléfono o DNI" etiqueta="Buscar clientes" testid="buscar-clientes" oninput={alBuscar} />
  <Chips opciones={FILTROS} elegido={filtro} onElegir={elegirFiltro} etiqueta="Mostrar" testid="filtro-clientes" />
</div>

{#if filtro === 'deuda'}
  <div class="flex shrink-0 items-center gap-[0.5em]">
    <div role="group" aria-label="Antigüedad" class="flex gap-[0.5em]">
      {#each [{ n: 31, t: 'Más de 30 días', id: 'filtro-mas-30-dias' }, { n: 61, t: 'Más de 60 días', id: 'filtro-mas-60-dias' }] as f (f.n)}
        <button
          type="button"
          aria-pressed={minDias === f.n}
          data-testid={f.id}
          class="{CHIP} {minDias === f.n ? 'border-2 border-foco bg-seleccion text-info-texto' : 'border border-borde bg-superficie text-tinta hover:bg-fondo'}"
          onclick={() => elegirMinDias(f.n as 31 | 61)}>{f.t}</button
        >
      {/each}
    </div>
    <div class="flex-1"></div>
    <Chips opciones={ORDENES} elegido={orden} onElegir={elegirOrden} etiqueta="Orden" testid="orden-deudores" />
  </div>
{/if}

{#if filtro === 'deuda' && errorDeudores}
  <AvisoGestion tono="error" texto={MENSAJE_ERROR_DEUDORES} testid="deudores-error">
    {#snippet accion()}
      <button type="button" class="boton-fila border-current! bg-superficie font-bold text-error-texto!" onclick={() => void cargar()}>Reintentar</button>
    {/snippet}
  </AvisoGestion>
{:else if filtro === 'deuda'}
  <TablaGestion
    columnas={COLUMNAS_DEUDA}
    encabezados={[
      { texto: 'Cliente' },
      { texto: 'Saldo', alinear: 'derecha' },
      { texto: '0–30 días', alinear: 'derecha' },
      { texto: '31–60 días', alinear: 'derecha' },
      { texto: 'Más de 60', alinear: 'derecha' },
      { texto: 'Vencido', alinear: 'derecha' },
      { texto: '', alinear: 'derecha' },
    ]}
    etiqueta="Clientes con deuda"
    testid="tabla-deudores"
    vacia={!cargando && vacia}
  >
    {#each deudoresVisibles as d (d.cliente.id)}
      {@const a = d.cliente.antiguedad}
      {@const venc = insigniaVencidoFila(a)}
      {@const wa = urlWhatsAppRecordatorio(d.cliente.telefono, d.cliente.nombre, d.cliente.saldoCentavos, a?.vencidoCentavos)}
      <FilaGestion columnas={COLUMNAS_DEUDA} testid="deudor-fila" etiqueta={d.cliente.nombre} onElegir={() => abrir(d.cliente.id)}>
        <span role="cell" class="celda-gestion flex min-h-[4em] flex-col justify-center leading-[1.3]">
          <span class="block truncate text-[1.0625em] font-semibold">{d.cliente.nombre}</span>
          {#if d.cliente.telefono}<span class="block truncate text-[0.875em] font-bold text-tinta-2">{d.cliente.telefono}</span>{/if}
        </span>
        <span role="cell" data-testid="deudor-saldo" class="celda-gestion text-right text-[1.125em] font-extrabold tabular-nums">{formatearPantalla(d.cliente.saldoCentavos)}</span>
        <span role="cell" data-testid="deudor-tramo-0-30" class="celda-gestion text-right tabular-nums{celdaTramo(a?.tramo0a30Centavos ?? null) === '—' ? ' text-tinta-3' : ''}">{celdaTramo(a?.tramo0a30Centavos ?? null)}</span>
        <span role="cell" data-testid="deudor-tramo-31-60" class="celda-gestion text-right tabular-nums{celdaTramo(a?.tramo31a60Centavos ?? null) === '—' ? ' text-tinta-3' : ''}">{celdaTramo(a?.tramo31a60Centavos ?? null)}</span>
        <span role="cell" data-testid="deudor-tramo-mas-60" class="celda-gestion text-right tabular-nums{celdaTramo(a?.tramoMas60Centavos ?? null) === '—' ? ' text-tinta-3' : ''}">{celdaTramo(a?.tramoMas60Centavos ?? null)}</span>
        <span role="cell" data-testid="deudor-vencido" class="celda-gestion text-right tabular-nums">
          {#if venc !== null}<Insignia tono="aviso" texto={venc} />{:else}<span class="text-tinta-3">—</span>{/if}
        </span>
        <span role="cell" class="flex justify-end">
          <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_static_element_interactions -->
          <span class="flex" onclick={(ev) => ev.stopPropagation()}>
          {#if wa !== null}
            <a class="boton-fila" href={wa} target="_blank" rel="noopener noreferrer" onclick={abrirWhatsApp} onauxclick={abrirWhatsApp}>Enviar WhatsApp</a>
          {:else}
            <button type="button" class="boton-fila" disabled>Sin teléfono</button>
          {/if}
          </span>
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
      {@const wa = c.saldoCentavos > 0 ? urlWhatsAppRecordatorio(c.telefono, c.nombre, c.saldoCentavos, c.antiguedad?.vencidoCentavos) : null}
      <FilaGestion columnas={COLUMNAS} testid="cliente-fila" etiqueta={c.nombre} onElegir={() => abrir(c.id)}>
        <span role="cell" class="celda-gestion font-semibold">{c.nombre}</span>
        <span role="cell" class="celda-gestion text-tinta-2">{c.telefono ?? '—'}</span>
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
            <a class="boton-fila" href={wa} target="_blank" rel="noopener noreferrer" onclick={abrirWhatsApp}>Enviar saldo</a>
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
