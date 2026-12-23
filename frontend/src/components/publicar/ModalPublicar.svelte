<script lang="ts">
  // «Publicar» una oferta (RF-57, RF-73, HU-11, HU-22; T-PC5-02; dibujos Publicar*.dc.html, Almacén, GUIA-ALMACEN 2.3).
  // Modal de 1100×700: a la izquierda formato y plantilla, al centro la vista previa (canvas 1080×N) y a la derecha el
  // texto; en el pie, la insignia «✓ Publicada…» y las tres acciones. Lo que decide qué pasa vive en
  // lib/publicar/control.ts; la imagen la arma lib/publicar/pieza.ts y la pinta lib/publicar/lienzo.ts. Todo con mouse
  // o táctil (ADR 0028), sin teclas nuevas. «Abrir WhatsApp Web» es un enlace externo: nada sale del backend.
  import { onMount, untrack } from 'svelte'
  import { crearClienteConfiguracion } from '../../lib/configuracionApi'
  import { crearClientePublicacion, type ClientePublicacion } from '../../lib/publicacionApi'
  import { avisoDe, crearControlPublicar, publicadaVisible, type EstadoPublicar } from '../../lib/publicar/control'
  import { aPng, dibujarPieza } from '../../lib/publicar/lienzo'
  import { plantillaInicial, plantillasDisponibles, type Plantilla } from '../../lib/publicar/plantillas'
  import type { Formato } from '../../lib/publicar/pieza'
  import { copiarImagen, copiarTexto, hayInternet, suscribirRed } from '../../lib/publicar/portapapeles'
  import { textoPublicada } from '../../lib/publicar/textos'
  import { api } from '../../stores/sesion.svelte'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'
  import Insignia from '../gestion/Insignia.svelte'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import Segmentado from '../marco/Segmentado.svelte'
  import IconoPlantilla from './IconoPlantilla.svelte'

  interface Props {
    ofertaId: number
    onCerrar: () => void
    /** Para pruebas: cliente de la publicación. */
    cliente?: ClientePublicacion
    /** Para pruebas: nombre del comercio. */
    obtenerComercio?: () => Promise<string>
    /** En la página «Difundir ofertas › WhatsApp» (lienzo 00f4): sin marco de ventana; las tres acciones van arriba, a la derecha. */
    enPagina?: boolean
  }
  let { ofertaId, onCerrar, cliente = crearClientePublicacion(api), obtenerComercio = nombreDelComercio, enPagina = false }: Props = $props()

  const FORMATOS: readonly { id: Formato; nombre: string }[] = [
    { id: 'posteo', nombre: 'Posteo' },
    { id: 'estado', nombre: 'Estado' },
  ]

  async function nombreDelComercio(): Promise<string> {
    const c = await crearClienteConfiguracion(api).obtener()
    const n = c.comercio.valores.nombre_fantasia
    return typeof n === 'string' ? n : ''
  }

  let dialogo: HTMLDivElement | undefined = $state()
  let canvas: HTMLCanvasElement | undefined = $state()
  let estado = $state<EstadoPublicar>({
    carga: 'cargando',
    publicacion: null,
    comercio: '',
    publicadaEn: null,
    imagenCopiada: false,
    textoCopiado: false,
    enLinea: hayInternet(),
    finalizada: false,
    falloCopia: null,
  })
  let formato = $state<Formato>('posteo')
  let plantilla = $state<Plantilla>('unica')
  let texto = $state('')

  // El modal se crea con su oferta y no cambia de oferta: se toman los valores iniciales a propósito.
  // svelte-ignore state_referenced_locally
  const control = crearControlPublicar({
    cliente,
    ofertaId,
    obtenerComercio,
    enLinea: () => hayInternet(),
    alCambiar: (e) => {
      const primera = estado.publicacion === null && e.publicacion !== null
      estado = e
      if (primera && e.publicacion) {
        plantilla = plantillaInicial(e.publicacion.items.length)
        texto = e.publicacion.textoPropuesto
      }
    },
    copiarImagen: async () => {
      if (!canvas) return false
      await dibujoTerminado()
      const blob = await aPng(canvas)
      return blob !== null && (await copiarImagen(blob))
    },
    copiarTexto,
  })

  const publicacion = $derived(estado.publicacion)
  const aviso = $derived(avisoDe(estado))
  const publicada = $derived(publicadaVisible(estado))
  const opciones = $derived(plantillasDisponibles(publicacion?.items.length ?? 1))
  const lista = $derived(estado.carga === 'lista')
  const sinInternet = $derived(!estado.enLinea)

  // Pinta la pieza al cargar y cuando cambia formato, plantilla o comercio; descarta un dibujo viejo si llega tarde.
  let vuelta = 0
  let dibujo: Promise<unknown> = Promise.resolve()
  /** Espera a que termine el dibujo vigente: copiar antes sacaría una imagen a medio pintar. */
  async function dibujoTerminado(): Promise<void> {
    let v: number
    do {
      v = vuelta
      await dibujo
    } while (v !== vuelta)
  }
  $effect(() => {
    const p = publicacion
    const c = canvas
    const f = formato
    const pl = plantilla
    const com = estado.comercio
    if (!p || !c) return
    const mia = ++vuelta
    untrack(() => {
      dibujo = dibujarPieza(c, { publicacion: p, comercio: com }, f, pl, () => mia === vuelta).catch(() => {})
    })
  })

  function elegirFormato(f: Formato): void {
    if (f === formato) return
    formato = f
    control.imagenCambio()
  }
  function elegirPlantilla(p: Plantilla): void {
    if (p === plantilla) return
    plantilla = p
    control.imagenCambio()
  }
  function alTeclear(ev: KeyboardEvent): void {
    if (!enPagina && ev.key === 'Escape' && !ev.defaultPrevented) {
      ev.preventDefault()
      onCerrar()
    }
  }

  onMount(() => {
    if (!enPagina) dialogo?.focus()
    const baja = suscribirRed((v) => control.cambioRed(v))
    void control.cargar()
    return () => {
      baja()
      control.cerrar()
    }
  })

  const ETIQUETA = 'text-[0.8125em] font-bold uppercase tracking-[0.05em] text-tinta-2'
  const COPIAR = 'h-[3.5em] rounded-[0.625em] px-[1.25em] whitespace-nowrap'
  const LIBRE = 'border border-borde bg-white font-semibold text-tinta hover:bg-fondo'
  const COPIADO = 'border border-exito-borde bg-exito-fondo font-bold text-exito-texto'
  const APAGADO = 'border-0 bg-superficie-2 font-semibold text-tinta-3'
</script>

<svelte:window onkeydown={alTeclear} />

{#snippet cuerpo()}
  {#if aviso}
    <AvisoGestion tono={aviso.tono} texto={aviso.texto} testid="publicar-aviso">
      {#snippet accion()}
        {#if aviso.reintentar}
          <button
            type="button"
            tabindex="-1"
            data-testid="publicar-reintentar"
            class="h-[3.1429em] rounded-[0.5714em] border border-current bg-white px-[1em] text-[0.875em] font-bold"
            onmousedown={(ev) => ev.preventDefault()}
            onclick={() => void control.cargar()}>Reintentar</button
          >
        {/if}
      {/snippet}
    </AvisoGestion>
  {/if}

  {#if estado.carga === 'cargando'}
    <p role="status" data-testid="publicar-cargando" class="m-0 py-[2em] text-center text-[1.0625em] text-tinta-2">Cargando…</p>
  {/if}

  {#if lista && publicacion}
    <div class="min-h-0 flex-1 {enPagina ? 'grid grid-cols-[minmax(0,1fr)_13em] grid-rows-[auto_minmax(0,1fr)] gap-[0.875em]' : 'flex gap-[1.5em]'}">
      <div class="flex shrink-0 flex-col gap-[0.375em] {enPagina ? 'col-span-2' : 'w-[17.5em]'}">
        <span class={ETIQUETA}>Formato</span>
        <div class="mb-[0.5em]">
          <Segmentado opciones={FORMATOS} elegido={formato} onElegir={elegirFormato} etiqueta="Formato" testid="publicar-formato" />
        </div>
        <span class={ETIQUETA}>Plantilla</span>
        <div class="flex gap-[0.5em] {enPagina ? 'flex-row' : 'flex-col'}">
          {#each opciones as o (o.id)}
            {@const elegida = o.id === plantilla}
            <button
              type="button"
              tabindex="-1"
              disabled={!o.habilitada}
              aria-pressed={elegida}
              data-testid="publicar-plantilla-{o.id}"
              class="flex h-[3.2941em] shrink-0 items-center gap-[0.8235em] {enPagina ? 'flex-1' : ''} rounded-[0.7059em] px-[0.8235em] text-left text-[1.0625em] font-bold {!o.habilitada
                ? 'bg-superficie-2 text-tinta-3'
                : elegida
                  ? 'border-2 border-marca bg-marca-tinte text-tinta'
                  : 'border border-borde bg-white text-tinta hover:bg-fondo'}"
              onmousedown={(ev) => ev.preventDefault()}
              onclick={() => elegirPlantilla(o.id)}
            >
              <IconoPlantilla id={o.id} activa={o.habilitada} />{o.nombre}
            </button>
          {/each}
        </div>
      </div>

      <div class="flex min-h-0 min-w-0 flex-1 items-center justify-center rounded-[0.875em] bg-superficie-2">
        <!-- svelte-ignore a11y_no_interactive_element_to_noninteractive_role -->
        <canvas
          bind:this={canvas}
          width="1080"
          height="1350"
          role="img"
          aria-label="Vista previa"
          data-testid="publicar-canvas"
          class="block h-[27.5em] max-h-[calc(100%-3.25em)] w-auto rounded-[0.625em] {formato === 'posteo' ? 'aspect-[1080/1350]' : 'aspect-[1080/1920]'}"
        ></canvas>
      </div>

      <label class="flex shrink-0 flex-col gap-[0.375em] {enPagina ? 'min-h-0 w-full' : 'w-[21.25em]'}">
        <span class={ETIQUETA}>Texto</span>
        <textarea
          bind:value={texto}
          data-testid="publicar-texto"
          class="min-h-0 flex-1 resize-none rounded-[0.625em] border border-borde-fuerte bg-white px-[0.8235em] py-[0.7059em] text-[1.0625em] leading-[1.5] text-tinta tabular-nums"
          oninput={() => control.textoCambio()}
        ></textarea>
      </label>
    </div>
  {/if}

{/snippet}

{#snippet acciones()}
    {#if publicada}<span class="tabular-nums"><Insignia tono="exito" texto={`✓ ${textoPublicada(publicada)}`} testid="publicar-publicada" /></span>{/if}
    <div class="flex-1"></div>
    <button
      type="button"
      tabindex="-1"
      disabled={!lista}
      aria-live="polite"
      data-testid="publicar-copiar-imagen"
      class="{COPIAR} {!lista ? APAGADO : estado.imagenCopiada ? COPIADO : LIBRE}"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void control.copiarImagen()}>{estado.imagenCopiada ? '✓ Imagen copiada' : 'Copiar imagen'}</button
    >
    <button
      type="button"
      tabindex="-1"
      disabled={!lista}
      aria-live="polite"
      data-testid="publicar-copiar-texto"
      class="{COPIAR} {!lista ? APAGADO : estado.textoCopiado ? COPIADO : LIBRE}"
      onmousedown={(ev) => ev.preventDefault()}
      onclick={() => void control.copiarTexto(texto)}>{estado.textoCopiado ? '✓ Texto copiado' : 'Copiar texto'}</button
    >
    {#if lista && !sinInternet}
      <a
        href="https://web.whatsapp.com"
        target="_blank"
        rel="noopener noreferrer"
        tabindex="-1"
        data-testid="publicar-whatsapp"
        class="boton-primario no-underline hover:text-white"
        onmousedown={(ev) => ev.preventDefault()}
        onclick={() => void control.abrirWhatsApp()}>Abrir WhatsApp Web</a
      >
    {:else}
      <span role="link" aria-disabled="true" data-testid="publicar-whatsapp" class="boton-primario border-0 bg-superficie-2 text-tinta-3 opacity-100">Abrir WhatsApp Web</span>
    {/if}
{/snippet}

{#if enPagina}
  <section class="flex min-h-0 flex-1 flex-col gap-[0.875em]" aria-label="Publicar" data-testid="publicar-pagina">
    <div class="flex flex-none items-center gap-[0.625em]">{@render acciones()}</div>
    {@render cuerpo()}
  </section>
{:else}
<MarcoModal
  titulo={publicacion ? `Publicar · ${publicacion.titulo}` : 'Publicar'}
  idTitulo="titulo-publicar"
  tamano="h-[43.75em] max-w-[68.75em]"
  claseCuerpo="flex flex-col gap-[0.875em] px-[1.5em] py-[1.25em]"
  alinearPie="libre"
  ariaCerrar="Cerrar"
  testid="modal-publicar"
  testidCerrar="modal-publicar-cerrar"
  bind:dialogo
  {onCerrar}
>
  {@render cuerpo()}
  {#snippet pie()}
    {@render acciones()}
  {/snippet}
</MarcoModal>
{/if}
