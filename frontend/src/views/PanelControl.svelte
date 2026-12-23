<script lang="ts">
  // Informes › Movimientos de caja, Auditoría y Precios sin cambiar (#/informes/control[/<sub>]; RF-45, RF-46, RF-76,
  // HU-15, HU-19). Solo lee: «Cambiar el precio» abre la ficha del producto. El lector lo atiende `Informes` (sonido de error).
  import { onMount, type Snippet } from 'svelte'
  import ModalInformeControl from '../components/ModalInformeControl.svelte'
  import Aviso from '../components/base/Aviso.svelte'
  import ListaElegir from '../components/base/ListaElegir.svelte'
  import EncabezadoPantalla from '../components/base/EncabezadoPantalla.svelte'
  import PanelAuditoria from '../components/auditoria/PanelAuditoria.svelte'
  import TablaPrecios from '../components/panelcontrol/TablaPrecios.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { FILAS_POR_PEDIDO, hayMas, pestanaControlDe, TEXTO_ERROR_PRECIOS } from '../lib/panelControl'
  import { crearClientePrecios, type ProductoDesactualizado } from '../lib/preciosDesactualizadosApi'
  import { crearVigencia } from '../lib/vigencia'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'

  let { pestanas }: { pestanas?: Snippet } = $props()

  const audio = crearAudioWeb()
  const cliente = crearClientePrecios(api)
  const vigencia = crearVigencia()

  // La subpestaña vive en la ruta: #/informes/control/auditoria (partes = ['control', 'auditoria']).
  const pestana = $derived(pestanaControlDe(ruta.partes))
  let filas = $state<ProductoDesactualizado[]>([])
  let total = $state<number | null>(null)
  let dias = $state(0)
  let error = $state(false)
  let cargando = $state(false)
  let cargandoMas = $state(false)
  // «Ver más» que falló: lo ya cargado se conserva y el error va abajo, con «Reintentar».
  let errorMas = $state(false)

  // El plazo que se está mirando (null: el configurado). El backend todavía no atiende `dias`: si responde otro, se dice.
  let pedidos = $state<number | null>(null)
  let pendiente = $state(false)
  const PLAZOS = [15, 30, 60, 90, 180]
  const plazos = $derived(
    [...new Set([...PLAZOS, dias])].filter((d) => d > 0).sort((a, b) => a - b).map((d) => ({ id: d, nombre: `Más de ${d} días` })),
  )

  function elegirPlazo(d: number): void {
    pedidos = d
    void cargar()
  }

  async function cargar(): Promise<void> {
    const token = vigencia.nueva()
    error = false
    cargando = true
    try {
      const r = await cliente.obtener(0, FILAS_POR_PEDIDO, undefined, pedidos ?? undefined)
      if (!vigencia.esVigente(token)) return
      pendiente = pedidos !== null && r.dias !== pedidos
      filas = r.productos
      total = r.total
      dias = r.dias
    } catch {
      if (!vigencia.esVigente(token)) return
      error = true
    } finally {
      if (vigencia.esVigente(token)) cargando = false
    }
  }

  async function verMas(): Promise<void> {
    if (cargandoMas) return
    const token = vigencia.nueva()
    cargandoMas = true
    errorMas = false
    try {
      const r = await cliente.obtener(filas.length, FILAS_POR_PEDIDO, undefined, pedidos ?? undefined)
      if (!vigencia.esVigente(token)) return
      // Una página sin nada nuevo corta el pedido en cadena de los filtros.
      const nuevas = r.productos.filter((p) => !filas.some((f) => f.productoId === p.productoId))
      filas = [...filas, ...nuevas]
      total = nuevas.length === 0 ? filas.length : r.total
      dias = r.dias
    } catch {
      if (!vigencia.esVigente(token)) return
      audio.error()
      errorMas = true
    } finally {
      cargandoMas = false
    }
  }

  let filtrando = $state(false)
  // Con un filtro puesto se traen las páginas que falten, de a una.
  $effect(() => {
    if (filtrando && total !== null && hayMas(filas.length, total) && !cargandoMas && !errorMas) void verMas()
  })

  // Los precios se piden solo al entrar a su subpestaña (las otras dos no los usan).
  $effect(() => {
    if (pestana === 'precios' && total === null && !error && !cargando) void cargar()
  })

  onMount(() => () => vigencia.invalidar())
</script>

{#if pestana === 'eventos'}
  <ModalInformeControl {pestanas} />
{:else if pestana === 'auditoria'}
  <PanelAuditoria {pestanas} alError={() => audio.error()} />
{:else}
  <section class="flex min-h-0 flex-1 flex-col gap-3" aria-label="Precios sin cambiar">
    <EncabezadoPantalla titulo="Informes" {pestanas} class="-mx-3 -mt-3">
      {#snippet acciones()}
        {#if pendiente}<span role="status" class="text-control text-tinta-suave" data-testid="precios-pendiente">Todavía no está disponible.</span>{/if}
        {#if total !== null}
          <ListaElegir etiqueta="Sin cambiar hace" value={dias} opciones={plazos} data-testid="cambiar-dias" class="w-42.5" onchange={elegirPlazo} />
        {/if}
      {/snippet}
    </EncabezadoPantalla>
    {#if error && total === null}
      <Aviso tipo="error" rol="alert" titulo={TEXTO_ERROR_PRECIOS} testid="control-error" accion={{ texto: 'Reintentar', onclick: () => void cargar(), testid: 'control-reintentar' }} />
    {:else if total === null}
      <p class="m-0 py-6 text-center text-tinta-suave">Cargando…</p>
    {:else}
      <TablaPrecios {filas} {total} {dias} {cargandoMas} alCambiar={(id) => irA(`#/productos/${id}`)} alVerMas={() => void verMas()} alFiltrar={() => (filtrando = true)} />
      {#if errorMas}
        <Aviso tipo="error" rol="alert" titulo={TEXTO_ERROR_PRECIOS} testid="control-error-mas" accion={{ texto: 'Reintentar', onclick: () => void verMas(), testid: 'control-reintentar-mas' }} />
      {/if}
    {/if}
  </section>
{/if}
