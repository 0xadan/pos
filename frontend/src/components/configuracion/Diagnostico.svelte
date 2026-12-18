<script lang="ts">
  // Diagnóstico (propuesta 0056, punto 2): las pruebas de memoria y de teclas, que dejaron el menú Gestión. T-DIS-10.
  import { CLASE_SECCION } from './comun'
  import SeccionConfig from './SeccionConfig.svelte'

  const PRUEBAS = [
    { id: 'prueba-ram', href: '#/prueba-ram', texto: 'Prueba de memoria', detalle: 'Mide cuánta memoria usa la pantalla de la caja con una venta larga.' },
    { id: 'prueba-teclas', href: '#/prueba-teclas', texto: 'Prueba de teclas', detalle: 'Muestra qué tecla llega a la caja, para revisar el teclado y el lector.' },
  ] as const
</script>

<SeccionConfig titulo="Diagnóstico" descripcion="Pruebas para revisar la PC del local. No cambian ningún dato.">
  <div class="{CLASE_SECCION} shrink-0 gap-0 p-0">
    {#each PRUEBAS as p (p.id)}
      <div class="flex min-h-[4.5em] items-center justify-between gap-[1em] border-b border-superficie-2 px-[1.2em] py-[0.75em] last:border-b-0" data-testid="diagnostico-{p.id}">
        <div class="min-w-0">
          <p class="m-0 font-semibold">{p.texto}</p>
          <p class="nota-gestion m-0">{p.detalle}</p>
        </div>
        <a class="boton-gestion no-underline" href={p.href} data-testid="diagnostico-abrir-{p.id}">Abrir</a>
      </div>
    {/each}
  </div>
</SeccionConfig>
