<script lang="ts">
  // Tarjeta del borrador «oferta» (RF-83; dibujo AsistenteBorradorOferta): miniatura de la pieza, título, tipo y fechas,
  // «Borrador» y los botones «Ver imagen», «Cartel» y «Revisar oferta». Activar la oferta se hace en su ficha, con PIN si hace falta.
  import { onMount } from 'svelte'
  import type { Borrador } from '../../lib/asistenteApi'
  import { crearClienteConfiguracion } from '../../lib/configuracionApi'
  import { crearClienteOfertasApi, type ClienteOfertasApi, type Oferta } from '../../lib/ofertasApi'
  import { estadoVisible, subtitulo } from '../../lib/ofertasVista'
  import { crearClientePublicacion, type ClientePublicacion } from '../../lib/publicacionApi'
  import { dibujarPieza } from '../../lib/publicar/lienzo'
  import { plantillaInicial } from '../../lib/publicar/plantillas'
  import { api } from '../../stores/sesion.svelte'
  import Insignia from '../gestion/Insignia.svelte'

  interface Props {
    borrador: Extract<Borrador, { tipo: 'OFERTA' }>
    onVerImagen: (ofertaId: number) => void
    onCartel: (ofertaId: number) => void
    onRevisarOferta: (ofertaId: number) => void
    /** Para pruebas. */
    ofertas?: Pick<ClienteOfertasApi, 'obtener'>
    publicacion?: Pick<ClientePublicacion, 'obtener'>
    obtenerComercio?: () => Promise<string>
  }
  let {
    borrador,
    onVerImagen,
    onCartel,
    onRevisarOferta,
    ofertas = crearClienteOfertasApi(api),
    publicacion = crearClientePublicacion(api),
    obtenerComercio = nombreDelComercio,
  }: Props = $props()

  async function nombreDelComercio(): Promise<string> {
    const c = await crearClienteConfiguracion(api).obtener()
    const n = c.comercio.valores.nombre_fantasia
    return typeof n === 'string' ? n : ''
  }

  let oferta = $state<Oferta | null>(null)
  let canvas: HTMLCanvasElement | undefined = $state()
  let miniatura = $state(false)

  onMount(() => {
    let vivo = true
    ofertas
      .obtener(borrador.ofertaId)
      .then((o) => {
        if (vivo) oferta = o
      })
      .catch(() => {})
    void Promise.all([publicacion.obtener(borrador.ofertaId), obtenerComercio().catch(() => '')])
      .then(async ([p, comercio]) => {
        if (!vivo || !canvas) return
        await dibujarPieza(canvas, { publicacion: p, comercio }, 'posteo', plantillaInicial(p.items.length), () => vivo)
        if (vivo) miniatura = true
      })
      .catch(() => {})
    return () => (vivo = false)
  })

  const boton = 'h-[2.75em] rounded-[0.5em] border border-borde bg-white px-[0.875em] text-[0.875em] font-semibold whitespace-nowrap text-tinta hover:bg-suave'
</script>

<div class="flex w-full max-w-[49.75em] shrink-0 items-center gap-[1em] self-start rounded-[0.75em] border border-borde bg-suave px-[1.125em] py-[0.875em]" data-testid="asistente-borrador" data-tipo="OFERTA">
  <canvas bind:this={canvas} aria-hidden="true" class="h-[7.625em] w-[6.1em] shrink-0 rounded-[0.25em] border border-borde bg-white object-contain {miniatura ? '' : 'invisible'}" data-testid="asistente-oferta-miniatura"></canvas>
  <div class="min-w-0 flex-1">
    <div class="flex items-start gap-[0.75em]">
      <div class="min-w-0 flex-1">
        <div class="truncate text-[1.125em] font-bold" data-testid="asistente-oferta-titulo">{oferta ? oferta.titulo : 'Oferta en borrador'}</div>
        {#if oferta}<div class="text-[0.9375em] text-tinta-2">{subtitulo(oferta)}</div>{/if}
      </div>
      <Insignia tono="neutra" texto={oferta ? estadoVisible(oferta, new Date()) : 'Borrador'} />
    </div>
    <div class="mt-[0.75em] flex flex-wrap gap-[0.5em]">
      <button type="button" class={boton} data-testid="asistente-oferta-imagen" onclick={() => onVerImagen(borrador.ofertaId)}>Ver imagen</button>
      <button type="button" class={boton} data-testid="asistente-oferta-cartel" onclick={() => onCartel(borrador.ofertaId)}>Cartel</button>
      <button type="button" class={boton} data-testid="asistente-oferta-revisar" onclick={() => onRevisarOferta(borrador.ofertaId)}>Revisar oferta</button>
    </div>
  </div>
</div>
