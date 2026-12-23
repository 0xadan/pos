<script lang="ts">
  // «Probar» un modelo de cartel, del sistema o subido (RF-16, propuesta 0068): se ve grande y se imprime uno de prueba en la
  // Epson, sin pasar por la cola. Los de Vidriera son hojas A4: solo se ven. El del sistema va con una oferta de muestra.
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import type { Partes } from '../../lib/cartelesApi'
  import { medidasDeSvg, svgAPng } from '../../lib/cartelesImprimir'
  import { instalarLetrasPagina } from '../../lib/cartelesLetras'
  import { esEpson, tamanoDestino } from '../../lib/cartelesModelos'
  import { rellenoDeCartel } from '../../lib/cartelModelo'
  import { modeloAPng } from '../../lib/etiquetaModeloRaster'
  import type { ClienteModelosCartel, ModeloCartelConSvg } from '../../lib/modelosCartelApi'
  import { lugaresDe, partesDeMuestra, textoLugares, type ClienteModelosFijos, type ModeloFijo } from '../../lib/modelosFijosApi'
  import MarcoModal from '../marco/MarcoModal.svelte'
  import VistaModeloCartel from '../carteles/VistaModeloCartel.svelte'
  import VistaMolde from '../carteles/VistaMolde.svelte'

  interface Props {
    cual: { subido: ModeloCartelConSvg } | { fijo: ModeloFijo }
    nombre: string
    /** Con qué oferta se ve uno subido. */
    partes: Partes
    modelosApi: Pick<ClienteModelosCartel, 'probar'>
    fijosApi: Pick<ClienteModelosFijos, 'probar'>
    onVolver: () => void
  }
  let { cual, nombre, partes, modelosApi, fijosApi, onVolver }: Props = $props()

  const medio = $derived('fijo' in cual ? lugaresDe(cual.fijo.clave)[0] : 'mostrador')
  const conPrueba = $derived('subido' in cual || esEpson(medio))
  let vista = $state<HTMLElement>()
  let ocupado = $state(false)
  let aviso = $state<{ ok: boolean; texto: string } | null>(null)

  onMount(() => void instalarLetrasPagina().catch(() => undefined))

  async function imprimir(): Promise<void> {
    if (ocupado) return
    ocupado = true
    aviso = null
    try {
      let r
      if ('subido' in cual) {
        const m = cual.subido
        r = await modelosApi.probar(m.id, await modeloAPng(m.svg, m.alto_px, rellenoDeCartel(partes)))
      } else {
        const svg = vista?.querySelector('svg')
        if (!svg) throw new Error('No se dibujó el cartel.')
        const png = await svgAPng(svg, tamanoDestino({ tipo: 'epson', ...medidasDeSvg(svg) }))
        r = await fijosApi.probar(new Uint8Array(await png.arrayBuffer()))
      }
      aviso = r.impresa ? { ok: true, texto: 'Salió el cartel de prueba.' } : { ok: false, texto: r.mensaje ?? 'La impresora no responde. La prueba no se imprimió.' }
    } catch (e) {
      aviso = { ok: false, texto: e instanceof ErrorApi ? e.message : 'No se pudo armar el cartel de prueba.' }
    } finally {
      ocupado = false
    }
  }
</script>

<MarcoModal
  titulo={conPrueba ? `Probar «${nombre}»` : nombre}
  idTitulo="titulo-probar-cartel"
  onCerrar={onVolver}
  ariaCerrar="Cerrar"
  testidCerrar="probar-cartel-cerrar"
  tamano="h-[37.5em] max-w-[52em]"
  testid="modal-probar-cartel"
  claseCuerpo="flex min-h-0 flex-col gap-[0.75em] px-[1.5em] py-[1.25em]"
>
  {#if aviso}
    <p class="m-0 shrink-0 rounded-[0.75em] px-[1em] py-[0.625em] font-semibold {aviso.ok ? 'bg-exito-fondo text-exito-texto' : 'border border-aviso-borde bg-aviso-fondo text-aviso-texto'}" role={aviso.ok ? 'status' : 'alert'} data-testid="probar-cartel-aviso">{aviso.ok ? '✓' : '!'} {aviso.texto}</p>
  {/if}
  <div class="flex min-h-0 flex-1 flex-col items-center gap-[0.5em] rounded-[0.75em] bg-superficie-2 p-[1em]">
    <div bind:this={vista} class="flex min-h-0 w-full flex-1 items-center justify-center [&>img]:h-full [&>img]:w-auto [&>img]:max-w-full [&>img]:object-contain [&>svg]:h-full [&>svg]:w-auto [&>svg]:max-w-full">
      {#if 'subido' in cual}
        <VistaModeloCartel svg={cual.subido.svg} alto={cual.subido.alto_px} relleno={rellenoDeCartel(partes)} alt={`Modelo ${nombre}`} testid="probar-cartel-vista" />
      {:else}
        <VistaMolde partes={partesDeMuestra(cual.fijo.clave)} {medio} modelo={cual.fijo.clave} />
      {/if}
    </div>
    <span class="text-[0.875em] text-tinta-2">{'fijo' in cual ? `Para ${textoLugares(cual.fijo.clave)}, con una oferta de muestra` : 'Así sale en la impresora'}</span>
  </div>
  {#snippet pie()}
    {#if !conPrueba}<span class="mr-auto text-[0.9375em] text-tinta-2">Es para hojas A4: sale en PDF desde «Carteles».</span>{/if}
    <button type="button" class="boton-secundario" data-testid="probar-cartel-volver" onclick={onVolver}>Volver a los modelos</button>
    {#if conPrueba}<button type="button" class="boton-primario" data-primario disabled={ocupado} data-testid="probar-cartel-imprimir" onclick={() => void imprimir()}>Imprimir uno de prueba</button>{/if}
  {/snippet}
</MarcoModal>
