<script lang="ts">
  // «Carteles de oferta» de «Mis modelos» (lámina P-Modelos; RF-16, ADR 0078 y 0082): los modelos del sistema y los que
  // subió el Dueño, con las mismas tarjetas que los de etiqueta. Los del sistema eliminados quedan abajo, con «Volver a
  // poner»; los que dejarían ofertas sin cartel no se pueden eliminar. «Subir un modelo» es de la pestaña. Los subidos se
  // muestran como imagen (ADR 0077, D12). Solo el Dueño. Una lectura del lector se ignora (RN-15).
  import { onMount } from 'svelte'
  import { ErrorApi, MENSAJE_GENERICO } from '../../lib/api'
  import type { Partes } from '../../lib/cartelesApi'
  import { idSubido, queTraeCartel, rellenoDeCartel } from '../../lib/cartelModelo'
  import { nombreModelo } from '../../lib/cartelesModelos'
  import { partirMensaje } from '../../lib/etiquetaModeloMuestra'
  import { lugaresDe, partesDeMuestra, textoLugares, type ClienteModelosFijos, type EstadoModelosFijos, type ModeloFijo } from '../../lib/modelosFijosApi'
  import type { ClienteModelosCartel, ModeloCartelConSvg } from '../../lib/modelosCartelApi'
  import Aviso from '../base/Aviso.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import VistaModeloCartel from '../carteles/VistaModeloCartel.svelte'
  import VistaMolde from '../carteles/VistaMolde.svelte'
  import ModelosEliminados from './ModelosEliminados.svelte'
  import ProbarModeloCartel from './ProbarModeloCartel.svelte'
  import TarjetaModeloGrande from './TarjetaModeloGrande.svelte'
  import Cargando from '../base/Cargando.svelte'

  interface Props {
    modelosApi: ClienteModelosCartel
    fijosApi: ClienteModelosFijos
    /** Una oferta para ver los modelos subidos con sus datos; sin ninguna se usa una de muestra. */
    partes: Partes | null
    propios?: number
    nEliminados?: number
  }
  let { modelosApi, fijosApi, partes: partesOferta, propios = $bindable(0), nEliminados = $bindable(0) }: Props = $props()

  const partes = $derived(partesOferta ?? partesDeMuestra('precio_gigante'))
  const relleno = $derived(rellenoDeCartel(partes))

  type AvisoCartel = { tono: 'ok' | 'error'; titulo: string; resto: string }
  let modelos = $state<ModeloCartelConSvg[]>([])
  let cargando = $state(true)
  let errorCarga = $state(false)
  let aviso = $state<AvisoCartel | null>(null)
  /** Lo que se elimina o se prueba: uno subido o uno del sistema (por su clave). */
  type Cual = { subido: ModeloCartelConSvg } | { fijo: ModeloFijo }
  let eliminar = $state<Cual | null>(null)
  let probando = $state<Cual | null>(null)
  let fijos = $state<EstadoModelosFijos>({ modelos: [], predeterminado: null })
  const activos = $derived(fijos.modelos.filter((m) => m.activo))
  const nombreDe = (c: Cual): string => ('subido' in c ? c.subido.nombre : nombreModelo(c.fijo.clave, 'PRECIO'))
  let ocupado = $state(false)

  $effect(() => {
    propios = modelos.length
    nEliminados = fijos.modelos.filter((m) => !m.activo).length
  })

  function avisoDe(tono: 'ok' | 'error', m: string): AvisoCartel {
    const p = partirMensaje(m)
    return { tono, titulo: p.titulo, resto: p.resto }
  }

  function textoError(e: unknown): string {
    return e instanceof ErrorApi ? e.message : MENSAJE_GENERICO
  }

  async function cargar(): Promise<void> {
    cargando = true
    errorCarga = false
    try {
      const [lista, f] = await Promise.all([modelosApi.listar(), fijosApi.listar()])
      fijos = f
      const con = await Promise.all(lista.map((m) => modelosApi.ver(m.id).catch(() => null)))
      modelos = con.filter((m): m is ModeloCartelConSvg => m !== null)
    } catch {
      errorCarga = true
    } finally {
      cargando = false
    }
  }

  export function avisar(titulo: string): void {
    aviso = { tono: 'ok', titulo, resto: '' }
  }

  export async function recargar(): Promise<void> {
    await cargar()
  }

  export async function restaurarTodos(): Promise<void> {
    for (const m of fijos.modelos.filter((x) => !x.activo)) await cambiarFijos(fijosApi.restaurar(m.clave), `Volvió «${nombreModelo(m.clave, 'PRECIO')}».`)
  }

  async function confirmarBaja(): Promise<void> {
    const c = eliminar
    if (c === null || ocupado) return
    ocupado = true
    try {
      if ('subido' in c) await modelosApi.baja(c.subido.id)
      else await fijosApi.baja(c.fijo.clave)
      aviso = { tono: 'ok', titulo: `Se eliminó «${nombreDe(c)}».`, resto: 'fijo' in c ? 'Quedó abajo, en «Eliminados».' : '' }
      await cargar()
    } catch (e) {
      aviso = avisoDe('error', textoError(e))
    } finally {
      eliminar = null
      ocupado = false
    }
  }

  async function cambiarFijos(pedido: Promise<EstadoModelosFijos>, listo: string): Promise<void> {
    ocupado = true
    try {
      fijos = await pedido
      aviso = { tono: 'ok', titulo: listo, resto: '' }
    } catch (e) {
      aviso = avisoDe('error', textoError(e))
    } finally {
      ocupado = false
    }
  }

  function usarSiempre(clave: string, nombre: string): void {
    if (ocupado) return
    if (fijos.predeterminado === clave) void cambiarFijos(fijosApi.predeterminado(null), 'Desde ahora se usa el último modelo que hayas usado.')
    else void cambiarFijos(fijosApi.predeterminado(clave), `Desde ahora se usa «${nombre}» donde se pueda.`)
  }

  onMount(() => {
    void cargar()
  })
</script>

<section aria-label="Modelos de cartel" class="flex shrink-0 flex-col gap-2.5" data-testid="modelos-cartel-grupo">
  <h3 class="m-0 flex h-6 items-center border-b border-linea text-detalle font-bold text-azul">Carteles de oferta</h3>
  {#if aviso}
    <Aviso tipo={aviso.tono === 'ok' ? 'listo' : 'atencion'} rol={aviso.tono === 'ok' ? 'status' : 'alert'} titulo={aviso.titulo} texto={aviso.resto} testid="aviso-modelos-cartel" onCerrar={() => (aviso = null)} />
  {/if}
  {#if cargando && modelos.length === 0 && fijos.modelos.length === 0}
    <Cargando texto="Cargando los modelos…" data-testid="modelos-cartel-cargando" />
  {:else if errorCarga}
    <div data-testid="modelos-cartel-error">
      <Aviso tipo="error" rol="alert" titulo="No se pudieron cargar los modelos." accion={{ texto: 'Reintentar', onclick: () => void cargar() }} />
    </div>
  {:else}
    <div class="grid grid-cols-4 gap-2.5 max-xl:grid-cols-3" data-testid="lista-modelos-cartel">
      {#each activos as f (f.clave)}
        {@const nombre = nombreModelo(f.clave, 'PRECIO')}
        {@const siempre = fijos.predeterminado === f.clave}
        <TarjetaModeloGrande
          {nombre}
          subtitulo="Cartel · de fábrica"
          detalle={`Para ${textoLugares(f.clave)}${f.se_puede_eliminar ? '' : '. No se puede eliminar: hay ofertas que lo necesitan.'}`}
          {siempre}
          verboProbar={lugaresDe(f.clave)[0] === 'vidriera' ? 'Ver' : 'Probar'}
          verboSiempre={siempre ? 'No usar siempre' : 'Usar siempre'}
          deshabilitado={ocupado}
          testid="modelo-cartel"
          onUsarSiempre={() => usarSiempre(f.clave, nombre)}
          onProbar={() => (probando = { fijo: f })}
          onEliminar={f.se_puede_eliminar ? () => (eliminar = { fijo: f }) : undefined}
        >
          <span class="flex h-full w-full items-center justify-center [&>svg]:h-full [&>svg]:w-auto [&>svg]:max-w-full [&>svg]:border [&>svg]:border-black" aria-hidden="true">
            <VistaMolde partes={partesDeMuestra(f.clave)} medio={lugaresDe(f.clave)[0]} modelo={f.clave} />
          </span>
        </TarjetaModeloGrande>
      {/each}
      {#each modelos as m (m.id)}
        {@const siempre = fijos.predeterminado === idSubido(m.id)}
        <TarjetaModeloGrande
          nombre={m.nombre}
          subtitulo="Cartel · tuyo"
          detalle={queTraeCartel(m.marcas, m.tiene_codigo_barras).join(' · ')}
          {siempre}
          verboSiempre={siempre ? 'No usar siempre' : 'Usar siempre'}
          deshabilitado={ocupado}
          testid="modelo-cartel"
          onUsarSiempre={() => usarSiempre(idSubido(m.id), m.nombre)}
          onProbar={() => (probando = { subido: m })}
          onEliminar={() => (eliminar = { subido: m })}
        >
          <span class="flex h-full w-full items-center justify-center [&>img]:h-full [&>img]:w-auto [&>img]:max-w-full [&>img]:border [&>img]:border-black [&>img]:object-contain">
            <VistaModeloCartel svg={m.svg} alto={m.alto_px} {relleno} alt={`Modelo ${m.nombre}`} testid="modelo-cartel-miniatura" />
          </span>
        </TarjetaModeloGrande>
      {/each}
    </div>
    <ModelosEliminados
      modelos={fijos.modelos.filter((m) => !m.activo).map((m) => ({ clave: m.clave, nombre: nombreModelo(m.clave, 'PRECIO') }))}
      deshabilitado={ocupado}
      testid="modelos-cartel-eliminados"
      onRestaurar={(c) => void cambiarFijos(fijosApi.restaurar(c), `Volvió «${nombreModelo(c, 'PRECIO')}».`)}
    />
  {/if}
</section>

{#if eliminar}
  {@const esFijo = 'fijo' in eliminar}
  {@const clave = 'fijo' in eliminar ? eliminar.fijo.clave : idSubido(eliminar.subido.id)}
  <ModalConfirmarSimple
    titulo={`¿Eliminar «${nombreDe(eliminar)}»?`}
    texto={esFijo ? 'Deja de aparecer entre los modelos. Lo podés volver a poner cuando quieras.' : 'Se elimina para siempre. Para usarlo de nuevo hay que volver a subir el archivo.'}
    detalle={fijos.predeterminado === clave ? 'Es el que se usa siempre: vuelve a usarse el último modelo que hayas usado.' : 'Los carteles que ya salieron no cambian.'}
    verbo="Eliminar modelo"
    peligro
    {ocupado}
    testid="modelo-cartel-eliminar-modal"
    alCerrar={() => (eliminar = null)}
    alConfirmar={() => void confirmarBaja()}
  />
{/if}

{#if probando}
  <ProbarModeloCartel cual={probando} nombre={nombreDe(probando)} {partes} {modelosApi} {fijosApi} onVolver={() => (probando = null)} />
{/if}

