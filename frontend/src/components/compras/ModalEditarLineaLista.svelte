<script lang="ts">
  // «Editar línea» de la revisión de una lista de corredor (RF-17, CU-03).
  // Lo leído va entre «», el producto se cambia con «Cambiar» y los campos son producto, pack y costo del pack (sin
  // cantidad: una lista es una cotización). «Listo» valida con `listoLinea` (mismos textos que el backend). Lo leído
  // es texto (RN-24). Plan T-PC6-01, tanda 4. El de la boleta (`ModalEditarLineaBoleta`) no se toca.
  import type { CamposLineaLista, ProductoLinea } from '../../lib/lista'
  import { costoUnitarioDePack, formatearPantalla } from '../../lib/dinero'
  import { centavosDeCampo } from '../../lib/formProducto'
  import Boton from '../base/Boton.svelte'
  import Campo from '../base/Campo.svelte'
  import FilaBotones from '../base/FilaBotones.svelte'
  import Icono from '../base/Icono.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    /** Descripción leída y sus textos (pack, precio) ya con «». */
    descripcion: string
    textosLeidos: string[]
    producto: ProductoLinea | null
    camposIniciales: CamposLineaLista
    /** «Costo actual $1.180» (del backend, del producto cruzado); null si no hay. */
    costoActual: string | null
    /** Hay otro modal arriba (Elegir producto): este no atiende Esc. */
    cubierto: boolean
    alCambiarProducto: () => void
    /** Devuelve el error de validación o null si se aplicó. */
    alListo: (c: CamposLineaLista) => string | null
    alCerrar: () => void
  }
  let { descripcion, textosLeidos, producto, camposIniciales, costoActual, cubierto, alCambiarProducto, alListo, alCerrar }: Props = $props()

  // svelte-ignore state_referenced_locally
  let campos = $state<CamposLineaLista>({ ...camposIniciales })
  let error = $state<string | null>(null)

  const MODOS = [
    { id: 'UNIDAD', nombre: 'Por unidad' },
    { id: 'PACK', nombre: 'Por pack' },
  ] as const

  const pesable = $derived(producto?.tipo === 'PESABLE')
  const porPack = $derived(producto?.tipo === 'NORMAL' && campos.modo === 'PACK')
  const unitarioPack = $derived.by(() => {
    const costo = centavosDeCampo(campos.costo)
    const unidades = /^[0-9]{1,4}$/.test(campos.unidadesPorPack.trim()) ? Number(campos.unidadesPorPack.trim()) : 0
    return costo === null || unidades < 2 ? null : costoUnitarioDePack(costo, unidades)
  })
  const pieTexto = $derived(
    [unitarioPack !== null && porPack ? `Cada unidad: ${formatearPantalla(unitarioPack)}` : null, costoActual].filter((t): t is string => t !== null).join(' · ')
  )

  // Un producto que no es por unidad (pesable) no va por pack: el modo vuelve a «Por unidad».
  $effect(() => {
    if (producto !== null && producto.tipo !== 'NORMAL' && campos.modo === 'PACK') campos.modo = 'UNIDAD'
  })

  function listo(ev?: Event): void {
    ev?.preventDefault()
    error = alListo({ ...campos, modo: producto?.tipo === 'NORMAL' ? campos.modo : 'UNIDAD' })
  }
</script>

<Ventana titulo="Editar línea" onCerrar={alCerrar} escCierra={!cubierto} tamano="max-w-150" ariaCerrar="Volver a la lista" testid="modal-editar-linea-lista" alinearPie="libre">
  <form class="contents" onsubmit={listo} id="form-editar-linea-lista">
    <div class="flex shrink-0 flex-wrap items-center gap-2 rounded-control border border-linea bg-fondo px-2.5 py-2 text-control">
      <span class="text-tinta-suave">En la lista</span>
      <b class="min-w-0 flex-1 truncate text-panel" data-testid="editar-leido">{descripcion}</b>
      {#if textosLeidos.length > 0}
        <span class="whitespace-nowrap text-tinta-suave" data-testid="editar-textos">{textosLeidos.join(' · ')}</span>
      {/if}
    </div>

    <div class="flex shrink-0 flex-col gap-0.75">
      <span class="text-minimo font-semibold text-tinta-suave">Producto</span>
      <div class="flex items-center gap-2">
        <span class="flex h-8.5 min-w-0 flex-1 items-center truncate rounded-control border border-linea bg-fondo px-2.5 font-medium" data-testid="editar-producto">{producto?.nombre ?? 'Sin producto'}</span>
        <Boton tamano="encabezado" data-testid="editar-cambiar-producto" onclick={alCambiarProducto}>{producto === null ? 'Elegir' : 'Cambiar'}</Boton>
      </div>
    </div>

    {#if producto?.tipo === 'NORMAL'}
      <FilaBotones opciones={MODOS} elegido={campos.modo} onElegir={(m) => (campos.modo = m)} etiqueta="Cómo viene" testid="modo-linea-lista" semantica="pestanas" />
    {/if}

    <div class="grid shrink-0 gap-3 {porPack ? 'grid-cols-2' : 'grid-cols-1'}">
      {#if porPack}
        <Campo id="editar-unidades" rotulo="Unidades por pack" bind:value={campos.unidadesPorPack} derecha inputmode="numeric" data-testid="editar-unidades" />
      {/if}
      <Campo id="editar-costo" rotulo={porPack ? 'Costo del pack ($)' : pesable ? 'Costo por kg ($)' : 'Costo unitario ($)'} bind:value={campos.costo} derecha inputmode="decimal" data-testid="editar-costo" data-foco-inicial />
    </div>
    {#if pieTexto !== ''}
      <p class="m-0 shrink-0 text-control text-tinta-suave" data-testid="editar-cada-unidad">{pieTexto}</p>
    {/if}
    {#if error !== null}
      <p class="m-0 flex shrink-0 items-center gap-1.5 text-control font-bold text-error" role="alert" data-testid="editar-error"><Icono nombre="atencion" tamano={14} />{error}</p>
    {/if}
  </form>

  {#snippet pie()}
    <Boton data-testid="editar-cancelar" onclick={alCerrar}>Volver</Boton>
    <span class="flex-1"></span>
    <Boton variante="principal" type="submit" form="form-editar-linea-lista" data-testid="editar-listo">Listo</Boton>
  {/snippet}
</Ventana>
