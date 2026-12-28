<script lang="ts">
  // Llave con su explicación (lienzo «desde cero», H-): la llave a la izquierda y, al lado, «Nombre · Prendido» y un
  // renglón que dice qué cambia. Todo el nombre es el nombre accesible de la llave.
  import Llave from '../base/Llave.svelte'

  let {
    prendida,
    onCambiar,
    titulo,
    detalle,
    etiqueta,
    deshabilitado = false,
    testid,
  }: {
    prendida: boolean
    onCambiar: (prender: boolean) => void
    titulo: string
    detalle?: string
    /** Nombre accesible si no es el título. */
    etiqueta?: string
    deshabilitado?: boolean
    testid?: string
  } = $props()
</script>

<div class="flex items-center gap-2.5" data-testid={testid}>
  <Llave {prendida} {onCambiar} texto={etiqueta ?? titulo} textoOculto {deshabilitado} class="[&>b]:hidden" />
  <span class="min-w-0 flex-1">
    <span class="block text-control"><b class="font-bold">{titulo}</b> <span class="text-detalle text-tinta-suave">· {prendida ? 'Prendido' : 'Apagado'}</span></span>
    {#if detalle}<span class="block text-detalle text-tinta-suave">{detalle}</span>{/if}
  </span>
</div>
