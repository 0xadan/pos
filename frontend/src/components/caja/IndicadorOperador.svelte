<script lang="ts">
  // Quién opera, en el encabezado de la caja (RF-32, HU-03). Táctil: tocarlo abre «Cambiar operador» (como U). Con el Dueño verificado suma «Salir» (sin PIN). Ningún
  // control toma el foco (RN-15): el lector sigue escribiendo en Código. Solo presentación.
  import { textoIndicador, type Operador } from '../../lib/operador'
  import Boton from '../base/Boton.svelte'

  let {
    operador,
    onCambiar,
    onSalir,
    tecla = 'U',
  }: {
    operador: Operador
    onCambiar: () => void
    onSalir: () => void
    /** Tecla del mapa (config/atajos.json, `cambiar_usuario`). */
    tecla?: string
  } = $props()

  const t = $derived(textoIndicador(operador))
  const verificado = $derived(operador.rol === 'DUENO' && operador.duenoVerificado)
</script>

<div class="flex min-w-0 items-center gap-1.5" data-testid="indicador-operador">
  <Boton
    variante="fantasma"
    tamano="chico"
    class="h-8!"
    sinFoco
    icono="usuario"
    atajo={tecla}
    aria-label="Operador: {t.nombre}, {verificado ? 'Dueño verificado' : t.estado === 'sin verificar' ? 'Dueño sin verificar' : t.estado}. Cambiar operador"
    title="Cambiar operador"
    onclick={onCambiar}
  >
    <span class="max-w-36 truncate font-bold">{t.nombre}</span>
    <!-- El estado solo se escribe cuando cambia lo que se puede hacer (Dueño); si no, queda para el lector de pantalla. -->
    {#if verificado}
      <span class="inline-flex items-center gap-1 rounded-etiqueta bg-listo-fondo px-1.5 text-minimo font-bold text-listo">{t.estado}</span>
    {:else if t.estado === 'sin verificar'}
      <span class="font-medium text-tinta-suave max-xl:sr-only">· {t.estado}</span>
    {:else}
      <span class="sr-only">· {t.estado}</span>
    {/if}
  </Boton>
  {#if verificado}
    <Boton tamano="chico" class="h-8!" sinFoco onclick={onSalir}>Salir</Boton>
  {/if}
</div>
