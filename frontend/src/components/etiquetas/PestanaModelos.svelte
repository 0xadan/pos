<script lang="ts">
  // Pestaña «Mis modelos» (lámina P-Modelos; RF-15, RF-16; solo el Dueño): los modelos de etiqueta y de cartel, con
  // «Restaurar los de fábrica» y «Subir un modelo». Los modelos de cartel se ven con los datos de una oferta vigente (o,
  // si no hay, de una de muestra).
  import { onMount } from 'svelte'
  import type { ClienteCarteles, Partes } from '../../lib/cartelesApi'
  import { partesDeMuestra as muestraDeCartel, type ClienteModelosFijos } from '../../lib/modelosFijosApi'
  import type { ClienteModelosCartel } from '../../lib/modelosCartelApi'
  import type { ClienteModelosEtiqueta } from '../../lib/modelosEtiquetaApi'
  import { crearClienteProductos } from '../../lib/productosApi'
  import { api } from '../../stores/sesion.svelte'
  import Boton from '../base/Boton.svelte'
  import Panel from '../base/Panel.svelte'
  import SubirModeloEtiqueta from '../productos/SubirModeloEtiqueta.svelte'
  import ModelosCartelGrupo from './ModelosCartelGrupo.svelte'
  import ModelosEtiquetaGrupo from './ModelosEtiquetaGrupo.svelte'
  import SubirModeloCartel from './SubirModeloCartel.svelte'

  interface Props {
    modelosEtiquetaApi: ClienteModelosEtiqueta
    modelosCartelApi: ClienteModelosCartel
    modelosFijosApi: ClienteModelosFijos
    cartelesApi: ClienteCarteles
    /** Una oferta con la que ver los carteles (para pruebas); sin ella se busca una vigente. */
    partesDeMuestra?: Partes | null
  }
  let { modelosEtiquetaApi, modelosCartelApi, modelosFijosApi, cartelesApi, partesDeMuestra }: Props = $props()

  const TOPE = 20
  const productosApi = crearClienteProductos(api)

  // svelte-ignore state_referenced_locally
  let partes = $state<Partes | null>(partesDeMuestra ?? null)
  let etiquetas: ReturnType<typeof ModelosEtiquetaGrupo> | undefined = $state()
  let carteles: ReturnType<typeof ModelosCartelGrupo> | undefined = $state()
  let propiasEtiquetas = $state(0)
  let propiosCarteles = $state(0)
  let eliminadasEtiquetas = $state(0)
  let eliminadosCarteles = $state(0)
  let subiendo = $state<'etiqueta' | 'cartel' | null>(null)
  /** El archivo elegido se conserva al cambiar entre «Etiqueta» y «Cartel». */
  let archivo = $state<File | null>(null)
  let restaurando = $state(false)

  function subir(): void {
    archivo = null
    subiendo = propiasEtiquetas >= TOPE && propiosCarteles < TOPE ? 'cartel' : 'etiqueta'
  }

  async function restaurar(): Promise<void> {
    if (restaurando) return
    restaurando = true
    try {
      await etiquetas?.restaurarTodos()
      await carteles?.restaurarTodos()
    } finally {
      restaurando = false
    }
  }

  onMount(() => {
    if (partesDeMuestra !== undefined) return
    void cartelesApi.vigentes().then(
      (l) => (partes = l.carteles[0] ?? null),
      () => undefined,
    )
  })
</script>

<div class="flex min-h-0 flex-1 flex-col text-texto" data-testid="pestana-modelos">
  <Panel titulo="Mis modelos" class="min-h-0 flex-1" claseCuerpo="flex min-h-0 flex-1 flex-col gap-2.5 overflow-y-auto p-3">
    {#snippet acciones()}
      <Boton tamano="encabezado" data-testid="modelos-restaurar" disabled={restaurando || eliminadasEtiquetas + eliminadosCarteles === 0} onclick={() => void restaurar()}>Restaurar los de fábrica</Boton>
      <Boton tamano="encabezado" variante="principal" icono="mas" data-testid="modelos-subir" onclick={subir}>Subir un modelo</Boton>
    {/snippet}
    <ModelosEtiquetaGrupo bind:this={etiquetas} modelosApi={modelosEtiquetaApi} bind:propios={propiasEtiquetas} bind:nEliminados={eliminadasEtiquetas} />
    <ModelosCartelGrupo bind:this={carteles} modelosApi={modelosCartelApi} fijosApi={modelosFijosApi} {partes} bind:propios={propiosCarteles} bind:nEliminados={eliminadosCarteles} />
    <p class="m-0 text-detalle text-tinta-suave" data-testid="modelos-tope">
      Hasta {TOPE} modelos tuyos de cada tipo (tenés {propiasEtiquetas} de etiqueta y {propiosCarteles} de cartel). La etiqueta clásica no se elimina; los de fábrica que elimines vuelven con «Restaurar los de fábrica».
    </p>
  </Panel>
</div>

{#if subiendo === 'etiqueta'}
  <SubirModeloEtiqueta
    modelosApi={modelosEtiquetaApi}
    {productosApi}
    tope={propiasEtiquetas >= TOPE}
    archivoInicial={archivo}
    onArchivo={(f) => (archivo = f)}
    onTipo={(t) => (subiendo = t)}
    onVolver={() => (subiendo = null)}
    onGuardado={(m) => {
      subiendo = null
      etiquetas?.avisar(`Se guardó «${m.nombre}».`)
      void etiquetas?.recargar()
    }}
  />
{:else if subiendo === 'cartel'}
  <SubirModeloCartel
    modelosApi={modelosCartelApi}
    partes={partes ?? muestraDeCartel('precio_gigante')}
    archivoInicial={archivo}
    onArchivo={(f) => (archivo = f)}
    onTipo={(t) => (subiendo = t)}
    onVolver={() => (subiendo = null)}
    onGuardado={(nombre) => {
      subiendo = null
      carteles?.avisar(`Se guardó «${nombre}».`)
      void carteles?.recargar()
    }}
  />
{/if}
