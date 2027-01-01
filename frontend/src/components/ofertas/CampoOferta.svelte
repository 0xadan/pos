<script lang="ts">
  // Campo de la ficha de oferta (T-PC5-01; T-CERO-05): el `Campo` del sistema con el importe legible. Texto plano: el
  // importe y el porcentaje se entienden con `parsearCentavos` y `parsearPb`; lo que no se entiende lo dice el backend.
  import { entradaCanonica, importeVisible } from '../../lib/formProducto'
  import Campo from '../base/Campo.svelte'

  interface Props {
    rotulo: string
    valor: string
    testid: string
    unidad?: string
    disabled?: boolean
    type?: 'text' | 'date'
    inputmode?: 'decimal' | 'numeric' | 'text'
    /** Importe en pesos: fuera del foco se ve con miles («3.990»); con el foco se edita sin miles. */
    importe?: boolean
    error?: string | null
    /** Marca «*» al lado del rótulo (el texto del rótulo no cambia). */
    obligatorio?: boolean
    class?: string
    /** Avisa cuando la persona escribe (no cuando el valor lo cambia el programa). */
    alEscribir?: () => void
    alDejar?: () => void
  }
  let { rotulo, valor = $bindable(), testid, unidad, disabled = false, type = 'text', inputmode, importe = false, error = null, obligatorio = false, class: clase = '', alEscribir, alDejar }: Props = $props()

  let editando = $state(false)
  const visible = $derived.by(() => {
    if (!importe || editando) return valor
    const e = entradaCanonica(valor)
    return e === null ? valor : importeVisible(e)
  })
  // El foco llegó con el mouse o el dedo (no con Tab ni desde el código).
  let puntero = false
  // Sincrónico, como `CampoConUnidad`: el texto sin miles se pone ya en el campo. Reescribirlo pierde la selección
  // que dejó el Tab: se vuelve a elegir todo, así lo que se teclea reemplaza al importe anterior.
  function alEnfocar(ev: FocusEvent): void {
    const conPuntero = puntero
    puntero = false
    const e = importe ? entradaCanonica(valor) : null
    if (e !== null && e !== valor) valor = e
    editando = true
    const c = ev.currentTarget as HTMLInputElement
    if (importe && c.value !== valor) {
      c.value = valor
      if (!conPuntero) c.select()
    }
  }
  function alSalir(): void {
    const e = importe ? entradaCanonica(valor) : null
    if (e !== null) valor = e
    editando = false
    alDejar?.()
  }
</script>

{#snippet marca()}<span class="text-minimo font-bold text-error" title="Obligatorio" aria-hidden="true">*</span>{/snippet}

<div class={clase}>
  <Campo
    junto={obligatorio ? marca : undefined}
    aria-required={obligatorio ? 'true' : undefined}
    {rotulo}
    value={visible}
    {unidad}
    {type}
    {inputmode}
    {disabled}
    {error}
    data-testid={testid}
    oninput={(ev) => {
      valor = ev.currentTarget.value
      alEscribir?.()
    }}
    onpointerdown={() => (puntero = true)}
    onfocus={alEnfocar}
    onblur={alSalir}
  />
</div>
