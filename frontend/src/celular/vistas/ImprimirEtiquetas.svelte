<script lang="ts">
  // Vista simple (lámina 04f §5): qué se va a imprimir, confirmar y qué pasó. La usan Etiquetas, la ficha, el precio y el alta.
  import Confirmar from '../componentes/Confirmar.svelte'
  import Fallo from '../componentes/Fallo.svelte'
  import Listo from '../componentes/Listo.svelte'
  import PantallaSimple from '../componentes/PantallaSimple.svelte'
  import Icono from '../componentes/Icono.svelte'
  import { falloSimple, type FalloSimple } from '../lib/falloSimple'
  import type { ProductosCelular } from '../lib/productosCelular'

  let {
    franja,
    productos,
    renglones,
    ids,
    volver = undefined,
  }: {
    franja: 'conectado' | 'sin_red'
    productos: ProductosCelular
    renglones: { nombre: string; precio: string }[]
    /** Los de la cola; si hay que encolar, se hace recién al confirmar. */
    ids: () => Promise<number[]>
    volver?: () => void
  } = $props()

  let aEnviar: number[] | null = null
  let ocupado = $state(false)
  let salieron = $state<number | null>(null)
  let aviso = $state<string | undefined>(undefined)
  let frenada = $state<{ salieron: number; total: number } | null>(null)
  let fallo = $state<FalloSimple | null>(null)

  const cuantas = (n: number): string => (n === 1 ? '1 etiqueta' : `${n} etiquetas`)

  async function imprimir(): Promise<void> {
    if (ocupado) return
    ocupado = true
    fallo = null
    frenada = null
    try {
      aEnviar ??= await ids()
      const r = await productos.imprimirEtiquetas(aEnviar)
      aviso = r.aviso
      if (r.fallidaId === null) salieron = aEnviar.length
      else {
        const total = aEnviar.length
        aEnviar = aEnviar.filter((id) => !r.impresas.includes(id))
        frenada = { salieron: total - aEnviar.length, total }
      }
    } catch (e) {
      fallo = falloSimple(e, 'imprimir')
    } finally {
      ocupado = false
    }
  }
</script>

{#if salieron !== null}
  <Listo titulo="Etiquetas" {franja} texto="Se mandaron a imprimir" detalle="{cuantas(salieron)}, en la impresora de la caja." {aviso} {volver} />
{:else if fallo}
  <Fallo titulo="Etiquetas" {franja} {fallo} probar={() => void imprimir()} {volver} />
{:else if frenada}
  <PantallaSimple titulo="Etiquetas" {franja} {volver}>
    <div class="panel frenada" role="status">
      <b>La impresora se frenó</b>
      <p class="nota">Salieron {frenada.salieron} de {frenada.total} etiquetas. Revisá que tenga papel y que la tapa esté cerrada.</p>
    </div>
    {#snippet accion()}
      <button type="button" class="btn lleno principal ancho" disabled={ocupado} onclick={() => void imprimir()}><Icono nombre="imprimir" />Reintentar</button>
    {/snippet}
  </PantallaSimple>
{:else}
  <Confirmar
    titulo="Etiquetas"
    {franja}
    pregunta="¿Imprimir {cuantas(renglones.length)}?"
    boton={{ texto: 'Sí, imprimir', icono: 'imprimir' }}
    {ocupado}
    {volver}
    confirmar={() => void imprimir()}
  >
    <div class="panel">
      {#each renglones as r, i (i)}
        <div class="renglon"><span class="t"><b>{r.nombre}</b></span><span class="n">{r.precio}</span></div>
      {/each}
    </div>
    <p class="nota">Salen en la impresora de la caja.</p>
  </Confirmar>
{/if}
