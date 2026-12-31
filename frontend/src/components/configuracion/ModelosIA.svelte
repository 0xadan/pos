<script lang="ts">
  // Los dos modelos de la IA, dentro del panel «Clave y modelos» (H-Modelo-IA; T-NUE-156, RF-82), solo con el Dueño.
  // El backend prueba, guarda y audita; sus mensajes se muestran tal cual.
  import { onMount, untrack } from 'svelte'
  import { mensajeError } from '../../lib/api'
  import type { CambioModelos, ClienteIA, ModelosDisponibles, ModelosVigentes } from '../../lib/iaApi'
  import {
    MODELO_GUARDADO,
    MODELO_ORIGINAL,
    cambioModelos,
    campoConError,
    fallaDeLista,
    type CampoModelo,
    type FallaLista,
    type ParModelos,
  } from '../../lib/modelosIA'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Estado from '../base/Estado.svelte'
  import CambiarModelo from './CambiarModelo.svelte'
  import ModeloCampo from './ModeloCampo.svelte'

  interface Props {
    ia: ClienteIA
    /** Cambia cuando cambia la clave: la lista se vuelve a pedir. */
    claveVersion?: string
    /** Se llamó a Google: el estado de la clave puede haber cambiado. */
    onLlamada?: () => void
    inicial?: ModelosVigentes | null
  }
  let { ia, claveVersion = '', onLlamada, inicial = null }: Props = $props()

  const par = (v: ModelosVigentes): ParModelos => ({ texto: v.modelo_texto, imagen: v.modelo_imagen })

  let vigentes = $state.raw<ModelosVigentes | null>(untrack(() => inicial))
  let campos = $state<ParModelos>(untrack(() => (inicial ? par(inicial) : { texto: '', imagen: '' })))
  let noCarga = $state(false)

  let lista = $state.raw<ModelosDisponibles | null>(null)
  let listaDe = ''
  let cargandoLista = $state(false)
  let fallaLista = $state.raw<FallaLista | null>(null)

  let ventana = $state.raw<{ cambio: CambioModelos; volver: boolean } | null>(null)
  let enviando = $state(false)
  let resultado = $state('')
  let error = $state('')
  let mal = $state<CampoModelo | 'ambos' | null>(null)
  let reloj: ReturnType<typeof setTimeout> | undefined

  const cambio = $derived(vigentes ? cambioModelos(par(vigentes), campos) : null)
  const tocado = $derived(vigentes !== null && (campos.texto !== vigentes.modelo_texto || campos.imagen !== vigentes.modelo_imagen))
  const enOriginal = $derived(vigentes !== null && vigentes.modelo_texto === vigentes.fabrica.modelo_texto && vigentes.modelo_imagen === vigentes.fabrica.modelo_imagen)

  async function leer(): Promise<void> {
    noCarga = false
    try {
      const v = await ia.modelos()
      vigentes = v
      campos = par(v)
    } catch {
      noCarga = true
    }
  }

  async function pedirLista(): Promise<void> {
    if (cargandoLista || (lista !== null && listaDe === claveVersion)) return
    const version = claveVersion
    lista = null
    fallaLista = null
    cargandoLista = true
    try {
      lista = await ia.modelosDisponibles()
      listaDe = version
    } catch (e) {
      fallaLista = fallaDeLista(e)
    } finally {
      cargandoLista = false
      onLlamada?.()
    }
  }

  function empezar(volver: boolean): void {
    clearTimeout(reloj)
    resultado = ''
    error = ''
    mal = null
    if (!volver) {
      if (cambio) ventana = { cambio, volver }
    } else if (vigentes && enOriginal) {
      // Ya se usa el original: solo se descarta lo escrito.
      campos = par(vigentes)
    } else ventana = { cambio: { modelo_texto: '', modelo_imagen: '' }, volver }
  }

  const renglones = $derived.by(() => {
    if (!ventana || !vigentes) return []
    const { cambio: c, volver } = ventana
    const nuevo = volver ? vigentes.fabrica : c
    return [
      { rotulo: 'Modelo de texto', modelo: nuevo.modelo_texto },
      { rotulo: 'Modelo de imágenes', modelo: nuevo.modelo_imagen },
    ].filter((r): r is { rotulo: string; modelo: string } => r.modelo !== undefined)
  })

  function guardado(v: ModelosVigentes): void {
    const volvio = ventana?.volver === true
    vigentes = v
    campos = par(v)
    ventana = null
    resultado = volvio ? MODELO_ORIGINAL : MODELO_GUARDADO
    reloj = setTimeout(() => (resultado = ''), 6000)
    onLlamada?.()
  }

  function fallo(e: unknown): void {
    mal = ventana ? campoConError(e, ventana.cambio) : null
    ventana = null
    error = mensajeError(e)
    onLlamada?.()
  }

  onMount(() => {
    if (vigentes === null) void leer()
    return () => clearTimeout(reloj)
  })
</script>

<div class="flex flex-col gap-2.5" data-testid="ia-modelos">
  {#if noCarga}
    <Aviso tipo="atencion" titulo="No se pudo ver qué modelo se usa." accion={{ texto: 'Reintentar', onclick: () => void leer() }} />
  {/if}
  <div class="flex items-end gap-2">
    <ModeloCampo
      rotulo="Modelo de texto"
      testid="ia-modelo-texto"
      bind:value={campos.texto}
      vigente={vigentes?.modelo_texto ?? ''}
      opciones={lista?.texto ?? null}
      cargando={cargandoLista}
      falla={fallaLista}
      onAbrir={() => void pedirLista()}
      invalido={mal === 'texto' || mal === 'ambos'}
      disabled={vigentes === null || enviando}
    />
    <ModeloCampo
      rotulo="Modelo de imágenes"
      testid="ia-modelo-imagen"
      alinear="derecha"
      bind:value={campos.imagen}
      vigente={vigentes?.modelo_imagen ?? ''}
      opciones={lista?.imagen ?? null}
      cargando={cargandoLista}
      falla={fallaLista}
      onAbrir={() => void pedirLista()}
      invalido={mal === 'imagen' || mal === 'ambos'}
      disabled={vigentes === null || enviando}
    />
  </div>
  <div class="flex items-center gap-2">
    <Boton variante="principal" icono="listo" disabled={!cambio || enviando} onclick={() => empezar(false)}>Probar y guardar</Boton>
    <Boton disabled={vigentes === null || (enOriginal && !tocado) || enviando} onclick={() => empezar(true)}>Volver al original</Boton>
    {#if error}
      <div class="flex min-w-0 flex-1" role="alert"><Estado tono="error" texto={error} frase testid="ia-modelo-error" /></div>
    {:else}
      <div class="flex min-w-0 flex-1" role="status">
        {#if resultado}<Estado tono="listo" texto={resultado} frase testid="ia-modelo-resultado" />{/if}
      </div>
    {/if}
  </div>
</div>

{#if ventana}
  {@const v = ventana}
  <CambiarModelo
    volver={v.volver}
    {renglones}
    guardar={(pin) => ia.guardarModelos(v.cambio, pin)}
    onGuardado={guardado}
    onError={fallo}
    onCerrar={() => (ventana = null)}
    onEnviando={(si) => (enviando = si)}
  />
{/if}
