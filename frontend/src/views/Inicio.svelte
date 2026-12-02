<script lang="ts">
  // Pantalla de inicio: la caja llega en T-PC1-10. Enlaces a las pantallas de
  // prueba de la parte (b). T-PC1-08 (a) y (b).
  import IndicadorConexion from '../components/IndicadorConexion.svelte'
  import { conexion } from '../stores/conexion.svelte'
  import { sesion } from '../stores/sesion.svelte'
</script>

<header class="flex items-center justify-between bg-white px-6 py-3 shadow">
  <span class="text-lg font-semibold">{sesion.dispositivo?.nombre ?? ''}</span>
  <IndicadorConexion estado={conexion.estado} />
</header>
<section class="mx-auto mt-24 max-w-xl text-center">
  <p class="text-2xl">La caja llega en la próxima versión</p>
  <nav class="mt-10 flex justify-center gap-6 text-slate-600">
    <a class="underline" href="#/prueba-ram" tabindex="-1">Prueba de memoria</a>
    <a class="underline" href="#/prueba-teclas" tabindex="-1">Prueba de teclas</a>
  </nav>
</section>
