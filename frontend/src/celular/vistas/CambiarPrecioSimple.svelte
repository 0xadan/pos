<script lang="ts">
  // Vista simple (lámina 04f §3): el de ahora y el nuevo juntos, confirmar y listo. El backend decide.
  import { ErrorApi } from '../../lib/api'
  import Confirmar from '../componentes/Confirmar.svelte'
  import CampoMonto from '../componentes/CampoMonto.svelte'
  import Fallo from '../componentes/Fallo.svelte'
  import Icono from '../componentes/Icono.svelte'
  import Listo from '../componentes/Listo.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import { salvoOcupado } from '../lib/atras'
  import { falloSimple, type FalloSimple } from '../lib/falloSimple'
  import { plata, type Ficha } from '../lib/fichaCelular'
  import { leerMonto } from '../lib/montoCampo'
  import { atrasDe } from '../lib/pasos.svelte'
  import type { ProductosCelular } from '../lib/productosCelular'

  let {
    ficha,
    productos,
    franja,
    cambio,
    imprimir,
  }: {
    ficha: Ficha
    productos: ProductosCelular
    franja: 'conectado' | 'sin_red'
    /** El precio (o la ficha) cambió: hay que volver a leer. */
    cambio: () => void
    imprimir: () => void
  } = $props()

  // svelte-ignore state_referenced_locally
  let visto = $state(ficha.precio ?? 0)
  let texto = $state('')
  let paso = $state<'precio' | 'confirmar' | 'listo'>('precio')
  let nuevo = $state(0)
  let guardado = $state(0)
  let ocupado = $state(false)
  let otro = $state<{ usuario: string } | null>(null)
  let fallo = $state<FalloSimple | null>(null)
  let error = $state<string | null>(null)

  const precio = $derived(leerMonto(texto))
  // El piso es del Encargado; el Dueño puede, como en la vista común. Al Cajero no le llega el costo: decide el servidor.
  const bajoCosto = $derived(precio !== null && !ficha.conGanancia && ficha.costo !== null && precio < ficha.costo)
  const listo = $derived(precio !== null && precio > 0 && precio !== visto && !bajoCosto)
  const grupo = $derived(ficha.grupo !== null && ficha.grupo.cantidad > 1 ? ficha.grupo : null)

  atrasDe(
    () => ocupado || paso === 'confirmar',
    salvoOcupado(
      () => ocupado,
      () => {
        // Desde el fallo se vuelve al resumen.
        if (fallo !== null) fallo = null
        else paso = 'precio'
      },
    ),
  )

  function seguir(): void {
    if (!listo || precio === null) return
    nuevo = precio
    error = null
    paso = 'confirmar'
  }

  async function guardar(): Promise<void> {
    if (ocupado) return
    ocupado = true
    fallo = null
    const enviado = nuevo
    try {
      await productos.cambiarPrecio({ productoId: ficha.id, precioCentavos: enviado, precioVistoCentavos: visto, confirmarGrupo: ficha.grupo !== null })
      // «Precio cambiado» muestra lo que se mandó.
      guardado = enviado
      paso = 'listo'
      cambio()
    } catch (e) {
      if (e instanceof ErrorApi && e.codigo === 'precio_cambio' && typeof e.detalle.precio_actual_centavos === 'number') {
        visto = e.detalle.precio_actual_centavos
        otro = { usuario: typeof e.detalle.usuario === 'string' ? e.detalle.usuario : '' }
        paso = 'precio'
        cambio()
      } else if (e instanceof ErrorApi && e.codigo === 'precio_muy_bajo') {
        error = 'No se guardó: el precio queda por debajo del costo.'
        paso = 'precio'
      } else {
        fallo = falloSimple(e)
      }
    } finally {
      ocupado = false
    }
  }
</script>

{#if paso === 'listo'}
  <Listo titulo="Cambiar precio" {franja} texto="Precio cambiado" detalle="{ficha.nombre} sale {plata(guardado)}{ficha.pesable ? ' el kilo' : ''}.">
    {#snippet accion()}
      <button type="button" class="btn lleno principal ancho" onclick={imprimir}><Icono nombre="imprimir" />Imprimir la etiqueta</button>
    {/snippet}
  </Listo>
{:else if fallo}
  <Fallo titulo="Cambiar precio" {franja} {fallo} probar={() => void guardar()} volver={() => (fallo = null)} />
{:else if paso === 'confirmar'}
  <Confirmar
    titulo="Cambiar precio"
    {franja}
    pregunta="¿Cambiar el precio?"
    sobre={ficha.nombre}
    boton={{ texto: 'Sí, cambiar el precio', icono: 'tilde' }}
    {ocupado}
    confirmar={() => void guardar()}
  >
    <div class="panel antes-ahora" role="group" aria-label="Antes {plata(visto)}, ahora {plata(nuevo)}">
      <div><small>Antes</small><b>{plata(visto)}</b></div>
      <Icono nombre="ir" />
      <div class="ahora"><small>Ahora</small><b>{plata(nuevo)}</b></div>
    </div>
    {#if grupo}
      <div class="caja-aviso info" role="status">
        <b><Icono nombre="alerta" />Cambia en {grupo.cantidad} productos</b>Comparte precio con otros {grupo.cantidad - 1} del grupo «{grupo.nombre}».
      </div>
    {/if}
    <p class="nota">Queda anotado a tu nombre.</p>
  </Confirmar>
{:else}
  <PantallaSimple titulo="Cambiar precio" {franja}>
    <p class="sobre">{ficha.nombre}</p>
    {#if otro}
      <div class="caja-aviso aten" role="alert">
        <b><Icono nombre="alerta" />{otro.usuario ? `${otro.usuario} lo cambió recién a` : 'Cambió recién a'} {plata(visto)}</b>
      </div>
    {/if}
    <div class="panel datos">
      <div class="dato grande"><span>Precio de ahora</span><b>{plata(visto)}</b></div>
      {#if ficha.costo !== null}<div class="dato"><span>Costo</span><b>{plata(ficha.costo)}</b></div>{/if}
    </div>
    <form
      onsubmit={(e) => {
        e.preventDefault()
        seguir()
      }}
    >
      <label class="campo importe" class:mal={bajoCosto}>
        <span>{ficha.pesable ? 'Precio nuevo, por kilo' : 'Precio nuevo'}</span>
        <span class="caja"><span class="u" aria-hidden="true">$</span><CampoMonto name="precio" bind:value={texto} aria-invalid={bajoCosto} /></span>
      </label>
    </form>
    {#if bajoCosto}
      <p class="fallo" role="alert"><Icono nombre="error" />Queda por debajo del costo. No se puede guardar.</p>
    {:else if texto.trim() !== '' && precio === null}
      <p class="fallo" role="alert">No se entiende el importe.</p>
    {:else if error}
      <p class="fallo" role="alert"><Icono nombre="error" />{error}</p>
    {/if}
    {#snippet accion()}
      <button type="button" class="btn lleno principal ancho" disabled={!listo} onclick={seguir}>Seguir</button>
    {/snippet}
  </PantallaSimple>
{/if}
