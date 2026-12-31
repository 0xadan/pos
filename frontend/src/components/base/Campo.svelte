<script lang="ts">
  // Campo del sistema (S2): rótulo arriba siempre a la vista, unidad a la derecha, error con ícono y la frase que dice
  // cómo arreglarlo, ayuda. Los atributos de `<input>` (inputmode, placeholder, oninput, onkeydown, data-*, type,
  // maxlength, disabled, readonly…) pasan tal cual. Con `children` se reemplaza el input por otro control: el snippet
  // recibe `{ id, describe }` para enlazarlo.
  import type { Snippet } from 'svelte'
  import type { HTMLInputAttributes } from 'svelte/elements'
  import { escribirComaNumerica } from '../../teclado/comaNumerica'
  import { entradaDesdeTexto, marcaPuntoDecimal } from '../../lib/montoEntrada'
  import AvisoPuntoDecimal from '../AvisoPuntoDecimal.svelte'
  import ErrorCampo from './ErrorCampo.svelte'

  type Props = Omit<HTMLInputAttributes, 'class' | 'value' | 'children'> & {
    rotulo: string
    /** El rótulo queda solo para lectores de pantalla (celdas, filtros). */
    rotuloOculto?: boolean
    value?: string | number | null
    unidad?: string
    /** Texto del error; además pone el borde rojo. */
    error?: string | null
    /** Borde rojo sin mensaje propio (lo dibuja otro; enlazarlo con `aria-describedby`). */
    invalido?: boolean
    ayuda?: string
    /** 'grande': 56 px y el número en 32/900 a la derecha (importes, gramos). */
    tamano?: 'normal' | 'grande'
    derecha?: boolean
    /**
     * Importe en pesos (con `oninput` y lib/montoEntrada): el «.» del numérico escribe la coma y, si «1.250» quedó en
     * $1,25, lo avisa abajo. 'porcentaje': cualquier «.» es la coma.
     */
    importe?: boolean | 'porcentaje'
    /** Clases de la columna entera (ancho, flex). */
    class?: string
    elemento?: HTMLInputElement
    junto?: Snippet
    /** Botón pegado al borde derecho del recuadro (la flecha de una lista). */
    final?: Snippet
    children?: Snippet<[{ id: string; describe: string | undefined }]>
  }

  const propio = $props.id()
  let {
    rotulo,
    rotuloOculto = false,
    value = $bindable(''),
    unidad,
    error = null,
    invalido = false,
    ayuda,
    tamano = 'normal',
    derecha = false,
    importe = false,
    class: clase = '',
    elemento = $bindable(),
    junto,
    final,
    children,
    id = propio,
    type = 'text',
    disabled = false,
    autocomplete = 'off',
    'aria-describedby': descripto,
    ...resto
  }: Props = $props()

  let marcaPunto = $state<string | null>(null)

  const mal = $derived(invalido || !!error)
  const describe = $derived([descripto, error ? `${id}-error` : ayuda ? `${id}-ayuda` : null].filter(Boolean).join(' ') || undefined)
</script>

<div class="flex min-w-0 flex-col gap-0.75 {clase}">
  <span class="flex items-center gap-1.5 {rotuloOculto ? 'sr-only' : ''}">
    <label for={id} class="truncate text-minimo font-semibold text-tinta-suave">{rotulo}</label>
    {#if junto}{@render junto()}{/if}
  </span>
  <span
    class="flex items-center gap-1.5 rounded-control border {final ? 'overflow-hidden pl-2.5' : 'px-2.5'} {tamano === 'grande' ? 'h-14' : 'h-8.5'} {disabled ? 'bg-fondo text-tinta-suave' : 'bg-superficie'} {mal
      ? 'border-error shadow-[inset_0_0_0_1px_var(--color-error)]'
      : 'border-borde-control focus-within:border-azul focus-within:shadow-[inset_0_0_0_1px_var(--color-azul)]'}"
  >
    {#if children}
      {@render children({ id: id ?? propio, describe })}
    {:else}
      <input
        bind:this={elemento}
        {...resto}
        {id}
        {type}
        {value}
        {disabled}
        {autocomplete}
        spellcheck="false"
        aria-invalid={mal ? 'true' : undefined}
        aria-describedby={describe}
        onkeydown={(ev) => {
          if (importe) escribirComaNumerica(ev, importe === 'porcentaje')
          resto.onkeydown?.(ev)
        }}
        oninput={(ev) => {
          if (importe) marcaPunto = importe === true ? marcaPuntoDecimal(ev.currentTarget.value) : null
          // Con `oninput` el valor lo maneja el que usa el campo (controlado); sin él, `bind:value`.
          if (resto.oninput) resto.oninput(ev)
          else value = ev.currentTarget.value
        }}
        class="sin-aro w-full min-w-0 border-0 bg-transparent p-0 outline-none {tamano === 'grande' ? 'text-right text-precio font-black' : 'text-texto font-medium'} {derecha ? 'text-right' : ''}"
      />
    {/if}
    {#if unidad}<span class="shrink-0 text-detalle whitespace-nowrap text-tinta-suave">{unidad}</span>{/if}
    {#if final}{@render final()}{/if}
  </span>
  {#if error}
    <ErrorCampo id="{id}-error">{error}</ErrorCampo>
  {:else if ayuda}
    <span id="{id}-ayuda" class="text-minimo text-tinta-suave">{ayuda}</span>
  {/if}
  {#if importe}<AvisoPuntoDecimal marca={marcaPunto} entrada={entradaDesdeTexto(String(value ?? ''))} />{/if}
</div>
