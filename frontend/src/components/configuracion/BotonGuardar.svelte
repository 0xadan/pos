<script lang="ts">
  // «Guardar» de una sección que pide el PIN del Dueño (lienzo «desde cero»): con tilde; sin nada que guardar, gris y
  // con borde cortado. El nombre accesible conserva « · PIN» (`aria-label`; empieza con el texto visible).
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
    motivoInactivo?: string
    testid?: string
    clase?: string
    onclick?: MouseEventHandler<HTMLButtonElement>
  }
  let { texto = 'Guardar', etiqueta, type = 'button', form, inactivo = false, deshabilitado = false, motivoInactivo = 'Se activa cuando cambiás algo', testid, clase = '', onclick }: Props = $props()
</script>

<Boton
  {type}
  {form}
  variante={inactivo ? 'secundario' : 'principal'}
  tamano="encabezado"
  icono="listo"
  class="{inactivo ? 'border-dashed! bg-fondo! text-tinta-suave! opacity-100!' : ''} {clase}"
  aria-label={etiqueta ?? `${texto} · PIN`}
  disabled={inactivo || deshabilitado}
  title={inactivo ? motivoInactivo : undefined}
  data-testid={testid}
  {onclick}>{texto}</Boton
>
