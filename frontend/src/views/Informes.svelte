<script lang="ts">
  // Informes del Dueño (#/informes/<pestaña>; propuesta 0053, T-DIS-09): Ventas (RF-64), Control (RF-76),
  // Rentabilidad (RF-22) y Mermas (RF-51), cada una con el cuerpo que ya existía (los modales de la caja, ahora
  // `enPagina`). El Cajero ve solo «Ventas» (RN-21: las demás rutas dan 403). `Alt+Z` sigue abriendo Ventas como modal
  // en la caja. «Dar de baja» de Mermas abre su formulario encima y el lector elige el producto (RN-15); en las demás
  // pestañas la lectura se ignora con sonido de error.
  import { onMount } from 'svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import InformesTabs from '../components/gestion/InformesTabs.svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import ModalInformeVentas from '../components/ModalInformeVentas.svelte'
  import ModalMermaBaja from '../components/mermas/ModalMermaBaja.svelte'
  import ModalMermas from '../components/mermas/ModalMermas.svelte'
  import ModalRentabilidad from '../components/rentabilidad/ModalRentabilidad.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { hrefSeccionConfiguracion, pestanaInformesPermitida, pestanasInformesPara } from '../lib/gestion'
  import { pestanaControlDe } from '../lib/panelControl'
  import { crearClientePrecios } from '../lib/preciosDesactualizadosApi'
  import { api } from '../stores/sesion.svelte'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../lib/volver'
  import PanelControl from './PanelControl.svelte'
  import { operador } from '../stores/operador.svelte'
  import { irA, ruta } from '../stores/ruta.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const AVISO_LECTOR = 'En esta pantalla no se puede escanear.'

  const audio = crearAudioWeb()

  const pestana = $derived(pestanaInformesPermitida(ruta.partes, operador.estado.rol))
  const pestanas = $derived(pestanasInformesPara(operador.estado.rol))
  // La pestaña de la barra de 00f4: «control» se parte en Movimientos de caja, Auditoría y Precios sin cambiar.
  const activa = $derived.by(() => {
    if (pestana === 'rentabilidad') return 'ganancia' as const
    if (pestana !== 'control') return pestana
    const sub = pestanaControlDe(ruta.partes)
    return sub === 'eventos' ? ('movimientos' as const) : sub
  })
  let viejos = $state(0)

  // Mermas (RF-51): el listado queda montado debajo del formulario «Dar de baja» (conserva período y vista).
  let bajaAbierta = $state(false)
  let destacado = $state<number | null>(null)
  let bajaRef: { confirmar(): Promise<void>; volver(): void; elegirPorCodigo(codigo: string): Promise<boolean> } | undefined = $state()
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  function volverAlListado(id: number | null = null): void {
    bajaAbierta = false
    destacado = id
  }

  // Con el formulario abierto, Esc lo cierra y Enter lo confirma (en la caja lo reparte `teclado/caja.ts`).
  function alTeclear(ev: KeyboardEvent): void {
    if (!bajaAbierta || bajaRef === undefined) return
    if (esTeclaVolver(ev)) {
      if (teclaUsada(ev)) return
      usarTecla(ev)
      bajaRef.volver()
    } else if (ev.key === 'Enter' && !ev.repeat && !(ev.target instanceof HTMLTextAreaElement)) {
      ev.preventDefault()
      void bajaRef.confirmar()
    }
  }

  onMount(() => {
    if (teclado.estado.config === null) void teclado.cargar()
    // La cuenta de «Precios sin cambiar»: solo el Dueño (el Cajero no ve esa pestaña).
    if (operador.estado.rol !== 'CAJERO') {
      crearClientePrecios(api)
        .obtener(0, 1)
        .then((r) => (viejos = r.total))
        .catch(() => {})
    }
    return instalarLector<null>({
      umbralMs: () => teclado.estado.config?.lectorUmbralMs ?? UMBRAL_POR_DEFECTO_MS,
      contexto: () => null,
      alLeer: (codigo) => {
        if (pestana === 'mermas' && bajaAbierta && bajaRef) {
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

<svelte:window onkeydown={alTeclear} />

<CabeceraGestion titulo="Informes" />

{#if pestanas.length > 1}
  <InformesTabs {activa} {viejos} />
{/if}

{#key pestana}
  {#if pestana === 'ventas'}
    <ModalInformeVentas enPagina onCerrar={() => irA('#/')} />
  {:else if pestana === 'control'}
    <PanelControl />
  {:else if pestana === 'rentabilidad' || pestana === 'mapa'}
    <ModalRentabilidad enPagina pestana={pestana === 'mapa' ? 'mapa' : 'ganancia'} onCerrar={() => irA('#/')} onCargarComisiones={() => irA(hrefSeccionConfiguracion('cuentas-de-cobro'))} />
  {:else}
    <ModalMermas
      enPagina
      onCerrar={() => irA('#/')}
      onDarDeBaja={() => {
        destacado = null
        bajaAbierta = true
      }}
      destacadoId={destacado}
      onHecha={() => (destacado = null)}
    />
    {#if bajaAbierta}
      <ModalMermaBaja bind:this={bajaRef} onVolver={() => volverAlListado()} onHecha={(baja) => volverAlListado(baja.id)} />
    {/if}
  {/if}
{/key}

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
