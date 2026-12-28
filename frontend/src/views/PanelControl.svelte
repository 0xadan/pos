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
  import { hayMas, pestanaControlDe, TEXTO_ERROR_PRECIOS } from '../lib/panelControl'
  import { crearCargaPrecios } from '../lib/preciosCarga.svelte'
  import { crearClientePrecios } from '../lib/preciosDesactualizadosApi'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { api } from '../stores/sesion.svelte'
  import Cargando from '../components/base/Cargando.svelte'

  let { pestanas }: { pestanas?: Snippet } = $props()

  const audio = crearAudioWeb()
  const carga = crearCargaPrecios(crearClientePrecios(api), () => audio.error())

  // La subpestaña vive en la ruta: #/informes/control/auditoria (partes = ['control', 'auditoria']).
  const pestana = $derived(pestanaControlDe(ruta.partes))

  const PLAZOS = [15, 30, 60, 90, 180]
  const plazos = $derived(
    [...new Set([...PLAZOS, carga.dias])].filter((d) => d > 0).sort((a, b) => a - b).map((d) => ({ id: d, nombre: `Más de ${d} días` })),
  )

  // La tabla va entera (la lámina no tiene «Ver más»): se traen las páginas que falten, de a una.
  $effect(() => {
    if (carga.total !== null && !carga.cargando && hayMas(carga.filas.length, carga.total) && !carga.cargandoMas && !carga.errorMas) void carga.verMas()
  })

  // Los precios se piden solo al entrar a su subpestaña (las otras dos no los usan).
  $effect(() => {
    if (pestana === 'precios' && carga.total === null && !carga.error && !carga.cargando) void carga.cargar()
  })

  onMount(() => carga.invalidar)
</script>

{#if pestana === 'eventos'}
  <ModalInformeControl {pestanas} />
{:else if pestana === 'auditoria'}
  <PanelAuditoria {pestanas} alError={() => audio.error()} />
{:else}
  <section class="flex min-h-0 flex-1 flex-col gap-3" aria-label="Precios sin cambiar">
    <EncabezadoPantalla titulo="Informes" {pestanas} class="-mx-3 -mt-3">
      {#snippet acciones()}
        {#if carga.total !== null}
          <ListaElegir etiqueta="Sin cambiar hace" value={carga.dias} opciones={plazos} data-testid="cambiar-dias" class="w-42.5" onchange={(d) => void carga.elegirPlazo(d)} />
        {/if}
      {/snippet}
    </EncabezadoPantalla>
    {#if carga.error && carga.total === null}
      <Aviso tipo="error" rol="alert" titulo={TEXTO_ERROR_PRECIOS} testid="control-error" accion={{ texto: 'Reintentar', onclick: () => void carga.reintentar(), testid: 'control-reintentar' }} />
    {:else if carga.total === null}
      <Cargando class="py-6 text-center" />
    {:else}
      {#if carga.error}
        <Aviso tipo="error" rol="alert" titulo={TEXTO_ERROR_PRECIOS} testid="control-error-plazo" accion={{ texto: 'Reintentar', onclick: () => void carga.reintentar(), testid: 'control-reintentar-plazo' }} />
      {/if}
      <TablaPrecios filas={carga.filas} total={carga.total} dias={carga.dias} alCambiar={(id) => irA(`#/productos/${id}`)} />
      {#if carga.errorMas}
        <Aviso tipo="error" rol="alert" titulo={TEXTO_ERROR_PRECIOS} testid="control-error-mas" accion={{ texto: 'Reintentar', onclick: () => void carga.verMas(), testid: 'control-reintentar-mas' }} />
      {/if}
    {/if}
  </section>
{/if}
