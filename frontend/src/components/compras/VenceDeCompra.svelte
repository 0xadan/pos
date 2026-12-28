<script lang="ts">
  // «Vence el» de un renglón de la compra (RF-36, propuesta 0143). Opcional: vacío no cambia la fecha de la ficha. Si el
  // producto ya tiene una fecha anterior que todavía rige, ofrece dejarla (la ficha lleva la del que vence primero).
  import { fechaVence, avisoVence, MENSAJE_FECHA_INCOMPLETA, MENSAJE_FECHA_INVALIDA } from '../../lib/vencimiento'
  import { vencePrimero } from '../../lib/vencimientosCompra'
  import Campo from '../base/Campo.svelte'
  import { hoyAR } from '../../lib/fechaAR'

  interface Props {
    /** «AAAA-MM-DD» o vacío. */
    valor: string
    /** La fecha quedó a medio escribir: no se puede guardar así. */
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

  let campo = $state<HTMLInputElement>()
  let error = $state<string | null>(null)
  const anterior = $derived(vencePrimero(actual, valor, hoyAR()))
  const aviso = $derived(avisoVence(valor === '' ? null : valor, hoyAR()))

  function mirar(): void {
    if (!campo) return
    aMedias = campo.validity.badInput
    // A medias `valor` no se toca: escribirlo en el campo borraría lo que se está tipeando.
    if (aMedias) return
    error = null
    valor = campo.value
  }

  /** En la tabla no entra el ícono del calendario: se abre al tocar el campo, como «Fecha» de la compra. */
  function abrirCalendario(): void {
    if (!enTabla) return
    try {
      campo?.showPicker()
    } catch {
      // Sin calendario (navegador viejo o sin gesto): se escribe la fecha igual.
    }
  }

  function alRechazar(ev: Event): void {
    ev.preventDefault()
    mirar()
    error = aMedias ? MENSAJE_FECHA_INCOMPLETA : MENSAJE_FECHA_INVALIDA
    campo?.focus()
  }
</script>

{#snippet dejar()}
  {#if anterior !== null}
    <button type="button" class="cursor-pointer truncate border-0 bg-transparent p-0 text-minimo font-bold text-azul underline" title="Todavía puede quedar de los que vencen antes" data-testid="{testid}-dejar" onclick={() => (valor = '')}>Dejar {fechaVence(anterior).slice(0, 5)}</button>
  {:else if aviso}
    <span class="truncate text-minimo font-bold {aviso.vencido ? 'text-error' : 'text-atencion'}">{aviso.corto}</span>
  {/if}
{/snippet}

<div class="flex min-w-0 flex-col {clase}">
  <Campo
    rotulo={enTabla ? `Vencimiento de ${nombre}` : 'Vence el'}
    rotuloOculto={enTabla}
    class={enTabla ? '[&_input::-webkit-calendar-picker-indicator]:hidden' : ''}
    type="date"
    max="2100-12-31"
    value={valor}
    bind:elemento={campo}
    {error}
    invalido={aMedias}
    data-testid={testid}
    oninput={mirar}
    onkeyup={mirar}
    onblur={mirar}
    oninvalid={alRechazar}
    onclick={abrirCalendario}
    junto={enTabla ? undefined : dejar}
  />
  {#if enTabla}{@render dejar()}{/if}
</div>
