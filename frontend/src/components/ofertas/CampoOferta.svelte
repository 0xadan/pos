<script lang="ts">
  // Campo de la ficha de oferta (T-PC5-01 tanda 2): rótulo, recuadro de gestión de 52 px y, si hace falta, «$» adelante o
  // «%» / «g» atrás. Texto plano: el importe y el porcentaje se entienden con `parsearCentavos` y `parsearPb`; lo que no se
  // entiende lo dice el backend al guardar. Apagado (`disabled`) con el fondo gris del lienzo OfertaConVentas.
  interface Props {
    id: string
    etiqueta?: string
    valor: string
    testid: string
    prefijo?: string
    sufijo?: string
    disabled?: boolean
    tipo?: 'texto' | 'fecha'
    inputmode?: 'decimal' | 'numeric' | 'text'
    grande?: boolean
    /** Sin rótulo y sin recuadro propio: el campo de cantidad de una fila de producto. */
    derecha?: boolean
    /** Mensaje de error del campo: lo marca con aria-invalid y lo muestra debajo. */
    error?: string | null
  }
  let { id, etiqueta, valor = $bindable(), testid, prefijo, sufijo, disabled = false, tipo = 'texto', inputmode = 'decimal', grande = false, derecha = false, error = null }: Props = $props()
</script>

<div class="min-w-0">
  {#if etiqueta}<label class="etiqueta-campo" for={id}>{etiqueta}</label>{/if}
  {#if tipo === 'fecha'}
    <input {id} class="campo-gestion" type="date" bind:value={valor} {disabled} data-testid={testid} />
  {:else}
    <div class="campo-gestion buscador-gestion flex items-center px-[0.9412em] {disabled ? 'bg-superficie-2 text-tinta-3' : ''} {grande ? '[&>*]:text-[1.2941em]' : ''}">
      {#if prefijo}<span aria-hidden="true" class="num">{prefijo}</span>{/if}
      <input
        {id}
        class="sin-aro num min-w-0 flex-1 border-0 bg-transparent p-0 outline-none {derecha ? 'text-right' : ''}"
        type="text"
        bind:value={valor}
        {disabled}
        {inputmode}
        aria-invalid={error ? 'true' : undefined}
        autocomplete="off"
        data-testid={testid}
      />
      {#if sufijo}<span aria-hidden="true" class="num pl-[0.25em]">{sufijo}</span>{/if}
    </div>
    {#if error}<p class="mt-1 text-[0.875em] font-semibold text-error" data-testid="{testid}-error">{error}</p>{/if}
  {/if}
</div>
