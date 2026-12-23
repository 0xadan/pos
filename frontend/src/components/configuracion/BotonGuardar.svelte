<script lang="ts">
  // Botón primario de una sección que pide el PIN del Dueño (lienzo 00f4): candado y el verbo corto, sin « · PIN» a la vista.
  // El nombre accesible conserva « · PIN» (`aria-label`; empieza con el texto visible). `inactivo`: gris, con el motivo en
  // `title` («Se activa cuando cambiás algo»); no se puede apretar.
  import type { MouseEventHandler } from 'svelte/elements'
  import Candado from './Candado.svelte'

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
  let { texto = 'Guardar', etiqueta, type = 'button', form, inactivo = false, deshabilitado = false, motivoInactivo = 'Se activa cuando cambiás algo', testid, clase = 'boton-gestion-primario', onclick }: Props = $props()
</script>

<button
  {type}
  {form}
  class={clase}
  aria-label={etiqueta ?? `${texto} · PIN`}
  disabled={inactivo || deshabilitado}
  title={inactivo ? motivoInactivo : undefined}
  data-testid={testid}
  {onclick}><Candado />{texto}</button
>
