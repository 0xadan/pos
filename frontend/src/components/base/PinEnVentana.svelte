<script lang="ts">
  // El PIN del Dueño dentro de una ventana (RN-21): candado, para qué es y el campo; el error, debajo. Lo manda la
  // ventana que lo contiene en su propio pedido; acá solo se junta. Una ráfaga del lector no queda escrita (RN-15).
  import type { HTMLInputAttributes } from 'svelte/elements'
  import { crearGuardaRafaga } from '../../lib/rafaga'
  import { pinDesdeTexto } from '../../lib/ventanaPin'
  import { esDeRafaga } from '../../teclado/lectorDom'
  import CampoPin from './CampoPin.svelte'
  import Icono from './Icono.svelte'

  type Props = Omit<HTMLInputAttributes, 'class' | 'value' | 'oninput'> & {
    value?: string
    elemento?: HTMLInputElement
    texto?: string
    error?: string | null
    idError?: string
    /** Error en letra chica y pegado al recuadro. */
    errorChico?: boolean
    /** Enter dentro del campo (sin él, lo resuelve el formulario o la ventana). */
    onEnter?: () => void
    /** Se deshizo una ráfaga del lector: vuelve el error que había antes. */
    onRestaurar?: (error: string | null) => void
  }
  let {
    value = $bindable(''),
    elemento = $bindable(),
    texto = 'Pide el PIN del Dueño y queda registrado.',
    error = null,
    idError,
    errorChico = false,
    onEnter,
    onRestaurar,
    onkeydown,
    ...resto
  }: Props = $props()

  const propio = $props.id()
  const id = $derived(idError ?? `${propio}-error`)
  const guarda = crearGuardaRafaga<{ pin: string; error: string | null }>({
    capturar: () => ({ pin: value, error }),
    aplicar: (p) => {
      value = p.pin
      onRestaurar?.(p.error)
    },
    esDeRafaga,
  })

  function alEditar(ev: Event): void {
    const campo = ev.currentTarget as HTMLInputElement
    if (guarda.restaurarSi(ev, (p) => campo.value === p.pin)) return
    if (!campo.readOnly) value = pinDesdeTexto(campo.value)
    if (campo.value !== value) campo.value = value
  }
</script>

{#snippet recuadro()}
  <div class="flex shrink-0 items-center gap-2.5 rounded-control border border-linea bg-fondo px-2.5 py-2">
    <Icono nombre="candado" tamano={17} class="text-tinta-suave" />
    <span class="min-w-0 flex-1 text-detalle text-tinta-suave">{texto}</span>
    <CampoPin
      {...resto}
      bind:elemento
      {value}
      aria-describedby={error ? id : undefined}
      oninput={alEditar}
      onkeydown={(ev) => {
        guarda.alTeclear(ev)
        onkeydown?.(ev)
        if (onEnter && ev.key === 'Enter') {
          ev.preventDefault()
          onEnter()
        }
      }}
    />
  </div>
{/snippet}

{#snippet mensaje()}
  {#if error}
    <p {id} class="m-0 flex items-center gap-1 font-semibold text-error {errorChico ? 'text-minimo' : 'text-detalle'}" role="alert">
      <Icono nombre="atencion" tamano={errorChico ? 13 : 14} />{error}
    </p>
  {/if}
{/snippet}

{#if errorChico}
  <div class="flex flex-col gap-1">
    {@render recuadro()}
    {@render mensaje()}
  </div>
{:else}
  {@render recuadro()}
  {@render mensaje()}
{/if}
