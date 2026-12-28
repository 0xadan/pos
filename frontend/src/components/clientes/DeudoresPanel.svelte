<script lang="ts">
  // Deudores (L-Deudores; RF-71, RF-86, CP-62): quién debe y hace cuánto, con tramos, totales y el envío del saldo por
  // WhatsApp a los marcados. Los importes los trae el backend en centavos; acá solo se suman para la fila de totales.
  import { mensajeError } from '../../lib/api'
  import { onMount } from 'svelte'
  import type { Cliente, ClienteClientesApi, Deudor, FiltroDeudores } from '../../lib/clientesApi'
  import { celdaTramo, estadoDeudor, filtrarDeudores, textoVacioDeudores, totalesDeudores } from '../../lib/clientesVista'
  import { formatearPantalla } from '../../lib/dinero'
  import { hrefGestion } from '../../lib/gestion'
  import { normalizarTelefonoAR } from '../../lib/whatsapp'
  import { irA } from '../../stores/ruta.svelte'
  import { SvelteSet } from 'svelte/reactivity'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Buscador from '../base/Buscador.svelte'
  import ErrorCarga from '../base/ErrorCarga.svelte'
  import Estado from '../base/Estado.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Panel from '../base/Panel.svelte'
  import Tabla from '../base/Tabla.svelte'
  import type { ColumnaTabla } from '../base/tabla'
  import ModalEnviarSaldo from './ModalEnviarSaldo.svelte'

  let { clientesApi, comercio, filtro = $bindable('todos') }: { clientesApi: ClienteClientesApi; comercio: string; filtro?: FiltroDeudores } = $props()

  let deudores = $state<Deudor[]>([])
  let cargando = $state(true)
  let error = $state<string | null>(null)
  let leido = $state(false)
  const sinDatos = $derived(!leido && error !== null)
  let texto = $state('')
  let elegido = $state<number | null>(null)
  const marcados = new SvelteSet<number>()
  let cola = $state<Cliente[] | null>(null)
  let avisoSinTelefono = $state<string | null>(null)
  let ancho = $state(1920)

  const filas = $derived(
    filtrarDeudores(deudores, texto)
      .map((d) => d.cliente)
      .filter((c) => filtro === 'todos' || (filtro === 'vencidos' ? (c.antiguedad?.vencidoCentavos ?? 0) > 0 : c.estadoDeuda === 'limite_superado')),
  )
  const totales = $derived(totalesDeudores(filas))
  const angosto = $derived(ancho < 1280)
  const columnas = $derived<ColumnaTabla[]>([
    { id: 'cliente', titulo: 'Cliente' },
    { id: 'debe', titulo: 'Debe', ancho: angosto ? 74 : 90, derecha: true },
    { id: 't0', titulo: 'Hasta 30 días', ancho: angosto ? 90 : 100, derecha: true },
    { id: 't31', titulo: '31 a 60', ancho: angosto ? 66 : 90, derecha: true },
    { id: 't61', titulo: 'Más de 60', ancho: angosto ? 66 : 90, derecha: true },
    { id: 'estado', titulo: 'Estado', ancho: angosto ? 160 : 220, tituloOculto: true },
    { id: 'accion', titulo: 'Acciones', ancho: angosto ? 140 : 157, derecha: true, tituloOculto: true },
  ])
  const conTelefono = (c: Cliente): boolean => normalizarTelefonoAR(c.telefono) !== null
  const plural = (n: number): string => (n === 1 ? '1 cliente' : `${n} clientes`)

  async function cargar(): Promise<void> {
    cargando = true
    try {
      deudores = await clientesApi.listarDeudores(0, 'saldo')
      error = null
      leido = true
    } catch (e) {
      error = mensajeError(e)
    } finally {
      cargando = false
    }
  }

  function marcar(id: number, si: boolean): void {
    if (si) marcados.add(id)
    else marcados.delete(id)
  }

  /** El primer toque elige el renglón (aparece «Enviar el saldo»); el segundo (o Enter) abre la cuenta. */
  function elegir(c: Cliente): void {
    if (elegido === c.id) irA(hrefGestion('clientes', c.id))
    else elegido = c.id
  }

  function enviarMarcados(): void {
    const lista = deudores.map((d) => d.cliente).filter((c) => marcados.has(c.id))
    const sin = lista.filter((c) => !conTelefono(c)).length
    avisoSinTelefono = sin === 0 ? null : sin === 1 ? '1 cliente marcado no tiene teléfono cargado.' : `${sin} clientes marcados no tienen teléfono cargado.`
    const con = lista.filter(conTelefono)
    if (con.length > 0) cola = con
  }

  onMount(() => void cargar())
</script>

<svelte:window bind:innerWidth={ancho} />

<Panel titulo="Quién te debe y hace cuánto" class="flex-1" testid="deudores-panel">
  {#snippet acciones()}
    <span class="text-detalle text-tinta-suave" data-testid="deudores-marcados">{marcados.size === 1 ? '1 marcado' : `${marcados.size} marcados`}</span>
    <Boton variante="principal" class="h-8!" disabled={marcados.size === 0} onclick={enviarMarcados} data-testid="enviar-saldo-marcados">Enviar el saldo a los marcados</Boton>
  {/snippet}

  {#if error}
    <ErrorCarga
      mensaje="No se pudieron leer los deudores."
      texto={sinDatos ? error : 'Se muestra lo último que se supo.'}
      testid="deudores-error"
      ocupado={cargando}
      onReintentar={() => void cargar()}
    />
  {/if}
  <!-- Sin ninguna lectura buena no se dibuja la tabla: vacía parecería que nadie debe. -->
  {#if !sinDatos}
  {#if avisoSinTelefono}
    <Aviso tipo="atencion" texto={avisoSinTelefono} onCerrar={() => (avisoSinTelefono = null)} />
  {/if}
  <div class="flex flex-wrap items-center gap-3">
    <Buscador bind:value={texto} etiqueta="Buscar un cliente" class="min-w-50 flex-1" data-testid="buscar-deudores" />
    <FilaBotones
      variante="pildoras"
      etiqueta="Filtro"
      testid="filtro-deudores"
      elegido={filtro}
      onElegir={(f) => (filtro = f)}
      opciones={[
        { id: 'todos', nombre: 'Todos' },
        { id: 'vencidos', nombre: 'Vencidos' },
        { id: 'limite', nombre: 'Pasaron el límite' },
      ]}
    />
  </div>

  <Tabla
    etiqueta="Deudores"
    testid="tabla-deudores"
    testidFila={() => 'deudor-fila'}
    class="shrink [&_tbody_tr]:h-10 [&_thead_tr]:h-6.5"
    {columnas}
    {filas}
    clave={(c: Cliente) => c.id}
    elegida={elegido}
    onElegir={elegir}
    seleccion={marcados}
    onSeleccionar={marcar}
    nombreFila={(c) => c.nombre}
  >
    {#snippet celda(c: Cliente, col: ColumnaTabla)}
      {@const a = c.antiguedad}
      {#if col.id === 'cliente'}
        <a href={hrefGestion('clientes', c.id)} tabindex="-1" class="text-tinta no-underline hover:underline" onclick={(ev) => ev.stopPropagation()}>{c.nombre}</a>
      {:else if col.id === 'debe'}
        <b data-testid="deudor-saldo">{formatearPantalla(c.saldoCentavos)}</b>
      {:else if col.id === 't0'}
        <span data-testid="deudor-tramo-0-30">{celdaTramo(a?.tramo0a30Centavos ?? null)}</span>
      {:else if col.id === 't31'}
        <span data-testid="deudor-tramo-31-60">{celdaTramo(a?.tramo31a60Centavos ?? null)}</span>
      {:else if col.id === 't61'}
        <span data-testid="deudor-tramo-mas-60">{celdaTramo(a?.tramoMas60Centavos ?? null)}</span>
      {:else if col.id === 'estado'}
        {@const e = estadoDeudor(c)}
        {#if e.sinIcono}
          <span class="text-detalle font-semibold text-tinta-suave" data-testid="deudor-estado">{e.texto}</span>
        {:else}
          <Estado tono={e.tono} texto={e.texto} testid="deudor-estado" />
        {/if}
      {:else if !conTelefono(c)}
        <Estado tono="apagado" texto="Sin teléfono" />
      {:else if elegido === c.id}
        <Boton
          tamano="chico"
          class="mr-7 max-[1279px]:mr-0"
          data-testid="enviar-saldo-fila"
          onclick={(ev) => {
            ev.stopPropagation()
            cola = [c]
          }}>Enviar el saldo</Boton
        >
      {/if}
    {/snippet}
    {#snippet vacio()}
      <p class="m-0 text-control text-tinta-suave" data-testid="clientes-vacio">
        {cargando ? 'Cargando…' : filtro !== 'todos' && texto.trim() === '' ? 'Ningún deudor en este filtro.' : textoVacioDeudores(0, texto)}
      </p>
    {/snippet}
  </Tabla>

  {#if filas.length > 0}
    <div class="flex shrink-0 items-center rounded-control border border-linea text-texto font-extrabold" data-testid="deudores-total">
      <span class="h-10 w-10 shrink-0"></span>
      <span class="min-w-0 flex-1 truncate px-1.25">Total · {plural(filas.length)}</span>
      {#each [{ id: 'debe', v: totales.debe }, { id: 't0', v: totales.t0a30 }, { id: 't31', v: totales.t31a60 }, { id: 't61', v: totales.tMas60 }] as t, i (t.id)}
        <span class="shrink-0 px-1.25 text-right" style:width="{((columnas[i + 1].ancho ?? 0) + 10) / 16}rem" data-testid="total-{t.id}">{formatearPantalla(t.v)}</span>
      {/each}
      <span class="shrink-0" style:width="{(((columnas[5].ancho ?? 0) + (columnas[6].ancho ?? 0)) + 20) / 16}rem"></span>
    </div>
  {/if}
  {/if}
</Panel>

{#if cola}
  <ModalEnviarSaldo {cola} {comercio} onCerrar={() => (cola = null)} />
{/if}
