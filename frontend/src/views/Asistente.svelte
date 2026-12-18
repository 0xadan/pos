<script lang="ts">
  // Asistente de consultas (#/asistente; RF-82, RN-24, HU-23; propuesta 0053, T-DIS-09): solo Dueño (la ruta la veda el
  // Cajero en lib/gestion.ts). Es el cuerpo de siempre (ModalAsistente) en una página; los botones que iban a otra
  // pantalla ahora navegan. El lector se ignora con sonido de error (RN-15).
  import { onMount } from 'svelte'
  import ModalAsistente from '../components/asistente/ModalAsistente.svelte'
  import AvisoLector from '../components/AvisoLector.svelte'
  import CabeceraGestion from '../components/gestion/CabeceraGestion.svelte'
  import { crearAudioWeb } from '../lib/audio'
  import { hrefSeccionConfiguracion } from '../lib/gestion'
  import { esTeclaVolver, teclaUsada, usarTecla } from '../lib/volver'
  import { irA } from '../stores/ruta.svelte'
  import { teclado } from '../stores/teclado.svelte'
  import { UMBRAL_POR_DEFECTO_MS } from '../teclado/lector'
  import { instalarLector } from '../teclado/lectorDom'

  const AVISO_LECTOR = 'En esta pantalla no se puede escanear.'
  const audio = crearAudioWeb()

  let asistenteRef: { confirmar(): void | Promise<void>; volver(): boolean } | undefined = $state()
  let avisoLector = $state<{ texto: string; marca: number } | null>(null)
  let marcaAviso = 0

  // Esc con «Ver imagen» o «Cartel» encima cierra esa ventana sola; Enter en el campo envía la consulta.
  function alTeclear(ev: KeyboardEvent): void {
    if (asistenteRef === undefined) return
    if (esTeclaVolver(ev)) {
      if (!teclaUsada(ev) && asistenteRef.volver()) usarTecla(ev)
    } else if (ev.key === 'Enter' && !ev.repeat && (ev.target instanceof HTMLInputElement || ev.target === document.body)) {
      ev.preventDefault()
      void asistenteRef.confirmar()
    }
  }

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

<svelte:window onkeydown={alTeclear} />

<CabeceraGestion titulo="Asistente" />

<ModalAsistente
  bind:this={asistenteRef}
  enPagina
  onCerrar={() => irA('#/')}
  onIrAConfiguracion={() => irA(hrefSeccionConfiguracion('asistente-e-ia'))}
  onVerEtiquetas={() => irA('#/productos/etiquetas')}
  onIr={(hash) => irA(hash)}
/>

{#if avisoLector}
  {#key avisoLector.marca}
    <AvisoLector texto={avisoLector.texto} marca={avisoLector.marca} onCerrar={() => (avisoLector = null)} />
  {/key}
{/if}
