<script lang="ts">
  // Informes del Dueño (#/informes/<pestaña>; láminas I-*): cada pestaña trae su encabezado, con estas pestañas y sus
  // acciones: Ventas (RF-64), Ganancia y Mapa (RF-22), Mermas (RF-51), Movimientos de caja (RF-76), Auditoría (RF-46) y
  // Precios sin cambiar (RF-45). El Cajero ve «Ventas» y «Mermas», sin costos (RN-21, RN-24). En Mermas el lector elige
  // el producto de «Dar de baja» (RN-15); en las demás pestañas la lectura se ignora con sonido de error.
  import { onMount } from 'svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import InformesTabs from '../components/gestion/InformesTabs.svelte'
  import ModalInformeVentas from '../components/ModalInformeVentas.svelte'
  import ModalMermaBaja from '../components/mermas/ModalMermaBaja.svelte'
  import ModalMermas from '../components/mermas/ModalMermas.svelte'
  import ModalRentabilidad from '../components/rentabilidad/ModalRentabilidad.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { hrefSeccionConfiguracion, pestanaInformesPermitida } from '../lib/gestion'
  import { pestanaControlDe } from '../lib/panelControl'
  import PanelControl from './PanelControl.svelte'
  import { operador } from '../stores/operador.svelte'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const AVISO_LECTOR = 'En esta pantalla no se puede escanear.'

  const audio = crearAudioWeb()

  const pestana = $derived(pestanaInformesPermitida(ruta.partes, operador.estado.rol))
  // «control» se parte en Movimientos de caja, Auditoría y Precios sin cambiar.
  const activa = $derived.by(() => {
    if (pestana === 'rentabilidad') return 'ganancia' as const
    if (pestana !== 'control') return pestana
    const sub = pestanaControlDe(ruta.partes)
    return sub === 'eventos' ? ('movimientos' as const) : sub
  })

  // Mermas (RF-51): la baja recién hecha va destacada en el listado.
  let destacado = $state<number | null>(null)
  let bajaRef: { elegirPorCodigo(codigo: string): Promise<boolean> } | undefined = $state()
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: (codigo) => {
        if (pestana === 'mermas' && bajaRef) {
          void bajaRef.elegirPorCodigo(codigo).then((ok) => {
            if (!ok) audio.error()
          })
          return
        }
        audio.error()
        avisoLector = { texto: AVISO_LECTOR, marca: ++marcaAviso }
      },
    })
  })
</script>

{#snippet pestanas()}<InformesTabs {activa} cajero={operador.estado.rol === 'CAJERO'} />{/snippet}
{#snippet panelBaja()}
  <ModalMermaBaja sinCostos={operador.estado.rol === 'CAJERO'} bind:this={bajaRef} onHecha={(baja) => (destacado = baja.id)} />
{/snippet}

{#key pestana}
  {#if pestana === 'ventas'}
    <ModalInformeVentas enPagina {pestanas} onCerrar={() => irA('#/')} />
  {:else if pestana === 'control'}
    <PanelControl {pestanas} />
  {:else if pestana === 'rentabilidad' || pestana === 'mapa'}
    <ModalRentabilidad {pestanas} pestana={pestana === 'mapa' ? 'mapa' : 'ganancia'} onCargarComisiones={() => irA(hrefSeccionConfiguracion('cuentas-de-cobro'))} />
  {:else}
    <ModalMermas {pestanas} sinPlanilla={operador.estado.rol === 'CAJERO'} panel={panelBaja} destacadoId={destacado} onHecha={() => (destacado = null)} />
  {/if}
{/key}

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
