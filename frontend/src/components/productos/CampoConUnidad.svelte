<script lang="ts">
  // Campo con «$» o «%» fijos dentro del recuadro (bloque de precio de la ficha). `diseno`: 'base' = campo del sistema;
  // 'precio' = el importe grande del recuadro amarillo, con forma de campo (propuesta 0161, punto 20). `importe`: fuera del foco se ve con miles («3.300»); con el foco
  // se edita la entrada sin miles («3300») y lo tecleado no se reescribe, así el cursor no salta. Al salir, si se
  // entiende (lib/formProducto, centavosDeCampo: «3.300», «12.50», «3.300,50»), queda la entrada canónica; si no, se
  // marca en rojo con el aviso debajo y no se corrige en silencio. El «.» del teclado numérico es la coma decimal
  // (comaEnCursor: con todo elegido, como al entrar con Tab, queda «0,»).
  import { digitosAntes, entradaCanonica, importeCampoValido, importeVisible, posicionTrasDigitos } from '../../lib/formProducto'
  import { comaEnCursor } from '../../lib/montoEntrada'

  interface Props {
    id: string
    valor: string
    prefijo?: string
    sufijo?: string
    importe?: boolean
    campo?: HTMLInputElement
    inputmode?: 'decimal' | 'numeric'
    placeholder?: string
    maxlength?: number
    /** Lo tipeó la persona (no una escritura desde el código): para recalcular a partir de lo que ella cambia. */
    alEditar?: () => void
    diseno: 'base' | 'precio'
  }
  let {
    id,
    valor = $bindable(),
    prefijo,
    sufijo,
    importe = false,
    campo = $bindable(),
    inputmode = 'decimal',
    placeholder,
    maxlength,
    alEditar,
    diseno,
  }: Props = $props()

  let editando = $state(false)
  // El foco llegó con el mouse o el dedo (no con Tab ni desde el código).
  let puntero = false
  const invalido = $derived(importe && !editando && !importeCampoValido(valor))
  const visible = $derived.by(() => {
    if (editando) return valor
    const e = entradaCanonica(valor)
    return e === null ? valor : importeVisible(e)
  })

  // Sincrónico: el texto sin miles se pone ya en el campo (no al próximo tick), así lo que se teclee o pegue
  // enseguida no se mezcla con el cambio de formato.
  function alEnfocar(ev: FocusEvent): void {
    const c = ev.currentTarget as HTMLInputElement
    const conPuntero = puntero
    puntero = false
    const digitos = digitosAntes(c.value, c.selectionStart ?? c.value.length)
    const e = entradaCanonica(valor)
    if (e !== null && e !== valor) valor = e
    editando = true
    if (c.value !== valor) {
      c.value = valor
      // Con Tab (o al enfocarlo desde el código) queda todo elegido, como hace el navegador; con el mouse o el dedo,
      // el cursor queda junto a los mismos dígitos.
      if (!conPuntero) c.select()
      else {
        const p = posicionTrasDigitos(c.value, digitos)
        c.setSelectionRange(p, p)
      }
    }
  }

  function alSalir(): void {
    const e = entradaCanonica(valor)
    if (e !== null) valor = e
    editando = false
  }

  function alTeclear(ev: KeyboardEvent): void {
    if (ev.code !== 'NumpadDecimal' || ev.ctrlKey || ev.altKey || ev.metaKey) return
    ev.preventDefault()
    const c = ev.currentTarget as HTMLInputElement
    const r = comaEnCursor(c.value, c.selectionStart ?? c.value.length, c.selectionEnd ?? c.value.length)
    if (r === null) return
    valor = r.texto
    c.value = valor
    c.setSelectionRange(r.cursor, r.cursor)
  }
</script>

<div
  class={diseno === 'base'
    ? `flex h-8.5 items-center gap-1 rounded-control border bg-superficie px-2 text-texto font-medium focus-within:border-azul focus-within:shadow-[inset_0_0_0_1px_var(--color-azul)] ${invalido ? 'border-error' : 'border-borde-control'}`
    : `-mx-1.5 flex min-w-0 items-baseline rounded-control border bg-superficie px-1.5 py-1 text-precio leading-none font-black tracking-[-0.02em] focus-within:border-azul focus-within:shadow-[inset_0_0_0_1px_var(--color-azul)] ${invalido ? 'border-error' : 'border-borde-control'}`}
>
  {#if prefijo}<span aria-hidden="true" class="num">{prefijo}</span>{/if}
  {#if importe}
    <input
      {id}
      bind:this={campo}
      value={visible}
      oninput={(ev) => {
        valor = ev.currentTarget.value
        alEditar?.()
      }}
      onpointerdown={() => (puntero = true)}
      onfocus={alEnfocar}
      onblur={alSalir}
      onkeydown={alTeclear}
      aria-invalid={invalido ? 'true' : undefined}
      aria-describedby={invalido ? `${id}-invalido` : undefined}
      class="sin-aro num min-w-0 flex-1 border-0 bg-transparent p-0 outline-none"
      type="text"
      {inputmode}
      {placeholder}
      {maxlength}
      autocomplete="off"
    />
  {:else}
    <input
      {id}
      bind:this={campo}
      bind:value={valor}
      oninput={() => alEditar?.()}
      class="sin-aro num min-w-0 flex-1 border-0 bg-transparent p-0 outline-none"
      type="text"
      {inputmode}
      {placeholder}
      {maxlength}
      autocomplete="off"
    />
  {/if}
  {#if sufijo}<span aria-hidden="true" class="num pl-[0.25em]">{sufijo}</span>{/if}
</div>
{#if invalido}
  <p id="{id}-invalido" class="m-0 mt-1 text-minimo font-semibold text-error" role="alert">✕ No se entiende el importe. Ej.: 3.300 o 3300,50</p>
{/if}
