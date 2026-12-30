<script lang="ts">
  // Vista simple (lámina 04f §2): el precio, el costo (sin ganancia) y lo que se puede hacer. Una cosa por pantalla.
  import { untrack } from 'svelte'
  import { ErrorApi, type Api } from '../../lib/api'
  import type { NivelFaltante } from '../../lib/faltantesApi'
  import Confirmar from '../componentes/Confirmar.svelte'
  import Esqueleto from '../componentes/Esqueleto.svelte'
  import Fallo from '../componentes/Fallo.svelte'
  import Icono from '../componentes/Icono.svelte'
  import Listo from '../componentes/Listo.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import type { Rol } from '../lib/apiCelular'
  import { anotarProducto, seCorto, type ColaDeProductos, type TipoDeProducto } from '../lib/anotarProducto'
  import { textoFallo } from '../lib/avisos'
  import { NO_ESTA } from '../lib/catalogoConCopia'
  import { falloSimple, type FalloSimple } from '../lib/falloSimple'
  import { plata, type Catalogo, type Ficha } from '../lib/fichaCelular'
  import { precioDeCopia } from '../lib/textoCopia'
  import { atrasDe } from '../lib/pasos.svelte'
  import type { ProductosCelular } from '../lib/productosCelular'
  import CambiarPrecioSimple from './CambiarPrecioSimple.svelte'
  import CompararCostos from './CompararCostos.svelte'
  import ImprimirEtiquetas from './ImprimirEtiquetas.svelte'

  let {
    api,
    id,
    rol,
    catalogo,
    productos,
    franja,
    anotaciones,
  }: {
    anotaciones: ColaDeProductos
    api: Pick<Api, 'pedir'>
    id: number
    rol: Rol
    catalogo: Catalogo
    productos: ProductosCelular
    franja: 'conectado' | 'sin_red'
  } = $props()

  // svelte-ignore state_referenced_locally
  const producto = id

  let ficha = $state.raw<Ficha | null>(null)
  let error = $state<string | null>(null)
  let paso = $state<'ficha' | 'precio' | 'faltante' | 'etiqueta' | 'costos' | 'listo'>('ficha')
  /** El que se tocó en la ficha. */
  let nivel = $state<NivelFaltante>('ACABADO')
  const tituloNivel = $derived(nivel === 'POCO' ? 'Queda poco' : 'Se acabó')
  let hecho = $state('')
  /** Quedó en el celular: sube solo (RN-29). */
  let enCola = $state<TipoDeProducto | null>(null)
  let ocupado = $state(false)
  let fallo = $state<FalloSimple | null>(null)

  // Lo que mueve otros productos lo cambia solo el Dueño.
  const delGrupo = $derived(ficha !== null && ficha.grupo !== null && rol !== 'DUENO')
  const puedeCambiar = $derived(ficha !== null && !ficha.sinPrecioFijo && ficha.precio !== null && !delGrupo)

  atrasDe(
    () => paso !== 'ficha',
    () => {
      paso = 'ficha'
      fallo = null
    },
  )

  async function cargar(): Promise<void> {
    error = null
    try {
      ficha = await catalogo.ficha(producto)
    } catch (e) {
      // La que se estaba viendo es de la PC y no se puede decir de cuándo es.
      if (e instanceof ErrorApi && e.codigo === NO_ESTA) ficha = null
      error = textoFallo(e)
    }
  }
  // También al cortarse o volver la conexión, y al volver de otro paso.
  $effect(() => {
    void franja
    if (paso === 'ficha') untrack(() => void cargar())
  })

  async function anotarSinRed(tipo: TipoDeProducto): Promise<void> {
    fallo = null
    ocupado = true
    try {
      const esta = tipo === 'FALTANTE' ? anotaciones.nivelAnotado(producto) === nivel : anotaciones.tiene(tipo, producto)
      if (!esta) await anotarProducto(anotaciones, tipo, ficha!, tipo === 'FALTANTE' ? nivel : undefined)
      hecho = tipo === 'FALTANTE' ? 'Anotado en el celular' : 'Etiqueta pedida'
      enCola = tipo
      paso = 'listo'
    } catch (e) {
      fallo = falloSimple(e)
    } finally {
      ocupado = false
    }
  }

  async function faltante(anotar: boolean): Promise<void> {
    if (ocupado) return
    if (ficha?.deCopia) return await anotarSinRed('FALTANTE')
    ocupado = true
    fallo = null
    enCola = null
    try {
      if (anotar) await catalogo.anotarFaltante(producto, nivel)
      else await catalogo.quitarFaltante(producto)
      await cargar()
      hecho = anotar ? (nivel === 'POCO' ? 'Anotado: queda poco' : 'Anotado en faltantes') : 'Quitado de faltantes'
      paso = 'listo'
    } catch (e) {
      if (seCorto(e) && anotar) return await anotarSinRed('FALTANTE')
      fallo = falloSimple(e)
    } finally {
      ocupado = false
    }
  }
</script>

{#snippet niveles()}
  {#each [['POCO', 'alerta', 'Queda poco'], ['ACABADO', 'falta', 'Se acabó']] as const as [n, icono, texto] (n)}
    <button
      type="button"
      class="btn borde"
      onclick={() => {
        nivel = n
        paso = 'faltante'
      }}><Icono nombre={icono} />{texto}</button
    >
  {/each}
{/snippet}

{#if ficha && paso === 'precio'}
  <CambiarPrecioSimple {ficha} {productos} {franja} cambio={() => void cargar()} imprimir={() => (paso = 'etiqueta')} />
{:else if ficha?.deCopia && paso === 'etiqueta'}
  {#if fallo}
    <Fallo titulo="Etiqueta" {franja} {fallo} probar={() => void anotarSinRed('ETIQUETA')} />
  {:else}
    <Confirmar titulo="Etiqueta" {franja} pregunta="¿Pedir la etiqueta?" sobre={ficha.nombre} boton={{ texto: 'Sí, pedir', icono: 'tilde' }} {ocupado} confirmar={() => void anotarSinRed('ETIQUETA')}>
      <p class="nota">Queda en la lista para imprimir.</p>
    </Confirmar>
  {/if}
{:else if ficha && paso === 'etiqueta'}
  <ImprimirEtiquetas
    {franja}
    {productos}
    renglones={[{ nombre: ficha.nombre, precio: ficha.precio === null ? '' : plata(ficha.precio) }]}
    ids={async () => [(await productos.encolarEtiqueta(producto)).id]}
  />
{:else if ficha && paso === 'costos'}
  <CompararCostos {api} id={producto} nombre={ficha.nombre} {franja} />
{:else if ficha && paso === 'listo'}
  <Listo titulo={enCola === 'ETIQUETA' ? 'Etiqueta' : tituloNivel} {franja} texto={hecho} detalle={ficha.nombre} aviso={enCola ? 'Sube solo cuando vuelva la conexión.' : undefined} />
{:else if ficha && paso === 'faltante'}
  {#if fallo}
    <Fallo titulo={tituloNivel} {franja} {fallo} probar={() => void faltante(ficha!.faltante?.nivel !== nivel)} />
  {:else if ficha.faltante?.nivel !== nivel}
    <Confirmar
      titulo={tituloNivel}
      {franja}
      pregunta={nivel === 'POCO' ? '¿Anotar que queda poco?' : '¿Anotar que se acabó?'}
      sobre={ficha.nombre}
      boton={{ texto: 'Sí, anotar', icono: 'tilde' }}
      {ocupado}
      confirmar={() => void faltante(true)}
    >
      <p class="nota">Queda en la lista de faltantes.</p>
    </Confirmar>
  {:else}
    <Confirmar
      titulo={tituloNivel}
      {franja}
      pregunta="Ya está anotado"
      sobre={ficha.nombre}
      boton={{ texto: 'Quitar de faltantes', icono: 'tilde' }}
      {ocupado}
      confirmar={() => void faltante(false)}
    />
  {/if}
{:else}
  <PantallaSimple titulo="Producto" {franja}>
    {#if ficha}
      <div class="cab-prod al-lado">
        <b>{ficha.nombre}</b>{#if ficha.codigo}<small>{ficha.codigo}</small>{/if}
      </div>
      <div class="placa grande">
        <small>{ficha.pesable ? 'Precio por kilo' : 'Precio'}</small>
        <strong>{ficha.precio === null ? 'Sin precio fijo' : plata(ficha.precio)}</strong>
        {#if ficha.deCopia}<em>{precioDeCopia(ficha.deCopia)}</em>{/if}
      </div>
      {#if ficha.deCopia ? ficha.costo !== null : rol !== 'CAJERO'}
        <div class="panel datos">
          <div class="dato grande"><span>Costo</span><b>{ficha.costo === null ? 'Sin cargar' : plata(ficha.costo)}</b></div>
        </div>
      {/if}
      {#if ficha.deCopia}
        {#if !ficha.sinPrecioFijo}
          <div class="opciones">
            <button type="button" class="btn borde solo" onclick={() => (paso = 'etiqueta')}><Icono nombre="etiqueta" />Etiqueta</button>
            {@render niveles()}
          </div>
        {/if}
      {:else if puedeCambiar}
        <button type="button" class="btn lleno principal ancho" onclick={() => (paso = 'precio')}><Icono nombre="lapiz" />Cambiar precio</button>
      {:else if delGrupo && ficha.grupo}
        <div class="caja-aviso info" role="status">
          <b><Icono nombre="error" />Este precio lo cambia solo el Dueño</b>{ficha.grupo.cantidad > 1
            ? `Comparte precio con otros ${ficha.grupo.cantidad - 1} productos.`
            : 'Está en un grupo de precio.'}
        </div>
      {/if}
      {#if !ficha.deCopia}
        <div class="opciones">
          <button type="button" class="btn borde solo" onclick={() => (paso = 'etiqueta')}><Icono nombre="imprimir" />Etiqueta</button>
          {@render niveles()}
        </div>
        {#if rol !== 'CAJERO'}
          <button type="button" class="btn borde ancho" onclick={() => (paso = 'costos')}><Icono nombre="lista" />Comparar costos</button>
        {/if}
      {/if}
    {:else if error}
      <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
      <button type="button" class="btn borde ancho" onclick={() => void cargar()}>Probar de nuevo</button>
    {:else}
      <Esqueleto />
    {/if}
  </PantallaSimple>
{/if}
