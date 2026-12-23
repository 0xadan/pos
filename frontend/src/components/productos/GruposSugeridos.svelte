<script lang="ts">
  // «Grupos sugeridos» del panel vacío de Grupos de precio (lienzo 00f4, ProdGrupoPanel «sugeridos»): productos de mismo nombre
  // y tamaño que se pueden juntar. «Crear grupo» abre «Elegir varios» con esos productos ya tildados. Los grupos los da
  // `gruposSugeridos`, que el backend todavía no tiene (docs/tareas/BACKEND-PENDIENTE.md): sin él, aviso ámbar.
  import { onMount } from 'svelte'
  import { hrefGestion } from '../../lib/gestion'
  import { crearClienteGestionPaneles, mensajePendiente, type GrupoSugerido } from '../../lib/gestionPanelesApi'
  import AvisoGestion from '../gestion/AvisoGestion.svelte'

  let sugeridos = $state<GrupoSugerido[]>([])
  let aviso = $state<string | null>(null)

  onMount(async () => {
    try {
      sugeridos = await crearClienteGestionPaneles().gruposSugeridos()
    } catch (e) {
      aviso = mensajePendiente(e)
    }
  })
</script>

<div data-testid="grupos-sugeridos">
  <h3 class="m-0 mb-[0.25em] text-[0.8125em] leading-[1.3846] font-bold tracking-[0.06em] text-tinta-2 uppercase">Grupos sugeridos</h3>
  {#if aviso}<AvisoGestion tono="aviso" texto={aviso} testid="sugeridos-aviso" />{/if}
  {#if sugeridos.length > 0}
    <div class="overflow-hidden rounded-[0.75em] border border-borde">
      {#each sugeridos as s (s.nombre)}
        <div class="flex items-center gap-[0.75em] border-b border-superficie-2 px-[0.875em] py-[0.75em] last:border-b-0">
          <span class="min-w-0 flex-1">
            <b class="block leading-[1.3125]">{s.nombre}</b>
            <span class="num block truncate text-[0.875em] text-tinta-2">{s.detalle}</span>
          </span>
          <a class="boton-fila !h-[2.75em] !text-[0.9375em] !font-bold" href={hrefGestion('productos', 'juntar', s.productoIds.join('-'))}>Crear grupo</a>
        </div>
      {/each}
    </div>
  {/if}
</div>
