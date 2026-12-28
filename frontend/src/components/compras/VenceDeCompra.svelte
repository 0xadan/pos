<script lang="ts">
  // «Vence el» de un renglón de la compra (RF-36, propuesta 0143). Opcional: vacío no cambia la fecha de la ficha. Si el
  // producto ya tiene una fecha anterior que todavía rige, ofrece dejarla (la ficha lleva la del que vence primero).
  import { fechaVence, avisoVence } from '../../lib/vencimiento'
  import { vencePrimero } from '../../lib/vencimientosCompra'
  import CampoFecha from '../base/CampoFecha.svelte'
  import { hoyAR } from '../../lib/fechaAR'

  interface Props {
    /** «AAAA-MM-DD» o vacío. */
    valor: string
    /** Hay algo escrito que no es una fecha (a medias o imposible): no se puede guardar así. */
    aMedias?: boolean
    /** La que tiene hoy la ficha; null sin fecha o si no se sabe. */
    actual: string | null
    /** Para los lectores de pantalla en la tabla: ahí el rótulo es la columna. */
    nombre?: string
    enTabla?: boolean
    class?: string
    testid?: string
  }
  let { valor = $bindable(), aMedias = $bindable(false), actual, nombre = '', enTabla = false, class: clase = '', testid = 'linea-vence' }: Props = $props()

  const anterior = $derived(vencePrimero(actual, valor, hoyAR()))
  const aviso = $derived(avisoVence(valor === '' ? null : valor, hoyAR()))
</script>

{#snippet dejar()}
  {#if anterior !== null}
    <button type="button" class="cursor-pointer truncate border-0 bg-transparent p-0 text-minimo font-bold text-azul underline" title="Todavía puede quedar de los que vencen antes" data-testid="{testid}-dejar" onclick={() => (valor = '')}>Dejar {fechaVence(anterior).slice(0, 5)}</button>
  {:else if aviso}
    <span class="truncate text-minimo font-bold {aviso.vencido ? 'text-error' : 'text-atencion'}">{aviso.corto}</span>
  {/if}
{/snippet}

<div class="flex min-w-0 flex-col {clase}">
  <CampoFecha
    rotulo={enTabla ? `Vencimiento de ${nombre}` : 'Vence el'}
    rotuloOculto={enTabla}
    bind:value={valor}
    bind:mal={aMedias}
    data-testid={testid}
    junto={enTabla ? undefined : dejar}
  />
  {#if enTabla}{@render dejar()}{/if}
</div>
