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
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'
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

<Ventana titulo={conPrueba ? `Probar «${nombre}»` : nombre} tamano="h-150 max-w-160" testid="modal-probar-cartel" testidCerrar="probar-cartel-cerrar" claseCuerpo="flex min-h-0 flex-col gap-3 px-4 py-3.5" onCerrar={onVolver}>
  {#if aviso}
    <Aviso tipo={aviso.ok ? 'listo' : 'atencion'} rol={aviso.ok ? 'status' : 'alert'} testid="probar-cartel-aviso" titulo={aviso.texto} />
  {/if}
  <div class="flex min-h-0 flex-1 flex-col items-center gap-2 rounded-control border border-linea bg-fondo p-4">
    <div bind:this={vista} class="flex min-h-0 w-full flex-1 items-center justify-center [&>img]:h-full [&>img]:w-auto [&>img]:max-w-full [&>img]:object-contain [&>svg]:h-full [&>svg]:w-auto [&>svg]:max-w-full [&>svg]:border [&>svg]:border-black">
      {#if 'subido' in cual}
        <VistaModeloCartel svg={cual.subido.svg} alto={cual.subido.alto_px} relleno={rellenoDeCartel(partes)} alt={`Modelo ${nombre}`} testid="probar-cartel-vista" />
      {:else}
        <VistaMolde partes={partesDeMuestra(cual.fijo.clave)} {medio} modelo={cual.fijo.clave} />
      {/if}
    </div>
    <span class="text-detalle text-tinta-suave">{'fijo' in cual ? `Para ${textoLugares(cual.fijo.clave)}, con una oferta de muestra` : 'Así sale en la impresora'}</span>
  </div>
  {#snippet pie()}
    {#if !conPrueba}<span class="mr-auto text-control text-tinta-suave">Es para hojas A4: sale en PDF desde «Carteles».</span>{/if}
    <Boton data-testid="probar-cartel-volver" onclick={onVolver}>Volver</Boton>
    {#if conPrueba}<Boton variante="principal" icono="impresora" data-primario disabled={ocupado} data-testid="probar-cartel-imprimir" onclick={() => void imprimir()}>Imprimir uno de prueba</Boton>{/if}
  {/snippet}
</Ventana>
