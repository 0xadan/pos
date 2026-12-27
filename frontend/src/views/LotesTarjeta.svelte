<script lang="ts">
  // Lotes de tarjeta (#/lotes-tarjeta; RN-22, RF-75, HU-12, CP-93; propuesta 0132, ADR 0130): los lotes de la terminal a
  // mano pendientes o con diferencia, para controlarlos cuando llega la liquidación. Solo el Dueño, sin PIN y sin internet;
  // el Cierre Z no cambia. El lector se ignora con sonido de error (RN-15).
  import { onMount, tick } from 'svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import Aviso from '../components/base/Aviso.svelte'
  import Boton from '../components/base/Boton.svelte'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import Estado from '../components/base/Estado.svelte'
  import EstadoVacio from '../components/base/EstadoVacio.svelte'
  import FilaBotones from '../components/base/FilaBotones.svelte'
  import Panel from '../components/base/Panel.svelte'
  import Tabla from '../components/base/Tabla.svelte'
  import type { ColumnaTabla } from '../components/base/tabla'
  import FichaLote from '../components/cobros/FichaLote.svelte'
  import PestanasCobros from '../components/marco/PestanasCobros.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { formatearPantalla } from '../lib/dinero'
  import { claveLoteTarjeta, cuandoCerro, resultadoLote, textoDiferenciaTabla, type LoteTarjeta } from '../lib/lotesTarjeta'
  import { lotesTarjeta } from '../stores/lotesTarjeta.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'
  import Cargando from '../components/base/Cargando.svelte'

  const AVISO_LECTOR = 'En esta pantalla no se puede escanear.'

  const audio = crearAudioWeb()
  const e = $derived(lotesTarjeta.estado)

  let vista = $state<'por-controlar' | 'controlados'>('por-controlar')
  let clave = $state<number | null>(null)
  let aviso = $state<{ tipo: 'listo' | 'atencion'; texto: string } | null>(null)
  let ficha = $state<ReturnType<typeof FichaLote>>()
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  const filas = $derived(vista === 'por-controlar' ? e.porControlar : e.controlados)
  const elegido = $derived(filas.find((l) => claveLoteTarjeta(l) === clave) ?? filas[0] ?? null)

  let ancho = $state(1920)
  const angosto = $derived(ancho < 1536)
  // Los importes entran enteros con más de un millón y centavos: es lo que se compara. En 1280 la cantidad de pagos queda
  // solo en la ficha, para que se lea la cuenta.
  const columnas = $derived<ColumnaTabla[]>([
    { id: 'lote', titulo: 'Lote', ancho: angosto ? 56 : 90 },
    { id: 'cuenta', titulo: 'Cuenta' },
    { id: 'cierres', titulo: 'Cierres', ancho: angosto ? 118 : 134 },
    ...(ancho < 1366 ? [] : [{ id: 'pagos', titulo: 'Pagos', ancho: 42, derecha: true }]),
    { id: 'sistema', titulo: 'Sistema', ancho: 105, derecha: true },
    { id: 'anotado', titulo: 'Anotado', ancho: 105, derecha: true },
    { id: 'diferencia', titulo: 'Diferencia', ancho: ancho < 1366 ? 124 : 168, derecha: true },
  ])

  /** Elegir un renglón deja el cursor en el total: se anota y se sigue con el próximo. */
  async function elegir(l: LoteTarjeta): Promise<void> {
    clave = claveLoteTarjeta(l)
    aviso = null
    await tick()
    ficha?.enfocar()
  }

  async function guardado(l: LoteTarjeta): Promise<void> {
    aviso = { tipo: l.porControlar ? 'atencion' : 'listo', texto: resultadoLote(l) }
    await lotesTarjeta.cargar()
    // Corregido en «Controlados» y ya no coincide: se sigue mirando ese lote, no el que quedó en su lugar.
    if (vista === 'controlados' && e.porControlar.some((p) => claveLoteTarjeta(p) === claveLoteTarjeta(l))) {
      vista = 'por-controlar'
      clave = claveLoteTarjeta(l)
    }
    await tick()
    ficha?.enfocar()
  }

  // Al entrar, el cursor ya está en el total (una sola vez: después no se le saca el foco a las pestañas).
  let entro = false
  $effect(() => {
    if (entro || !ficha) return
    entro = true
    void tick().then(() => ficha?.enfocar())
  })

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: () => {
        audio.error()
        avisoLector = { texto: AVISO_LECTOR, marca: ++marcaAviso }
      },
    })
  })
</script>

<svelte:window bind:innerWidth={ancho} />

<EncabezadoPantalla titulo="Cobros" class="-mx-3 -mt-3">
  {#snippet pestanas()}<PestanasCobros elegida="lotes-tarjeta" />{/snippet}
  {#snippet acciones()}
    {#if !e.cargado && !e.error}
      <Cargando como="span" class="text-control" role="status" data-testid="lotes-cargando" />
    {/if}
  {/snippet}
</EncabezadoPantalla>

{#if !e.cargado && e.error}
  <div role="alert" data-testid="lotes-error">
    <EstadoVacio titulo="No se pudieron cargar los lotes." icono="atencion" />
    <div class="flex justify-center"><Boton data-testid="lotes-reintentar" onclick={() => void lotesTarjeta.cargar()}>Reintentar</Boton></div>
  </div>
{:else if e.cargado}
  <div class="flex min-h-0 flex-1 gap-3">
    <Panel etiqueta="Lotes de tarjeta" class="min-w-0 flex-1" claseCuerpo="flex min-h-0 flex-1 flex-col gap-2.5 p-3">
      {#if e.error}
        <Aviso tipo="error" titulo="No se pudieron cargar los lotes." texto="Se muestra lo último que se supo." rol="alert" accion={{ texto: 'Reintentar', onclick: () => void lotesTarjeta.cargar() }} />
      {/if}
      {#if aviso}
        <Aviso tipo={aviso.tipo} titulo={aviso.texto} rol="status" testid="lotes-aviso" onCerrar={() => (aviso = null)} />
      {/if}
      <FilaBotones
        class="shrink-0 self-start"
        semantica="pestanas"
        etiqueta="Qué lotes se ven"
        testid="lotes-vista"
        elegido={vista}
        onElegir={(id) => {
          vista = id
          clave = null
          aviso = null
        }}
        opciones={[
          { id: 'por-controlar', nombre: `Por controlar · ${e.porControlar.length}` },
          { id: 'controlados', nombre: 'Controlados' },
        ]}
      />
      {#if filas.length === 0}
        {#if vista === 'por-controlar'}
          <EstadoVacio titulo="No hay lotes para controlar." texto="Cuando cierres la caja con un lote sin anotar o con diferencia, aparece acá." icono="listo" testid="lotes-vacio" />
        {:else}
          <EstadoVacio titulo="Todavía no controlaste ningún lote." icono="info" testid="lotes-vacio" />
        {/if}
      {:else}
        <Tabla
          class="shrink"
          etiqueta="Lotes de tarjeta"
          testid="tabla-lotes"
          testidFila={() => 'lote-fila'}
          altoFila={38}
          {columnas}
          {filas}
          clave={claveLoteTarjeta}
          elegida={elegido && claveLoteTarjeta(elegido)}
          onElegir={(l) => void elegir(l)}
        >
          {#snippet celda(l: LoteTarjeta, c: ColumnaTabla)}
            {#if c.id === 'lote'}{l.lote}
            {:else if c.id === 'cuenta'}{l.cuentaNombre}
            {:else if c.id === 'cierres'}{cuandoCerro(l.cierres)}
            {:else if c.id === 'pagos'}{l.cantidadPagos}
            {:else if c.id === 'sistema'}{formatearPantalla(l.esperadoCentavos)}
            {:else if c.id === 'anotado'}{l.declaradoCentavos === null ? '—' : formatearPantalla(l.declaradoCentavos)}
            {:else if l.diferenciaCentavos === null}—
            {:else if l.diferenciaCentavos === 0}{formatearPantalla(0)}
            {:else}<Estado tono="atencion" texto={textoDiferenciaTabla(l.diferenciaCentavos, ancho < 1366)} class="justify-end" />{/if}
          {/snippet}
        </Tabla>
      {/if}
      <p class="m-0 shrink-0 text-detalle text-tinta-suave">Cuando llega la liquidación, anotá el total de ventas de cada lote. No mueve plata ni cambia el Cierre Z.</p>
    </Panel>
    {#if elegido}
      {#key claveLoteTarjeta(elegido)}
        <FichaLote bind:this={ficha} lote={elegido} alGuardar={(l) => void guardado(l)} alCambiar={() => void lotesTarjeta.cargar()} alFallar={() => audio.error()} />
      {/key}
    {/if}
  </div>
{/if}

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
