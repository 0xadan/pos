<script lang="ts">
  // Prender o apagar: envoltorio de la pieza base `Llave` (switch con la palabra al lado). El nombre va en `etiqueta`.
  import Llave from '../base/Llave.svelte'

  interface Props {
    checked: boolean
    etiqueta: string
    id?: string
    disabled?: boolean
    testid?: string
    clave?: string
    onchange?: (valor: boolean) => void
  }
  let { checked = $bindable(), etiqueta, id, disabled = false, testid, clave, onchange }: Props = $props()
</script>

<span {id} data-clave={clave}>
  <Llave
    prendida={checked}
    texto={etiqueta}
    textoOculto
    deshabilitado={disabled}
    {testid}
    onCambiar={(v) => {
      checked = v
      onchange?.(v)
    }}
  />
</span>
