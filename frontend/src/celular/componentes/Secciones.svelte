<script lang="ts">
  // Barra de abajo; en pantalla ancha (600 px o más) pasa a riel a la izquierda (celular.css).
  import Icono from './Icono.svelte'
  import { SECCIONES, type IdSeccion } from '../secciones'

  let { actual }: { actual: IdSeccion } = $props()
</script>

<nav class="secciones" aria-label="Secciones">
  {#each SECCIONES as s (s.id)}
    <a href="#/{s.id}" aria-current={s.id === actual ? 'page' : undefined}><i><Icono nombre={s.icono} /></i>{s.texto}</a>
  {/each}
</nav>
