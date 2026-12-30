<script lang="ts">
  // Lo que respondió quien compra, renglón por renglón (láminas Q-Pedido-en-el-celular y Q-Compra-terminada; RF-78).
  // Mientras compra importa el motivo; al terminar, el precio de hoy contra el último costo.
  import { ultimoBulto, type RenglonCompra } from '../../../celular/lib/compra'
  import { formatearPantalla, precioElKilo } from '../../../lib/dinero'
  import { cambioDePrecio, motivoPC, pediste, respuestaPC, type EncargoPC } from '../../../lib/encargo'
  import Estado from '../../base/Estado.svelte'
  import Tabla from '../../base/Tabla.svelte'
  import type { ColumnaTabla } from '../../base/tabla'

  let { encargo }: { encargo: EncargoPC } = $props()

  const columnas = $derived<ColumnaTabla[]>([
    { id: 'producto', titulo: 'Producto' },
    ...(encargo.terminada ? [] : [{ id: 'motivo', titulo: 'Motivo', ancho: 100 }]),
    { id: 'pediste', titulo: 'Pediste', ancho: 60 },
    { id: 'respondio', titulo: 'Respondió', ancho: 118 },
    { id: 'precio', titulo: 'Precio de hoy', ancho: encargo.terminada ? 80 : 92, derecha: true },
    ...(encargo.terminada
      ? [
          { id: 'ultimo', titulo: 'Último costo', ancho: 78, derecha: true },
          { id: 'cambio', titulo: 'Cambio', ancho: 98, tituloOculto: true },
        ]
      : []),
  ])
  const hayPacks = $derived(encargo.renglones.some((r) => r.porBulto > 1))
  const plata = (centavos: number | null, r: RenglonCompra): string => (centavos === null ? '—' : r.pesable ? precioElKilo(centavos) : formatearPantalla(centavos))
</script>

<Tabla altoFila={44} {columnas} filas={encargo.renglones} clave={(r) => r.id} etiqueta="Lo que respondió" testid="encargo-renglones" testidFila={() => 'encargo-renglon'} class="shrink-0 [&_table]:min-w-150">
  {#snippet celda(r, c)}
    {#if c.id === 'producto'}
      <span class="block truncate" title={r.nombre}>{r.nombre}</span>
      {#if r.respuesta?.reemplazo}<span class="block truncate text-detalle text-tinta-suave">Llevó {r.respuesta.reemplazo.nombre}</span>{/if}
    {:else if c.id === 'motivo'}
      {@const m = motivoPC(r.motivo)}
      {#if m}<Estado tono={m.tono} texto={m.texto} icono={m.icono} />{:else}<span class="text-tinta-suave">—</span>{/if}
    {:else if c.id === 'pediste'}
      {pediste(r)}
    {:else if c.id === 'respondio'}
      {@const x = respuestaPC(r)}
      {#if x}<Estado tono={x.tono} texto={x.texto} />{:else}<span class="text-tinta-suave">Sin responder</span>{/if}
    {:else if c.id === 'precio'}
      {#if r.respuesta}{plata(r.respuesta.precioBulto, r)}{/if}
    {:else if c.id === 'ultimo'}
      {plata(ultimoBulto(r), r)}
    {:else}
      {@const x = cambioDePrecio(r, encargo.consultarDesde)}
      {#if x?.avisar}<Estado tono="atencion" texto={x.texto} />{:else if x}{x.texto}{/if}
    {/if}
  {/snippet}
</Tabla>
<p class="m-0 text-detalle text-tinta-suave">{hayPacks ? 'Los precios son por pack. ' : ''}Los costos cambian recién cuando guardás la compra.</p>
