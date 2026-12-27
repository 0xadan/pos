<script lang="ts">
  // «Etiquetas de góndola» de «Mis modelos» (lámina P-Modelos; RF-15, T-PC6-21): tarjetas con la miniatura, «Probar»,
  // «Usar siempre» y «Eliminar» (no en la clásica). Los del sistema eliminados quedan abajo, con «Volver a poner»
  // (ADR 0082). «Subir un modelo» es de la pestaña. Solo el Dueño. Con una ventana abierta el lector se ignora (RN-15).
  import { onMount } from 'svelte'
  import { ErrorApi } from '../../lib/api'
  import { descripcionModelo, muestraDe } from '../../lib/etiquetaModeloMuestra'
  import { soloPesables, type ClienteModelosEtiqueta, type ModeloConSvg, type ModeloEtiqueta } from '../../lib/modelosEtiquetaApi'
  import { crearClienteProductos } from '../../lib/productosApi'
  import { api } from '../../stores/sesion.svelte'
  import Aviso from '../base/Aviso.svelte'
  import ModalConfirmarSimple from '../ModalConfirmarSimple.svelte'
  import ModelosEliminados from './ModelosEliminados.svelte'
  import TarjetaModeloGrande from './TarjetaModeloGrande.svelte'
  import ProbarModeloEtiqueta from '../productos/ProbarModeloEtiqueta.svelte'
  import VistaEtiquetaModelo from '../productos/VistaEtiquetaModelo.svelte'
  import Cargando from '../base/Cargando.svelte'

  interface Props {
    modelosApi: ClienteModelosEtiqueta
    /** Cuántos subió el Dueño (hasta 20) y cuántos del sistema están eliminados. */
    propios?: number
    nEliminados?: number
  }
  let { modelosApi, propios = $bindable(0), nEliminados = $bindable(0) }: Props = $props()

  const productosApi = crearClienteProductos(api)

  type Sub = { tipo: 'probar'; modelo: ModeloEtiqueta } | { tipo: 'eliminar'; modelo: ModeloEtiqueta }
  let modelos = $state<ModeloConSvg[]>([])
  let eliminados = $state<ModeloEtiqueta[]>([])
  let ocupado = $state(false)
  let cargando = $state(true)
  let error = $state(false)
  let sub = $state<Sub | null>(null)
  let aviso = $state<{ tono: 'ok' | 'aviso'; titulo: string; resto: string } | null>(null)

  $effect(() => {
    propios = modelos.filter((m) => !m.clasica && m.fabrica === undefined).length
    nEliminados = eliminados.length
  })

  async function cargar(): Promise<void> {
    cargando = true
    error = false
    try {
      const [lista, sacados] = await Promise.all([modelosApi.listar(), modelosApi.eliminados()])
      eliminados = sacados
      // El SVG de cada uno para la miniatura; si uno no se puede leer, se muestra sin dibujo.
      modelos = await Promise.all(
        lista.map((m) => (m.clasica ? Promise.resolve({ ...m, svg: null }) : modelosApi.ver(m.id).catch(() => ({ ...m, svg: null })))),
      )
    } catch {
      error = true
    } finally {
      cargando = false
    }
  }

  function cerrarSub(): void {
    sub = null
  }

  const subtitulo = (m: ModeloEtiqueta): string =>
    ['Etiqueta', m.clasica || m.fabrica !== undefined ? 'de fábrica' : 'tuyo', soloPesables(m) ? 'solo por kilo' : m.para_pesables && !m.clasica ? 'también por kilo' : ''].filter((x) => x !== '').join(' · ')

  function falla(e: unknown, si: string): void {
    aviso = { tono: 'aviso', titulo: e instanceof ErrorApi ? e.message : si, resto: '' }
  }

  async function eliminar(m: ModeloEtiqueta): Promise<void> {
    if (ocupado) return
    ocupado = true
    try {
      await modelosApi.baja(m.id)
      aviso = { tono: 'ok', titulo: `Se eliminó «${m.nombre}».`, resto: m.fabrica !== undefined ? 'Quedó abajo, en «Eliminados».' : '' }
      await cargar()
    } catch (e) {
      falla(e, 'No se pudo eliminar el modelo.')
    } finally {
      cerrarSub()
      ocupado = false
    }
  }

  async function restaurar(id: number): Promise<void> {
    if (ocupado) return
    ocupado = true
    try {
      const m = await modelosApi.restaurar(id)
      aviso = { tono: 'ok', titulo: `Volvió «${m.nombre}».`, resto: '' }
      await cargar()
    } catch (e) {
      falla(e, 'No se pudo volver a poner el modelo.')
    } finally {
      ocupado = false
    }
  }

  let fijando = $state(false)
  async function usarSiempre(m: ModeloEtiqueta): Promise<void> {
    if (fijando) return
    fijando = true
    try {
      await modelosApi.predeterminado(m.id)
      modelos = modelos.map((x) => ({ ...x, predeterminado: x.id === m.id }))
      aviso = { tono: 'ok', titulo: `Desde ahora se usa «${m.nombre}».`, resto: '' }
    } catch (e) {
      aviso = { tono: 'aviso', titulo: e instanceof ErrorApi ? e.message : 'No se pudo cambiar el modelo.', resto: '' }
    } finally {
      fijando = false
    }
  }

  /** Lo usa la pestaña al guardar un modelo nuevo. */
  export function avisar(titulo: string): void {
    aviso = { tono: 'ok', titulo, resto: '' }
  }

  export async function recargar(): Promise<void> {
    await cargar()
  }

  /** «Restaurar los de fábrica»: vuelve a poner los del sistema eliminados. */
  export async function restaurarTodos(): Promise<void> {
    for (const m of [...eliminados]) await restaurar(m.id)
  }

  onMount(() => {
    void cargar()
  })
</script>

<section aria-label="Modelos de etiqueta" class="flex shrink-0 flex-col gap-2.5" data-testid="modelos-etiqueta-grupo">
  <h3 class="m-0 flex h-6 items-center border-b border-linea text-detalle font-bold text-azul">Etiquetas de góndola</h3>
  {#if aviso}
    <Aviso tipo={aviso.tono === 'ok' ? 'listo' : 'atencion'} titulo={aviso.titulo} texto={aviso.resto} testid="aviso-modelos" onCerrar={() => (aviso = null)} />
  {/if}
  {#if cargando && modelos.length === 0}
    <Cargando texto="Cargando los modelos…" data-testid="modelos-cargando" />
  {:else if error}
    <div data-testid="modelos-error">
      <Aviso tipo="error" rol="alert" titulo="No se pudieron cargar los modelos." accion={{ texto: 'Reintentar', onclick: () => void cargar() }} />
    </div>
  {:else}
    <div class="grid grid-cols-4 gap-2.5 max-xl:grid-cols-3" data-testid="lista-modelos">
      {#each modelos as m (m.id)}
        <TarjetaModeloGrande
          nombre={m.nombre}
          subtitulo={subtitulo(m)}
          detalle={descripcionModelo(m)}
          siempre={m.predeterminado}
          verboProbar={m.clasica ? 'Ver' : 'Probar'}
          deshabilitado={fijando || ocupado}
          testid="modelo"
          onUsarSiempre={m.predeterminado ? undefined : () => void usarSiempre(m)}
          onProbar={() => (sub = { tipo: 'probar', modelo: m })}
          onEliminar={m.clasica ? undefined : () => (sub = { tipo: 'eliminar', modelo: m })}
        >
          <div class="w-30 max-w-full text-[0.48rem]">
            <VistaEtiquetaModelo svg={m.svg} alto={m.alto_px} datos={muestraDe(m)} alt={`Modelo ${m.nombre}`} testid="modelo-miniatura" />
          </div>
        </TarjetaModeloGrande>
      {/each}
    </div>
    <ModelosEliminados modelos={eliminados.map((m) => ({ clave: String(m.id), nombre: m.nombre }))} deshabilitado={ocupado} testid="modelos-etiqueta-eliminados" onRestaurar={(c) => void restaurar(Number(c))} />
  {/if}
</section>

{#if sub?.tipo === 'probar'}
  <ProbarModeloEtiqueta
    modelo={sub.modelo}
    {modelosApi}
    {productosApi}
    onVolver={cerrarSub}
    onPredeterminado={(m) => {
      aviso = { tono: 'ok', titulo: `Desde ahora se usa «${m.nombre}».`, resto: '' }
      void cargar()
    }}
  />
{:else if sub?.tipo === 'eliminar'}
  {@const objetivo = sub.modelo}
  <ModalConfirmarSimple
    titulo={`¿Eliminar «${objetivo.nombre}»?`}
    texto={objetivo.fabrica !== undefined ? 'Deja de aparecer entre los modelos. Lo podés volver a poner cuando quieras.' : 'Se elimina para siempre. Para usarlo de nuevo hay que volver a subir el archivo.'}
    detalle={objetivo.predeterminado ? 'Es el que se usa siempre: vuelve a usarse la etiqueta clásica.' : 'Las etiquetas que ya salieron no cambian.'}
    verbo="Eliminar modelo"
    peligro
    {ocupado}
    testid="modal-eliminar-modelo"
    alCerrar={cerrarSub}
    alConfirmar={() => void eliminar(objetivo)}
  />
{/if}
