<script lang="ts">
  import { ICONOS, type NombreIcono } from '../iconos'

  let { nombre, clase = undefined }: { nombre: NombreIcono; clase?: string } = $props()
</script>

<!-- eslint-disable-next-line svelte/no-at-html-tags -- trazos fijos de iconos.ts -->
<svg viewBox="0 0 24 24" aria-hidden="true" class={clase}>{@html ICONOS[nombre]}</svg>
