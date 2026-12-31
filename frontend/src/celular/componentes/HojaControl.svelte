<script lang="ts">
  // «¿El cartel de la góndola dice lo mismo?» (RF-96, láminas 04b y 04r): en la cámara y en la lista.
  import { salvoOcupado } from '../lib/atras'
  import { textoFallo } from '../lib/avisos'
  import { detalleControl, type Control } from '../lib/controlGondola'
  import { los100g, plata, type Ficha } from '../lib/fichaCelular'
  import { precioDeCopia } from '../lib/textoCopia'
  import Hoja from './Hoja.svelte'
  import Icono from './Icono.svelte'

  let {
    ficha,
    control,
    sinRed,
    modal = false,
    hecho,
    cerrar,
  }: {
    ficha: Ficha
    control: Control
    sinRed: boolean
    modal?: boolean
    /** Contestado: qué pasó con la etiqueta y de qué producto era, por si ya hay otro a la vista. */
    hecho: (texto: string, productoId: number) => void
    cerrar: () => void
  } = $props()

  let ocupado = $state(false)
  let error = $state<string | null>(null)
  const salir = salvoOcupado(() => ocupado, () => cerrar())

  async function responder(coincide: boolean): Promise<void> {
    if (ocupado) return
    ocupado = true
    const f = ficha
    error = null
    try {
      hecho(await control.responder(f, coincide), f.id)
    } catch (e) {
      error = textoFallo(e)
    } finally {
      ocupado = false
    }
  }
</script>

<!-- Mientras imprime no se cierra. -->
<Hoja titulo={ficha.nombre} cerrar={salir} {modal} baja rotuloCerrar={modal ? 'Cerrar' : 'Cerrar y seguir escaneando'}>
  <div class="placa">
    <small>{ficha.pesable ? 'El precio por kilo es' : 'El precio es'}</small>
    <strong>{plata(ficha.precio ?? 0)}</strong>
    {#if ficha.pesable}<em>{los100g(ficha.precio ?? 0)}</em>{/if}
    {#each detalleControl(ficha) as linea (linea)}<em>{linea}</em>{/each}
    {#if ficha.deCopia}<em>{precioDeCopia(ficha.deCopia)}</em>{/if}
  </div>
  <p class="nota">¿El cartel de la góndola dice lo mismo?</p>
  {#if error}<p class="fallo" role="alert"><Icono nombre="error" />{error}</p>{/if}
  {#snippet pie()}
    <button type="button" class="btn borde" disabled={ocupado} onclick={() => void responder(false)}>
      {#if ocupado}<span class="gira"></span>{:else if !sinRed}<Icono nombre="imprimir" />{/if}{sinRed ? 'No, pedir etiqueta' : 'No, imprimir'}
    </button>
    <button type="button" class="btn lleno principal" disabled={ocupado} onclick={() => void responder(true)}>Sí, está bien</button>
  {/snippet}
</Hoja>
