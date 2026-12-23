<script lang="ts">
  // Etiqueta de tecla siempre visible (ayuda `H`, textos que nombran una tecla). La que aparece sobre un botón al
  // mantener Alt no es esta: es la prop `atajo` de Boton.
  let { tecla }: { tecla: string } = $props()
</script>

<kbd class="rounded-etiqueta bg-tinta px-1.5 py-px font-caja text-minimo font-bold whitespace-nowrap text-white">{tecla}</kbd>
