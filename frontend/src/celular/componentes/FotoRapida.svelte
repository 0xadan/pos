<script lang="ts">
  // La foto recién sacada (láminas 04o): guardarla, sacar otra o quitarle el fondo. Desde la ficha abre quitándolo.
  import { onMount } from 'svelte'
  import { salvoOcupado } from '../lib/atras'
  import { textoFallo } from '../lib/avisos'
  import { falloDeFondo, type FotosCelular, type SinFondo } from '../lib/fotoRapida'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let {
    producto,
    foto = null,
    vista,
    fotos,
    sinRed = false,
    otra = undefined,
    cerrar,
  }: {
    producto: { id: number; nombre: string }
    /** null: es la que el producto ya tiene guardada. */
    foto?: Blob | null
    vista: string
    fotos: FotosCelular
    sinRed?: boolean
    /** Volver a encuadrar el mismo producto. */
    otra?: () => void
    /** `como` viene si algo quedó guardado. */
    cerrar: (como?: 'guardada' | 'anotada') => void
  } = $props()

  // svelte-ignore state_referenced_locally
  let paso = $state<'ver' | 'guardando' | 'quitando' | 'comparar' | 'fallo'>(foto === null ? 'quitando' : 'ver')
  // svelte-ignore state_referenced_locally
  let quedo = $state<'guardada' | 'anotada' | undefined>(foto === null ? 'guardada' : undefined)
  let error = $state<string | null>(null)
  let resultado = $state.raw<SinFondo | null>(null)
  let volviendo = $state(false)

  const ocupado = $derived(paso === 'guardando' || paso === 'quitando' || volviendo)
  // Mientras guarda no se cierra: si falla, tiene que verse.
  const salir = salvoOcupado(() => ocupado, () => cerrar(quedo))

  /** null si no se pudo. */
  async function guardar(): Promise<'guardada' | 'anotada' | null> {
    if (ocupado || foto === null) return null
    paso = 'guardando'
    error = null
    try {
      quedo = await fotos.guardar(producto, foto)
      return quedo
    } catch (e) {
      error = textoFallo(e)
      paso = 'ver'
      return null
    }
  }

  async function guardarYSeguir(): Promise<void> {
    const como = await guardar()
    if (como !== null) cerrar(como)
  }

  async function guardarYQuitar(): Promise<void> {
    const como = await guardar()
    if (como === 'guardada') await quitar()
    else if (como === 'anotada') {
      error = 'La foto quedó anotada y sube sola. El fondo quitalo después, desde la ficha.'
      paso = 'fallo'
    }
  }

  async function quitar(): Promise<void> {
    paso = 'quitando'
    try {
      resultado = await fotos.quitarFondo(producto.id)
      paso = 'comparar'
    } catch (e) {
      error = falloDeFondo(e)
      paso = 'fallo'
    }
  }

  async function volver(): Promise<void> {
    if (resultado === null || volviendo) return
    volviendo = true
    error = null
    try {
      await resultado.volver()
      cerrar('guardada')
    } catch (e) {
      error = textoFallo(e)
    } finally {
      volviendo = false
    }
  }

  onMount(() => {
    if (foto === null) void quitar()
  })
</script>

<Hoja titulo={producto.nombre} cerrar={salir}>
  {#if paso === 'comparar' && resultado}
    <div class="dos-fotos">
      <figure><figcaption>Antes</figcaption><img class="foto-grande" src={resultado.antes} alt="Con fondo" /></figure>
      <figure><figcaption>Después</figcaption><img class="foto-grande" src={resultado.despues} alt="Sin fondo" /></figure>
    </div>
  {:else}
    <img class="foto-grande" src={vista} alt="Foto de {producto.nombre}" />
    {#if paso === 'quitando'}
      <p class="nota" role="status">Quitando el fondo… Puede tardar hasta 45 segundos.</p>
      {#if foto === null}<p class="chica">La foto va a Google.</p>{/if}
    {:else if paso !== 'fallo'}
      {#if sinRed}
        <button type="button" class="btn borde ancho" disabled={ocupado} onclick={() => otra?.()}>Sacar otra</button>
        <p class="chica">El fondo se quita después, desde la ficha.</p>
      {:else}
        <div class="opciones">
          <button type="button" class="btn borde" disabled={ocupado} onclick={() => otra?.()}>Sacar otra</button>
          <button type="button" class="btn borde" disabled={ocupado} onclick={() => void guardarYQuitar()}>Quitar fondo</button>
        </div>
        <p class="chica">Quitar fondo manda la foto a Google.</p>
      {/if}
    {/if}
  {/if}
  {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
  {#snippet pie()}
    {#if paso === 'comparar'}
      <button type="button" class="btn texto" disabled={ocupado} onclick={() => void volver()}>Volver a la original</button>
      <button type="button" class="btn lleno principal" disabled={ocupado} onclick={salir}>Guardar</button>
    {:else if paso === 'fallo'}
      <button type="button" class="btn lleno principal" onclick={salir}>Seguir</button>
    {:else}
      <button type="button" class="btn lleno principal" disabled={ocupado} onclick={() => void guardarYSeguir()}>{paso === 'guardando' ? 'Guardando…' : 'Guardar'}</button>
    {/if}
  {/snippet}
</Hoja>
