<script lang="ts">
  // Sección de Configuración (lienzo «desde cero», H-): región con nombre y debajo los paneles. Si algún
  // panel tiene algo para guardar (GuardarPanel), arriba a la derecha va un solo «Guardar» (propuesta 0149).
  import { onMount, type Snippet } from 'svelte'
  import { anotarSinGuardar } from '../../stores/sinGuardar.svelte'
  import Icono from '../base/Icono.svelte'
  import Aviso from '../base/Aviso.svelte'
  import BotonGuardar from './BotonGuardar.svelte'
  import { crearGuardado, detalleDeSalida } from './guardado.svelte'

  interface Props {
    titulo: string
    /** Nombre accesible de la región (por defecto, el título). */
    region?: string
    /** Ya no se dibuja (las láminas no tienen «?»); queda para no romper a quien la pasa. */
    descripcion?: string
    /** Avisos arriba de los paneles. */
    avisos?: Snippet
    children: Snippet
    /** Disposición del cuerpo (por defecto, paneles uno abajo del otro). */
    claseCuerpo?: string
    testid?: string
    testidGuardar?: string
  }
  let { titulo, region, avisos, children, claseCuerpo = 'flex flex-col gap-3', testid, testidGuardar }: Props = $props()

  const g = crearGuardado()
  // Cambiar de sección o de pantalla con algo sin guardar pregunta antes de perderlo.
  onMount(() =>
    anotarSinGuardar(
      () => g.cambiado,
      () => detalleDeSalida(titulo, () => g.guardarTodo()),
    ),
  )
  // «Guardado» se va solo; un error queda hasta el próximo intento o hasta cerrarlo.
  $effect(() => {
    if (g.estado === '') return
    const reloj = setTimeout(() => (g.estado = ''), 4000)
    return () => clearTimeout(reloj)
  })
</script>

<section aria-label={region ?? titulo} data-testid={testid} class="flex min-h-0 min-w-0 flex-1 flex-col gap-3">
  <h2 class="sr-only">{titulo}</h2>
  {#if avisos}{@render avisos()}{/if}
  {#if g.error}<Aviso tipo="error" titulo={g.error} rol="alert" class="shrink-0" onCerrar={() => (g.error = '')} />{/if}
  <div class="min-h-0 flex-1 overflow-y-auto {claseCuerpo}">
    {@render children()}
  </div>
  <!-- Va después de los paneles (así ya se anotaron) y se ubica arriba, en el encabezado de la pantalla: contra el
       envoltorio `relative` de views/Configuracion. Ningún antecesor intermedio puede ser `relative`. -->
  {#if g.paneles.length > 0}
    <div class="absolute -top-0.75 right-1 flex items-center gap-3">
      {#if g.estado && !g.cambiado}
        <span role="status" class="flex items-center gap-1.5 text-control font-semibold text-listo"><Icono nombre="listo" tamano={16} />{g.estado}</span>
      {/if}
      <BotonGuardar inactivo={!g.cambiado} deshabilitado={g.deshabilitado} ocupado={g.guardando} testid={testidGuardar ?? 'config-guardar'} onclick={() => void g.guardar()} />
    </div>
  {/if}
</section>
