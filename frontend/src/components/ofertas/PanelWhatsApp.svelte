<script lang="ts">
  // Contenido de la ventana «Mandar por WhatsApp» (ModalWhatsApp; antes la pestaña de «Difundir ofertas») (lienzo 00f4, ProdPublicar; RF-14, RF-57, RF-73, T-PC5-02). Izquierda: «Qué ofertas»
  // (las vigentes, con casillas), las fotos de los productos y la propuesta con IA; derecha: la pieza (formato, plantilla, vista
  // previa, texto) y «Copiar imagen», «Copiar texto» y «Abrir WhatsApp Web», que son los de «Publicar» de siempre (ModalPublicar
  // en página). Una oferta por pieza: con varias tildadas, la pieza es la primera y un aviso ámbar dice lo que falta (PENDIENTE-BACKEND:
  // lib/difundirApi). Sin campo de código: la lectura se ignora (RN-15).
  import { onMount } from 'svelte'
  import { crearAudioWeb } from '../../lib/audio'
  import { crearClienteDifundir } from '../../lib/difundirApi'
  import { mensajePendiente } from '../../lib/gestionPanelesApi'
  import { PENDIENTE } from '../../lib/pendientesGestion'
  import type { Oferta } from '../../lib/ofertasApi'
  import { alternar, conservar, enOrdenDeLista } from '../../lib/ofertasSeleccion'
  import { textoHasta, TEXTO_TIPO } from '../../lib/ofertasVista'
  import { clienteOfertas } from '../../stores/ofertasAlertas.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import ModalPublicar from '../publicar/ModalPublicar.svelte'

  interface Props {
    /** Ofertas que otra pantalla pidió tildar (la selección de Ofertas). */
    ofertasPedidas?: readonly number[]
  }
  let { ofertasPedidas = [] }: Props = $props()

  const audio = crearAudioWeb()
  const difundir = crearClienteDifundir()
  // svelte-ignore state_referenced_locally
  const pedidas = [...ofertasPedidas]

  let ofertas = $state<Oferta[]>([])
  let elegidas = $state<number[]>([])
  let cargando = $state(true)
  let error = $state(false)
  let aviso = $state<string | null>(null)

  const visibles = $derived(ofertas.filter((o) => o.vigente || pedidas.includes(o.id)))
  const ids = $derived(enOrdenDeLista(elegidas, ofertas.map((o) => o.id)))
  const primera = $derived(ids[0] ?? null)

  async function cargar(): Promise<void> {
    error = false
    try {
      ofertas = await clienteOfertas.listar()
      const validas = pedidas.filter((id) => ofertas.some((o) => o.id === id))
      elegidas = validas.length > 0 && elegidas.length === 0 ? validas : conservar(elegidas, ofertas.map((o) => o.id))
      if (elegidas.length === 0) {
        const una = ofertas.find((o) => o.vigente)
        if (una) elegidas = [una.id]
      }
    } catch {
      error = true
    } finally {
      cargando = false
    }
  }

  /** Cada acción de IA o catálogo que el backend todavía no tiene deja su aviso ámbar y no rompe nada. */
  async function pendiente(accion: () => Promise<unknown>): Promise<void> {
    try {
      await accion()
      aviso = null
    } catch (e) {
      aviso = mensajePendiente(e)
    }
  }

  function alternarOferta(id: number): void {
    if (!PENDIENTE.whatsappVariasOfertas) {
      elegidas = [id]
      aviso = null
      return
    }
    elegidas = alternar(elegidas, id)
    if (PENDIENTE.whatsappVariasOfertas && elegidas.length > 1) void pendiente(() => difundir.piezaConVarias(enOrdenDeLista(elegidas, ofertas.map((o) => o.id))))
    else aviso = null
  }

  onMount(() => void cargar())

  /** La lectura del lector no tiene destino acá (RN-15): se ignora con sonido de error. */
  export function leer(_codigo: string): void {
    audio.error()
  }
</script>

<div class="grid min-h-0 flex-1 grid-cols-[17em_minmax(0,1fr)] gap-[1em]" data-testid="pestana-whatsapp">
  <section class="flex min-h-0 flex-col gap-[0.75em] overflow-y-auto rounded-[1em] border border-borde bg-superficie p-[1em] leading-[normal]" aria-label="Qué difundir">
    <h3 class="m-0 text-[0.8125em] leading-[1.3846] font-bold tracking-[0.06em] text-tinta-2 uppercase">Qué ofertas</h3>
    {#if error}
      <div class="flex items-center gap-[0.75em] text-error-texto" role="alert" data-testid="whatsapp-ofertas-error">
        No se pudieron cargar las ofertas.
        <button type="button" class="boton-secundario" onclick={() => void cargar()}>Reintentar</button>
      </div>
    {:else}
      <ul class="m-0 flex-none list-none overflow-hidden rounded-[0.75em] border border-borde p-0" data-testid="whatsapp-lista">
        {#each visibles as o (o.id)}
          <li class="border-b border-superficie-2 last:border-b-0">
            <label class="flex min-h-[3.5em] cursor-pointer items-center gap-[0.75em] px-[0.75em] py-[0.375em]">
              {#if PENDIENTE.whatsappVariasOfertas}
                <input type="checkbox" class="casilla-marca m-0 size-[1.5em] flex-none cursor-pointer" checked={elegidas.includes(o.id)} onchange={() => alternarOferta(o.id)} data-testid="whatsapp-oferta" data-id={o.id} />
              {:else}
                <input type="radio" name="whatsapp-oferta" class="casilla-marca m-0 size-[1.5em] flex-none cursor-pointer" checked={elegidas.includes(o.id)} onchange={() => alternarOferta(o.id)} data-testid="whatsapp-oferta" data-id={o.id} />
              {/if}
              <span class="min-w-0 flex-1">
                <b class="block truncate font-bold">{o.titulo}</b>
                <span class="num block truncate text-[0.8125em] text-tinta-2">{TEXTO_TIPO[o.tipo]} · {textoHasta(o)}</span>
              </span>
            </label>
          </li>
        {:else}
          <li class="px-[0.75em] py-[1em] text-tinta-2" data-testid="whatsapp-vacio">{cargando ? 'Cargando…' : 'No hay ofertas vigentes.'}</li>
        {/each}
      </ul>
    {/if}

    {#if PENDIENTE.whatsappOtraFoto}
      <h3 class="m-0 mt-[0.25em] text-[0.8125em] leading-[1.3846] font-bold tracking-[0.06em] text-tinta-2 uppercase">Fotos de tus productos</h3>
      <button type="button" class="boton-fila self-start" data-testid="whatsapp-otra-foto" onclick={() => void pendiente(() => difundir.sumarFotoDelCatalogo(0))}>+ Otra foto del catálogo</button>
    {/if}

    {#if PENDIENTE.whatsappProponerIA || PENDIENTE.whatsappGuardarDiseno}
      <h3 class="m-0 mt-[0.25em] text-[0.8125em] leading-[1.3846] font-bold tracking-[0.06em] text-tinta-2 uppercase">Con ayuda</h3>
      <p class="m-0 text-[0.875em] leading-[1.3571] text-tinta-2">Propone el texto, la plantilla y el orden usando tus fotos.</p>
      <div class="flex flex-wrap gap-[0.5em]">
        {#if PENDIENTE.whatsappProponerIA}
          <button type="button" class="boton-fila" data-testid="whatsapp-ia" onclick={() => void pendiente(() => difundir.proponerConIA(ids))}>Proponer con IA</button>
        {/if}
        {#if PENDIENTE.whatsappGuardarDiseno}
          <button type="button" class="boton-fila" data-testid="whatsapp-guardar-diseno" onclick={() => void pendiente(() => difundir.guardarDiseno({ nombre: '', plantilla: '', colores: '' }))}>+ Guardar este</button>
        {/if}
      </div>
    {/if}
    {#if aviso}<AvisoGestion tono="aviso" texto={aviso} testid="whatsapp-aviso" onCerrar={() => (aviso = null)} />{/if}
  </section>

  <div class="flex min-h-0 min-w-0 flex-col rounded-[1em] border border-borde bg-superficie p-[1em]">
    {#if primera === null}
      <div class="flex min-h-0 flex-1 items-center justify-center rounded-[0.875em] bg-superficie-2 text-tinta-2" data-testid="whatsapp-sin-elegir">Elegí una oferta para armar el mensaje.</div>
    {:else}
      {#key primera}
        <ModalPublicar ofertaId={primera} enPagina onCerrar={() => {}} />
      {/key}
    {/if}
  </div>
</div>
