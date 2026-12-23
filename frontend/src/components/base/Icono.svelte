<script lang="ts">
  // Ícono de trazo del sistema. Decorativo: el texto o el `aria-label` del que lo usa dicen qué es. `tamano` en px
  // lógicos de lámina (16 por defecto); se escala con la raíz como el resto.
  import { ICONOS, type NombreIcono } from './iconos'

  interface Props {
    nombre: NombreIcono
    tamano?: number
    grosor?: number
    class?: string
  }
  let { nombre, tamano = 16, grosor = 1.8, class: clase = '' }: Props = $props()
</script>

<svg
  class="block shrink-0 {clase}"
  style:width="{tamano / 16}rem"
  style:height="{tamano / 16}rem"
  viewBox="0 0 24 24"
  fill="none"
  stroke="currentColor"
  stroke-width={grosor}
  stroke-linecap="round"
  stroke-linejoin="round"
  aria-hidden="true"><path d={ICONOS[nombre]} /></svg
>
