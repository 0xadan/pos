<script lang="ts">
  // Enviar el saldo por WhatsApp (L-Enviar-saldo; RF-44, RF-71, RF-86, CP-63). El sistema no manda nada solo: se abre
  // WhatsApp con el texto listo (o se copia). Con varios marcados va de a uno. Los que no tienen teléfono no entran.
  import type { Cliente } from '../../lib/clientesApi'
  import { diaMes } from '../../lib/clientesVista'
  import { seAbrioEnlace } from '../../lib/enlaceExterno'
  import { textoRecordatorio, urlWhatsAppRecordatorio } from '../../lib/whatsapp'
  import Aviso from '../base/Aviso.svelte'
  import Boton from '../base/Boton.svelte'
  import Ventana from '../base/Ventana.svelte'

  interface Props {
    /** Los que se van a avisar, con teléfono válido. */
    cola: readonly Cliente[]
    comercio: string
    onCerrar: () => void
  }
  let { cola, comercio, onCerrar }: Props = $props()

  let indice = $state(0)
  let copiado = $state<'si' | 'no' | null>(null)
  let conInternet = $state(navigator.onLine)
  const c = $derived(cola[indice])
  const extra = $derived({ comercio, desde: c?.antiguedad?.deudaMasViejaDesde ? diaMes(c.antiguedad.deudaMasViejaDesde) : null })
  const mensaje = $derived(c ? textoRecordatorio(c.nombre, c.saldoCentavos, c.antiguedad?.vencidoCentavos, extra) : null)
  const url = $derived(c ? urlWhatsAppRecordatorio(c.telefono, c.nombre, c.saldoCentavos, c.antiguedad?.vencidoCentavos, extra) : null)

  function siguiente(): void {
    copiado = null
    if (indice + 1 < cola.length) indice++
    else onCerrar()
  }

  async function alAbrir(): Promise<void> {
    const este = c
    if (await seAbrioEnlace()) setTimeout(() => c === este && siguiente())
  }

  async function copiar(): Promise<void> {
    try {
      await navigator.clipboard.writeText(mensaje?.texto ?? '')
      copiado = 'si'
    } catch {
      copiado = 'no'
    }
  }
</script>

<svelte:window ononline={() => (conInternet = true)} onoffline={() => (conInternet = false)} />

{#if c && mensaje}
  <Ventana titulo="Enviar el saldo por WhatsApp" {onCerrar} tamano="max-w-130" testid="modal-enviar-saldo">
    <p class="m-0 text-control">A <b>{c.nombre}</b> · {c.telefono}{cola.length > 1 ? ` · ${indice + 1} de ${cola.length}` : ''}</p>
    <div class="rounded-control border border-borde-control px-3 py-2.5 text-control leading-[1.55]" data-testid="mensaje-saldo">
      {#each mensaje.lineas as linea, i (i)}
        <div>{#each linea as p, j (j)}{#if p.fuerte}<b>{p.texto}</b>{:else}{p.texto}{/if}{/each}</div>
      {/each}
    </div>
    {#if !conInternet}
      <Aviso tipo="sin-internet" titulo="Sin internet no se abre WhatsApp Web." texto="Copiar el texto anda igual." />
    {/if}
    {#if copiado === 'no'}
      <Aviso tipo="error" titulo="No se pudo copiar." texto="Seleccioná el texto y copialo a mano." rol="alert" />
    {/if}
    <p class="m-0 text-detalle text-tinta-suave">El sistema no manda nada solo: se abre WhatsApp con el texto listo y vos lo enviás.{cola.length > 1 ? ' Con varios marcados, va de a uno.' : ''}</p>

    {#snippet pie()}
      {#if cola.length > 1}
        <Boton onclick={siguiente} data-testid="saldo-saltear">Saltear</Boton>
      {:else}
        <Boton onclick={onCerrar}>Volver</Boton>
      {/if}
      <span class="flex-1"></span>
      <Boton onclick={() => void copiar()} data-testid="saldo-copiar">{copiado === 'si' ? 'Copiado' : 'Copiar el texto'}</Boton>
      <!-- Sin `preventDefault`: el enlace abre la pestaña y, si se abrió, se pasa al siguiente. -->
      <Boton variante="principal" href={url ?? undefined} target="_blank" data-testid="abrir-whatsapp" onclick={() => void alAbrir()}>Abrir WhatsApp</Boton>
    {/snippet}
  </Ventana>
{/if}
