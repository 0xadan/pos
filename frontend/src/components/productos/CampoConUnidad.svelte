<script lang="ts">
  // Campo de gestión con «$» adelante o «%» atrás, fijos dentro del recuadro (T-DIS-06 carril A; relevamiento
  // 2.12, lienzo ProductoFicha). El recuadro es el de `.campo-gestion` (52 alto, 17 px) y toma el foco con el
  // borde azul y el halo del buscador. `grande`: texto de 22 px (Precio de venta del lienzo). `importe`: fuera del
  // foco se ve con miles («3.300»); con el foco se edita la entrada sin miles («3300») y lo tecleado no se reescribe,
  // así el cursor no salta. Al salir, si se entiende (lib/formProducto, centavosDeCampo: «3.300», «12.50»,
  // «3.300,50»), queda la entrada canónica; si no, se marca en rojo con el aviso debajo y no se corrige en silencio.
  // El «.» del teclado numérico es la coma decimal (comaEnCursor: con todo elegido, como al entrar con Tab, queda «0,»). Relevamiento
  // completo 76/77. `modal`: recuadro de 56 y texto 20 de los modales (boceto CompraNuevoProducto); `derecha`: el
  // número a la derecha.
  import { digitosAntes, entradaCanonica, importeCampoValido, importeVisible, posicionTrasDigitos } from '../../lib/formProducto'
  import { comaEnCursor } from '../../lib/montoEntrada'

  interface Props {
    id: string
    valor: string
    prefijo?: string
    sufijo?: string
    grande?: boolean
    /** Precio de venta de la ficha (T-DIS-23): 64 de alto, borde verde de 2, 36 px extrabold. */
    precio?: boolean
    /** Ficha en el panel de la derecha (lienzo 00f4): el precio de 56 de alto y letra de 28; los demás campos, de 44. */
    chico?: boolean
    importe?: boolean
    modal?: boolean
    derecha?: boolean
    campo?: HTMLInputElement
    inputmode?: 'decimal' | 'numeric'
    placeholder?: string
    maxlength?: number
    /** Lo tipeó la persona (no una escritura desde el código): para recalcular a partir de lo que ella cambia. */
    alEditar?: () => void
    /** Diseño «desde cero» en la ficha: 'base' = campo del sistema; 'precio' = el importe grande del recuadro amarillo. */
    diseno?: 'base' | 'precio'
  }
  let {
    id,
    valor = $bindable(),
    prefijo,
    sufijo,
    grande = false,
    precio = false,
    chico = false,
    importe = false,
    modal = false,
    derecha = false,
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
    : diseno === 'precio'
      ? `flex min-w-0 items-baseline rounded-control text-precio leading-none font-black tracking-[-0.02em] focus-within:shadow-[inset_0_-2px_0_var(--color-azul-oscuro)] ${invalido ? 'shadow-[inset_0_-2px_0_var(--color-error)]' : ''}`
      : `${modal ? 'campo-chico h-[2.8em]' : precio ? 'campo-gestion campo-precio' : 'campo-gestion px-[0.9412em]'} buscador-gestion ${invalido ? 'buscador-invalido' : ''} flex items-center ${grande ? '[&>*]:text-[1.2941em]' : ''} ${precio
          ? chico
            ? 'h-[2em] gap-[0.25em] rounded-[0.4286em] border-2 border-marca px-[0.5em] text-[1.75em] font-extrabold'
            : 'h-[1.7778em] gap-[0.2222em] rounded-[0.3333em] border-2 border-marca px-[0.4444em] text-[2.25em] font-extrabold'
          : chico
            ? `!h-[2.5882em] ${prefijo ? 'gap-[0.25em]' : ''}`
            : ''}`}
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
      class="sin-aro num min-w-0 flex-1 border-0 bg-transparent outline-none {modal ? 'px-[0.1em] py-0' : 'p-0'} {derecha ? 'text-right' : ''}"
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
      class="sin-aro num min-w-0 flex-1 border-0 bg-transparent outline-none {modal ? 'px-[0.1em] py-0' : 'p-0'} {derecha ? 'text-right' : ''}"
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
  <p id="{id}-invalido" class="m-0 mt-[0.4286em] text-[0.875em] font-semibold text-error" role="alert">✕ No se entiende el importe. Ej.: 3.300 o 3300,50</p>
{/if}
