<script lang="ts">
  // «Guardar» de una sección que pide el PIN del Dueño: sin nada que guardar queda apagado (lo pinta `Boton`) y mientras
  // envía dice «Guardando…». El nombre accesible conserva « · PIN» (`aria-label`; empieza con el texto visible).
  import type { MouseEventHandler } from 'svelte/elements'
  import Boton from '../base/Boton.svelte'

  interface Props {
    texto?: string
    /** Nombre accesible; por defecto «<texto> · PIN». */
    etiqueta?: string
    type?: 'button' | 'submit'
    form?: string
    inactivo?: boolean
    deshabilitado?: boolean
    ocupado?: boolean
    motivoInactivo?: string
    testid?: string
    clase?: string
    onclick?: MouseEventHandler<HTMLButtonElement>
  }
  let { texto = 'Guardar', etiqueta, type = 'button', form, inactivo = false, deshabilitado = false, ocupado = false, motivoInactivo = 'Se activa cuando cambiás algo', testid, clase = '', onclick }: Props = $props()
</script>

<Boton
  {type}
  {form}
  variante={inactivo ? 'secundario' : 'principal'}
  tamano="encabezado"
  class={clase}
  aria-label={etiqueta ?? `${texto} · PIN`}
  disabled={inactivo || deshabilitado}
  {ocupado}
  title={inactivo ? motivoInactivo : undefined}
  data-testid={testid}
  {onclick}>{ocupado ? 'Guardando…' : texto}</Boton
>
