<script lang="ts">
  // Insignia del grupo de precio (RF-93, boceto 10b): píldora chica con el ícono y el nombre del grupo, bajo el nombre
  // del producto en la lista y en la vista previa del aumento masivo. Solo informa; el grupo se abre desde la ficha.
  import IconoGrupo from './IconoGrupo.svelte'

  let { nombre }: { nombre: string } = $props()
</script>

<span
  class="mt-[0.125em] inline-flex max-w-full items-center gap-[0.375em] rounded-full border border-borde bg-fondo px-[0.625em] py-[0.125em] text-[0.8125em] leading-[normal] font-bold text-tinta"
  data-testid="insignia-grupo"
  title="Grupo de precio: {nombre}"
>
  <IconoGrupo clase="size-[0.9em]" /><span class="truncate">{nombre}</span>
</span>
